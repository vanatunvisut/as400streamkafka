<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { Upload, Plus, Play, Pause, Square, FileText, RefreshCw, X, Database, Table, ChevronRight, ChevronLeft, Check, Trash2, Eye, Radio } from 'lucide-svelte';
	import { api, type InitialLoadJob, type Stream, type SourceConnection } from '$lib/utils/api';
	import ConfirmModal from '$lib/components/ConfirmModal.svelte';

	let activeJobs: InitialLoadJob[] = [];
	let completedJobs: InitialLoadJob[] = [];
	let pendingJobs: InitialLoadJob[] = [];
	let sources: SourceConnection[] = [];
	let streams: Stream[] = [];
	let loading = true;
	let error = '';
	let success = '';
	let refreshInterval: ReturnType<typeof setInterval> | null = null;

	// Wizard state
	let showWizard = false;
	let wizardStep = 1;
	let formName = '';
	let formBatchSize = 5000;
	let formParallelTables = 2;
	let selectedStreamIds: string[] = [];
	let creatingJob = false;

	// Job details modal
	let showDetailsModal = false;
	let detailsJob: InitialLoadJob | null = null;

	// Confirmation modal state
	let showCancelModal = false;
	let jobToCancel: InitialLoadJob | null = null;

	// Delete modal state
	let showDeleteModal = false;
	let jobToDelete: InitialLoadJob | null = null;

	// Clear all completed modal state
	let showClearAllModal = false;
	let clearingAll = false;

	onMount(async () => {
		await loadJobs();
		// Auto-refresh every 3 seconds for progress updates
		refreshInterval = setInterval(loadJobs, 3000);
	});

	onDestroy(() => {
		if (refreshInterval) {
			clearInterval(refreshInterval);
		}
	});

	async function loadJobs() {
		try {
			const [jobsRes, sourcesRes, streamsRes] = await Promise.all([
				api.get<{ success: boolean; data: InitialLoadJob[]; total: number }>('/initial-loads'),
				api.get<{ success: boolean; data: SourceConnection[] }>('/sources'),
				api.get<{ success: boolean; data: Stream[] }>('/streams')
			]);

			if (jobsRes.success) {
				const allJobs = jobsRes.data || [];
				activeJobs = allJobs.filter((j) => j.status === 'running' || j.status === 'paused');
				pendingJobs = allJobs.filter((j) => j.status === 'pending');
				completedJobs = allJobs.filter(
					(j) => j.status === 'completed' || j.status === 'failed' || j.status === 'cancelled'
				);
			}
			if (sourcesRes.success) sources = sourcesRes.data || [];
			if (streamsRes.success) streams = streamsRes.data || [];
		} catch (err: any) {
			if (loading) {
				error = err.message || 'Failed to load jobs';
			}
		} finally {
			loading = false;
		}
	}

	// Wizard functions
	function openWizard() {
		formName = '';
		formBatchSize = 5000;
		formParallelTables = 2;
		selectedStreamIds = [];
		wizardStep = 1;
		error = '';
		showWizard = true;
	}

	function closeWizard() {
		showWizard = false;
		wizardStep = 1;
	}

	function nextStep() {
		if (wizardStep < 2) wizardStep++;
	}

	function prevStep() {
		if (wizardStep > 1) wizardStep--;
	}

	function toggleStreamSelection(id: string) {
		if (selectedStreamIds.includes(id)) {
			selectedStreamIds = selectedStreamIds.filter(s => s !== id);
		} else {
			selectedStreamIds = [...selectedStreamIds, id];
		}
	}

	function selectAllStreams() {
		selectedStreamIds = filteredStreams.map(s => s.id);
	}

	function deselectAllStreams() {
		selectedStreamIds = [];
	}

	$: filteredStreams = streams.filter(s => s.is_active);

	async function createInitialLoadJob() {
		if (selectedStreamIds.length === 0) {
			error = 'Please select at least one stream';
			return;
		}

		creatingJob = true;
		error = '';
		success = '';

		try {
			const jobName = formName || `Load ${new Date().toISOString().slice(0, 10)} - ${selectedStreamIds.length} streams`;

			// Get source connection from first selected stream
			const firstStream = streams.find(s => selectedStreamIds.includes(s.id));
			const sourceId = firstStream?.source_connection_id;

			await api.post('/initial-loads', {
				name: jobName,
				source_connection_id: sourceId,
				stream_ids: selectedStreamIds,
				batch_size: formBatchSize,
				parallel_tables: formParallelTables
			});

			success = `Initial load job "${jobName}" created successfully`;
			closeWizard();
			await loadJobs();
		} catch (err: any) {
			error = err.message || 'Failed to create job';
		} finally {
			creatingJob = false;
		}
	}

	async function startJob(id: string) {
		error = '';
		success = '';
		try {
			await api.post(`/initial-loads/${id}/start`);
			success = 'Job started';
			await loadJobs();
		} catch (err: any) {
			error = err.message || 'Failed to start job';
		}
	}

	async function deleteJob(job: InitialLoadJob) {
		error = '';
		success = '';
		try {
			await api.delete(`/initial-loads/${job.id}`);
			success = `Job "${job.name}" deleted`;
			await loadJobs();
		} catch (err: any) {
			error = err.message || 'Failed to delete job';
		}
		jobToDelete = null;
	}

	async function clearAllCompleted() {
		error = '';
		success = '';
		clearingAll = true;

		try {
			const jobsToDelete = completedJobs.filter((j) =>
				['completed', 'failed', 'cancelled'].includes(j.status)
			);

			let deletedCount = 0;
			for (const job of jobsToDelete) {
				try {
					await api.delete(`/initial-loads/${job.id}`);
					deletedCount++;
				} catch (err) {
					// Continue deleting other jobs even if one fails
				}
			}

			if (deletedCount === jobsToDelete.length) {
				success = `Cleared ${deletedCount} completed job(s)`;
			} else if (deletedCount > 0) {
				success = `Cleared ${deletedCount} of ${jobsToDelete.length} job(s). Some deletions failed.`;
			} else {
				error = 'Failed to clear completed jobs';
			}

			await loadJobs();
		} catch (err: any) {
			error = err.message || 'Failed to clear completed jobs';
		} finally {
			clearingAll = false;
			showClearAllModal = false;
		}
	}

	async function viewJobDetails(job: InitialLoadJob) {
		detailsJob = job;
		showDetailsModal = true;
	}

	function formatNumber(num: number): string {
		return new Intl.NumberFormat().format(num);
	}

	function formatDate(dateStr: string): string {
		const date = new Date(dateStr);
		return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
	}

	function calculateDuration(started?: string, completed?: string): string {
		if (!started || !completed) return 'N/A';
		const start = new Date(started).getTime();
		const end = new Date(completed).getTime();
		const diff = Math.floor((end - start) / 1000);
		const minutes = Math.floor(diff / 60);
		const seconds = diff % 60;
		return `${minutes}m ${seconds}s`;
	}

	function getProgressPercent(job: InitialLoadJob): number {
		// Use row-based progress only when we have a known total (total_rows > 0 means it was set)
		if (job.total_rows > 0 && job.total_rows >= job.processed_rows) {
			return Math.min(100, Math.round((job.processed_rows / job.total_rows) * 100));
		}
		return 0;
	}

	function getEstimatedTime(job: InitialLoadJob): string {
		if (job.status !== 'running' || !job.started_at || job.processed_rows === 0) {
			return '';
		}
		const startTime = new Date(job.started_at).getTime();
		const elapsed = (Date.now() - startTime) / 1000;
		const rowsPerSec = job.processed_rows / elapsed;
		if (rowsPerSec <= 0) return '';

		const remainingRows = job.total_rows - job.processed_rows;
		const remainingSecs = remainingRows / rowsPerSec;

		if (remainingSecs < 60) {
			return `~${Math.round(remainingSecs)}s remaining`;
		} else if (remainingSecs < 3600) {
			return `~${Math.round(remainingSecs / 60)}m remaining`;
		} else {
			const hours = Math.floor(remainingSecs / 3600);
			const mins = Math.round((remainingSecs % 3600) / 60);
			return `~${hours}h ${mins}m remaining`;
		}
	}

	function getThroughput(job: InitialLoadJob): string {
		if (job.status !== 'running' || !job.started_at || job.processed_rows === 0) {
			return '';
		}
		const startTime = new Date(job.started_at).getTime();
		const elapsed = (Date.now() - startTime) / 1000;
		const rowsPerSec = Math.round(job.processed_rows / elapsed);
		return `${formatNumber(rowsPerSec)} rows/sec`;
	}

	function getStreamName(id?: string): string {
		if (!id) return 'Unknown';
		return streams.find((s) => s.id === id)?.name || 'Unknown';
	}

	function openCancelModal(job: InitialLoadJob) {
		jobToCancel = job;
		showCancelModal = true;
	}

	// Computed values for the cancel modal
	$: cancelJobName = jobToCancel?.name || jobToCancel?.id || '';
	$: cancelJobProgress = jobToCancel ? getProgressPercent(jobToCancel) : 0;
	$: cancelMessage = `Job "${cancelJobName}" is ${cancelJobProgress}% complete.`;
	$: cancelDetails = jobToCancel ? [
		'Stop all active data loads immediately',
		'Partial data will remain in Kafka topics',
		'Require manual cleanup or full restart'
	] : [];

	async function confirmCancel() {
		if (!jobToCancel) return;
		try {
			await api.post(`/initial-loads/${jobToCancel.id}/cancel`);
			await loadJobs();
		} catch (err: any) {
			error = err.message || 'Failed to cancel job';
		}
		jobToCancel = null;
	}
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold text-foreground">Initial Data Load</h1>
			<p class="text-muted-foreground">Load initial data from AS/400 to Kafka</p>
		</div>
		<div class="flex items-center gap-2">
			<button
				class="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-sm text-foreground hover:bg-muted"
				on:click={() => loadJobs()}
			>
				<RefreshCw class="h-4 w-4" />
				Refresh
			</button>
			<button
				class="flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
				on:click={openWizard}
				disabled={sources.length === 0 || streams.length === 0}
			>
				<Plus class="h-4 w-4" />
				New Job
			</button>
		</div>
	</div>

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

	<!-- Pending Jobs Section -->
	{#if pendingJobs.length > 0}
		<div class="rounded-lg border border-border bg-card p-6">
			<div class="mb-4 flex items-center gap-2">
				<FileText class="h-5 w-5 text-muted-foreground" />
				<h2 class="text-lg font-semibold">Pending Jobs</h2>
			</div>

			<div class="space-y-3">
				{#each pendingJobs as job}
					<div class="flex items-center justify-between rounded-md border border-border bg-background p-4">
						<div>
							<p class="font-medium text-foreground">{job.name || job.id}</p>
							<p class="text-sm text-muted-foreground">
								Stream: {getStreamName(job.stream_id)} • Created {formatDate(job.created_at)}
							</p>
						</div>
						<div class="flex items-center gap-2">
							<button
								class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-primary-foreground hover:bg-primary/90"
								on:click={() => startJob(job.id)}
							>
								<Play class="h-4 w-4 inline mr-1" /> Start
							</button>
							<button
								class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-destructive"
								on:click={() => { jobToDelete = job; showDeleteModal = true; }}
								title="Delete"
							>
								<Trash2 class="h-4 w-4" />
							</button>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}

	<!-- Active Jobs -->
	<div class="rounded-lg border border-border bg-card p-6">
		<div class="mb-4 flex items-center gap-2">
			<Upload class="h-5 w-5 text-primary" />
			<h2 class="text-lg font-semibold">Active Jobs</h2>
		</div>

		{#if loading}
			<div class="flex items-center justify-center py-8">
				<p class="text-muted-foreground">Loading...</p>
			</div>
		{:else if error}
			<div class="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
				{error}
			</div>
		{:else if activeJobs.length === 0}
			<div class="py-8 text-center text-muted-foreground">
				<p>No active jobs</p>
			</div>
		{:else}
			{#each activeJobs as job}
			<div class="rounded-md border border-border bg-background p-4">
				<div class="flex items-center justify-between">
					<div>
						<p class="font-medium text-foreground">{job.name || job.id}</p>
						<p class="text-sm text-muted-foreground">
							Status: {job.status} • Stream: {getStreamName(job.stream_id)}
						</p>
					</div>
					<span
						class="rounded-full px-2 py-0.5 text-xs {job.status === 'running'
							? 'bg-blue-500/10 text-blue-500'
							: job.status === 'paused'
								? 'bg-yellow-500/10 text-yellow-500'
								: 'bg-gray-500/10 text-gray-500'}"
					>
						{job.status === 'running' ? 'In Progress' : job.status}
					</span>
				</div>

				<!-- Progress -->
				<div class="mt-4">
					<div class="flex justify-between text-sm mb-1">
						<span class="text-foreground">Overall Progress</span>
						<span class="text-muted-foreground">
							{getProgressPercent(job)}%
						</span>
					</div>
					<div class="h-2 w-full rounded-full bg-muted">
						<div
							class="h-2 rounded-full bg-primary transition-all duration-300"
							style="width: {getProgressPercent(job)}%"
						/>
					</div>
				</div>

				<!-- Summary -->
				<div class="mt-4 space-y-2">
					<div class="flex items-center justify-between text-sm">
						<div class="space-y-1">
							<p class="text-muted-foreground">
								Records: {formatNumber(job.processed_rows)}{job.total_rows > 0 ? ` / ${formatNumber(job.total_rows)}` : ''} rows
								{#if job.status === 'running' && job.processed_rows < job.total_rows}
									<span class="inline-block ml-1 animate-pulse text-primary">●</span>
								{/if}
							</p>
							{#if getThroughput(job)}
								<p class="text-xs text-muted-foreground">
									Speed: {getThroughput(job)}
								</p>
							{/if}
							{#if getEstimatedTime(job)}
								<p class="text-xs text-primary">
									{getEstimatedTime(job)}
								</p>
							{/if}
						</div>
						<div class="flex gap-2">
							<button
								on:click={() => viewJobDetails(job)}
								class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-foreground"
								title="View details"
							>
								<Eye class="h-4 w-4" />
							</button>
							{#if job.status === 'running'}
								<button
									on:click={async () => {
										try {
											await api.post(`/initial-loads/${job.id}/pause`);
											await loadJobs();
										} catch (err) {
											error = 'Failed to pause job';
										}
									}}
									class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-yellow-500"
									title="Pause job"
								>
									<Pause class="h-4 w-4" />
								</button>
							{:else if job.status === 'paused'}
								<button
									on:click={async () => {
										try {
											await api.post(`/initial-loads/${job.id}/resume`);
											await loadJobs();
										} catch (err) {
											error = 'Failed to resume job';
										}
									}}
									class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-emerald-500"
									title="Resume job"
								>
									<Play class="h-4 w-4" />
								</button>
							{/if}
							{#if job.status === 'running' || job.status === 'paused'}
								<button
									on:click={() => openCancelModal(job)}
									class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-destructive"
									title="Cancel job"
								>
									<Square class="h-4 w-4" />
								</button>
							{/if}
						</div>
					</div>
				</div>
			</div>
			{/each}
		{/if}
	</div>

	<!-- Completed Jobs -->
	<div class="rounded-lg border border-border bg-card p-6">
		<div class="mb-4 flex items-center justify-between">
			<h2 class="text-lg font-semibold">Completed Jobs ({completedJobs.length})</h2>
			{#if completedJobs.length > 0}
				<button
					class="flex items-center gap-2 rounded-md border border-destructive/50 bg-destructive/10 px-3 py-1.5 text-sm font-medium text-destructive hover:bg-destructive/20 disabled:opacity-50"
					on:click={() => (showClearAllModal = true)}
					disabled={clearingAll}
				>
					{#if clearingAll}
						<RefreshCw class="h-4 w-4 animate-spin" />
					{:else}
						<Trash2 class="h-4 w-4" />
					{/if}
					Clear All
				</button>
			{/if}
		</div>

		{#if loading}
			<div class="flex items-center justify-center py-8">
				<p class="text-muted-foreground">Loading...</p>
			</div>
		{:else if completedJobs.length === 0}
			<div class="py-8 text-center text-muted-foreground">
				<p>No completed jobs</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<table class="w-full">
					<thead>
						<tr class="border-b border-border text-left text-sm text-muted-foreground">
							<th class="pb-3 font-medium">Job Name</th>
							<th class="pb-3 font-medium">Stream</th>
							<th class="pb-3 font-medium">Records</th>
							<th class="pb-3 font-medium">Duration</th>
							<th class="pb-3 font-medium">Status</th>
							<th class="pb-3 font-medium">Date</th>
							<th class="pb-3 font-medium text-right">Actions</th>
						</tr>
					</thead>
					<tbody>
						{#each completedJobs as job}
							<tr class="border-b border-border text-sm">
								<td class="py-3 font-medium text-foreground">{job.name || job.id}</td>
								<td class="py-3 text-muted-foreground">{getStreamName(job.stream_id)}</td>
								<td class="py-3 text-muted-foreground">{formatNumber(job.processed_rows)}</td>
								<td class="py-3 text-muted-foreground">
									{calculateDuration(job.started_at, job.completed_at)}
								</td>
								<td class="py-3">
									<span
										class="rounded-full px-2 py-0.5 text-xs {job.status === 'completed'
											? 'bg-green-500/10 text-green-500'
											: job.status === 'failed'
												? 'bg-red-500/10 text-red-500'
												: 'bg-yellow-500/10 text-yellow-500'}"
									>
										{job.status}
									</span>
								</td>
								<td class="py-3 text-muted-foreground">
									{job.completed_at ? formatDate(job.completed_at) : formatDate(job.created_at)}
								</td>
								<td class="py-3 text-right">
									<button
										class="rounded p-1 text-muted-foreground hover:bg-muted hover:text-destructive"
										on:click={() => {
											jobToDelete = job;
											showDeleteModal = true;
										}}
										title="Delete job"
									>
										<Trash2 class="h-4 w-4" />
									</button>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</div>
</div>

<!-- Cancel Confirmation Modal -->
<ConfirmModal
	bind:show={showCancelModal}
	title="Cancel Initial Load?"
	message={cancelMessage}
	details={cancelDetails}
	warning="This operation cannot be undone."
	confirmLabel="Cancel Job"
	cancelLabel="Go Back"
	variant="danger"
	onConfirm={confirmCancel}
/>

<!-- Delete Confirmation Modal -->
<ConfirmModal
	bind:show={showDeleteModal}
	title="Delete Job?"
	message={'Delete job "' + (jobToDelete?.name || '') + '"?'}
	details={['Job configuration will be removed', 'This cannot be undone']}
	warning="Are you sure?"
	confirmLabel="Delete"
	cancelLabel="Cancel"
	variant="danger"
	onConfirm={() => jobToDelete && deleteJob(jobToDelete)}
/>

<!-- Clear All Completed Confirmation Modal -->
<ConfirmModal
	bind:show={showClearAllModal}
	title="Clear All Completed Jobs?"
	message={`Delete all ${completedJobs.length} completed job(s)?`}
	details={[
		'All completed, failed, and cancelled jobs will be removed',
		'Job history will be permanently deleted',
		'This cannot be undone'
	]}
	warning="Are you sure you want to clear all?"
	confirmLabel={clearingAll ? 'Clearing...' : 'Clear All'}
	cancelLabel="Cancel"
	variant="danger"
	onConfirm={clearAllCompleted}
/>

<!-- Job Details Modal -->
{#if showDetailsModal && detailsJob}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
		<div class="w-full max-w-2xl rounded-xl border border-border bg-card shadow-2xl max-h-[80vh] overflow-hidden flex flex-col">
			<div class="border-b border-border px-6 py-4 flex items-center justify-between">
				<div>
					<h2 class="text-lg font-semibold text-foreground">{detailsJob.name}</h2>
					<p class="text-sm text-muted-foreground">Job Progress Details</p>
				</div>
				<button
					class="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
					on:click={() => { showDetailsModal = false; detailsJob = null; }}
				>
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="p-6 overflow-y-auto flex-1">
				<!-- Overall Progress -->
				<div class="mb-6">
					<div class="flex justify-between text-sm mb-2">
						<span class="font-medium text-foreground">Overall Progress</span>
						<span class="text-muted-foreground">{getProgressPercent(detailsJob)}%</span>
					</div>
					<div class="h-3 w-full rounded-full bg-muted">
						<div
							class="h-3 rounded-full bg-primary transition-all duration-300"
							style="width: {getProgressPercent(detailsJob)}%"
						/>
					</div>
					<div class="mt-2 grid grid-cols-2 gap-4 text-sm">
						<div>
							<span class="text-muted-foreground">Stream:</span>
							<span class="ml-1 text-foreground">{getStreamName(detailsJob.stream_id)}</span>
						</div>
						<div>
							<span class="text-muted-foreground">Rows:</span>
							<span class="ml-1 text-foreground">{formatNumber(detailsJob.processed_rows)}{detailsJob.total_rows > 0 ? ` / ${formatNumber(detailsJob.total_rows)}` : ''}</span>
						</div>
						{#if getThroughput(detailsJob)}
							<div>
								<span class="text-muted-foreground">Speed:</span>
								<span class="ml-1 text-foreground">{getThroughput(detailsJob)}</span>
							</div>
						{/if}
						{#if getEstimatedTime(detailsJob)}
							<div>
								<span class="text-muted-foreground">ETA:</span>
								<span class="ml-1 text-primary">{getEstimatedTime(detailsJob)}</span>
							</div>
						{/if}
					</div>
				</div>

				{#if detailsJob.error_message}
					<div class="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
						{detailsJob.error_message}
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}

<!-- Create Job Wizard -->
{#if showWizard}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
		<div class="w-full max-w-2xl rounded-xl border border-border bg-card shadow-2xl">
			<!-- Wizard Header -->
			<div class="border-b border-border px-6 py-4">
				<div class="flex items-center justify-between">
					<div>
						<h2 class="text-lg font-semibold text-foreground">Create Initial Load Job</h2>
						<p class="text-sm text-muted-foreground">Load existing data from AS/400 to Kafka</p>
					</div>
					<button
						class="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
						on:click={closeWizard}
					>
						<X class="h-5 w-5" />
					</button>
				</div>

				<!-- Step Indicator -->
				<div class="mt-4 flex items-center">
					<div class="flex items-center gap-2 flex-1">
						<div class="flex h-8 w-8 items-center justify-center rounded-full {wizardStep >= 1 ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}">
							{#if wizardStep > 1}
								<Check class="h-4 w-4" />
							{:else}
								<Radio class="h-4 w-4" />
							{/if}
						</div>
						<span class="text-sm font-medium {wizardStep >= 1 ? 'text-foreground' : 'text-muted-foreground'}">Select Streams</span>
						<div class="mx-2 flex-1 h-0.5 {wizardStep > 1 ? 'bg-primary' : 'bg-muted'}"></div>
					</div>
					<div class="flex items-center gap-2">
						<div class="flex h-8 w-8 items-center justify-center rounded-full {wizardStep >= 2 ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}">
							<Table class="h-4 w-4" />
						</div>
						<span class="text-sm font-medium {wizardStep >= 2 ? 'text-foreground' : 'text-muted-foreground'}">Configure</span>
					</div>
				</div>
			</div>

			<!-- Wizard Content -->
			<div class="p-6">
				{#if wizardStep === 1}
					<div class="space-y-4">
						<div>
							<label for="job-name" class="block text-sm font-medium text-foreground">Job Name (optional)</label>
							<input
								id="job-name"
								type="text"
								class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
								bind:value={formName}
								placeholder="Auto-generated if empty"
							/>
						</div>

						<div>
							<div class="flex items-center justify-between mb-2">
								<label class="block text-sm font-medium text-foreground">
									Select Streams ({selectedStreamIds.length} of {filteredStreams.length})
								</label>
								<div class="flex gap-2 text-sm">
									<button class="text-primary hover:underline" on:click={selectAllStreams}>Select All</button>
									<span class="text-muted-foreground">|</span>
									<button class="text-primary hover:underline" on:click={deselectAllStreams}>Clear</button>
								</div>
							</div>
							<div class="max-h-48 overflow-y-auto rounded-md border border-border">
								{#if filteredStreams.length === 0}
									<div class="p-4 text-center text-muted-foreground text-sm">
										No active streams found.
										<a href="/mappings" class="text-primary hover:underline">Create streams first</a>.
									</div>
								{:else}
									{#each filteredStreams as stream}
										<button
										type="button"
										class="flex w-full cursor-pointer items-center gap-3 border-b border-border px-4 py-2 text-left last:border-b-0 hover:bg-muted/50"
										on:click={() => toggleStreamSelection(stream.id)}
									>
											<input
												type="checkbox"
												class="h-4 w-4 rounded border-input pointer-events-none"
												checked={selectedStreamIds.includes(stream.id)}
												tabindex="-1"
											/>
											<div class="flex-1 min-w-0">
												<p class="font-medium text-foreground text-sm truncate">{stream.name}</p>
												<p class="text-xs text-muted-foreground truncate">{stream.source_table} → <code class="rounded bg-muted px-1">{stream.kafka_topic}</code></p>
											</div>
										</button>
									{/each}
								{/if}
							</div>
						</div>
					</div>
				{:else if wizardStep === 2}
					<div class="space-y-4">
						<div class="grid grid-cols-2 gap-4">
							<div>
								<label for="batch-size" class="block text-sm font-medium text-foreground">Batch Size</label>
								<input
									id="batch-size"
									type="number"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formBatchSize}
									min="100"
									max="50000"
								/>
								<p class="text-xs text-muted-foreground mt-1">Rows per batch (100-50000)</p>
							</div>
							<div>
								<label for="parallel-tables" class="block text-sm font-medium text-foreground">Parallel Streams</label>
								<input
									id="parallel-tables"
									type="number"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formParallelTables}
									min="1"
									max="8"
								/>
								<p class="text-xs text-muted-foreground mt-1">Streams to load simultaneously (1-8)</p>
							</div>
						</div>

						<!-- Summary -->
						<div class="rounded-md border border-border bg-muted/50 p-4">
							<h4 class="font-medium text-foreground mb-2">Summary</h4>
							<dl class="grid grid-cols-2 gap-2 text-sm">
								<dt class="text-muted-foreground">Streams to load:</dt>
								<dd class="text-foreground">{selectedStreamIds.length}</dd>
								<dt class="text-muted-foreground">Batch size:</dt>
								<dd class="text-foreground">{formatNumber(formBatchSize)} rows</dd>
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
							disabled={selectedStreamIds.length === 0}
						>
							Next <ChevronRight class="h-4 w-4" />
						</button>
					{:else}
						<button
							class="flex items-center gap-1 rounded-md bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-700 disabled:opacity-50"
							on:click={createInitialLoadJob}
							disabled={creatingJob}
						>
							{#if creatingJob}
								<RefreshCw class="h-4 w-4 animate-spin" /> Creating...
							{:else}
								<Upload class="h-4 w-4" /> Create Job
							{/if}
						</button>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
