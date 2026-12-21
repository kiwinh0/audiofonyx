import type { Wanted, WantedState } from '#lib/api/client.js';

export const wantedStateLabels: Record<WantedState, string> = {
	queued: 'En espera',
	resolving: 'Resolviendo',
	searching: 'Buscando',
	downloading: 'Descargando',
	verifying: 'Verificando',
	tagging: 'Etiquetando',
	importing: 'Importando',
	ready: 'Lista',
	failed: 'Fallida',
	cancelled: 'Cancelada'
};

export const wantedStateTone: Record<WantedState, string> = {
	queued: 'text-muted border-line',
	resolving: 'text-warning border-warning/30',
	searching: 'text-warning border-warning/30',
	downloading: 'text-accent border-accent/40',
	verifying: 'text-accent border-accent/40',
	tagging: 'text-accent border-accent/40',
	importing: 'text-accent border-accent/40',
	ready: 'text-mint border-mint/30',
	failed: 'text-danger border-danger/30',
	cancelled: 'text-faint border-line'
};

export function isWantedActive(wanted: Wanted): boolean {
	return (
		wanted.state === 'queued' ||
		wanted.state === 'resolving' ||
		wanted.state === 'searching' ||
		wanted.state === 'downloading' ||
		wanted.state === 'verifying' ||
		wanted.state === 'tagging' ||
		wanted.state === 'importing'
	);
}

export function isWantedTerminal(wanted: Wanted): boolean {
	return wanted.state === 'ready' || wanted.state === 'failed' || wanted.state === 'cancelled';
}

export function wantedStateLabel(state: string): string {
	return wantedStateLabels[state as WantedState] ?? state;
}

export function wantedStateClass(state: string): string {
	return wantedStateTone[state as WantedState] ?? 'text-muted border-line';
}
