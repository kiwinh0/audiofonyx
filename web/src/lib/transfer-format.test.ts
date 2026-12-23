import { describe, expect, it } from 'vitest';
import {
	formatAudio,
	formatSize,
	formatSpeed,
	formatTimeLeft,
	sparkline
} from './transfer-format.js';

describe('transfer figures', () => {
	it('uses the unit that suits the amount', () => {
		expect(formatSize(7_400_000, 'en')).toBe('7.4 MB');
		expect(formatSize(1_250_000_000, 'en')).toBe('1.25 GB');
		expect(formatSpeed(2_900_000, 'en')).toBe('2.9 MB/s');
		expect(formatSpeed(640_000, 'en')).toBe('640 kB/s');
		expect(formatSize(7_400_000, 'es')).toBe('7,4 MB');
	});

	it('tells the time left only when it can be known', () => {
		const half = { downloaded_bytes: 50, total_bytes: 100 };
		expect(formatTimeLeft({ ...half, speed: 20 }, 'en')).toBe('3 sec');
		expect(formatTimeLeft({ ...half, speed: 0.5 }, 'en')).toBe('2 min');
		expect(formatTimeLeft(half, 'en')).toBeUndefined();
		expect(formatTimeLeft({ speed: 20 }, 'en')).toBeUndefined();
	});

	it('names the format, with its bitrate when known', () => {
		expect(formatAudio({ codec: 'aac', bitrate: 128_300 })).toBe('AAC 128 kbps');
		expect(formatAudio({ codec: 'aac', bitrate: 0 })).toBe('AAC');
		expect(formatAudio({})).toBe('—');
	});

	it('draws nothing until there are two values to join', () => {
		expect(sparkline([5])).toBe('');
		expect(sparkline([0, 0])).toBe('');
		expect(sparkline([5, 10])).toBe('M0.0,21.0 L100.0,4.0');
	});

	it('rounds the values between the first and the last', () => {
		expect(sparkline([5, 10, 5])).toBe('M0.0,21.0 Q50.0,4.0 100.0,21.0');
		expect(sparkline([0, 10, 0, 10, 0])).toBe(
			'M0.0,38.0 Q25.0,4.0 37.5,21.0 Q50.0,38.0 62.5,21.0 Q75.0,4.0 100.0,38.0'
		);
	});
});
