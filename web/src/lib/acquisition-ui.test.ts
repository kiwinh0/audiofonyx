import { describe, expect, it } from 'vitest';
import { acquisitionEventLabel, transferPercent, wantedGroup } from './acquisition-ui.js';
import { locale } from './i18n.svelte.js';

describe('acquisition diagnostics', () => {
	it('does not present a percentage before measurable transfer progress', () => {
		expect([transferPercent(0), transferPercent(NaN), transferPercent(-1)]).toEqual([
			undefined,
			undefined,
			undefined
		]);
		expect(transferPercent(0.775)).toBe(77);
		expect(transferPercent(0.999)).toBe(99);
		expect(transferPercent(1)).toBe(100);
	});

	it('preserves older messages and formats structured timings for the selected language', () => {
		const event = { id: 1, state: 'searching', message: 'older message', created_at: '' };
		expect(acquisitionEventLabel(event, locale.language)).toBe('older message');
		const timed = {
			...event,
			timing: { phase: 'provider_search', provider: 'ytmusic', attempt: 1, duration_ms: 37034 }
		};
		expect(acquisitionEventLabel(timed, 'en')).toContain('ytmusic · 37.03 sec');
		expect(acquisitionEventLabel(timed, 'es')).toContain('ytmusic · 37,03');
		const outcome = (value: string) =>
			acquisitionEventLabel({ ...timed, timing: { ...timed.timing, outcome: value } }, 'en');
		expect(outcome('timed_out')).toContain('Timed out');
		expect(outcome('incomplete')).toContain('Partial results');
		expect(outcome('new_server_outcome')).toBe(acquisitionEventLabel(timed, 'en'));
	});
});

describe('download lists', () => {
	it('keeps every unfinished state together and each ending apart', () => {
		expect(
			(['queued', 'searching', 'importing', 'ready', 'failed', 'cancelled'] as const).map((state) =>
				wantedGroup({ state })
			)
		).toEqual(['active', 'active', 'active', 'ready', 'failed', 'cancelled']);
	});
});
