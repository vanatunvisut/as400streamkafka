<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { CheckCircle, RefreshCw, AlertTriangle, XCircle, Loader2 } from 'lucide-svelte';
	import { api } from '$lib/utils/api';

	interface Activity {
		id: string;
		type: 'success' | 'info' | 'warning' | 'error';
		message: string;
		time: string;
	}

	interface AuditLog {
		id: string;
		action: string;
		entity_type: string;
		entity_id?: string;
		details?: Record<string, any>;
		created_at: string;
	}

	let activities: Activity[] = [];
	let loading = true;
	let error = '';
	let refreshInterval: ReturnType<typeof setInterval>;

	// Map audit actions to activity types
	function getActivityType(action: string): 'success' | 'info' | 'warning' | 'error' {
		switch (action) {
			case 'create':
			case 'login':
				return 'success';
			case 'update':
			case 'test':
				return 'info';
			case 'delete':
			case 'logout':
				return 'warning';
			default:
				return 'info';
		}
	}

	// Format audit log to activity message
	function formatMessage(log: AuditLog): string {
		const entityName = log.details?.name || log.entity_id?.slice(0, 8) || 'Unknown';
		const entityType = log.entity_type.replace(/_/g, ' ');

		switch (log.action) {
			case 'create':
				return `Created ${entityType}: ${entityName}`;
			case 'update':
				return `Updated ${entityType}: ${entityName}`;
			case 'delete':
				return `Deleted ${entityType}: ${entityName}`;
			case 'login':
				return `User logged in: ${log.details?.email || 'Unknown'}`;
			case 'logout':
				return `User logged out`;
			case 'test':
				return `Connection test: ${entityName} (${log.details?.result || 'completed'})`;
			default:
				return `${log.action} on ${entityType}: ${entityName}`;
		}
	}

	// Format timestamp
	function formatTime(isoDate: string): string {
		try {
			const date = new Date(isoDate);
			return date.toLocaleTimeString('en-US', { hour12: false });
		} catch {
			return isoDate;
		}
	}

	async function loadActivities() {
		try {
			const response = await api.get<{ data: AuditLog[]; total: number }>('/audit-logs?limit=10');

			if (response.data && Array.isArray(response.data)) {
				activities = response.data.map((log) => ({
					id: log.id,
					type: getActivityType(log.action),
					message: formatMessage(log),
					time: formatTime(log.created_at)
				}));
			}
			error = '';
		} catch (err: any) {
			// If audit endpoint not available or user not authenticated, show empty state
			if (err.message?.includes('404') || err.message?.includes('not found') ||
				err.message?.includes('401') || err.message?.includes('authorization') ||
				err.status === 401) {
				activities = [];
				error = '';
			} else {
				error = err.message || 'Failed to load activities';
			}
		} finally {
			loading = false;
		}
	}

	onMount(async () => {
		await loadActivities();
		// Refresh every 30 seconds
		refreshInterval = setInterval(loadActivities, 30000);
	});

	onDestroy(() => {
		if (refreshInterval) clearInterval(refreshInterval);
	});

	function getIcon(type: string) {
		switch (type) {
			case 'success':
				return CheckCircle;
			case 'info':
				return RefreshCw;
			case 'warning':
				return AlertTriangle;
			case 'error':
				return XCircle;
			default:
				return RefreshCw;
		}
	}

	function getIconColor(type: string): string {
		switch (type) {
			case 'success':
				return 'text-green-500';
			case 'info':
				return 'text-blue-500';
			case 'warning':
				return 'text-yellow-500';
			case 'error':
				return 'text-red-500';
			default:
				return 'text-muted-foreground';
		}
	}
</script>

<div class="space-y-3">
	{#if loading}
		<div class="flex items-center justify-center py-8">
			<Loader2 class="h-6 w-6 animate-spin text-muted-foreground" />
		</div>
	{:else if error}
		<div class="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-600">
			{error}
		</div>
	{:else if activities.length === 0}
		<div class="rounded-md border border-border bg-muted/50 p-4 text-center text-sm text-muted-foreground">
			No recent activity
		</div>
	{:else}
		{#each activities as activity (activity.id)}
			<div class="flex items-start gap-3 rounded-md border border-border bg-background p-3">
				<div class="mt-0.5 {getIconColor(activity.type)}">
					<svelte:component this={getIcon(activity.type)} class="h-4 w-4" />
				</div>
				<div class="flex-1">
					<p class="text-sm text-foreground">{activity.message}</p>
					<p class="mt-1 text-xs text-muted-foreground">{activity.time}</p>
				</div>
			</div>
		{/each}
	{/if}
</div>
