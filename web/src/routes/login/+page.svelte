<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { Database } from 'lucide-svelte';

	let email = '';
	let password = '';
	let loading = false;
	let error = '';
	let infoMessage = '';

	import { api } from '$lib/utils/api';
	import { auth } from '$lib/stores/auth';
	import { redirectAfterLogin } from '$lib/guards/auth';

	// Check for redirect message on mount
	onMount(() => {
		if (typeof sessionStorage !== 'undefined') {
			const message = sessionStorage.getItem('auth_redirect_message');
			if (message) {
				infoMessage = message;
				sessionStorage.removeItem('auth_redirect_message');
			}
		}
	});

	async function handleLogin() {
		loading = true;
		error = '';

		try {
			const data = await api.post<{
				success: boolean;
				access_token: string;
				refresh_token: string;
				expires_in: number;
			}>('/auth/login', { email, password });

			if (data.success) {
				// Store tokens immediately so subsequent requests have Authorization header
				if (typeof localStorage !== 'undefined') {
					localStorage.setItem('access_token', data.access_token);
					localStorage.setItem('refresh_token', data.refresh_token);
				}

				// Get user information using the API client
				try {
					const meData = await api.get<{
						success: boolean;
						user: {
							id: string;
							email: string;
							name: string;
							role: string;
						};
					}>('/auth/me');

					if (meData.success && meData.user) {
						auth.login(data.access_token, data.refresh_token, meData.user);
						// Redirect to intended destination or dashboard
						redirectAfterLogin();
					} else {
						error = 'Failed to get user information';
					}
				} catch (meErr: any) {
					error = 'Failed to get user information: ' + (meErr.message || 'Unknown error');
				}
			} else {
				error = 'Login failed';
			}
		} catch (err: any) {
			console.error('Login error:', err);
			// Provide more specific error messages
			if (err.message?.includes('Failed to fetch') || err.message?.includes('Network error')) {
				error = 'Cannot connect to server. Please ensure the API server is running on port 8080.';
			} else if (err.message?.includes('invalid credentials') || err.status === 401) {
				error = 'Invalid email or password. Please check your credentials.';
			} else {
				error = err.message || 'Failed to connect to server. Please check if the API server is running.';
			}
		} finally {
			loading = false;
		}
	}
</script>

<div class="flex min-h-screen items-center justify-center bg-background p-4">
	<div class="w-full max-w-md space-y-8">
		<!-- Logo -->
		<div class="text-center">
			<div class="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-primary/10">
				<Database class="h-8 w-8 text-primary" />
			</div>
			<h1 class="mt-4 text-3xl font-bold text-foreground">400Stream</h1>
			<p class="mt-2 text-muted-foreground">AS/400 to Kafka Replication Platform</p>
		</div>

		<!-- Login form -->
		<form on:submit|preventDefault={handleLogin} class="space-y-6">
			<div class="rounded-lg border border-border bg-card p-6 shadow-lg">
				{#if infoMessage}
					<div class="mb-4 rounded-md bg-blue-500/10 p-3 text-sm text-blue-600 dark:text-blue-400">
						{infoMessage}
					</div>
				{/if}

				{#if error}
					<div class="mb-4 rounded-md bg-destructive/10 p-3 text-sm text-destructive">
						{error}
					</div>
				{/if}

				<div class="space-y-4">
					<div>
						<label for="email" class="block text-sm font-medium text-foreground">
							Email
						</label>
						<input
							id="email"
							type="email"
							bind:value={email}
							required
							class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary"
							placeholder="admin@400stream.local"
						/>
					</div>

					<div>
						<label for="password" class="block text-sm font-medium text-foreground">
							Password
						</label>
						<input
							id="password"
							type="password"
							bind:value={password}
							required
							class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary"
							placeholder="••••••••"
						/>
					</div>
				</div>

				<button
					type="submit"
					disabled={loading}
					class="mt-6 w-full rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
				>
					{#if loading}
						<span class="flex items-center justify-center">
							<svg class="mr-2 h-4 w-4 animate-spin" viewBox="0 0 24 24">
								<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none" />
								<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
							</svg>
							Signing in...
						</span>
					{:else}
						Sign in
					{/if}
				</button>
			</div>
		</form>

		<p class="text-center text-sm text-muted-foreground">
			Default credentials: admin@400stream.local / admin123
		</p>
	</div>
</div>
