<script lang="ts">
	import { resolve } from '$app/paths';
	import PlaylistCover from '#lib/components/PlaylistCover.svelte';
	import PlaylistShelf from '#lib/components/PlaylistShelf.svelte';
	import PlaylistTable from '#lib/components/PlaylistTable.svelte';
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { AnswerOrder } from '#lib/latest.js';
	import { provideLibraryFavorites } from '#lib/library-favorites.svelte.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { Check, Heart, ListMusic, LoaderCircle, Play, Plus, Search } from '@lucide/svelte';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import TrackList from '#lib/components/TrackList.svelte';
	import {
		artistImageUrl,
		addPlaylistTracks,
		clearHistory,
		createPlaylist,
		deletePlaylist,
		getHistory,
		getPlaylist,
		getPlaylists,
		getStarred,
		removePlaylistEntry,
		replacePlaylistTracks,
		searchLibrary,
		setStarred,
		updatePlaylist,
		type HistoryEntry,
		trackCoverUrl,
		type Playlist,
		type PlaylistDetail,
		type SearchResults,
		type Starred
	} from '#lib/api/client.js';
	import { formatDurationMs } from '#lib/format.js';
	import { player } from '#lib/player.svelte.js';

	type Tab = 'playlists' | 'favorites' | 'history';

	let selectedId = $state<string | null>(null);
	let detail = $state<PlaylistDetail | null>(null);
	let detailLoading = $state(false);
	let newName = $state('');
	let newDescription = $state('');
	let creating = $state(false);
	let playlistModalOpen = $state(false);
	let playlistError = $state<string | null>(null);
	let tracksModalOpen = $state(false);
	let tracksError = $state<string | null>(null);
	let editing = $state(false);
	let editName = $state('');
	let editDescription = $state('');
	let saving = $state(false);
	let deleting = $state(false);
	let searchQuery = $state('');
	let searchResults = $state<SearchResults | null>(null);
	let searching = $state(false);
	let addingId = $state<string | null>(null);
	let removingEntry = $state<number | null>(null);
	let reorderingEntry = $state<number | null>(null);

	const answers = new AnswerOrder();
	// Shared with the track list, so its menus follow what is changed from the search box.
	const favorites = provideLibraryFavorites();
	let starred = $state<Starred>({ tracks: [], albums: [], artists: [] });
	let favoriteQuery = $state('');
	let favoriteModalOpen = $state(false);
	let favoriteResults = $state<SearchResults | null>(null);
	let favoriteSearching = $state(false);
	let favoriteBusy = $state<string | null>(null);
	let history = $state<HistoryEntry[]>([]);
	let clearingHistory = $state(false);

	onMount(() => {
		void initialLoad();
	});

	let playlists = $state<Playlist[]>([]);

	const tabs = $derived([
		{ id: 'playlists', label: tr('collection.lists'), count: playlists.length },
		{
			id: 'favorites',
			label: tr('collection.favorites'),
			count: starred.tracks.length + starred.albums.length + starred.artists.length
		},
		{ id: 'history', label: tr('collection.history'), count: 0 }
	] as const);
	let tab = $state<Tab>('playlists');
	let collectionLoaded = $state(false);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);

	async function initialLoad() {
		loading = true;
		error = null;
		try {
			const [playlistResponse, starredResponse, historyResponse] = await Promise.all([
				getPlaylists(),
				getStarred(),
				getHistory(100)
			]);
			playlists = playlistResponse.playlists;
			starred = starredResponse;
			history = historyResponse.history;
			collectionLoaded = true;
			const requested = page.url.searchParams.get('playlist');
			// A list is always open: the one asked for, or else the first.
			const start = playlists.find((playlist) => playlist.id === requested) ?? playlists[0];
			if (requested) tab = 'playlists';
			else if (page.url.searchParams.get('vista') === 'historial') tab = 'history';
			else if (page.url.searchParams.get('vista') === 'favoritos') tab = 'favorites';
			if (start) await selectPlaylist(start.id);
		} catch (cause) {
			error = errorMessage(cause, tr('collection.load'));
		} finally {
			loading = false;
		}
	}

	async function switchTab(next: Tab) {
		tab = next;
		error = null;
		notice = null;
		try {
			if (next === 'favorites') starred = await getStarred();
			if (next === 'history') history = (await getHistory(100)).history;
		} catch (cause) {
			error = errorMessage(cause, tr('collection.refresh'));
		}
	}

	async function refreshPlaylistList() {
		playlists = (await getPlaylists()).playlists;
	}

	/** False when another playlist is open by now or a newer answer is already on screen. */
	function showDetail(id: string, turn: number, updated: PlaylistDetail): boolean {
		if (selectedId !== id || !answers.accept(turn)) return false;
		detail = updated;
		return true;
	}

	async function selectPlaylist(id: string) {
		if (selectedId === id && detail?.id === id) return;
		selectedId = id;
		detail = null;
		editing = false;
		tracksModalOpen = false;
		detailLoading = true;
		error = null;
		notice = null;
		const turn = answers.send();
		try {
			const loaded = await getPlaylist(id);
			if (showDetail(id, turn, loaded)) {
				editName = loaded.name;
				editDescription = loaded.description;
			}
		} catch (cause) {
			if (selectedId === id) error = errorMessage(cause, tr('collection.openError'));
		} finally {
			if (selectedId === id) detailLoading = false;
		}
	}

	async function createNewPlaylist() {
		const name = newName.trim();
		playlistError = null;
		notice = null;
		if (!name) {
			playlistError = tr('collection.nameMissing');
			return;
		}
		creating = true;
		try {
			const created = await createPlaylist(name, newDescription.trim(), []);
			newName = '';
			newDescription = '';
			selectedId = created.id;
			detail = created;
			detailLoading = false;
			editName = created.name;
			editDescription = created.description;
			await refreshPlaylistList();
			playlistModalOpen = false;
			notice = tr('collection.playlistCreated', { name: created.name });
		} catch (cause) {
			playlistError = errorMessage(cause, tr('collection.createError'));
		} finally {
			creating = false;
		}
	}

	function openPlaylistModal() {
		newName = '';
		newDescription = '';
		playlistError = null;
		playlistModalOpen = true;
	}

	function closePlaylistModal() {
		if (creating) return;
		playlistModalOpen = false;
		playlistError = null;
	}

	function openTracksModal() {
		if (!detail) return;
		searchQuery = '';
		searchResults = null;
		tracksError = null;
		tracksModalOpen = true;
	}

	function closeTracksModal() {
		tracksModalOpen = false;
		tracksError = null;
	}

	async function saveEdit() {
		if (!detail) return;
		if (!editName.trim()) {
			error = tr('collection.nameEmpty');
			return;
		}
		saving = true;
		error = null;
		notice = null;
		try {
			const { id } = detail;
			const turn = answers.send();
			const updated = await updatePlaylist(id, editName.trim(), editDescription.trim());
			if (showDetail(id, turn, updated)) editing = false;
			await refreshPlaylistList();
			notice = tr('collection.updated');
		} catch (cause) {
			error = errorMessage(cause, tr('collection.saveError'));
		} finally {
			saving = false;
		}
	}

	function downloadPlaylist(id: string) {
		const link = document.createElement('a');
		link.href = `/api/v1/playlists/${encodeURIComponent(id)}/export`;
		link.download = '';
		document.body.appendChild(link);
		link.click();
		link.remove();
	}

	async function deleteCurrent() {
		const target = detail;
		if (!target || deleting) return;
		if (
			!(await askConfirm({
				title: tr('collection.deletePrompt'),
				message: tr('collection.deleteNamed', { name: target.name }),
				confirmLabel: tr('collection.delete'),
				danger: true
			}))
		)
			return;
		deleting = true;
		error = null;
		notice = null;
		try {
			await deletePlaylist(target.id);
			if (selectedId === target.id) {
				detail = null;
				selectedId = null;
				editing = false;
			}
			await refreshPlaylistList();
			notice = tr('collection.playlistDeleted', { name: target.name });
			if (!selectedId && playlists[0]) void selectPlaylist(playlists[0].id);
		} catch (cause) {
			error = errorMessage(cause, tr('collection.deleteError'));
		} finally {
			deleting = false;
		}
	}

	async function searchTracks() {
		const query = searchQuery.trim();
		if (!query) {
			searchResults = null;
			return;
		}
		searching = true;
		tracksError = null;
		try {
			searchResults = await searchLibrary(query, { limit: 20 });
		} catch (cause) {
			tracksError = errorMessage(cause, tr('collection.searchError'));
		} finally {
			searching = false;
		}
	}

	async function addTrack(trackId: string) {
		if (!detail) return;
		addingId = trackId;
		tracksError = null;
		notice = null;
		try {
			const { id } = detail;
			const turn = answers.send();
			showDetail(id, turn, await addPlaylistTracks(id, [trackId]));
			await refreshPlaylistList();
			notice = tr('collection.trackAdded');
		} catch (cause) {
			tracksError = errorMessage(cause, tr('collection.trackAddError'));
		} finally {
			addingId = null;
		}
	}

	async function removeEntry(entryId: number) {
		if (!detail) return;
		removingEntry = entryId;
		error = null;
		notice = null;
		try {
			const { id } = detail;
			const turn = answers.send();
			showDetail(id, turn, await removePlaylistEntry(id, entryId));
			await refreshPlaylistList();
			notice = tr('collection.trackRemoved');
		} catch (cause) {
			error = errorMessage(cause, tr('collection.trackRemoveError'));
		} finally {
			removingEntry = null;
		}
	}

	async function moveEntry(index: number, delta: -1 | 1) {
		if (!detail) return;
		const target = index + delta;
		if (target < 0 || target >= detail.entries.length) return;
		const reordered = [...detail.entries];
		const [moved] = reordered.splice(index, 1);
		reordered.splice(target, 0, moved);
		reorderingEntry = moved.entry_id;
		error = null;
		notice = null;
		try {
			const { id } = detail;
			const turn = answers.send();
			const updated = await replacePlaylistTracks(
				id,
				reordered.map((entry) => entry.track.id)
			);
			showDetail(id, turn, updated);
			await refreshPlaylistList();
			notice = tr('collection.orderSaved');
		} catch (cause) {
			error = errorMessage(cause, tr('collection.orderError'));
		} finally {
			reorderingEntry = null;
		}
	}

	async function clearAllHistory() {
		if (
			!(await askConfirm({
				title: tr('collection.clearHistory'),
				message: tr('collection.historyConfirm'),
				confirmLabel: tr('collection.clearHistory'),
				danger: true
			}))
		)
			return;
		clearingHistory = true;
		error = null;
		notice = null;
		try {
			const result = await clearHistory();
			history = [];
			notice = tr(
				result.cleared === 1 ? 'collection.historyClearedOne' : 'collection.historyClearedMany',
				{ count: result.cleared }
			);
		} catch (cause) {
			error = errorMessage(cause, tr('collection.historyError'));
		} finally {
			clearingHistory = false;
		}
	}

	function playPlaylist(start = 0) {
		if (!detail || detail.entries.length === 0) return;
		player.play(
			detail.entries.map((entry) => entry.track),
			start
		);
	}

	async function playById(id: string) {
		await selectPlaylist(id);
		if (detail?.id === id) playPlaylist(0);
	}

	// The open list's own covers, so they follow what is added or removed.
	const detailCovers = $derived.by(() => {
		const tracks = (detail?.entries ?? []).map((entry) => entry.track).filter((t) => t.has_cover);
		return tracks
			.filter((track, at) => tracks.findIndex((t) => t.album_id === track.album_id) === at)
			.slice(0, 4)
			.map((track) => track.id);
	});

	const historyDays = $derived.by(() => {
		const days: { key: string; date: Date; plays: { entry: HistoryEntry; index: number }[] }[] = [];
		history.forEach((entry, index) => {
			const date = new Date(entry.played_at);
			const key = Number.isNaN(date.getTime()) ? '' : date.toDateString();
			if (days.at(-1)?.key !== key) days.push({ key, date, plays: [] });
			days.at(-1)?.plays.push({ entry, index });
		});
		return days;
	});

	function dayName(date: Date): string {
		if (Number.isNaN(date.getTime())) return '';
		const midnight = (value: Date) =>
			new Date(value.getFullYear(), value.getMonth(), value.getDate()).getTime();
		const ago = Math.round((midnight(new Date()) - midnight(date)) / 86_400_000);
		const name =
			ago === 0 || ago === 1
				? new Intl.RelativeTimeFormat(locale.language, { numeric: 'auto' }).format(-ago, 'day')
				: date.toLocaleDateString(locale.language, {
						weekday: 'long',
						day: 'numeric',
						month: 'long'
					});
		return name.charAt(0).toLocaleUpperCase(locale.language) + name.slice(1);
	}

	function playHistory(index: number) {
		if (history.length === 0) return;
		player.play(
			history.map((entry) => entry.track),
			index
		);
	}

	async function searchFavorites() {
		const query = favoriteQuery.trim();
		if (!query) {
			favoriteResults = null;
			return;
		}
		favoriteSearching = true;
		error = null;
		try {
			favoriteResults = await searchLibrary(query, { limit: 20 });
		} catch (cause) {
			error = errorMessage(cause, tr('collection.searchError'));
		} finally {
			favoriteSearching = false;
		}
	}

	function isFavoriteTrack(id: string): boolean {
		return starred.tracks.some((track) => track.id === id);
	}

	async function toggleFavoriteTrack(id: string) {
		favoriteBusy = id;
		error = null;
		notice = null;
		try {
			const wanted = !isFavoriteTrack(id);
			if (favorites.ready) await favorites.save('track', id, wanted);
			else await setStarred('track', id, wanted);
			starred = await getStarred();
		} catch (cause) {
			error = errorMessage(cause, tr('collection.favoriteError'));
		} finally {
			favoriteBusy = null;
		}
	}

	/** A favourite was removed from the library or edited. */
	async function reloadFavorites() {
		try {
			starred = await getStarred();
		} catch (cause) {
			error = errorMessage(cause, tr('collection.refresh'));
		}
	}

	async function removeFavoriteAlbum(id: string) {
		favoriteBusy = id;
		try {
			await setStarred('album', id, false);
			starred = await getStarred();
		} catch (cause) {
			error = errorMessage(cause, tr('collection.albumFavoriteError'));
		} finally {
			favoriteBusy = null;
		}
	}

	async function removeFavoriteArtist(id: string) {
		favoriteBusy = id;
		try {
			await setStarred('artist', id, false);
			starred = await getStarred();
		} catch (cause) {
			error = errorMessage(cause, tr('collection.artistFavoriteError'));
		} finally {
			favoriteBusy = null;
		}
	}

	function formatPlayed(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleTimeString(locale.language, { hour: '2-digit', minute: '2-digit' });
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}
</script>

