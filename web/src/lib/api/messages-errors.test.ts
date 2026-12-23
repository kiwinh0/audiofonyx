import { readdirSync, readFileSync } from 'node:fs';
import { beforeAll, describe, expect, it } from 'vitest';
import { isMessageKey, loadLanguage } from '#lib/i18n.svelte.js';
import { localizeApiError } from './messages-errors.js';

beforeAll(() => loadLanguage('es'));

describe('localized API errors', () => {
	it('uses stable policy codes for both languages while preserving the action', () => {
		expect(localizeApiError('en', 401, 'unauthenticated', 'inicia sesión para continuar')).toBe(
			'Sign in to continue.'
		);
		expect(
			localizeApiError('es', 403, 'forbidden', 'solo un administrador puede revisar peticiones')
		).toBe('Tu cuenta no tiene permiso para esta acción.');
		expect(localizeApiError('en', 429, 'rate_limited')).toBe('Too many attempts. Try again later.');
		expect(localizeApiError('en', 503, 'http_error')).toBe(
			'The server is temporarily unavailable.'
		);
	});

	it('preserves specificity for known validation and password errors', () => {
		expect(localizeApiError('en', 400, 'invalid_input', 'feed_url is required')).toBe(
			'Enter the podcast feed URL.'
		);
		expect(
			localizeApiError('es', 400, 'invalid_credentials', 'username and password are required')
		).toBe('Introduce un nombre de usuario y una contraseña.');
		expect(localizeApiError('en', 401, 'invalid_credentials', 'contraseña incorrecta')).toBe(
			'Incorrect password.'
		);
		expect(localizeApiError('en', 400, 'wrong_password', 'la contraseña actual no coincide')).toBe(
			'The current password is incorrect.'
		);
	});

	it('localizes device reauthentication and availability errors', () => {
		expect(
			localizeApiError('en', 401, 'invalid_credentials', 'contraseña o código incorrectos')
		).toBe('Incorrect password or authenticator code.');
		expect(localizeApiError('en', 401, 'totp_required')).toBe('Enter your authenticator code.');
		expect(localizeApiError('en', 409, 'device_limit')).toBe(
			'Revoke an existing device credential before creating another.'
		);
		expect(localizeApiError('es', 503, 'subsonic_unavailable')).toBe(
			'Las credenciales de OpenSubsonic no están disponibles en este servidor.'
		);
	});

	it('has a text for every code the server sends', () => {
		// Refined by message, provider detail, or translated by the passkeys panel.
		const elsewhere =
			/^(invalid_input|invalid_credentials|invalid_directories|feed_error|.*passkey.*)$/;
		const folder = new URL('../../../../internal/httpapi/', import.meta.url);
		const codes = new Set<string>();
		for (const name of readdirSync(folder)) {
			if (!name.endsWith('.go') || name.endsWith('_test.go')) continue;
			const source = readFileSync(new URL(name, folder), 'utf8');
			for (const match of source.matchAll(/writeError\(w,[^,"]+,\s*"(\w+)"/g)) codes.add(match[1]);
		}
		expect(codes.size).toBeGreaterThan(80);
		const missing = [...codes].filter(
			(code) => !elsewhere.test(code) && !isMessageKey(`apiError.${code}`)
		);
		expect(missing).toEqual([]);
	});

	it('translates the reasons a library folder is rejected', () => {
		expect(
			localizeApiError(
				'en',
				400,
				'invalid_directories',
				'La ruta corresponde a un archivo. Selecciona una carpeta del servidor.'
			)
		).toBe('That path is a file. Choose a folder on the server.');
	});

	it('preserves unrecognized originals and never mistakes inherited keys for codes', () => {
		for (const code of ['invalid_input', 'feed_error', '__proto__', 'constructor']) {
			expect(localizeApiError('en', 400, code, 'No se reconoció “Héroes del Silencio”.')).toBe(
				'No se reconoció “Héroes del Silencio”.'
			);
		}
		expect(localizeApiError('es', 502, 'http_error')).toBe('La petición falló (HTTP 502).');
	});
});
