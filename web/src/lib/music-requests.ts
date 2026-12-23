import type { MusicRequest } from '#lib/api/client.js';

export type RequestState =
	'pending' | 'rejected' | 'approved' | 'queued' | 'running' | 'ready' | 'failed' | 'cancelled';

export type RequestGroup = 'pending' | 'approved' | 'rejected';

export function requestGroup(request: MusicRequest): RequestGroup {
	return request.status;
}

/** An approved request is told by where its download stands. */
export function requestState(request: MusicRequest): RequestState {
	if (request.status !== 'approved') return request.status;
	switch (request.wanted_state) {
		case undefined:
		case '':
			return 'approved';
		case 'queued':
		case 'ready':
		case 'failed':
		case 'cancelled':
			return request.wanted_state;
		default:
			return 'running';
	}
}

export function isUnderWay(request: MusicRequest): boolean {
	const state = requestState(request);
	return state === 'queued' || state === 'running';
}

export function longestWaiting(requests: MusicRequest[]): MusicRequest | undefined {
	return requests
		.filter((request) => request.status === 'pending')
		.sort((a, b) => a.created_at.localeCompare(b.created_at))[0];
}

/** Everything one person has asked for, latest first. */
export function requestsOf(requests: MusicRequest[], requesterId: string): MusicRequest[] {
	return requests
		.filter((request) => request.requester_id === requesterId)
		.sort((a, b) => b.created_at.localeCompare(a.created_at));
}
