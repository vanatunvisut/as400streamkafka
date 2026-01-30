<script lang="ts">
	import { Bell, User, LogOut, RefreshCw } from 'lucide-svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { onMount } from 'svelte';

	let showUserMenu = false;
	let userMenuRef: HTMLDivElement;

	function toggleUserMenu() {
		showUserMenu = !showUserMenu;
	}

	function logout() {
		auth.logout();
		goto('/login');
	}

	// Close menu when clicking outside
	function handleClickOutside(event: MouseEvent) {
		if (userMenuRef && !userMenuRef.contains(event.target as Node)) {
			showUserMenu = false;
		}
	}

	onMount(() => {
		document.addEventListener('click', handleClickOutside);
		return () => {
			document.removeEventListener('click', handleClickOutside);
		};
	});

	// Get user display name or fallback
	$: userName = $auth.user?.name || $auth.user?.email || 'User';
	$: userInitial = userName.charAt(0).toUpperCase();
</script>

<header class="flex h-16 items-center justify-between border-b border-border bg-card px-6">
	<!-- Left side -->
	<div class="flex items-center gap-4">
		<button
			class="flex items-center gap-2 rounded-md px-3 py-1.5 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
		>
			<RefreshCw class="h-4 w-4" />
			Refresh
		</button>
	</div>

	<!-- Right side -->
	<div class="flex items-center gap-4">
		<!-- Notifications -->
		<button class="relative rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-foreground">
			<Bell class="h-5 w-5" />
			<span class="absolute right-1 top-1 h-2 w-2 rounded-full bg-destructive" />
		</button>

		<!-- User menu -->
		<div class="relative" bind:this={userMenuRef}>
			<button
				on:click={toggleUserMenu}
				class="flex items-center gap-2 rounded-md px-3 py-1.5 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
			>
				<div class="flex h-8 w-8 items-center justify-center rounded-full bg-primary/10 text-primary font-semibold">
					{userInitial}
				</div>
				<div class="hidden md:flex md:flex-col md:items-start">
					<span class="text-foreground">{userName}</span>
					{#if $auth.user?.role}
						<span class="text-xs text-muted-foreground">{$auth.user.role}</span>
					{/if}
				</div>
			</button>

			{#if showUserMenu}
				<div
					class="absolute right-0 top-full z-50 mt-2 w-56 rounded-md border border-border bg-card py-1 shadow-lg"
				>
					<!-- User info -->
					<div class="border-b border-border px-4 py-3">
						<p class="text-sm font-medium text-foreground">{userName}</p>
						<p class="text-xs text-muted-foreground">{$auth.user?.email}</p>
						{#if $auth.user?.role}
							<span class="mt-1 inline-block rounded-full bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary">
								{$auth.user.role}
							</span>
						{/if}
					</div>

					<!-- Logout button -->
					<button
						on:click={logout}
						class="flex w-full items-center gap-2 px-4 py-2 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
					>
						<LogOut class="h-4 w-4" />
						Sign out
					</button>
				</div>
			{/if}
		</div>
	</div>
</header>
