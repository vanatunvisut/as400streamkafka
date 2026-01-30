<script lang="ts">
	import { AlertTriangle, X } from 'lucide-svelte';

	export let show = false;
	export let title = 'Confirm Action';
	export let message = 'Are you sure you want to proceed?';
	export let details: string[] = [];
	export let warning = '';
	export let confirmLabel = 'Confirm';
	export let cancelLabel = 'Cancel';
	export let variant: 'danger' | 'warning' | 'info' = 'danger';
	export let requireConfirmation = false;
	export let confirmationText = '';

	export let onConfirm: () => void = () => {};
	export let onCancel: () => void = () => {};

	let inputValue = '';
	$: canConfirm = !requireConfirmation || inputValue === confirmationText;

	function handleConfirm() {
		if (canConfirm) {
			onConfirm();
			show = false;
			inputValue = '';
		}
	}

	function handleCancel() {
		onCancel();
		show = false;
		inputValue = '';
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			handleCancel();
		}
	}

	$: variantClasses = {
		danger: {
			icon: 'text-destructive',
			button: 'bg-destructive text-destructive-foreground hover:bg-destructive/90',
			border: 'border-destructive/20'
		},
		warning: {
			icon: 'text-yellow-500',
			button: 'bg-yellow-500 text-white hover:bg-yellow-600',
			border: 'border-yellow-500/20'
		},
		info: {
			icon: 'text-primary',
			button: 'bg-primary text-primary-foreground hover:bg-primary/90',
			border: 'border-primary/20'
		}
	}[variant];
</script>

<svelte:window on:keydown={handleKeydown} />

{#if show}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" role="dialog" aria-modal="true">
		<div class="w-full max-w-md rounded-lg border border-border bg-card p-6 shadow-xl">
			<div class="mb-4 flex items-start gap-3">
				<div class="flex-shrink-0 rounded-full bg-muted p-2">
					<AlertTriangle class="h-5 w-5 {variantClasses.icon}" />
				</div>
				<div class="flex-1">
					<h2 class="text-lg font-semibold text-foreground">{title}</h2>
					<p class="mt-1 text-sm text-muted-foreground">{message}</p>
				</div>
				<button
					class="rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
					on:click={handleCancel}
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			{#if details.length > 0}
				<div class="mb-4 rounded-md border {variantClasses.border} bg-muted/50 p-3">
					<p class="mb-2 text-xs font-medium uppercase text-muted-foreground">This will:</p>
					<ul class="space-y-1 text-sm text-foreground">
						{#each details as detail}
							<li class="flex items-start gap-2">
								<span class="mt-1.5 h-1.5 w-1.5 flex-shrink-0 rounded-full bg-muted-foreground"></span>
								{detail}
							</li>
						{/each}
					</ul>
				</div>
			{/if}

			{#if warning}
				<div class="mb-4 rounded-md border border-yellow-500/20 bg-yellow-500/10 p-3">
					<p class="text-sm text-yellow-600 dark:text-yellow-400">{warning}</p>
				</div>
			{/if}

			{#if requireConfirmation}
				<div class="mb-4">
					<label for="confirm-input" class="block text-sm text-muted-foreground">
						Type <span class="font-mono font-medium text-foreground">{confirmationText}</span> to confirm:
					</label>
					<input
						id="confirm-input"
						type="text"
						class="mt-2 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary"
						bind:value={inputValue}
						placeholder={confirmationText}
					/>
				</div>
			{/if}

			<div class="flex justify-end gap-2">
				<button
					type="button"
					class="rounded-md px-4 py-2 text-sm font-medium text-muted-foreground hover:bg-muted"
					on:click={handleCancel}
				>
					{cancelLabel}
				</button>
				<button
					type="button"
					class="rounded-md px-4 py-2 text-sm font-medium {variantClasses.button} disabled:opacity-50 disabled:cursor-not-allowed"
					on:click={handleConfirm}
					disabled={!canConfirm}
				>
					{confirmLabel}
				</button>
			</div>
		</div>
	</div>
{/if}
