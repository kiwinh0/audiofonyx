// The first-run status is the only browser-side setup decision; transport
// and origin enforcement are server concerns.
export function showSetupWizard(setupRequired: unknown): boolean {
	return setupRequired === true;
}

// The native installer puts the one-time setup code in the URL fragment,
// which the browser does not send in navigation requests.
export function setupCodeFromHash(hash: string): string {
	const value = new URLSearchParams(hash.replace(/^#/, '')).get('setup') ?? '';
	return /^[A-Za-z0-9_-]{32}$/.test(value) ? value : '';
}

// Keep native form submission, including Enter on a field, rather than a
// button click-only workflow. Avoid duplicate submission while awaiting setup.
export function submitSetupForm(event: Event, canSubmit: boolean, submit: () => void): void {
	event.preventDefault();
	if (canSubmit) submit();
}

export function setupStepProgress(step: number, stages: number): number {
	return stages > 1 ? Math.max(0, Math.min(1, step / (stages - 1))) : 0;
}

export type SetupStep = 0 | 1 | 2;
type SetupForward =
	{ kind: 'step'; step: SetupStep } | { kind: 'submit-account' } | { kind: 'open-app' };

export function setupFooterActions(
	step: SetupStep,
	accountCreated: boolean
): {
	back: SetupStep | null;
	forward: SetupForward;
} {
	if (step === 0) return { back: null, forward: { kind: 'step', step: 1 } };
	if (step === 1)
		return {
			back: 0,
			forward: accountCreated ? { kind: 'step', step: 2 } : { kind: 'submit-account' }
		};
	return { back: 1, forward: { kind: 'open-app' } };
}
