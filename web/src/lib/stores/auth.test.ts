import { describe, it, expect, beforeEach, vi } from 'vitest';
import { get } from 'svelte/store';
import { auth } from './auth';

// Mock the browser environment
vi.mock('$app/environment', () => ({
	browser: true
}));

describe('Auth Store', () => {
	beforeEach(() => {
		// Clear localStorage before each test
		localStorage.clear();
		// Reset the store to initial state
		auth.logout();
		// Clear all mocks
		vi.clearAllMocks();
	});

	describe('Initial State', () => {
		it('should start with unauthenticated state', () => {
			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
		});
	});

	describe('Login', () => {
		it('should update state and localStorage on login', () => {
			const user = {
				id: '123',
				email: 'test@example.com',
				name: 'Test User',
				role: 'admin'
			};

			auth.login('access-token', 'refresh-token', user);

			const state = get(auth);
			expect(state.isAuthenticated).toBe(true);
			expect(state.user).toEqual(user);
			expect(state.loading).toBe(false);
			expect(localStorage.getItem('access_token')).toBe('access-token');
			expect(localStorage.getItem('refresh_token')).toBe('refresh-token');
		});
	});

	describe('Logout', () => {
		it('should clear state and localStorage on logout', () => {
			// First login
			const user = {
				id: '123',
				email: 'test@example.com',
				name: 'Test User',
				role: 'admin'
			};
			auth.login('access-token', 'refresh-token', user);

			// Then logout
			auth.logout();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
			expect(state.loading).toBe(false);
			expect(localStorage.getItem('access_token')).toBeNull();
			expect(localStorage.getItem('refresh_token')).toBeNull();
		});
	});

	describe('Init', () => {
		it('should set unauthenticated state when no token exists', async () => {
			await auth.init();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
			expect(state.loading).toBe(false);
		});

		it('should fetch user data when token exists and is valid', async () => {
			const user = {
				id: '123',
				email: 'test@example.com',
				name: 'Test User',
				role: 'admin'
			};

			localStorage.setItem('access_token', 'valid-token');

			// Mock successful fetch
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: true,
				json: async () => ({ user })
			} as Response);

			await auth.init();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(true);
			expect(state.user).toEqual(user);
			expect(state.loading).toBe(false);
		});

		it('should clear tokens when auth check fails', async () => {
			localStorage.setItem('access_token', 'invalid-token');
			localStorage.setItem('refresh_token', 'invalid-refresh');

			// Mock failed fetch
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: false,
				status: 401
			} as Response);

			await auth.init();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
			expect(state.loading).toBe(false);
			expect(localStorage.getItem('access_token')).toBeNull();
			expect(localStorage.getItem('refresh_token')).toBeNull();
		});

		it('should handle network errors gracefully', async () => {
			localStorage.setItem('access_token', 'some-token');

			// Mock network error
			global.fetch = vi.fn().mockRejectedValueOnce(new Error('Network error'));

			await auth.init();

			const state = get(auth);
			expect(state.isAuthenticated).toBe(false);
			expect(state.user).toBeNull();
			expect(state.loading).toBe(false);
		});
	});

	describe('Loading State', () => {
		it('should update loading state', () => {
			auth.setLoading(true);
			let state = get(auth);
			expect(state.loading).toBe(true);

			auth.setLoading(false);
			state = get(auth);
			expect(state.loading).toBe(false);
		});
	});
});
