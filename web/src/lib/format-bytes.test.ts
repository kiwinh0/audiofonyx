import { describe, expect, it } from 'vitest';
import { formatBytes } from './format.js';

describe('sizes on disk', () => {
	it('uses the largest unit that fits, with the numbers of the language', () => {
		expect(formatBytes(0, 'en')).toBe('0 B');
		expect(formatBytes(0.5, 'en')).toBe('1 B');
		expect(formatBytes(1023, 'en')).toBe('1,023 B');
		expect(formatBytes(1536, 'es')).toBe('1,5 KB');
		expect(formatBytes(640 * 1024 ** 2, 'es')).toBe('640 MB');
		expect(formatBytes(41.24 * 1024 ** 3, 'en')).toBe('41.2 GB');
		expect(formatBytes(Number.NaN, 'en')).toBe('0 B');
	});

	it('keeps the unit after the number in right-to-left languages', () => {
		expect(formatBytes(1536, 'ar')).toMatch(/^\u2066.+ KB\u2069$/);
	});
});
