import { describe, expect, it } from 'vitest';
import { homePlayback } from './home-listening.js';

const paused = {
	hasTrack: true,
	position: 42.375,
	duration: 90,
	error: null,
	playing: false,
	playWhenReady: false
};

describe('homePlayback', () => {
	it('uses an actual paused checkpoint, even before media metadata arrives', () => {
		expect(homePlayback(paused)).toBe('paused');
		expect(homePlayback({ ...paused, duration: 0 })).toBe('paused');
	});

	it('does not present an empty, failed, finished or zero-position item as continue listening', () => {
		for (const values of [
			{ hasTrack: false },
			{ position: 0 },
			{ position: NaN },
			{ position: 89.9 },
			{ position: 100 },
			{ error: 'Could not load' }
		]) {
			expect(homePlayback({ ...paused, ...values })).toBe('editorial');
		}
	});

	it('keeps ongoing playback and a pending play request separate from resume', () => {
		expect(homePlayback({ ...paused, playing: true, playWhenReady: true })).toBe('playing');
		expect(homePlayback({ ...paused, playWhenReady: true })).toBe('loading');
	});
});
