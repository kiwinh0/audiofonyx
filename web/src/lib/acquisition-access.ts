import {
	createWanted,
	getCatalogAlbum,
	submitMusicRequest,
	type CatalogTrack,
	type WantedInput
} from '#lib/api/client.js';
import { getContext, setContext } from 'svelte';
const key = Symbol('acquisition-access');
export function provideAcquisitionAccess(canDownload: () => boolean) {
	setContext(key, canDownload);
}
export function useAcquisitionAccess() {
	const canDownload = getContext<() => boolean>(key) ?? (() => false);
	const submit = (input: WantedInput) =>
		canDownload() ? createWanted(input) : submitMusicRequest(input);
	return {
		get admin() {
			return canDownload();
		},
		submit,
		/** Asks for one song of the catalogue. Its record says whose album it goes in. */
		async submitTrack(track: CatalogTrack) {
			const record = track.album_id
				? await getCatalogAlbum(String(track.album_id)).catch(() => undefined)
				: undefined;
			return submit({
				title: track.title,
				artist: track.artist,
				album: track.album,
				album_artist: record?.artist,
				duration_ms: track.duration_ms,
				cover_url: track.cover_medium,
				year: record?.year
			});
		}
	};
}
