import { expect, it } from 'vitest';
import { libraryViewAfterNavigation, libraryViewFromURL } from './library-presentation.js';

it('applies explicit library tabs across reused-route navigations without resetting manual selections otherwise', () => {
	expect(libraryViewFromURL('tracks')).toBe('tracks');
	expect(libraryViewAfterNavigation(null, 'tracks')).toBe('tracks');
	expect(libraryViewAfterNavigation('tracks', null)).toBe('albums');
	expect(libraryViewAfterNavigation('tracks', 'artists')).toBe('artists');
	expect(libraryViewAfterNavigation('tracks', 'invalid')).toBe('albums');
	expect(libraryViewAfterNavigation(null, null)).toBeUndefined();
	expect(libraryViewAfterNavigation('tracks', 'tracks')).toBeUndefined();
});
