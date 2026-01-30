<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { CheckCircle, ArrowRight, X, Database, Table, Play, Zap } from 'lucide-svelte';
	import { setupWizard, BANNER_AUTO_DISMISS_MS } from '$lib/stores/setupWizard';

	export let completedStep: number;
	export let onContinue: (() => void) | null = null;
	export let onDismiss: (() => void) | null = null;

	let timeRemaining = BANNER_AUTO_DISMISS_MS;
	let intervalId: ReturnType<typeof setInterval> | null = null;

	const stepConfig: Record<number, {
		title: string;
		nextTitle: string;
		nextDescription: string;
		continueLabel: string;
		continueHref: string;
		icon: typeof Database;
	}> = {
		1: {
			title: 'AS/400 Connection Created',
			nextTitle: 'Next Step: Add a Target Connection',
			nextDescription: 'Connect your PostgreSQL, MySQL, or SQL Server database to receive the replicated data.',
			continueLabel: 'Add Target Connection',
			continueHref: '/connections',
			icon: Database
		},
		2: {
			title: 'Target Connection Created',
			nextTitle: 'Next Step: Create Table Mappings',
			nextDescription: 'Define which AS/400 tables to replicate and how columns map to your target database.',
			continueLabel: 'Create Mapping',
			continueHref: '/mappings',
			icon: Table
		},
		3: {
			title: 'Table Mapping Created',
			nextTitle: 'Ready to Replicate!',
			nextDescription: 'Choose Initial Load for a one-time data copy, or CDC for real-time synchronization.',
			continueLabel: 'Start Replication',
			continueHref: '/cdc',
			icon: Play
		},
		4: {
			title: 'Replication Started',
			nextTitle: 'Setup Complete!',
			nextDescription: 'Your data is now being replicated. Monitor progress on the Dashboard.',
			continueLabel: 'View Dashboard',
			continueHref: '/',
			icon: Zap
		}
	};

	$: config = stepConfig[completedStep] || stepConfig[1];
	$: progress = (timeRemaining / BANNER_AUTO_DISMISS_MS) * 100;

	onMount(() => {
		intervalId = setInterval(() => {
			timeRemaining -= 100;
			if (timeRemaining <= 0) {
				handleAutoDismiss();
			}
		}, 100);
	});

	onDestroy(() => {
		if (intervalId) {
			clearInterval(intervalId);
		}
	});

	function handleAutoDismiss() {
		if (intervalId) {
			clearInterval(intervalId);
		}
		setupWizard.hideBanner();
	}

	function handleContinue() {
		if (intervalId) {
			clearInterval(intervalId);
		}
		setupWizard.hideBanner();

		if (onContinue) {
			onContinue();
		} else {
			goto(config.continueHref);
		}
	}

	function handleDismiss() {
		if (intervalId) {
			clearInterval(intervalId);
		}
		setupWizard.dismissBanner();

		if (onDismiss) {
			onDismiss();
		}
	}
</script>

<div class="fixed bottom-6 left-1/2 z-50 w-full max-w-lg -translate-x-1/2 transform px-4">
	<div class="overflow-hidden rounded-xl border border-emerald-500/30 bg-card shadow-2xl shadow-emerald-500/10">
		<!-- Progress bar -->
		<div class="h-1 w-full bg-muted">
			<div
				class="h-full bg-gradient-to-r from-emerald-500 to-emerald-400 transition-all duration-100"
				style="width: {progress}%"
			></div>
		</div>

		<div class="p-4">
			<!-- Header -->
			<div class="mb-3 flex items-start justify-between">
				<div class="flex items-center gap-3">
					<div class="flex h-10 w-10 items-center justify-center rounded-full bg-emerald-500/20">
						<CheckCircle class="h-5 w-5 text-emerald-500" />
					</div>
					<div>
						<p class="font-semibold text-emerald-600 dark:text-emerald-400">{config.title}</p>
						<p class="text-sm font-medium text-foreground">{config.nextTitle}</p>
					</div>
				</div>
				<button
					class="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
					on:click={handleDismiss}
					aria-label="Dismiss"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			<!-- Description -->
			<p class="mb-4 text-sm text-muted-foreground">{config.nextDescription}</p>

			<!-- Actions -->
			<div class="flex items-center justify-between">
				<button
					class="text-sm text-muted-foreground hover:text-foreground hover:underline"
					on:click={handleDismiss}
				>
					I'll do this later
				</button>
				<button
					class="flex items-center gap-2 rounded-md bg-emerald-500 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-600"
					on:click={handleContinue}
				>
					{config.continueLabel}
					<ArrowRight class="h-4 w-4" />
				</button>
			</div>

			<!-- Auto-dismiss timer -->
			<p class="mt-3 text-center text-xs text-muted-foreground">
				Auto-dismiss in {Math.ceil(timeRemaining / 1000)}s
			</p>
		</div>
	</div>
</div>
