import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.js';
import { RevisionWriter } from './personal-playback.js';

describe('revision-conditional playback checkpoints', () => {
	it('coalesces requests, orders writes and uses the returned revision', async () => {
		const controller = new AbortController();
		let resolveRead!: (value: { revision: number }) => void;
		const read = vi.fn(
			() => new Promise<{ revision: number }>((resolve) => (resolveRead = resolve))
		);
		const write = vi.fn((_value: number, previous: { revision: number }) =>
			Promise.resolve({ revision: previous.revision + 1 })
		);
		const writer = new RevisionWriter(controller.signal, read, write);
		writer.update(1);
		writer.update(2);
		resolveRead({ revision: 4 });
		await vi.waitFor(() =>
			expect(write).toHaveBeenCalledWith(2, { revision: 4 }, controller.signal)
		);
		writer.update(3);
		await vi.waitFor(() =>
			expect(write).toHaveBeenCalledWith(3, { revision: 5 }, controller.signal)
		);
		expect(read).toHaveBeenCalledTimes(1);
		expect(write).toHaveBeenCalledTimes(2);
	});

	it('never overwrites a newer remote revision after conflict', async () => {
		const controller = new AbortController();
		const write = vi
			.fn<(value: number) => Promise<{ revision: number }>>()
			.mockRejectedValue(new ApiError(409, 'playback_conflict'));
		const writer = new RevisionWriter(
			controller.signal,
			() => Promise.resolve({ revision: 1 }),
			write
		);
		writer.update(1);
		await vi.waitFor(() => expect(write).toHaveBeenCalledTimes(1));
		writer.update(2);
		await Promise.resolve();
		expect(write).toHaveBeenCalledTimes(1);
	});

	it('does not send an in-flight checkpoint after the active account closes', async () => {
		const controller = new AbortController();
		let resolveRead!: (value: { revision: number }) => void;
		const read = () => new Promise<{ revision: number }>((resolve) => (resolveRead = resolve));
		const write = vi
			.fn<(value: number) => Promise<{ revision: number }>>()
			.mockResolvedValue({ revision: 1 });
		const writer = new RevisionWriter(controller.signal, read, write);
		writer.update(10);
		controller.abort();
		resolveRead({ revision: 0 });
		await Promise.resolve();
		expect(write).not.toHaveBeenCalled();
	});
});
