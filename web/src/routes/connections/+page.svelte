<script lang="ts">
	import { onMount } from 'svelte';
	import { Server, Plus, TestTube, Pencil, Trash2, X, Loader } from 'lucide-svelte';
	import { api, type SourceConnection } from '$lib/utils/api';
	import ConfirmModal from '$lib/components/ConfirmModal.svelte';
	import ConnectionErrorAlert from '$lib/components/ConnectionErrorAlert.svelte';
	import SetupContextAlert from '$lib/components/SetupContextAlert.svelte';
	import SetupNextStepBanner from '$lib/components/SetupNextStepBanner.svelte';
	import { setupWizard } from '$lib/stores/setupWizard';

	let sourceConnections: SourceConnection[] = [];
	let loading = true;
	let error = '';
	let success = '';
	let modalError = '';

	// Setup wizard state
	let showNextStepBanner = false;

	type Mode = 'create' | 'edit';

	let showModal = false;
	let modalMode: Mode = 'create';
	let editingId: string | null = null;

	// Delete confirmation modal state
	let showDeleteModal = false;
	let connectionToDelete: SourceConnection | null = null;

	// Testing state
	let testingSource: string | null = null;

	let formName = '';
	let formHost = '';
	let formPort: number | null = null;
	let formLibrary = '';
	let formUsername = '';
	let formPassword = '';

	onMount(async () => {
		await loadConnections();
	});

	async function loadConnections() {
		loading = true;
		try {
			const sourcesRes = await api.get<{ success: boolean; data: SourceConnection[]; total: number }>('/sources');

			if (sourcesRes.success) {
				sourceConnections = sourcesRes.data || [];
			}
		} catch (err: any) {
			error = err.message || 'Failed to load connections';
		} finally {
			loading = false;
			setTimeout(() => (success = ''), 3000);
		}
	}

	function getStatusColor(status: string): string {
		if (status === 'online') return 'bg-green-500';
		if (status === 'error' || status === 'offline') return 'bg-red-500';
		return 'bg-gray-500';
	}

	function resetForm() {
		formName = '';
		formHost = '';
		formPort = null;
		formLibrary = '';
		formUsername = '';
		formPassword = '';
		error = '';
	}

	function openCreateModal() {
		modalMode = 'create';
		editingId = null;
		resetForm();
		showModal = true;
	}

	function openEditModal(conn: SourceConnection) {
		modalMode = 'edit';
		editingId = conn.id;
		resetForm();

		formName = conn.name;
		formHost = conn.host;
		formPort = conn.port ?? null;
		formLibrary = conn.library;
		formUsername = conn.username;

		showModal = true;
	}

	async function submitConnection() {
		modalError = '';
		error = '';
		success = '';

		try {
			const body = {
				name: formName,
				host: formHost,
				port: formPort ?? 8471,
				library: formLibrary,
				username: formUsername,
				password: formPassword
			};

			if (modalMode === 'create') {
				await api.post('/sources', body);
				success = 'Source connection created';
			} else if (editingId) {
				await api.put(`/sources/${editingId}`, body);
				success = 'Source connection updated';
			}

			showModal = false;
			await loadConnections();

			// Trigger setup wizard banner on successful creation
			if (modalMode === 'create') {
				setupWizard.completeStep(1);
				showNextStepBanner = true;
			}
		} catch (err: any) {
			modalError = err.message || 'Failed to save connection';
		}
	}

	function handleDismissBanner() {
		showNextStepBanner = false;
	}

	async function testSource(id: string) {
		error = '';
		success = '';
		testingSource = id;
		try {
			await api.post(`/sources/${id}/test`);
			success = 'Source connection test successful';
			await loadConnections();
		} catch (err: any) {
			error = err.message || 'Failed to test source connection';
		} finally {
			testingSource = null;
		}
	}

	function openDeleteSourceModal(conn: SourceConnection) {
		connectionToDelete = conn;
		showDeleteModal = true;
	}

	async function confirmDeleteSource() {
		if (!connectionToDelete) return;
		error = '';
		success = '';
		try {
			await api.delete(`/sources/${connectionToDelete.id}`);
			success = 'Source connection deleted';
			await loadConnections();
		} catch (err: any) {
			error = err.message || 'Failed to delete source connection';
		}
		connectionToDelete = null;
	}
</script>

