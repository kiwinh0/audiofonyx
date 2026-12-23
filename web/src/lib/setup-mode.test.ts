import { beforeAll, describe, expect, it, vi } from 'vitest';
import {
	showSetupWizard,
	setupCodeFromHash,
	setupStepProgress,
	submitSetupForm,
	setupFooterActions,
	type SetupStep
} from './setup-mode';
import { loadLanguage, translate } from './i18n.svelte';

beforeAll(() => loadLanguage('es'));

describe('first-run onboarding', () => {
	it('opens setup only when server status indicates it is required', () => {
		for (const deniedOrUnknown of [undefined, null, '', 'true', 1, false]) {
			expect(showSetupWizard(deniedOrUnknown)).toBe(false);
		}
		expect(showSetupWizard(true)).toBe(true);
	});

	it('accepts a complete native setup code only from a URL fragment', () => {
		const code = 'aB_-'.repeat(8);
		expect(setupCodeFromHash('#setup=' + code)).toBe(code);
		expect(setupCodeFromHash('#setup=short')).toBe('');
		expect(setupCodeFromHash('#other=secret')).toBe('');
	});

	it('provides guidance and three steps in both languages', () => {
		expect(translate('en', 'setup.welcome')).toBe('Welcome to Audiofonyx');
		expect(translate('en', 'setup.account')).toBe('Your administrator account');
		expect(translate('en', 'setup.ready')).toBe('All set');
		expect(translate('en', 'setup.welcomeHelp')).toContain('first administrator');
		expect(translate('es', 'setup.welcome')).toContain('bienvenida a Audiofonyx');
		expect(translate('es', 'setup.account')).toBe('Tu cuenta de administrador');
		expect(translate('es', 'setup.ready')).toBe('Todo listo');
		expect(translate('es', 'setup.welcomeHelp')).toBe(
			'Crea la primera cuenta de administrador para empezar a usar Audiofonyx.'
		);
		expect(translate('es', 'setup.openApp')).toBe('Entrar en Audiofonyx');
		for (const language of ['en', 'es'] as const) {
			for (const key of ['setup.welcomeHelp', 'setup.accountHelp'] as const) {
				expect(translate(language, key)).not.toMatch(/music|música|import|library|biblioteca/i);
			}
		}
		// Fin points to what the new administrator can do next, not what the
		// wizard itself did or which music is already available.
		expect(translate('en', 'setup.readyHelp')).toBe('Add your music to start listening.');
		expect(translate('es', 'setup.readyHelp')).toBe('Añade tu música y empieza a escuchar.');
	});

	it('grows and retracts the progress connector at the same fixed points', () => {
		expect([0, 1, 2, 1, 0].map((step) => setupStepProgress(step, 3))).toEqual([0, 0.5, 1, 0.5, 0]);
	});

	it('submits the account only before creation and routes back through all review steps', () => {
		expect(setupFooterActions(0, false)).toEqual({
			back: null,
			forward: { kind: 'step', step: 1 }
		});
		expect(setupFooterActions(1, false)).toEqual({ back: 0, forward: { kind: 'submit-account' } });
		let step: SetupStep = 2;
		const traversed: SetupStep[] = [step];
		for (const direction of ['back', 'back', 'forward', 'forward'] as const) {
			const action = setupFooterActions(step, true);
			if (direction === 'back') {
				expect(action.back).not.toBeNull();
				step = action.back!;
			} else {
				expect(action.forward.kind).toBe('step');
				if (action.forward.kind !== 'step') throw new Error('Review must not submit an account');
				step = action.forward.step;
			}
			traversed.push(step);
		}
		expect(traversed).toEqual([2, 1, 0, 1, 2]);
		expect(setupFooterActions(step, true).forward).toEqual({ kind: 'open-app' });
		expect(translate('es', 'setup.continue')).toBe('Continuar');
		expect(translate('en', 'setup.continue')).toBe('Continue');
	});

	it('accepts native form submission and blocks duplicate submission', () => {
		const submit = vi.fn();
		// Native form submit is the same event for pressing Enter in a field
		// and activating its submit button with the keyboard.
		const formSubmit = new Event('submit', { cancelable: true });
		submitSetupForm(formSubmit, true, submit);
		expect(formSubmit.defaultPrevented).toBe(true);
		expect(submit).toHaveBeenCalledTimes(1);

		const again = new Event('submit', { cancelable: true });
		submitSetupForm(again, false, submit);
		expect(again.defaultPrevented).toBe(true);
		expect(submit).toHaveBeenCalledTimes(1);
	});
});
