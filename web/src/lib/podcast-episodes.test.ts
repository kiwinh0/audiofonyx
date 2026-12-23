import { describe, expect, it } from 'vitest';
import type { PodcastEpisode } from '#lib/api/client.js';
import { episodeGroup, episodeLine, listening, openingEpisode } from '#lib/podcast-episodes.js';

const episode = (id: string, extra: Partial<PodcastEpisode> = {}): PodcastEpisode => ({
	id,
	podcast_id: 'show',
	guid: id,
	title: id,
	description: '',
	enclosure_url: '',
	mime_type: 'audio/mpeg',
	attempts: 0,
	created_at: '2026-01-01T00:00:00Z',
	updated_at: '2026-01-01T00:00:00Z',
	duration_ms: 600_000,
	state: 'ready',
	track_id: `track-${id}`,
	progress: 0,
	published_at: '2026-01-01T00:00:00Z',
	...extra
});
const saved = (position_ms: number, completed = false) => ({
	episode_id: 'a',
	position_ms,
	completed,
	revision: 1
});

describe('listening', () => {
	it('prefers this device over the copy the server sent', () => {
		expect(listening(episode('a'), 90, saved(30_000))).toEqual({ position: 90, finished: false });
		expect(listening(episode('a'), 90, saved(0, true))).toEqual({ position: 90, finished: false });
	});

	it('uses the server position until the episode is finished', () => {
		expect(listening(episode('a'), 0, saved(30_000))).toEqual({ position: 30, finished: false });
		expect(listening(episode('a'), 0, saved(30_000, true))).toEqual({
			position: 0,
			finished: true
		});
		expect(listening(episode('a'), 0, saved(30_000), true)).toEqual({
			position: 0,
			finished: true
		});
	});

	it('ignores a position beyond the end', () => {
		expect(listening(episode('a'), 700).position).toBe(0);
		expect(listening(episode('a', { duration_ms: 0 }), 700).position).toBe(700);
	});
});

describe('episodeGroup', () => {
	it('counts an episode as in the library only with its track', () => {
		expect(episodeGroup(episode('a'))).toBe('ready');
		expect(episodeGroup(episode('a', { track_id: undefined }))).toBe('new');
		expect(episodeGroup(episode('a', { state: 'failed' }))).toBe('failed');
		expect(episodeGroup(episode('a', { state: 'downloading' }))).toBe('new');
	});
});

describe('episodeLine', () => {
	it('draws one part per episode', () => {
		expect(
			episodeLine([
				episode('a'),
				episode('b', { state: 'failed' }),
				episode('c', { state: 'queued' }),
				episode('d', { state: 'new', track_id: undefined })
			]).map((part) => part.tone)
		).toEqual(['ready', 'missing', 'running', 'waiting']);
	});

	it('groups a long feed by kind', () => {
		const many = Array.from({ length: 200 }, (_, index) =>
			episode(String(index), index < 50 ? {} : { state: 'new', track_id: undefined })
		);
		expect(episodeLine(many)).toEqual([
			{ tone: 'ready', episodes: 50 },
			{ tone: 'waiting', episodes: 150 }
		]);
	});
});

describe('openingEpisode', () => {
	const older = episode('older', { published_at: '2026-01-01T00:00:00Z' });
	const newer = episode('newer', { published_at: '2026-03-01T00:00:00Z' });
	const unfetched = episode('unfetched', {
		published_at: '2026-05-01T00:00:00Z',
		state: 'new',
		track_id: undefined
	});
	const all = [older, unfetched, newer];

	it('opens the unfinished episode heard last', () => {
		expect(openingEpisode(all, ['older', 'newer'], () => 10)?.id).toBe('older');
		expect(openingEpisode(all, ['newer', 'older'], () => 10)?.id).toBe('newer');
	});

	it('opens the newest in the library when none is unfinished', () => {
		expect(openingEpisode(all, ['older'], () => 0)?.id).toBe('newer');
	});

	it('opens the newest of all when the library has none', () => {
		expect(openingEpisode([unfetched], [], () => 0)?.id).toBe('unfetched');
		expect(openingEpisode([], [], () => 0)).toBeUndefined();
	});
});
