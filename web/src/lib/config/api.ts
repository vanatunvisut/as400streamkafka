/**
 * API Configuration Module
 *
 * Provides environment-based configuration for API endpoints.
 * In development, uses relative URLs (proxied via SvelteKit hooks).
 * In production, can be configured via PUBLIC_API_BASE_PATH environment variable.
 */

import { browser } from '$app/environment';

/**
 * Get the API base URL
 *
 * - In development: Uses relative URL /api/v1 (proxied by SvelteKit)
 * - In production: Uses relative URL /api/v1 (proxied by SvelteKit server)
 * - Can be overridden via PUBLIC_API_BASE_PATH environment variable
 *
 * Note: The actual backend URL is configured in hooks.server.ts via PUBLIC_API_URL
 */
export function getApiBaseUrl(): string {
	// Allow override via environment variable
	const envBasePath = browser
		? (window as any).__API_BASE_PATH__
		: process.env.PUBLIC_API_BASE_PATH;

	return envBasePath || '/api/v1';
}

/**
 * API Configuration
 */
export const apiConfig = {
	baseUrl: getApiBaseUrl(),

	/**
	 * Build full API endpoint URL
	 */
	endpoint(path: string): string {
		return `${this.baseUrl}${path}`;
	}
};
