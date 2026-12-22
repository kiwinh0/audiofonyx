import { describe, expect, it, vi } from 'vitest';
import type { PersonalPlaybackState, Track } from '#lib/api/client.js';
import { hydrateDeviceQueue, validDeviceSnapshot } from '#lib/device-resume.js';

const snapshot: PersonalPlaybackState = {
	device_id: 'other',
	track_ids: ['first', 'second', 'first'],
	current_id: 'second',
	now_playing_id: '',
	position_ms: 9_000,
	revision: 5
};

function byId(id: string): Track {
	return { id, title: id, duration_ms: 8_000 } as Track;
}

describe('device resume snapshot', () => {
	it('hydrates an ordered queue, including repeats, without duplicate requests', async () => {
		const load = vi.fn((id: string) => Promise.resolve(byId(id)));
		const result = await hydrateDeviceQueue(snapshot, load);
		expect(load.mock.calls).toEqual([['first'], ['second']]);
		expect(result.tracks.map((track) => track.id)).toEqual(snapshot.track_ids);
		expect(result.index).toBe(1);
		expect(result.seconds).toBe(8);
	});

	it('rejects unknown/current-less or unbounded queues before network calls', async () => {
		const load = vi.fn((id: string) => Promise.resolve(byId(id)));
		await expect(hydrateDeviceQueue({ ...snapshot, current_id: 'absent' }, load)).rejects.toThrow(
			'Unsupported'
		);
		expect(load).not.toHaveBeenCalled();
		expect(validDeviceSnapshot({ ...snapshot, track_ids: Array<string>(101).fill('second') })).toBe(
			false
		);
	});

	it('never restores a partially loaded or mismatched queue', async () => {
		await expect(
			hydrateDeviceQueue(snapshot, () => Promise.resolve(byId('wrong')))
		).rejects.toThrow('Unexpected track response');
		await expect(
			hydrateDeviceQueue(snapshot, () => Promise.reject(new Error('Removed')))
		).rejects.toThrow('Removed');
	});
	it('preserves the exact repeated occurrence and refuses an ambiguous or invalid one', async () => {
		const load = vi.fn((id: string) => Promise.resolve(byId(id)));
		const repeated = { ...snapshot, current_id: 'first' };
		await expect(hydrateDeviceQueue(repeated, load)).rejects.toThrow('Unsupported');
		await expect(hydrateDeviceQueue({ ...repeated, current_index: null }, load)).rejects.toThrow(
			'Unsupported'
		);
		await expect(hydrateDeviceQueue({ ...repeated, current_index: 1 }, load)).rejects.toThrow(
			'Unsupported'
		);
		expect(load).not.toHaveBeenCalled();
		expect((await hydrateDeviceQueue({ ...repeated, current_index: 2 }, load)).index).toBe(2);
	});
});
