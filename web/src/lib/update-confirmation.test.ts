import { afterEach, describe, expect, it, vi } from 'vitest';
import { confirmInstalledUpdate } from './update-confirmation.js';

afterEach(() => vi.useRealTimers());

describe('managed update confirmation', () => {
	it('waits through an outage and rejects an old or different version until the exact version responds', async () => {
		vi.useFakeTimers();
		const read = vi
			.fn<(signal: AbortSignal) => Promise<{ version: string }>>()
			.mockResolvedValueOnce({ version: 'v0.1.0-beta.1' })
			.mockRejectedValueOnce(new Error('restarting'))
			.mockResolvedValueOnce({ version: 'v0.1.0-beta.3' })
			.mockResolvedValueOnce({ version: 'v0.1.0-beta.2' });
		const onProbe = vi.fn();
		const result = confirmInstalledUpdate('v0.1.0-beta.2', read, new AbortController().signal, {
			interval: 10,
			onProbe
		});
		await vi.runAllTimersAsync();
		expect(await result).toBe('installed');
		expect(read).toHaveBeenCalledTimes(4);
		expect(onProbe).toHaveBeenCalledTimes(4);
	});

	it('ends uncertain after a bounded number of stalled requests', async () => {
		vi.useFakeTimers();
		const read = vi.fn(() => new Promise<{ version: string }>(() => {}));
		const result = confirmInstalledUpdate('v2', read, new AbortController().signal, {
			attempts: 3,
			interval: 10,
			requestTimeout: 25
		});
		await vi.runAllTimersAsync();
		expect(await result).toBe('uncertain');
		expect(read).toHaveBeenCalledTimes(3);
	});

	it('cancels the probe without announcing success or retrying', async () => {
		vi.useFakeTimers();
		const controller = new AbortController();
		const read = vi.fn((signal: AbortSignal) => {
			expect(signal.aborted).toBe(false);
			controller.abort();
			return Promise.resolve({ version: 'v2' });
		});
		const result = confirmInstalledUpdate('v2', read, controller.signal, { interval: 10 });
		await vi.runAllTimersAsync();
		expect(await result).toBe('cancelled');
		expect(read).toHaveBeenCalledTimes(1);
	});
});
