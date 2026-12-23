import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/client.js';
import { updateOutcome, versionRoll } from './update-steps.js';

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

describe('the version turning over', () => {
	it('keeps what both have in common, up to a separator', () => {
		expect(versionRoll('Ya tienes la v0.1.0-beta.19', 'v0.1.0-beta.10', 'v0.1.0-beta.19')).toEqual({
			before: 'Ya tienes la ',
			same: 'v0.1.0-beta.',
			old: '10',
			next: '19',
			after: ''
		});
		expect(versionRoll('v0.2.0 is ready', 'v0.1.9', 'v0.2.0')).toMatchObject({
			same: 'v0.',
			old: '1.9',
			next: '2.0',
			after: ' is ready'
		});
	});

	it('has nothing to turn without two versions in the sentence', () => {
		expect(versionRoll('Done', 'v1.0.0', 'v1.1.0')).toBeUndefined();
		expect(versionRoll('v1.0.0', '', 'v1.0.0')).toBeUndefined();
	});
});
