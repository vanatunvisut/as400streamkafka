import { browser } from '$app/environment';
import { goto } from '$app/navigation';
import { auth } from '$lib/stores/auth';
import { get } from 'svelte/store';

/**
 * Route guard to protect authenticated routes
 * Returns true if user is authenticated, false otherwise
 * Redirects to login if not authenticated
 */
export async function requireAuth(): Promise<boolean> {
	if (!browser) return false;

	// Get current auth state
	const authState = get(auth);

	// If still loading, wait a bit for init to complete
	if (authState.loading) {
		// Wait for up to 2 seconds for auth to initialize
		const timeout = 2000;
		const startTime = Date.now();

		while (get(auth).loading && Date.now() - startTime < timeout) {
			await new Promise(resolve => setTimeout(resolve, 100));
		}
	}

	// Check auth state again after waiting
	const finalAuthState = get(auth);

	if (!finalAuthState.isAuthenticated) {
		// Store the intended destination
		if (typeof sessionStorage !== 'undefined') {
			sessionStorage.setItem('auth_redirect_url', window.location.pathname);
			sessionStorage.setItem('auth_redirect_message', 'Please log in to continue.');
		}
		goto('/login');
		return false;
	}

	return true;
}

/**
 * Check if user has required role
 * @param requiredRole - The role required to access the route
 */
export function requireRole(requiredRole: string): boolean {
	if (!browser) return false;

	const authState = get(auth);

	if (!authState.isAuthenticated || !authState.user) {
		return false;
	}

	// Check if user has the required role
	// Assuming roles are hierarchical: Admin > User > Viewer
	const roleHierarchy = {
		'admin': 3,
		'user': 2,
		'viewer': 1
	};

	const userRoleLevel = roleHierarchy[authState.user.role.toLowerCase() as keyof typeof roleHierarchy] || 0;
	const requiredRoleLevel = roleHierarchy[requiredRole.toLowerCase() as keyof typeof roleHierarchy] || 0;

	return userRoleLevel >= requiredRoleLevel;
}

/**
 * Redirect after successful login to the intended destination
 */
export function redirectAfterLogin(): void {
	if (!browser) return;

	const redirectUrl = typeof sessionStorage !== 'undefined'
		? sessionStorage.getItem('auth_redirect_url')
		: null;

	if (redirectUrl && redirectUrl !== '/login') {
		sessionStorage.removeItem('auth_redirect_url');
		goto(redirectUrl);
	} else {
		goto('/');
	}
}
