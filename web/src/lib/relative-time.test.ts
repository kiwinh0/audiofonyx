import { describe, expect, it } from 'vitest';
import { dayLabel, lengthLabel, sinceLabel } from './relative-time.js';

const now = new Date(2026, 11, 24, 9, 0).getTime();
const at = (year: number, month: number, day: number, hour = 0, minute = 0) =>
	new Date(year, month, day, hour, minute).toISOString();

describe('relative times', () => {
	it('counts calendar days, not periods of 24 hours', () => {
		expect(dayLabel(at(2026, 11, 24, 1), 'es', now)).toBe('hoy');
		expect(dayLabel(at(2026, 11, 23, 23), 'es', now)).toBe('ayer');
		expect(dayLabel(at(2026, 11, 20, 12), 'es', now)).toBe('hace 4 días');
	});

	it('gives the date after a week, with the year only when it is another', () => {
		expect(dayLabel(at(2026, 10, 2), 'es', now)).toBe('2 nov');
		expect(dayLabel(at(2025, 10, 2), 'es', now)).toBe('2 nov 2025');
		expect(dayLabel('nothing', 'es', now)).toBe('');
	});

	it('says minutes and hours within a day', () => {
		expect(sinceLabel(at(2026, 11, 24, 8, 45), 'es', now)).toBe('hace 15 min');
		expect(sinceLabel(at(2026, 11, 24, 7), 'es', now)).toBe('hace 2 h');
		expect(sinceLabel(at(2026, 11, 22, 7), 'es', now)).toBe('anteayer');
	});

	it('writes lengths in hours and minutes', () => {
		expect(lengthLabel(72 * 60_000, 'es')).toBe('1 h 12 min');
		expect(lengthLabel(60 * 60_000, 'es')).toBe('1 h');
		expect(lengthLabel(5_000, 'es')).toBe('1 min');
	});
});
