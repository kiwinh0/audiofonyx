import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Track } from '#lib/api/client.js';
import { playerStorageKey, readPlayerSnapshot } from './player-persistence.js';
import { PlayerStore } from './player.svelte.js';

const song = (id: string) => ({ id, title: id }) as Track;
const legacyKey = 'audiofonyx.player-v1';

beforeEach(() => {
	const values = new Map<string, string>();
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => values.get(key) ?? null,
		setItem: (key: string, value: string) => values.set(key, value)
	});
});
afterEach(() => vi.unstubAllGlobals());

describe('browser-local playback by authenticated account', () => {
	it('does not expose or adopt a legacy queue for an unidentified browser or a newly signed-in account', () => {
		const legacy = JSON.stringify({ queue: [song('legacy')], index: 0 });
		localStorage.setItem(legacyKey, legacy);
		const store = new PlayerStore();
		store.play([song('pre-auth')]);
		store.persist();
		expect(store.current).toBeNull();
		store.setAccount('listener-a');
		expect(store.current).toBeNull();
		store.setAccount('listener-b');
		expect(store.current).toBeNull();
		expect(localStorage.getItem(legacyKey)).toBe(legacy);
	});

	it('pauses and clears on logout or another account, restores only the owner with no autoplay', () => {
		const store = new PlayerStore();
		store.setAccount('listener-a');
		store.play([song('a-first'), song('a-current')], 1);
		store.currentTime = 31.25;
		store.playing = true;
		store.setAccount(null);
		expect(store.current).toBeNull();
		expect(store.playing).toBe(false);
		expect(store.playWhenReady).toBe(false);
		expect(store.currentTime).toBe(0);
		store.setAccount('listener-b');
		expect(store.queue).toEqual([]);
		store.play([song('b-only')]);
		store.currentTime = 6.15;
		const reloaded = new PlayerStore();
		expect(reloaded.current).toBeNull();
		store.setAccount('listener-a');
		expect(store.queue.map((track) => track.id)).toEqual(['a-first', 'a-current']);
		expect(store.current?.id).toBe('a-current');
		expect(store.currentTime).toBe(31.25);
		expect(store.playWhenReady).toBe(false);
		reloaded.setAccount('listener-b');
		expect(reloaded.current?.id).toBe('b-only');
		expect(reloaded.currentTime).toBe(6.15);
		expect(reloaded.playWhenReady).toBe(false);
	});

	it('clears a stale tab without overwriting the tab that just logged out', () => {
		const stale = new PlayerStore();
		const live = new PlayerStore();
		stale.setAccount('listener-a');
		stale.play([song('stale')]);
		live.setAccount('listener-a');
		live.play([song('latest')]);
		live.currentTime = 12.5;
		live.setAccount(null);
		stale.setAccount(null, false);
		stale.persist();
		expect(stale.current).toBeNull();
		expect(
			readPlayerSnapshot(localStorage.getItem(playerStorageKey('listener-a')))?.queue[0]?.id
		).toBe('latest');
		expect(readPlayerSnapshot(localStorage.getItem(playerStorageKey('listener-a')))?.position).toBe(
			12.5
		);
	});
});
