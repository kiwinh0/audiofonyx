import { describe, expect, it } from 'vitest';
import { coverPalette } from './cover-palette.js';

describe('now playing artwork palette', () => {
	it('returns a neutral fallback for unreadable or effectively white artwork', () => {
		expect(coverPalette(new Uint8ClampedArray([10, 4, 8, 255, 255, 255, 255, 255]))).toBeNull();
	});
	it('uses the artwork tint without transparent padding distorting it', () => {
		expect(coverPalette(new Uint8ClampedArray([50, 180, 120, 255, 240, 2, 0, 0]))).toBe(
			'rgb(50 180 120)'
		);
	});
});
