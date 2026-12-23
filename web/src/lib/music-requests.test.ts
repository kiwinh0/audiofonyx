import { describe, expect, it } from 'vitest';
import type { MusicRequest } from '#lib/api/client.js';
import { isUnderWay, longestWaiting, requestsOf, requestState } from '#lib/music-requests.js';

const request = (id: string, extra: Partial<MusicRequest> = {}): MusicRequest => ({
	id,
	requester_id: 'ana',
	requester_username: 'ana',
	status: 'pending',
	created_at: '2026-01-01T00:00:00Z',
	...extra
});

describe('requestState', () => {
	it('keeps what has not been approved', () => {
		expect(requestState(request('a'))).toBe('pending');
		expect(requestState(request('a', { status: 'rejected', wanted_state: 'ready' }))).toBe(
			'rejected'
		);
	});

	it('follows the download of an approved one', () => {
		const approved = (wanted_state?: string) =>
			requestState(request('a', { status: 'approved', wanted_state }));
		expect(approved()).toBe('approved');
		expect(approved('queued')).toBe('queued');
		expect(approved('searching')).toBe('running');
		expect(approved('tagging')).toBe('running');
		expect(approved('ready')).toBe('ready');
		expect(approved('failed')).toBe('failed');
		expect(approved('cancelled')).toBe('cancelled');
	});

	it('watches only the downloads still moving', () => {
		expect(isUnderWay(request('a', { status: 'approved', wanted_state: 'queued' }))).toBe(true);
		expect(isUnderWay(request('a', { status: 'approved', wanted_state: 'ready' }))).toBe(false);
		expect(isUnderWay(request('a'))).toBe(false);
	});
});

describe('the cards', () => {
	const list = [
		request('new', { created_at: '2026-03-01T00:00:00Z' }),
		request('old', { created_at: '2026-02-01T00:00:00Z' }),
		request('done', { status: 'approved', created_at: '2026-01-01T00:00:00Z' }),
		request('other', { requester_id: 'ben', created_at: '2026-04-01T00:00:00Z' })
	];

	it('opens the pending request that has waited longest', () => {
		expect(longestWaiting(list)?.id).toBe('old');
		expect(longestWaiting([list[2]])).toBeUndefined();
	});

	it('lists what one person asked for, latest first', () => {
		expect(requestsOf(list, 'ana').map((item) => item.id)).toEqual(['new', 'old', 'done']);
	});
});
