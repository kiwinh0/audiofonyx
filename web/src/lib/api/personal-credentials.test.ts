import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	createAPIToken,
	createSubsonicCredential,
	deleteSubsonicCredential,
	getSubsonicCredentials
} from './client.js';

afterEach(() => vi.unstubAllGlobals());

describe('personal credential API', () => {
	it('creates only a scoped media token, with fresh reauthentication and an optional lifetime', async () => {
		const fetch = vi
			.fn<typeof globalThis.fetch>()
			.mockResolvedValue(
				Response.json({ token: 'fixture', token_info: { id: 'media', scope: 'media' } })
			);
		vi.stubGlobal('fetch', fetch);
		await createAPIToken({
			label: 'Phone',
			password: 'test-password',
			totp_code: '123456',
			expires_in_days: 30
		});
		const [path, init] = fetch.mock.calls[0];
		expect(path).toBe('/api/v1/auth/tokens');
		expect(init?.method).toBe('POST');
		expect(init?.cache).toBe('no-store');
		expect(init?.headers).not.toHaveProperty('Authorization');
		expect(JSON.parse(typeof init?.body === 'string' ? init.body : '')).toEqual({
			label: 'Phone',
			password: 'test-password',
			totp_code: '123456',
			expires_in_days: 30,
			scope: 'media'
		});
	});

	it('keeps credential enumeration and revoke separate from one-time issuance', async () => {
		const credential = {
			id: 'a/b',
			username: 'music_test',
			label: 'Car',
			created_at: '2026-12-22T00:00:00Z'
		};
		const fetch = vi
			.fn<typeof globalThis.fetch>()
			.mockResolvedValueOnce(Response.json({ credentials: [credential] }))
			.mockResolvedValueOnce(Response.json({ credential, password: 'generated-fixture' }))
			.mockResolvedValueOnce(Response.json({ deleted: true }));
		vi.stubGlobal('fetch', fetch);
		expect(await getSubsonicCredentials()).toEqual({ credentials: [credential] });
		expect(await createSubsonicCredential({ label: 'Car', password: 'test-password' })).toEqual({
			credential,
			password: 'generated-fixture'
		});
		await deleteSubsonicCredential(credential.id);
		expect(fetch.mock.calls.map(([path, init]) => [path, init?.method])).toEqual([
			['/api/v1/auth/subsonic-credentials', 'GET'],
			['/api/v1/auth/subsonic-credentials', 'POST'],
			['/api/v1/auth/subsonic-credentials/a%2Fb', 'DELETE']
		]);
	});
});
