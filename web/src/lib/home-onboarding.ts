import type { AuthStatus, LibrarySettings, LibraryStats } from '#lib/api/client.js';

export function homeOnboarding(auth: AuthStatus | null, stats: LibraryStats | null) {
	return {
		needsAdmin: auth?.setup_required === true,
		emptyLibrary: stats?.tracks === 0
	};
}

export function showHomeFirstLibraryGuide(
	auth: AuthStatus | null,
	stats: LibraryStats | null
): boolean {
	return (
		auth?.setup_required === false &&
		auth.authenticated === true &&
		auth.user?.role === 'admin' &&
		stats?.tracks === 0
	);
}

export function homeGuideNextAction(settings: LibrarySettings | null): 'folders' | 'scan' {
	return settings?.directories.some(({ kind, automatic }) => kind === 'music' && !automatic)
		? 'scan'
		: 'folders';
}
