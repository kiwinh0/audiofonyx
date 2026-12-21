import type { AuthStatus, LibraryStats } from './api/client.js';
import { showHomeFirstLibraryGuide } from './home-onboarding.js';
import type { MessageKey } from './messages.js';

type Anchor = 'admin' | 'library' | 'downloads' | 'collection' | 'profile';
export type HomeTourKind = 'admin' | 'listener';
export type HomeTourStep = {
	anchor: Anchor;
	title: MessageKey;
	detail: MessageKey;
	action: MessageKey;
	target: 'folders' | 'library' | 'songs' | 'downloads' | 'collection' | 'profile';
};

const adminSteps: readonly HomeTourStep[] = [
	{
		anchor: 'admin',
		title: 'home.firstFolder',
		detail: 'home.tourFoldersHelp',
		action: 'home.firstOpenFolders',
		target: 'folders'
	},
	{
		anchor: 'library',
		title: 'home.firstScan',
		detail: 'home.firstScanHelp',
		action: 'home.firstOpenLibrary',
		target: 'library'
	},
	{
		anchor: 'library',
		title: 'home.firstSong',
		detail: 'home.firstSongHelp',
		action: 'home.tourOpenSongs',
		target: 'songs'
	},
	{
		anchor: 'downloads',
		title: 'home.tourDownloads',
		detail: 'home.tourDownloadsHelp',
		action: 'home.tourOpenDownloads',
		target: 'downloads'
	}
];

const listenerSteps: readonly HomeTourStep[] = [
	{
		anchor: 'library',
		title: 'home.tourListen',
		detail: 'home.tourListenHelp',
		action: 'home.tourOpenSongs',
		target: 'songs'
	},
	{
		anchor: 'collection',
		title: 'home.tourCollection',
		detail: 'home.tourCollectionHelp',
		action: 'home.tourOpenCollection',
		target: 'collection'
	},
	{
		anchor: 'profile',
		title: 'home.tourProfile',
		detail: 'home.tourProfileHelp',
		action: 'home.tourOpenProfile',
		target: 'profile'
	}
];

export function homeTourKind(auth: AuthStatus | null): HomeTourKind | null {
	if (auth?.setup_required !== false || auth.authenticated !== true || !auth.user) return null;
	return auth.user.role === 'admin' || auth.user.role === 'listener' ? auth.user.role : null;
}

export function homeTourAutoStart(
	kind: HomeTourKind,
	auth: AuthStatus | null,
	stats: LibraryStats | null
): boolean | null {
	if (kind === 'listener') return true;
	return stats === null ? null : showHomeFirstLibraryGuide(auth, stats);
}

export function homeTourSteps(kind: HomeTourKind): readonly HomeTourStep[] {
	return kind === 'admin' ? adminSteps : listenerSteps;
}

export function homeTourKey(accountId: string, kind: HomeTourKind): string {
	return 'audiofonyx.first-tour.v1:' + kind + ':' + encodeURIComponent(accountId);
}

type SeenStorage = Pick<Storage, 'getItem' | 'setItem'>;

// A numeric result is a step to open, null means only replay is available,
// and undefined waits for the server to confirm the initial library status.
export function homeTourOpening(
	storage: SeenStorage | null,
	key: string,
	autoStart: boolean | null,
	stepCount: number,
	progress?: { kind: HomeTourKind; trackCount: number | null | undefined }
): number | null | undefined {
	if (!storage) return null;
	try {
		const saved = storage.getItem(key);
		if (saved === 'seen') return null;
		const resumed = /^resume:(\d+)$/.exec(saved ?? '');
		if (resumed) {
			let step = Number(resumed[1]);
			// A scan completed while away makes the next useful step playback.
			// Unknown (null) is not completion; undefined is still loading.
			if (progress?.kind === 'admin' && step === 1) {
				if (progress.trackCount === undefined) return undefined;
				if (progress.trackCount !== null && progress.trackCount > 0) step = 2;
			}
			storage.setItem(key, 'seen');
			return step < stepCount ? step : null;
		}
		if (autoStart === null) return undefined;
		storage.setItem(key, 'seen');
		return autoStart && stepCount > 0 ? 0 : null;
	} catch {
		// If storage is unavailable, the guide still works through replay.
		return null;
	}
}

export function rememberHomeTour(
	storage: SeenStorage | null,
	key: string,
	nextStep: number | null
): void {
	try {
		storage?.setItem(key, nextStep === null ? 'seen' : 'resume:' + nextStep);
	} catch {
		/* optional browser state */
	}
}

export type TourRect = {
	left: number;
	top: number;
	right: number;
	bottom: number;
	width: number;
	height: number;
};

