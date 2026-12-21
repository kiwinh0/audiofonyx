import { describe, expect, it } from 'vitest';
import { activeLineIndex, parseLrc } from './lrc.js';

describe('parseLrc', () => {
	it('parses timestamps, multi-timestamp lines and sorts by time', () => {
		const lines = parseLrc(
			['[00:12.34] Hola', '[00:15.00][00:30.50] Repetida', 'texto sin tiempo'].join('\n')
		);
		expect(lines).toEqual([
			{ time: 12.34, text: 'Hola' },
			{ time: 15, text: 'Repetida' },
			{ time: 30.5, text: 'Repetida' }
		]);
	});

	it('handles mm:ss and three-digit fractions', () => {
		const lines = parseLrc('[01:02] uno\n[00:03.123] dos');
		expect(lines[0].time).toBeCloseTo(3.123, 3);
		expect(lines[1]).toEqual({ time: 62, text: 'uno' });
	});
});

describe('activeLineIndex', () => {
	const lines = parseLrc('[00:00.00] a\n[00:10.00] b\n[00:20.00] c');
	it('tracks the current line', () => {
		expect(activeLineIndex(lines, -1)).toBe(-1);
		expect(activeLineIndex(lines, 0)).toBe(0);
		expect(activeLineIndex(lines, 5)).toBe(0);
		expect(activeLineIndex(lines, 10)).toBe(1);
		expect(activeLineIndex(lines, 100)).toBe(2);
	});
});
