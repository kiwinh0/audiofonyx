import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/client.js';
import { updateOutcome } from './update-steps.js';

describe('an update request that did not end well', () => {
	it('has failed when nothing was being installed', () => {
		expect(updateOutcome(new TypeError('network'), false)).toBe('failed');
		expect(updateOutcome(new ApiError(502, 'updates_download_failed'), false)).toBe('failed');
	});

	it('has failed when the server says so', () => {
		expect(updateOutcome(new ApiError(500, 'updates_backup_failed'), true)).toBe('failed');
		expect(updateOutcome(new ApiError(401, 'unauthorized'), true)).toBe('failed');
	});

	it('is not known when the answer was lost while installing', () => {
		expect(updateOutcome(new TypeError('network'), true)).toBe('unknown');
		expect(updateOutcome(new ApiError(502, 'http_502'), true)).toBe('unknown');
		expect(updateOutcome(new ApiError(409, 'updates_apply_queued'), true)).toBe('unknown');
	});
});
