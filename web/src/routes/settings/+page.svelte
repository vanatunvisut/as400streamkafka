<script lang="ts">
	import { onMount } from 'svelte';
	import {
		User,
		Mail,
		Shield,
		Key,
		Save,
		CheckCircle,
		Info,
		Server,
		AlertCircle,
		RefreshCw
	} from 'lucide-svelte';
	import { auth } from '$lib/stores/auth';
	import { api } from '$lib/utils/api';

	// Form state
	let loading = true;
	let saving = false;
	let error = '';
	let success = '';

	// User profile form
	let profileName = '';
	let profileEmail = '';
	let profileRole = '';

	// Password change form
	let showPasswordSection = false;
	let currentPassword = '';
	let newPassword = '';
	let confirmPassword = '';
	let passwordError = '';
	let passwordSuccess = '';

	// System info
	let systemInfo = {
		version: 'v1.0.0',
		apiStatus: 'unknown',
		apiLatency: 0,
		dbStatus: 'unknown',
		kafkaStatus: 'unknown'
	};

	onMount(async () => {
		await loadUserProfile();
		await checkSystemHealth();
	});

	async function loadUserProfile() {
		loading = true;
		error = '';
		try {
			const response = await api.get<{ success: boolean; user: any }>('/auth/me');
			if (response.success && response.user) {
				profileName = response.user.name || '';
				profileEmail = response.user.email || '';
				profileRole = response.user.role || '';
			}
		} catch (err: any) {
			error = err.message || 'Failed to load user profile';
		} finally {
			loading = false;
		}
	}

	async function saveProfile() {
		saving = true;
		error = '';
		success = '';

		try {
			// Note: This endpoint doesn't exist yet - API needs to be implemented
			await api.put('/users/me', {
				name: profileName,
				email: profileEmail
			});

			success = 'Profile updated successfully';

			// Update auth store
			if ($auth.user) {
				$auth.user.name = profileName;
				$auth.user.email = profileEmail;
			}

			setTimeout(() => (success = ''), 3000);
		} catch (err: any) {
			error = err.message || 'Failed to update profile';
		} finally {
			saving = false;
		}
	}

	async function changePassword() {
		passwordError = '';
		passwordSuccess = '';

		// Validation
		if (!currentPassword || !newPassword || !confirmPassword) {
			passwordError = 'All password fields are required';
			return;
		}

		if (newPassword.length < 8) {
			passwordError = 'New password must be at least 8 characters';
			return;
		}

		if (newPassword !== confirmPassword) {
			passwordError = 'New passwords do not match';
			return;
		}

		saving = true;

		try {
			// Note: This endpoint doesn't exist yet - API needs to be implemented
			await api.post('/users/me/password', {
				current_password: currentPassword,
				new_password: newPassword
			});

			passwordSuccess = 'Password changed successfully';

			// Clear form
			currentPassword = '';
			newPassword = '';
			confirmPassword = '';

			setTimeout(() => {
				passwordSuccess = '';
				showPasswordSection = false;
			}, 3000);
		} catch (err: any) {
			passwordError = err.message || 'Failed to change password';
		} finally {
			saving = false;
		}
	}

	async function checkSystemHealth() {
		try {
			const startTime = Date.now();
			const response = await api.get<{ success: boolean; data: any }>('/monitoring/health');
			const latency = Date.now() - startTime;

			if (response.success && response.data) {
				systemInfo = {
					version: 'v1.0.0', // Could be fetched from backend
					apiStatus: 'online',
					apiLatency: latency,
					dbStatus: response.data.database === 'connected' ? 'online' : 'offline',
					kafkaStatus: response.data.kafka || 'unknown'
				};
			}
		} catch (err) {
			systemInfo.apiStatus = 'offline';
		}
	}

	function getStatusColor(status: string): string {
		if (status === 'online' || status === 'connected') return 'text-emerald-500';
		if (status === 'offline' || status === 'disconnected') return 'text-red-500';
		return 'text-gray-500';
	}

	function getStatusBgColor(status: string): string {
		if (status === 'online' || status === 'connected') return 'bg-emerald-500';
		if (status === 'offline' || status === 'disconnected') return 'bg-red-500';
		return 'bg-gray-500';
	}
</script>

