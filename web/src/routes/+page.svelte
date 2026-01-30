<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import {
		Activity,
		Database,
		ArrowRightLeft,
		AlertTriangle,
		TrendingUp,
		Clock,
		CheckCircle,
		XCircle,
		AlertCircle,
		RefreshCw,
		Server,
		Table,
		Play,
		ChevronRight,
		Rocket,
		PartyPopper,
		RotateCcw
	} from 'lucide-svelte';
	import StatsCard from '$components/StatsCard.svelte';
	import ReplicationStatus from '$components/ReplicationStatus.svelte';
	import ActivityFeed from '$components/ActivityFeed.svelte';
	import { api, type DashboardStats } from '$lib/utils/api';
	import { setupWizard, isSetupComplete } from '$lib/stores/setupWizard';

	interface CDCJob {
		id: string;
		name: string;
		status: string;
		lag_ms?: number;
		error_message?: string;
	}

	interface Connection {
		id: string;
		name: string;
		status: string;
	}

	interface Stream {
		id: string;
		name: string;
		source_table: string;
		kafka_topic: string;
		is_active: boolean;
	}

	interface SyncStatus {
		allSynced: boolean;
		runningJobs: number;
		errorJobs: number;
		highLagJobs: CDCJob[];
		errorJobsList: CDCJob[];
		avgLagMs: number;
		lastUpdated: Date;
	}

	interface SetupState {
		hasSourceConnections: boolean;
		hasStreams: boolean;
		hasCDCJobs: boolean;
		sourceCount: number;
		streamCount: number;
		cdcJobCount: number;
	}

	let stats: DashboardStats | null = null;
	let syncStatus: SyncStatus = {
		allSynced: true,
		runningJobs: 0,
		errorJobs: 0,
		highLagJobs: [],
		errorJobsList: [],
		avgLagMs: 0,
		lastUpdated: new Date()
	};
	let loading = true;
	let refreshInterval: ReturnType<typeof setInterval> | null = null;
	
	// Setup wizard state
	let setupState: SetupState = {
		hasSourceConnections: false,
		hasStreams: false,
		hasCDCJobs: false,
		sourceCount: 0,
		streamCount: 0,
		cdcJobCount: 0
	};
	let showSetupWizard = false;
	let showCompletionCelebration = false;
	let wizardDismissed = false;

	// Subscribe to wizard store
	$: wizardDismissed = $setupWizard.dismissed;
	$: allComplete = $isSetupComplete;

	onMount(async () => {
		await loadDashboardData();
		// Auto-refresh every 10 seconds
		refreshInterval = setInterval(loadDashboardData, 10000);
	});

	onDestroy(() => {
		if (refreshInterval) {
			clearInterval(refreshInterval);
		}
	});

	async function loadDashboardData() {
		try {
			const [statsRes, cdcRes, sourcesRes, streamsRes] = await Promise.all([
				api.get<{ success: boolean; data: DashboardStats }>('/dashboard/stats').catch(() => null),
				api.get<{ success: boolean; data: CDCJob[]; total: number }>('/cdc-jobs').catch(() => null),
				api.get<{ success: boolean; data: Connection[]; total: number }>('/sources').catch(() => null),
				api.get<{ success: boolean; data: Stream[]; total: number }>('/streams').catch(() => null)
			]);

			if (statsRes?.success) {
				stats = statsRes.data;
			}

			// Check setup state for wizard
			const sourceCount = sourcesRes?.success ? (sourcesRes.total || sourcesRes.data?.length || 0) : 0;
			const streamCount = streamsRes?.success ? (streamsRes.total || streamsRes.data?.length || 0) : 0;
			const cdcJobCount = cdcRes?.success ? (cdcRes.total || cdcRes.data?.length || 0) : 0;

			setupState = {
				hasSourceConnections: sourceCount > 0,
				hasStreams: streamCount > 0,
				hasCDCJobs: cdcJobCount > 0,
				sourceCount,
				streamCount,
				cdcJobCount
			};

			// Sync wizard store with current data state
			setupWizard.syncWithDataState(setupState);

			// Show setup wizard if not all steps complete and not dismissed
			const allStepsComplete = setupState.hasSourceConnections &&
				setupState.hasStreams &&
				setupState.hasCDCJobs;

			showSetupWizard = !allStepsComplete && !$setupWizard.dismissed;

			// Show completion celebration if all steps just completed
			if (allStepsComplete && !$setupWizard.completionCelebrationShown) {
				showCompletionCelebration = true;
				setupWizard.markCelebrationShown();
			}

			if (cdcRes?.success) {
				const jobs = cdcRes.data || [];
				const runningJobs = jobs.filter(j => j.status === 'running');
				const errorJobs = jobs.filter(j => j.status === 'error' || j.error_message);
				const highLagJobs = runningJobs.filter(j => j.lag_ms && j.lag_ms > 30000); // > 30s

				const totalLag = runningJobs.reduce((sum, j) => sum + (j.lag_ms || 0), 0);
				const avgLag = runningJobs.length > 0 ? totalLag / runningJobs.length : 0;

				syncStatus = {
					allSynced: errorJobs.length === 0 && highLagJobs.length === 0,
					runningJobs: runningJobs.length,
					errorJobs: errorJobs.length,
					highLagJobs,
					errorJobsList: errorJobs,
					avgLagMs: avgLag,
					lastUpdated: new Date()
				};
			}
		} catch (err) {
			console.error('Failed to load dashboard data:', err);
		} finally {
			loading = false;
		}
	}

	function formatLag(lagMs: number): string {
		if (lagMs < 1000) return `${lagMs}ms`;
		if (lagMs < 60000) return `${(lagMs / 1000).toFixed(1)}s`;
		return `${(lagMs / 60000).toFixed(1)}m`;
	}

	function getTimeSinceUpdate(): string {
		const diff = Date.now() - syncStatus.lastUpdated.getTime();
		if (diff < 10000) return 'just now';
		if (diff < 60000) return `${Math.floor(diff / 1000)}s ago`;
		return `${Math.floor(diff / 60000)}m ago`;
	}

	function getSetupProgress(): number {
		let completed = 0;
		if (setupState.hasSourceConnections) completed++;
		if (setupState.hasStreams) completed++;
		if (setupState.hasCDCJobs) completed++;
		return completed;
	}

	function dismissSetupWizard() {
		showSetupWizard = false;
		setupWizard.dismissWizard();
	}

	function resumeSetupWizard() {
		setupWizard.showWizard();
		showSetupWizard = true;
	}

	function dismissCelebration() {
		showCompletionCelebration = false;
	}
