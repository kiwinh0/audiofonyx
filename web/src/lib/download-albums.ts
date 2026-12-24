import type { Wanted, WantedDetail } from '#lib/api/client.js';
import { isWantedTerminal } from '#lib/acquisition-ui.js';

/** Songs of one album that were asked for, in the order they were asked for. */
export interface DownloadAlbum {
	key: string;
	/** Empty for the songs that were asked for without an album. */
	title: string;
	artist: string;
	items: Wanted[];
	ready: number;
	/** Songs that ended without a file: failed or cancelled. */
	missing: number;
	/** Songs that are waiting or on their way. */
	active: number;
	/** 0 while the length of any of them is unknown. */
	durationMs: number;
	year: string;
	/** Of the files that are already in the library. */
	sizeBytes: number;
	updatedAt: number;
}

export type SegmentTone = 'ready' | 'running' | 'queued' | 'missing';
export interface Segment {
	key: string;
	tone: SegmentTone;
	/** How many songs it stands for. */
	songs: number;
	/** 0 to 100, how much of it is filled. */
	filled: number;
}

/** Whose record the song was asked for from. */
const recordArtist = (item: Wanted) => item.album_artist || item.artist;

// The songs of an album are asked for one by one, and a guest can change the
// artist of some of them. What is asked for together stays together.
const sameRequestMs = 10 * 60 * 1000;
/** More songs than this and each one would be too thin to see. */
const maxSegments = 40;

const time = (value: string) => new Date(value).getTime() || 0;
const plain = (value: string | undefined) => (value ?? '').trim().toLowerCase();
const byRequest = (a: Wanted, b: Wanted) =>
	time(a.created_at) - time(b.created_at) || (a.id < b.id ? -1 : 1);

function mostCommon(values: string[]): string {
	const counts = new Map<string, number>();
	for (const value of values) counts.set(value, (counts.get(value) ?? 0) + 1);
	return [...counts].reduce((best, entry) => (entry[1] > best[1] ? entry : best), ['', 0])[0];
}

function summarize(items: Wanted[]): DownloadAlbum {
	const ready = items.filter(({ state }) => state === 'ready').length;
	const active = items.filter((item) => !isWantedTerminal(item)).length;
	const title = (items[0].album ?? '').trim();
	return {
		key: title ? items[0].id : 'loose',
		title,
		artist: title ? mostCommon(items.map(recordArtist)) : '',
		items,
		ready,
		active,
		missing: items.length - ready - active,
		durationMs: items.every(({ duration_ms }) => duration_ms > 0)
			? items.reduce((total, { duration_ms }) => total + duration_ms, 0)
			: 0,
		year: title ? (items.find(({ year }) => year)?.year ?? '').slice(0, 4) : '',
		sizeBytes: items.reduce((total, { size_bytes }) => total + (size_bytes ?? 0), 0),
		updatedAt: Math.max(...items.map(({ updated_at }) => time(updated_at)))
	};
}

/** Albums with something left to do come first, in the order of the queue; then the newest. */
export function groupDownloads(wanted: Wanted[]): DownloadAlbum[] {
	const loose: Wanted[] = [];
	const named = new Map<string, Wanted[][]>();
	for (const item of [...wanted].sort(byRequest)) {
		const album = plain(item.album);
		if (!album) {
			loose.push(item);
			continue;
		}
		const groups = named.get(album) ?? [];
		named.set(album, groups);
		const group = groups.find(
			(items) =>
				items.some((other) => plain(recordArtist(other)) === plain(recordArtist(item))) ||
				time(item.created_at) - time(items[items.length - 1].created_at) <= sameRequestMs
		);
		if (group) group.push(item);
		else groups.push([item]);
	}
	const firstActive = ({ items }: DownloadAlbum) =>
		time(items.find((item) => !isWantedTerminal(item))?.created_at ?? '');
	return [...[...named.values()].flat(), ...(loose.length > 0 ? [loose] : [])]
		.map(summarize)
		.sort((a, b) => {
			if (a.active > 0 !== b.active > 0) return a.active > 0 ? -1 : 1;
			return a.active > 0 ? firstActive(a) - firstActive(b) : b.updatedAt - a.updatedAt;
		});
}