<div class="space-y-6">
	<!-- Page header -->
	<div>
		<h1 class="text-2xl font-bold text-foreground">Settings</h1>
		<p class="text-muted-foreground">Manage your account and application preferences</p>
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

	{#if loading}
		<div class="flex items-center justify-center py-8">
			<div class="flex flex-col items-center gap-4">
				<div class="h-12 w-12 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
				<p class="text-muted-foreground">Loading settings...</p>
			</div>
		</div>
	{:else}
		<div class="grid gap-6 lg:grid-cols-3">
			<!-- Left column - Profile Settings -->
			<div class="lg:col-span-2 space-y-6">
				<!-- User Profile Section -->
				<div class="rounded-lg border border-border bg-card p-6">
					<div class="mb-4 flex items-center gap-2">
						<User class="h-5 w-5 text-primary" />
						<h2 class="text-lg font-semibold">Profile Information</h2>
					</div>

					<div class="space-y-4">
						<div>
							<label for="profile-name" class="block text-sm font-medium text-foreground mb-1">
								Full Name
							</label>
							<input
								id="profile-name"
								type="text"
								class="block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
								bind:value={profileName}
								placeholder="Enter your full name"
							/>
						</div>

						<div>
							<label for="profile-email" class="block text-sm font-medium text-foreground mb-1">
								Email Address
							</label>
							<div class="flex items-center gap-2">
								<Mail class="h-4 w-4 text-muted-foreground" />
								<input
									id="profile-email"
									type="email"
									class="block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={profileEmail}
									placeholder="your.email@example.com"
								/>
							</div>
						</div>

						<div>
							<label for="profile-role" class="block text-sm font-medium text-foreground mb-1">
								Role
							</label>
							<div class="flex items-center gap-2">
								<Shield class="h-4 w-4 text-muted-foreground" />
								<input
									id="profile-role"
									type="text"
									class="block w-full rounded-md border border-input bg-muted px-3 py-2 text-sm"
									value={profileRole}
									disabled
								/>
							</div>
							<p class="mt-1 text-xs text-muted-foreground">
								Role is managed by administrators and cannot be changed here.
							</p>
						</div>

						<div class="flex justify-end pt-2">
							<button
								type="button"
								class="flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
								on:click={saveProfile}
								disabled={saving}
							>
								{#if saving}
									<RefreshCw class="h-4 w-4 animate-spin" />
								{:else}
									<Save class="h-4 w-4" />
								{/if}
								Save Changes
							</button>
						</div>
					</div>

					<!-- Note about missing API -->
					<div class="mt-4 rounded-md border border-blue-500/30 bg-blue-500/10 p-3">
						<div class="flex items-start gap-2">
							<Info class="h-4 w-4 text-blue-500 mt-0.5 flex-shrink-0" />
							<div class="text-xs text-blue-600 dark:text-blue-400">
								<p class="font-medium mb-1">API Implementation Note</p>
								<p>The following API endpoints need to be implemented on the backend:</p>
								<ul class="list-disc list-inside mt-1 space-y-0.5">
									<li><code>PUT /api/v1/users/me</code> - Update user profile</li>
								</ul>
							</div>
						</div>
					</div>
				</div>

				<!-- Password Section -->
				<div class="rounded-lg border border-border bg-card p-6">
					<div class="mb-4 flex items-center justify-between">
						<div class="flex items-center gap-2">
							<Key class="h-5 w-5 text-primary" />
							<h2 class="text-lg font-semibold">Password</h2>
						</div>
						{#if !showPasswordSection}
							<button
								type="button"
								class="text-sm text-primary hover:underline"
								on:click={() => (showPasswordSection = true)}
							>
								Change Password
							</button>
						{/if}
					</div>

					{#if showPasswordSection}
						<div class="space-y-4">
							{#if passwordError}
								<div class="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
									{passwordError}
								</div>
							{/if}

							{#if passwordSuccess}
								<div class="rounded-md bg-emerald-500/10 p-3 text-sm text-emerald-500">
									{passwordSuccess}
								</div>
							{/if}

							<div>
								<label for="current-password" class="block text-sm font-medium text-foreground mb-1">
									Current Password
								</label>
								<input
									id="current-password"
									type="password"
									class="block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={currentPassword}
									placeholder="Enter current password"
								/>
							</div>

							<div>
								<label for="new-password" class="block text-sm font-medium text-foreground mb-1">
									New Password
								</label>
								<input
									id="new-password"
									type="password"
									class="block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={newPassword}
									placeholder="Enter new password (min 8 characters)"
								/>
							</div>

							<div>
								<label for="confirm-password" class="block text-sm font-medium text-foreground mb-1">
									Confirm New Password
								</label>
								<input
									id="confirm-password"
									type="password"
									class="block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
									bind:value={confirmPassword}
									placeholder="Confirm new password"
								/>
							</div>

							<div class="flex justify-end gap-2 pt-2">
								<button
									type="button"
									class="rounded-md px-4 py-2 text-sm text-muted-foreground hover:bg-muted"
									on:click={() => {
										showPasswordSection = false;
										currentPassword = '';
										newPassword = '';
										confirmPassword = '';
										passwordError = '';
									}}
								>
									Cancel
								</button>
								<button
									type="button"
									class="flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
									on:click={changePassword}
									disabled={saving}
								>
									{#if saving}
										<RefreshCw class="h-4 w-4 animate-spin" />
									{:else}
										<CheckCircle class="h-4 w-4" />
									{/if}
									Change Password
								</button>
							</div>
						</div>

						<!-- Note about missing API -->
						<div class="mt-4 rounded-md border border-blue-500/30 bg-blue-500/10 p-3">
							<div class="flex items-start gap-2">
								<Info class="h-4 w-4 text-blue-500 mt-0.5 flex-shrink-0" />
								<div class="text-xs text-blue-600 dark:text-blue-400">
									<p class="font-medium mb-1">API Implementation Note</p>
									<p>The following API endpoint needs to be implemented on the backend:</p>
									<ul class="list-disc list-inside mt-1">
										<li><code>POST /api/v1/users/me/password</code> - Change user password</li>
									</ul>
								</div>
							</div>
						</div>
					{:else}
						<p class="text-sm text-muted-foreground">
							Use a strong password to keep your account secure.
						</p>
					{/if}
				</div>
			</div>

			<!-- Right column - System Information -->
			<div class="space-y-6">
				<!-- System Info Section -->
				<div class="rounded-lg border border-border bg-card p-6">
					<div class="mb-4 flex items-center gap-2">
						<Server class="h-5 w-5 text-primary" />
						<h2 class="text-lg font-semibold">System Info</h2>
					</div>

					<div class="space-y-4">
						<div>
							<p class="text-xs font-medium text-muted-foreground mb-1">Version</p>
							<p class="text-sm font-mono text-foreground">{systemInfo.version}</p>
						</div>

						<div class="border-t border-border pt-4">
							<p class="text-xs font-medium text-muted-foreground mb-3">Service Status</p>

							<div class="space-y-3">
								<div class="flex items-center justify-between">
									<div class="flex items-center gap-2">
										<div class="h-2 w-2 rounded-full {getStatusBgColor(systemInfo.apiStatus)}"></div>
										<span class="text-sm text-foreground">API Server</span>
									</div>
									<span class="text-xs {getStatusColor(systemInfo.apiStatus)} font-medium">
										{systemInfo.apiStatus}
									</span>
								</div>

								{#if systemInfo.apiStatus === 'online'}
									<div class="ml-4 text-xs text-muted-foreground">
										Latency: {systemInfo.apiLatency}ms
									</div>
								{/if}

								<div class="flex items-center justify-between">
									<div class="flex items-center gap-2">
										<div class="h-2 w-2 rounded-full {getStatusBgColor(systemInfo.dbStatus)}"></div>
										<span class="text-sm text-foreground">Database</span>
									</div>
									<span class="text-xs {getStatusColor(systemInfo.dbStatus)} font-medium">
										{systemInfo.dbStatus}
									</span>
								</div>

								<div class="flex items-center justify-between">
									<div class="flex items-center gap-2">
										<div class="h-2 w-2 rounded-full {getStatusBgColor(systemInfo.kafkaStatus)}"></div>
										<span class="text-sm text-foreground">Kafka</span>
									</div>
									<span class="text-xs {getStatusColor(systemInfo.kafkaStatus)} font-medium">
										{systemInfo.kafkaStatus}
									</span>
								</div>
							</div>
						</div>

						<button
							type="button"
							class="w-full mt-4 flex items-center justify-center gap-2 rounded-md border border-border px-3 py-2 text-sm text-foreground hover:bg-muted"
							on:click={checkSystemHealth}
						>
							<RefreshCw class="h-4 w-4" />
							Refresh Status
						</button>
					</div>
				</div>

				<!-- About Section -->
				<div class="rounded-lg border border-border bg-card p-6">
					<div class="mb-4 flex items-center gap-2">
						<Info class="h-5 w-5 text-primary" />
						<h2 class="text-lg font-semibold">About</h2>
					</div>

					<div class="space-y-3 text-sm text-muted-foreground">
						<p>
							<strong class="text-foreground">400Stream</strong> is an AS/400 to Kafka replication platform.
						</p>
						<p>
							It provides real-time Change Data Capture (CDC) and initial bulk data loading capabilities.
						</p>
						<div class="pt-2 border-t border-border">
							<p class="text-xs">
								Built with Go, SvelteKit, and Kafka Connect
							</p>
						</div>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>