</script>

<div class="space-y-6">
	<!-- Completion Celebration -->
	{#if showCompletionCelebration}
		<div class="relative overflow-hidden rounded-xl border-2 border-emerald-500/50 bg-gradient-to-br from-emerald-500/10 via-green-500/10 to-teal-500/10 p-6">
			<div class="absolute -right-4 -top-4 h-24 w-24 rounded-full bg-emerald-500/20 blur-2xl"></div>
			<div class="absolute -bottom-4 -left-4 h-24 w-24 rounded-full bg-teal-500/20 blur-2xl"></div>
			<div class="relative flex items-center justify-between">
				<div class="flex items-center gap-4">
					<div class="flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 shadow-lg shadow-emerald-500/30">
						<PartyPopper class="h-7 w-7 text-white" />
					</div>
					<div>
						<h2 class="text-xl font-bold text-emerald-600 dark:text-emerald-400">Setup Complete!</h2>
						<p class="text-muted-foreground">Your AS/400 data streaming to Kafka is now configured and running.</p>
					</div>
				</div>
				<button
					on:click={dismissCelebration}
					class="rounded-md px-4 py-2 text-sm text-muted-foreground hover:bg-muted"
				>
					Dismiss
				</button>
			</div>
		</div>
	{/if}

	<!-- Resume Setup Button (shown when wizard was dismissed but not complete) -->
	{#if !loading && !showSetupWizard && wizardDismissed && !allComplete}
		<div class="flex items-center justify-between rounded-lg border border-blue-400/30 bg-blue-500/5 p-4">
			<div class="flex items-center gap-3">
				<RotateCcw class="h-5 w-5 text-blue-500" />
				<div>
					<p class="font-medium text-foreground">Resume Setup Wizard</p>
					<p class="text-sm text-muted-foreground">
						{getSetupProgress()} of 3 steps complete. Continue setting up your streaming.
					</p>
				</div>
			</div>
			<button
				on:click={resumeSetupWizard}
				class="rounded-md bg-blue-500 px-4 py-2 text-sm font-medium text-white hover:bg-blue-600"
			>
				Resume Setup
			</button>
		</div>
	{/if}

	<!-- Setup Wizard for First-Time Users -->
	{#if !loading && showSetupWizard}
		<div class="rounded-xl border-2 border-dashed border-blue-400/40 bg-gradient-to-br from-blue-500/5 via-indigo-500/5 to-purple-500/5 p-6">
			<div class="mb-6 flex items-center justify-between">
				<div class="flex items-center gap-3">
					<div class="flex h-12 w-12 items-center justify-center rounded-xl bg-gradient-to-br from-blue-500 to-indigo-600 shadow-lg shadow-blue-500/25">
						<Rocket class="h-6 w-6 text-white" />
					</div>
					<div>
						<h2 class="text-xl font-bold text-foreground">Welcome to 400Stream</h2>
						<p class="text-sm text-muted-foreground">Let's get your AS/400 data streaming to Kafka</p>
					</div>
				</div>
				<button
					on:click={dismissSetupWizard}
					class="text-sm text-muted-foreground hover:text-foreground"
				>
					Dismiss
				</button>
			</div>

			<!-- Progress Bar -->
			<div class="mb-6">
				<div class="mb-2 flex justify-between text-sm">
					<span class="text-muted-foreground">{getSetupProgress()} of 3 steps completed</span>
					<span class="font-medium text-foreground">{Math.round(getSetupProgress() / 3 * 100)}%</span>
				</div>
				<div class="h-2 w-full overflow-hidden rounded-full bg-muted">
					<div
						class="h-full rounded-full bg-gradient-to-r from-blue-500 to-indigo-600 transition-all duration-500"
						style="width: {getSetupProgress() / 3 * 100}%"
					></div>
				</div>
			</div>

			<!-- Setup Steps -->
			<div class="grid gap-4 md:grid-cols-3">
				<!-- Step 1: Source Connection -->
				<a
					href="/connections"
					class="group relative flex flex-col rounded-lg border border-border bg-card p-4 transition-all hover:border-blue-400/50 hover:shadow-lg {setupState.hasSourceConnections ? 'ring-2 ring-emerald-500/50' : ''}"
				>
					<div class="mb-3 flex items-center justify-between">
						<div class="flex h-10 w-10 items-center justify-center rounded-lg {setupState.hasSourceConnections ? 'bg-emerald-500/20' : 'bg-blue-500/20'}">
							{#if setupState.hasSourceConnections}
								<CheckCircle class="h-5 w-5 text-emerald-500" />
							{:else}
								<Server class="h-5 w-5 text-blue-500" />
							{/if}
						</div>
						<span class="text-xs font-medium {setupState.hasSourceConnections ? 'text-emerald-500' : 'text-muted-foreground'}">Step 1</span>
					</div>
					<h3 class="mb-1 font-semibold text-foreground">Connect AS/400</h3>
					<p class="mb-3 flex-1 text-sm text-muted-foreground">
						{#if setupState.hasSourceConnections}
							{setupState.sourceCount} source{setupState.sourceCount !== 1 ? 's' : ''} configured
						{:else}
							Add your AS/400 source database connection
						{/if}
					</p>
					<div class="flex items-center text-sm {setupState.hasSourceConnections ? 'text-emerald-500' : 'text-blue-500'} group-hover:underline">
						{setupState.hasSourceConnections ? 'View connections' : 'Add connection'}
						<ChevronRight class="ml-1 h-4 w-4" />
					</div>
				</a>

				<!-- Step 2: Create Streams -->
				<a
					href="/mappings"
					class="group relative flex flex-col rounded-lg border border-border bg-card p-4 transition-all hover:border-blue-400/50 hover:shadow-lg {setupState.hasStreams ? 'ring-2 ring-emerald-500/50' : ''} {!setupState.hasSourceConnections ? 'opacity-60' : ''}"
				>
					<div class="mb-3 flex items-center justify-between">
						<div class="flex h-10 w-10 items-center justify-center rounded-lg {setupState.hasStreams ? 'bg-emerald-500/20' : 'bg-blue-500/20'}">
							{#if setupState.hasStreams}
								<CheckCircle class="h-5 w-5 text-emerald-500" />
							{:else}
								<Table class="h-5 w-5 text-blue-500" />
							{/if}
						</div>
						<span class="text-xs font-medium {setupState.hasStreams ? 'text-emerald-500' : 'text-muted-foreground'}">Step 2</span>
					</div>
					<h3 class="mb-1 font-semibold text-foreground">Configure Streams</h3>
					<p class="mb-3 flex-1 text-sm text-muted-foreground">
						{#if setupState.hasStreams}
							{setupState.streamCount} stream{setupState.streamCount !== 1 ? 's' : ''} configured
						{:else}
							Map source tables to Kafka topics
						{/if}
					</p>
					<div class="flex items-center text-sm {setupState.hasStreams ? 'text-emerald-500' : 'text-blue-500'} group-hover:underline">
						{setupState.hasStreams ? 'View streams' : 'Create stream'}
						<ChevronRight class="ml-1 h-4 w-4" />
					</div>
				</a>

				<!-- Step 3: Start Streaming -->
				<a
					href="/cdc"
					class="group relative flex flex-col rounded-lg border border-border bg-card p-4 transition-all hover:border-blue-400/50 hover:shadow-lg {setupState.hasCDCJobs ? 'ring-2 ring-emerald-500/50' : ''} {!setupState.hasStreams ? 'opacity-60' : ''}"
				>
					<div class="mb-3 flex items-center justify-between">
						<div class="flex h-10 w-10 items-center justify-center rounded-lg {setupState.hasCDCJobs ? 'bg-emerald-500/20' : 'bg-blue-500/20'}">
							{#if setupState.hasCDCJobs}
								<CheckCircle class="h-5 w-5 text-emerald-500" />
							{:else}
								<Play class="h-5 w-5 text-blue-500" />
							{/if}
						</div>
						<span class="text-xs font-medium {setupState.hasCDCJobs ? 'text-emerald-500' : 'text-muted-foreground'}">Step 3</span>
					</div>
					<h3 class="mb-1 font-semibold text-foreground">Start Streaming</h3>
					<p class="mb-3 flex-1 text-sm text-muted-foreground">
						{#if setupState.hasCDCJobs}
							{setupState.cdcJobCount} job{setupState.cdcJobCount !== 1 ? 's' : ''} created
						{:else}
							Create a CDC job and start streaming
						{/if}
					</p>
					<div class="flex items-center text-sm {setupState.hasCDCJobs ? 'text-emerald-500' : 'text-blue-500'} group-hover:underline">
						{setupState.hasCDCJobs ? 'View jobs' : 'Create job'}
						<ChevronRight class="ml-1 h-4 w-4" />
					</div>
				</a>
			</div>
		</div>
	{/if}

	<!-- Sync Status Banner -->
	{#if !loading && !showSetupWizard}
		{#if syncStatus.allSynced && syncStatus.runningJobs > 0}
			<!-- All synced -->
			<div class="rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-4">
				<div class="flex items-center gap-3">
					<div class="flex-shrink-0 rounded-full bg-emerald-500/20 p-2">
						<CheckCircle class="h-5 w-5 text-emerald-500" />
					</div>
					<div class="flex-1">
						<p class="font-medium text-emerald-600 dark:text-emerald-400">All Systems Synced</p>
						<p class="text-sm text-emerald-600/80 dark:text-emerald-400/80">
							{syncStatus.runningJobs} CDC job{syncStatus.runningJobs !== 1 ? 's' : ''} running,
							avg lag {formatLag(syncStatus.avgLagMs)}, no errors
						</p>
					</div>
					<div class="text-xs text-emerald-600/60 dark:text-emerald-400/60">
						Updated {getTimeSinceUpdate()}
					</div>
				</div>
			</div>
		{:else if syncStatus.errorJobs > 0 || syncStatus.highLagJobs.length > 0}
			<!-- Issues detected -->
			<div class="rounded-lg border border-yellow-500/30 bg-yellow-500/10 p-4">
				<div class="flex items-start gap-3">
					<div class="flex-shrink-0 rounded-full bg-yellow-500/20 p-2">
						<AlertCircle class="h-5 w-5 text-yellow-500" />
					</div>
					<div class="flex-1">
						<p class="font-medium text-yellow-600 dark:text-yellow-400">
							{syncStatus.errorJobs + syncStatus.highLagJobs.length} Table{syncStatus.errorJobs + syncStatus.highLagJobs.length !== 1 ? 's' : ''} Out of Sync
						</p>
						<div class="mt-1 space-y-1 text-sm text-yellow-600/80 dark:text-yellow-400/80">
							{#each syncStatus.highLagJobs.slice(0, 3) as job}
								<p>{job.name}: lag {formatLag(job.lag_ms || 0)} (high)</p>
							{/each}
							{#each syncStatus.errorJobsList.slice(0, 3) as job}
								<p>{job.name}: error - {job.error_message || 'Unknown error'}</p>
							{/each}
							{#if syncStatus.highLagJobs.length + syncStatus.errorJobsList.length > 3}
								<p class="text-xs">+ {syncStatus.highLagJobs.length + syncStatus.errorJobsList.length - 3} more issues</p>
							{/if}
						</div>
					</div>
					<a
						href="/cdc"
						class="rounded-md border border-yellow-500/30 bg-yellow-500/20 px-3 py-1.5 text-sm font-medium text-yellow-600 hover:bg-yellow-500/30 dark:text-yellow-400"
					>
						View Details
					</a>
				</div>
			</div>
		{:else if syncStatus.runningJobs === 0}
			<!-- No jobs running -->
			<div class="rounded-lg border border-border bg-muted/50 p-4">
				<div class="flex items-center gap-3">
					<div class="flex-shrink-0 rounded-full bg-muted p-2">
						<Activity class="h-5 w-5 text-muted-foreground" />
					</div>
					<div class="flex-1">
						<p class="font-medium text-foreground">No Active Replication</p>
						<p class="text-sm text-muted-foreground">
							No CDC jobs are currently running. Start a job to begin real-time replication.
						</p>
					</div>
					<a
						href="/cdc"
						class="rounded-md border border-border bg-background px-3 py-1.5 text-sm font-medium text-foreground hover:bg-muted"
					>
						Manage Jobs
					</a>
				</div>
			</div>
		{/if}
	{/if}

	{#if loading}
		<!-- Loading state -->
		<div class="rounded-lg border border-border bg-muted/50 p-4">
			<div class="flex items-center gap-3">
				<RefreshCw class="h-5 w-5 animate-spin text-muted-foreground" />
				<p class="text-muted-foreground">Loading dashboard...</p>
			</div>
		</div>
	{/if}

	<!-- Page header -->
	<div>
		<h1 class="text-2xl font-bold text-foreground">Dashboard</h1>
		<p class="text-muted-foreground">Monitor your data replication status</p>
	</div>

	<!-- Stats cards -->
	<div class="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
		<StatsCard
			title="Active Jobs"
			value={stats?.active_jobs?.toString() || syncStatus.runningJobs.toString()}
			icon={Activity}
			trend={syncStatus.runningJobs > 0 ? `${syncStatus.runningJobs} running` : 'No jobs running'}
			trendUp={syncStatus.runningJobs > 0}
		/>
		<StatsCard
			title="Avg Latency"
			value={stats?.avg_latency_ms ? formatLag(stats.avg_latency_ms) : formatLag(syncStatus.avgLagMs)}
			icon={Clock}
			trend={syncStatus.avgLagMs < 5000 ? 'Within threshold' : syncStatus.avgLagMs < 30000 ? 'Slightly elevated' : 'High latency'}
			trendUp={syncStatus.avgLagMs < 5000}
		/>
		<StatsCard
			title="Records/min"
			value={stats?.records_per_min ? `${(stats.records_per_min / 1000).toFixed(1)}K` : '-'}
			icon={TrendingUp}
			trend={stats?.records_per_min ? 'Active throughput' : 'No data yet'}
			trendUp={!!stats?.records_per_min}
		/>
		<StatsCard
			title="Active Alerts"
			value={(stats?.active_alerts || syncStatus.errorJobs).toString()}
			icon={AlertTriangle}
			trend={syncStatus.errorJobs > 0 ? `${syncStatus.errorJobs} error${syncStatus.errorJobs !== 1 ? 's' : ''}` : 'No alerts'}
			trendUp={syncStatus.errorJobs === 0}
			alertVariant={syncStatus.errorJobs > 0}
		/>
	</div>

	<!-- Main content grid -->
	<div class="grid gap-6 lg:grid-cols-2">
		<!-- Replication Status -->
		<div class="rounded-lg border border-border bg-card p-6">
			<h2 class="mb-4 text-lg font-semibold">Replication Status</h2>
			<ReplicationStatus />
		</div>

		<!-- Activity Feed -->
		<div class="rounded-lg border border-border bg-card p-6">
			<h2 class="mb-4 text-lg font-semibold">Recent Activity</h2>
			<ActivityFeed />
		</div>
	</div>

	<!-- Throughput Chart Placeholder -->
	<div class="rounded-lg border border-border bg-card p-6">
		<h2 class="mb-4 text-lg font-semibold">Throughput (24h)</h2>
		<div class="flex h-64 items-center justify-center text-muted-foreground">
			<p>Chart will be implemented here</p>
		</div>
	</div>
</div>
