<script lang="ts">
	import { Rocket, Server, Database, Table, Play, CheckCircle } from 'lucide-svelte';
	import { setupWizard, setupProgress } from '$lib/stores/setupWizard';

	export let step: number;
	export let title: string;
	export let description: string = '';

	const stepIcons: Record<number, typeof Server> = {
		1: Server,
		2: Database,
		3: Table,
		4: Play
	};

	const stepLabels: Record<number, string> = {
		1: 'Connect Your AS/400',
		2: 'Add Target Database',
		3: 'Create Table Mappings',
		4: 'Start Replication'
	};

	$: Icon = stepIcons[step] || Rocket;
	$: progressValue = $setupProgress;
	$: completedSteps = $setupWizard.completedSteps;

	// Calculate which steps are done
	$: stepsStatus = [1, 2, 3, 4].map((s) => ({
		step: s,
		completed: completedSteps.includes(s),
		current: s === step,
		label: stepLabels[s]
	}));
</script>

<div class="rounded-lg border border-blue-400/30 bg-gradient-to-r from-blue-500/10 via-indigo-500/10 to-purple-500/10 p-4">
	<div class="flex items-start gap-4">
		<!-- Icon -->
		<div class="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-blue-500 to-indigo-600 shadow-lg shadow-blue-500/25">
			<Rocket class="h-6 w-6 text-white" />
		</div>

		<!-- Content -->
		<div class="flex-1">
			<div class="mb-2 flex items-center gap-2">
				<span class="rounded-full bg-blue-500/20 px-2 py-0.5 text-xs font-medium text-blue-600 dark:text-blue-400">
					Step {step} of 4
				</span>
				<h3 class="font-semibold text-foreground">{title}</h3>
			</div>

			{#if description}
				<p class="mb-3 text-sm text-muted-foreground">{description}</p>
			{/if}

			<!-- Progress bar -->
			<div class="mb-2">
				<div class="h-2 w-full overflow-hidden rounded-full bg-muted">
					<div
						class="h-full rounded-full bg-gradient-to-r from-blue-500 to-indigo-600 transition-all duration-500"
						style="width: {progressValue}%"
					></div>
				</div>
			</div>

			<!-- Step indicators -->
			<div class="flex items-center gap-1">
				{#each stepsStatus as s}
					<div class="flex items-center">
						{#if s.completed}
							<div class="flex h-5 w-5 items-center justify-center rounded-full bg-emerald-500/20" title={s.label}>
								<CheckCircle class="h-3 w-3 text-emerald-500" />
							</div>
						{:else if s.current}
							<div class="flex h-5 w-5 items-center justify-center rounded-full bg-blue-500/20 ring-2 ring-blue-500/50" title={s.label}>
								<span class="text-xs font-bold text-blue-500">{s.step}</span>
							</div>
						{:else}
							<div class="flex h-5 w-5 items-center justify-center rounded-full bg-muted" title={s.label}>
								<span class="text-xs text-muted-foreground">{s.step}</span>
							</div>
						{/if}
						{#if s.step < 4}
							<div class="mx-1 h-0.5 w-4 {s.completed ? 'bg-emerald-500' : 'bg-muted'}"></div>
						{/if}
					</div>
				{/each}
				<span class="ml-2 text-xs text-muted-foreground">{Math.round(progressValue)}% Complete</span>
			</div>
		</div>
	</div>
</div>
