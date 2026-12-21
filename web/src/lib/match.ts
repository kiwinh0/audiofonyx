// Approximate "owned vs missing" matching between the catalogue and the local
// library. It compares normalized titles and artists; MusicBrainz edition
// differences are deliberately ignored for now.

export function normalize(value: string): string {
	return value
		.normalize('NFKD')
		.replace(/\p{M}/gu, '')
		.toLocaleLowerCase()
		.replace(/[^\p{L}\p{N}]+/gu, ' ')
		.trim();
}

export function sameTitle(left: string, right: string): boolean {
	const a = normalize(left);
	const b = normalize(right);
	return a.length > 0 && a === b;
}

export function sameArtist(left: string, right: string): boolean {
	const a = normalize(left);
	const b = normalize(right);
	if (!a || !b) return false;
	if (a === b) return true;
	return a.length > 2 && b.length > 2 && (a.includes(b) || b.includes(a));
}

export interface TrackLike {
	title: string;
	artist: string;
	album?: string;
}

export interface AlbumLike {
	title: string;
	artist: string;
}

export interface WantedLike {
	title: string;
	artist: string;
	state: string;
}

export function trackInLocal(track: TrackLike, library: TrackLike[]): boolean {
	return library.some(
		(entry) => sameTitle(track.title, entry.title) && sameArtist(track.artist, entry.artist)
	);
}

export function albumInLocal(album: AlbumLike, library: AlbumLike[]): boolean {
	return library.some(
		(entry) => sameTitle(album.title, entry.title) && sameArtist(album.artist, entry.artist)
	);
}

export function artistInLocal(name: string, library: string[]): boolean {
	return library.some((entry) => sameArtist(name, entry));
}

// A requested item counts as "in the wishlist/queue" until it has been imported
// (state `ready`) or explicitly cancelled.
export function inWishlist(track: TrackLike, wanted: WantedLike[]): boolean {
	return wanted.some(
		(entry) =>
			entry.state !== 'cancelled' &&
			entry.state !== 'ready' &&
			sameTitle(track.title, entry.title) &&
			sameArtist(track.artist, entry.artist)
	);
}
