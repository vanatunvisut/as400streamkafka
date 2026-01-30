<script lang="ts">
	import { onMount } from 'svelte';
	import { 
		Bell, BellRing, Plus, Edit, Trash2, Check, Clock, AlertTriangle, 
		X, Settings, Filter, RefreshCw, ChevronDown, Mail, MessageSquare
	} from 'lucide-svelte';
	import { api } from '$lib/utils/api';

	interface AlertRule {
		id: string;
		name: string;
		rule_type: string;
		condition: {
			metric: string;
			operator: string;
			threshold: number;
			duration_seconds: number;
			job_id?: string;
		};
		notification_channels: string[];
		is_active: boolean;
		created_at: string;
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
		acknowledged?: boolean;
	}

	let rules: AlertRule[] = [];
	let alerts: Alert[] = [];
	let alertHistory: Alert[] = [];
	let loading = true;
	let error = '';

	// Filters
	let showActive = true;
	let severityFilter = 'all';
	let historyTab = 'active'; // 'active' | 'history'

	// Modals
	let showRuleModal = false;
	let showDeleteModal = false;
	let editingRule: AlertRule | null = null;
	let deletingRule: AlertRule | null = null;

	// Rule form state
	let ruleForm = {
		name: '',
		rule_type: 'lag_threshold',
		metric: 'lag_ms',
		operator: '>',
		threshold: 5000,
		duration_seconds: 60,
		notification_email: '',
		notification_slack: '',
		is_active: true
	};

	const ruleTypes = [
		{ value: 'lag_threshold', label: 'Latency Threshold', description: 'Alert when replication lag exceeds threshold' },
		{ value: 'error_rate', label: 'Error Rate', description: 'Alert when error count exceeds threshold' },
		{ value: 'connection_down', label: 'Connection Down', description: 'Alert when a connection fails' },
		{ value: 'job_failed', label: 'Job Failed', description: 'Alert when a CDC job fails' }
	];

	const severities = [
		{ value: 'all', label: 'All Severities', color: '' },
		{ value: 'critical', label: 'Critical', color: 'text-red-500' },
		{ value: 'warning', label: 'Warning', color: 'text-yellow-500' },
		{ value: 'info', label: 'Info', color: 'text-blue-500' }
	];

	onMount(async () => {
		await loadData();
	});

	async function loadData() {
		loading = true;
		try {
			const [rulesRes, alertsRes, historyRes] = await Promise.all([
				api.get<{ success: boolean; data: AlertRule[] }>('/alerts/rules').catch(() => null),
				api.get<{ success: boolean; data: Alert[]; total: number }>('/alerts').catch(() => null),
				api.get<{ success: boolean; data: Alert[] }>('/alerts/history').catch(() => null)
			]);

			if (rulesRes?.success) rules = rulesRes.data || [];
			if (alertsRes?.success) alerts = alertsRes.data || [];
			if (historyRes?.success) alertHistory = historyRes.data || [];
			
			error = '';
		} catch (err: any) {
			error = err.message || 'Failed to load alerts data';
		} finally {
			loading = false;
		}
	}

	function openCreateRule() {
		editingRule = null;
		ruleForm = {
			name: '',
			rule_type: 'lag_threshold',
			metric: 'lag_ms',
			operator: '>',
			threshold: 5000,
			duration_seconds: 60,
			notification_email: '',
			notification_slack: '',
			is_active: true
		};
		showRuleModal = true;
	}

	function openEditRule(rule: AlertRule) {
		editingRule = rule;
		ruleForm = {
			name: rule.name,
			rule_type: rule.rule_type,
			metric: rule.condition.metric,
			operator: rule.condition.operator,
			threshold: rule.condition.threshold,
			duration_seconds: rule.condition.duration_seconds || 60,
			notification_email: rule.notification_channels.find(c => c.startsWith('email:'))?.replace('email:', '') || '',
			notification_slack: rule.notification_channels.find(c => c.startsWith('slack:'))?.replace('slack:', '') || '',
			is_active: rule.is_active
		};
		showRuleModal = true;
	}

	async function saveRule() {
		const channels: string[] = [];
		if (ruleForm.notification_email) channels.push(`email:${ruleForm.notification_email}`);
		if (ruleForm.notification_slack) channels.push(`slack:${ruleForm.notification_slack}`);

		const payload = {
			name: ruleForm.name,
			rule_type: ruleForm.rule_type,
			condition: {
				metric: ruleForm.metric,
				operator: ruleForm.operator,
				threshold: ruleForm.threshold,
				duration_seconds: ruleForm.duration_seconds
			},
			notification_channels: channels,
			is_active: ruleForm.is_active
		};

		try {
			if (editingRule) {
				await api.put(`/alerts/rules/${editingRule.id}`, payload);
			} else {
				await api.post('/alerts/rules', payload);
			}
			showRuleModal = false;
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to save rule';
		}
	}

	function confirmDeleteRule(rule: AlertRule) {
		deletingRule = rule;
		showDeleteModal = true;
	}

	async function deleteRule() {
		if (!deletingRule) return;
		try {
			await api.delete(`/alerts/rules/${deletingRule.id}`);
			showDeleteModal = false;
			deletingRule = null;
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to delete rule';
		}
	}

	async function toggleRule(rule: AlertRule) {
		try {
			await api.put(`/alerts/rules/${rule.id}`, {
				...rule,
				is_active: !rule.is_active
			});
			await loadData();
		} catch (err: any) {
			error = err.message || 'Failed to toggle rule';
		}
	}

	async function acknowledgeAlert(alertId: string) {
		try {
			await api.post(`/alerts/${alertId}/acknowledge`, {});
			alerts = alerts.filter(a => a.id !== alertId);
		} catch (err: any) {
			error = err.message || 'Failed to acknowledge alert';
		}
	}

	async function snoozeAlert(alertId: string, duration: string) {
		try {
			await api.post(`/alerts/${alertId}/snooze`, { duration });
			alerts = alerts.filter(a => a.id !== alertId);
		} catch (err: any) {
			error = err.message || 'Failed to snooze alert';
		}
	}

	function getRuleTypeInfo(ruleType: string) {
		return ruleTypes.find(t => t.value === ruleType) || ruleTypes[0];
	}

	function getSeverityClass(severity: string): string {
		if (severity === 'critical') return 'bg-red-500/10 text-red-500 border-red-500/20';
		if (severity === 'warning') return 'bg-yellow-500/10 text-yellow-500 border-yellow-500/20';
		return 'bg-blue-500/10 text-blue-500 border-blue-500/20';
	}

	function getSeverityIcon(severity: string): string {
		if (severity === 'critical') return '🔴';
		if (severity === 'warning') return '🟡';
		return '🔵';
	}

	function formatDuration(seconds: number): string {
		if (seconds < 60) return `${Math.floor(seconds)}s`;
		if (seconds < 3600) return `${Math.floor(seconds / 60)}m`;
		return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`;
	}

	function formatTimestamp(timestamp: string): string {
		const date = new Date(timestamp);
		const now = new Date();
		const diff = now.getTime() - date.getTime();

		if (diff < 60000) return 'just now';
		if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`;
		if (diff < 86400000) return `${Math.floor(diff / 3600000)}h ago`;
		return date.toLocaleDateString();
	}

	$: filteredAlerts = historyTab === 'active' 
		? alerts.filter(a => severityFilter === 'all' || a.severity === severityFilter)
		: alertHistory.filter(a => severityFilter === 'all' || a.severity === severityFilter);

	$: filteredRules = showActive ? rules.filter(r => r.is_active) : rules;
