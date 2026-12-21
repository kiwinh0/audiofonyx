import { describe, expect, it } from 'vitest';
import type { AuthStatus } from './api/client.js';
import {
	homeTourAutoStart,
	homePopoverTip,
	homeTourKey,
	homeTourKind,
	homeTourOpening,
	homeTourSteps,
	placeHomePopover,
	placeSongsPopover,
	rememberHomeTour
} from './home-tour.js';
import { translate } from './i18n.svelte.js';

describe('first arrival tours', () => {
	const user = {
		id: 'qa-admin',
		username: 'admin',
		role: 'admin' as const,
		totp_enabled: false,
		created_at: ''
	};
	const admin: AuthStatus = { setup_required: false, authenticated: true, user };
	const listener: AuthStatus = { ...admin, user: { ...user, id: 'qa-listener', role: 'listener' } };
	const empty = { tracks: 0, albums: 0, artists: 0 };
	const populated = { tracks: 4, albums: 1, artists: 1 };

	it('keeps the correct role’s manual launcher, with different eligibility for automatic startup', () => {
		expect(homeTourKind(admin)).toBe('admin');
		expect(homeTourKind(listener)).toBe('listener');
		expect(homeTourKind({ ...listener, authenticated: false })).toBeNull();
		expect(homeTourAutoStart('admin', admin, empty)).toBe(true);
		expect(homeTourAutoStart('admin', admin, populated)).toBe(false);
		expect(homeTourAutoStart('admin', admin, null)).toBeNull();
		expect(homeTourAutoStart('listener', listener, populated)).toBe(true);
		expect(homeTourSteps('listener').map((s) => s.target)).toEqual([
			'songs',
			'collection',
			'profile'
		]);
		expect(homeTourSteps('admin').map((s) => s.target)).toEqual([
			'folders',
			'library',
			'songs',
			'downloads'
		]);
		for (const kind of ['admin', 'listener'] as const) {
			for (const step of homeTourSteps(kind)) {
				for (const key of [step.title, step.detail, step.action])
					expect(translate('es', key)).not.toBe(translate('en', key));
			}
		}
	});

	it('auto-opens once per account/role in its browser (replay needs no storage)', () => {
		const values = new Map<string, string>();
		const storage = {
			getItem: (k: string) => values.get(k) ?? null,
			setItem: (k: string, v: string) => {
				values.set(k, v);
			}
		};
		const a = homeTourKey(user.id, 'admin'),
			b = homeTourKey(listener.user!.id, 'listener');
		expect(homeTourOpening(storage, a, null, 4)).toBeUndefined();
		expect(homeTourOpening(storage, a, true, 4)).toBe(0);
		expect(homeTourOpening(storage, a, true, 4)).toBeNull();
		expect(homeTourOpening(storage, b, true, 3)).toBe(0);
		expect(homeTourOpening(storage, b, true, 3)).toBeNull();
		expect(homeTourOpening(null, b, true, 3)).toBeNull();
		const populatedAdmin = homeTourKey('another-admin', 'admin');
		expect(homeTourOpening(storage, populatedAdmin, false, 4)).toBeNull();
		expect(homeTourOpening(storage, populatedAdmin, true, 4)).toBeNull();
	});

	it('resumes once after a route action, even after the library becomes populated', () => {
		const values = new Map<string, string>();
		const storage = {
			getItem: (k: string) => values.get(k) ?? null,
			setItem: (k: string, v: string) => {
				values.set(k, v);
			}
		};
		const a = homeTourKey(user.id, 'admin'),
			b = homeTourKey(listener.user!.id, 'listener');
		expect(homeTourOpening(storage, a, true, 4)).toBe(0);
		rememberHomeTour(storage, a, 1);
		expect(homeTourOpening(storage, a, null, 4)).toBe(1);
		rememberHomeTour(storage, a, 2);
		expect(homeTourOpening(storage, a, false, 4)).toBe(2);
		rememberHomeTour(storage, a, 3);
		expect(homeTourOpening(storage, a, false, 4)).toBe(3);
		rememberHomeTour(storage, a, null);
		expect(homeTourOpening(storage, a, false, 4)).toBeNull();
		expect(homeTourOpening(storage, b, true, 3)).toBe(0);
	});
	it('advances only an administrator resuming the scan step with confirmed tracks', () => {
		const values = new Map<string, string>();
		const storage = {
			getItem: (k: string) => values.get(k) ?? null,
			setItem: (k: string, v: string) => {
				values.set(k, v);
			}
		};
		const adminKey = homeTourKey('a', 'admin'),
			listenerKey = homeTourKey('l', 'listener');
		rememberHomeTour(storage, adminKey, 1);
		expect(
			homeTourOpening(storage, adminKey, null, 4, { kind: 'admin', trackCount: undefined })
		).toBeUndefined();
		expect(homeTourOpening(storage, adminKey, false, 4, { kind: 'admin', trackCount: 1 })).toBe(2);
		expect(
			homeTourOpening(storage, adminKey, false, 4, { kind: 'admin', trackCount: 1 })
		).toBeNull();
		for (const trackCount of [0, null]) {
			rememberHomeTour(storage, adminKey, 1);
			expect(
				homeTourOpening(storage, adminKey, trackCount === 0, 4, { kind: 'admin', trackCount })
			).toBe(1);
		}
		rememberHomeTour(storage, listenerKey, 1);
		expect(
			homeTourOpening(storage, listenerKey, true, 3, { kind: 'listener', trackCount: 1 })
		).toBe(1);
	});
	it('keeps tips inside the viewport and provides a non-hover mobile fallback', () => {
		const rail = { left: 15, top: 240, right: 200, bottom: 276, width: 185, height: 36 };
		expect(placeHomePopover(rail, 1140, 785, 350, 230)).toEqual({ left: 212, top: 236 });
		const adminButton = { left: 1060, top: 15, right: 1100, bottom: 55, width: 40, height: 40 };
		expect(placeHomePopover(adminButton, 1140, 785, 350, 230)).toEqual({ left: 698, top: 14 });
		expect(placeHomePopover(rail, 390, 844, 350, 230)).toEqual({ left: 20, top: null });
	});
	it('points toward the real anchor, not a viewport fallback or an overlapping edge', () => {
		const rail = { left: 15, top: 240, right: 200, bottom: 276, width: 185, height: 36 };
		const button = { left: 1060, top: 15, right: 1100, bottom: 55, width: 40, height: 40 };
		expect(homePopoverTip(rail, { left: 212, top: 240 }, 350, 230)).toBeNull(); // close to rounded corner
		expect(homePopoverTip(rail, { left: 212, top: 231 }, 350, 230)).toEqual({
			side: 'left',
			x: 212,
			y: 258
		});
		expect(homePopoverTip(button, { left: 698, top: 15 }, 350, 230)).toEqual({
			side: 'right',
			x: 1048,
			y: 35
		});
		expect(homePopoverTip(rail, { left: 32, top: 288 }, 350, 230)).toEqual({
			side: 'top',
			x: 107.5,
			y: 288
		});
		expect(homePopoverTip(rail, { left: 32, top: 0 }, 350, 228)).toEqual({
			side: 'bottom',
			x: 107.5,
			y: 228
		});
		expect(homePopoverTip(rail, { left: 20, top: null }, 350, 230)).toBeNull();
		expect(homePopoverTip(null, { left: 20, top: 14 }, 350, 230)).toBeNull();
	});

	it('keeps the first playable row including its actions clear, even on a short mobile viewport', () => {
		const tab = { left: 386, top: 131, right: 470, bottom: 165, width: 84, height: 34 };
		const row = { left: 282, top: 190, right: 1246, bottom: 248, width: 964, height: 58 };
		const desktop = placeSongsPopover(tab, row, 1280, 785, 352, 215);
		expect(desktop.top).toBeGreaterThan(row.bottom);
		expect(homePopoverTip(tab, desktop, 352, 215)?.side).toBe('top');
		const smallTab = { left: 168, top: 112, right: 252, bottom: 145, width: 84, height: 33 };
		const smallRow = { left: 20, top: 190, right: 370, bottom: 248, width: 350, height: 58 };
		for (const h of [510, 844]) {
			const mobile = placeSongsPopover(smallTab, smallRow, 390, h, 352, 215);
			expect(mobile.top).toBeGreaterThan(smallRow.bottom);
			expect(
				'maxHeight' in mobile && Math.min(215, mobile.maxHeight) + mobile.top!
			).toBeLessThanOrEqual(h - 84);
		}
	});
});