<div class="space-y-6">
	<!-- Setup Context Alert -->
	{#if !loading}
		{#if sourceConnections.length === 0}
			<SetupContextAlert
				step={1}
				title="Connect Your AS/400"
				description="Start by creating a source connection to your AS/400 system."
			/>
		{/if}
	{/if}

	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold text-foreground">Connections</h1>
			<p class="text-muted-foreground">Manage your AS/400 source connections</p>
		</div>
		<button
			class="flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
			on:click={openCreateModal}
		>
			<Plus class="h-4 w-4" />
			New Connection
		</button>
	</div>

	{#if error}
		<ConnectionErrorAlert {error} onDismiss={() => (error = '')} />
	{/if}

	{#if success}
		<div class="rounded-md bg-emerald-500/10 p-3 text-sm text-emerald-500">
			{success}
		</div>
	{/if}

	<!-- Source Connections -->
	<div class="rounded-lg border border-border bg-card p-6">
		<div class="mb-4 flex items-center gap-2">
			<Server class="h-5 w-5 text-primary" />
			<h2 class="text-lg font-semibold">AS/400 Source Connections</h2>
		</div>

		{#if loading}
			<div class="flex items-center justify-center py-8">
				<p class="text-muted-foreground">Loading...</p>
			</div>
		{:else if error}
			<div class="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
				{error}
			</div>
		{:else if sourceConnections.length === 0}
			<div class="py-8 text-center text-muted-foreground">
				<p>No source connections found</p>
			</div>
		{:else}
			<div class="space-y-3">
				{#each sourceConnections as conn}
				<div class="flex items-center justify-between rounded-md border border-border bg-background p-4">
					<div class="flex items-center gap-4">
						<div class="h-2 w-2 rounded-full {getStatusColor(conn.status)}" />
						<div>
							<p class="font-medium text-foreground">{conn.name}</p>
							<p class="text-sm text-muted-foreground">
								{conn.host} | Library: {conn.library}
							</p>
						</div>
					</div>
					<div class="flex items-center gap-2">
						<button
							class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-50"
							on:click={() => testSource(conn.id)}
							disabled={testingSource === conn.id}
							title="Test connection"
						>
							{#if testingSource === conn.id}
								<Loader class="h-4 w-4 animate-spin" />
							{:else}
								<TestTube class="h-4 w-4" />
							{/if}
						</button>
						<button
							class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-foreground"
							on:click={() => openEditModal(conn)}
							title="Edit connection"
						>
							<Pencil class="h-4 w-4" />
						</button>
						<button
							class="rounded-md p-2 text-muted-foreground hover:bg-muted hover:text-destructive"
							on:click={() => openDeleteSourceModal(conn)}
							title="Delete connection"
						>
							<Trash2 class="h-4 w-4" />
						</button>
					</div>
				</div>
				{/each}
			</div>
		{/if}
	</div>

	{#if showModal}
		<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40">
			<div class="w-full max-w-lg rounded-lg border border-border bg-card p-6 shadow-xl">
				<div class="mb-4 flex items-center justify-between">
					<h2 class="text-lg font-semibold text-foreground">
						{modalMode === 'create' ? 'New' : 'Edit'} Source Connection
					</h2>
					<button
						class="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
						on:click={() => (showModal = false)}
					>
						<X class="h-4 w-4" />
					</button>
				</div>

				<div class="space-y-4">
					{#if modalError}
						<div class="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
							{modalError}
						</div>
					{/if}

					<div class="space-y-3">
						<div>
							<label for="conn-name" class="block text-xs font-medium text-foreground">Name</label>
							<input
								id="conn-name"
								class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
								bind:value={formName}
								required
							/>
						</div>

						<div class="grid grid-cols-3 gap-2">
							<div class="col-span-2">
								<label for="conn-host" class="block text-xs font-medium text-foreground">Host</label>
								<input
									id="conn-host"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formHost}
									required
								/>
							</div>
							<div>
								<label for="conn-port" class="block text-xs font-medium text-foreground">Port</label>
								<input
									id="conn-port"
									type="number"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formPort}
									min="1"
									max="65535"
								/>
							</div>
						</div>

						<div class="grid grid-cols-2 gap-2">
							<div>
								<label for="source-library" class="block text-xs font-medium text-foreground">Library</label>
								<input
									id="source-library"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formLibrary}
									required
								/>
							</div>
							<div>
								<label for="source-username" class="block text-xs font-medium text-foreground">Username</label>
								<input
									id="source-username"
									class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={formUsername}
									required
								/>
							</div>
						</div>
						<div>
							<label for="source-password" class="block text-xs font-medium text-foreground">
								Password {modalMode === 'edit' ? '(leave blank to keep current)' : ''}
							</label>
							<input
								id="source-password"
								type="password"
								class="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
								bind:value={formPassword}
								placeholder={modalMode === 'edit' ? '********' : ''}
							/>
						</div>
					</div>

					<div class="mt-4 flex justify-end gap-2">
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
							on:click={submitConnection}
						>
							{modalMode === 'create' ? 'Create' : 'Save'}
						</button>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>

<!-- Setup Next Step Banner -->
{#if showNextStepBanner}
	<SetupNextStepBanner
		completedStep={1}
		onDismiss={handleDismissBanner}
	/>
{/if}

<!-- Delete Confirmation Modal -->
<ConfirmModal
	bind:show={showDeleteModal}
	title="Delete Source Connection?"
	message={'Are you sure you want to delete "' + (connectionToDelete?.name || '') + '"?'}
	details={[
		'All streams using this connection will be deleted',
		'Any active CDC jobs will be stopped',
		'Any scheduled initial loads will be cancelled'
	]}
	warning="This action cannot be undone."
	confirmLabel="Delete Connection"
	cancelLabel="Cancel"
	variant="danger"
	requireConfirmation={true}
	confirmationText={connectionToDelete?.name || ''}
	onConfirm={confirmDeleteSource}
/>
