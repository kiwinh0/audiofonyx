import type { AuthStatus, LibraryStats } from '#lib/api/client.js';

export function homeOnboarding(auth: AuthStatus | null, stats: LibraryStats | null) {
	return {
		needsAdmin: auth?.setup_required === true,
		emptyLibrary: stats?.tracks === 0
	};
}
