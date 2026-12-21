import { describe, expect, it, vi } from 'vitest';
import { avatarAccept, isAvatarFile, maxAvatarBytes } from './avatar-file';
import { finishSetupAvatar } from './setup-avatar';

describe('optional onboarding photo', () => {
	it('uses the profile picker’s JPEG/PNG and 2 MiB limit', () => {
		expect(avatarAccept).toBe('image/jpeg,image/png');
		expect(isAvatarFile({ type: 'image/png', size: maxAvatarBytes })).toBe(true);
		expect(isAvatarFile({ type: 'image/jpeg', size: 2 })).toBe(true);
		expect(isAvatarFile({ type: 'image/svg+xml', size: 64 })).toBe(false);
		expect(isAvatarFile({ type: 'image/jpeg', size: maxAvatarBytes + 1 })).toBe(false);
	});

	it('creates the session before a single authenticated upload', async () => {
		const events: string[] = [];
		await expect(
			finishSetupAvatar(
				() => {
					events.push('session');
					return Promise.resolve();
				},
				() => {
					events.push('ready');
				},
				() => {
					events.push('upload');
					return Promise.resolve();
				}
			)
		).resolves.toBe('saved');
		expect(events).toEqual(['session', 'ready', 'upload']);
	});

	it('does not upload or finish after a rejected account creation', async () => {
		const ready = vi.fn();
		const upload = vi.fn();
		await expect(
			finishSetupAvatar(() => Promise.reject(new Error('registration failed')), ready, upload)
		).rejects.toThrow('registration failed');
		expect(ready).not.toHaveBeenCalled();
		expect(upload).not.toHaveBeenCalled();
	});

	it('reports optional upload failure separately without submitting setup again', async () => {
		const install = vi.fn().mockResolvedValue(null);
		const ready = vi.fn();
		const upload = vi.fn().mockRejectedValue(new Error('photo unavailable'));
		await expect(finishSetupAvatar(install, ready, upload)).resolves.toBe('unconfirmed');
		expect(install).toHaveBeenCalledTimes(1);
		expect(ready).toHaveBeenCalledTimes(1);
		expect(upload).toHaveBeenCalledTimes(1);
		await expect(finishSetupAvatar(install, ready)).resolves.toBe('none');
		expect(upload).toHaveBeenCalledTimes(1);
	});
});
