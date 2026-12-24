import { describe, expect, it } from 'vitest';
import type { Wanted, WantedState } from '#lib/api/client.js';
import {
	albumSegments,
	currentDownload,
	downloadStep,
	groupDownloads,
	matchScore,
	stepDurations,
	unfinishedAlbum
} from './download-albums.js';

function song(id: string, minute: number, state: WantedState, extra: Partial<Wanted> = {}): Wanted {
	const at = new Date(Date.UTC(2026, 0, 1, 10, minute)).toISOString();
	return {
		id,
		title: id,
		artist: 'Lía',
		album: 'Costa',
		duration_ms: 60_000,
		state,
		progress: 0,
		attempts: 0,
		created_at: at,
		updated_at: at,
		...extra
	};
}
const ids = (items: Wanted[]) => items.map(({ id }) => id);

describe('downloads by album', () => {
	it('keeps the songs of an album together, in the order they were asked for', () => {
		const [album, ...rest] = groupDownloads([
			song('c', 2, 'queued'),
			song('b', 1, 'failed'),
			song('a', 0, 'ready')
		]);
		expect(rest).toEqual([]);
		expect(ids(album.items)).toEqual(['a', 'b', 'c']);
		expect(album).toMatchObject({ ready: 1, missing: 1, active: 1, durationMs: 180_000 });
	});

	it('leaves out what is over when only the unfinished songs are asked for', () => {
		const [album] = groupDownloads([
			song('a', 0, 'ready'),
			song('b', 1, 'downloading'),
			song('c', 2, 'failed'),
			song('d', 3, 'queued')
		]);
		const pending = unfinishedAlbum(album);
		expect(ids(pending?.items ?? [])).toEqual(['b', 'd']);
		// The key stays, so the row is still the same album.
		expect(pending).toMatchObject({ key: album.key, ready: 0, missing: 0, active: 2 });
		expect(unfinishedAlbum(groupDownloads([song('a', 0, 'ready')])[0])).toBeUndefined();
	});

	it('does not split an album over a guest, nor join two that share a title', () => {
		const guest = groupDownloads([
			song('a', 0, 'ready'),
			song('b', 1, 'ready', { artist: 'Lía, Bruno' }),
			song('c', 2, 'ready')
		]);
		expect(guest.map(({ artist, items }) => [artist, items.length])).toEqual([['Lía', 3]]);
		const namesakes = groupDownloads([
			song('a', 0, 'ready'),
			song('b', 40, 'ready', { artist: 'Otro' })
		]);
		expect(namesakes).toHaveLength(2);
	});

	it('has the year and the size of what is already in the library', () => {
		const [album] = groupDownloads([
			song('a', 0, 'ready', { size_bytes: 40 }),
			song('b', 1, 'ready', { size_bytes: 2, year: '2024-05-01' }),
			song('c', 2, 'queued')
		]);
		expect([album.year, album.sizeBytes]).toEqual(['2024', 42]);
	});

	it('does not add up a length it only knows in part', () => {
		const [album] = groupDownloads([
			song('a', 0, 'ready'),
			song('b', 1, 'queued', { duration_ms: 0 })
		]);
		expect(album.durationMs).toBe(0);
	});

	it('gathers the songs without an album, whoever they are by', () => {
		const albums = groupDownloads([
			song('a', 0, 'ready', { album: '' }),
			song('b', 50, 'ready', { album: undefined, artist: 'Otro' })
		]);
		expect(albums.map(({ key, title, items }) => [key, title, items.length])).toEqual([
			['loose', '', 2]
		]);
	});

	it('puts what is left to do first, in the order of the queue, then the newest', () => {
		const albums = groupDownloads([
			song('old', 0, 'ready', { album: 'Old' }),
			song('new', 5, 'ready', { album: 'New' }),
			song('second', 9, 'queued', { album: 'Second' }),
			song('first', 8, 'downloading', { album: 'First' })
		]);
		expect(albums.map(({ title }) => title)).toEqual(['First', 'Second', 'New', 'Old']);
	});
});

describe('the song on show', () => {
	it('is the one under way, or the next while the server is between two', () => {
		const queue = [
			song('later', 0, 'queued', { next_attempt_at: 99 }),
			song('b', 2, 'queued'),
			song('a', 1, 'queued'),
			song('done', 0, 'ready')
		];
		expect(currentDownload([...queue, song('now', 5, 'tagging')])?.id).toBe('now');
		expect(currentDownload(queue)?.id).toBe('a');
		expect(currentDownload([song('done', 0, 'ready'), song('x', 0, 'failed')])).toBeUndefined();
	});

	it('goes through its steps in order', () => {
		const states: WantedState[] = [
			'queued',
			'resolving',
			'searching',
			'downloading',
			'verifying',
			'tagging',
			'importing',
			'ready'
		];
		expect(states.map((state) => downloadStep({ state }))).toEqual([-1, 0, 0, 1, 2, 2, 3, 4]);
		expect(downloadStep({ state: 'queued', import_pending: true })).toBe(3);
	});
});

describe('what is known of a download', () => {
	const event = (phase: string, duration_ms: number, attempt = 2) => ({
		id: 0,
		state: '',
		message: '',
		created_at: '',
		timing: { phase, duration_ms, attempt }
	});

	it('adds up the phases of each step, of the last attempt only', () => {
		expect(
			stepDurations([
				event('provider_search', 90_000, 1),
				event('queue_wait', 50_000),
				event('tools', 1_000),
				event('provider_search', 5_000),
				event('download', 3_000)
			])
		).toEqual([6_000, 3_000, undefined, undefined]);
	});

	it('has no score for a link that was given by hand', () => {
		const chosen = {
			provider: 'youtube',
			url: '',
			title: '',
			artist: '',
			duration_ms: 0,
			score: 96,
			accepted: true,
			reasons: ['title_match:100']
		};
		expect(matchScore([{ ...chosen, accepted: false }, chosen])).toBe(96);
		expect(matchScore([{ ...chosen, reasons: ['direct_url'] }])).toBeUndefined();
	});
});

describe('the line of an album', () => {
	it('has a piece for each song, and marks the ones that were not downloaded', () => {
		const line = albumSegments([
			song('a', 0, 'ready'),
			song('b', 1, 'failed'),
			song('c', 2, 'cancelled'),
			song('d', 3, 'downloading', { progress: 0.62 }),
			song('e', 4, 'queued')
		]);
		expect(line.map((piece) => [piece.tone, piece.filled])).toEqual([
			['ready', 100],
			['missing', 0],
			['missing', 0],
			['running', 62],
			['queued', 0]
		]);
	});

	it('sums up a long list instead of drawing pieces too thin to see', () => {
		const many = Array.from({ length: 90 }, (_, index) =>
			song(`s${index}`, 0, index < 60 ? 'ready' : index < 63 ? 'failed' : 'queued')
		);
		expect(albumSegments(many).map(({ tone, songs }) => [tone, songs])).toEqual([
			['ready', 60],
			['missing', 3],
			['queued', 27]
		]);
	});
});
