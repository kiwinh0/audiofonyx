import { describe, expect, it } from 'vitest';
import type { Track } from '#lib/api/client.js';
import {
	libraryViewAfterNavigation,
	libraryViewFromURL,
	localArtistArtwork
} from './library-presentation.js';

describe('local artist artwork', () => {
	it('uses the first eligible local cover as album art, not a provider identity', () => {
		const track = (id: string, artist_id: string, album: string, has_cover: boolean) =>
			({ id, artist_id, album, has_cover }) as Track;
		expect(
			localArtistArtwork([
				track('unmarked', 'a', 'First', false),
				track('covered', 'a', 'Second', true),
				track('other', 'a', 'Another', true),
				track('unnamed-record', 'b', '', true),
				track('unknown-artist', '', 'A release', true),
				track('plain', 'c', 'Third', false)
			])
		).toEqual({ a: { trackId: 'covered', album: 'Second' } });
	});
});

it('applies explicit library tabs across reused-route navigations without resetting manual selections otherwise', () => {
	expect(libraryViewFromURL('tracks')).toBe('tracks');
	expect(libraryViewAfterNavigation(null, 'tracks')).toBe('tracks');
	expect(libraryViewAfterNavigation('tracks', null)).toBe('albums');
	expect(libraryViewAfterNavigation('tracks', 'artists')).toBe('artists');
	expect(libraryViewAfterNavigation('tracks', 'invalid')).toBe('albums');
	expect(libraryViewAfterNavigation(null, null)).toBeUndefined();
	expect(libraryViewAfterNavigation('tracks', 'tracks')).toBeUndefined();
});
