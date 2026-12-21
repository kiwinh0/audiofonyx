import { describe, expect, it } from 'vitest';
import { homeOnboarding } from './home-onboarding.js';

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
