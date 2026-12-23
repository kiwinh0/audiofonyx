import { setLanguage } from './i18n.svelte.js';
import { afterEach, describe, expect, it } from 'vitest';
import {
	musicRequestTitle,
	notificationAction,
	notificationExplanation,
	notificationLabel
} from './notifications.js';

afterEach(() => setLanguage('en'));

describe('notification presentation', () => {
	it('switches notification status and action copy between English and Spanish', async () => {
		await setLanguage('en');
		expect(notificationLabel('request_approved')).toBe('Request approved');
		expect(notificationAction('/downloads', false)?.label).toBe('View my requests');
		await setLanguage('es');
		expect(notificationLabel('request_approved')).toBe('Petición aprobada');
	});
	it('disambiguates URL-only requests using only their opaque ID', () => {
		const first = musicRequestTitle(' ', 'wt_abcdef1212345678');
		expect(first).toContain('#ABCDEF1212345678');
		expect(musicRequestTitle('', 'wt_abcdef1212345679')).not.toBe(first);
		expect(musicRequestTitle(' Aurora ', 'wt_abcdef1212345678')).toBe('Aurora');
		expect(musicRequestTitle('', 'https://private.example/path')).not.toContain('private.example');
	});

	it('does not present an approval as available music', async () => {
		await setLanguage('es');
		expect(notificationLabel('request_approved')).toBe('Petición aprobada');
		expect(notificationExplanation('request_approved')).toContain('se puso en cola');
		expect(notificationLabel('request_available', '/library/albums/al_123')).toBe(
			'Ya está en la biblioteca'
		);
		expect(notificationLabel('request_available')).toBe('Música incorporada');
	});

	it('offers only known internal destinations, scoped to the viewer', async () => {
		await setLanguage('es');
		expect(notificationAction('/wishlist', false)).toBeUndefined();
		expect(notificationAction('/wishlist', true)?.href).toBe('/wishlist');
		expect(notificationAction('/downloads', false)?.label).toBe('Ver mis peticiones');
		expect(notificationAction('/library/albums/al_123', false)?.href).toBe(
			'/library/albums/al_123'
		);
		for (const url of [
			'//example.com',
			'/library/albums/../',
			'/library/albums/al_123?next=1',
			'/settings'
		]) {
			expect(notificationAction(url, true)).toBeUndefined();
		}
	});
});
