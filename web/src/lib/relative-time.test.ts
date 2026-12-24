import { describe, expect, it } from 'vitest';
import {
	dayLabel,
	elapsedLabel,
	lengthLabel,
	momentLabel,
	percentLeft,
	sinceLabel
} from './relative-time.js';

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

	it('gives a moment with its time, also the next day', () => {
		expect(momentLabel(at(2026, 11, 24, 3), 'es', now)).toBe('hoy, 3:00');
		expect(momentLabel(at(2026, 11, 25, 3), 'es', now)).toBe('mañana, 3:00');
		expect(momentLabel(at(2026, 11, 27, 3), 'es', now)).toBe('27 dic, 3:00');
		expect(momentLabel('nothing', 'es', now)).toBe('');
	});

	it('counts whole days from the second one', () => {
		expect(elapsedLabel(47 * 60 * 60_000, 'es')).toBe('47 h');
		expect(elapsedLabel(150 * 60 * 60_000, 'es')).toBe('6 días');
	});

	it('measures what is left between two moments', () => {
		expect(percentLeft(at(2026, 11, 23, 9), at(2026, 11, 27, 9), now)).toBe(75);
		expect(percentLeft(at(2026, 11, 20), at(2026, 11, 22), now)).toBe(0);
		expect(percentLeft(at(2026, 11, 22), at(2026, 11, 20), now)).toBe(0);
	});
});
