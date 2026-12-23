import { ApiError } from '#lib/api/client.js';

/** Only the server can end a session: a network failure or a restart says nothing about it. */
export function sessionEnded(cause: unknown): boolean {
	return cause instanceof ApiError && cause.status === 401;
}

// Notify other tabs to recheck the session; this signal carries no account ID.
export const PLAYER_SESSION_CHANGED = 'audiofonyx.player-session-changed';

export function announcePlayerSessionChange() {
	try {
		localStorage.setItem(PLAYER_SESSION_CHANGED, Date.now() + ':' + Math.random());
	} catch {
		// Tabs still recheck the server on focus and when restored from history.
	}
}
