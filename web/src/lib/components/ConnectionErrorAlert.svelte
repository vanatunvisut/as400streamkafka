<script lang="ts">
    export let error: string;
    export let onDismiss: (() => void) | null = null;

    // Parse structured error if available
    $: parts = parseError(error);

    function parseError(err: string) {
        const actionMatch = err.match(/Action:\s*([^|]+)/);
        const detailsMatch = err.match(/Details:\s*(.+)$/);

        const mainMessage = err.split('|')[0].trim();
        const action = actionMatch ? actionMatch[1].trim() : null;
        const details = detailsMatch ? detailsMatch[1].trim() : null;

        return { mainMessage, action, details };
    }
</script>

<div class="rounded-lg border-2 border-red-300 bg-red-50 p-4 relative dark:bg-red-950 dark:border-red-800">
    {#if onDismiss}
        <button
            class="absolute top-2 right-2 p-1 rounded hover:bg-red-100 dark:hover:bg-red-900"
            on:click={onDismiss}
            aria-label="Dismiss error"
        >
            <svg class="h-4 w-4 text-red-600 dark:text-red-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
        </button>
    {/if}

    <div class="flex items-start gap-3">
        <div class="flex-shrink-0 mt-0.5">
            <!-- Alert triangle icon -->
            <svg class="h-5 w-5 text-red-600 dark:text-red-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                      d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
            </svg>
        </div>

        <div class="flex-1 space-y-2 pr-6">
            <p class="font-semibold text-red-700 dark:text-red-300">Connection Test Failed</p>
            <p class="text-sm text-red-600 dark:text-red-400">{parts.mainMessage}</p>

            {#if parts.action}
                <div class="mt-3 rounded-md bg-blue-50 border border-blue-200 p-3 text-sm dark:bg-blue-950 dark:border-blue-800">
                    <p class="font-medium text-blue-900 dark:text-blue-200 mb-1 flex items-center gap-1">
                        <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                                  d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                        </svg>
                        What to do:
                    </p>
                    <p class="text-blue-800 dark:text-blue-300">{parts.action}</p>
                </div>
            {/if}

            {#if parts.details}
                <details class="mt-2 text-xs">
                    <summary class="cursor-pointer font-medium text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200 select-none">
                        Show technical details
                    </summary>
                    <pre class="mt-2 rounded bg-gray-100 border border-gray-200 p-2 text-xs overflow-x-auto font-mono dark:bg-gray-800 dark:border-gray-700 dark:text-gray-300">{parts.details}</pre>
                </details>
            {/if}
        </div>
    </div>
</div>
