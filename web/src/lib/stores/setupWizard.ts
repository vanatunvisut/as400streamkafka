import { writable, derived } from 'svelte/store';
import { browser } from '$app/environment';

export interface SetupWizardState {
	dismissed: boolean;
	completedSteps: number[];
	lastActiveStep: number;
	completionCelebrationShown: boolean;
	showNextStepBanner: boolean;
	lastCompletedStep: number | null;
	bannerDismissedAt: number | null;
}

const STORAGE_KEY = '400stream_setup_wizard';
const BANNER_TIMEOUT = 10000; // 10 seconds

function getInitialState(): SetupWizardState {
	if (browser) {
		const stored = localStorage.getItem(STORAGE_KEY);
		if (stored) {
			try {
				return JSON.parse(stored);
			} catch {
				// Invalid JSON, use defaults
			}
		}
	}
	return {
		dismissed: false,
		completedSteps: [],
		lastActiveStep: 1,
		completionCelebrationShown: false,
		showNextStepBanner: false,
		lastCompletedStep: null,
		bannerDismissedAt: null
	};
}

function createSetupWizardStore() {
	const { subscribe, set, update } = writable<SetupWizardState>(getInitialState());

	// Persist to localStorage on changes
	if (browser) {
		subscribe((state) => {
			localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
		});
	}

	return {
		subscribe,

		// Mark a step as completed and show the next step banner
		completeStep: (step: number) => {
			update((state) => {
				const completedSteps = state.completedSteps.includes(step)
					? state.completedSteps
					: [...state.completedSteps, step].sort((a, b) => a - b);

				return {
					...state,
					completedSteps,
					lastCompletedStep: step,
					lastActiveStep: Math.max(state.lastActiveStep, step + 1),
					showNextStepBanner: true,
					bannerDismissedAt: null
				};
			});
		},

		// Dismiss the next step banner (user clicked "I'll do this later")
		dismissBanner: () => {
			update((state) => ({
				...state,
				showNextStepBanner: false,
				bannerDismissedAt: Date.now()
			}));
		},

		// Hide banner after auto-dismiss timeout
		hideBanner: () => {
			update((state) => ({
				...state,
				showNextStepBanner: false
			}));
		},

		// Dismiss the entire setup wizard
		dismissWizard: () => {
			update((state) => ({
				...state,
				dismissed: true
			}));
		},

		// Show the wizard again (user wants to resume)
		showWizard: () => {
			update((state) => ({
				...state,
				dismissed: false
			}));
		},

		// Mark completion celebration as shown
		markCelebrationShown: () => {
			update((state) => ({
				...state,
				completionCelebrationShown: true
			}));
		},

		// Reset the wizard (for testing or starting over)
		reset: () => {
			const initialState: SetupWizardState = {
				dismissed: false,
				completedSteps: [],
				lastActiveStep: 1,
				completionCelebrationShown: false,
				showNextStepBanner: false,
				lastCompletedStep: null,
				bannerDismissedAt: null
			};
			set(initialState);
		},

		// Update completed steps based on current data state
		syncWithDataState: (state: {
			hasSourceConnections: boolean;
			hasStreams: boolean;
			hasCDCJobs: boolean;
		}) => {
			update((wizardState) => {
				const completedSteps: number[] = [];
				if (state.hasSourceConnections) completedSteps.push(1);
				if (state.hasStreams) completedSteps.push(2);
				if (state.hasCDCJobs) completedSteps.push(3);

				// Determine the next step to work on
				let lastActiveStep = 1;
				if (state.hasSourceConnections) lastActiveStep = 2;
				if (state.hasStreams) lastActiveStep = 3;
				if (state.hasCDCJobs) lastActiveStep = 3; // All done

				return {
					...wizardState,
					completedSteps,
					lastActiveStep
				};
			});
		}
	};
}

export const setupWizard = createSetupWizardStore();

// Derived store for checking if all steps are complete (3 steps now)
export const isSetupComplete = derived(setupWizard, ($wizard) =>
	$wizard.completedSteps.includes(1) &&
	$wizard.completedSteps.includes(2) &&
	$wizard.completedSteps.includes(3)
);

// Derived store for getting the current step number
export const currentStep = derived(setupWizard, ($wizard) => $wizard.lastActiveStep);

// Derived store for progress percentage (3 steps now)
export const setupProgress = derived(setupWizard, ($wizard) =>
	($wizard.completedSteps.length / 3) * 100
);

// Export the banner timeout for components to use
export const BANNER_AUTO_DISMISS_MS = BANNER_TIMEOUT;
