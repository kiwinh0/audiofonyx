import { describe, expect, it } from 'vitest';
import { endedIndex, manualNextIndex } from './queue.js';

describe('manualNextIndex', () => {
	it('advances normally and stops at the end', () => {
		expect(manualNextIndex(0, 3, false, 'off')).toBe(1);
		expect(manualNextIndex(2, 3, false, 'off')).toBe(-1);
	});

	it('wraps with repeat all', () => {
		expect(manualNextIndex(2, 3, false, 'all')).toBe(0);
	});

	it('picks the other track when shuffling two', () => {
		expect(manualNextIndex(0, 2, true, 'off')).toBe(1);
		expect(manualNextIndex(1, 2, true, 'off')).toBe(0);
	});
});

describe('endedIndex', () => {
	it('replays the current track with repeat one', () => {
		expect(endedIndex(0, 1, false, 'one')).toEqual({ index: 0, replay: true });
	});

	it('wraps with repeat all at the end', () => {
		expect(endedIndex(2, 3, false, 'all')).toEqual({ index: 0, replay: false });
	});

	it('stops at the end with no repeat', () => {
		expect(endedIndex(2, 3, false, 'off')).toEqual({ index: -1, replay: false });
	});
});
