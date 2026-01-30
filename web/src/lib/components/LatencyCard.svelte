<script lang="ts">
	import { Clock } from 'lucide-svelte';

	export let networkLagMs: number = 0;
	export let processLagMs: number = 0;
	export let totalLagMs: number = 0;
	export let threshold: number = 5000; // 5 seconds

	$: networkLag = formatLag(networkLagMs);
	$: processLag = formatLag(processLagMs);
	$: totalLag = formatLag(totalLagMs);

	$: lagPercent = Math.min((totalLagMs / threshold) * 100, 100);
	$: lagStatus = totalLagMs < 5000 ? 'good' : totalLagMs < 30000 ? 'warning' : 'critical';

	function formatLag(lagMs: number): string {
		if (lagMs === 0) return '-';
		if (lagMs < 1000) return `${lagMs}ms`;
		if (lagMs < 60000) return `${(lagMs / 1000).toFixed(1)}s`;
		return `${(lagMs / 60000).toFixed(1)}m`;
	}

	$: statusColor = {
		good: 'text-emerald-500',
		warning: 'text-yellow-500',
		critical: 'text-red-500'
	}[lagStatus];

	$: barColor = {
		good: 'bg-emerald-500',
		warning: 'bg-yellow-500',
		critical: 'bg-red-500'
	}[lagStatus];

	$: statusText = {
		good: 'Within threshold',
		warning: 'Above threshold',
		critical: 'Critical lag'
	}[lagStatus];
</script>

<div class="rounded-lg border border-border bg-card p-6">
	<div class="flex items-center justify-between">
		<span class="text-sm font-medium text-muted-foreground">Replication Latency</span>
		<div class="flex h-10 w-10 items-center justify-center rounded-md bg-primary/10 text-primary">
			<Clock class="h-5 w-5" />
		</div>
	</div>

	<div class="mt-3">
		<span class="text-3xl font-bold {statusColor}">{totalLag}</span>
		<span class="ml-2 text-sm text-muted-foreground">total</span>
	</div>

	<!-- Latency breakdown -->
	<div class="mt-3 space-y-1.5">
		<div class="flex items-center justify-between text-xs">
			<span class="text-muted-foreground">Network</span>
			<span class="font-medium text-foreground">{networkLag}</span>
		</div>
		<div class="flex items-center justify-between text-xs">
			<span class="text-muted-foreground">Processing</span>
			<span class="font-medium text-foreground">{processLag}</span>
		</div>
	</div>

	<!-- Progress bar showing lag vs threshold -->
	<div class="mt-3">
		<div class="flex items-center justify-between text-xs mb-1">
			<span class="text-muted-foreground">{statusText}</span>
			<span class="text-muted-foreground">{formatLag(threshold)} threshold</span>
		</div>
		<div class="h-1.5 w-full rounded-full bg-muted">
			<div
				class="h-1.5 rounded-full {barColor} transition-all duration-300"
				style="width: {lagPercent}%"
			/>
		</div>
	</div>
</div>
