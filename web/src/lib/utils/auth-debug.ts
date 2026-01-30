/**
 * Authentication Debugging Utilities
 *
 * These utilities help debug authentication issues in development.
 * Import and use in browser console: window.authDebug
 */

import { get } from 'svelte/store';
import { auth } from '$lib/stores/auth';
import { browser } from '$app/environment';

export const authDebug = {
	/**
	 * Get current auth state
	 */
	getState() {
		if (!browser) return null;
		return get(auth);
	},

	/**
	 * Get tokens from localStorage
	 */
	getTokens() {
		if (!browser) return null;
		return {
			accessToken: localStorage.getItem('access_token'),
			refreshToken: localStorage.getItem('refresh_token'),
			hasAccessToken: !!localStorage.getItem('access_token'),
			hasRefreshToken: !!localStorage.getItem('refresh_token')
		};
	},

	/**
	 * Decode JWT token (without verification)
	 */
	decodeToken(token?: string) {
		if (!browser) return null;

		const tokenToDecod = token || localStorage.getItem('access_token');
		if (!tokenToDecod) return null;

		try {
			const parts = tokenToDecod.split('.');
			if (parts.length !== 3) return null;

			const payload = JSON.parse(atob(parts[1]));
			const header = JSON.parse(atob(parts[0]));

			return {
				header,
				payload,
				isExpired: payload.exp ? Date.now() / 1000 > payload.exp : null,
				expiresAt: payload.exp ? new Date(payload.exp * 1000).toISOString() : null,
				expiresIn: payload.exp ? Math.max(0, payload.exp - Date.now() / 1000) : null
			};
		} catch (err) {
			return { error: 'Invalid token format', details: err };
		}
	},

	/**
	 * Check if token is expired
	 */
	isTokenExpired() {
		const decoded = this.decodeToken();
		return decoded?.isExpired || false;
	},

	/**
	 * Get session messages
	 */
	getSessionMessages() {
		if (!browser) return null;
		return {
			redirectMessage: sessionStorage.getItem('auth_redirect_message'),
			redirectUrl: sessionStorage.getItem('auth_redirect_url')
		};
	},

	/**
	 * Clear all auth data
	 */
	clearAuth() {
		if (!browser) return;
		localStorage.removeItem('access_token');
		localStorage.removeItem('refresh_token');
		sessionStorage.removeItem('auth_redirect_message');
		sessionStorage.removeItem('auth_redirect_url');
		console.log('Auth data cleared');
	},

	/**
	 * Test auth API endpoint
	 */
	async testAuthEndpoint() {
		if (!browser) return null;

		const token = localStorage.getItem('access_token');
		if (!token) {
			return { error: 'No access token found' };
		}

		try {
			const response = await fetch('/api/v1/auth/me', {
				headers: {
					'Authorization': `Bearer ${token}`
				}
			});

			return {
				status: response.status,
				statusText: response.statusText,
				ok: response.ok,
				data: response.ok ? await response.json() : await response.text()
			};
		} catch (err) {
			return {
				error: 'Network error',
				details: err
			};
		}
	},

	/**
	 * Print full auth debug report
	 */
	async report() {
		console.group('🔐 Auth Debug Report');

		console.group('Auth Store State');
		console.log(this.getState());
		console.groupEnd();

		console.group('Tokens');
		const tokens = this.getTokens();
		console.log('Has Access Token:', tokens?.hasAccessToken);
		console.log('Has Refresh Token:', tokens?.hasRefreshToken);
		if (tokens?.accessToken) {
			console.log('Access Token (first 20 chars):', tokens.accessToken.substring(0, 20) + '...');
		}
		console.groupEnd();

		console.group('Token Details');
		const decoded = this.decodeToken();
		if (decoded) {
			console.log('Token Payload:', decoded.payload);
			console.log('Is Expired:', decoded.isExpired);
			console.log('Expires At:', decoded.expiresAt);
			console.log('Expires In:', decoded.expiresIn ? `${Math.round(decoded.expiresIn / 60)} minutes` : 'N/A');
		} else {
			console.log('No valid token found');
		}
		console.groupEnd();

		console.group('Session Storage');
		console.log(this.getSessionMessages());
		console.groupEnd();

		console.group('Auth Endpoint Test');
		const apiTest = await this.testAuthEndpoint();
		console.log(apiTest);
		console.groupEnd();

		console.groupEnd();
	},

	/**
	 * Set a test token (for development only)
	 */
	setTestToken(token: string) {
		if (!browser) return;
		localStorage.setItem('access_token', token);
		console.log('Test token set');
	},

	/**
	 * Simulate token expiration
	 */
	simulateExpiration() {
		if (!browser) return;
		localStorage.removeItem('access_token');
		sessionStorage.setItem('auth_redirect_message', 'Your session has expired. Please log in again.');
		console.log('Token expiration simulated. Navigate to any route to see the effect.');
	}
};

// Expose to window in development
if (browser && import.meta.env.DEV) {
	(window as any).authDebug = authDebug;
	console.log('Auth debug utilities loaded. Use window.authDebug.report() to see auth state.');
}

export default authDebug;
