import { afterEach, describe, expect, it, vi } from 'vitest';
import { loadCatalogArtist } from './catalog-artist';

const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((settle) => (resolve = settle));
	return { promise, resolve };
}

const hooks = () => ({
	profile: vi.fn(),
	deezer: vi.fn(),
	mbProfile: vi.fn(),
	musicBrainz: vi.fn(),
	library: vi.fn(),
	wanted: vi.fn(),
	error: vi.fn()
});
const artist = { id: 10, name: 'Fixture Artist', album_count: 1, fans: 0 };
const full = { ...artist, albums: [{ id: 50, title: 'Early album' }], top_tracks: [] };
const mb = { id: '550e8400-e29b-41d4-a716-446655440000', name: artist.name };

afterEach(() => vi.unstubAllGlobals());

describe('loadCatalogArtist', () => {
	it('publishes the profile, then Deezer albums without waiting for MusicBrainz or local badges', async () => {
		const details = deferred<Response>();
		const enrichment = deferred<Response>();
		const library = deferred<Response>();
		vi.stubGlobal(
			'fetch',
			vi.fn(async (url: string) => {
				if (url.endsWith('?profile=1')) return json(artist);
				if (url.includes('/musicbrainz/')) return enrichment.promise;
				if (url.includes('/catalog/artists/')) return details.promise;
				if (url.includes('/library/')) return library.promise;
				return json({}, 503);
			})
		);
		const on = hooks();
		const done = loadCatalogArtist('10', new AbortController().signal, on);
		await vi.waitFor(() => expect(on.profile).toHaveBeenCalledWith(artist));
		expect(on.deezer).not.toHaveBeenCalled();
		details.resolve(json(full));
		await vi.waitFor(() => expect(on.deezer).toHaveBeenCalledWith(full));
		expect(on.musicBrainz).not.toHaveBeenCalled();
		enrichment.resolve(json({}, 503));
		await done;
		expect(on.musicBrainz).toHaveBeenCalledWith(null);
		expect(on.error).not.toHaveBeenCalled();
		library.resolve(json({}, 503));
	});

	it('previews direct MusicBrainz profile, ignoring discography response after navigating away', async () => {
		const late = deferred<Response>();
		vi.stubGlobal(
			'fetch',
			vi.fn(async (url: string) => {
				if (url.endsWith('?profile=1')) return json(mb);
				if (url.includes('/musicbrainz/artists/')) return late.promise;
				return json({}, 503);
			})
		);
		const on = hooks();
		const controller = new AbortController();
		const done = loadCatalogArtist(mb.id, controller.signal, on);
		await vi.waitFor(() => expect(on.mbProfile).toHaveBeenCalledWith(mb));
		controller.abort();
		late.resolve(json({ ...mb, release_groups: [] }));
		await done;
		expect(on.musicBrainz).not.toHaveBeenCalled();
		expect(on.error).not.toHaveBeenCalled();
	});
	const homonym = { ...mb, id: '550e8400-e29b-41d4-a716-446655440001' };
	const approximate = { ...mb, name: 'Another Fixture Artist' };

	it.each([
		{ label: 'two homonyms in forward order', results: [mb, homonym] },
		{ label: 'two homonyms in reverse order', results: [homonym, mb] },
		{ label: 'only an approximate name', results: [approximate] }
	])('keeps Deezer when MusicBrainz finds $label', async ({ results }) => {
		const fetch = vi.fn((url: string) => {
			if (url.endsWith('?profile=1')) return json(artist);
			if (url.includes('/musicbrainz/search?')) return json({ artists: results });
			if (url.includes('/catalog/artists/')) return json(full);
			return json({}, 503);
		});
		vi.stubGlobal('fetch', fetch);
		const on = hooks();
		await loadCatalogArtist('10', new AbortController().signal, on);
		expect(on.profile).toHaveBeenCalledWith(artist);
		expect(on.deezer).toHaveBeenCalledWith(full);
		expect(on.musicBrainz).toHaveBeenCalledWith(null);
		expect(fetch.mock.calls.some(([url]) => url.includes('/musicbrainz/artists/'))).toBe(false);
		expect(on.error).not.toHaveBeenCalled();
	});

	it('uses one distinct exact name as a provisional match, not a higher ranked approximate name', async () => {
		const detail = { ...mb, release_groups: [] };
		const fetch = vi.fn((url: string) => {
			if (url.endsWith('?profile=1')) return json(artist);
			if (url.includes('/musicbrainz/search?')) {
				return json({
					artists: [{ ...approximate, id: homonym.id }, mb, { ...mb, name: ' FIXTURE ARTIST ' }]
				});
			}
			if (url.endsWith('/musicbrainz/artists/' + mb.id)) return json(detail);
			if (url.includes('/catalog/artists/')) return json(full);
			return json({}, 503);
		});
		vi.stubGlobal('fetch', fetch);
		const on = hooks();
		await loadCatalogArtist('10', new AbortController().signal, on);
		expect(on.deezer).toHaveBeenCalledWith(full);
		expect(on.musicBrainz).toHaveBeenCalledWith(detail);
		expect(fetch.mock.calls.filter(([url]) => url.includes('/musicbrainz/artists/'))).toHaveLength(
			1
		);
	});
});
