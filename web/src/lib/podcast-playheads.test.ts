import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Track } from '#lib/api/client.js';
import { playerStorageKey, readPlayerSnapshot } from './player-persistence.js';
import {
	podcastPlayheadsKey,
	readPodcastPlayheads,
	updatePodcastPlayheads
} from './podcast-playheads.js';
import { PlayerStore } from './player.svelte.js';

const track = (id: string, duration_ms = 0) =>
	({
		id,
		title: id,
		artist_id: 'artist',
		album_id: 'album',
		duration_ms,
		codec: 'mp3',
		track_number: 1
	}) as Track;

beforeEach(() => {
	const values = new Map<string, string>();
	vi.stubGlobal(
		'fetch',
		vi.fn(() => Promise.resolve(new Response(null, { status: 405 })))
	);
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => values.get(key) ?? null,
		setItem: (key: string, value: string) => values.set(key, value)
	});
});
afterEach(() => vi.unstubAllGlobals());

describe('browser-local podcast resume', () => {
	it('checkpoints two separate episodes on seek, pause and switching, then resumes only on click after reload', async () => {
		const first = track('track-one', 90_000);
		const second = track('track-two'); // Unknown duration remains resumable.
		const store = new PlayerStore();
		store.setAccount('listener-a');
		await store.playPodcast(first, 'episode-one');
		expect(store.currentTime).toBe(0);
		store.currentTime = 33.25;
		await store.playPodcast(second, 'episode-two'); // Checkpoints the episode being left.
		store.currentTime = 14.5;
		store.toggle();
		store.persist();
		expect(store.playWhenReady).toBe(false);

		const reloaded = new PlayerStore();
		expect(reloaded.current).toBeNull();
		expect(reloaded.playWhenReady).toBe(false);
		expect(reloaded.podcastPosition('episode-one', first.id)).toBe(0);
		reloaded.setAccount('listener-a');
		expect(reloaded.podcastPosition('episode-one', first.id)).toBe(33.25);
		expect(reloaded.podcastPosition('episode-two', second.id)).toBe(14.5);
		expect(reloaded.podcastPosition('episode-two', 'other-import')).toBe(0);
		expect(reloaded.playWhenReady).toBe(false);
		await reloaded.playPodcast(second, 'episode-two');
		expect(reloaded.currentTime).toBe(14.5);
		expect(reloaded.playWhenReady).toBe(true);
	});

	it('prevents account cross-contamination and never saves an unverified episode', async () => {
		const episode = track('track-one');
		const store = new PlayerStore();
		await store.playPodcast(episode, 'episode-one');
		store.currentTime = 4;
		store.persist();
		expect(localStorage.getItem(podcastPlayheadsKey('listener-a'))).toBeNull();
		store.setAccount('listener-a');
		await store.playPodcast(episode, 'episode-one');
		store.currentTime = 21;
		store.persist();
		expect(readPlayerSnapshot(localStorage.getItem(playerStorageKey('listener-a')))?.queue).toEqual(
			[]
		);

		store.setAccount('listener-b');
		expect(store.current).toBeNull();
		expect(store.playWhenReady).toBe(false);
		expect(store.podcastPosition('episode-one', episode.id)).toBe(0);
		await store.playPodcast(episode, 'episode-one');
		store.currentTime = 10;
		store.persist();
		store.setAccount(null);
		expect(store.current).toBeNull();
		expect(store.podcastPosition('episode-one', episode.id)).toBe(0);
		store.setAccount('listener-a');
		expect(store.podcastPosition('episode-one', episode.id)).toBe(21);
	});

	it('clears only on actual end or an explicit seek to zero, not from duration guesses', async () => {
		const episode = track('track-one', 80_000);
		const store = new PlayerStore();
		store.setAccount('listener');
		await store.playPodcast(episode, 'episode');
		store.currentTime = 79.9;
		store.persist();
		expect(store.podcastPosition('episode', episode.id)).toBe(79.9);
		store.ended();
		store.persist();
		expect(store.podcastPosition('episode', episode.id)).toBe(0);
		store.notePodcastSeek();
		store.currentTime = 45;
		store.persist();
		expect(store.podcastPosition('episode', episode.id)).toBe(45);
		store.notePodcastSeek();
		store.currentTime = 0;
		store.persist();
		expect(store.podcastPosition('episode', episode.id)).toBe(0);
	});

	it('restores own queued music only after signing back in, even if a private episode was playing', async () => {
		const store = new PlayerStore();
		const song = track('music-queued');
		store.setAccount('listener');
		await store.playPodcast(track('private'), 'episode');
		store.addToQueue([song]);
		store.persist();
		expect(readPlayerSnapshot(localStorage.getItem(playerStorageKey('listener')))?.queue).toEqual([
			song
		]);
		store.setAccount(null);
		expect(store.queue).toEqual([]);
		store.setAccount('listener');
		expect(store.queue).toEqual([song]);
		expect(store.current?.id).toBe(song.id);
		expect(store.currentTime).toBe(0);
		expect(store.playWhenReady).toBe(false);
	});

	it('only resumes a server checkpoint after deliberate playback and ignores a late result after account change', async () => {
		const episode = track('server-episode', 90_000);
		const store = new PlayerStore();
		store.setAccount('listener');
		let resolveRequest!: (response: Response) => void;
		vi.stubGlobal(
			'fetch',
			vi.fn(() => new Promise<Response>((resolve) => (resolveRequest = resolve)))
		);
		const playback = store.playPodcast(episode, 'episode');
		expect(store.playWhenReady).toBe(false);
		resolveRequest(
			new Response(
				JSON.stringify({ episode_id: 'episode', position_ms: 42000, completed: false, revision: 3 })
			)
		);
		await playback;
		expect(store.playWhenReady).toBe(true);
		expect(store.currentTime).toBe(42);
		const late = store.playPodcast(episode, 'another-episode');
		store.setAccount('other-listener');
		resolveRequest(
			new Response(
				JSON.stringify({
					episode_id: 'another-episode',
					position_ms: 18000,
					completed: false,
					revision: 1
				})
			)
		);
		await late;
		expect(store.current).toBeNull();
	});

	it('validates stored positions and bounds the browser ledger', () => {
		let rows = readPodcastPlayheads('[{"episodeId":"bad","trackId":"x","position":-1}]');
		expect(rows).toEqual([]);
		for (let i = 0; i < 105; i++) rows = updatePodcastPlayheads(rows, String(i), 'track', i + 1);
		expect(rows).toHaveLength(100);
		expect(rows[0]?.episodeId).toBe('104');
		expect(rows.at(-1)?.episodeId).toBe('5');
	});
});
