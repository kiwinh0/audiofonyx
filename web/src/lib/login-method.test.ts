import { describe, expect, it, vi } from 'vitest';
import { submitLoginForm } from './login-method.js';

describe('verification code form submission', () => {
	it('continues passkey sign-in rather than trying the password form', async () => {
		const password = vi.fn(async () => {});
		const passkey = vi.fn(async () => {});
		await submitLoginForm('passkey', password, passkey);
		expect(passkey).toHaveBeenCalledOnce();
		expect(password).not.toHaveBeenCalled();
	});
	it('keeps the existing method for password sign-in', async () => {
		const password = vi.fn(async () => {});
		const passkey = vi.fn(async () => {});
		await submitLoginForm('password', password, passkey);
		expect(password).toHaveBeenCalledOnce();
		expect(passkey).not.toHaveBeenCalled();
	});
});
