import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError, getHealth } from './client';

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
