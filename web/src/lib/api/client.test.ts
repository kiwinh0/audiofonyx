import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError, getAuthStatus, getHealth, login, setupAdmin } from './client';

afterEach(() => {
	vi.unstubAllGlobals();
});

function jsonResponse(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json' }
	});
}

describe('getHealth', () => {
	it('returns the health payload from the API', async () => {
		const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ status: 'ok' }));
		vi.stubGlobal('fetch', fetchMock);

		await expect(getHealth()).resolves.toEqual({ status: 'ok' });
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/health',
			expect.objectContaining({ headers: { Accept: 'application/json' } })
		);
	});

	it('turns an API error envelope into an ApiError', async () => {
		vi.stubGlobal(
			'fetch',
			vi
				.fn()
				.mockResolvedValue(
					jsonResponse(
						{ error: { code: 'database_unavailable', message: 'database is unavailable' } },
						503
					)
				)
		);

		await expect(getHealth()).rejects.toMatchObject({
			name: 'ApiError',
			status: 503,
			code: 'database_unavailable',
			message: 'The library database is unavailable right now.',
			diagnosticMessage: 'database is unavailable'
		});
	});

	it('falls back to a generic ApiError for non-JSON failures', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn().mockResolvedValue(new Response('upstream exploded', { status: 502 }))
		);

		const failure = await getHealth().catch((error: unknown) => error);
		expect(failure).toBeInstanceOf(ApiError);
		expect(failure).toMatchObject({ status: 502, code: 'http_error' });
	});
});

describe('onboarding and configured sign-in', () => {
	it('includes the protected setup code when the installer provides one', async () => {
		const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ user: { role: 'admin' } }, 201));
		vi.stubGlobal('fetch', fetchMock);
		const code = 'aB_-'.repeat(8);
		await setupAdmin('fixture-admin', 'fixture-password', code);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/auth/setup',
			expect.objectContaining({
				body: JSON.stringify({
					username: 'fixture-admin',
					password: 'fixture-password',
					setup_code: code
				})
			})
		);
	});

	it('sends only administrator fields during first-run setup', async () => {
		const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ user: { role: 'admin' } }, 201));
		vi.stubGlobal('fetch', fetchMock);
		await expect(setupAdmin('fixture-admin', 'fixture-password')).resolves.toMatchObject({
			user: { role: 'admin' }
		});
		expect(fetchMock).toHaveBeenCalledExactlyOnceWith(
			'/api/v1/auth/setup',
			expect.objectContaining({
				method: 'POST',
				body: JSON.stringify({ username: 'fixture-admin', password: 'fixture-password' })
			})
		);
	});

	it('uses the setup flag in an otherwise ordinary status response', async () => {
		const fetchMock = vi.fn().mockResolvedValue(
			jsonResponse({
				setup_required: true,
				authenticated: false
			})
		);
		vi.stubGlobal('fetch', fetchMock);
		await expect(getAuthStatus()).resolves.toMatchObject({
			setup_required: true,
			authenticated: false
		});
	});

	it('keeps the existing configured password and second-factor payload', async () => {
		const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ user: { role: 'admin' } }));
		vi.stubGlobal('fetch', fetchMock);
		await login('fixture-admin', 'fixture-password', '123456');
		expect(fetchMock).toHaveBeenCalledExactlyOnceWith(
			'/api/v1/auth/login',
			expect.objectContaining({
				method: 'POST',
				body: JSON.stringify({
					username: 'fixture-admin',
					password: 'fixture-password',
					totp_code: '123456'
				})
			})
		);
	});
});
