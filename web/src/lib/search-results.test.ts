import { describe, expect, it } from 'vitest';
import type { SearchResults, Track } from '#lib/api/client.js';
import { withTrack, withoutAlbum, withoutTrack } from './search-results.js';

const results = {
	query: 'q',
	artists: [],
	albums: [{ id: 'one' }, { id: 'two' }],
	tracks: [
		{ id: 'a', album_id: 'one', title: 'Old' },
		{ id: 'b', album_id: 'two', title: 'Other' }
	]
} as unknown as SearchResults;

describe('library results after a change', () => {
	it('drops a removed album with its tracks', () => {
		const next = withoutAlbum(results, 'one');
		expect(next?.albums.map(({ id }) => id)).toEqual(['two']);
		expect(next?.tracks.map(({ id }) => id)).toEqual(['b']);
	});

	it('drops a removed track and shows an edited one', () => {
		expect(withoutTrack(results, 'a')?.tracks.map(({ id }) => id)).toEqual(['b']);
		const edited = { id: 'a', album_id: 'one', title: 'New' } as Track;
		expect(withTrack(results, edited)?.tracks.map(({ title }) => title)).toEqual(['New', 'Other']);
	});

	it('leaves an unsearched page alone', () => {
		expect(withoutAlbum(null, 'one')).toBeNull();
		expect(withoutTrack(null, 'a')).toBeNull();
	});
});
