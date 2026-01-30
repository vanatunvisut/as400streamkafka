/**
 * Authentication Flow Integration Tests
 *
 * End-to-end tests for authentication workflows including login, logout, and token refresh.
 */

import { describe, it, expect, beforeEach, vi } from 'vitest';
import { get } from 'svelte/store';
import { auth } from '$lib/stores/auth';
import { api } from '$lib/utils/api';
import {
	mockLoginSuccess,
	mockLoginFailure,
	mockExpiredToken,
	setupAuthTokens,
	clearAuthTokens,
	DEFAULT_TEST_USER
} from '../utils';

// Mock $app/environment
vi.mock('$app/environment', () => ({
	browser: true
}));

describe('Authentication Flow Integration', () => {
	beforeEach(() => {
		clearAuthTokens();
		auth.logout();
		vi.clearAllMocks();
	});

	describe('Login Flow', () => {
		it('should complete full login flow successfully', async () => {
			mockLoginSuccess();

			// Initial state
			let state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();

			// Login
			const loginResponse = await api.post<any>('/auth/login', {
				email: 'test@example.com',
				password: 'password123'
			});

			expect(loginResponse.data.access_token).toBe('test-access-token');
			expect(loginResponse.data.refresh_token).toBe('test-refresh-token');

			// Store tokens
			localStorage.setItem('access_token', loginResponse.data.access_token);
			localStorage.setItem('refresh_token', loginResponse.data.refresh_token);

			// Get user info - /auth/me returns { user: {...} } directly
			const meResponse = await api.get<any>('/auth/me');

			expect(meResponse.user).toBeDefined();
			expect(meResponse.user.email).toBe(DEFAULT_TEST_USER.email);

			// Update auth store - meResponse returns { user } directly
			auth.login(
				loginResponse.data.access_token,
				loginResponse.data.refresh_token,
				meResponse.user
			);

			// Verify final state
			state = get(auth);
			expect(state.isAuthenticated).toBe(true);
			expect(state.user).toEqual(DEFAULT_TEST_USER);
			expect(state.loading).toBe(false);

			// Verify tokens in localStorage
			expect(localStorage.getItem('access_token')).toBe('test-access-token');
			expect(localStorage.getItem('refresh_token')).toBe('test-refresh-token');
		});

		it('should handle invalid credentials gracefully', async () => {
			mockLoginFailure('Invalid credentials');

			try {
				await api.post('/auth/login', {
					email: 'wrong@example.com',
					password: 'wrongpass'
				});
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(401);
				expect(error.message).toContain('Invalid credentials');
			}

			// Auth state should remain unauthenticated
			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();

			// No tokens should be stored
			expect(localStorage.getItem('access_token')).toBeNull();
			expect(localStorage.getItem('refresh_token')).toBeNull();
		});

		it('should handle network errors during login', async () => {
			global.fetch = vi.fn(() => Promise.reject(new TypeError('Failed to fetch'))) as any;

			try {
				await api.post('/auth/login', {
					email: 'test@example.com',
					password: 'password123'
				});
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.message).toContain('Cannot connect to server');
			}
		});
	});

	describe('Logout Flow', () => {
		it('should complete logout flow successfully', async () => {
			// Setup authenticated state
			mockLoginSuccess();
			setupAuthTokens();

			auth.login('test-access-token', 'test-refresh-token', DEFAULT_TEST_USER);

			let state = get(auth);
			expect(state.isAuthenticated).toBe(true);

			// Logout
			auth.logout();

			// Verify state cleared
			state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
			expect(state.loading).toBe(false);

			// Verify tokens removed
			expect(localStorage.getItem('access_token')).toBeNull();
			expect(localStorage.getItem('refresh_token')).toBeNull();
		});

		it('should handle logout when already logged out', () => {
			// Initial state is logged out
			let state = get(auth);
			expect(state.isAuthenticated).toBe(false);

			// Logout again (should not throw)
			auth.logout();

			state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
		});
	});

	describe('Token Validation Flow', () => {
		it('should validate existing token on init', async () => {
			mockLoginSuccess();
			setupAuthTokens();

			// Initialize auth (simulates app startup)
			await auth.init();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(true);
			expect(state.user).toEqual(DEFAULT_TEST_USER);
			expect(state.loading).toBe(false);
		});

		it('should clear invalid token on init', async () => {
			mockExpiredToken();
			setupAuthTokens();

			// Initialize with expired token
			await auth.init();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();

			// Tokens should be cleared
			expect(localStorage.getItem('access_token')).toBeNull();
			expect(localStorage.getItem('refresh_token')).toBeNull();
		});

		it('should handle init without existing tokens', async () => {
			clearAuthTokens();

			await auth.init();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
			expect(state.loading).toBe(false);
		});
	});

	describe('Session Expiry Flow', () => {
		it('should handle 401 response and redirect to login', async () => {
			// Setup authenticated state
			mockLoginSuccess();
			setupAuthTokens();
			auth.login('test-access-token', 'test-refresh-token', DEFAULT_TEST_USER);

			// Mock 401 response for subsequent request
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 401,
				json: async () => ({ error: 'Unauthorized' }),
				headers: new Headers(),
				redirected: false,
				statusText: 'Unauthorized',
				type: 'basic' as ResponseType,
				url: '',
				clone: vi.fn(),
				body: null,
				bodyUsed: false,
				arrayBuffer: vi.fn(),
				blob: vi.fn(),
				formData: vi.fn(),
				text: vi.fn(),
			} as unknown as Response)) as any;

			// Attempt API call
			try {
				await api.get('/some-protected-endpoint');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(401);
			}

			// Tokens should be cleared by API client
			expect(localStorage.getItem('access_token')).toBeNull();
			expect(localStorage.getItem('refresh_token')).toBeNull();

			// Session redirect message should be set
			expect(sessionStorage.getItem('auth_redirect_message')).toBeTruthy();
		});
	});

	describe('Multiple User Roles', () => {
		it('should handle admin user login', async () => {
			const adminUser = {
				id: 'admin-1',
				email: 'admin@example.com',
				name: 'Admin User',
				role: 'admin'
			};

			global.fetch = vi.fn((url: string | URL | Request) => {
				const urlString = url.toString();
				if (urlString.includes('/auth/login')) {
					return Promise.resolve({
						ok: true,
						json: async () => ({
							success: true,
							access_token: 'admin-token',
							refresh_token: 'admin-refresh',
							expires_in: 3600
						}),
						status: 200,
					} as any);
				}
				if (urlString.includes('/auth/me')) {
					return Promise.resolve({
						ok: true,
						json: async () => ({ success: true, user: adminUser }),
						status: 200,
					} as any);
				}
				return Promise.reject(new Error('Not mocked'));
			}) as any;

			const loginResponse = await api.post<any>('/auth/login', {
				email: 'admin@example.com',
				password: 'admin123'
			});

			localStorage.setItem('access_token', loginResponse.access_token);

			const meResponse = await api.get<any>('/auth/me');
			auth.login(loginResponse.access_token, loginResponse.refresh_token, meResponse.user);

			const state = get(auth);
			expect(state.user?.role).toBe('admin');
		});

		it('should handle viewer user login', async () => {
			const viewerUser = {
				id: 'viewer-1',
				email: 'viewer@example.com',
				name: 'Viewer User',
				role: 'viewer'
			};

			global.fetch = vi.fn((url: string | URL | Request) => {
				const urlString = url.toString();
				if (urlString.includes('/auth/login')) {
					return Promise.resolve({
						ok: true,
						json: async () => ({
							success: true,
							access_token: 'viewer-token',
							refresh_token: 'viewer-refresh',
							expires_in: 3600
						}),
						status: 200,
					} as any);
				}
				if (urlString.includes('/auth/me')) {
					return Promise.resolve({
						ok: true,
						json: async () => ({ success: true, user: viewerUser }),
						status: 200,
					} as any);
				}
				return Promise.reject(new Error('Not mocked'));
			}) as any;

			const loginResponse = await api.post<any>('/auth/login', {
				email: 'viewer@example.com',
				password: 'viewer123'
			});

			localStorage.setItem('access_token', loginResponse.access_token);

			const meResponse = await api.get<any>('/auth/me');
			auth.login(loginResponse.access_token, loginResponse.refresh_token, meResponse.user);

			const state = get(auth);
			expect(state.user?.role).toBe('viewer');
		});
	});

	describe('Concurrent Login Attempts', () => {
		it('should handle rapid successive login attempts', async () => {
			mockLoginSuccess();

			// Simulate clicking login button multiple times rapidly
			const attempts = [
				api.post<any>('/auth/login', { email: 'test@example.com', password: 'pass123' }),
				api.post<any>('/auth/login', { email: 'test@example.com', password: 'pass123' }),
				api.post<any>('/auth/login', { email: 'test@example.com', password: 'pass123' })
			];

			const results = await Promise.all(attempts);

			// All should succeed (no race condition)
			results.forEach(result => {
				expect(result.data).toHaveProperty('access_token');
			});
		});
	});

	describe('Loading States', () => {
		it('should manage loading state during init', async () => {
			mockLoginSuccess();
			setupAuthTokens();

			// Set loading state
			auth.setLoading(true);
			let state = get(auth);
			expect(state.loading).toBe(true);

			// Init should set loading to false when done
			await auth.init();

			state = get(auth);
			expect(state.loading).toBe(false);
		});

		it('should set loading to false after failed init', async () => {
			mockExpiredToken();
			setupAuthTokens();

			auth.setLoading(true);

			await auth.init();

			const state = get(auth);
			expect(state.loading).toBe(false);
			expect(state.isAuthenticated).toBe(false);
		});
	});
});
