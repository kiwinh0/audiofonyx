import {
	getCatalogArtist,
	getCatalogArtistProfile,
	getMusicBrainzArtist,
	getMusicBrainzArtistProfile,
	listAcquisitionBadges,
	searchLibrary,
	searchMusicBrainz,
	type CatalogArtist,
	type CatalogArtistDetail,
	type MBArtist,
	type MBArtistDetail,
	type SearchResults,
	type Wanted
} from './api/client.js';

export function isMBID(value: string): boolean {
	return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value);
}

export async function loadCatalogArtist(
	id: string,
	signal: AbortSignal,
	on: {
		profile: (profile: CatalogArtist) => void;
		deezer: (detail: CatalogArtistDetail | null) => void;
		mbProfile: (profile: MBArtist) => void;
		musicBrainz: (detail: MBArtistDetail | null) => void;
		library: (results: SearchResults | null) => void;
		wanted: (result: Wanted[]) => void;
		error: () => void;
	},
	admin = true
): Promise<void> {
	async function settle<T>(work: Promise<T | null>, publish: (result: T | null) => void) {
		const result = await work.catch(() => null);
		if (!signal.aborted) publish(result);
	}

	void settle(listAcquisitionBadges(admin, signal), (result) => on.wanted(result?.wanted ?? []));

	if (isMBID(id)) {
		const profile = await getMusicBrainzArtistProfile(id, signal).catch(() => null);
		if (signal.aborted) return;
		if (!profile) return on.error();
		on.mbProfile(profile);
		void settle(searchLibrary(profile.name, { limit: 200, signal }), on.library);
		await settle(getMusicBrainzArtist(id, signal), on.musicBrainz);
		return;
	}

	const profile = await getCatalogArtistProfile(id, signal).catch(() => null);
	if (signal.aborted) return;
	if (!profile) return on.error();
	on.profile(profile);

	async function resolveMusicBrainz(name: string) {
		const { artists } = await searchMusicBrainz(name, 5, signal);
		if (signal.aborted) return null;
		const key = name.toLocaleLowerCase().trim();
		const exactIDs = new Set(
			artists
				.filter((entry) => entry.id && entry.name.toLocaleLowerCase().trim() === key)
				.map((entry) => entry.id)
		);
		// A unique exact name is only a provisional match. Do not select an
		// approximate match or choose arbitrarily between homonyms.
		const matchID = exactIDs.size === 1 ? exactIDs.values().next().value : undefined;
		return matchID ? getMusicBrainzArtist(matchID, signal) : null;
	}

	void settle(searchLibrary(profile.name, { limit: 200, signal }), on.library);
	await Promise.all([
		settle(getCatalogArtist(id, signal), on.deezer),
		settle(resolveMusicBrainz(profile.name), on.musicBrainz)
	]);
}
