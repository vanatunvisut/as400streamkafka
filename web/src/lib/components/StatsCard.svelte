<script lang="ts">
	import type { ComponentType } from 'svelte';
	import { TrendingUp, TrendingDown } from 'lucide-svelte';

	export let title: string;
	export let value: string;
	export let icon: ComponentType;
	export let trend: string = '';
	export let trendUp: boolean = true;
	export let alertVariant: boolean = false;
</script>

<div class="rounded-lg border border-border bg-card p-6">
	<div class="flex items-center justify-between">
		<span class="text-sm font-medium text-muted-foreground">{title}</span>
		<div
			class="flex h-10 w-10 items-center justify-center rounded-md {alertVariant
				? 'bg-destructive/10 text-destructive'
				: 'bg-primary/10 text-primary'}"
		>
			<svelte:component this={icon} class="h-5 w-5" />
		</div>
	</div>
	<div class="mt-3">
		<span class="text-3xl font-bold text-foreground">{value}</span>
	</div>
	{#if trend}
		<div class="mt-2 flex items-center gap-1 text-xs">
			{#if trendUp}
				<TrendingUp class="h-3 w-3 text-green-500" />
				<span class="text-green-500">{trend}</span>
			{:else}
				<TrendingDown class="h-3 w-3 text-red-500" />
				<span class="text-red-500">{trend}</span>
			{/if}
		</div>
	{/if}
</div>
