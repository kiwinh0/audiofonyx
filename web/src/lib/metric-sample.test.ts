import { describe, expect, it } from 'vitest';
import { nextMetricSampleTime } from './metric-sample.js';

describe('metric history', () => {
	it('waits for a completed sample and never appends the cached sample twice', () => {
		const first = '2026-01-02T03:04:05.00123Z';
		const second = '2026-01-02T03:04:10.00123Z';
		expect(nextMetricSampleTime(null, null)).toBeNull();
		expect(nextMetricSampleTime(undefined, null)).toBeNull();
		expect(nextMetricSampleTime('not-a-timestamp', null)).toBeNull();
		expect(nextMetricSampleTime(first, null)).toEqual({ id: first, at: Date.parse(first) });
		expect(nextMetricSampleTime(first, first)).toBeNull();
		expect(nextMetricSampleTime(second, first)).toEqual({ id: second, at: Date.parse(second) });
	});
});