</script>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold text-foreground">Alerts & Notifications</h1>
			<p class="text-muted-foreground">Configure alert rules and view alert history</p>
		</div>
		<div class="flex items-center gap-3">
			<button
				class="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-sm text-foreground hover:bg-muted transition-colors"
				on:click={loadData}
			>
				<RefreshCw class="h-4 w-4" />
				Refresh
			</button>
			<button
				class="flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90 transition-colors"
				on:click={openCreateRule}
			>
				<Plus class="h-4 w-4" />
				New Rule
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
		<div class="grid gap-6 lg:grid-cols-2">
			<!-- Alert Rules Section -->
			<div class="rounded-lg border border-border bg-card p-6">
				<div class="flex items-center justify-between mb-4">
					<h2 class="flex items-center gap-2 text-lg font-semibold text-foreground">
						<Settings class="h-5 w-5 text-primary" />
						Alert Rules
						<span class="rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground">
							{rules.length}
						</span>
					</h2>
					<label class="flex items-center gap-2 text-sm text-muted-foreground">
						<input
							type="checkbox"
							bind:checked={showActive}
							class="rounded border-border"
						/>
						Active only
					</label>
				</div>

				{#if filteredRules.length > 0}
					<div class="space-y-3">
						{#each filteredRules as rule}
							<div class="rounded-md border border-border p-4 hover:bg-muted/30 transition-colors">
								<div class="flex items-start justify-between">
									<div class="flex-1">
										<div class="flex items-center gap-2">
											<span class="font-medium text-foreground">{rule.name}</span>
											<span class="rounded-full px-2 py-0.5 text-xs {rule.is_active ? 'bg-emerald-500/10 text-emerald-500' : 'bg-gray-500/10 text-gray-500'}">
												{rule.is_active ? 'Active' : 'Inactive'}
											</span>
										</div>
										<p class="mt-1 text-sm text-muted-foreground">
											{getRuleTypeInfo(rule.rule_type).description}
										</p>
										<p class="mt-1 text-xs text-muted-foreground">
											{rule.condition.metric} {rule.condition.operator} {rule.condition.threshold}
											{rule.condition.duration_seconds ? `for ${rule.condition.duration_seconds}s` : ''}
										</p>
										{#if rule.notification_channels.length > 0}
											<div class="mt-2 flex items-center gap-2">
												{#each rule.notification_channels as channel}
													<span class="inline-flex items-center gap-1 rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground">
														{#if channel.startsWith('email:')}
															<Mail class="h-3 w-3" />
														{:else if channel.startsWith('slack:')}
															<MessageSquare class="h-3 w-3" />
														{/if}
														{channel.split(':')[1]}
													</span>
												{/each}
											</div>
										{/if}
									</div>
									<div class="flex items-center gap-2">
										<button
											class="rounded-md p-1.5 text-muted-foreground hover:bg-muted transition-colors"
											on:click={() => toggleRule(rule)}
											title={rule.is_active ? 'Deactivate' : 'Activate'}
										>
											{#if rule.is_active}
												<BellRing class="h-4 w-4 text-emerald-500" />
											{:else}
												<Bell class="h-4 w-4" />
											{/if}
										</button>
										<button
											class="rounded-md p-1.5 text-muted-foreground hover:bg-muted transition-colors"
											on:click={() => openEditRule(rule)}
										>
											<Edit class="h-4 w-4" />
										</button>
										<button
											class="rounded-md p-1.5 text-muted-foreground hover:bg-red-500/10 hover:text-red-500 transition-colors"
											on:click={() => confirmDeleteRule(rule)}
										>
											<Trash2 class="h-4 w-4" />
										</button>
									</div>
								</div>
							</div>
						{/each}
					</div>
				{:else}
					<div class="text-center py-8 text-muted-foreground">
						<Bell class="h-12 w-12 mx-auto mb-3 opacity-50" />
						<p>No alert rules configured</p>
						<button
							class="mt-3 text-primary hover:underline"
							on:click={openCreateRule}
						>
							Create your first rule
						</button>
					</div>
				{/if}
			</div>

			<!-- Active Alerts Section -->
			<div class="rounded-lg border border-border bg-card p-6">
				<div class="flex items-center justify-between mb-4">
					<h2 class="flex items-center gap-2 text-lg font-semibold text-foreground">
						<AlertTriangle class="h-5 w-5 text-primary" />
						Alerts
						{#if alerts.length > 0}
							<span class="rounded-full bg-red-500 px-2 py-0.5 text-xs text-white">
								{alerts.length}
							</span>
						{/if}
					</h2>
					<div class="flex items-center gap-2">
						<div class="flex rounded-md border border-border overflow-hidden">
							<button
								class="px-3 py-1 text-sm {historyTab === 'active' ? 'bg-primary text-primary-foreground' : 'bg-background text-muted-foreground hover:bg-muted'}"
								on:click={() => historyTab = 'active'}
							>
								Active
							</button>
							<button
								class="px-3 py-1 text-sm {historyTab === 'history' ? 'bg-primary text-primary-foreground' : 'bg-background text-muted-foreground hover:bg-muted'}"
								on:click={() => historyTab = 'history'}
							>
								History
							</button>
						</div>
						<select
							bind:value={severityFilter}
							class="rounded-md border border-border bg-background px-2 py-1 text-sm text-foreground"
						>
							{#each severities as sev}
								<option value={sev.value}>{sev.label}</option>
							{/each}
						</select>
					</div>
				</div>

				{#if filteredAlerts.length > 0}
					<div class="space-y-3 max-h-96 overflow-y-auto">
						{#each filteredAlerts as alert}
							<div class="rounded-md border p-4 {getSeverityClass(alert.severity)}">
								<div class="flex items-start justify-between">
									<div class="flex-1">
										<div class="flex items-center gap-2">
											<span>{getSeverityIcon(alert.severity)}</span>
											<span class="font-medium text-foreground capitalize">{alert.severity}</span>
											<span class="text-xs text-muted-foreground">{formatTimestamp(alert.created_at)}</span>
										</div>
										<p class="mt-1 text-sm text-foreground">{alert.message}</p>
										{#if alert.job_name}
											<p class="mt-1 text-xs text-muted-foreground">Job: {alert.job_name}</p>
										{/if}
										{#if alert.current_value !== undefined && alert.threshold_value !== undefined}
											<p class="mt-1 text-xs text-muted-foreground">
												Current: {alert.current_value} | Threshold: {alert.threshold_value}
											</p>
										{/if}
										{#if alert.duration_seconds}
											<p class="mt-1 text-xs text-muted-foreground">
												Duration: {formatDuration(alert.duration_seconds)}
											</p>
										{/if}
									</div>
									{#if historyTab === 'active' && !alert.acknowledged}
										<div class="flex items-center gap-1 ml-2">
											<button
												class="rounded-md p-1.5 text-foreground hover:bg-background transition-colors"
												on:click={() => acknowledgeAlert(alert.id)}
												title="Acknowledge"
											>
												<Check class="h-4 w-4" />
											</button>
											<div class="relative group">
												<button
													class="rounded-md p-1.5 text-muted-foreground hover:bg-background transition-colors"
													title="Snooze"
												>
													<Clock class="h-4 w-4" />
												</button>
												<div class="absolute right-0 top-full mt-1 bg-card border border-border rounded-md shadow-lg opacity-0 group-hover:opacity-100 pointer-events-none group-hover:pointer-events-auto transition-opacity z-10 w-24">
													<button
														class="block w-full px-3 py-2 text-xs text-left hover:bg-muted"
														on:click={() => snoozeAlert(alert.id, '1h')}
													>
														1 hour
													</button>
													<button
														class="block w-full px-3 py-2 text-xs text-left hover:bg-muted"
														on:click={() => snoozeAlert(alert.id, '4h')}
													>
														4 hours
													</button>
													<button
														class="block w-full px-3 py-2 text-xs text-left hover:bg-muted"
														on:click={() => snoozeAlert(alert.id, '24h')}
													>
														24 hours
													</button>
												</div>
											</div>
										</div>
									{/if}
								</div>
							</div>
						{/each}
					</div>
				{:else}
					<div class="text-center py-8 text-muted-foreground">
						<Check class="h-12 w-12 mx-auto mb-3 text-emerald-500 opacity-50" />
						<p>{historyTab === 'active' ? 'No active alerts' : 'No alert history'}</p>
						<p class="text-sm mt-1">All systems operating normally</p>
					</div>
				{/if}
			</div>
		</div>

		<!-- Quick Stats -->
		<div class="grid gap-4 md:grid-cols-4">
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm text-muted-foreground">Active Rules</span>
					<Settings class="h-4 w-4 text-primary" />
				</div>
				<p class="mt-2 text-2xl font-bold text-foreground">{rules.filter(r => r.is_active).length}</p>
			</div>
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm text-muted-foreground">Active Alerts</span>
					<AlertTriangle class="h-4 w-4 {alerts.length > 0 ? 'text-red-500' : 'text-emerald-500'}" />
				</div>
				<p class="mt-2 text-2xl font-bold {alerts.length > 0 ? 'text-red-500' : 'text-foreground'}">{alerts.length}</p>
			</div>
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm text-muted-foreground">Critical</span>
					<span class="h-4 w-4">🔴</span>
				</div>
				<p class="mt-2 text-2xl font-bold text-red-500">{alerts.filter(a => a.severity === 'critical').length}</p>
			</div>
			<div class="rounded-lg border border-border bg-card p-4">
				<div class="flex items-center justify-between">
					<span class="text-sm text-muted-foreground">Warnings</span>
					<span class="h-4 w-4">🟡</span>
				</div>
				<p class="mt-2 text-2xl font-bold text-yellow-500">{alerts.filter(a => a.severity === 'warning').length}</p>
			</div>
		</div>
	{/if}
</div>

<!-- Create/Edit Rule Modal -->
{#if showRuleModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
		<div class="w-full max-w-lg rounded-lg border border-border bg-card p-6 shadow-xl">
			<div class="flex items-center justify-between mb-6">
				<h2 class="text-lg font-semibold text-foreground">
					{editingRule ? 'Edit Alert Rule' : 'Create Alert Rule'}
				</h2>
				<button
					class="rounded-md p-1 text-muted-foreground hover:bg-muted transition-colors"
					on:click={() => showRuleModal = false}
				>
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="space-y-4">
				<!-- Rule Name -->
				<div>
					<label class="text-sm font-medium text-foreground">Rule Name</label>
					<input
						type="text"
						bind:value={ruleForm.name}
						placeholder="e.g., High Latency Warning"
						class="mt-1 w-full rounded-md border border-border bg-background px-3 py-2 text-foreground"
					/>
				</div>

				<!-- Rule Type -->
				<div>
					<label class="text-sm font-medium text-foreground">Rule Type</label>
					<select
						bind:value={ruleForm.rule_type}
						class="mt-1 w-full rounded-md border border-border bg-background px-3 py-2 text-foreground"
					>
						{#each ruleTypes as type}
							<option value={type.value}>{type.label}</option>
						{/each}
					</select>
					<p class="mt-1 text-xs text-muted-foreground">
						{getRuleTypeInfo(ruleForm.rule_type).description}
					</p>
				</div>

				<!-- Condition -->
				<div class="rounded-md border border-border p-4">
					<label class="text-sm font-medium text-foreground">Condition</label>
					<div class="mt-2 grid grid-cols-3 gap-3">
						<div>
							<label class="text-xs text-muted-foreground">Metric</label>
							<select
								bind:value={ruleForm.metric}
								class="mt-1 w-full rounded-md border border-border bg-background px-2 py-1.5 text-sm text-foreground"
							>
								<option value="lag_ms">Latency (ms)</option>
								<option value="error_count">Error Count</option>
								<option value="throughput">Throughput</option>
							</select>
						</div>
						<div>
							<label class="text-xs text-muted-foreground">Operator</label>
							<select
								bind:value={ruleForm.operator}
								class="mt-1 w-full rounded-md border border-border bg-background px-2 py-1.5 text-sm text-foreground"
							>
								<option value=">">Greater than</option>
								<option value=">=">Greater or equal</option>
								<option value="<">Less than</option>
								<option value="<=">Less or equal</option>
								<option value="==">Equal to</option>
							</select>
						</div>
						<div>
							<label class="text-xs text-muted-foreground">Threshold</label>
							<input
								type="number"
								bind:value={ruleForm.threshold}
								class="mt-1 w-full rounded-md border border-border bg-background px-2 py-1.5 text-sm text-foreground"
							/>
						</div>
					</div>
					<div class="mt-3">
						<label class="text-xs text-muted-foreground">Duration (seconds) - how long condition must be true</label>
						<input
							type="number"
							bind:value={ruleForm.duration_seconds}
							class="mt-1 w-24 rounded-md border border-border bg-background px-2 py-1.5 text-sm text-foreground"
						/>
					</div>
				</div>

				<!-- Notifications -->
				<div class="rounded-md border border-border p-4">
					<label class="text-sm font-medium text-foreground">Notifications</label>
					<div class="mt-3 space-y-3">
						<div>
							<label class="flex items-center gap-2 text-xs text-muted-foreground">
								<Mail class="h-3 w-3" />
								Email
							</label>
							<input
								type="email"
								bind:value={ruleForm.notification_email}
								placeholder="admin@company.com"
								class="mt-1 w-full rounded-md border border-border bg-background px-3 py-1.5 text-sm text-foreground"
							/>
						</div>
						<div>
							<label class="flex items-center gap-2 text-xs text-muted-foreground">
								<MessageSquare class="h-3 w-3" />
								Slack Webhook
							</label>
							<input
								type="url"
								bind:value={ruleForm.notification_slack}
								placeholder="https://hooks.slack.com/..."
								class="mt-1 w-full rounded-md border border-border bg-background px-3 py-1.5 text-sm text-foreground"
							/>
						</div>
					</div>
				</div>

				<!-- Active -->
				<label class="flex items-center gap-2">
					<input
						type="checkbox"
						bind:checked={ruleForm.is_active}
						class="rounded border-border"
					/>
					<span class="text-sm text-foreground">Enable this rule</span>
				</label>
			</div>

			<div class="flex justify-end gap-3 mt-6">
				<button
					class="rounded-md border border-border px-4 py-2 text-sm text-foreground hover:bg-muted transition-colors"
					on:click={() => showRuleModal = false}
				>
					Cancel
				</button>
				<button
					class="rounded-md bg-primary px-4 py-2 text-sm text-primary-foreground hover:bg-primary/90 transition-colors disabled:opacity-50"
					on:click={saveRule}
					disabled={!ruleForm.name}
				>
					{editingRule ? 'Save Changes' : 'Create Rule'}
				</button>
			</div>
		</div>
	</div>
{/if}

<!-- Delete Confirmation Modal -->
{#if showDeleteModal && deletingRule}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
		<div class="w-full max-w-md rounded-lg border border-border bg-card p-6 shadow-xl">
			<h2 class="text-lg font-semibold text-foreground">Delete Alert Rule</h2>
			<p class="mt-2 text-muted-foreground">
				Are you sure you want to delete the rule "{deletingRule.name}"? This action cannot be undone.
			</p>
			<div class="flex justify-end gap-3 mt-6">
				<button
					class="rounded-md border border-border px-4 py-2 text-sm text-foreground hover:bg-muted transition-colors"
					on:click={() => { showDeleteModal = false; deletingRule = null; }}
				>
					Cancel
				</button>
				<button
					class="rounded-md bg-red-500 px-4 py-2 text-sm text-white hover:bg-red-600 transition-colors"
					on:click={deleteRule}
				>
					Delete
				</button>
			</div>
		</div>
	</div>
{/if}
