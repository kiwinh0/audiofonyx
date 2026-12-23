<script lang="ts">
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { AnswerOrder } from '#lib/latest.js';
	import { provideLibraryFavorites } from '#lib/library-favorites.svelte.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import {
		Check,
		ChevronDown,
		ChevronUp,
		Clock,
		Heart,
		ListMusic,
		LoaderCircle,
		Play,
		Plus,
		Search,
		X
	} from '@lucide/svelte';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import TrackList from '#lib/components/TrackList.svelte';
	import {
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
		type Playlist,
		type PlaylistDetail,
		type SearchResults,
		type Starred
	} from '#lib/api/client.js';
	import { formatDurationMs } from '#lib/format.js';
	import { player } from '#lib/player.svelte.js';

	type Tab = 'playlists' | 'favorites' | 'history';

	const tabs = $derived([
		{ id: 'playlists', label: tr('collection.lists') },
		{ id: 'favorites', label: tr('collection.favorites') },
		{ id: 'history', label: tr('collection.history') }
	] as const);
	let tab = $state<Tab>('playlists');
	let collectionLoaded = $state(false);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);

	let playlists = $state<Playlist[]>([]);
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
	let favoriteResults = $state<SearchResults | null>(null);
	let favoriteSearching = $state(false);
	let favoriteBusy = $state<string | null>(null);
	let history = $state<HistoryEntry[]>([]);
	let clearingHistory = $state(false);

	onMount(() => {
		void initialLoad();
	});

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
			const start = requested ? playlists.find((playlist) => playlist.id === requested) : undefined;
			if (requested) tab = 'playlists';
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
		return date.toLocaleString(locale.language, {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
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
		<div class="collection-layout">
			<aside class="collection-inventory" aria-label={tr('collection.inventory')}>
				<div class="collection-inventory-heading">
					<h2>{tr('collection.inventory')}</h2>
					<span>
						{pluralMessage(playlists.length, 'collection.countOne', 'collection.countMany')}
					</span>
				</div>
				<ul class="collection-list">
					{#each playlists as playlist (playlist.id)}
						<li>
							<button
								type="button"
								onclick={() => void selectPlaylist(playlist.id)}
								aria-pressed={playlist.id === selectedId}
							>
								<ListMusic size={16} aria-hidden="true" />
								<span class="collection-list-copy">
									<span dir="auto" class="collection-list-name" title={playlist.name}>
										{playlist.name}
									</span>
									<span class="collection-list-meta">
										{pluralMessage(
											playlist.track_count,
											'library.trackCountOne',
											'library.trackCountMany'
										)}{playlist.track_count > 0
											? ' · ' + formatDurationMs(playlist.duration_ms)
											: ''}
									</span>
								</span>
							</button>
						</li>
					{/each}
				</ul>
			</aside>
			<section class="min-w-0">
				{#if detailLoading}
					<div class="h-96 animate-pulse rounded-panel border border-line bg-surface"></div>
				{:else if detail}
					<div class="collection-detail-card">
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
							<div class="collection-detail-head">
								<div class="collection-detail-title">
									<h2 dir="auto">{detail.name}</h2>
									{#if detail.description}<p dir="auto" class="collection-detail-description">
											{detail.description}
										</p>{/if}
									<p class="collection-detail-count">
										{pluralMessage(
											detail.entries.length,
											'library.trackCountOne',
											'library.trackCountMany'
										)}
										{#if detail.entries.length > 0}<span aria-hidden="true">
												·
											</span>{formatDurationMs(detail.duration_ms)}{/if}
									</p>
								</div>
								<div class="collection-actions" role="group" aria-label={tr('collection.actions')}>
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
						<div class="collection-entries">
							{#if detail.entries.length === 0}
								<p class="collection-empty-list">
									{tr('collection.noTracks')}
								</p>
							{:else}
								<ul class="divide-y divide-line/70">
									{#each detail.entries as entry, index (entry.entry_id)}
										<li class="flex items-center gap-3 py-2">
											<button
												type="button"
												onclick={() => playPlaylist(index)}
												aria-label={tr('collection.playTrack', {
													title: entry.track.title,
													artist: entry.track.artist
												})}
												class="grid size-9 shrink-0 place-items-center rounded-full border border-line text-faint transition hover:border-accent/50 hover:text-accent"
											>
												<Play size={14} fill="currentColor" />
											</button>
											<span class="min-w-0 flex-1">
												<span dir="auto" class="block truncate text-sm font-medium text-ink">
													{entry.track.title}
												</span>
												<span class="block truncate text-xs text-muted">
													{entry.track.artist} · {entry.track.album}
												</span>
											</span>
											<span class="hidden text-xs text-faint tabular-nums sm:block">
												{formatDurationMs(entry.track.duration_ms)}
											</span>
											<span class="flex shrink-0 items-center gap-0.5">
												<button
													type="button"
													disabled={index === 0 || reorderingEntry !== null}
													onclick={() => void moveEntry(index, -1)}
													aria-label={tr('collection.up', { title: entry.track.title })}
													class="grid size-7 place-items-center rounded-full text-faint transition hover:bg-accent/10 hover:text-accent disabled:opacity-25"
												>
													<ChevronUp size={14} />
												</button>
												<button
													type="button"
													disabled={index === detail.entries.length - 1 || reorderingEntry !== null}
													onclick={() => void moveEntry(index, 1)}
													aria-label={tr('collection.down', { title: entry.track.title })}
													class="grid size-7 place-items-center rounded-full text-faint transition hover:bg-accent/10 hover:text-accent disabled:opacity-25"
												>
													<ChevronDown size={14} />
												</button>
											</span>
											<button
												type="button"
												disabled={removingEntry === entry.entry_id || reorderingEntry !== null}
												onclick={() => void removeEntry(entry.entry_id)}
												aria-label={tr('collection.remove', { title: entry.track.title })}
												class="grid size-8 shrink-0 place-items-center rounded-full text-faint transition hover:bg-danger/10 hover:text-danger disabled:opacity-40"
											>
												{#if removingEntry === entry.entry_id}
													<LoaderCircle class="animate-spin" size={14} />
												{:else}
													<X size={14} />
												{/if}
											</button>
										</li>
									{/each}
								</ul>
							{/if}
						</div>
					</div>
				{:else}
					<p
						class="rounded-panel border border-dashed border-line-strong bg-surface px-5 py-12 text-center text-sm text-muted"
					>
						{tr('collection.pick')}
					</p>
				{/if}
			</section>
		</div>
	{:else if tab === 'favorites'}
		<div class="mt-6 grid gap-5">
			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex items-center gap-2">
					<Heart size={18} class="text-accent" />
					<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
						{tr('collection.favorites')}
					</h2>
				</div>

				{#if starred.tracks.length === 0 && starred.albums.length === 0 && starred.artists.length === 0}
					<p
						class="mt-5 rounded-xl border border-dashed border-line-strong px-4 py-8 text-center text-sm text-muted"
					>
						{tr('collection.noFavorites')}
					</p>
				{:else}
					{#if starred.tracks.length > 0}
						<div class="mt-5">
							<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
								{tr('collection.tracks')}
							</p>
							<div class="mt-2">
								<TrackList
									tracks={starred.tracks}
									showAlbum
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
						</div>
					{/if}
					{#if starred.albums.length > 0}
						<div class="mt-6">
							<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
								{tr('collection.albums')}
							</p>
							<div class="mt-2 grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-5">
								{#each starred.albums as album (album.id)}
									<div>
										<AlbumCard {album} onRemoved={() => void reloadFavorites()} />
										<button
											type="button"
											disabled={favoriteBusy === album.id}
											onclick={() => void removeFavoriteAlbum(album.id)}
											class="mt-1 inline-flex items-center gap-1 rounded-lg px-2 py-1 text-[11px] text-faint transition hover:text-danger"
										>
											<X size={11} />
											{tr('collection.removeFavorite')}
										</button>
									</div>
								{/each}
							</div>
						</div>
					{/if}
					{#if starred.artists.length > 0}
						<div class="mt-6">
							<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
								{tr('collection.artists')}
							</p>
							<div class="mt-2 flex flex-wrap gap-2">
								{#each starred.artists as artist (artist.id)}
									<span
										dir="auto"
										class="inline-flex items-center gap-2 rounded-lg border border-line px-3 py-1.5 text-sm text-ink"
									>
										{artist.name}
										<span class="text-xs text-faint">{artist.track_count}</span>
										<button
											type="button"
											disabled={favoriteBusy === artist.id}
											aria-label={tr('collection.unfavoriteName', { name: artist.name })}
											onclick={() => void removeFavoriteArtist(artist.id)}
											class="text-faint transition hover:text-danger"
										>
											<X size={12} />
										</button>
									</span>
								{/each}
							</div>
						</div>
					{/if}
				{/if}
			</section>

			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
					{tr('collection.favoriteTracks')}
				</p>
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
			</section>
		</div>
	{:else}
		<section class="mt-6 rounded-panel border border-line bg-surface p-5 sm:p-6">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<div class="flex items-center gap-2">
					<Clock size={18} class="text-accent" />
					<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
						{tr('collection.history')}
					</h2>
				</div>
				{#if history.length > 0}
					<button
						type="button"
						disabled={clearingHistory}
						onclick={() => void clearAllHistory()}
						class="inline-flex items-center gap-1.5 rounded-lg border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
					>
						{clearingHistory ? tr('collection.clearing') : tr('collection.clearHistory')}
					</button>
				{/if}
			</div>
			<p class="mt-1 text-sm text-muted">
				{tr('collection.historyHelp')}
			</p>
			{#if history.length === 0}
				<p
					class="mt-5 rounded-xl border border-dashed border-line-strong px-4 py-8 text-center text-sm text-muted"
				>
					{tr('collection.historyEmpty')}
				</p>
			{:else}
				<ul class="mt-4 divide-y divide-line/70">
					{#each history as entry, index (entry.id)}
						<li>
							<button
								type="button"
								onclick={() => playHistory(index)}
								class="group flex w-full items-center gap-3 rounded-xl px-2 py-3 text-start transition hover:bg-surface-raised/70"
							>
								<span
									class="grid size-9 shrink-0 place-items-center rounded-full border border-line text-faint transition group-hover:border-accent/50 group-hover:text-accent"
								>
									<Play size={14} fill="currentColor" />
								</span>
								<span class="min-w-0 flex-1">
									<span dir="auto" class="block truncate text-sm font-medium text-ink">
										{entry.track.title}
									</span>
									<span class="block truncate text-xs text-muted">
										{entry.track.artist} · {entry.track.album}
									</span>
								</span>
								<span class="hidden text-xs text-faint sm:block">
									{formatPlayed(entry.played_at)}
								</span>
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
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
	.collection-control:focus-visible,
	.collection-list button:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.collection-layout {
		display: grid;
		grid-template-columns: minmax(155px, 0.32fr) minmax(0, 1fr);
		gap: 0.67rem;
		margin-top: 0.74rem;
		align-items: start;
	}
	.collection-inventory,
	.collection-detail-card,
	.collection-empty {
		border: 1px solid var(--collection-secondary);
		border-radius: 0.78rem;
		background: var(--surface);
		padding: 0.66rem;
	}
	.collection-inventory-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.28rem;
		padding: 0.18rem 0.24rem 0.41rem;
	}
	.collection-inventory-heading h2 {
		color: var(--ink);
		font-size: 0.79rem;
		font-weight: 660;
	}
	.collection-inventory-heading span {
		color: var(--muted);
		font-size: 0.65rem;
		font-variant-numeric: tabular-nums;
	}
	.collection-list {
		display: grid;
		gap: 0.15rem;
		list-style: none;
		padding: 0.13rem;
		margin: 0;
		max-height: min(44vh, 24rem);
		overflow: auto;
	}
	.collection-list button {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		width: 100%;
		min-width: 0;
		text-align: start;
		border-radius: 0.53rem;
		padding: 0.41rem 0.36rem;
		color: var(--ink);
	}
	.collection-list button:hover {
		background: var(--surface-raised);
	}
	.collection-list button[aria-pressed='true'] {
		color: var(--native-on-mint);
		background: var(--native-mint-low);
	}
	.collection-list button :global(svg) {
		color: var(--native-mint);
		flex-shrink: 0;
	}
	.collection-list-copy {
		min-width: 0;
	}
	.collection-list-name,
	.collection-list-meta {
		display: block;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.collection-list-name {
		font-size: 0.76rem;
		font-weight: 640;
	}
	.collection-list-meta {
		font-size: 0.64rem;
		opacity: 0.72;
		margin-top: 0.13rem;
	}
	.collection-detail-card {
		padding: clamp(0.65rem, 1.3vw, 1.1rem);
	}
	.collection-detail-head {
		display: flex;
		align-items: start;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.46rem 0.8rem;
	}
	.collection-detail-title {
		min-width: 0;
		flex: 1 1 11rem;
	}
	.collection-detail-title h2 {
		font-family: var(--font-display);
		font-size: clamp(1.11rem, 2.27vw, 1.63rem);
		line-height: 1.11;
		font-weight: 650;
		letter-spacing: -0.036em;
		color: var(--ink);
		overflow-wrap: anywhere;
	}
	.collection-detail-description {
		color: var(--muted);
		font-size: 0.76rem;
		margin-top: 0.19rem;
		overflow-wrap: anywhere;
	}
	.collection-detail-count {
		color: var(--muted);
		font-size: 0.68rem;
		margin-top: 0.26rem;
		font-variant-numeric: tabular-nums;
	}
	.collection-actions {
		display: flex;
		align-items: center;
		gap: 0.35rem;
		flex-wrap: wrap;
		min-width: 0;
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
	.collection-more :global(button:focus-visible) {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.collection-empty {
		margin-top: 0.74rem;
		display: grid;
		align-content: center;
		justify-items: start;
		gap: 0.34rem;
		min-height: 126px;
		padding: 0.85rem 1rem;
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
	.collection-entries {
		margin-top: 0.6rem;
		padding-top: 0.45rem;
		border-top: 1px solid var(--line);
	}
	.collection-empty-list {
		padding: 0.49rem 0;
		color: var(--muted);
		font-size: 0.78rem;
	}
	@media (max-width: 740px) {
		.collection-layout {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.56rem;
		}
		.collection-inventory {
			padding: 0.51rem;
		}
		.collection-list {
			max-height: 10.4rem;
		}
		.collection-detail-title {
			flex-basis: 100%;
		}
	}
	@media (max-width: 420px) {
		.collection-control {
			min-height: 36px;
			padding: 0 0.46rem;
			font-size: 0.73rem;
		}
		.collection-detail-head {
			row-gap: 0.52rem;
		}
		.collection-actions {
			gap: 0.24rem;
		}
		.collection-more {
			min-height: 36px;
			min-width: 34px;
		}
		.collection-detail-description {
			font-size: 0.73rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.collection-control {
			transition: none !important;
		}
	}
</style>
