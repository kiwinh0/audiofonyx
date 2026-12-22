import { afterEach, describe, expect, it, vi } from 'vitest';
import { confirmInstalledUpdate, stagedUpdateActions } from './update-confirmation.js';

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

	it('reports the old version without inferring why the requested version did not start', async () => {
		vi.useFakeTimers();
		const onVersion = vi.fn();
		const read = vi.fn().mockResolvedValue({ version: 'v1' });
		const result = confirmInstalledUpdate('v2', read, new AbortController().signal, {
			attempts: 2,
			interval: 10,
			onVersion
		});
		await vi.runAllTimersAsync();
		expect(await result).toBe('uncertain');
		expect(onVersion).toHaveBeenLastCalledWith('v1');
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

describe('staged update actions', () => {
	const stage = {
		can_apply: true,
		can_migrate: true,
		version: 'v2',
		staged_file: 'v2/package.tar.gz'
	};

	it.each([
		['same_schema', true, false],
		['schema_migration', false, true],
		['schema_migration_required', false, false],
		['schema_history_incompatible', false, false],
		['compatibility_unavailable', false, false],
		['unknown_future_state', false, false],
		[undefined, true, true]
	])('gates actions on readiness %s', (apply_readiness, apply, migrate) => {
		expect(stagedUpdateActions({ ...stage, apply_readiness })).toEqual({
			staged: true,
			apply,
			migrate
		});
	});

	it('does not queue an unstaged, stale, already queued or notice-only release', () => {
		for (const change of [
			{ staged_file: undefined },
			{ version: 'v3' },
			{ queued_version: 'v2' },
			{ can_apply: false }
		]) {
			expect(stagedUpdateActions({ ...stage, ...change }).apply).toBe(false);
			expect(stagedUpdateActions({ ...stage, ...change }).migrate).toBe(false);
		}
	});

	it('allows explicit migration only when the supervisor supports it', () => {
		expect(
			stagedUpdateActions({ ...stage, can_migrate: false, apply_readiness: 'schema_migration' })
				.migrate
		).toBe(false);
	});
});