<svelte:head><title>{tr('collection.heading')} · Audiofonyx</title></svelte:head>

<div class="collection-view mx-auto max-w-[1280px]">
	<header class="collection-heading">
		<h1>{tr('collection.heading')}</h1>
		{#if tab === 'playlists' && collectionLoaded && playlists.length > 0}
			<button
				type="button"
				class="collection-control collection-primary"
				onclick={openPlaylistModal}
			>
				<Plus size={15} aria-hidden="true" />
				{tr('collection.newList')}
			</button>
		{/if}
	</header>

	<div class="library-workbar" role="group" aria-label={tr('collection.organize')}>
		<div class="native-library-tabs" role="group" aria-label={tr('collection.tabs')}>
			{#each tabs as item (item.id)}
				<button
					type="button"
					aria-pressed={tab === item.id}
					onclick={() => void switchTab(item.id)}
				>
					{item.label}
					{#if item.count > 0}<span class="tab-count">{item.count}</span>{/if}
				</button>
			{/each}
		</div>
	</div>

	{#if playlistModalOpen}
		<Modal
			title={tr('collection.newList')}
			description={tr('collection.newHelp')}
			onclose={closePlaylistModal}
		>
			{#snippet footer()}
				<button
					type="button"
					onclick={closePlaylistModal}
					disabled={creating}
					class="rounded-lg border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
				>
					{tr('collection.cancel')}
				</button>
				<button
					type="submit"
					form="new-playlist-form"
					disabled={creating}
					class="inline-flex items-center gap-2 rounded-lg bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:opacity-40"
				>
					{#if creating}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<Plus size={14} />
					{/if}
					{tr('shared.createPlaylist')}
				</button>
			{/snippet}
			<form
				id="new-playlist-form"
				class="space-y-4"
				onsubmit={(event) => {
					event.preventDefault();
					void createNewPlaylist();
				}}
			>
				<div>
					<label for="playlist-name" class="text-xs font-medium text-muted">
						{tr('collection.name')}
					</label>
					<input
						id="playlist-name"
						bind:value={newName}
						placeholder={tr('collection.nameExample')}
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
				</div>
				<div>
					<label for="playlist-description" class="text-xs font-medium text-muted">
						{tr('collection.desc')}
						<span class="font-normal text-faint">{tr('collection.optional')}</span>
					</label>
					<input
						id="playlist-description"
						bind:value={newDescription}
						placeholder={tr('collection.descExample')}
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
				</div>
				{#if playlistError}
					<p
						class="rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
						role="alert"
					>
						{playlistError}
					</p>
				{/if}
			</form>
		</Modal>
	{/if}

	{#if tracksModalOpen && detail}
		<Modal
			title={tr('collection.addTracks')}
			description={tr('collection.addHelp', { name: detail.name })}
			size="lg"
			onclose={closeTracksModal}
		>
			<form
				class="flex gap-2"
				onsubmit={(event) => {
					event.preventDefault();
					void searchTracks();
				}}
			>
				<label class="sr-only" for="playlist-track-search">{tr('collection.search')}</label>
				<input
					id="playlist-track-search"
					bind:value={searchQuery}
					placeholder={tr('collection.searchHint')}
					class="h-11 min-w-0 flex-1 rounded-lg border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
				/>
				<button
					type="submit"
					disabled={searching}
					class="inline-flex h-11 items-center gap-1.5 rounded-lg border border-line px-4 text-xs text-muted transition hover:text-ink disabled:opacity-40"
				>
					{#if searching}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<Search size={13} />
					{/if}
					{tr('collection.submitSearch')}
				</button>
			</form>
			{#if tracksError}
				<p
					class="mt-3 rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
					role="alert"
				>
					{tracksError}
				</p>
			{/if}
			{#if searchResults}
				{#if searchResults.tracks.length === 0}
					<p
						class="mt-4 rounded-xl border border-dashed border-line-strong px-4 py-6 text-center text-sm text-muted"
					>
						{tr('collection.searchEmpty')}
					</p>
				{:else}
					<ul class="mt-4 space-y-1">
						{#each searchResults.tracks as track (track.id)}
							<li
								class="flex items-center gap-3 rounded-xl border border-line bg-canvas/40 px-3 py-2"
							>
								<span class="min-w-0 flex-1">
									<span dir="auto" class="block truncate text-sm text-ink">{track.title}</span>
									<span class="block truncate text-xs text-muted">
										{track.artist} · {track.album}
									</span>
								</span>
								<button
									type="button"
									disabled={addingId === track.id}
									onclick={() => void addTrack(track.id)}
									class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
								>
									<Plus size={12} />
									{tr('collection.add')}
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			{:else}
				<p
					class="mt-4 rounded-2xl border border-dashed border-line-strong px-4 py-7 text-center text-sm text-muted"
				>
					{tr('collection.searchHelp')}
				</p>
			{/if}
			{#snippet footer()}
				<button
					type="button"
					onclick={closeTracksModal}
					class="rounded-lg border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink"
				>
					{tr('collection.close')}
				</button>
			{/snippet}
		</Modal>
	{/if}

	{#if error}
		<p
			class="mt-5 rounded-2xl border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
			role="alert"
		>
			{error}
		</p>
	{/if}
	{#if notice}
		<p class="mt-5 rounded-2xl border border-mint/25 bg-mint/5 px-4 py-3 text-sm text-mint">
			{notice}
		</p>
	{/if}

	{#if loading}
		<div class="mt-7 h-80 animate-pulse rounded-panel border border-line bg-surface"></div>
	{:else if !collectionLoaded}
		<div class="collection-empty">
			<h2>{tr('collection.loadError')}</h2>
			<button type="button" class="collection-control" onclick={() => void initialLoad()}>
				{tr('collection.retry')}
			</button>
		</div>
	{:else if tab === 'playlists' && playlists.length === 0}
		<section class="collection-empty" aria-label={tr('collection.emptyLabel')}>
			<ListMusic size={21} aria-hidden="true" />
			<h2>{tr('collection.empty')}</h2>
			<p>{tr('collection.emptyHelp')}</p>
			<button
				type="button"
				class="collection-control collection-primary"
				onclick={openPlaylistModal}
			>
				<Plus size={15} aria-hidden="true" />
				{tr('collection.newList')}
			</button>
		</section>
	{:else if tab === 'playlists'}
		<div class="collection-lists">
			<PlaylistShelf
				{playlists}
				{selectedId}
				onSelect={(id: string) => void selectPlaylist(id)}
				onPlay={(id: string) => void playById(id)}
				onCreate={openPlaylistModal}
			/>
		</div>
		{#if detailLoading}
			<div class="mt-4 h-72 animate-pulse rounded-panel border border-line bg-surface"></div>
		{:else if detail}
			<section class="mt-3">
				{#if editing}
					<form
						class="grid gap-3"
						onsubmit={(event) => {
							event.preventDefault();
							void saveEdit();
						}}
					>
						<label class="text-xs text-muted" for="edit-playlist-name">
							{tr('collection.name')}
						</label>
						<input
							id="edit-playlist-name"
							bind:value={editName}
							class="h-10 rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
						/>
						<label class="text-xs text-muted" for="edit-playlist-description">
							{tr('collection.desc')}
						</label>
						<input
							id="edit-playlist-description"
							bind:value={editDescription}
							class="h-10 rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
						/>
						<div class="flex gap-2">
							<button
								type="submit"
								disabled={saving}
								class="inline-flex items-center gap-1.5 rounded-lg bg-accent px-4 py-2 text-xs font-semibold text-accent-ink disabled:opacity-40"
							>
								<Check size={13} />
								{tr('collection.save')}
							</button>
							<button
								type="button"
								onclick={() => (editing = false)}
								class="rounded-lg border border-line px-4 py-2 text-xs text-muted"
							>
								{tr('collection.cancel')}
							</button>
						</div>
					</form>
				{:else}
					<div class="detail-head">
						<div class="detail-cover"><PlaylistCover trackIds={detailCovers} /></div>
						<div class="detail-title">
							<h2 dir="auto">{detail.name}</h2>
							{#if detail.description}<p dir="auto">{detail.description}</p>{/if}
							<p class="detail-count">
								{pluralMessage(
									detail.entries.length,
									'library.trackCountOne',
									'library.trackCountMany'
								)}{detail.entries.length > 0 ? ' · ' + formatDurationMs(detail.duration_ms) : ''}
							</p>
						</div>
						<div class="detail-actions" role="group" aria-label={tr('collection.actions')}>
							{#if detail.entries.length > 0}
								<button
									type="button"
									class="collection-control collection-primary"
									onclick={() => playPlaylist(0)}
								>
									<Play size={14} aria-hidden="true" />
									{tr('collection.play')}
								</button>
							{/if}
							<button
								type="button"
								class="collection-control"
								class:collection-primary={detail.entries.length === 0}
								onclick={openTracksModal}
							>
								<Plus size={15} aria-hidden="true" />
								{tr('collection.addTracks')}
							</button>
							<div class="collection-more">
								<ActionMenu
									label={tr('collection.more')}
									actions={[
										{ label: tr('collection.edit'), onSelect: () => (editing = true) },
										{
											label: tr('collection.export'),
											onSelect: () => {
												if (detail) downloadPlaylist(detail.id);
											}
										},
										{
											label: tr('collection.delete'),
											danger: true,
											disabled: deleting,
											onSelect: () => void deleteCurrent()
										}
									]}
								/>
							</div>
						</div>
					</div>
				{/if}
				{#if detail.entries.length === 0}
					<p class="collection-note">{tr('collection.noTracks')}</p>
				{:else}
					{#key detail.id}
						<PlaylistTable
							entries={detail.entries}
							{removingEntry}
							reordering={reorderingEntry !== null}
							onPlay={playPlaylist}
							onMove={(index: number, delta: -1 | 1) => void moveEntry(index, delta)}
							onRemove={(entryId: number) => void removeEntry(entryId)}
						/>
					{/key}
				{/if}
			</section>
		{/if}
	{:else if tab === 'favorites'}
		{#if starred.albums.length > 0}
			<section class="block">
				<div class="block-head">
					<h2>{tr('collection.albums')}</h2>
					<small>{starred.albums.length}</small>
				</div>
				<div class="cards">
					{#each starred.albums as album (album.id)}
						<div class="favorite-album">
							<AlbumCard {album} onRemoved={() => void reloadFavorites()} />
							<button
								type="button"
								class="heart"
								disabled={favoriteBusy === album.id}
								aria-label={tr('collection.unfavoriteName', { name: album.title })}
								onclick={() => void removeFavoriteAlbum(album.id)}
							>
								<Heart size={14} fill="currentColor" aria-hidden="true" />
							</button>
						</div>
					{/each}
				</div>
			</section>
		{/if}
		{#if starred.artists.length > 0}
			<section class="block">
				<div class="block-head">
					<h2>{tr('collection.artists')}</h2>
					<small>{starred.artists.length}</small>
				</div>
				<div class="cards cards--artists">
					{#each starred.artists as artist (artist.id)}
						<div class="artist-card">
							<a href={resolve('/library/artists/[id]', { id: artist.id })}>
								<span class="portrait" aria-hidden="true">
									{artist.name.charAt(0)}
									<img
										src={artistImageUrl(artist.id, 200)}
										alt=""
										loading="lazy"
										onerror={(event) => (event.currentTarget as HTMLImageElement).remove()}
									/>
								</span>
								<span dir="auto" class="artist-name" title={artist.name}>{artist.name}</span>
								<span class="artist-meta">
									{pluralMessage(
										artist.track_count,
										'library.trackCountOne',
										'library.trackCountMany'
									)}
								</span>
							</a>
							<button
								type="button"
								class="heart"
								disabled={favoriteBusy === artist.id}
								aria-label={tr('collection.unfavoriteName', { name: artist.name })}
								onclick={() => void removeFavoriteArtist(artist.id)}
							>
								<Heart size={14} fill="currentColor" aria-hidden="true" />
							</button>
						</div>
					{/each}
				</div>
			</section>
		{/if}
		<section class="block">
			<div class="block-head">
				<h2>{tr('collection.tracks')}</h2>
				<small>{starred.tracks.length}</small>
				<button type="button" onclick={() => (favoriteModalOpen = true)}>
					{tr('collection.addFavorite')}
				</button>
			</div>
			{#if starred.tracks.length > 0}
				<div class="favorite-tracks">
					<TrackList
						tracks={starred.tracks}
						onRemoved={() => void reloadFavorites()}
						onChanged={() => void reloadFavorites()}
						onFavoriteChanged={(track: Starred['tracks'][number], saved: boolean) => {
							if (!saved)
								starred = {
									...starred,
									tracks: starred.tracks.filter(
										(item: Starred['tracks'][number]) => item.id !== track.id
									)
								};
						}}
					/>
				</div>
			{:else}
				<p class="collection-note">{tr('collection.noFavorites')}</p>
			{/if}
		</section>
	{:else}
		{#if history.length === 0}
			<p class="collection-note">{tr('collection.historyEmpty')}</p>
		{/if}
		{#each historyDays as day, position (day.key)}
			<section class="block">
				<div class="block-head">
					<h2>{dayName(day.date)}</h2>
					<small>
						{pluralMessage(day.plays.length, 'collection.playsOne', 'collection.playsMany')}
					</small>
					{#if position === 0}
						<button type="button" disabled={clearingHistory} onclick={() => void clearAllHistory()}>
							{clearingHistory ? tr('collection.clearing') : tr('collection.clearHistory')}
						</button>
					{/if}
				</div>
				<ul class="plays">
					{#each day.plays as { entry, index } (entry.id)}
						<li>
							<button type="button" onclick={() => playHistory(index)}>
								<span class="play-art">
									{#if entry.track.has_cover}
										<img
											src={trackCoverUrl(entry.track.id, 100)}
											alt=""
											width="36"
											height="36"
											loading="lazy"
										/>
									{:else}
										<Play size={13} fill="currentColor" aria-hidden="true" />
									{/if}
								</span>
								<span class="play-copy">
									<span dir="auto">{entry.track.title}</span>
									<span dir="auto">{entry.track.artist} · {entry.track.album}</span>
								</span>
								<span class="play-time">{formatPlayed(entry.played_at)}</span>
							</button>
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	{/if}

	{#if favoriteModalOpen}
		<Modal title={tr('collection.addFavorite')} onclose={() => (favoriteModalOpen = false)}>
			<form
				class="mt-2 flex gap-2"
				onsubmit={(event) => {
					event.preventDefault();
					void searchFavorites();
				}}
			>
				<label class="sr-only" for="favorite-track-search">{tr('collection.search')}</label>
				<input
					id="favorite-track-search"
					bind:value={favoriteQuery}
					placeholder={tr('collection.searchTrack')}
					class="h-10 min-w-0 flex-1 rounded-lg border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
				/>
				<button
					type="submit"
					disabled={favoriteSearching}
					class="inline-flex items-center gap-1.5 rounded-lg border border-line px-4 text-xs text-muted transition hover:text-ink disabled:opacity-40"
				>
					{#if favoriteSearching}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<Search size={13} />
					{/if}
					{tr('shared.searchAction')}
				</button>
			</form>
			{#if favoriteResults}
				{#if favoriteResults.tracks.length === 0}
					<p class="mt-3 text-sm text-muted">{tr('collection.searchEmpty')}</p>
				{:else}
					<ul class="mt-3 space-y-1">
						{#each favoriteResults.tracks as track (track.id)}
							<li
								class="flex items-center gap-3 rounded-xl border border-line bg-canvas/40 px-3 py-2"
							>
								<span class="min-w-0 flex-1">
									<span dir="auto" class="block truncate text-sm text-ink">{track.title}</span>
									<span class="block truncate text-xs text-muted">
										{track.artist} · {track.album}
									</span>
								</span>
								<button
									type="button"
									disabled={favoriteBusy === track.id}
									onclick={() => void toggleFavoriteTrack(track.id)}
									class={[
										'inline-flex shrink-0 items-center gap-1 rounded-full border px-3 py-1.5 text-xs transition disabled:opacity-40',
										isFavoriteTrack(track.id)
											? 'border-accent/40 text-accent'
											: 'border-line text-muted hover:text-ink'
									]}
								>
									<Heart size={12} fill={isFavoriteTrack(track.id) ? 'currentColor' : 'none'} />
									{isFavoriteTrack(track.id)
										? tr('collection.removeFavorite')
										: tr('library.favorite')}
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			{/if}
		</Modal>
	{/if}
</div>

<style>
	.collection-view {
		--collection-secondary: color-mix(in srgb, var(--native-outline) 58%, transparent);
	}
	.collection-heading {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: 0.45rem;
		margin: 0 0 0.58rem;
	}
	.collection-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.collection-control {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.38rem;
		min-height: 37px;
		padding: 0 0.59rem;
		border: 1px solid var(--collection-secondary);
		border-radius: 0.65rem;
		background: var(--native-body);
		color: var(--native-copy);
		font-size: 0.77rem;
		font-weight: 625;
		white-space: nowrap;
		transition: background 0.16s;
	}
	.collection-control:hover {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.collection-control.collection-primary {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--accent-ink);
	}
	.collection-control.collection-primary:hover {
		background: var(--accent-strong);
	}
	button:focus-visible,
	a:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.tab-count {
		margin-inline-start: 0.3rem;
		font-size: 0.66rem;
		font-variant-numeric: tabular-nums;
		opacity: 0.7;
	}
	.collection-lists {
		margin-top: 0.74rem;
	}
	.detail-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 0.8rem;
		margin-bottom: 0.6rem;
	}
	.detail-cover {
		width: 64px;
		flex-shrink: 0;
	}
	.detail-title {
		min-width: 0;
		flex: 1 1 11rem;
	}
	.detail-title h2 {
		font-family: var(--font-display);
		font-size: clamp(1.11rem, 2.27vw, 1.5rem);
		line-height: 1.11;
		font-weight: 650;
		letter-spacing: -0.036em;
		color: var(--ink);
		overflow-wrap: anywhere;
	}
	.detail-title p {
		margin-top: 0.19rem;
		color: var(--muted);
		font-size: 0.73rem;
		overflow-wrap: anywhere;
		font-variant-numeric: tabular-nums;
	}
	.detail-actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.35rem;
	}
	.collection-more {
		display: grid;
		place-items: center;
		border: 1px solid var(--collection-secondary);
		border-radius: 0.62rem;
		min-height: 37px;
		min-width: 37px;
		background: var(--native-body);
	}
	.collection-note {
		margin-top: 0.74rem;
		color: var(--muted);
		font-size: 0.8rem;
	}
	.collection-empty {
		margin-top: 0.74rem;
		display: grid;
		align-content: center;
		justify-items: start;
		gap: 0.34rem;
		min-height: 126px;
		padding: 0.85rem 1rem;
		border: 1px solid var(--collection-secondary);
		border-radius: 0.78rem;
		background: var(--surface);
	}
	.collection-empty :global(svg) {
		color: var(--native-mint);
	}
	.collection-empty .collection-primary :global(svg) {
		color: currentColor;
	}
	.collection-empty h2 {
		color: var(--ink);
		font-size: 0.98rem;
		font-weight: 650;
	}
	.collection-empty p {
		color: var(--muted);
		font-size: 0.77rem;
	}
	.collection-empty button {
		margin-top: 0.21rem;
	}
	.block {
		margin-top: 1.1rem;
	}
	.block-head {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
		margin-bottom: 0.55rem;
	}
	.block-head h2 {
		color: var(--ink);
		font-family: var(--font-display);
		font-size: 1.05rem;
		font-weight: 650;
	}
	.block-head small {
		color: var(--muted);
		font-size: 0.7rem;
		font-variant-numeric: tabular-nums;
	}
	.block-head button {
		margin-inline-start: auto;
		color: var(--native-mint);
		font-size: 0.76rem;
		font-weight: 600;
	}
	.cards {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
		gap: 0.6rem;
	}
	.cards > div {
		position: relative;
		min-width: 0;
	}
	.heart {
		position: absolute;
		top: 0.45rem;
		inset-inline-start: 0.45rem;
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: 999px;
		background: var(--surface);
		color: var(--native-mint);
	}
	.artist-card {
		background: color-mix(in srgb, var(--native-mint) 8%, var(--native-body));
		text-align: center;
	}
	.artist-card a {
		display: grid;
		justify-items: center;
		gap: 0.2rem;
		padding: 0.7rem 0.5rem;
		border: 1px solid var(--collection-secondary);
		border-radius: 0.78rem;
		background: var(--surface);
		text-align: center;
	}
	.artist-card a:hover {
		background: var(--surface-raised);
	}
	.portrait img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.portrait {
		position: relative;
		overflow: hidden;
		display: grid;
		place-items: center;
		width: 72px;
		height: 72px;
		border-radius: 999px;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
		font-size: 1.5rem;
		font-weight: 700;
		text-transform: uppercase;
	}
	.artist-name {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--ink);
		font-size: 0.82rem;
		font-weight: 650;
	}
	.artist-meta {
		color: var(--muted);
		font-size: 0.7rem;
	}
	.favorite-tracks :global(ul) {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		column-gap: 0.8rem;
	}
	.plays {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.3rem 0.8rem;
	}
	.plays li {
		min-width: 0;
	}
	.plays button {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		width: 100%;
		padding: 0.35rem 0.5rem;
		border-radius: 0.65rem;
		text-align: start;
	}
	.plays button:hover {
		background: var(--surface-raised);
	}
	.play-art {
		display: grid;
		flex-shrink: 0;
		place-items: center;
		width: 36px;
		height: 36px;
		overflow: hidden;
		border-radius: 0.4rem;
		background: var(--surface-raised);
		color: var(--muted);
	}
	.play-art img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.play-copy {
		min-width: 0;
		flex: 1;
	}
	.play-copy span {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--muted);
		font-size: 0.72rem;
	}
	.play-copy span:first-child {
		color: var(--ink);
		font-size: 0.82rem;
		font-weight: 600;
	}
	.play-time {
		color: var(--muted);
		font-size: 0.7rem;
		font-variant-numeric: tabular-nums;
	}
	@media (max-width: 1100px), (max-height: 900px) {
		.detail-cover {
			width: 48px;
		}
	}
	@media (max-width: 800px) {
		.favorite-tracks :global(ul),
		.plays {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (max-width: 700px) {
		.detail-cover {
			display: none;
		}
		.detail-actions {
			width: 100%;
		}
		.detail-actions > button {
			flex: 1;
			padding-inline: 0.4rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.collection-control {
			transition: none !important;
		}
	}
</style>
