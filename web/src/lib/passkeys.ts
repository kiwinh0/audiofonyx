import { ApiError, type AuthUser } from '#lib/api/client.js';
import { tr } from '#lib/i18n.svelte.js';
import type { MessageKey } from '#lib/i18n.svelte.js';

const endpoint = '/api/v1/auth/passkeys';

export interface PasskeyEntry {
	id: string;
	label: string;
	created_at: string;
	last_used_at?: string;
}

export function passkeysAvailable(origin: string | undefined): boolean {
	return Boolean(
		origin &&
		typeof window !== 'undefined' &&
		window.isSecureContext &&
		location.origin === origin &&
		typeof PublicKeyCredential !== 'undefined' &&
		typeof PublicKeyCredential.parseCreationOptionsFromJSON === 'function' &&
		typeof PublicKeyCredential.parseRequestOptionsFromJSON === 'function' &&
		typeof PublicKeyCredential.prototype.toJSON === 'function'
	);
}

async function request<T>(suffix: string, body?: unknown): Promise<T> {
	const result = await fetch(endpoint + suffix, {
		credentials: 'same-origin',
		cache: 'no-store',
		...(body === undefined
			? {}
			: {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify(body)
				})
	});
	if (!result.ok) {
		const payload: unknown = await result.json().catch(() => undefined);
		const error =
			payload && typeof payload === 'object' && 'error' in payload ? payload.error : undefined;
		const code =
			error && typeof error === 'object' && 'code' in error && typeof error.code === 'string'
				? error.code
				: 'http_error';
		throw new ApiError(result.status, code, tr('passkeys.error.generic'));
	}
	if (result.status === 201 || result.status === 204) return undefined as T;
	return result.json() as Promise<T>;
}
export function listPasskeys(): Promise<PasskeyEntry[]> {
	return request('');
}

export async function registerPasskey(
	label: string,
	password: string,
	totpCode: string
): Promise<void> {
	const options = await request<{ publicKey: PublicKeyCredentialCreationOptionsJSON }>(
		'/register/begin',
		{ label, password, totp_code: totpCode }
	);
	const credential = await navigator.credentials.create({
		publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(options.publicKey)
	});
	if (!(credential instanceof PublicKeyCredential))
		throw new ApiError(0, 'passkey_not_saved', tr('passkeys.error.notSaved'));
	await request('/register/finish', credential.toJSON());
}

export async function loginWithPasskey(totpCode?: string): Promise<{ user: AuthUser }> {
	const options = await request<{ publicKey: PublicKeyCredentialRequestOptionsJSON }>(
		'/login/begin',
		{}
	);
	const credential = await navigator.credentials.get({
		publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options.publicKey)
	});
	if (!(credential instanceof PublicKeyCredential))
		throw new ApiError(0, 'passkey_not_selected', tr('passkeys.error.notSelected'));
	return request('/login/finish', { credential: credential.toJSON(), totp_code: totpCode });
}

export function removePasskey(id: string, password: string, totpCode: string): Promise<void> {
	return request('/' + encodeURIComponent(id) + '/remove', { password, totp_code: totpCode });
}

const passkeyErrors = new Map<string, MessageKey>([
	['invalid_json', 'passkeys.error.request'],
	['passkey_try_later', 'passkeys.error.wait'],
	['passkey_expired', 'passkeys.error.expired'],
	['passkey_origin', 'passkeys.error.origin'],
	['unauthenticated', 'passkeys.error.signIn'],
	['rate_limited', 'passkeys.error.throttle'],
	['totp_required', 'auth.enterCode'],
	['invalid_credentials', 'passkeys.error.invalidCredentials'],
	['invalid_passkey_label', 'passkeys.error.name'],
	['passkey_registration', 'passkeys.error.save'],
	['passkey_limit', 'passkeys.error.limit'],
	['passkey_not_found', 'passkeys.error.notFound'],
	['passkey_invalid', 'passkeys.error.verify'],
	['passkey_not_saved', 'passkeys.error.notSaved'],
	['passkey_not_selected', 'passkeys.error.notSelected']
]);

export function passkeyProblem(cause: unknown): string {
	if (cause instanceof DOMException && cause.name === 'NotAllowedError') {
		return tr('passkeys.error.browser');
	}
	if (cause instanceof ApiError) {
		return tr(passkeyErrors.get(cause.code) ?? 'passkeys.error.generic');
	}
	return tr('passkeys.error.generic');
}
