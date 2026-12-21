import { describe, expect, it } from 'vitest';
import type { Track } from '#lib/api/client.js';
import {
	hasCurrentMetadata,
	readPlayerSnapshot,
	restoreMediaPosition,
	writePlayerSnapshot,
	type PlayerSnapshot
} from './player-persistence.js';

const track = (id: string) => ({ id, title: id }) as Track;
const snapshot: PlayerSnapshot = {
	queue: [track('first'), track('second')],
	index: 1,
	shuffle: true,
	repeat: 'all',
	volume: 0.6,
	muted: false,
	position: 42.375
};

describe('player position persistence', () => {
	it('round trips the current track, queue and fractional paused position without requesting playback', () => {
		const encoded = writePlayerSnapshot(snapshot);
		expect(readPlayerSnapshot(encoded)).toEqual(snapshot);
		expect(JSON.parse(encoded)).not.toHaveProperty('playWhenReady');
	});

	it('restores legacy, mismatched and malformed positions safely at zero', () => {
		for (const position of [
			{},
			{ position: 99, positionTrackId: 'first' },
			{ position: -3, positionTrackId: 'second' },
			{ position: '42', positionTrackId: 'second' }
		]) {
			expect(
				readPlayerSnapshot(JSON.stringify({ ...snapshot, position: undefined, ...position }))
			).toEqual({ ...snapshot, position: 0 });
		}
		expect(readPlayerSnapshot('null')).toBeNull();
	});
});

describe('media position restoration', () => {
	it('waits for metadata from the requested source and ignores stale events', () => {
		const media = {
			src: '/stream/second',
			currentSrc: '/stream/first',
			readyState: 1,
			currentTime: 9,
			duration: 120
		};
		expect(restoreMediaPosition(media, 42.375)).toBeNull();
		expect(media.currentTime).toBe(9);
		media.currentSrc = media.src;
		media.readyState = 0;
		expect(hasCurrentMetadata(media)).toBe(false);
		expect(restoreMediaPosition(media, 42.375)).toBeNull();
		media.readyState = 1;
		expect(restoreMediaPosition(media, 42.375)).toBe(42.375);
		expect(media.currentTime).toBe(42.375);
	});

	it('clamps a position beyond the current audio duration', () => {
		const media = {
			src: '/stream/second',
			currentSrc: '/stream/second',
			readyState: 1,
			currentTime: 0,
			duration: 18
		};
		expect(restoreMediaPosition(media, 42.375)).toBe(18);
		expect(media.currentTime).toBe(18);
	});
});
