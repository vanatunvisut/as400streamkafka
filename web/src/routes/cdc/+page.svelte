<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { Play, Square, RefreshCw, X, Activity, Pause, Trash2, ChevronRight, ChevronLeft, Check, Database, Settings, Zap, ArrowRight, Radio } from 'lucide-svelte';
	import { api, type Stream, type SourceConnection, type CDCJob } from '$lib/utils/api';
	import ConfirmModal from '$lib/components/ConfirmModal.svelte';

	interface Connection {
		id: string;
		name: string;
		host: string;
		status: string;
		library?: string;
	}

	let cdcJobs: CDCJob[] = [];
	let streams: Stream[] = [];
	let sources: Connection[] = [];
	let loading = true;
	let error = '';
	let success = '';
	let modalError = '';
	let refreshInterval: ReturnType<typeof setInterval> | null = null;

	// Wizard state
	let showWizard = false;
	let wizardStep = 1;
	let formName = '';
	let formSourceId = '';
	let formSnapshotMode = 'initial';
	let formJournalName = '';
	let formJournalLibrary = '';
	let selectedStreamIds: string[] = [];
	let creatingJob = false;

	// Stop confirmation modal state
	let showStopModal = false;
	let jobToStop: CDCJob | null = null;

	// Delete confirmation modal state
	let showDeleteModal = false;
	let jobToDelete: CDCJob | null = null;

	// Resync confirmation modal state
	let showResyncModal = false;
	let jobToResync: CDCJob | null = null;

	onMount(async () => {
		await loadData();
		// Auto-refresh every 5 seconds for real-time lag updates
		refreshInterval = setInterval(() => {
			loadData();
		}, 5000);
	});

	onDestroy(() => {
		if (refreshInterval) {
			clearInterval(refreshInterval);
		}
	});

	async function loadData() {
		try {
			const [cdcRes, streamsRes, sourcesRes] = await Promise.all([
				api.get<{ success: boolean; data: CDCJob[]; total: number }>('/cdc-jobs'),
				api.get<{ success: boolean; data: Stream[] }>('/streams'),
				api.get<{ success: boolean; data: Connection[] }>('/sources')
			]);

			if (cdcRes.success) cdcJobs = cdcRes.data || [];
			if (streamsRes.success) streams = streamsRes.data || [];
			if (sourcesRes.success) sources = sourcesRes.data || [];
		} catch (err: any) {
			if (loading) {
				error = err.message || 'Failed to load data';
			}
		} finally {
			loading = false;
		}
	}

	// Wizard functions
	function openWizard() {
		formName = '';
		formSourceId = sources.length === 1 ? sources[0].id : '';
		formSnapshotMode = 'initial';
		formJournalName = '';
		formJournalLibrary = sources.length === 1 && sources[0].library ? sources[0].library : '';
		selectedStreamIds = [];
		wizardStep = 1;
		modalError = '';
		showWizard = true;
	}

	function closeWizard() {
		showWizard = false;
		wizardStep = 1;
	}

	function nextStep() {
		if (wizardStep < 2) {
			// Auto-populate journal fields when moving to step 2
			const source = sources.find(s => s.id === formSourceId);
			if (!formJournalName) {
				formJournalName = 'QAUDJRN';
			}
			if (!formJournalLibrary && source?.library) {
				formJournalLibrary = source.library;
			}
			wizardStep++;
		}
	}

	function prevStep() {
		if (wizardStep > 1) wizardStep--;
	}

	// Reactive variable for step 1 validation
	$: canProceedStep1 = selectedStreamIds.length > 0;

	function canProceedStep2(): boolean {
		return formJournalName !== '' && formJournalLibrary !== '';
	}

	function toggleStreamSelection(id: string) {
		if (selectedStreamIds.includes(id)) {
			selectedStreamIds = selectedStreamIds.filter(s => s !== id);
		} else {
			selectedStreamIds = [...selectedStreamIds, id];
		}
	}

	function selectAllStreams() {
		selectedStreamIds = streams.filter(s => s.is_active).map(s => s.id);
	}

	function deselectAllStreams() {
		selectedStreamIds = [];
	}

	$: filteredStreams = streams.filter(s => s.is_active);

	async function createCDCJobAdvanced() {
		if (!canProceedStep2()) {
			modalError = 'Please fill in all required fields';
			return;
		}

		creatingJob = true;
		modalError = '';
		error = '';
		success = '';

		try {
			// Get table names from selected streams
			const selectedTables = streams
				.filter(s => selectedStreamIds.includes(s.id))
				.map(s => s.source_table);

			// Get source connection from first selected stream
			const firstStream = streams.find(s => selectedStreamIds.includes(s.id));
			const sourceId = firstStream?.source_connection_id;

			const jobName = formName || `CDC-${new Date().toISOString().slice(0, 10)}-${selectedTables.length}tables`;

			await api.post('/cdc-jobs', {
				name: jobName,
				source_connection_id: sourceId,
				stream_id: selectedStreamIds[0], // Primary stream
				tables: selectedTables,
				snapshot_mode: formSnapshotMode,
				journal_name: formJournalName,
				journal_library: formJournalLibrary
			});

			success = `CDC job "${jobName}" created successfully`;
			closeWizard();
			await loadData();
		} catch (err: any) {
			modalError = err.message || 'Failed to create CDC job';
		} finally {
			creatingJob = false;
		}
	}

	async function deleteJob(job: CDCJob) {
		error = '';
		success = '';
		try {
			await api.delete(`/cdc-jobs/${job.id}`);
			success = `CDC job "${job.name}" deleted`;
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to delete CDC job';
		}
		jobToDelete = null;
	}

	async function pauseJob(id: string) {
		error = '';
		success = '';
		try {
			await api.post(`/cdc-jobs/${id}/pause`);
			success = 'CDC job paused';
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to pause CDC job';
		}
	}

	async function resumeJob(id: string) {
		error = '';
		success = '';
		try {
			await api.post(`/cdc-jobs/${id}/resume`);
			success = 'CDC job resumed';
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to resume CDC job';
		}
	}

	async function resyncJob(job: CDCJob) {
		error = '';
		success = '';
		try {
			await api.post(`/cdc-jobs/${job.id}/resync`);
			success = `CDC job "${job.name}" resync started`;
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to resync CDC job';
		}
		jobToResync = null;
	}

	function openStopModal(job: CDCJob) {
		jobToStop = job;
		showStopModal = true;
	}

	async function confirmStop() {
		if (!jobToStop) return;
		error = '';
		success = '';
		try {
			await api.post(`/cdc-jobs/${jobToStop.id}/stop`);
			success = 'CDC job stopped';
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to stop CDC job';
		}
		jobToStop = null;
	}

	async function startJob(id: string) {
		error = '';
		success = '';
		try {
			await api.post(`/cdc-jobs/${id}/start`);
			success = 'CDC job started';
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to start CDC job';
		}
	}

	function getStatusColor(status: string): string {
		switch (status) {
			case 'running':
				return 'bg-emerald-500';
			case 'stopped':
				return 'bg-gray-500';
			case 'paused':
				return 'bg-yellow-500';
			case 'error':
				return 'bg-red-500';
			default:
				return 'bg-gray-500';
		}
	}

	function getStatusBadgeClass(status: string): string {
		switch (status) {
			case 'running':
				return 'bg-emerald-500/10 text-emerald-500';
			case 'stopped':
				return 'bg-gray-500/10 text-gray-500';
			case 'paused':
				return 'bg-yellow-500/10 text-yellow-500';
			case 'error':
				return 'bg-red-500/10 text-red-500';
			default:
				return 'bg-gray-500/10 text-gray-500';
		}
	}

	function getStreamName(id?: string): string {
		if (!id) return 'Unknown';
		return streams.find((s) => s.id === id)?.name || 'Unknown';
	}

	function getStreamTopic(id?: string): string {
		if (!id) return '-';
		return streams.find((s) => s.id === id)?.kafka_topic || '-';
	}

	function formatLag(lagMs?: number): string {
		if (lagMs === undefined || lagMs === null) return 'N/A';
		if (lagMs < 1000) return `${lagMs}ms`;
		if (lagMs < 60000) return `${(lagMs / 1000).toFixed(1)}s`;
		return `${(lagMs / 60000).toFixed(1)}m`;
	}

	function getLagColor(lagMs?: number): string {
		if (lagMs === undefined || lagMs === null) return 'text-muted-foreground';
		if (lagMs < 5000) return 'text-emerald-500';  // < 5s = good
		if (lagMs < 30000) return 'text-yellow-500';  // 5-30s = warning
		return 'text-red-500';  // > 30s = critical
	}

	function formatLastEvent(lastEventAt?: string): string {
		if (!lastEventAt) return '';
		const diff = Date.now() - new Date(lastEventAt).getTime();
		if (diff < 1000) return 'just now';
		if (diff < 60000) return `${Math.floor(diff / 1000)}s ago`;
		if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`;
		return `${Math.floor(diff / 3600000)}h ago`;
	}

	function formatThroughput(recordsPerSec?: number): string {
		if (!recordsPerSec) return '';
		return `${recordsPerSec.toLocaleString()} rec/s`;
	}
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold text-foreground">CDC Jobs</h1>
			<p class="text-muted-foreground">Real-time Change Data Capture to Kafka</p>
		</div>
		<div class="flex items-center gap-2">
			<button
				class="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-sm text-foreground hover:bg-muted"
				on:click={() => loadData()}
			>
				<RefreshCw class="h-4 w-4" />
				Refresh
			</button>
			<button
				class="flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
				on:click={openWizard}
				disabled={sources.length === 0}
			>
				<Zap class="h-4 w-4" />
				Create CDC Job
			</button>
		</div>
	</div>

	<!-- Quick setup help if no connections -->
	{#if !loading && sources.length === 0}
		<div class="rounded-lg border border-yellow-500/30 bg-yellow-500/10 p-4">
			<div class="flex items-start gap-3">
				<Database class="h-5 w-5 text-yellow-500 flex-shrink-0 mt-0.5" />
				<div>
					<p class="font-medium text-yellow-600 dark:text-yellow-400">Setup Required</p>
					<p class="text-sm text-yellow-600/80 dark:text-yellow-400/80 mt-1">
						You need to create a source connection (AS/400) before creating CDC jobs.
					</p>
					<a
						href="/connections"
						class="inline-flex items-center gap-1 mt-2 text-sm font-medium text-yellow-600 dark:text-yellow-400 hover:underline"
					>
						Go to Connections <ArrowRight class="h-4 w-4" />
					</a>
				</div>
			</div>
		</div>
	{/if}

	<!-- Quick setup help if no streams -->
	{#if !loading && sources.length > 0 && streams.length === 0}
		<div class="rounded-lg border border-blue-500/30 bg-blue-500/10 p-4">
			<div class="flex items-start gap-3">
				<Radio class="h-5 w-5 text-blue-500 flex-shrink-0 mt-0.5" />
				<div>
					<p class="font-medium text-blue-600 dark:text-blue-400">Create Streams</p>
					<p class="text-sm text-blue-600/80 dark:text-blue-400/80 mt-1">
						You need to create streams to define which tables to replicate to Kafka.
					</p>
					<a
						href="/mappings"
						class="inline-flex items-center gap-1 mt-2 text-sm font-medium text-blue-600 dark:text-blue-400 hover:underline"
					>
						Go to Streams <ArrowRight class="h-4 w-4" />
					</a>
				</div>
			</div>
		</div>
	{/if}

	{#if error}
		<div class="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
			{error}
		</div>
	{/if}

	{#if success}
		<div class="rounded-md bg-emerald-500/10 p-3 text-sm text-emerald-500">
			{success}
		</div>
	{/if}

	<div class="rounded-lg border border-border bg-card">
		{#if loading}
			<div class="flex items-center justify-center py-12">
				<p class="text-muted-foreground">Loading...</p>
			</div>
		{:else if cdcJobs.length === 0}
			<div class="py-12 text-center text-muted-foreground">
				<Activity class="mx-auto h-12 w-12 opacity-50" />
				<p class="mt-4">No CDC jobs found</p>
				<p class="mt-2 text-sm">Create a CDC job to start streaming data to Kafka</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<table class="w-full">
					<thead class="border-b border-border bg-muted/50">
						<tr>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Name</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Stream</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Kafka Topic</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Journal</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Status</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Lag</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Throughput</th>
							<th class="px-4 py-3 text-right text-xs font-medium uppercase text-muted-foreground">Actions</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-border">
						{#each cdcJobs as job}
							<tr class="hover:bg-muted/30">
								<td class="px-4 py-3">
									<span class="font-medium text-foreground">{job.name}</span>
									{#if job.error_message}
										<p class="text-xs text-destructive">{job.error_message}</p>
									{/if}
								</td>
								<td class="px-4 py-3">
									<span class="text-sm text-foreground">{getStreamName(job.stream_id)}</span>
								</td>
								<td class="px-4 py-3">
									<code class="rounded bg-muted px-2 py-1 text-xs text-foreground">{getStreamTopic(job.stream_id)}</code>
								</td>
								<td class="px-4 py-3">
									<div class="text-sm">
										<p class="text-foreground">{job.journal_name}</p>
										<p class="text-xs text-muted-foreground">{job.journal_library}</p>
									</div>
								</td>
								<td class="px-4 py-3">
									<span class="inline-flex items-center gap-1.5 rounded-full px-2 py-1 text-xs font-medium {getStatusBadgeClass(job.status)}">
										<span class="h-1.5 w-1.5 rounded-full {getStatusColor(job.status)}"></span>
										{job.status}
									</span>
								</td>
								<td class="px-4 py-3">
									{#if job.status === 'running'}
										<div class="text-sm">
											<span class="font-medium {getLagColor(job.lag_ms)}">{formatLag(job.lag_ms)}</span>
											{#if job.last_event_at}
												<p class="text-xs text-muted-foreground">
													Last: {formatLastEvent(job.last_event_at)}
												</p>
											{/if}
										</div>
									{:else}
										<span class="text-sm text-muted-foreground">-</span>
									{/if}
								</td>
								<td class="px-4 py-3">
									{#if job.status === 'running' && job.records_per_sec}
										<span class="text-sm text-foreground">{formatThroughput(job.records_per_sec)}</span>
									{:else}
										<span class="text-sm text-muted-foreground">-</span>
									{/if}
								</td>
								<td class="px-4 py-3 text-right">
									<div class="flex items-center justify-end gap-1">
										{#if job.status === 'running'}
											<button
												class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-yellow-500"
												on:click={() => pauseJob(job.id)}
												title="Pause"
											>
												<Pause class="h-4 w-4" />
											</button>
											<button
												class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-destructive"
												on:click={() => openStopModal(job)}
												title="Stop"
											>
												<Square class="h-4 w-4" />
											</button>
										{:else if job.status === 'paused'}
											<button
												class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-emerald-500"
												on:click={() => resumeJob(job.id)}
												title="Resume"
											>
												<Play class="h-4 w-4" />
											</button>
											<button
												class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-destructive"
												on:click={() => openStopModal(job)}
												title="Stop"
											>
												<Square class="h-4 w-4" />
											</button>
										{:else}
											<button
												class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-emerald-500"
												on:click={() => startJob(job.id)}
												title="Start"
											>
												<Play class="h-4 w-4" />
											</button>
											<button
												class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-blue-500"
												on:click={() => { jobToResync = job; showResyncModal = true; }}
												title="Re-sync"
											>
												<RefreshCw class="h-4 w-4" />
											</button>
											<button
												class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-destructive"
												on:click={() => { jobToDelete = job; showDeleteModal = true; }}
												title="Delete"
											>
												<Trash2 class="h-4 w-4" />
											</button>
										{/if}
									</div>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</div>
</div>

<!-- Stop Confirmation Modal -->
<ConfirmModal
	bind:show={showStopModal}
	title="Stop CDC Job?"
	message={'This will stop streaming for "' + (jobToStop?.name || '') + '".'}
	details={[
		'Stop real-time streaming immediately',
		'Changes on AS/400 will not be sent to Kafka until job restarts',
		'Journal position will be saved (no data loss)'
	]}
	warning="Are you sure you want to stop streaming?"
	confirmLabel="Stop Job"
	cancelLabel="Keep Running"
	variant="warning"
	onConfirm={confirmStop}
/>

<!-- Delete Confirmation Modal -->
<ConfirmModal
	bind:show={showDeleteModal}
	title="Delete CDC Job?"
	message={'This will permanently delete the CDC job "' + (jobToDelete?.name || '') + '".'}
	details={[
		'Job configuration will be removed',
		'Debezium connector will be deleted',
		'Historical metrics will be lost',
		'This action cannot be undone'
	]}
	warning="Are you sure you want to delete this job?"
	confirmLabel="Delete Job"
	cancelLabel="Cancel"
	variant="danger"
	onConfirm={() => jobToDelete && deleteJob(jobToDelete)}
/>

<!-- Resync Confirmation Modal -->
<ConfirmModal
	bind:show={showResyncModal}
	title="Re-sync CDC Job?"
	message={'This will re-sync "' + (jobToResync?.name || '') + '" by reloading all data.'}
	details={[
		'All data will be re-sent to Kafka from scratch',
		'CDC will resume after the full data load completes',
		'This may take a while depending on table size'
	]}
	warning="Are you sure you want to re-sync this job?"
	confirmLabel="Re-sync Job"
	cancelLabel="Cancel"
	variant="warning"
	onConfirm={() => jobToResync && resyncJob(jobToResync)}
/>

<!-- CDC Job Creation Wizard -->
{#if showWizard}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
		<div class="w-full max-w-2xl rounded-xl border border-border bg-card shadow-2xl">
			<!-- Wizard Header -->
			<div class="border-b border-border px-6 py-4">
				<div class="flex items-center justify-between">
					<div>
						<h2 class="text-lg font-semibold text-foreground">Create CDC Job</h2>
						<p class="text-sm text-muted-foreground">Stream AS/400 changes to Kafka</p>
					</div>
					<button
						class="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
						on:click={closeWizard}
					>
						<X class="h-5 w-5" />
					</button>
				</div>

				<!-- Step Indicator -->
				<div class="mt-4 flex items-center justify-between">
					{#each [
						{ num: 1, label: 'Select Streams', icon: Radio },
						{ num: 2, label: 'Configure', icon: Settings }
					] as step}
						<div class="flex items-center gap-2 {step.num < 2 ? 'flex-1' : ''}">
							<div class="flex items-center gap-2">
								<div class="flex h-8 w-8 items-center justify-center rounded-full {wizardStep >= step.num ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}">
									{#if wizardStep > step.num}
										<Check class="h-4 w-4" />
									{:else}
										<svelte:component this={step.icon} class="h-4 w-4" />
									{/if}
								</div>
								<span class="text-sm font-medium {wizardStep >= step.num ? 'text-foreground' : 'text-muted-foreground'}">{step.label}</span>
							</div>
							{#if step.num < 2}
								<div class="mx-2 flex-1 h-0.5 {wizardStep > step.num ? 'bg-primary' : 'bg-muted'}"></div>
							{/if}
						</div>
					{/each}
				</div>
			</div>

			<!-- Error Message -->
			{#if modalError}
				<div class="mx-6 mt-4 rounded-md bg-destructive/10 p-3 text-sm text-destructive">
					{modalError}
				</div>
			{/if}

			<!-- Wizard Content -->
			<div class="p-6">
				<!-- Step 1: Select Streams -->
				{#if wizardStep === 1}
					<div class="space-y-4">
						<div>
							<label for="wizard-name" class="block text-sm font-medium text-foreground">Job Name (optional)</label>
							<input
								id="wizard-name"
								type="text"
								class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm placeholder:text-muted-foreground"
								bind:value={formName}
								placeholder="Auto-generated if empty"
							/>
						</div>

						<div class="flex items-center justify-between">
							<p class="text-sm text-muted-foreground">
								Select streams to replicate ({selectedStreamIds.length} of {filteredStreams.length} selected)
							</p>
							<div class="flex gap-2">
								<button
									class="text-sm text-primary hover:underline"
									on:click={selectAllStreams}
								>
									Select All
								</button>
								<span class="text-muted-foreground">|</span>
								<button
									class="text-sm text-primary hover:underline"
									on:click={deselectAllStreams}
								>
									Clear
								</button>
							</div>
						</div>

						<div class="max-h-64 overflow-y-auto rounded-md border border-border">
							{#if filteredStreams.length === 0}
								<div class="p-4 text-center text-muted-foreground">
									No active streams available. <a href="/mappings" class="text-primary underline">Create streams first</a>.
								</div>
							{:else}
								{#each filteredStreams as stream}
									<button
										type="button"
										class="flex w-full cursor-pointer items-center gap-3 border-b border-border px-4 py-3 text-left last:border-b-0 hover:bg-muted/50"
										on:click={() => toggleStreamSelection(stream.id)}
									>
										<input
											type="checkbox"
											class="h-4 w-4 rounded border-input pointer-events-none"
											checked={selectedStreamIds.includes(stream.id)}
											tabindex="-1"
										/>
										<div class="flex-1">
											<p class="font-medium text-foreground">{stream.name}</p>
											<p class="text-xs text-muted-foreground">
												{stream.source_table} → <code class="rounded bg-muted px-1">{stream.kafka_topic}</code>
											</p>
										</div>
									</button>
								{/each}
							{/if}
						</div>
					</div>
				{/if}

				<!-- Step 2: Configure Settings -->
				{#if wizardStep === 2}
					<div class="space-y-4">
						<div class="grid grid-cols-2 gap-4">
							<div>
								<label for="wizard-journal-name" class="block text-sm font-medium text-foreground">Journal Name</label>
								<input
									id="wizard-journal-name"
									type="text"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formJournalName}
									placeholder="e.g., QAUDJRN"
								/>
							</div>
							<div>
								<label for="wizard-journal-lib" class="block text-sm font-medium text-foreground">Journal Library</label>
								<input
									id="wizard-journal-lib"
									type="text"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formJournalLibrary}
									placeholder="e.g., QSYS"
								/>
							</div>
						</div>

						<div>
							<label for="wizard-snapshot" class="block text-sm font-medium text-foreground">Replication Mode</label>
							<select
								id="wizard-snapshot"
								class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
								bind:value={formSnapshotMode}
							>
								<option value="initial">Load All Data + Real-time Sync (Recommended)</option>
								<option value="never">Real-time Sync Only</option>
								<option value="when_needed">Smart Sync (Load if needed)</option>
								<option value="schema_only">Schema Only</option>
							</select>

							<!-- Contextual help panel -->
							<div class="mt-2 rounded-md border border-border bg-muted/50 p-3">
								{#if formSnapshotMode === 'initial'}
									<div class="flex items-start gap-2">
										<span class="text-emerald-500">✓</span>
										<div class="text-sm">
											<p class="font-medium text-foreground">Recommended for new tables</p>
											<p class="text-muted-foreground mt-1">
												Sends all existing data to Kafka first, then streams changes in real-time.
											</p>
										</div>
									</div>
								{:else if formSnapshotMode === 'never'}
									<div class="flex items-start gap-2">
										<span class="text-blue-500">⚡</span>
										<div class="text-sm">
											<p class="font-medium text-foreground">Fast start - CDC only</p>
											<p class="text-muted-foreground mt-1">
												Only streams new changes from now on. Use when you don't need historical data.
											</p>
										</div>
									</div>
								{:else if formSnapshotMode === 'when_needed'}
									<div class="flex items-start gap-2">
										<span class="text-purple-500">🧠</span>
										<div class="text-sm">
											<p class="font-medium text-foreground">Smart mode</p>
											<p class="text-muted-foreground mt-1">
												Loads data on first run, then only streams changes on subsequent runs.
											</p>
										</div>
									</div>
								{:else if formSnapshotMode === 'schema_only'}
									<div class="flex items-start gap-2">
										<span class="text-gray-500">🔧</span>
										<div class="text-sm">
											<p class="font-medium text-foreground">Schema sync only</p>
											<p class="text-muted-foreground mt-1">
												Creates schema messages without data, then starts CDC. Advanced use case.
											</p>
										</div>
									</div>
								{/if}
							</div>
						</div>

						<!-- Summary -->
						<div class="rounded-md border border-border bg-muted/50 p-4">
							<h4 class="font-medium text-foreground mb-2">Summary</h4>
							<dl class="grid grid-cols-2 gap-2 text-sm">
								<dt class="text-muted-foreground">Streams to replicate:</dt>
								<dd class="text-foreground">{selectedStreamIds.length}</dd>
								<dt class="text-muted-foreground">Journal:</dt>
								<dd class="text-foreground">{formJournalLibrary}/{formJournalName || '-'}</dd>
								<dt class="text-muted-foreground">Mode:</dt>
								<dd class="text-foreground">{formSnapshotMode}</dd>
							</dl>
						</div>
					</div>
				{/if}
			</div>

			<!-- Wizard Footer -->
			<div class="border-t border-border px-6 py-4">
				<div class="flex justify-between">
					<button
						class="flex items-center gap-1 rounded-md px-4 py-2 text-sm text-muted-foreground hover:bg-muted"
						on:click={wizardStep === 1 ? closeWizard : prevStep}
					>
						{#if wizardStep === 1}
							Cancel
						{:else}
							<ChevronLeft class="h-4 w-4" /> Back
						{/if}
					</button>

					{#if wizardStep < 2}
						<button
							class="flex items-center gap-1 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
							on:click={nextStep}
							disabled={!canProceedStep1}
						>
							Next <ChevronRight class="h-4 w-4" />
						</button>
					{:else}
						<button
							class="flex items-center gap-1 rounded-md bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-700 disabled:opacity-50"
							on:click={createCDCJobAdvanced}
							disabled={!canProceedStep2() || creatingJob}
						>
							{#if creatingJob}
								<RefreshCw class="h-4 w-4 animate-spin" /> Creating...
							{:else}
								<Zap class="h-4 w-4" /> Create CDC Job
							{/if}
						</button>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
