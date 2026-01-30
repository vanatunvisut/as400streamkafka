import type { Handle } from '@sveltejs/kit';

/**
 * Backend API URL Configuration
 *
 * Set via PUBLIC_API_URL environment variable:
 * - Development: http://localhost:8080 (default)
 * - Production: https://your-api-domain.com
 *
 * This is used by the server-side proxy to forward API requests
 * to the Go backend.
 */
const API_URL = process.env.PUBLIC_API_URL || 'http://localhost:8080';

export const handle: Handle = async ({ event, resolve }) => {
	// Proxy /api requests to the backend API
	if (event.url.pathname.startsWith('/api/')) {
		const apiPath = event.url.pathname + event.url.search;
		const apiUrl = `${API_URL}${apiPath}`;

		const headers = new Headers(event.request.headers);
		headers.delete('host');
		// Don't request compression when proxying - let the API server decide
		// This prevents ERR_CONTENT_DECODING_FAILED errors
		headers.set('accept-encoding', 'identity');

		const response = await fetch(apiUrl, {
			method: event.request.method,
			headers,
			body: event.request.method !== 'GET' && event.request.method !== 'HEAD'
				? await event.request.text()
				: undefined,
		});

		// Clone response to avoid issues with body consumption
		const responseBody = response.body;
		
		// Create new headers, removing compression-related headers
		const responseHeaders = new Headers();
		for (const [key, value] of response.headers.entries()) {
			// Skip content-encoding to prevent double decompression issues
			if (key.toLowerCase() !== 'content-encoding' && 
			    key.toLowerCase() !== 'content-length') {
				responseHeaders.set(key, value);
			}
		}

		return new Response(responseBody, {
			status: response.status,
			statusText: response.statusText,
			headers: responseHeaders,
		});
	}

	return resolve(event);
};
