<script lang="ts">
	import { CheckCircle, XCircle, AlertTriangle, HelpCircle, Database, Server, Activity, Layers, ArrowRight } from 'lucide-svelte';

	interface StageStatus {
		status: string;
		label: string;
	}

	interface Throughput {
		total_rows_per_second: number;
		initial_load: {
			rows_per_second: number;
			active_jobs: number;
			total_rows_processed: number;
		};
		cdc: {
			rows_per_second: number;
			active_jobs: number;
			total_events_processed: number;
		};
	}

	interface PipelineData {
		stages: {
			source: StageStatus;
			kafka_connect: StageStatus;
			kafka: StageStatus;
			config_db: StageStatus;
		};
		lag: Record<string, number>;
		throughput: Throughput;
		timestamp: string;
	}

	export let data: PipelineData | null = null;

	// Pipeline stages in order: AS/400 Source -> Kafka Connect -> Kafka (end of pipeline for 400Stream)
	$: stages = data ? [
		{ key: 'source', ...data.stages.source, icon: Server },
		{ key: 'kafka_connect', ...data.stages.kafka_connect, icon: Activity },
		{ key: 'kafka', ...data.stages.kafka, icon: Layers },
	] : [];

	$: configDb = data?.stages.config_db;
	$: throughput = data?.throughput;
	$: lag = data?.lag || {};

	// Check if flow should animate (all stages healthy)
	$: isFlowing = stages.length > 0 && stages.every(s => isHealthy(s.status));

	// Find the first failed stage index (flow stops here)
	$: failedIndex = stages.findIndex(s => isFailed(s.status));

	function isHealthy(status: string): boolean {
		return ['online', 'connected', 'running', 'idle'].includes(status);
	}

	function isFailed(status: string): boolean {
		return ['offline', 'disconnected', 'failed', 'error'].includes(status);
	}

	function getStatusColor(status: string): string {
		if (isHealthy(status)) return 'text-emerald-500';
		if (isFailed(status)) return 'text-red-500';
		if (status === 'unknown') return 'text-gray-500';
		return 'text-yellow-500';
	}

	function getDotClass(status: string): string {
		if (isHealthy(status)) return 'bg-emerald-500 shadow-emerald-500/50';
		if (isFailed(status)) return 'bg-red-500 shadow-red-500/50';
		if (status === 'unknown') return 'bg-gray-500 shadow-gray-500/30';
		return 'bg-yellow-500 shadow-yellow-500/50';
	}

	function getBorderClass(status: string): string {
		if (isHealthy(status)) return 'border-emerald-500/30';
		if (isFailed(status)) return 'border-red-500/30';
		if (status === 'unknown') return 'border-border border-dashed';
		return 'border-yellow-500/30';
	}

	function formatRate(value: number): string {
		if (value < 1) return '0';
		if (value < 1000) return Math.round(value).toString();
		if (value < 1000000) return (value / 1000).toFixed(1) + 'K';
		return (value / 1000000).toFixed(1) + 'M';
	}

	function formatTotal(value: number): string {
		if (value < 1000) return value.toString();
		if (value < 1000000) return (value / 1000).toFixed(1) + 'K';
		if (value < 1000000000) return (value / 1000000).toFixed(1) + 'M';
		return (value / 1000000000).toFixed(1) + 'B';
	}

	function getLagBetween(fromIndex: number): number | null {
		if (fromIndex === 0 && lag.source_to_kafka_ms) return lag.source_to_kafka_ms;
		return null;
	}

	function formatLag(ms: number): string {
		if (ms < 1000) return ms + 'ms';
		if (ms < 60000) return (ms / 1000).toFixed(1) + 's';
		return (ms / 60000).toFixed(1) + 'm';
	}

	function shouldAnimate(index: number): boolean {
		if (!isFlowing && failedIndex >= 0 && index >= failedIndex) return false;
		return stages[index] && stages[index + 1] && isHealthy(stages[index].status) && isHealthy(stages[index + 1].status);
	}

	$: ilPercent = throughput && throughput.total_rows_per_second > 0
		? (throughput.initial_load.rows_per_second / throughput.total_rows_per_second) * 100
		: 0;
	$: cdcPercent = throughput && throughput.total_rows_per_second > 0
		? (throughput.cdc.rows_per_second / throughput.total_rows_per_second) * 100
		: 0;
</script>

