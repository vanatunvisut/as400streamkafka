<script lang="ts">
	import { onMount } from 'svelte';
	import { Plus, Pencil, Trash2, X, ToggleLeft, ToggleRight, Search, RefreshCw, Server } from 'lucide-svelte';
	import { api, type Stream, type SourceConnection, type TableInfo } from '$lib/utils/api';
	import SetupContextAlert from '$lib/components/SetupContextAlert.svelte';
	import SetupNextStepBanner from '$lib/components/SetupNextStepBanner.svelte';
	import ConfirmModal from '$lib/components/ConfirmModal.svelte';
	import { setupWizard } from '$lib/stores/setupWizard';

	let streams: Stream[] = [];
	let sources: SourceConnection[] = [];
	let loading = true;
	let error = '';
	let success = '';
	let modalError = '';

	// Setup wizard state
	let showNextStepBanner = false;

	let showModal = false;
	let modalMode: 'create' | 'edit' = 'create';
	let editingId: string | null = null;

	// Delete confirmation modal state
	let showDeleteModal = false;
	let streamToDelete: Stream | null = null;

	// Form fields
	let formName = '';
	let formSourceId = '';
	let formSourceTable = '';
	let formKafkaTopic = '';
	let formIsActive = true;

	// Table data from API
	let sourceTables: TableInfo[] = [];
	let loadingTables = false;
	let tableSearchQuery = '';

	onMount(async () => {
		await loadData();
	});

	async function loadData() {
		loading = true;
		try {
			const [streamsRes, sourcesRes] = await Promise.all([
				api.get<{ success: boolean; data: Stream[]; total: number }>('/streams'),
				api.get<{ success: boolean; data: SourceConnection[] }>('/sources')
			]);

			if (streamsRes.success) streams = streamsRes.data || [];
			if (sourcesRes.success) sources = sourcesRes.data || [];
		} catch (err: any) {
			error = err.message || 'Failed to load data';
		} finally {
			loading = false;
		}
	}

	function resetForm() {
		formName = '';
		formSourceId = '';
		formSourceTable = '';
		formKafkaTopic = '';
		formIsActive = true;
		sourceTables = [];
		tableSearchQuery = '';
		modalError = '';
	}

	function openCreateModal() {
		modalMode = 'create';
		editingId = null;
		resetForm();
		showModal = true;
	}

	async function openEditModal(stream: Stream) {
		modalMode = 'edit';
		editingId = stream.id;
		resetForm();

		formName = stream.name;
		formSourceId = stream.source_connection_id;
		formSourceTable = stream.source_table;
		formKafkaTopic = stream.kafka_topic;
		formIsActive = stream.is_active;

		// Load tables for the source
		await loadSourceTables(stream.source_connection_id);

		showModal = true;
	}

	// Load tables when source connection changes
	async function handleSourceChange() {
		formSourceTable = '';
		formKafkaTopic = '';
		sourceTables = [];

		if (formSourceId) {
			await loadSourceTables(formSourceId);
		}
	}

	async function loadSourceTables(sourceId: string) {
		loadingTables = true;
		modalError = '';
		try {
			const res = await api.get<{ success: boolean; data: TableInfo[] }>(`/sources/${sourceId}/tables`);
			if (res.success) {
				sourceTables = res.data || [];
			}
		} catch (err: any) {
			modalError = `Failed to load tables: ${err.message}`;
			sourceTables = [];
		} finally {
			loadingTables = false;
		}
	}

	// Handle table selection - auto-generate Kafka topic name
	function handleTableSelect(tableName: string) {
		formSourceTable = tableName;

		// Auto-generate Kafka topic name if empty or matches previous auto-generated value
		const autoTopic = generateKafkaTopic(tableName);
		if (!formKafkaTopic || formKafkaTopic === generateKafkaTopic(formSourceTable)) {
			formKafkaTopic = autoTopic;
		}
	}

	function generateKafkaTopic(tableName: string): string {
		// Convert table name to valid Kafka topic: lowercase, replace dots with underscores
		return `400stream.${tableName.toLowerCase().replace(/\./g, '_')}`;
	}

	async function submitStream() {
		modalError = '';
		error = '';
		success = '';

		if (!formName || !formSourceId || !formSourceTable || !formKafkaTopic) {
			modalError = 'Please fill in all required fields';
			return;
		}

		// Validate Kafka topic format
		if (!/^[a-zA-Z0-9._-]+$/.test(formKafkaTopic)) {
			modalError = 'Kafka topic can only contain alphanumeric characters, dots, underscores, and hyphens';
			return;
		}

		try {
			const body = {
				name: formName,
				source_connection_id: formSourceId,
				source_table: formSourceTable,
				kafka_topic: formKafkaTopic,
				is_active: formIsActive
			};

			if (modalMode === 'create') {
				await api.post('/streams', body);
				success = 'Stream created';

				// Trigger setup wizard banner on successful creation
				setupWizard.completeStep(2);
				showNextStepBanner = true;
			} else if (editingId) {
				await api.put(`/streams/${editingId}`, body);
				success = 'Stream updated';
			}

			showModal = false;
			await loadData();
		} catch (err: any) {
			modalError = err.message || 'Failed to save stream';
		}
	}

	function handleDismissBanner() {
		showNextStepBanner = false;
	}

	function openDeleteModal(stream: Stream) {
		streamToDelete = stream;
		showDeleteModal = true;
	}

	async function confirmDelete() {
		if (!streamToDelete) return;
		error = '';
		success = '';
		try {
			await api.delete(`/streams/${streamToDelete.id}`);
			success = 'Stream deleted';
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to delete stream';
		}
		streamToDelete = null;
	}

	async function toggleActive(stream: Stream) {
		error = '';
		success = '';
		try {
			await api.put(`/streams/${stream.id}`, {
				...stream,
				is_active: !stream.is_active
			});
			success = `Stream ${stream.is_active ? 'deactivated' : 'activated'}`;
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to update stream';
		}
	}

	function getSourceName(id: string): string {
		return sources.find((s) => s.id === id)?.name || 'Unknown';
	}

	// Filter tables by search query
	$: filteredTables = sourceTables.filter(
		(t) =>
			t.name.toLowerCase().includes(tableSearchQuery.toLowerCase()) ||
			t.library.toLowerCase().includes(tableSearchQuery.toLowerCase())
	);
