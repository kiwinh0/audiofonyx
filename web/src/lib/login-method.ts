export type LoginMethod = 'password' | 'passkey';

// The active method also handles implicit submissions from the verification-code field.
export function submitLoginForm(
	method: LoginMethod,
	password: () => Promise<void>,
	passkey: () => Promise<void>
): Promise<void> {
	return method === 'passkey' ? passkey() : password();
}
