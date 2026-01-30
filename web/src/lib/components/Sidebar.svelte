<script lang="ts">
	import { page } from '$app/stores';
	import {
		LayoutDashboard,
		Database,
		Table2,
		Upload,
		RefreshCw,
		BarChart3,
		Bell,
		Settings,
		HardDrive
	} from 'lucide-svelte';

	const navItems = [
		{ href: '/', label: 'Dashboard', icon: LayoutDashboard },
		{ href: '/connections', label: 'Connections', icon: Database },
		{ href: '/mappings', label: 'Streams', icon: Table2 },
		{ href: '/initial-load', label: 'Initial Load', icon: Upload },
		{ href: '/cdc', label: 'CDC Jobs', icon: RefreshCw },
		{ href: '/monitoring', label: 'Monitoring', icon: BarChart3 },
		{ href: '/alerts', label: 'Alerts', icon: Bell },
		{ href: '/settings', label: 'Settings', icon: Settings }
	];

	$: currentPath = $page.url.pathname;
</script>

<aside class="flex w-64 flex-col border-r border-border bg-card">
	<!-- Logo -->
	<div class="flex h-16 items-center gap-2 border-b border-border px-6">
		<HardDrive class="h-6 w-6 text-primary" />
		<span class="text-lg font-bold text-foreground">400Stream</span>
	</div>

	<!-- Navigation -->
	<nav class="flex-1 space-y-1 p-4">
		{#each navItems as item}
			<a
				href={item.href}
				class="flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors {currentPath === item.href
					? 'bg-primary/10 text-primary'
					: 'text-muted-foreground hover:bg-muted hover:text-foreground'}"
			>
				<svelte:component this={item.icon} class="h-5 w-5" />
				{item.label}
			</a>
		{/each}
	</nav>

	<!-- Footer -->
	<div class="border-t border-border p-4">
		<div class="flex items-center gap-2 text-xs text-muted-foreground">
			<div class="h-2 w-2 rounded-full bg-green-500" />
			<span>System Online</span>
		</div>
	</div>
</aside>
