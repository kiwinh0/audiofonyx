import { describe, expect, it } from 'vitest';
import type { AuthStatus } from './api/client.js';
import {
	homeGuideNextAction,
	homeOnboarding,
	showHomeFirstLibraryGuide
} from './home-onboarding.js';

describe('homeOnboarding', () => {
	it('shows setup and library actions only for confirmed first-run states', () => {
		expect(
			homeOnboarding(
				{ setup_required: true, authenticated: false },
				{ tracks: 0, albums: 0, artists: 0 }
			)
		).toEqual({ needsAdmin: true, emptyLibrary: true });
	});

	it('keeps the existing library action after setup or after import', () => {
		const configured = { setup_required: false, authenticated: true };
		expect(homeOnboarding(configured, { tracks: 0, albums: 0, artists: 0 })).toEqual({
			needsAdmin: false,
			emptyLibrary: true
		});
		expect(homeOnboarding(configured, { tracks: 1, albums: 1, artists: 1 })).toEqual({
			needsAdmin: false,
			emptyLibrary: false
		});
	});

	it('does not equate loading or failed endpoints with an empty library or missing administrator', () => {
		expect(homeOnboarding(null, null)).toEqual({ needsAdmin: false, emptyLibrary: false });
		expect(homeOnboarding({ setup_required: true, authenticated: false }, null)).toEqual({
			needsAdmin: true,
			emptyLibrary: false
		});
		expect(homeOnboarding(null, { tracks: 0, albums: 0, artists: 0 })).toEqual({
			needsAdmin: false,
			emptyLibrary: true
		});
	});
});

describe('first music guide', () => {
	const empty = { tracks: 0, albums: 0, artists: 0 };
	const admin: AuthStatus = {
		setup_required: false,
		authenticated: true,
		user: {
			id: 'qa-admin',
			username: 'admin',
			role: 'admin',
			totp_enabled: false,
			created_at: ''
		}
	};

	it('requires an authenticated administrator and a measured library of zero tracks', () => {
		expect(showHomeFirstLibraryGuide(admin, empty)).toBe(true);
		expect(showHomeFirstLibraryGuide(admin, null)).toBe(false);
		expect(showHomeFirstLibraryGuide(admin, { ...empty, tracks: 1 })).toBe(false);
		expect(showHomeFirstLibraryGuide({ ...admin, authenticated: false }, empty)).toBe(false);
		expect(showHomeFirstLibraryGuide({ ...admin, setup_required: true }, empty)).toBe(false);
		expect(
			showHomeFirstLibraryGuide({ ...admin, user: { ...admin.user!, role: 'listener' } }, empty)
		).toBe(false);
		expect(showHomeFirstLibraryGuide(null, empty)).toBe(false);
	});

	it('offers scanning only when a manually configured music folder is known', () => {
		expect(homeGuideNextAction(null)).toBe('folders');
		expect(homeGuideNextAction({ directories: [] })).toBe('folders');
		expect(
			homeGuideNextAction({
				directories: [
					{ path: '/example/automatic', kind: 'music', automatic: true },
					{ path: '/example/podcasts', kind: 'podcasts' }
				]
			})
		).toBe('folders');
		expect(homeGuideNextAction({ directories: [{ path: '/example/music', kind: 'music' }] })).toBe(
			'scan'
		);
	});
});
