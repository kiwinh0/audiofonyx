import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Track } from '#lib/api/client.js';
import { PlayerStore } from './player.svelte.js';

const songs = (...ids: string[]) => ids.map((id) => ({ id, title: id }) as Track);

beforeEach(() => {
	const values = new Map<string, string>();
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => values.get(key) ?? null,
		setItem: (key: string, value: string) => values.set(key, value)
	});
});
afterEach(() => vi.unstubAllGlobals());

function playing(ids: string[], index = 0, shuffle = true) {
	const store = new PlayerStore();
	store.setAccount('listener');
	if (shuffle) store.toggleShuffle();
	store.play(songs(...ids), index);
	return store;
}

/** Lets the queue run by itself and returns what was heard, the current track included. */
function listen(store: PlayerStore, limit = 50): string[] {
	const heard = [store.current!.id];
	while (heard.length < limit) {
		store.ended();
		if (!store.playWhenReady) break;
		heard.push(store.current!.id);
	}
	return heard;
}

const ids = ['a', 'b', 'c', 'd', 'e', 'f'];

describe('shuffle', () => {
	it('plays every track once and stops', () => {
		const heard = listen(playing(ids, 2));
		expect(heard[0]).toBe('c');
		expect([...heard].sort()).toEqual(ids);
	});

	it('starts a new round with repeat, without the same track twice in a row', () => {
		const store = playing(ids);
		store.cycleRepeat();
		const heard = listen(store, 18);
		expect([...heard.slice(0, 6)].sort()).toEqual(ids);
		expect([...heard.slice(6, 12)].sort()).toEqual(ids);
		expect(heard.some((id, index) => id === heard[index + 1])).toBe(false);
	});

	it('goes back to the track heard before, and forward again', () => {
		const store = playing(ids);
		store.next();
		const second = store.current!.id;
		store.next();
		const third = store.current!.id;
		store.previous();
		expect(store.current!.id).toBe(second);
		store.next();
		expect(store.current!.id).toBe(third);
	});

	it('still plays everything once when the queue changes on the way', () => {
		const store = playing(ids);
		store.next();
		const heard = ['a'];
		store.addToQueue(songs('late'));
		store.addToQueue(songs('soon'), true);
		store.moveQueueItem(0, 4);
		const removed = store.queue.findIndex(
			(track) => track.id !== store.current!.id && !['a', 'soon', 'late'].includes(track.id)
		);
		const gone = store.queue[removed].id;
		store.removeAt(removed);
		heard.push(...listen(store));
		expect(heard[2]).toBe('soon');
		expect([...heard].sort()).toEqual([...ids, 'late', 'soon'].filter((id) => id !== gone).sort());
	});

	it('does not repeat or skip tracks when the current one is removed or another is picked', () => {
		const store = playing(ids);
		store.next();
		const removed = store.current!.id;
		store.removeAt(store.index);
		const heard = ['a', removed];
		const picked = store.queue.findIndex(
			(track) => ![...heard, store.current!.id].includes(track.id)
		);
		heard.push(store.current!.id);
		store.jump(picked);
		heard.push(...listen(store));
		expect([...heard].sort()).toEqual(ids);
	});
});

describe('queue in order', () => {
	it('repeats one, repeats all and stops at the end', () => {
		const store = playing(['a', 'b'], 1, false);
		store.ended();
		expect(store.playWhenReady).toBe(false);
		expect(store.current?.id).toBe('b');
		store.cycleRepeat();
		store.ended();
		expect(store.current?.id).toBe('a');
		store.previous();
		expect(store.current?.id).toBe('b');
		store.cycleRepeat();
		store.ended();
		expect(store.current?.id).toBe('b');
		expect(store.playWhenReady).toBe(true);
	});

	it.each([false, true])(
		'keeps the state when the current track is removed (playing: %s)',
		(on) => {
			const store = playing(['a', 'b', 'c'], 0, false);
			if (!on) store.toggle();
			store.removeAt(0);
			expect(store.current?.id).toBe('b');
			expect(store.playWhenReady).toBe(on);
		}
	);
});
