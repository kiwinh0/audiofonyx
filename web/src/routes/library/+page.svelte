<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import {
		CircleCheck,
		CircleX,
		LoaderCircle,
		RefreshCw,
		Search,
		SlidersHorizontal,
		X
	} from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import LibraryPicker from '#lib/components/LibraryPicker.svelte';
	import TrackList from '#lib/components/TrackList.svelte';
	import {
		getAlbums,
		getArtists,
		getLibraryFacets,
		getLibrarySettings,
		getLibraryStats,
		getScanStatus,
		getTracks,
		removeTrackFromLibrary,
		searchLibrary,
		setStarred,
		startScan,
		trackCoverUrl,
		type Album,
		type Artist,
		type LibraryDirectory,
		type LibraryFacets,
		type LibraryStats,
		type ScanStatus,
		type SearchResults,
		type Track
	} from '#lib/api/client.js';
	import { player } from '#lib/player.svelte.js';
	import { formatCount } from '#lib/format.js';
	import { localArtistArtwork } from '#lib/library-presentation.js';

	let loading = $state(true);
	let error = $state<string | null>(null);
	let stats = $state<LibraryStats>({ tracks: 0, albums: 0, artists: 0 });
	let hasStats = $state(false);
	let artists = $state<Artist[]>([]);
	let artistArtwork = $state<Record<string, { trackId: string; album: string }>>({});
	let artworkFailed = $state<Record<string, boolean>>({});
	let artistOptions = $derived([
		{ value: '', label: 'Todos los artistas' },
		...artists.map((artist) => ({ value: artist.id, label: artist.name }))
	]);
	let selecting = $state(false);
	let selectedIds = $state<string[]>([]);
	let filtersOpen = $state(false);
	let albums = $state<Album[]>([]);
	let tracks = $state<Track[]>([]);
	let facets = $state<LibraryFacets>({ genres: [], years: [] });
	let selectedArtist = $state<Artist | null>(null);
	let view = $state<'artists' | 'albums' | 'tracks'>('albums');
	let genreFilter = $state('');
	let yearFilter = $state('');
	let activeFilterCount = $derived(
		(genreFilter ? 1 : 0) + (yearFilter ? 1 : 0) + (selectedArtist ? 1 : 0)
	);
	let sort = $state('artist');
	let browseLoading = $state(false);
	let directories = $state<LibraryDirectory[]>([]);

	let scan = $state<ScanStatus | null>(null);
	let scanning = $state(false);
	let pollHandle: ReturnType<typeof setInterval> | undefined;

	let query = $state(page.url.searchParams.get('q') ?? '');
	let searching = $state(false);
	let search = $state<SearchResults | null>(null);
	let searchError = $state<string | null>(null);

	let sortOptions = $derived(
		view === 'albums'
			? [
					{ value: 'artist', label: 'Artista' },
					{ value: 'title', label: 'Título' },
					{ value: 'year', label: 'Año' },
					{ value: 'tracks', label: 'Pistas' }
				]
			: [
					{ value: 'artist', label: 'Artista' },
					{ value: 'title', label: 'Título' },
					{ value: 'album', label: 'Álbum' },
					{ value: 'year', label: 'Año' },
					{ value: 'recent', label: 'Recientes' },
					{ value: 'duration', label: 'Duración' }
				]
	);

	onMount(() => {
		void loadLibrary();
		if (query.trim()) void runSearch();
		return () => {
			if (pollHandle) clearInterval(pollHandle);
		};
	});

	async function loadLibrary() {
		loading = true;
		error = null;
		try {
			const [
				statsResult,
				artistsResult,
				albumsResult,
				settingsResult,
				scanResult,
				facetsResult,
				tracksResult
			] = await Promise.all([
				getLibraryStats(),
				getArtists(),
				getAlbums({ limit: 120 }),
				getLibrarySettings(),
				getScanStatus(),
				getLibraryFacets(),
				getTracks({ limit: 300 })
			]);
			stats = statsResult;
			hasStats = true;
			artists = artistsResult.artists;
			albums = albumsResult.albums;
			tracks = tracksResult.tracks;
			artistArtwork = localArtistArtwork(tracksResult.tracks);
			facets = facetsResult;
			directories = settingsResult.directories;
			scan = scanResult;
			selectedArtist = null;
			const requestedArtist = page.url.searchParams.get('artist');
			if (requestedArtist) {
				const found = artistsResult.artists.find((artist) => artist.id === requestedArtist);
				if (found) {
					selectedArtist = found;
					const [artistAlbums, artistTracks] = await Promise.all([
						getAlbums({ limit: 120, artistId: found.id }),
						getTracks({ limit: 300, artistId: found.id })
					]);
					albums = artistAlbums.albums;
					tracks = artistTracks.tracks;
				}
			}
			if (scanResult.state === 'running') {
				scanning = true;
				pollScan();
			}
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudo cargar la biblioteca.';
		} finally {
			loading = false;
		}
	}

	async function refreshBrowse() {
		browseLoading = true;
		error = null;
		try {
			const [statsResult, artistsResult, albumsResult, tracksResult, facetsResult] =
				await Promise.all([
					getLibraryStats(),
					getArtists(),
					getAlbums({
						limit: 120,
						artistId: selectedArtist?.id,
						genre: genreFilter || undefined,
						year: yearFilter || undefined,
						sort: view === 'albums' ? sort : 'artist'
					}),
					getTracks({
						limit: 300,
						artistId: selectedArtist?.id,
						genre: genreFilter || undefined,
						year: yearFilter || undefined,
						sort: view === 'tracks' ? sort : 'artist'
					}),
					getLibraryFacets()
				]);
			stats = statsResult;
			hasStats = true;
			artists = artistsResult.artists;
			albums = albumsResult.albums;
			tracks = tracksResult.tracks;
			if (!selectedArtist && !genreFilter && !yearFilter) {
				artistArtwork = localArtistArtwork(tracksResult.tracks);
			}
			facets = facetsResult;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudieron cargar los filtros.';
		} finally {
			browseLoading = false;
		}
	}

	function chooseView(next: 'artists' | 'albums' | 'tracks') {
		if (view === next) return;
		view = next;
		sort = 'artist';
		if (next === 'artists') {
			selectedArtist = null;
			return;
		}
		void refreshBrowse();
	}

	function chooseGenre(value: string) {
		genreFilter = value;
		void refreshBrowse();
	}

	function chooseYear(value: string) {
		yearFilter = value;
		void refreshBrowse();
	}

	function chooseSort(value: string) {
		sort = value;
		void refreshBrowse();
	}

	function clearAllFilters() {
		genreFilter = '';
		yearFilter = '';
		selectedArtist = null;
		void refreshBrowse();
	}

	async function chooseArtistById(id: string) {
		const found = artists.find((artist) => artist.id === id) ?? null;
		await pickArtist(found);
	}

	function toggleSelect(id: string) {
		if (selectedIds.includes(id)) selectedIds = selectedIds.filter((entry) => entry !== id);
		else selectedIds = [...selectedIds, id];
	}

	function clearSelection() {
		selectedIds = [];
		selecting = false;
	}

	function toggleSelecting() {
		selecting = !selecting;
		if (!selecting) selectedIds = [];
	}

	function bulkQueue() {
		const chosen = tracks.filter((track) => selectedIds.includes(track.id));
		if (chosen.length > 0) player.addToQueue(chosen);
		clearSelection();
	}

	async function bulkFavorite() {
		for (const id of selectedIds) {
			await setStarred('track', id, true).catch(() => {});
		}
		clearSelection();
	}

	async function bulkRemove(deleteFiles: boolean) {
		const count = selectedIds.length;
		if (count === 0) return;
		const message = deleteFiles
			? `¿Eliminar ${count} pistas del disco? No se podrá recuperar.`
			: `¿Quitar ${count} pistas de la biblioteca? Los archivos se conservan.`;
		const confirmed = await askConfirm({
			title: deleteFiles ? 'Eliminar del disco' : 'Quitar de la biblioteca',
			message,
			confirmLabel: deleteFiles ? 'Eliminar' : 'Quitar',
			danger: deleteFiles
		});
		if (!confirmed) return;
		error = null;
		try {
			for (const id of selectedIds) await removeTrackFromLibrary(id, deleteFiles);
			clearSelection();
			await refreshBrowse();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudieron quitar las pistas.';
		}
	}

	function pollScan() {
		if (pollHandle) clearInterval(pollHandle);
		pollHandle = setInterval(() => void tickScan(), 700);
	}

	async function tickScan() {
		try {
			const status = await getScanStatus();
			scan = status;
			if (status.state !== 'running') {
				if (pollHandle) clearInterval(pollHandle);
				pollHandle = undefined;
				scanning = false;
				selectedArtist = null;
				await refreshBrowse();
			}
		} catch {
			if (pollHandle) clearInterval(pollHandle);
			pollHandle = undefined;
			scanning = false;
		}
	}

	async function beginScan() {
		if (!directories.length) return;
		try {
			scanning = true;
			scan = await startScan();
			if (scan.state === 'running') pollScan();
		} catch (cause) {
			if (cause instanceof Error && cause.message.toLowerCase().includes('already running')) {
				scan = await getScanStatus();
				scanning = true;
				pollScan();
				return;
			}
			scanning = false;
			error = cause instanceof Error ? cause.message : 'No se pudo iniciar el escaneo.';
		}
	}

	async function pickArtist(artist: Artist | null) {
		selectedArtist = artist;
		await refreshBrowse();
	}

	async function runSearch() {
		const q = query.trim();
		if (!q) {
			search = null;
			searchError = null;
			return;
		}
		searching = true;
		searchError = null;
		try {
			search = await searchLibrary(q, { limit: 30 });
		} catch (cause) {
			searchError = cause instanceof Error ? cause.message : 'La búsqueda falló.';
		} finally {
			searching = false;
		}
	}

	function clearSearch() {
		query = '';
		search = null;
		searchError = null;
	}

	let noSearchResults = $derived(
		search !== null &&
			search.artists.length === 0 &&
			search.albums.length === 0 &&
			search.tracks.length === 0
	);
