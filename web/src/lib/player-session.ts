// Notify other tabs to recheck the session; this signal carries no account ID.
export const PLAYER_SESSION_CHANGED = 'audiofonyx.player-session-changed';

export function announcePlayerSessionChange() {
	try {
		localStorage.setItem(PLAYER_SESSION_CHANGED, Date.now() + ':' + Math.random());
	} catch {
		// Tabs still recheck the server on focus and when restored from history.
	}
}
