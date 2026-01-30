<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { 
		RefreshCw, Activity, Database, CheckCircle, XCircle, AlertTriangle, 
		Clock, Server, Zap, Eye, Settings, Bell, BellOff, Download, 
		ChevronDown, X, Play, Pause, ExternalLink
	} from 'lucide-svelte';
	import { api } from '$lib/utils/api';
	import { goto } from '$app/navigation';
	import LatencyCard from '$lib/components/LatencyCard.svelte';
	import DataFlowDiagram from '$lib/components/DataFlowDiagram.svelte';

	interface HealthData {
		status: string;
		database: string;
		kafka: string;
		kafka_connect: string;
		debezium?: string;
		connectors?: {
			source: { total: number; running: number; failed: number; paused: number; names: string[] };
		};
		last_heartbeat?: string;
	}

	interface JobsStatus {
		running: number;
		stopped: number;
		failed: number;
		paused: number;
	}

	interface DashboardStats {
		active_jobs: number;
		total_mappings: number;
		pending_loads: number;
		active_alerts: number;
		avg_latency_ms: number;
		records_per_min: number;
		network_lag_ms?: number;
		process_lag_ms?: number;
	}

	interface CDCJob {
		id: string;
		name: string;
		status: string;
		lag_ms?: number;
		rate?: number;
		errors?: number;
		tables_count?: number;
		last_event_at?: string;
	}

	interface ThroughputPoint {
		timestamp: string;
		records: number;
	}

	interface Alert {
		id: string;
		type: string;
		severity: string;
		message: string;
		job_id?: string;
		job_name?: string;
		current_value?: number;
		threshold_value?: number;
		created_at: string;
		duration_seconds?: number;
	}

	interface AlertSettings {
		latency_enabled: boolean;
		latency_warning_threshold: number;
		latency_critical_threshold: number;
		error_enabled: boolean;
		error_threshold: number;
		notification_email: string;
		notification_slack: string;
	}

	let health: HealthData | null = null;
	let jobsStatus: JobsStatus | null = null;
	let stats: DashboardStats | null = null;
	let cdcJobs: CDCJob[] = [];
	let throughputData: ThroughputPoint[] = [];
	let alerts: Alert[] = [];
	let alertSettings: AlertSettings | null = null;
	let pipelineData: any = null;
	
	let loading = true;
	let error = '';
	let autoRefresh = true;
	let refreshInterval: ReturnType<typeof setInterval> | null = null;
	let lastRefresh = new Date();
	let selectedTimeframe = '1h';
	
	// Modals
	let showSettingsModal = false;
	let showJobDetailModal = false;
	let selectedJob: CDCJob | null = null;
	let jobDetail: any = null;
	let jobFilter = 'all';

	// Calculate latency breakdown from CDC jobs
	$: networkLagMs = stats?.network_lag_ms || Math.round((stats?.avg_latency_ms || 0) * 0.3);
	$: processLagMs = stats?.process_lag_ms || Math.round((stats?.avg_latency_ms || 0) * 0.7);
	$: totalLagMs = stats?.avg_latency_ms || 0;

	// Per-table lag breakdown
	$: lagBreakdown = cdcJobs
		.filter(j => j.status === 'running' && j.lag_ms !== undefined)
		.sort((a, b) => (b.lag_ms || 0) - (a.lag_ms || 0))
		.slice(0, 5);

	// Filtered jobs based on filter
	$: filteredJobs = jobFilter === 'all' 
		? cdcJobs 
		: cdcJobs.filter(j => j.status === jobFilter);

	// Chart dimensions
	$: chartData = throughputData.map((d, i) => ({
		x: i,
		y: d.records,
		timestamp: d.timestamp
	}));

	$: maxThroughput = Math.max(...throughputData.map(d => d.records), 1);

	onMount(async () => {
		await loadData();
		if (autoRefresh) {
			refreshInterval = setInterval(loadData, 10000); // 10 second refresh per spec
		}
	});

	onDestroy(() => {
		if (refreshInterval) {
			clearInterval(refreshInterval);
		}
	});

	async function loadData() {
		try {
			const [healthRes, jobsRes, statsRes, cdcRes, throughputRes, alertsRes, settingsRes, pipelineRes] = await Promise.all([
				api.get<{ success: boolean; data: HealthData }>('/monitoring/health').catch(() => null),
				api.get<{ success: boolean; data: JobsStatus }>('/monitoring/jobs-status').catch(() => null),
				api.get<{ success: boolean; data: DashboardStats }>('/dashboard/stats').catch(() => null),
				api.get<{ success: boolean; data: CDCJob[] }>('/monitoring/jobs').catch(() => null),
				api.get<{ success: boolean; data: ThroughputPoint[] }>(`/monitoring/throughput?timeframe=${selectedTimeframe}`).catch(() => null),
				api.get<{ success: boolean; data: Alert[]; total: number }>('/alerts').catch(() => null),
				api.get<{ success: boolean; data: AlertSettings }>('/alerts/settings').catch(() => null),
				api.get<{ success: boolean; data: any }>('/monitoring/pipeline-health').catch(() => null)
			]);

			if (healthRes?.success) health = healthRes.data;
			if (jobsRes?.success) jobsStatus = jobsRes.data;
			if (statsRes?.success) stats = statsRes.data;
			if (cdcRes?.success) cdcJobs = cdcRes.data || [];
			if (throughputRes?.success) throughputData = throughputRes.data || [];
			if (alertsRes?.success) alerts = alertsRes.data || [];
			if (settingsRes?.success) alertSettings = settingsRes.data;
			if (pipelineRes?.success) pipelineData = pipelineRes.data;
			
			error = '';
			lastRefresh = new Date();
		} catch (err: any) {
			error = err.message || 'Failed to load monitoring data';
		} finally {
			loading = false;
		}
	}

	async function loadThroughput() {
		try {
			const res = await api.get<{ success: boolean; data: ThroughputPoint[] }>(`/monitoring/throughput?timeframe=${selectedTimeframe}`);
			if (res?.success) throughputData = res.data || [];
		} catch (err) {
			console.error('Failed to load throughput data:', err);
		}
	}

	function toggleAutoRefresh() {
		autoRefresh = !autoRefresh;
		if (autoRefresh) {
			refreshInterval = setInterval(loadData, 10000);
		} else if (refreshInterval) {
			clearInterval(refreshInterval);
			refreshInterval = null;
		}
	}

	function selectTimeframe(tf: string) {
		selectedTimeframe = tf;
		loadThroughput();
	}

	async function viewJobDetail(job: CDCJob) {
		selectedJob = job;
		showJobDetailModal = true;
		try {
			const res = await api.get<{ success: boolean; data: any }>(`/monitoring/jobs/${job.id}`);
			if (res?.success) jobDetail = res.data;
		} catch (err) {
			console.error('Failed to load job detail:', err);
		}
	}

	async function acknowledgeAlert(alertId: string) {
		try {
			await api.post(`/alerts/${alertId}/acknowledge`, {});
			alerts = alerts.filter(a => a.id !== alertId);
		} catch (err) {
			console.error('Failed to acknowledge alert:', err);
		}
	}

	async function snoozeAlert(alertId: string, duration: string) {
		try {
			await api.post(`/alerts/${alertId}/snooze`, { duration });
			alerts = alerts.filter(a => a.id !== alertId);
		} catch (err) {
			console.error('Failed to snooze alert:', err);
		}
	}

	async function saveAlertSettings() {
		if (!alertSettings) return;
		try {
			await api.put('/alerts/settings', alertSettings);
			showSettingsModal = false;
		} catch (err) {
			console.error('Failed to save alert settings:', err);
		}
	}

	function exportMetrics() {
		// Generate CSV of current metrics
		const headers = ['Job Name', 'Status', 'Latency (ms)', 'Rate (rec/s)', 'Errors', 'Tables', 'Last Event'];
		const rows = cdcJobs.map(j => [
			j.name,
			j.status,
			j.lag_ms || 0,
			j.rate || 0,
			j.errors || 0,
			j.tables_count || 0,
			j.last_event_at || ''
		]);

		const csv = [headers.join(','), ...rows.map(r => r.join(','))].join('\n');
		const blob = new Blob([csv], { type: 'text/csv' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `metrics-${new Date().toISOString().slice(0, 10)}.csv`;
		a.click();
		URL.revokeObjectURL(url);
	}

	function getStatusIcon(status: string) {
		if (status === 'healthy' || status === 'connected' || status === 'online' || status === 'running') {
			return CheckCircle;
		}
		if (status === 'error' || status === 'disconnected' || status === 'offline' || status === 'failed') {
			return XCircle;
		}
		return AlertTriangle;
	}

	function getStatusColor(status: string): string {
		if (status === 'healthy' || status === 'connected' || status === 'online' || status === 'running') {
			return 'text-emerald-500';
		}
		if (status === 'error' || status === 'disconnected' || status === 'offline' || status === 'failed') {
			return 'text-red-500';
		}
		return 'text-yellow-500';
	}

	function getStatusBadgeClass(status: string): string {
		if (status === 'running') return 'bg-emerald-500/10 text-emerald-500';
		if (status === 'paused') return 'bg-yellow-500/10 text-yellow-500';
		if (status === 'error' || status === 'failed') return 'bg-red-500/10 text-red-500';
		return 'bg-gray-500/10 text-gray-500';
	}

	function formatLag(lagMs: number): string {
		if (lagMs < 1000) return `${lagMs}ms`;
		if (lagMs < 60000) return `${(lagMs / 1000).toFixed(1)}s`;
		return `${(lagMs / 60000).toFixed(1)}m`;
	}

	function getLagColor(lagMs: number): string {
		if (lagMs < 5000) return 'text-emerald-500';
		if (lagMs < 30000) return 'text-yellow-500';
		return 'text-red-500';
	}

	function formatLastEvent(dateStr?: string): string {
		if (!dateStr) return 'N/A';
		const diff = Date.now() - new Date(dateStr).getTime();
		if (diff < 1000) return 'just now';
		if (diff < 60000) return `${Math.floor(diff / 1000)}s ago`;
		if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`;
		return `${Math.floor(diff / 3600000)}h ago`;
	}

	function formatDuration(seconds: number): string {
		if (seconds < 60) return `${Math.floor(seconds)}s`;
		if (seconds < 3600) return `${Math.floor(seconds / 60)}m`;
		return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`;
	}

	function getRefreshTime(): string {
		const diff = Date.now() - lastRefresh.getTime();
		if (diff < 10000) return 'just now';
		if (diff < 60000) return `${Math.floor(diff / 1000)}s ago`;
		return `${Math.floor(diff / 60000)}m ago`;
	}

	function formatTime(timestamp: string): string {
		return new Date(timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
	}

	function getSeverityClass(severity: string): string {
		if (severity === 'critical') return 'border-red-500 bg-red-500/5';
		if (severity === 'warning') return 'border-yellow-500 bg-yellow-500/5';
		return 'border-blue-500 bg-blue-500/5';
	}

	function getSeverityIcon(severity: string): string {
		if (severity === 'critical') return '🔴';
		if (severity === 'warning') return '🟡';
		return '🔵';
	}
</script>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold text-foreground">System Monitoring</h1>
			<p class="text-muted-foreground">Real-time system health and performance metrics</p>
		</div>
		<div class="flex items-center gap-3">
			<span class="text-xs text-muted-foreground">Updated {getRefreshTime()}</span>
			<button
				class="flex items-center gap-2 rounded-md border px-3 py-2 text-sm transition-colors {autoRefresh ? 'border-emerald-500 text-emerald-500 hover:bg-emerald-500/10' : 'border-border text-muted-foreground hover:bg-muted'}"
				on:click={toggleAutoRefresh}
			>
				{#if autoRefresh}
					<Bell class="h-4 w-4" />
					Live
				{:else}
					<BellOff class="h-4 w-4" />
					Paused
				{/if}
			</button>
			<button
				class="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-sm text-foreground hover:bg-muted transition-colors"
				on:click={() => showSettingsModal = true}
			>
				<Settings class="h-4 w-4" />
				Settings
			</button>
			<button
				class="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-sm text-foreground hover:bg-muted transition-colors"
				on:click={loadData}
			>
				<RefreshCw class="h-4 w-4" />
				Refresh
			</button>
		</div>
	</div>

	{#if error}
		<div class="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
			{error}
		</div>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<RefreshCw class="h-6 w-6 animate-spin text-muted-foreground" />
		</div>
	{:else}
		<!-- Stats Cards Row -->
		<div class="grid gap-4 md:grid-cols-4">
			<!-- Active Jobs -->
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm font-medium text-muted-foreground">Active Jobs</span>
					<div class="flex h-8 w-8 items-center justify-center rounded-md {(jobsStatus?.failed || 0) > 0 ? 'bg-red-500/10 text-red-500' : 'bg-emerald-500/10 text-emerald-500'}">
						<Activity class="h-4 w-4" />
					</div>
				</div>
				<div class="mt-2">
					<span class="text-2xl font-bold text-foreground">{jobsStatus?.running || 0}</span>
					<span class="text-sm text-muted-foreground ml-1">/ {(jobsStatus?.running || 0) + (jobsStatus?.stopped || 0) + (jobsStatus?.paused || 0)}</span>
				</div>
				<p class="mt-1 text-xs {(jobsStatus?.failed || 0) > 0 ? 'text-red-500' : 'text-emerald-500'}">
					{(jobsStatus?.failed || 0) > 0 ? `🔴 ${jobsStatus?.failed} errors` : '🟢 All OK'}
				</p>
			</div>

			<!-- Avg Latency -->
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm font-medium text-muted-foreground">Avg Latency</span>
					<div class="flex h-8 w-8 items-center justify-center rounded-md {totalLagMs < 5000 ? 'bg-emerald-500/10 text-emerald-500' : totalLagMs < 30000 ? 'bg-yellow-500/10 text-yellow-500' : 'bg-red-500/10 text-red-500'}">
						<Clock class="h-4 w-4" />
					</div>
				</div>
				<div class="mt-2">
					<span class="text-2xl font-bold {getLagColor(totalLagMs)}">{formatLag(totalLagMs)}</span>
				</div>
				<p class="mt-1 text-xs {totalLagMs < 5000 ? 'text-emerald-500' : totalLagMs < 30000 ? 'text-yellow-500' : 'text-red-500'}">
					{totalLagMs < 5000 ? '🟢 Good' : totalLagMs < 30000 ? '🟡 Warning' : '🔴 Critical'}
				</p>
			</div>

			<!-- Throughput -->
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm font-medium text-muted-foreground">Throughput</span>
					<div class="flex h-8 w-8 items-center justify-center rounded-md bg-primary/10 text-primary">
						<Zap class="h-4 w-4" />
					</div>
				</div>
				<div class="mt-2">
					<span class="text-2xl font-bold text-foreground">
						{stats?.records_per_min ? (stats.records_per_min / 60).toFixed(0) : '0'}
					</span>
					<span class="text-sm text-muted-foreground ml-1">/s</span>
				</div>
				<p class="mt-1 text-xs text-emerald-500">🟢 Normal</p>
			</div>

			<!-- Errors -->
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm font-medium text-muted-foreground">Errors (1h)</span>
					<div class="flex h-8 w-8 items-center justify-center rounded-md {alerts.length > 5 ? 'bg-red-500/10 text-red-500' : alerts.length > 0 ? 'bg-yellow-500/10 text-yellow-500' : 'bg-emerald-500/10 text-emerald-500'}">
						<AlertTriangle class="h-4 w-4" />
					</div>
				</div>
				<div class="mt-2">
					<span class="text-2xl font-bold {alerts.length > 5 ? 'text-red-500' : alerts.length > 0 ? 'text-yellow-500' : 'text-foreground'}">
						{alerts.length}
					</span>
				</div>
				<p class="mt-1 text-xs {alerts.length > 5 ? 'text-red-500' : alerts.length > 0 ? 'text-yellow-500' : 'text-emerald-500'}">
					{alerts.length > 5 ? '🔴 Check' : alerts.length > 0 ? '🟡 Warning' : '🟢 OK'}
				</p>
			</div>
		</div>

		<!-- Infrastructure Health - Data Flow Diagram -->
		<div class="rounded-lg border border-border bg-card p-6">
			<h2 class="mb-4 flex items-center gap-2 text-lg font-semibold text-foreground">
				<Server class="h-5 w-5 text-primary" />
				Infrastructure Health
			</h2>

			{#if pipelineData}
				<DataFlowDiagram data={pipelineData} />
			{:else if health}
				<DataFlowDiagram data={{
					stages: {
						source: { status: 'unknown', label: 'AS/400 Source' },
						kafka_connect: { status: health.kafka_connect || health.debezium || 'unknown', label: 'Kafka Connect' },
						kafka: { status: health.kafka, label: 'Kafka' },
						config_db: { status: health.database, label: 'Config DB' },
					},
					lag: {},
					throughput: {
						total_rows_per_second: 0,
						initial_load: { rows_per_second: 0, active_jobs: 0, total_rows_processed: 0 },
						cdc: { rows_per_second: 0, active_jobs: 0, total_events_processed: 0 },
					},
					timestamp: health.last_heartbeat || new Date().toISOString(),
				}} />
			{:else}
				<p class="text-muted-foreground">Health data not available</p>
			{/if}
		</div>

		<!-- Throughput Chart -->
		<div class="rounded-lg border border-border bg-card p-6">
			<div class="flex items-center justify-between mb-4">
				<h2 class="flex items-center gap-2 text-lg font-semibold text-foreground">
					📊 Throughput
				</h2>
				<div class="flex items-center gap-2">
					{#each ['1h', '6h', '24h', '7d'] as tf}
						<button
							class="px-3 py-1 text-sm rounded-md transition-colors {selectedTimeframe === tf ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground hover:bg-muted/80'}"
							on:click={() => selectTimeframe(tf)}
						>
							{tf}
						</button>
					{/each}
				</div>
			</div>

			{#if throughputData.length > 0}
				<div class="h-48 relative">
					<!-- Y-axis labels -->
					<div class="absolute left-0 top-0 bottom-6 w-12 flex flex-col justify-between text-xs text-muted-foreground">
						<span>{maxThroughput}</span>
						<span>{Math.round(maxThroughput / 2)}</span>
						<span>0</span>
					</div>
					
					<!-- Chart area -->
					<div class="ml-14 h-full relative border-l border-b border-border">
						<svg class="w-full h-full" preserveAspectRatio="none">
							<!-- Grid lines -->
							<line x1="0" y1="50%" x2="100%" y2="50%" stroke="currentColor" stroke-opacity="0.1" />
							
							<!-- Area fill -->
							<path
								d="M 0 {100} {chartData.map((d, i) => `L ${(i / (chartData.length - 1)) * 100}% ${100 - (d.y / maxThroughput) * 100}%`).join(' ')} L 100% 100% Z"
								fill="currentColor"
								class="text-primary/10"
							/>
							
							<!-- Line -->
							<path
								d="M {chartData.map((d, i) => `${(i / (chartData.length - 1)) * 100}% ${100 - (d.y / maxThroughput) * 100}%`).join(' L ')}"
								fill="none"
								stroke="currentColor"
								stroke-width="2"
								class="text-primary"
							/>
						</svg>
					</div>
					
					<!-- X-axis labels -->
					<div class="ml-14 flex justify-between text-xs text-muted-foreground mt-1">
						{#if throughputData.length > 0}
							<span>{formatTime(throughputData[0].timestamp)}</span>
							<span>{formatTime(throughputData[Math.floor(throughputData.length / 2)].timestamp)}</span>
							<span>{formatTime(throughputData[throughputData.length - 1].timestamp)}</span>
						{/if}
					</div>
				</div>
			{:else}
				<div class="h-48 flex items-center justify-center text-muted-foreground">
					No throughput data available
				</div>
			{/if}
		</div>

		<!-- Job Metrics Table -->
		<div class="rounded-lg border border-border bg-card p-6">
			<div class="flex items-center justify-between mb-4">
				<h2 class="flex items-center gap-2 text-lg font-semibold text-foreground">
					<Activity class="h-5 w-5 text-primary" />
					Job Metrics
				</h2>
				<div class="flex items-center gap-3">
					<select
						bind:value={jobFilter}
						class="rounded-md border border-border bg-background px-3 py-1.5 text-sm text-foreground"
					>
						<option value="all">All Jobs</option>
						<option value="running">Running</option>
						<option value="paused">Paused</option>
						<option value="stopped">Stopped</option>
						<option value="error">Error</option>
					</select>
					<button
						class="flex items-center gap-2 rounded-md border border-border px-3 py-1.5 text-sm text-foreground hover:bg-muted transition-colors"
						on:click={exportMetrics}
					>
						<Download class="h-4 w-4" />
						Export
					</button>
				</div>
			</div>

			{#if filteredJobs.length > 0}
				<div class="overflow-x-auto">
					<table class="w-full">
						<thead>
							<tr class="border-b border-border text-left text-xs font-medium uppercase text-muted-foreground">
								<th class="pb-3 pr-4">Job</th>
								<th class="pb-3 pr-4">Status</th>
								<th class="pb-3 pr-4">Lag</th>
								<th class="pb-3 pr-4">Rate</th>
								<th class="pb-3 pr-4">Errors</th>
								<th class="pb-3 pr-4">Tables</th>
								<th class="pb-3 pr-4">Last Event</th>
								<th class="pb-3">Actions</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-border">
							{#each filteredJobs as job}
								<tr class="hover:bg-muted/30 transition-colors">
									<td class="py-3 pr-4 font-medium text-foreground">{job.name}</td>
									<td class="py-3 pr-4">
										<span class="inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium {getStatusBadgeClass(job.status)}">
											<svelte:component this={getStatusIcon(job.status)} class="h-3 w-3" />
											{job.status}
										</span>
									</td>
									<td class="py-3 pr-4">
										<span class="font-medium {getLagColor(job.lag_ms || 0)}">{formatLag(job.lag_ms || 0)}</span>
									</td>
									<td class="py-3 pr-4 text-foreground">{job.rate || 0}/s</td>
									<td class="py-3 pr-4">
										<span class="{(job.errors || 0) > 0 ? 'text-red-500 font-medium' : 'text-foreground'}">{job.errors || 0}</span>
									</td>
									<td class="py-3 pr-4 text-foreground">{job.tables_count || 0}</td>
									<td class="py-3 pr-4 text-sm text-muted-foreground">{formatLastEvent(job.last_event_at)}</td>
									<td class="py-3">
										<div class="flex items-center gap-2">
											<button
												class="flex items-center gap-1 rounded-md px-2 py-1 text-xs text-primary hover:bg-primary/10 transition-colors"
												on:click={() => viewJobDetail(job)}
											>
												<Eye class="h-3 w-3" />
												View
											</button>
											<button
												class="flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground hover:bg-muted transition-colors"
												on:click={() => goto(`/cdc?id=${job.id}`)}
											>
												<ExternalLink class="h-3 w-3" />
												Go to
											</button>
										</div>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{:else}
				<div class="text-center py-8 text-muted-foreground">
					{#if cdcJobs.length === 0}
						No CDC jobs found. <a href="/cdc" class="text-primary hover:underline">Create your first job</a>
					{:else}
						No jobs match the selected filter.
					{/if}
				</div>
			{/if}
		</div>

		<!-- Active Alerts -->
		{#if alerts.length > 0}
			<div class="rounded-lg border border-border bg-card p-6">
				<h2 class="mb-4 flex items-center gap-2 text-lg font-semibold text-foreground">
					🚨 Active Alerts
					<span class="rounded-full bg-red-500 px-2 py-0.5 text-xs text-white">{alerts.length}</span>
				</h2>

				<div class="space-y-3">
					{#each alerts as alert}
						<div class="rounded-md border-l-4 p-4 {getSeverityClass(alert.severity)}">
							<div class="flex items-start justify-between">
								<div class="flex-1">
									<div class="flex items-center gap-2">
										<span>{getSeverityIcon(alert.severity)}</span>
										<span class="font-medium text-foreground">
											{alert.type === 'latency' ? 'High Latency' : alert.type === 'error' ? 'Error Rate' : alert.type}:
										</span>
										<span class="text-muted-foreground">{alert.message}</span>
									</div>
									{#if alert.job_name}
										<p class="mt-1 text-sm text-muted-foreground">
											Job: {alert.job_name}
											{#if alert.current_value !== undefined && alert.threshold_value !== undefined}
												| Current: {alert.current_value} | Threshold: {alert.threshold_value}
											{/if}
										</p>
									{/if}
									<p class="mt-1 text-xs text-muted-foreground">
										Since: {formatLastEvent(alert.created_at)}
										{#if alert.duration_seconds}
											| Duration: {formatDuration(alert.duration_seconds)}
										{/if}
									</p>
								</div>
								<div class="flex items-center gap-2 ml-4">
									{#if alert.job_id}
										<button
											class="rounded-md px-2 py-1 text-xs text-primary hover:bg-primary/10 transition-colors"
											on:click={() => goto(`/cdc?id=${alert.job_id}`)}
										>
											View Job
										</button>
									{/if}
									<button
										class="rounded-md px-2 py-1 text-xs text-foreground hover:bg-muted transition-colors"
										on:click={() => acknowledgeAlert(alert.id)}
									>
										Acknowledge
									</button>
									<div class="relative group">
										<button
											class="rounded-md px-2 py-1 text-xs text-muted-foreground hover:bg-muted transition-colors flex items-center gap-1"
										>
											Snooze
											<ChevronDown class="h-3 w-3" />
										</button>
										<div class="absolute right-0 top-full mt-1 bg-card border border-border rounded-md shadow-lg opacity-0 group-hover:opacity-100 pointer-events-none group-hover:pointer-events-auto transition-opacity z-10">
											<button
												class="block w-full px-4 py-2 text-xs text-left hover:bg-muted"
												on:click={() => snoozeAlert(alert.id, '1h')}
											>
												1 hour
											</button>
											<button
												class="block w-full px-4 py-2 text-xs text-left hover:bg-muted"
												on:click={() => snoozeAlert(alert.id, '4h')}
											>
												4 hours
											</button>
											<button
												class="block w-full px-4 py-2 text-xs text-left hover:bg-muted"
												on:click={() => snoozeAlert(alert.id, '24h')}
											>
												24 hours
											</button>
										</div>
									</div>
								</div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Data Flow Cards -->
		<div class="grid gap-6 md:grid-cols-3">
			<LatencyCard
				networkLagMs={networkLagMs}
				processLagMs={processLagMs}
				totalLagMs={totalLagMs}
				threshold={5000}
			/>

			<!-- Jobs Status Summary -->
			<div class="rounded-lg border border-border bg-card p-6">
				<div class="flex items-center justify-between">
					<span class="text-sm font-medium text-muted-foreground">Jobs by Status</span>
				</div>
				
				{#if jobsStatus}
					<div class="mt-4 space-y-2">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<div class="h-2 w-2 rounded-full bg-emerald-500"></div>
								<span class="text-sm text-muted-foreground">Running</span>
							</div>
							<span class="font-medium text-foreground">{jobsStatus.running}</span>
						</div>
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<div class="h-2 w-2 rounded-full bg-yellow-500"></div>
								<span class="text-sm text-muted-foreground">Paused</span>
							</div>
							<span class="font-medium text-foreground">{jobsStatus.paused}</span>
						</div>
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<div class="h-2 w-2 rounded-full bg-gray-500"></div>
								<span class="text-sm text-muted-foreground">Stopped</span>
							</div>
							<span class="font-medium text-foreground">{jobsStatus.stopped}</span>
						</div>
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<div class="h-2 w-2 rounded-full bg-red-500"></div>
								<span class="text-sm text-muted-foreground">Failed</span>
							</div>
							<span class="font-medium text-foreground">{jobsStatus.failed}</span>
						</div>
					</div>
				{:else}
					<p class="text-muted-foreground mt-4">Status not available</p>
				{/if}
			</div>

			<!-- System Stats -->
			<div class="rounded-lg border border-border bg-card p-6">
				<div class="flex items-center justify-between">
					<span class="text-sm font-medium text-muted-foreground">Quick Stats</span>
				</div>
				
				{#if stats}
					<div class="mt-4 space-y-2">
						<div class="flex items-center justify-between">
							<span class="text-sm text-muted-foreground">Active CDC Jobs</span>
							<span class="font-medium text-foreground">{stats.active_jobs}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-muted-foreground">Streams</span>
							<span class="font-medium text-foreground">{stats.total_mappings || 0}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-muted-foreground">Pending Loads</span>
							<span class="font-medium text-foreground">{stats.pending_loads || 0}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-muted-foreground">Active Alerts</span>
							<span class="font-medium {(stats.active_alerts || 0) > 0 ? 'text-red-500' : 'text-foreground'}">{stats.active_alerts || 0}</span>
						</div>
					</div>
				{:else}
					<p class="text-muted-foreground mt-4">Stats not available</p>
				{/if}
			</div>
		</div>
	{/if}
</div>

<!-- Alert Settings Modal -->
{#if showSettingsModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
		<div class="w-full max-w-lg rounded-lg border border-border bg-card p-6 shadow-xl">
			<div class="flex items-center justify-between mb-6">
				<h2 class="text-lg font-semibold text-foreground">Alert Settings</h2>
				<button
					class="rounded-md p-1 text-muted-foreground hover:bg-muted transition-colors"
					on:click={() => showSettingsModal = false}
				>
					<X class="h-5 w-5" />
				</button>
			</div>

			{#if alertSettings}
				<div class="space-y-6">
					<!-- Latency Alerts -->
					<div class="rounded-md border border-border p-4">
						<label class="flex items-center gap-2 mb-4">
							<input
								type="checkbox"
								bind:checked={alertSettings.latency_enabled}
								class="rounded border-border"
							/>
							<span class="font-medium text-foreground">Enable latency alerts</span>
						</label>

						<div class="space-y-3 pl-6">
							<div>
								<label class="text-sm text-muted-foreground">Warning threshold</label>
								<div class="flex items-center gap-2 mt-1">
									<input
										type="number"
										bind:value={alertSettings.latency_warning_threshold}
										disabled={!alertSettings.latency_enabled}
										class="w-24 rounded-md border border-border bg-background px-3 py-1.5 text-foreground disabled:opacity-50"
									/>
									<span class="text-sm text-muted-foreground">milliseconds</span>
								</div>
							</div>
							<div>
								<label class="text-sm text-muted-foreground">Critical threshold</label>
								<div class="flex items-center gap-2 mt-1">
									<input
										type="number"
										bind:value={alertSettings.latency_critical_threshold}
										disabled={!alertSettings.latency_enabled}
										class="w-24 rounded-md border border-border bg-background px-3 py-1.5 text-foreground disabled:opacity-50"
									/>
									<span class="text-sm text-muted-foreground">milliseconds</span>
								</div>
							</div>
						</div>
					</div>

					<!-- Error Alerts -->
					<div class="rounded-md border border-border p-4">
						<label class="flex items-center gap-2 mb-4">
							<input
								type="checkbox"
								bind:checked={alertSettings.error_enabled}
								class="rounded border-border"
							/>
							<span class="font-medium text-foreground">Enable error alerts</span>
						</label>

						<div class="pl-6">
							<label class="text-sm text-muted-foreground">Alert when errors exceed</label>
							<div class="flex items-center gap-2 mt-1">
								<input
									type="number"
									bind:value={alertSettings.error_threshold}
									disabled={!alertSettings.error_enabled}
									class="w-24 rounded-md border border-border bg-background px-3 py-1.5 text-foreground disabled:opacity-50"
								/>
								<span class="text-sm text-muted-foreground">per hour</span>
							</div>
						</div>
					</div>

					<!-- Notification Channels -->
					<div class="rounded-md border border-border p-4">
						<h3 class="font-medium text-foreground mb-4">Notification Channels</h3>
						<div class="space-y-3">
							<div>
								<label class="text-sm text-muted-foreground">Email</label>
								<input
									type="email"
									bind:value={alertSettings.notification_email}
									placeholder="admin@company.com"
									class="w-full mt-1 rounded-md border border-border bg-background px-3 py-1.5 text-foreground"
								/>
							</div>
							<div>
								<label class="text-sm text-muted-foreground">Slack Webhook</label>
								<input
									type="url"
									bind:value={alertSettings.notification_slack}
									placeholder="https://hooks.slack.com/..."
									class="w-full mt-1 rounded-md border border-border bg-background px-3 py-1.5 text-foreground"
								/>
							</div>
						</div>
					</div>
				</div>

				<div class="flex justify-end gap-3 mt-6">
					<button
						class="rounded-md border border-border px-4 py-2 text-sm text-foreground hover:bg-muted transition-colors"
						on:click={() => showSettingsModal = false}
					>
						Cancel
					</button>
					<button
						class="rounded-md bg-primary px-4 py-2 text-sm text-primary-foreground hover:bg-primary/90 transition-colors"
						on:click={saveAlertSettings}
					>
						Save Settings
					</button>
				</div>
			{/if}
		</div>
	</div>
{/if}

<!-- Job Detail Modal -->
{#if showJobDetailModal && selectedJob}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
		<div class="w-full max-w-3xl max-h-[90vh] overflow-y-auto rounded-lg border border-border bg-card p-6 shadow-xl">
			<div class="flex items-center justify-between mb-6">
				<div>
					<h2 class="text-lg font-semibold text-foreground">{selectedJob.name}</h2>
					<p class="text-sm text-muted-foreground">Detailed Metrics</p>
				</div>
				<button
					class="rounded-md p-1 text-muted-foreground hover:bg-muted transition-colors"
					on:click={() => { showJobDetailModal = false; selectedJob = null; jobDetail = null; }}
				>
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="flex items-center gap-4 mb-6">
				<span class="inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-sm font-medium {getStatusBadgeClass(selectedJob.status)}">
					<svelte:component this={getStatusIcon(selectedJob.status)} class="h-4 w-4" />
					{selectedJob.status}
				</span>
				{#if jobDetail?.uptime_seconds}
					<span class="text-sm text-muted-foreground">
						Uptime: {formatDuration(jobDetail.uptime_seconds)}
					</span>
				{/if}
				{#if jobDetail?.started_at}
					<span class="text-sm text-muted-foreground">
						Started: {formatLastEvent(jobDetail.started_at)}
					</span>
				{/if}
			</div>

			<!-- Stats Cards -->
			<div class="grid grid-cols-3 gap-4 mb-6">
				<div class="rounded-md border border-border bg-background p-4 text-center">
					<p class="text-2xl font-bold {getLagColor(jobDetail?.lag_ms || 0)}">{formatLag(jobDetail?.lag_ms || 0)}</p>
					<p class="text-sm text-muted-foreground">Latency</p>
				</div>
				<div class="rounded-md border border-border bg-background p-4 text-center">
					<p class="text-2xl font-bold text-foreground">{jobDetail?.throughput || 0}/s</p>
					<p class="text-sm text-muted-foreground">Throughput</p>
				</div>
				<div class="rounded-md border border-border bg-background p-4 text-center">
					<p class="text-2xl font-bold {(jobDetail?.errors || 0) > 0 ? 'text-red-500' : 'text-foreground'}">{jobDetail?.errors || 0}</p>
					<p class="text-sm text-muted-foreground">Errors</p>
				</div>
			</div>

			<!-- Metrics Breakdown -->
			{#if jobDetail}
				<div class="rounded-md border border-border p-4 mb-6">
					<h3 class="font-medium text-foreground mb-3">Operation Breakdown (Last Hour)</h3>
					<div class="grid grid-cols-3 gap-4">
						<div class="text-center">
							<p class="text-xl font-bold text-emerald-500">{jobDetail.inserts || 0}</p>
							<p class="text-sm text-muted-foreground">Inserts</p>
						</div>
						<div class="text-center">
							<p class="text-xl font-bold text-blue-500">{jobDetail.updates || 0}</p>
							<p class="text-sm text-muted-foreground">Updates</p>
						</div>
						<div class="text-center">
							<p class="text-xl font-bold text-orange-500">{jobDetail.deletes || 0}</p>
							<p class="text-sm text-muted-foreground">Deletes</p>
						</div>
					</div>
				</div>

				<!-- Per-Table Metrics placeholder -->
				{#if jobDetail.table_metrics && jobDetail.table_metrics.length > 0}
					<div class="rounded-md border border-border p-4 mb-6">
						<h3 class="font-medium text-foreground mb-3">Per-Table Metrics</h3>
						<table class="w-full text-sm">
							<thead>
								<tr class="border-b border-border text-left text-xs uppercase text-muted-foreground">
									<th class="pb-2">Table</th>
									<th class="pb-2">Inserts</th>
									<th class="pb-2">Updates</th>
									<th class="pb-2">Deletes</th>
									<th class="pb-2">Last Sync</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-border">
								{#each jobDetail.table_metrics as table}
									<tr>
										<td class="py-2 font-medium text-foreground">{table.name}</td>
										<td class="py-2 text-foreground">{table.inserts}</td>
										<td class="py-2 text-foreground">{table.updates}</td>
										<td class="py-2 text-foreground">{table.deletes}</td>
										<td class="py-2 text-muted-foreground">{formatLastEvent(table.last_sync)}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			{:else}
				<div class="flex items-center justify-center py-8">
					<RefreshCw class="h-6 w-6 animate-spin text-muted-foreground" />
				</div>
			{/if}

			<!-- Actions -->
			<div class="flex justify-end gap-3">
				{#if selectedJob.status === 'running'}
					<button class="flex items-center gap-2 rounded-md border border-border px-4 py-2 text-sm text-foreground hover:bg-muted transition-colors">
						<Pause class="h-4 w-4" />
						Pause Job
					</button>
				{:else if selectedJob.status === 'paused'}
					<button class="flex items-center gap-2 rounded-md border border-border px-4 py-2 text-sm text-foreground hover:bg-muted transition-colors">
						<Play class="h-4 w-4" />
						Resume Job
					</button>
				{/if}
				<button
					class="rounded-md bg-primary px-4 py-2 text-sm text-primary-foreground hover:bg-primary/90 transition-colors"
					on:click={() => goto(`/cdc?id=${selectedJob?.id}`)}
				>
					Go to Job
				</button>
			</div>
		</div>
	</div>
{/if}
