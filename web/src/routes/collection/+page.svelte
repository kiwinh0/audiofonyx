<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import {
		Check,
		ChevronDown,
		ChevronUp,
		Clock,
		Download,
		Heart,
		ListMusic,
		LoaderCircle,
		Pencil,
		Play,
		Plus,
		Search,
		X
	} from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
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

	let tab = $state<Tab>('playlists');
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

	let starred = $state<Starred>({ tracks: [], albums: [], artists: [] });
	let favoriteQuery = $state('');
	let favoriteResults = $state<SearchResults | null>(null);
	let favoriteSearching = $state(false);
	let favoriteBusy = $state<string | null>(null);
	let history = $state<HistoryEntry[]>([]);
	let clearingHistory = $state(false);
	let favoriteCount = $derived(
		starred.tracks.length + starred.albums.length + starred.artists.length
	);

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
			const requested = page.url.searchParams.get('playlist');
			const start = playlists.find((playlist) => playlist.id === requested) ?? playlists[0];
			if (requested) tab = 'playlists';
			if (start) await selectPlaylist(start.id);
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo cargar tu colección.');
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
			error = errorMessage(cause, 'No se pudo actualizar la sección.');
		}
	}

	async function refreshPlaylistList() {
		playlists = (await getPlaylists()).playlists;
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
		try {
			detail = await getPlaylist(id);
			editName = detail.name;
			editDescription = detail.description;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo abrir la playlist.');
		} finally {
			detailLoading = false;
		}
	}

	async function createNewPlaylist() {
		const name = newName.trim();
		playlistError = null;
		notice = null;
		if (!name) {
			playlistError = 'Escribe un nombre para la playlist.';
			return;
		}
		creating = true;
		try {
			const created = await createPlaylist(name, newDescription.trim(), []);
			newName = '';
			newDescription = '';
			selectedId = created.id;
			detail = created;
			editName = created.name;
			editDescription = created.description;
			await refreshPlaylistList();
			playlistModalOpen = false;
			notice = `Playlist «${created.name}» creada.`;
		} catch (cause) {
			playlistError = errorMessage(cause, 'No se pudo crear la playlist.');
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
			error = 'El nombre de la playlist no puede estar vacío.';
			return;
		}
		saving = true;
		error = null;
		notice = null;
		try {
			detail = await updatePlaylist(detail.id, editName.trim(), editDescription.trim());
			editing = false;
			await refreshPlaylistList();
			notice = 'Playlist actualizada.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo guardar la playlist.');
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
		if (!detail) return;
		if (
			!(await askConfirm({
				title: 'Borrar playlist',
				message: `¿Borrar la playlist «${detail.name}»? Las pistas seguirán en tu biblioteca.`,
				confirmLabel: 'Borrar',
				danger: true
			}))
		)
			return;
		deleting = true;
		error = null;
		notice = null;
		try {
			const name = detail.name;
			await deletePlaylist(detail.id);
			detail = null;
			selectedId = null;
			editing = false;
			await refreshPlaylistList();
			if (playlists.length > 0) await selectPlaylist(playlists[0].id);
			notice = `Playlist «${name}» borrada.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo borrar la playlist.');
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
			tracksError = errorMessage(cause, 'La búsqueda falló.');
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
			detail = await addPlaylistTracks(detail.id, [trackId]);
			await refreshPlaylistList();
			notice = 'Pista añadida a la playlist.';
		} catch (cause) {
			tracksError = errorMessage(cause, 'No se pudo añadir la pista.');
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
			detail = await removePlaylistEntry(detail.id, entryId);
			await refreshPlaylistList();
			notice = 'Pista quitada de la playlist.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo quitar la pista.');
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
			detail = await replacePlaylistTracks(
				detail.id,
				reordered.map((entry) => entry.track.id)
			);
			await refreshPlaylistList();
			notice = 'Orden de la playlist guardado.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo guardar el orden de la playlist.');
		} finally {
			reorderingEntry = null;
		}
	}

	async function clearAllHistory() {
		if (
			!(await askConfirm({
				title: 'Vaciar historial',
				message: '¿Vaciar todo el historial de escucha? No se puede deshacer.',
				confirmLabel: 'Vaciar',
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
			notice = `Historial vaciado (${result.cleared} ${result.cleared === 1 ? 'entrada' : 'entradas'}).`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo vaciar el historial.');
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
			error = errorMessage(cause, 'La búsqueda falló.');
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
			await setStarred('track', id, !isFavoriteTrack(id));
			starred = await getStarred();
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo actualizar el favorito.');
		} finally {
			favoriteBusy = null;
		}
	}

	async function removeFavoriteAlbum(id: string) {
		favoriteBusy = id;
		try {
			await setStarred('album', id, false);
			starred = await getStarred();
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo quitar el álbum de favoritos.');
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
			error = errorMessage(cause, 'No se pudo quitar el artista de favoritos.');
		} finally {
			favoriteBusy = null;
		}
	}

	function formatPlayed(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleString('es', {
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

<svelte:head><title>Colección · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1280px]">
	{#snippet headerActions()}
		{#if tab === 'playlists'}
			<button
				type="button"
				onclick={openPlaylistModal}
				class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
			>
				<Plus size={15} />
				Nueva playlist
			</button>
		{/if}
	{/snippet}

	<PageHeader
		kicker="Colección"
		title="Lo que vuelve,"
		accent="vuelve a sonar."
		description="Playlists, favoritos e historial en un solo lugar. Todo vive en tu base de datos local y también sale por OpenSubsonic."
		actions={headerActions}
	>
		<nav
			class="flex w-fit max-w-full flex-wrap gap-1 rounded-full border border-line bg-canvas/40 p-1"
			aria-label="Secciones de la colección"
		>
			<button
				type="button"
				onclick={() => void switchTab('playlists')}
				aria-pressed={tab === 'playlists'}
				class={[
					'inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition sm:px-5',
					tab === 'playlists' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
				]}
			>
				<ListMusic size={14} />
				Playlists
				<span class="font-mono text-[9px] opacity-60">{playlists.length}</span>
			</button>
			<button
				type="button"
				onclick={() => void switchTab('favorites')}
				aria-pressed={tab === 'favorites'}
				class={[
					'inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition sm:px-5',
					tab === 'favorites' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
				]}
			>
				<Heart size={14} />
				Favoritos
				<span class="font-mono text-[9px] opacity-60">{favoriteCount}</span>
			</button>
			<button
				type="button"
				onclick={() => void switchTab('history')}
				aria-pressed={tab === 'history'}
				class={[
					'inline-flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition sm:px-5',
					tab === 'history' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
				]}
			>
				<Clock size={14} />
				Historial
				<span class="font-mono text-[9px] opacity-60">{history.length}</span>
			</button>
		</nav>
	</PageHeader>

	{#if playlistModalOpen}
		<Modal
			title="Nueva playlist"
			description="Ponle un nombre; podrás añadir pistas justo después."
			onclose={closePlaylistModal}
		>
			{#snippet footer()}
				<button
					type="button"
					onclick={closePlaylistModal}
					disabled={creating}
					class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
				>
					Cancelar
				</button>
				<button
					type="submit"
					form="new-playlist-form"
					disabled={creating}
					class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:opacity-40"
				>
					{#if creating}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<Plus size={14} />
					{/if}
					Crear playlist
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
					<label for="playlist-name" class="text-xs font-medium text-muted">Nombre</label>
					<input
						id="playlist-name"
						bind:value={newName}
						placeholder="p. ej. Favoritas de domingo"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
				</div>
				<div>
					<label for="playlist-description" class="text-xs font-medium text-muted">
						Descripción <span class="font-normal text-faint">(opcional)</span>
					</label>
					<input
						id="playlist-description"
						bind:value={newDescription}
						placeholder="Para qué momento es…"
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
			title="Añadir pistas"
			description={`Busca en tu biblioteca y añade a «${detail.name}».`}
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
				<label class="sr-only" for="playlist-track-search">Buscar pistas</label>
				<input
					id="playlist-track-search"
					bind:value={searchQuery}
					placeholder="Título, artista o álbum…"
					class="h-11 min-w-0 flex-1 rounded-full border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
				/>
				<button
					type="submit"
					disabled={searching}
					class="inline-flex h-11 items-center gap-1.5 rounded-full border border-line px-4 text-xs text-muted transition hover:text-ink disabled:opacity-40"
				>
					{#if searching}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<Search size={13} />
					{/if}
					Buscar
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
						Sin pistas para esa búsqueda.
					</p>
				{:else}
					<ul class="mt-4 space-y-1">
						{#each searchResults.tracks as track (track.id)}
							<li
								class="flex items-center gap-3 rounded-xl border border-line bg-canvas/40 px-3 py-2"
							>
								<span class="min-w-0 flex-1">
									<span class="block truncate text-sm text-ink">{track.title}</span>
									<span class="block truncate text-xs text-muted">
										{track.artist} · {track.album}
									</span>
								</span>
								<button
									type="button"
									disabled={addingId === track.id}
									onclick={() => void addTrack(track.id)}
									class="inline-flex shrink-0 items-center gap-1 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
								>
									<Plus size={12} /> Añadir
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			{:else}
				<p
					class="mt-4 rounded-2xl border border-dashed border-line-strong px-4 py-7 text-center text-sm text-muted"
				>
					Escribe un título, artista o álbum para ver resultados.
				</p>
			{/if}
			{#snippet footer()}
				<button
					type="button"
					onclick={closeTracksModal}
					class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink"
				>
					Cerrar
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
	{:else if tab === 'playlists'}
		<div class="mt-6 grid gap-5 xl:grid-cols-[290px_minmax(0,1fr)]">
			<aside class="h-fit space-y-4">
				<div class="rounded-panel border border-line bg-surface p-3">
					<div class="flex items-center justify-between px-2 py-2">
						<p class="font-mono text-[9px] font-medium tracking-[0.18em] text-faint uppercase">
							Tus playlists
						</p>
						<span class="text-[11px] text-faint">{playlists.length}</span>
					</div>
					{#if playlists.length === 0}
						<p class="px-2 pb-2 text-sm text-muted">
							Aún no tienes ninguna. Crea la primera con «Nueva playlist».
						</p>
					{:else}
						<ul class="space-y-1">
							{#each playlists as playlist (playlist.id)}
								<li>
									<button
										type="button"
										onclick={() => void selectPlaylist(playlist.id)}
										aria-pressed={playlist.id === selectedId}
										class={[
											'flex w-full items-center justify-between gap-3 rounded-xl px-3 py-2 text-left transition',
											playlist.id === selectedId
												? 'bg-accent/10 text-ink'
												: 'text-muted hover:bg-surface-raised hover:text-ink'
										]}
									>
										<span class="min-w-0">
											<span class="block truncate text-sm font-medium">{playlist.name}</span>
											<span class="block text-[11px] text-faint">
												{playlist.track_count} pistas · {formatDurationMs(playlist.duration_ms)}
											</span>
										</span>
									</button>
								</li>
							{/each}
						</ul>
					{/if}
				</div>
			</aside>

			<section class="min-w-0">
				{#if detailLoading}
					<div class="h-96 animate-pulse rounded-panel border border-line bg-surface"></div>
				{:else if detail}
					<div class="rounded-panel border border-line bg-surface p-5 sm:p-6">
						{#if editing}
							<form
								class="grid gap-3"
								onsubmit={(event) => {
									event.preventDefault();
									void saveEdit();
								}}
							>
								<label class="text-xs text-muted" for="edit-playlist-name">Nombre</label>
								<input
									id="edit-playlist-name"
									bind:value={editName}
									class="h-10 rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
								/>
								<label class="text-xs text-muted" for="edit-playlist-description">
									Descripción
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
										class="inline-flex items-center gap-1.5 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink disabled:opacity-40"
									>
										<Check size={13} /> Guardar
									</button>
									<button
										type="button"
										onclick={() => (editing = false)}
										class="rounded-full border border-line px-4 py-2 text-xs text-muted"
									>
										Cancelar
									</button>
								</div>
							</form>
						{:else}
							<div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
								<div class="min-w-0">
									<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
										{detail.name}
									</h2>
									<p class="mt-1 text-sm text-muted">
										{detail.description || 'Sin descripción'}
									</p>
									<p class="mt-2 text-xs text-faint">
										{detail.entries.length} pistas · {formatDurationMs(detail.duration_ms)}
									</p>
								</div>
								<div class="flex shrink-0 flex-wrap items-center gap-2">
									<button
										type="button"
										disabled={detail.entries.length === 0}
										onclick={() => playPlaylist(0)}
										class="inline-flex items-center gap-1.5 rounded-full bg-accent px-3.5 py-2 text-xs font-semibold text-accent-ink disabled:opacity-40"
									>
										<Play size={13} /> Reproducir
									</button>
									<button
										type="button"
										onclick={openTracksModal}
										class="inline-flex items-center gap-1.5 rounded-full border border-line-strong px-3 py-2 text-xs text-ink transition hover:border-accent/40 hover:text-accent"
									>
										<Plus size={13} /> Añadir pistas
									</button>
									<button
										type="button"
										onclick={() => (editing = true)}
										class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-2 text-xs text-muted transition hover:text-ink"
									>
										<Pencil size={13} /> Editar
									</button>
									<button
										type="button"
										onclick={() => {
											if (detail) downloadPlaylist(detail.id);
										}}
										class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-2 text-xs text-muted transition hover:text-ink"
									>
										<Download size={13} /> Exportar M3U
									</button>
									<button
										type="button"
										disabled={deleting}
										onclick={() => void deleteCurrent()}
										class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-2 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
									>
										<X size={13} /> Borrar
									</button>
								</div>
							</div>
						{/if}
						<div class="mt-6 border-t border-line pt-5">
							{#if detail.entries.length === 0}
								<p
									class="rounded-xl border border-dashed border-line-strong px-4 py-8 text-center text-sm text-muted"
								>
									Esta playlist está vacía. Usa «Añadir pistas» para empezar.
								</p>
							{:else}
								<ul class="divide-y divide-line/70">
									{#each detail.entries as entry, index (entry.entry_id)}
										<li class="flex items-center gap-3 py-2">
											<button
												type="button"
												onclick={() => playPlaylist(index)}
												aria-label={`Reproducir ${entry.track.title} — ${entry.track.artist}`}
												class="grid size-9 shrink-0 place-items-center rounded-full border border-line text-faint transition hover:border-accent/50 hover:text-accent"
											>
												<Play size={14} fill="currentColor" />
											</button>
											<span class="min-w-0 flex-1">
												<span class="block truncate text-sm font-medium text-ink">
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
													aria-label={`Subir ${entry.track.title} en la playlist`}
													class="grid size-7 place-items-center rounded-full text-faint transition hover:bg-accent/10 hover:text-accent disabled:opacity-25"
												>
													<ChevronUp size={14} />
												</button>
												<button
													type="button"
													disabled={index === detail.entries.length - 1 || reorderingEntry !== null}
													onclick={() => void moveEntry(index, 1)}
													aria-label={`Bajar ${entry.track.title} en la playlist`}
													class="grid size-7 place-items-center rounded-full text-faint transition hover:bg-accent/10 hover:text-accent disabled:opacity-25"
												>
													<ChevronDown size={14} />
												</button>
											</span>
											<button
												type="button"
												disabled={removingEntry === entry.entry_id || reorderingEntry !== null}
												onclick={() => void removeEntry(entry.entry_id)}
												aria-label={`Quitar ${entry.track.title} de la playlist`}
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
						Elige una playlist o crea una nueva.
					</p>
				{/if}
			</section>
		</div>
	{:else if tab === 'favorites'}
		<div class="mt-6 grid gap-5">
			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex items-center gap-2">
					<Heart size={18} class="text-accent" />
					<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">Favoritos</h2>
				</div>
				<p class="mt-1 text-sm text-muted">
					Las pistas, álbumes y artistas que has marcado. También aparecen en clientes OpenSubsonic
					compatibles.
				</p>
				{#if starred.tracks.length === 0 && starred.albums.length === 0 && starred.artists.length === 0}
					<p
						class="mt-5 rounded-xl border border-dashed border-line-strong px-4 py-8 text-center text-sm text-muted"
					>
						No tienes favoritos todavía. Marca una pista abajo para empezar.
					</p>
				{:else}
					{#if starred.tracks.length > 0}
						<div class="mt-5">
							<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">Pistas</p>
							<div class="mt-2">
								<TrackList tracks={starred.tracks} showAlbum />
							</div>
						</div>
					{/if}
					{#if starred.albums.length > 0}
						<div class="mt-6">
							<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">Álbumes</p>
							<div class="mt-2 grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-5">
								{#each starred.albums as album (album.id)}
									<div>
										<AlbumCard {album} />
										<button
											type="button"
											disabled={favoriteBusy === album.id}
											onclick={() => void removeFavoriteAlbum(album.id)}
											class="mt-1 inline-flex items-center gap-1 rounded-full px-2 py-1 text-[11px] text-faint transition hover:text-danger"
										>
											<X size={11} /> Quitar favorito
										</button>
									</div>
								{/each}
							</div>
						</div>
					{/if}
					{#if starred.artists.length > 0}
						<div class="mt-6">
							<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">Artistas</p>
							<div class="mt-2 flex flex-wrap gap-2">
								{#each starred.artists as artist (artist.id)}
									<span
										class="inline-flex items-center gap-2 rounded-full border border-line px-3 py-1.5 text-sm text-ink"
									>
										{artist.name}
										<span class="text-xs text-faint">{artist.track_count}</span>
										<button
											type="button"
											disabled={favoriteBusy === artist.id}
											aria-label={`Quitar ${artist.name} de favoritos`}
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
					Marcar pistas como favoritas
				</p>
				<form
					class="mt-2 flex gap-2"
					onsubmit={(event) => {
						event.preventDefault();
						void searchFavorites();
					}}
				>
					<label class="sr-only" for="favorite-track-search">Buscar pistas</label>
					<input
						id="favorite-track-search"
						bind:value={favoriteQuery}
						placeholder="Buscar una pista…"
						class="h-10 min-w-0 flex-1 rounded-full border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
					<button
						type="submit"
						disabled={favoriteSearching}
						class="inline-flex items-center gap-1.5 rounded-full border border-line px-4 text-xs text-muted transition hover:text-ink disabled:opacity-40"
					>
						{#if favoriteSearching}
							<LoaderCircle class="animate-spin" size={13} />
						{:else}
							<Search size={13} />
						{/if}
						Buscar
					</button>
				</form>
				{#if favoriteResults}
					{#if favoriteResults.tracks.length === 0}
						<p class="mt-3 text-sm text-muted">Sin pistas para esa búsqueda.</p>
					{:else}
						<ul class="mt-3 space-y-1">
							{#each favoriteResults.tracks as track (track.id)}
								<li
									class="flex items-center gap-3 rounded-xl border border-line bg-canvas/40 px-3 py-2"
								>
									<span class="min-w-0 flex-1">
										<span class="block truncate text-sm text-ink">{track.title}</span>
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
										{isFavoriteTrack(track.id) ? 'Favorita' : 'Favorito'}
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
					<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">Historial</h2>
				</div>
				{#if history.length > 0}
					<button
						type="button"
						disabled={clearingHistory}
						onclick={() => void clearAllHistory()}
						class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
					>
						{clearingHistory ? 'Vaciando…' : 'Vaciar historial'}
					</button>
				{/if}
			</div>
			<p class="mt-1 text-sm text-muted">
				Las últimas pistas que han sonado en este servidor, con la hora de inicio.
			</p>
			{#if history.length === 0}
				<p
					class="mt-5 rounded-xl border border-dashed border-line-strong px-4 py-8 text-center text-sm text-muted"
				>
					Todavía no hay reproducciones registradas. Pon algo en el player y vuelve aquí.
				</p>
			{:else}
				<ul class="mt-4 divide-y divide-line/70">
					{#each history as entry, index (entry.id)}
						<li>
							<button
								type="button"
								onclick={() => playHistory(index)}
								class="group flex w-full items-center gap-3 rounded-xl px-2 py-3 text-left transition hover:bg-surface-raised/70"
							>
								<span
									class="grid size-9 shrink-0 place-items-center rounded-full border border-line text-faint transition group-hover:border-accent/50 group-hover:text-accent"
								>
									<Play size={14} fill="currentColor" />
								</span>
								<span class="min-w-0 flex-1">
									<span class="block truncate text-sm font-medium text-ink">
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
