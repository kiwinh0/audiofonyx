import { describe, expect, it } from 'vitest';
import {
	albumInLocal,
	artistInLocal,
	inWishlist,
	normalize,
	sameArtist,
	sameTitle,
	trackInLocal
} from './match.js';

describe('normalize', () => {
	it('folds case, accents and punctuation', () => {
		expect(normalize('  Laura  Pausini ')).toBe('laura pausini');
		expect(normalize('Se fué')).toBe('se fue');
		expect(normalize('A.B.C.')).toBe('a b c');
	});
});

describe('sameTitle / sameArtist', () => {
	it('matches exact titles after normalization', () => {
		expect(sameTitle('Yo canto', 'YO CANTO')).toBe(true);
		expect(sameTitle('Yo canto', 'Yo canto 2')).toBe(false);
	});

	it('matches collaborations as the same artist', () => {
		expect(sameArtist('Laura Pausini', 'Laura Pausini & Bebe')).toBe(true);
		expect(sameArtist('Laura Pausini', 'Silvia Pausini')).toBe(false);
	});
});

describe('track / album / artist matching', () => {
	it('finds a track by title and artist', () => {
		const library = [{ title: 'Se fué', artist: 'Laura Pausini' }];
		expect(trackInLocal({ title: 'Se fue', artist: 'Laura Pausini' }, library)).toBe(true);
		expect(trackInLocal({ title: 'Se fue', artist: 'Rauw Alejandro' }, library)).toBe(false);
	});

	it('finds an album and artist', () => {
		const albums = [{ title: 'Laura Pausini - Spanish Version', artist: 'Laura Pausini' }];
		expect(albumInLocal({ title: 'Laura Pausini', artist: 'Laura Pausini' }, albums)).toBe(false);
		expect(artistInLocal('Laura Pausini', ['Laura Pausini'])).toBe(true);
	});

	it('detects an item already requested but not yet imported', () => {
		const wanted = [
			{ title: 'Se fué', artist: 'Laura Pausini', state: 'downloading' },
			{ title: 'Amores extraños', artist: 'Laura Pausini', state: 'ready' }
		];
		expect(inWishlist({ title: 'Se fue', artist: 'Laura Pausini' }, wanted)).toBe(true);
		expect(inWishlist({ title: 'Amores extraños', artist: 'Laura Pausini' }, wanted)).toBe(false);
	});
});
