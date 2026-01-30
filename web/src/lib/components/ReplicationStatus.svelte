<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/utils/api';
	import { RefreshCw } from 'lucide-svelte';

	interface CDCJob {
		id: string;
		name: string;
		status: string;
		lag_ms?: number;
		last_event_at?: string;
		error_message?: string;
	}

	interface TableStatus {
		name: string;
		status: 'synced' | 'warning' | 'error' | 'stopped';
		lag: string;
		lastSync: string;
		errorMessage?: string;
	}

	let tables: TableStatus[] = [];
	let loading = true;
	let refreshInterval: ReturnType<typeof setInterval> | null = null;

	onMount(async () => {
		await loadStatus();
		refreshInterval = setInterval(loadStatus, 5000);
	});

	onDestroy(() => {
		if (refreshInterval) {
			clearInterval(refreshInterval);
		}
	});

	async function loadStatus() {
		try {
			const response = await api.get<{ success: boolean; data: CDCJob[] }>('/cdc-jobs');
			if (response.success) {
				tables = (response.data || []).map(job => {
					let status: TableStatus['status'] = 'stopped';
					let lag = 'N/A';
					let lastSync = '';

					if (job.status === 'running') {
						if (job.lag_ms !== undefined) {
							lag = formatLag(job.lag_ms);
							if (job.lag_ms < 5000) {
								status = 'synced';
							} else if (job.lag_ms < 30000) {
								status = 'warning';
							} else {
								status = 'error';
							}
						} else {
							status = 'synced';
						}
					} else if (job.status === 'error' || job.error_message) {
						status = 'error';
					}

					if (job.last_event_at) {
						lastSync = formatLastSync(job.last_event_at);
					}

					return {
						name: job.name,
						status,
						lag,
						lastSync,
						errorMessage: job.error_message
					};
				});
			}
		} catch (err) {
			console.error('Failed to load replication status:', err);
		} finally {
			loading = false;
		}
	}

	function formatLag(lagMs: number): string {
		if (lagMs < 1000) return `${lagMs}ms`;
		if (lagMs < 60000) return `${(lagMs / 1000).toFixed(1)}s`;
		return `${(lagMs / 60000).toFixed(1)}m`;
	}

	function formatLastSync(dateStr: string): string {
		const diff = Date.now() - new Date(dateStr).getTime();
		if (diff < 1000) return 'just now';
		if (diff < 60000) return `${Math.floor(diff / 1000)}s ago`;
		if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`;
		return `${Math.floor(diff / 3600000)}h ago`;
	}

	function getStatusColor(status: string): string {
		switch (status) {
			case 'synced':
				return 'bg-green-500';
			case 'warning':
				return 'bg-yellow-500';
			case 'error':
				return 'bg-red-500';
			default:
				return 'bg-gray-500';
		}
	}

	function getStatusLabel(status: string): string {
		switch (status) {
			case 'synced':
				return 'Synced';
			case 'warning':
				return 'High Lag';
			case 'error':
				return 'Error';
			case 'stopped':
				return 'Stopped';
			default:
				return 'Unknown';
		}
	}

	function getStatusBadgeClass(status: string): string {
		switch (status) {
			case 'synced':
				return 'bg-green-500/10 text-green-500';
			case 'warning':
				return 'bg-yellow-500/10 text-yellow-500';
			case 'error':
				return 'bg-red-500/10 text-red-500';
			default:
				return 'bg-gray-500/10 text-gray-500';
		}
	}
</script>

<div class="space-y-3">
	{#if loading}
		<div class="flex items-center justify-center py-4">
			<RefreshCw class="h-5 w-5 animate-spin text-muted-foreground" />
		</div>
	{:else if tables.length === 0}
		<div class="py-4 text-center text-sm text-muted-foreground">
			No replication jobs configured
		</div>
	{:else}
		{#each tables as table}
			<div
				class="flex items-center justify-between rounded-md border border-border bg-background p-3"
			>
				<div class="flex items-center gap-3">
					<div class="h-2 w-2 rounded-full {getStatusColor(table.status)}" />
					<div>
						<span class="font-medium text-foreground">{table.name}</span>
						{#if table.errorMessage}
							<p class="text-xs text-destructive">{table.errorMessage}</p>
						{/if}
					</div>
				</div>
				<div class="flex items-center gap-4 text-right">
					<div>
						<span class="text-sm text-muted-foreground">Lag: {table.lag}</span>
						{#if table.lastSync}
							<p class="text-xs text-muted-foreground">Last: {table.lastSync}</p>
						{/if}
					</div>
					<span
						class="rounded-full px-2 py-0.5 text-xs {getStatusBadgeClass(table.status)}"
					>
						{getStatusLabel(table.status)}
					</span>
				</div>
			</div>
		{/each}
	{/if}
</div>
