import { tr } from '#lib/i18n.svelte.js';
import type { MessageKey } from '#lib/i18n.svelte.js';
import type { AcquisitionEvent, Wanted, WantedState } from '#lib/api/client.js';

const wantedStateLabels: Record<WantedState, MessageKey> = {
	queued: 'downloads.state.queued',
	resolving: 'downloads.state.resolving',
	searching: 'downloads.state.searching',
	downloading: 'downloads.state.downloading',
	verifying: 'downloads.state.verifying',
	tagging: 'downloads.state.tagging',
	importing: 'downloads.state.importing',
	ready: 'downloads.state.ready',
	failed: 'downloads.state.failed',
	cancelled: 'downloads.state.cancelled'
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

/** The lists of the downloads page, in order. */
export const wantedGroups = ['active', 'ready', 'failed', 'cancelled'] as const;
export type WantedGroup = (typeof wantedGroups)[number];

export function wantedGroup({ state }: Pick<Wanted, 'state'>): WantedGroup {
	return state === 'ready' || state === 'failed' || state === 'cancelled' ? state : 'active';
}

export function wantedStateLabel(state: string): string {
	const key = wantedStateLabels[state as WantedState];
	return key ? tr(key) : state;
}

export function wantedStateClass(state: string): string {
	return wantedStateTone[state as WantedState] ?? 'text-muted border-line';
}

const timingLabels = new Map<string, MessageKey>([
	['queue_wait', 'downloads.timing.queue'],
	['tools', 'downloads.timing.tools'],
	['provider_search', 'downloads.timing.search'],
	['resolve_url', 'downloads.timing.resolve'],
	['download', 'downloads.timing.download'],
	['probe', 'downloads.timing.probe'],
	['tagging', 'downloads.timing.tagging'],
	['import', 'downloads.timing.import'],
	['attempt_timeout', 'downloads.timing.timeout']
]);

export function acquisitionEventLabel(event: AcquisitionEvent, language: string): string {
	const timing = event.timing;
	if (!timing || !Number.isFinite(timing.duration_ms) || timing.duration_ms < 0)
		return event.message;
	const label = tr(timingLabels.get(timing.phase) ?? 'downloads.timing.other');
	const unit = timing.duration_ms < 1000 ? 'millisecond' : 'second';
	const duration = new Intl.NumberFormat(language, {
		style: 'unit',
		unit,
		maximumFractionDigits: 2
	}).format(unit === 'second' ? timing.duration_ms / 1000 : timing.duration_ms);
	const outcomeLabels = new Map<string, MessageKey>([
		['failed', 'downloads.timing.failed'],
		['interrupted', 'downloads.timing.interrupted'],
		['timed_out', 'downloads.timing.timedOut'],
		['incomplete', 'downloads.timing.incomplete']
	]);
	const outcomeKey = outcomeLabels.get(timing.outcome ?? '');
	const outcome = outcomeKey ? tr(outcomeKey) : undefined;
	return [label, timing.provider, duration, outcome].filter(Boolean).join(' · ');
}

export function transferPercent(progress: number): number | undefined {
	if (!Number.isFinite(progress) || progress <= 0) return undefined;
	return Math.max(1, Math.min(100, Math.floor(progress * 100)));
}
