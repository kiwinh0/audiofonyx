import type { SearchResults, Track } from '#lib/api/client.js';

/** Library results already on screen, after something in them was removed or edited. */
export function withoutAlbum(results: SearchResults | null, id: string): SearchResults | null {
	if (!results) return null;
	return {
		...results,
		albums: results.albums.filter((album) => album.id !== id),
		tracks: results.tracks.filter((track) => track.album_id !== id)
	};
}

export function withoutTrack(results: SearchResults | null, id: string): SearchResults | null {
	if (!results) return null;
	return { ...results, tracks: results.tracks.filter((track) => track.id !== id) };
}

export function withTrack(results: SearchResults | null, changed: Track): SearchResults | null {
	if (!results) return null;
	return {
		...results,
		tracks: results.tracks.map((track) => (track.id === changed.id ? changed : track))
	};
}
