import { browser } from '$app/environment';
import { auth } from '$lib/stores/auth';
import { goto } from '$app/navigation';

export const ssr = false; // Disable SSR for client-side auth
export const prerender = false;

export async function load({ url }) {
	if (browser) {
		// Initialize auth store on first load
		await auth.init();

		// Get the current auth state
		let authState: { isAuthenticated: boolean; loading: boolean };
		const unsubscribe = auth.subscribe(state => {
			authState = state;
		});
		unsubscribe();

		// Public routes that don't require authentication
		const publicRoutes = ['/login'];
		const isPublicRoute = publicRoutes.some(route => url.pathname === route);

		// If not authenticated and trying to access protected route, redirect to login
		if (!authState!.isAuthenticated && !authState!.loading && !isPublicRoute) {
			goto('/login');
			return {
				authenticated: false
			};
		}

		// If authenticated and trying to access login, redirect to dashboard
		if (authState!.isAuthenticated && url.pathname === '/login') {
			goto('/');
			return {
				authenticated: true
			};
		}

		return {
			authenticated: authState!.isAuthenticated,
			loading: authState!.loading
		};
	}

	return {
		authenticated: false,
		loading: true
	};
}
