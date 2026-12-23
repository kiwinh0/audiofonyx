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
