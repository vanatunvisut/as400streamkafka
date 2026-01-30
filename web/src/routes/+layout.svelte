<script lang="ts">
	import '../app.css';
	import { page } from '$app/stores';
	import { auth } from '$lib/stores/auth';
	import { onMount } from 'svelte';
	import { dev } from '$app/environment';
	import Sidebar from '$components/Sidebar.svelte';
	import Header from '$components/Header.svelte';

	// Load auth debug utilities in development
	if (dev) {
		import('$lib/utils/auth-debug');
	}

	// Check if we're on the login page
	$: isLoginPage = $page.url.pathname === '/login';

	// Initialize auth on mount
	onMount(async () => {
		await auth.init();
	});
</script>

<svelte:head>
	<title>400Stream - AS/400 to Kafka Replication</title>
</svelte:head>

{#if $auth.loading}
	<!-- Loading state to prevent flash of protected content -->
	<div class="flex h-screen items-center justify-center bg-background">
		<div class="flex flex-col items-center gap-4">
			<div class="h-12 w-12 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
			<p class="text-muted-foreground">Loading...</p>
		</div>
	</div>
{:else if isLoginPage}
	<slot />
{:else}
	<div class="flex h-screen overflow-hidden">
		<!-- Sidebar -->
		<Sidebar />

		<!-- Main content -->
		<div class="flex flex-1 flex-col overflow-hidden">
			<!-- Header -->
			<Header />

			<!-- Page content -->
			<main class="flex-1 overflow-auto p-6">
				<slot />
			</main>
		</div>
	</div>
{/if}
