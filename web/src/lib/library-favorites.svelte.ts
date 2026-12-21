import { SvelteSet } from 'svelte/reactivity';
import { getContext, onMount, setContext } from 'svelte';
import { getStarred, setStarred, type StarKind } from '#lib/api/client.js';

const key = Symbol('library-favorites');
type Favorites = ReturnType<typeof createFavorites>;

// This snapshot belongs only to the mounted page and signed-in session.
function createFavorites() {
	let snapshot = $state<Record<StarKind, Set<string>> | null>(null);
	let pending = $state<string[]>([]);
	let failed = $state(false);
	let active = false;
	onMount(() => {
		const controller = new AbortController();
		active = true;
		void getStarred(controller.signal)
			.then((result) => {
				if (!active) return;
				snapshot = {
					track: new SvelteSet(result.tracks.map(({ id }) => id)),
					album: new SvelteSet(result.albums.map(({ id }) => id)),
					artist: new SvelteSet(result.artists.map(({ id }) => id))
				};
			})
			.catch(() => {
				if (active) failed = true;
			});
		return () => {
			active = false;
			controller.abort();
		};
	});
	return {
		get ready() {
			return snapshot !== null;
		},
		get failed() {
			return failed;
		},
		has(kind: StarKind, id: string) {
			return snapshot?.[kind].has(id) ?? false;
		},
		busy(kind: StarKind, id: string) {
			return pending.includes(kind + ':' + id);
		},
		async save(kind: StarKind, id: string, value: boolean) {
			const item = kind + ':' + id;
			if (!snapshot || !active || pending.includes(item)) return;
			pending = [...pending, item];
			try {
				const result = await setStarred(kind, id, value);
				if (!active || !snapshot) return;
				const updated = new SvelteSet(snapshot[kind]);
				if (result.starred) updated.add(id);
				else updated.delete(id);
				snapshot = { ...snapshot, [kind]: updated };
				return result.starred;
			} finally {
				if (active) pending = pending.filter((entry) => entry !== item);
			}
		}
	};
}

export function provideLibraryFavorites(): Favorites {
	return setContext(key, createFavorites());
}

export function useLibraryFavorites(): Favorites {
	return getContext<Favorites | undefined>(key) ?? createFavorites();
}
