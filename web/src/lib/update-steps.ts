import { ApiError } from '#lib/api/client.js';

/** The steps of an update, as the server names them. The restart is seen from here. */
export const updateSteps = ['signature', 'download', 'check', 'install', 'restart'] as const;

/**
 * What a request that did not end well means. Once the installation was asked
 * for, an answer lost on the way says nothing: the server may be restarting.
 */
export function updateOutcome(cause: unknown, installing: boolean): 'failed' | 'unknown' {
	if (!installing) return 'failed';
	if (!(cause instanceof ApiError) || cause.code === 'updates_apply_queued') return 'unknown';
	return cause.status < 500 || cause.code.startsWith('updates_') ? 'failed' : 'unknown';
}

/** A sentence about a new version, cut where its number starts to differ from the old one. */
export function versionRoll(sentence: string, from: string, to: string) {
	const at = to ? sentence.indexOf(to) : -1;
	if (at < 0 || !from || from === to) return undefined;
	let same = 0;
	while (same < to.length && to[same] === from[same]) same++;
	while (same > 0 && !/[.v-]/.test(to[same - 1])) same--;
	return {
		before: sentence.slice(0, at),
		same: to.slice(0, same),
		old: from.slice(same),
		next: to.slice(same),
		after: sentence.slice(at + to.length)
	};
}
