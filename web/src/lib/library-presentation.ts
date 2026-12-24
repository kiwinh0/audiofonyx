import type { Track } from '#lib/api/client.js';

export function localArtistArtwork(
	tracks: Track[]
): Record<string, { trackId: string; album: string }> {
	const artwork: Record<string, { trackId: string; album: string }> = {};
	for (const track of tracks) {
		if (
			track.artist_id &&
			track.has_cover &&
			track.album &&
			!Object.hasOwn(artwork, track.artist_id)
		) {
			artwork[track.artist_id] = { trackId: track.id, album: track.album };
		}
	}
	return artwork;
}

export type LibraryView = 'artists' | 'albums' | 'tracks';

export function libraryViewFromURL(value: string | null): LibraryView {
	return value === 'artists' || value === 'tracks' ? value : 'albums';
}

// Navigation without a change to the view parameter must not undo a manual choice.
export function libraryViewAfterNavigation(
	before: string | null,
	after: string | null
): LibraryView | undefined {
	if (before !== after) return libraryViewFromURL(after);
}