</script>

<svelte:head><title>Biblioteca · Audiofonyx</title></svelte:head>

<div class="library-page mx-auto max-w-[1480px]">
	<header class="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
		<div class="min-w-0">
			<h1 class="font-display text-4xl font-semibold tracking-[-0.045em] text-ink">Biblioteca</h1>
			{#if hasStats}
				<p class="mt-2 text-sm text-muted" aria-label="Cifras de la biblioteca">
					{formatCount(stats.tracks, 'pista', 'pistas')} ·
					{formatCount(stats.albums, 'álbum', 'álbumes')} ·
					{formatCount(stats.artists, 'artista', 'artistas')}
				</p>
			{/if}
		</div>
		{#if directories.length > 0 || scanning || scan?.state === 'failed'}
			<div class="min-w-0 sm:ml-auto sm:text-right">
				{#if directories.length > 0}
					<button
						type="button"
						onclick={beginScan}
						disabled={scanning || loading}
						class="inline-flex min-h-10 items-center gap-2 rounded-full border border-line px-3 text-xs font-medium text-muted transition-colors hover:border-line-strong hover:text-ink disabled:cursor-not-allowed disabled:opacity-60"
					>
						<RefreshCw size={14} aria-hidden="true" />
						Escanear biblioteca
					</button>
				{/if}
				{#if scan && (scanning || scan.state === 'done' || scan.state === 'failed')}
					<div class="mt-2 max-w-xs text-xs text-muted">
						{#if scanning}
							<p class="inline-flex items-center gap-1.5" role="status">
								<LoaderCircle class="motion-safe:animate-spin" size={14} aria-hidden="true" />
								Escaneando biblioteca…
							</p>
							<p>{scan.found} encontrados · {scan.added} nuevos · {scan.updated} actualizados</p>
						{:else if scan.state === 'failed'}
							<p class="inline-flex items-center gap-1.5 text-danger" role="alert">
								<CircleX class="shrink-0" size={14} aria-hidden="true" /> El escaneo no terminó
							</p>
							<p class="break-words text-danger">{scan.error || 'Error desconocido'}</p>
						{:else}
							<p class="inline-flex items-center gap-1.5" role="status">
								<CircleCheck class="text-mint" size={14} aria-hidden="true" />
								{scan.added + scan.updated + scan.missing > 0
									? 'Biblioteca actualizada'
									: 'Biblioteca al día'}
							</p>
							<p>
								{scan.added} nuevas · {scan.updated} actualizadas · {scan.missing} ausentes · {scan.unchanged}
								sin cambios
							</p>
						{/if}
					</div>
				{/if}
			</div>
		{/if}
	</header>

	{#if error}
		<div class="mt-4 flex flex-wrap items-center gap-3 text-sm text-danger">
			<p role="alert">{error}</p>
			<button
				type="button"
				class="rounded-full border border-danger/30 px-3 py-1.5 text-xs font-medium transition-colors hover:bg-danger/10"
				onclick={() => void loadLibrary()}
			>
				Reintentar
			</button>
		</div>
	{/if}

	<div
		class="mt-6 flex flex-wrap items-center justify-between gap-3 border-y border-line py-3"
		role="group"
		aria-label="Navegar por la biblioteca"
	>
		{#if !search && hasStats && stats.tracks > 0}
			<div class="flex min-w-0 flex-wrap items-center gap-3">
				<div
					class="inline-flex rounded-full border border-line bg-surface p-1"
					role="group"
					aria-label="Vista de biblioteca"
				>
					<button
						type="button"
						aria-pressed={view === 'artists'}
						onclick={() => chooseView('artists')}
						class={[
							'rounded-full px-3.5 py-1.5 text-xs font-medium transition-colors',
							view === 'artists' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
						]}
					>
						Artistas
					</button>
					<button
						type="button"
						aria-pressed={view === 'albums'}
						onclick={() => chooseView('albums')}
						class={[
							'rounded-full px-3.5 py-1.5 text-xs font-medium transition-colors',
							view === 'albums' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
						]}
					>
						Álbumes
					</button>
					<button
						type="button"
						aria-pressed={view === 'tracks'}
						onclick={() => chooseView('tracks')}
						class={[
							'rounded-full px-3.5 py-1.5 text-xs font-medium transition-colors',
							view === 'tracks' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
						]}
					>
						Canciones
					</button>
				</div>

				<div class="flex flex-wrap items-center gap-2">
					{#if view !== 'artists'}
						<button
							type="button"
							aria-expanded={filtersOpen}
							aria-controls="library-filters"
							onclick={() => (filtersOpen = !filtersOpen)}
							class={[
								'inline-flex items-center gap-1.5 rounded-full border px-3.5 py-2 text-xs font-medium transition-colors',
								filtersOpen || activeFilterCount > 0
									? 'border-accent/50 bg-accent/10 text-accent'
									: 'border-line text-muted hover:border-line-strong hover:text-ink'
							]}
						>
							<SlidersHorizontal size={14} />
							Filtros
							{#if activeFilterCount > 0}
								<span
									class="grid min-w-4 place-items-center rounded-full bg-accent px-1 font-mono text-[9px] leading-4 text-accent-ink"
								>
									{activeFilterCount}
								</span>
							{/if}
						</button>
						<LibraryPicker
							label="Orden"
							value={sort}
							options={sortOptions}
							disabled={browseLoading}
							onChange={chooseSort}
						/>
					{/if}
					{#if view === 'tracks' && tracks.length > 0}
						<button
							type="button"
							onclick={toggleSelecting}
							class="rounded-full border border-line px-3 py-2 text-xs text-muted transition hover:border-accent/40 hover:text-ink"
						>
							{selecting ? 'Cancelar selección' : 'Seleccionar'}
						</button>
					{/if}
				</div>
			</div>
		{/if}
		<form
			role="search"
			aria-label="Búsqueda en mi biblioteca"
			class="flex w-full min-w-0 grow items-center gap-2 sm:w-auto sm:max-w-md"
			onsubmit={(event) => {
				event.preventDefault();
				void runSearch();
			}}
		>
			<div class="relative min-w-0 flex-1">
				<Search
					class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted"
					size={16}
					aria-hidden="true"
				/>
				<input
					bind:value={query}
					type="search"
					placeholder="Buscar en mi biblioteca…"
					aria-label="Buscar en mi biblioteca"
					class="h-10 w-full rounded-full border border-line bg-surface px-4 pl-9 text-sm text-ink placeholder:text-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
				/>
			</div>
			<button
				type="submit"
				disabled={searching}
				class="inline-flex min-h-10 items-center gap-2 rounded-full border border-line px-3 text-xs font-medium text-ink transition-colors hover:border-line-strong disabled:opacity-60"
			>
				{#if searching}
					<LoaderCircle class="motion-safe:animate-spin" size={14} aria-hidden="true" />
				{/if}
				Buscar
			</button>
			{#if search}
				<button
					type="button"
					onclick={clearSearch}
					class="min-h-10 rounded-full px-2 text-xs text-muted transition-colors hover:text-ink"
				>
					Limpiar
				</button>
			{/if}
		</form>
	</div>

	{#if searchError}
		<p class="mt-2 text-xs text-danger" role="alert">{searchError}</p>
	{/if}

	{#if loading}
		<div class="mt-8 grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4" aria-hidden="true">
			{#each Array.from({ length: 4 }, (_, index) => index) as skeleton (skeleton)}
				<div
					class="aspect-square rounded-2xl border border-line bg-surface motion-safe:animate-pulse"
				></div>
			{/each}
		</div>
	{:else if search}
		{#if noSearchResults}
			<div
				class="mt-8 rounded-panel border border-dashed border-line-strong bg-surface px-6 py-14 text-center"
			>
				<p class="font-display text-lg font-medium text-ink">
					Sin resultados para «{search.query}»
				</p>
				<p class="mt-1 text-sm text-muted">Prueba con otro título, artista o nombre de álbum.</p>
			</div>
		{:else}
			<div class="mt-8 space-y-8">
				{#if search.artists.length > 0}
					<section>
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">Artistas</h2>
						<div class="mt-3 flex flex-wrap gap-2">
							{#each search.artists as artist (artist.id)}
								<span
									class="rounded-full border border-line bg-surface px-3 py-1.5 text-xs text-muted"
								>
									{artist.name} · {artist.track_count}
								</span>
							{/each}
						</div>
					</section>
				{/if}
				{#if search.albums.length > 0}
					<section>
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">Álbumes</h2>
						<div class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
							{#each search.albums as album (album.id)}
								<AlbumCard {album} onRemoved={() => void refreshBrowse()} />
							{/each}
						</div>
					</section>
				{/if}
				{#if search.tracks.length > 0}
					<section class="rounded-panel border border-line bg-surface p-4 sm:p-5">
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">Pistas</h2>
						<div class="mt-2">
							<TrackList tracks={search.tracks} showAlbum />
						</div>
					</section>
				{/if}
			</div>
		{/if}
	{:else if hasStats && stats.tracks === 0}
		<div
			class="mt-8 grid place-items-center rounded-panel border border-dashed border-line-strong bg-surface px-6 py-16 text-center"
		>
			<p class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
				Tu biblioteca está vacía.
			</p>
			<p class="mt-2 max-w-md text-sm leading-relaxed text-muted">
				Las carpetas de música del servidor se eligen en Ajustes. Copia tus archivos allí y pulsa
				«Escanear biblioteca». No se suben archivos desde este navegador.
			</p>
		</div>
	{:else if hasStats}
		<section class="mt-4" aria-label="Contenido de la biblioteca" aria-busy={browseLoading}>
			{#if view !== 'artists' && activeFilterCount > 0}
				<div class="mt-3 flex flex-wrap items-center gap-1.5">
					<span class="mr-1 font-mono text-[10px] tracking-[0.16em] text-faint uppercase">
						Filtros activos
					</span>
					{#if selectedArtist}
						<button
							type="button"
							onclick={() => void pickArtist(null)}
							aria-label={`Quitar filtro de artista: ${selectedArtist.name}`}
							class="inline-flex items-center gap-1.5 rounded-full border border-accent/40 bg-accent/10 px-3 py-1 text-xs text-accent transition hover:bg-accent/15"
						>
							{selectedArtist.name}
							<X size={12} />
						</button>
					{/if}
					{#if genreFilter}
						<button
							type="button"
							onclick={() => chooseGenre('')}
							aria-label={`Quitar filtro de género: ${genreFilter}`}
							class="inline-flex items-center gap-1.5 rounded-full border border-accent/40 bg-accent/10 px-3 py-1 text-xs text-accent transition hover:bg-accent/15"
						>
							Género: {genreFilter}
							<X size={12} />
						</button>
					{/if}
					{#if yearFilter}
						<button
							type="button"
							onclick={() => chooseYear('')}
							aria-label={`Quitar filtro de año: ${yearFilter}`}
							class="inline-flex items-center gap-1.5 rounded-full border border-accent/40 bg-accent/10 px-3 py-1 text-xs text-accent transition hover:bg-accent/15"
						>
							Año: {yearFilter}
							<X size={12} />
						</button>
					{/if}
					<button
						type="button"
						onclick={clearAllFilters}
						class="ml-1 text-xs font-medium text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent"
					>
						Limpiar todo
					</button>
				</div>
			{/if}

			{#if filtersOpen && view !== 'artists'}
				<div id="library-filters" class="mt-3 rounded-2xl border border-line bg-surface p-4 sm:p-5">
					<div class="grid gap-5 sm:grid-cols-2">
						<div>
							<p class="font-mono text-[10px] tracking-[0.16em] text-faint uppercase">Género</p>
							{#if facets.genres.length === 0}
								<p class="mt-2 text-xs text-faint">Sin géneros en la biblioteca.</p>
							{:else}
								<div class="mt-2 flex flex-wrap gap-1.5">
									<button
										type="button"
										onclick={() => chooseGenre('')}
										class={[
											'rounded-full border px-3 py-1 text-xs transition',
											!genreFilter
												? 'border-accent/50 bg-accent/10 text-accent'
												: 'border-line text-muted hover:text-ink'
										]}
									>
										Todos
									</button>
									{#each facets.genres as genre (genre)}
										<button
											type="button"
											onclick={() => chooseGenre(genre)}
											class={[
												'rounded-full border px-3 py-1 text-xs transition',
												genreFilter === genre
													? 'border-accent/50 bg-accent/10 text-accent'
													: 'border-line text-muted hover:text-ink'
											]}
										>
											{genre}
										</button>
									{/each}
								</div>
							{/if}
						</div>
						<div>
							<p class="font-mono text-[10px] tracking-[0.16em] text-faint uppercase">Año</p>
							{#if facets.years.length === 0}
								<p class="mt-2 text-xs text-faint">Sin años en la biblioteca.</p>
							{:else}
								<div class="mt-2 flex max-h-36 flex-wrap gap-1.5 overflow-y-auto">
									<button
										type="button"
										onclick={() => chooseYear('')}
										class={[
											'rounded-full border px-3 py-1 text-xs transition',
											!yearFilter
												? 'border-accent/50 bg-accent/10 text-accent'
												: 'border-line text-muted hover:text-ink'
										]}
									>
										Todos
									</button>
									{#each facets.years as year (year)}
										<button
											type="button"
											onclick={() => chooseYear(year)}
											class={[
												'rounded-full border px-3 py-1 text-xs transition',
												yearFilter === year
													? 'border-accent/50 bg-accent/10 text-accent'
													: 'border-line text-muted hover:text-ink'
											]}
										>
											{year}
										</button>
									{/each}
								</div>
							{/if}
						</div>
					</div>
					<div class="mt-5 border-t border-line pt-4">
						<LibraryPicker
							label="Artista"
							value={selectedArtist?.id ?? ''}
							options={artistOptions}
							onChange={(id: string) => void chooseArtistById(id)}
						/>
					</div>
				</div>
			{/if}

			{#if browseLoading}
				<p class="text-xs text-muted" role="status">Actualizando biblioteca…</p>
			{/if}

			{#if view === 'tracks' && selecting}
				<div
					role="toolbar"
					aria-label="Acciones de selección"
					class="mt-4 flex flex-wrap items-center gap-2 rounded-2xl border border-accent/30 bg-accent/5 px-4 py-3"
				>
					<span class="text-xs font-medium text-ink">{selectedIds.length} seleccionadas</span>
					<button
						type="button"
						onclick={() => void bulkQueue()}
						class="rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40"
					>
						Añadir a la cola
					</button>
					<button
						type="button"
						onclick={() => void bulkFavorite()}
						class="rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40"
					>
						Añadir a favoritos
					</button>
					<button
						type="button"
						onclick={() => void bulkRemove(false)}
						class="rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40"
					>
						Quitar de la biblioteca
					</button>
					<button
						type="button"
						onclick={() => void bulkRemove(true)}
						class="rounded-full border border-danger/40 px-3 py-1.5 text-xs text-danger transition hover:bg-danger/10"
					>
						Eliminar del disco
					</button>
					<button
						type="button"
						onclick={clearSelection}
						class="ml-auto text-xs text-muted underline underline-offset-4 hover:text-ink"
					>
						Cancelar
					</button>
				</div>
			{/if}

			{#key view}
				<div>
					{#if view === 'artists'}
						{#if artists.length === 0}
							<div
								class="mt-6 rounded-2xl border border-dashed border-line-strong p-8 text-center text-sm text-muted"
							>
								Todavía no hay artistas en tu biblioteca.
							</div>
						{:else}
							<ul class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5">
								{#each artists as artist (artist.id)}
									{@const art = artistArtwork[artist.id]}
									<li class="min-w-0">
										<a
											href={resolve('/library/artists/[id]', { id: artist.id })}
											aria-label={`Ver artista ${artist.name}`}
											class="artist-card block rounded-2xl border border-line bg-surface p-3 transition-colors"
										>
											<div
												class="artist-cover relative grid aspect-square place-items-center overflow-hidden rounded-xl border border-line bg-accent/10 text-accent"
											>
												{#if art && !artworkFailed[art.trackId]}
													<img
														src={trackCoverUrl(art.trackId)}
														alt=""
														loading="lazy"
														class="size-full object-cover"
														onerror={() => (artworkFailed[art.trackId] = true)}
													/>
													<span
														class="absolute inset-x-1.5 bottom-1.5 truncate rounded-md bg-canvas/90 px-1.5 py-1 text-[10px] font-medium text-ink"
														title={art.album}
													>
														Carátula: {art.album}
													</span>
												{:else}
													<span class="font-display text-4xl font-semibold" aria-hidden="true">
														{artist.name.charAt(0).toLocaleUpperCase()}
													</span>
												{/if}
											</div>
											<p class="mt-3 truncate text-sm font-semibold text-ink" title={artist.name}>
												{artist.name}
											</p>
											<p class="mt-1 text-xs text-muted">
												{formatCount(artist.album_count, 'álbum', 'álbumes')} ·
												{formatCount(artist.track_count, 'pista', 'pistas')}
											</p>
										</a>
									</li>
								{/each}
							</ul>
						{/if}
					{:else if view === 'albums'}
						{#if albums.length === 0}
							<div
								class="mt-6 rounded-2xl border border-dashed border-line-strong p-8 text-center text-sm text-muted"
							>
								No hay álbumes para este artista o estos filtros.
							</div>
						{:else}
							<div
								class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5"
							>
								{#each albums as album (album.id)}
									<AlbumCard {album} onRemoved={() => void refreshBrowse()} />
								{/each}
							</div>
						{/if}
					{:else}
						{#if tracks.length === 0}
							<div
								class="mt-6 rounded-2xl border border-dashed border-line-strong p-8 text-center text-sm text-muted"
							>
								No hay canciones para este artista o estos filtros.
							</div>
						{:else}
							<div class="mt-4 rounded-2xl border border-line bg-surface px-3 sm:px-5">
								<TrackList
									{tracks}
									showAlbum
									onRemoved={() => void refreshBrowse()}
									onChanged={() => void refreshBrowse()}
									selectable={selecting}
									{selectedIds}
									onToggleSelect={toggleSelect}
								/>
							</div>
							{#if tracks.length >= 300}
								<p class="mt-2 text-xs text-faint">
									Mostrando las primeras 300 pistas; afina los filtros para ver el resto.
								</p>
							{/if}
						{/if}
					{/if}
				</div>
			{/key}
		</section>
	{/if}
</div>

<style>
	.library-page :global(.album-card) {
		transition-property: background-color, border-color, box-shadow;
	}
	.library-page :global(.album-card:hover),
	.library-page :global(.album-card:focus-within),
	.library-page :global(.album-card:hover .album-card__cover img),
	.library-page :global(.album-card:focus-within .album-card__cover img),
	.library-page :global(.track-row::before) {
		transform: none;
	}
	.library-page :global(.album-card__play) {
		display: none;
	}
	.library-page :global(.album-card button[aria-haspopup='menu']),
	.library-page :global(.track-row button[aria-haspopup='menu']) {
		min-width: 2.75rem;
		min-height: 2.75rem;
	}
	.library-page :global(.album-card__cover)::after,
	.artist-cover::after {
		position: absolute;
		inset: 0;
		border-radius: inherit;
		pointer-events: none;
		content: '';
		transition:
			background-color 140ms ease,
			box-shadow 140ms ease;
	}
	.library-page :global(.album-card:focus-within),
	.artist-card:focus-visible {
		border-color: var(--accent);
		box-shadow: 0 0 0 1px var(--accent);
	}
	.library-page :global(.album-card:focus-within .album-card__cover)::after,
	.artist-card:focus-visible .artist-cover::after {
		background: color-mix(in srgb, var(--accent) 12%, transparent);
		box-shadow: inset 0 0 0 2px var(--accent);
	}
	@media (hover: hover) {
		.library-page :global(.album-card:hover),
		.artist-card:hover {
			border-color: var(--accent);
			box-shadow: 0 0 0 1px var(--accent);
		}
		.library-page :global(.album-card:hover .album-card__cover)::after,
		.artist-card:hover .artist-cover::after {
			background: color-mix(in srgb, var(--accent) 12%, transparent);
			box-shadow: inset 0 0 0 2px var(--accent);
		}
	}
</style>
