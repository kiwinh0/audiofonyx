import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/client.js';
import { sessionEnded } from './player-session.js';

describe('failed session check', () => {
	it('ends the session only when the server says so', () => {
		expect(sessionEnded(new ApiError(401, 'unauthenticated'))).toBe(true);
		expect(sessionEnded(new ApiError(503, 'unavailable'))).toBe(false);
		expect(sessionEnded(new TypeError('Failed to fetch'))).toBe(false);
	});
});