export function placeHomePopover(
	anchor: TourRect | null,
	width: number,
	height: number,
	panelWidth: number,
	panelHeight: number
) {
	const margin = 14;
	const below = !anchor || width < 720;
	const clamp = (n: number, upper: number) =>
		Math.min(Math.max(margin, n), Math.max(margin, upper - margin));
	if (below) return { left: Math.max(margin, (width - panelWidth) / 2), top: null };
	const sideTop = clamp(anchor.top + Math.min(0, anchor.height / 2 - 22), height - panelHeight);
	const rightOfAnchor = anchor.right + 12;
	const leftOfAnchor = anchor.left - panelWidth - 12;
	if (rightOfAnchor + panelWidth <= width - margin) {
		return { left: rightOfAnchor, top: sideTop };
	}
	if (leftOfAnchor >= margin) return { left: leftOfAnchor, top: sideTop };
	const spaceBelow = height - anchor.bottom;
	const top =
		spaceBelow >= panelHeight + margin + 12 ? anchor.bottom + 12 : anchor.top - panelHeight - 12;
	return {
		left: clamp(anchor.right - panelWidth, width - panelWidth),
		top: clamp(top, height - panelHeight)
	};
}

// Place the tip only where it can point straight at the actual anchor.
export function homePopoverTip(
	anchor: TourRect | null,
	panel: { left: number; top: number | null },
	width: number,
	height: number
) {
	if (!anchor || panel.top === null) return null;
	const { left, top } = panel;
	const inset = 19;
	const right = left + width,
		bottom = top + height;
	const y = (anchor.top + anchor.bottom) / 2,
		x = (anchor.left + anchor.right) / 2;
	const vertical = y >= top + inset && y <= bottom - inset;
	const horizontal = x >= left + inset && x <= right - inset;
	if (vertical && left >= anchor.right + 8) return { side: 'left', x: left, y };
	if (vertical && right <= anchor.left - 8) return { side: 'right', x: right, y };
	if (horizontal && top >= anchor.bottom + 8) return { side: 'top', x, y: top };
	if (horizontal && bottom <= anchor.top - 8) return { side: 'bottom', x, y: bottom };
	return null;
}

// Keep the first playable row available while still pointing to the view tab.
export function placeSongsPopover(
	anchor: TourRect | null,
	row: TourRect,
	width: number,
	height: number,
	panelWidth: number,
	panelHeight: number
) {
	const margin = 14,
		gap = 12;
	const floor = height - (width < 720 ? 84 : margin);
	const maxLeft = Math.max(margin, width - panelWidth - margin);
	const clampLeft = (x: number) => Math.min(maxLeft, Math.max(margin, x));
	const aligned = clampLeft(
		anchor ? (anchor.left + anchor.right - panelWidth) / 2 : (width - panelWidth) / 2
	);
	const blocked = anchor
		? {
				left: Math.min(row.left, anchor.left),
				right: Math.max(row.right, anchor.right),
				top: Math.min(row.top, anchor.top),
				bottom: Math.max(row.bottom, anchor.bottom)
			}
		: row;
	const candidates: { left: number; top: number; maxHeight: number }[] = [];
	const add = (left: number, top: number, limit: number) => {
		if (limit < 1 || top < margin || left < margin || left > maxLeft) return;
		candidates.push({ left, top, maxHeight: Math.floor(limit) });
	};
	const aboveLimit = Math.min(floor, blocked.top - gap);
	const belowTop = Math.max(margin, blocked.bottom + gap);
	const sideHeight = floor - margin;
	const sideTop = anchor
		? Math.min(floor - panelHeight, Math.max(margin, (anchor.top + anchor.bottom) / 2 - 22))
		: margin;
	add(blocked.left - gap - panelWidth, Math.max(margin, sideTop), sideHeight);
	add(blocked.right + gap, Math.max(margin, sideTop), sideHeight);
	add(aligned, Math.max(margin, aboveLimit - panelHeight), aboveLimit - margin);
	add(aligned, belowTop, floor - belowTop);
	const fit = (p: (typeof candidates)[number]) => p.maxHeight >= panelHeight;
	const pointed = (p: (typeof candidates)[number]) =>
		!!homePopoverTip(anchor, p, panelWidth, Math.min(panelHeight, p.maxHeight));
	const closest = (p: (typeof candidates)[number]) =>
		Math.abs(p.top - (anchor?.top ?? row.top)) + Math.abs(p.left - aligned) * 0.35;
	const usable = candidates
		.filter((p) => p.top + Math.min(panelHeight, p.maxHeight) <= floor)
		.sort(
			(a, b) =>
				Number(fit(b)) - Number(fit(a)) ||
				Number(pointed(b)) - Number(pointed(a)) ||
				(fit(a) ? closest(a) - closest(b) : b.maxHeight - a.maxHeight)
		);
	return usable[0] ?? { left: aligned, top: null };
}
