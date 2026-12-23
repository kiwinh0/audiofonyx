import { afterEach, describe, expect, it } from 'vitest';
import { ApiError } from './api/client.js';
import { setLanguage, tr } from './i18n.svelte.js';
import { passkeyProblem } from './passkeys.js';

describe('passkey UI language', () => {
	afterEach(() => setLanguage('en'));
	it('formats the passkey error using the selected language, not server prose', async () => {
		const err = new ApiError(401, 'passkey_invalid', 'raw server message');
		expect(passkeyProblem(err)).toBe('Couldn’t verify the passkey.');
		await setLanguage('es');
		expect(passkeyProblem(err)).toBe('No se pudo verificar la clave de acceso.');
	});
	it('localizes a browser cancellation and avoids exposing unknown error text', () => {
		expect(passkeyProblem(new DOMException('raw browser message', 'NotAllowedError'))).toContain(
			'browser'
		);
		expect(passkeyProblem(new Error('raw runtime message'))).toBe(
			'Couldn’t complete the operation.'
		);
	});
	it('preserves a user-defined name while translating action labels', async () => {
		expect(tr('passkeys.removeNamed', { label: 'Llave Azul' })).toBe('Remove Llave Azul');
		await setLanguage('es');
		expect(tr('passkeys.removeNamed', { label: 'Llave Azul' })).toBe('Eliminar Llave Azul');
	});
});
