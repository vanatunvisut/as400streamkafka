import { writable } from 'svelte/store';
import { browser } from '$app/environment';
import { apiConfig } from '$lib/config/api';

interface User {
	id: string;
	email: string;
	name: string;
	role: string;
}

interface AuthState {
	isAuthenticated: boolean;
	user: User | null;
	loading: boolean;
}

function createAuthStore() {
	const { subscribe, set, update } = writable<AuthState>({
		isAuthenticated: false,
		user: null,
		loading: true
	});

	return {
		subscribe,

		init: async () => {
			if (!browser) {
				set({ isAuthenticated: false, user: null, loading: false });
				return;
			}

			const token = localStorage.getItem('access_token');
			if (!token) {
				set({ isAuthenticated: false, user: null, loading: false });
				return;
			}

			try {
				const response = await fetch(apiConfig.endpoint('/auth/me'), {
					headers: {
						Authorization: `Bearer ${token}`
					}
				});

				if (response.ok) {
					const data = await response.json();
					set({
						isAuthenticated: true,
						user: data.user,
						loading: false
					});
				} else {
					// Token is invalid or expired
					localStorage.removeItem('access_token');
					localStorage.removeItem('refresh_token');
					set({ isAuthenticated: false, user: null, loading: false });

					// Set message for login page if it's a 401
					if (response.status === 401 && typeof sessionStorage !== 'undefined') {
						sessionStorage.setItem('auth_redirect_message', 'Your session has expired. Please log in again.');
					}
				}
			} catch (err) {
				// Network error or other issue
				console.error('Auth init error:', err);
				localStorage.removeItem('access_token');
				localStorage.removeItem('refresh_token');
				set({ isAuthenticated: false, user: null, loading: false });
			}
		},

		login: (accessToken: string, refreshToken: string, user: User) => {
			if (browser) {
				localStorage.setItem('access_token', accessToken);
				localStorage.setItem('refresh_token', refreshToken);
			}
			set({ isAuthenticated: true, user, loading: false });
		},

		logout: () => {
			if (browser) {
				localStorage.removeItem('access_token');
				localStorage.removeItem('refresh_token');
			}
			set({ isAuthenticated: false, user: null, loading: false });
		},

		setLoading: (loading: boolean) => {
			update((state) => ({ ...state, loading }));
		}
	};
}

export const auth = createAuthStore();