</script>

<div class="space-y-6">
	<!-- Setup Context Alert -->
	{#if !loading && streams.length === 0 && sources.length > 0}
		<SetupContextAlert
			step={2}
			title="Create Streams"
			description="Step 1 complete! Now define which AS/400 tables to stream to Kafka topics."
		/>
	{/if}

	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold text-foreground">Streams</h1>
			<p class="text-muted-foreground">Define AS/400 tables to stream to Kafka topics</p>
		</div>
		<button
			class="flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
			on:click={openCreateModal}
		>
			<Plus class="h-4 w-4" />
			New Stream
		</button>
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

	<div class="rounded-lg border border-border bg-card">
		{#if loading}
			<div class="flex items-center justify-center py-12">
				<p class="text-muted-foreground">Loading...</p>
			</div>
		{:else if streams.length === 0}
			<div class="py-12 text-center text-muted-foreground">
				<p>No streams found</p>
				<p class="mt-2 text-sm">Create a stream to start replicating data to Kafka</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<table class="w-full">
					<thead class="border-b border-border bg-muted/50">
						<tr>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Name</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Source</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Source Table</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Kafka Topic</th>
							<th class="px-4 py-3 text-left text-xs font-medium uppercase text-muted-foreground">Status</th>
							<th class="px-4 py-3 text-right text-xs font-medium uppercase text-muted-foreground">Actions</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-border">
						{#each streams as stream}
							<tr class="hover:bg-muted/30">
								<td class="px-4 py-3">
									<span class="font-medium text-foreground">{stream.name}</span>
								</td>
								<td class="px-4 py-3">
									<div class="flex items-center gap-2">
										<Server class="h-4 w-4 text-muted-foreground" />
										<span class="text-sm text-foreground">{getSourceName(stream.source_connection_id)}</span>
									</div>
								</td>
								<td class="px-4 py-3">
									<span class="text-sm text-foreground">{stream.source_table}</span>
								</td>
								<td class="px-4 py-3">
									<code class="rounded bg-muted px-2 py-1 text-xs text-foreground">{stream.kafka_topic}</code>
								</td>
								<td class="px-4 py-3">
									<button
										class="flex items-center gap-1"
										on:click={() => toggleActive(stream)}
										title={stream.is_active ? 'Click to deactivate' : 'Click to activate'}
									>
										{#if stream.is_active}
											<span class="inline-flex items-center rounded-full bg-emerald-500/10 px-2 py-1 text-xs font-medium text-emerald-500">
												Active
											</span>
										{:else}
											<span class="inline-flex items-center rounded-full bg-gray-500/10 px-2 py-1 text-xs font-medium text-gray-500">
												Inactive
											</span>
										{/if}
									</button>
								</td>
								<td class="px-4 py-3 text-right">
									<div class="flex items-center justify-end gap-1">
										<button
											class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-foreground"
											on:click={() => openEditModal(stream)}
											title="Edit stream"
										>
											<Pencil class="h-4 w-4" />
										</button>
										<button
											class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-destructive"
											on:click={() => openDeleteModal(stream)}
											title="Delete stream"
										>
											<Trash2 class="h-4 w-4" />
										</button>
									</div>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</div>

	{#if showModal}
		<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40">
			<div class="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-lg border border-border bg-card p-6 shadow-xl">
				<div class="mb-4 flex items-center justify-between">
					<h2 class="text-lg font-semibold text-foreground">
						{modalMode === 'create' ? 'New' : 'Edit'} Stream
					</h2>
					<button
						class="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
						on:click={() => (showModal = false)}
					>
						<X class="h-4 w-4" />
					</button>
				</div>

				{#if modalError}
					<div class="mb-4 rounded-md bg-destructive/10 p-3 text-sm text-destructive">
						{modalError}
					</div>
				{/if}

				<div class="space-y-4">
					<!-- Name -->
					<div>
						<label for="stream-name" class="block text-xs font-medium text-foreground">Stream Name *</label>
						<input
							id="stream-name"
							class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
							bind:value={formName}
							placeholder="e.g., Customer Orders Stream"
							required
						/>
					</div>

					<!-- Source Connection -->
					<div>
						<label for="source-connection" class="block text-xs font-medium text-foreground">Source Connection *</label>
						<select
							id="source-connection"
							class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
							bind:value={formSourceId}
							on:change={handleSourceChange}
						>
							<option value="">Select source...</option>
							{#each sources as source}
								<option value={source.id}>{source.name} ({source.host})</option>
							{/each}
						</select>
					</div>

					<!-- Source Table -->
					<div>
						<label class="block text-xs font-medium text-foreground">Source Table *</label>
						{#if !formSourceId}
							<p class="mt-1 text-sm text-muted-foreground">Please select a source connection first</p>
						{:else if loadingTables}
							<div class="mt-1 flex items-center gap-2 rounded-md border border-input bg-muted/50 px-3 py-2 text-sm text-muted-foreground">
								<RefreshCw class="h-4 w-4 animate-spin" />
								Loading tables...
							</div>
						{:else if sourceTables.length === 0}
							<div class="mt-1 rounded-md border border-input bg-muted/50 px-3 py-2 text-sm text-muted-foreground">
								No tables found. <button class="text-primary underline" on:click={() => loadSourceTables(formSourceId)}>Retry</button>
							</div>
						{:else}
							<div class="mt-1 space-y-2">
								<!-- Search -->
								<div class="relative">
									<Search class="absolute left-2 top-2.5 h-4 w-4 text-muted-foreground" />
									<input
										class="w-full rounded-md border border-input bg-background pl-8 pr-3 py-2 text-sm"
										placeholder="Search tables..."
										bind:value={tableSearchQuery}
									/>
								</div>
								<!-- Table list -->
								<div class="max-h-48 overflow-y-auto rounded-md border border-input">
									{#each filteredTables as table}
										<button
											type="button"
											class="flex w-full items-center justify-between px-3 py-2 text-left text-sm hover:bg-muted {formSourceTable === table.name ? 'bg-primary/10 text-primary' : 'text-foreground'}"
											on:click={() => handleTableSelect(table.name)}
										>
											<span>
												<span class="font-medium">{table.name}</span>
												<span class="ml-1 text-xs text-muted-foreground">({table.library})</span>
											</span>
										</button>
									{/each}
									{#if filteredTables.length === 0}
										<p class="px-3 py-2 text-sm text-muted-foreground">No tables match your search</p>
									{/if}
								</div>
							</div>
						{/if}
						{#if formSourceTable}
							<p class="mt-1 text-xs text-emerald-500">Selected: {formSourceTable}</p>
						{/if}
					</div>

					<!-- Kafka Topic -->
					<div>
						<label for="kafka-topic" class="block text-xs font-medium text-foreground">Kafka Topic *</label>
						<input
							id="kafka-topic"
							class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm font-mono"
							bind:value={formKafkaTopic}
							placeholder="e.g., 400stream.mylib_orders"
							required
						/>
						<p class="mt-1 text-xs text-muted-foreground">
							Only alphanumeric characters, dots, underscores, and hyphens allowed
						</p>
					</div>

					<!-- Status toggle -->
					<div class="flex items-center gap-2">
						<button
							type="button"
							class="text-muted-foreground"
							on:click={() => (formIsActive = !formIsActive)}
						>
							{#if formIsActive}
								<ToggleRight class="h-6 w-6 text-emerald-500" />
							{:else}
								<ToggleLeft class="h-6 w-6" />
							{/if}
						</button>
						<span class="text-sm text-foreground">Stream is {formIsActive ? 'active' : 'inactive'}</span>
					</div>

					<div class="flex justify-end gap-2 border-t border-border pt-4">
						<button
							type="button"
							class="rounded-md px-4 py-2 text-sm text-muted-foreground hover:bg-muted"
							on:click={() => (showModal = false)}
						>
							Cancel
						</button>
						<button
							type="button"
							class="rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
							on:click={submitStream}
						>
							{modalMode === 'create' ? 'Create Stream' : 'Save Changes'}
						</button>
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- Setup Next Step Banner -->
	{#if showNextStepBanner}
		<SetupNextStepBanner
			completedStep={2}
			onDismiss={handleDismissBanner}
		/>
	{/if}
</div>

<!-- Delete Confirmation Modal -->
<ConfirmModal
	bind:show={showDeleteModal}
	title="Delete Stream?"
	message={'Are you sure you want to delete "' + (streamToDelete?.name || '') + '"?'}
	details={[
		'Any CDC jobs using this stream will be stopped',
		'Any scheduled initial loads will be cancelled'
	]}
	warning="This action cannot be undone."
	confirmLabel="Delete Stream"
	cancelLabel="Cancel"
	variant="danger"
	requireConfirmation={true}
	confirmationText={streamToDelete?.name || ''}
	onConfirm={confirmDelete}
/>