<div class="space-y-4">
	<!-- Config DB (separate, not in data flow) -->
	{#if configDb}
		<div class="flex items-center gap-2 text-xs text-muted-foreground mb-2">
			<Database class="h-3.5 w-3.5" />
			<span>Config DB:</span>
			<div class="flex items-center gap-1.5">
				<div class="h-2 w-2 rounded-full shadow-sm {getDotClass(configDb.status)}"></div>
				<span class="capitalize {getStatusColor(configDb.status)}">{configDb.status}</span>
			</div>
		</div>
	{/if}

	<!-- Desktop: Horizontal flow -->
	<div class="hidden md:block">
		<div class="flex items-center gap-0">
			{#each stages as stage, i}
				<!-- Node -->
				<div class="flex-1 min-w-0">
					<div class="rounded-lg border bg-card p-3 {getBorderClass(stage.status)} transition-colors">
						<div class="flex items-center gap-2 mb-2">
							<svelte:component this={stage.icon} class="h-4 w-4 {getStatusColor(stage.status)} flex-shrink-0" />
							<span class="text-xs font-medium text-foreground truncate">{stage.label}</span>
						</div>
						<div class="flex items-center gap-1.5">
							<div class="h-2.5 w-2.5 rounded-full shadow-sm {getDotClass(stage.status)}"
								class:animate-pulse={isFailed(stage.status)}
							></div>
							<span class="text-xs capitalize {getStatusColor(stage.status)}">{stage.status}</span>
						</div>
					</div>
				</div>

				<!-- Arrow between nodes -->
				{#if i < stages.length - 1}
					<div class="flex flex-col items-center justify-center px-1 flex-shrink-0 w-12 relative">
						{#if getLagBetween(i) !== null}
							<span class="text-[10px] text-yellow-500 font-medium whitespace-nowrap mb-0.5">
								{formatLag(getLagBetween(i) || 0)} lag
							</span>
						{/if}
						<div class="relative w-full h-5 flex items-center justify-center">
							<div class="absolute inset-x-0 top-1/2 h-px bg-border"></div>
							{#if shouldAnimate(i)}
								<div class="flow-particle absolute h-1.5 w-1.5 rounded-full bg-primary" style="animation-delay: {i * 0.4}s"></div>
								<div class="flow-particle absolute h-1.5 w-1.5 rounded-full bg-primary" style="animation-delay: {i * 0.4 + 1}s"></div>
							{/if}
							<ArrowRight class="h-3.5 w-3.5 text-border absolute right-0" />
						</div>
					</div>
				{/if}
			{/each}
		</div>
	</div>

	<!-- Mobile: Vertical flow -->
	<div class="md:hidden space-y-1">
		{#each stages as stage, i}
			<div class="rounded-lg border bg-card p-3 {getBorderClass(stage.status)} transition-colors">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2">
						<svelte:component this={stage.icon} class="h-4 w-4 {getStatusColor(stage.status)}" />
						<span class="text-sm font-medium text-foreground">{stage.label}</span>
					</div>
					<div class="flex items-center gap-1.5">
						<div class="h-2.5 w-2.5 rounded-full shadow-sm {getDotClass(stage.status)}"
							class:animate-pulse={isFailed(stage.status)}
						></div>
						<span class="text-xs capitalize {getStatusColor(stage.status)}">{stage.status}</span>
					</div>
				</div>
			</div>
			{#if i < stages.length - 1}
				<div class="flex justify-center py-0.5 relative">
					{#if getLagBetween(i) !== null}
						<span class="absolute right-4 text-[10px] text-yellow-500 font-medium">
							{formatLag(getLagBetween(i) || 0)} lag
						</span>
					{/if}
					<div class="w-px h-4 bg-border relative">
						{#if shouldAnimate(i)}
							<div class="flow-particle-v absolute w-1.5 h-1.5 rounded-full bg-primary left-1/2 -translate-x-1/2" style="animation-delay: {i * 0.3}s"></div>
						{/if}
					</div>
				</div>
			{/if}
		{/each}
	</div>

	<!-- Throughput Bar -->
	{#if throughput}
		<div class="rounded-lg border border-border bg-card p-4">
			<div class="flex items-center justify-between mb-3">
				<span class="text-sm font-medium text-foreground">Pipeline Throughput</span>
				<span class="text-lg font-bold text-foreground">{formatRate(throughput.total_rows_per_second)}/s</span>
			</div>

			<div class="h-3 w-full rounded-full bg-muted overflow-hidden flex">
				{#if ilPercent > 0}
					<div
						class="h-full bg-blue-500 transition-all duration-500"
						style="width: {ilPercent}%"
					></div>
				{/if}
				{#if cdcPercent > 0}
					<div
						class="h-full bg-emerald-500 transition-all duration-500"
						style="width: {cdcPercent}%"
					></div>
				{/if}
			</div>

			<div class="flex items-center justify-between mt-2.5 text-xs">
				<div class="flex items-center gap-4">
					<div class="flex items-center gap-1.5">
						<div class="h-2.5 w-2.5 rounded-sm bg-blue-500"></div>
						<span class="text-muted-foreground">Initial Load</span>
						<span class="font-medium text-foreground">{formatRate(throughput.initial_load.rows_per_second)}/s</span>
						{#if throughput.initial_load.active_jobs > 0}
							<span class="text-muted-foreground">({throughput.initial_load.active_jobs} jobs)</span>
						{/if}
					</div>
					<div class="flex items-center gap-1.5">
						<div class="h-2.5 w-2.5 rounded-sm bg-emerald-500"></div>
						<span class="text-muted-foreground">CDC</span>
						<span class="font-medium text-foreground">{formatRate(throughput.cdc.rows_per_second)}/s</span>
						{#if throughput.cdc.active_jobs > 0}
							<span class="text-muted-foreground">({throughput.cdc.active_jobs} jobs)</span>
						{/if}
					</div>
				</div>
				<div class="text-muted-foreground">
					Total: {formatTotal(throughput.initial_load.total_rows_processed + throughput.cdc.total_events_processed)} rows
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	@keyframes flowRight {
		0% { left: 0; opacity: 0; }
		10% { opacity: 1; }
		90% { opacity: 1; }
		100% { left: calc(100% - 6px); opacity: 0; }
	}

	@keyframes flowDown {
		0% { top: 0; opacity: 0; }
		10% { opacity: 1; }
		90% { opacity: 1; }
		100% { top: calc(100% - 6px); opacity: 0; }
	}

	.flow-particle {
		animation: flowRight 2s ease-in-out infinite;
	}

	.flow-particle-v {
		animation: flowDown 1.5s ease-in-out infinite;
	}

	@media (prefers-reduced-motion: reduce) {
		.flow-particle,
		.flow-particle-v {
			animation: none;
			display: none;
		}
	}
</style>