/** The album with only the songs that are waiting or on their way. */
export function unfinishedAlbum(album: DownloadAlbum): DownloadAlbum | undefined {
	const items = album.items.filter((item) => !isWantedTerminal(item));
	return items.length > 0 ? { ...summarize(items), key: album.key } : undefined;
}

/** The song being worked on, or the next one while the server is between two. */
export function currentDownload(wanted: Wanted[]): Wanted | undefined {
	const pending = wanted.filter((item) => !isWantedTerminal(item));
	const running = pending.find(({ state }) => state !== 'queued');
	if (running) return running;
	return pending.sort(
		(a, b) => (a.next_attempt_at ?? 0) - (b.next_attempt_at ?? 0) || byRequest(a, b)
	)[0];
}

/** The steps of a download as the page shows them. */
export const downloadSteps = ['search', 'transfer', 'tag', 'save'] as const;

/** The step under way: -1 while it waits, and past the last one when it is over. */
export function downloadStep({
	state,
	import_pending
}: Pick<Wanted, 'state' | 'import_pending'>): number {
	if (state === 'ready') return downloadSteps.length;
	if (state === 'failed' || state === 'cancelled') return -1;
	if (state === 'importing' || import_pending) return 3;
	if (state === 'verifying' || state === 'tagging') return 2;
	if (state === 'downloading') return 1;
	return state === 'queued' ? -1 : 0;
}

/** 0 to 100, how much of the file has arrived. */
export function downloadFilled(item: Pick<Wanted, 'state' | 'import_pending' | 'progress'>) {
	const step = downloadStep(item);
	if (step !== 1) return step > 1 ? 100 : 0;
	return Number.isFinite(item.progress) ? Math.max(0, Math.min(100, item.progress * 100)) : 0;
}

function tone(item: Wanted): SegmentTone {
	if (item.state === 'ready') return 'ready';
	if (isWantedTerminal(item)) return 'missing';
	return downloadStep(item) < 0 ? 'queued' : 'running';
}

/** One piece of the album line for each song, or for each kind of song when there are many. */
export function albumSegments(items: Wanted[]): Segment[] {
	if (items.length <= maxSegments)
		return items.map((item) => ({
			key: item.id,
			tone: tone(item),
			songs: 1,
			filled: downloadFilled(item)
		}));
	return (['ready', 'running', 'missing', 'queued'] as const).flatMap((kind) => {
		const same = items.filter((item) => tone(item) === kind);
		return same.length > 0
			? [{ key: kind, tone: kind, songs: same.length, filled: downloadFilled(same[0]) }]
			: [];
	});
}

const stepOfPhase = new Map([
	['tools', 0],
	['resolve_url', 0],
	['provider_search', 0],
	['download', 1],
	['probe', 2],
	['tagging', 2],
	['import', 3]
]);

/** How long each step of the last attempt took, for the ones that were measured. */
export function stepDurations(events: WantedDetail['events']): (number | undefined)[] {
	const totals: (number | undefined)[] = downloadSteps.map(() => undefined);
	const last = Math.max(0, ...events.map(({ timing }) => timing?.attempt ?? 0));
	for (const { timing } of events) {
		const step = timing && timing.attempt === last ? stepOfPhase.get(timing.phase) : undefined;
		if (timing && step !== undefined) totals[step] = (totals[step] ?? 0) + timing.duration_ms;
	}
	return totals;
}

/** The score of the chosen result; a link given by hand was not compared with anything. */
export function matchScore(candidates: WantedDetail['candidates']): number | undefined {
	const chosen = candidates.find(({ accepted }) => accepted);
	return chosen && !chosen.reasons.includes('direct_url') ? chosen.score : undefined;
}
