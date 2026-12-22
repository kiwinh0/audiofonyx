import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError, type QualifiedListen } from '#lib/api/client.js';
import { ListenMeter, ListenOutbox } from '#lib/qualified-listens.js';

function fakeStorage(): Storage {
	const entries = new Map<string, string>();
	return {
		get length() {
			return entries.size;
		},
		key: (i) => [...entries.keys()][i] ?? null,
		getItem: (key) => entries.get(key) ?? null,
		setItem: (key, value) => {
			entries.set(key, value);
		},
		removeItem: (key) => {
			entries.delete(key);
		},
		clear: () => {
			entries.clear();
		}
	};
}

afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

describe('measured listens', () => {
	it('combines played segments without treating seeks, pauses or buffering as listening', () => {
		const meter = new ListenMeter();
		expect(meter.sample(0, 0, 1, 120_000)).toBeUndefined();
		expect(meter.sample(15, 15_000, 1, 120_000)).toBeUndefined();
		expect(meter.sample(90, 15_100, 1, 120_000)).toBeUndefined();
		expect(meter.sample(90, 45_100, 1, 120_000)).toBeUndefined();
		meter.breakSegment();
		expect(meter.sample(90, 70_000, 1, 120_000)).toBeUndefined();
		expect(meter.sample(105, 85_000, 1, 120_000)).toBe(30_000);
		expect(meter.sample(120, 100_000, 1, 120_000)).toBeUndefined();
	});

	it.each([2, 0.75])('counts active wall time at %sx, not the media position', (rate) => {
		const meter = new ListenMeter();
		meter.sample(0, 0, rate, 20_000);
		expect(meter.sample(5 * rate, 5_000, rate, 20_000)).toBeUndefined();
		expect(meter.sample(10 * rate, 10_000, rate, 20_000)).toBe(10_000);
	});
});

const supportsQualified = () => Promise.resolve({ history: [], qualified_events: true });

describe('scoped listen outbox', () => {
	it('replays the exact event after offline reload without touching another account', async () => {
		const store = fakeStorage();
		const submit = vi
			.fn<(event: QualifiedListen, signal?: AbortSignal) => Promise<{ recorded: boolean }>>()
			.mockResolvedValue({ recorded: true });
		vi.stubGlobal('navigator', { onLine: false });
		const first = new ListenOutbox(
			'user-a',
			'instance-a',
			() => true,
			submit,
			() => store,
			supportsQualified
		);
		first.add('track-a', 30_000);
		first.close();
		expect(store.length).toBe(1);
		const retained = JSON.parse(store.getItem(store.key(0)!)!) as QualifiedListen;
		expect(retained.event_id).toMatch(/^[a-f0-9-]{36}$/);

		vi.stubGlobal('navigator', { onLine: true });
		await new ListenOutbox(
			'user-b',
			'instance-a',
			() => true,
			submit,
			() => store,
			supportsQualified
		).flush();
		await new ListenOutbox(
			'user-a',
			'instance-b',
			() => true,
			submit,
			() => store,
			supportsQualified
		).flush();
		expect(submit).not.toHaveBeenCalled();
		await new ListenOutbox(
			'user-a',
			'instance-a',
			() => true,
			submit,
			() => store,
			supportsQualified
		).flush();
		expect(submit.mock.calls[0]?.[0]).toEqual(retained);
		expect(store.length).toBe(0);
	});

	it('keeps the original id after a lost response and stops retries at logout', async () => {
		vi.useFakeTimers();
		vi.stubGlobal('navigator', { onLine: true });
		const store = fakeStorage();
		const submit = vi
			.fn<(event: QualifiedListen, signal?: AbortSignal) => Promise<{ recorded: boolean }>>()
			.mockRejectedValueOnce(new TypeError('Network interrupted'))
			.mockResolvedValue({ recorded: true });
		const first = new ListenOutbox(
			'user-a',
			'instance-a',
			() => true,
			submit,
			() => store,
			supportsQualified
		);
		first.add('track-a', 30_000);
		await vi.advanceTimersByTimeAsync(1);
		first.close();
		await vi.advanceTimersByTimeAsync(120_000);
		expect(submit).toHaveBeenCalledTimes(1);
		expect(submit.mock.calls[0]?.[1]?.aborted).toBe(true);
		await new ListenOutbox(
			'user-a',
			'instance-a',
			() => true,
			submit,
			() => store,
			supportsQualified
		).flush();
		expect(submit.mock.calls[1]?.[0]).toEqual(submit.mock.calls[0]?.[0]);
	});

	it('does not downgrade qualified events when the server does not support them', async () => {
		vi.stubGlobal('navigator', { onLine: false });
		const store = fakeStorage();
		const submit = vi.fn().mockRejectedValue(new ApiError(405, 'method_not_allowed'));
		const outbox = new ListenOutbox(
			'user-a',
			'instance-a',
			() => true,
			submit,
			() => store,
			supportsQualified
		);
		outbox.add('track-a', 30_000);
		vi.stubGlobal('navigator', { onLine: true });
		await outbox.flush();
		await outbox.flush();
		expect(submit).toHaveBeenCalledTimes(1);
		expect(store.length).toBe(1);
		outbox.close();
	});
});
