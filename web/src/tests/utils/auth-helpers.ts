/**
 * Authentication Test Helpers
 *
 * Utilities for setting up authenticated test environments.
 */

import { vi } from 'vitest';
import { mockApiResponse } from './api-mocks';

export interface MockUser {
	id: string;
	email: string;
	name: string;
	role: string;
}

export const DEFAULT_TEST_USER: MockUser = {
	id: 'test-user-id',
	email: 'test@example.com',
	name: 'Test User',
	role: 'admin'
};

/**
 * Setup localStorage with auth tokens
 */
export function setupAuthTokens(options: {
	accessToken?: string;
	refreshToken?: string;
} = {}) {
	const {
		accessToken = 'test-access-token',
		refreshToken = 'test-refresh-token'
	} = options;

	localStorage.setItem('access_token', accessToken);
	localStorage.setItem('refresh_token', refreshToken);
}

/**
 * Clear auth tokens from localStorage
 */
export function clearAuthTokens() {
	localStorage.removeItem('access_token');
	localStorage.removeItem('refresh_token');
}

/**
 * Mock a raw API response (without success wrapper)
 * Used for endpoints where the store expects raw data structure
 */
function mockRawApiResponse<T>(data: T, status = 200) {
	return Promise.resolve({
		ok: true,
		status,
		json: async () => data,
		headers: new Headers(),
		redirected: false,
		statusText: 'OK',
		type: 'basic' as ResponseType,
		url: '',
		clone: vi.fn(),
		body: null,
		bodyUsed: false,
		arrayBuffer: vi.fn(),
		blob: vi.fn(),
		formData: vi.fn(),
		text: vi.fn(),
	} as unknown as Response);
}

/**
 * Mock successful login flow
 */
export function mockLoginSuccess(user: MockUser = DEFAULT_TEST_USER) {
	global.fetch = vi.fn((url: string | URL | Request) => {
		const urlString = url.toString();

		if (urlString.includes('/auth/login')) {
			return mockApiResponse({
				access_token: 'test-access-token',
				refresh_token: 'test-refresh-token',
				expires_in: 3600
			});
		}

		// /auth/me expects raw { user: {...} } response - not wrapped in success/data
		if (urlString.includes('/auth/me')) {
			return mockRawApiResponse({ user });
		}

		return Promise.reject(new Error('Unmocked URL'));
	}) as any;
}

/**
 * Mock failed login
 */
export function mockLoginFailure(errorMessage = 'Invalid credentials') {
	global.fetch = vi.fn((url: string | URL | Request) => {
		const urlString = url.toString();

		if (urlString.includes('/auth/login')) {
			return Promise.resolve({
				ok: false,
				status: 401,
				json: async () => ({ success: false, error: errorMessage }),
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
			} as unknown as Response);
		}

		return Promise.reject(new Error('Unmocked URL'));
	}) as any;
}

/**
 * Mock expired token (401 on /auth/me)
 */
export function mockExpiredToken() {
	global.fetch = vi.fn((url: string | URL | Request) => {
		const urlString = url.toString();

		if (urlString.includes('/auth/me')) {
			return Promise.resolve({
				ok: false,
				status: 401,
				json: async () => ({ success: false, error: 'Token expired' }),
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
			} as unknown as Response);
		}

		return Promise.reject(new Error('Unmocked URL'));
	}) as any;
}

/**
 * Mock network error during login
 */
export function mockLoginNetworkError() {
	global.fetch = vi.fn(() => {
		return Promise.reject(new TypeError('Failed to fetch'));
	}) as any;
}

/**
 * Wait for auth store to initialize
 */
export async function waitForAuthInit() {
	// Give time for async operations to complete
	await new Promise(resolve => setTimeout(resolve, 0));
}

/**
 * Setup authenticated environment with user
 */
export function setupAuthenticatedEnvironment(user: MockUser = DEFAULT_TEST_USER) {
	setupAuthTokens();
	mockLoginSuccess(user);
}

/**
 * Create mock user with specific role
 */
export function createMockUser(role: 'admin' | 'user' | 'viewer', overrides?: Partial<MockUser>): MockUser {
	return {
		id: `${role}-user-id`,
		email: `${role}@example.com`,
		name: `${role.charAt(0).toUpperCase() + role.slice(1)} User`,
		role,
		...overrides
	};
}
