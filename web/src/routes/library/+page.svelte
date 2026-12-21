<script lang="ts">
 import { useAcquisitionAccess } from '#lib/acquisition-access.js';
 const access = useAcquisitionAccess();
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import {
		ArrowRight,
		CircleCheck,
		CircleX,
		Disc3,
		Info,
		LoaderCircle,
		Music2,
		RefreshCw,
		Search,
		SlidersHorizontal,
		UsersRound,
		X
	} from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import LibraryPicker from '#lib/components/LibraryPicker.svelte';
	import LibraryFacetPicker from '#lib/components/LibraryFacetPicker.svelte';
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
	let genreOptions = $derived([
		{ value: '', label: 'Todos los géneros' },
		...facets.genres.map((value) => ({ value, label: value }))
	]);
	let yearOptions = $derived([
		{ value: '', label: 'Todos los años' },
		...[...facets.years].sort((a, b) => b.localeCompare(a, 'es', { numeric: true })).map((value) => ({ value, label: value }))
	]);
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
	let activeQuery = $state('');
	let localRequest: AbortController | undefined;
	let localSearchInput: HTMLInputElement | undefined = $state();
	let filterTrigger: HTMLButtonElement | undefined = $state();
	const libraryViews = [
		{ value: 'artists', label: 'Artistas' },
		{ value: 'albums', label: 'Álbumes' },
		{ value: 'tracks', label: 'Canciones' }
	] as const;

	function closeFiltersWithEscape(event: KeyboardEvent) {
		if (event.key !== 'Escape' || event.defaultPrevented || !filtersOpen || !filterTrigger) return;
		const target = event.target;
		if (target !== filterTrigger && !(target instanceof Node && document.getElementById('library-filters')?.contains(target))) return;
		event.preventDefault();
		filtersOpen = false;
		filterTrigger.focus();
	}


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
		const requestedView = page.url.searchParams.get('vista');
		if (requestedView === 'artists' || requestedView === 'albums' || requestedView === 'tracks') view = requestedView;
		void loadLibrary();
		if (query.trim()) void runSearch();
		return () => {
			if (pollHandle) clearInterval(pollHandle);
			localRequest?.abort();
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
 if (!access.admin) return;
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
		localRequest?.abort();
		if (!q) {
			clearSearch();
			return;
		}
		const request = new AbortController();
		localRequest = request;
		searching = true;
		searchError = null;
		try {
			const results = await searchLibrary(q, { limit: 30, signal: request.signal });
			if (!request.signal.aborted) {
				search = results;
				activeQuery = q;
			}
		} catch (cause) {
			if (!request.signal.aborted) searchError = cause instanceof Error ? cause.message : 'La búsqueda falló.';
		} finally {
			if (localRequest === request) {
				searching = false;
				localRequest = undefined;
			}
		}
	}

	function clearSearch() {
		localRequest?.abort();
		localRequest = undefined;
		searching = false;
		query = '';
		search = null;
		searchError = null;
		activeQuery = '';
	}

	let scanChanges = $derived.by(() => {
		if (!scan || scan.state !== 'done') return [];
		return [
			scan.added ? formatCount(scan.added, 'nueva', 'nuevas') : '',
			scan.updated ? formatCount(scan.updated, 'actualizada', 'actualizadas') : '',
			scan.missing ? formatCount(scan.missing, 'ausente', 'ausentes') : ''
		].filter(Boolean);
	});

	let noSearchResults = $derived(
		search !== null &&
			search.artists.length === 0 &&
			search.albums.length === 0 &&
			search.tracks.length === 0
	);
</script>

<svelte:head><title>Biblioteca · Audiofonyx</title></svelte:head>
<svelte:window onkeydown={closeFiltersWithEscape} />

<div class="library-page mx-auto max-w-[1480px]">
	<header class="library-compact-head">
		<div class="library-compact-title">
			<h1 class="font-display font-semibold text-ink">Biblioteca</h1>
			{#if hasStats}
				<ul class="library-compact-counts" aria-label="Cifras de la biblioteca">
					<li><Music2 size={13} aria-hidden="true" /><span><b>{stats.tracks}</b> {stats.tracks === 1 ? 'pista' : 'pistas'}</span></li>
					<li><Disc3 size={13} aria-hidden="true" /><span><b>{stats.albums}</b> {stats.albums === 1 ? 'álbum' : 'álbumes'}</span></li>
					<li><UsersRound size={13} aria-hidden="true" /><span><b>{stats.artists}</b> {stats.artists === 1 ? 'artista' : 'artistas'}</span></li>
				</ul>
			{/if}
		</div>
		{#if access.admin && (directories.length > 0 || scanning || scan?.state === 'failed')}
			<div class="library-scan-row">
				{#if scan || scanning}
					<div class="library-scan-state" role="status" aria-atomic="true">
						{#if scanning}
							<LoaderCircle class="motion-safe:animate-spin" size={14} aria-hidden="true" />
							<span>Escaneando{scan?.found ? ` · ${formatCount(scan.found, 'pista encontrada', 'pistas encontradas')}` : '…'}</span>
						{:else if scan?.state === 'failed'}
							<CircleX class="text-danger" size={14} aria-hidden="true" />
							<span class="text-danger">El escaneo no terminó</span>
						{:else if scan?.state === 'done'}
							<CircleCheck size={14} aria-hidden="true" />
							<span>{scanChanges.length ? 'Biblioteca actualizada' : 'Biblioteca al día'}</span>
							{#if scanChanges.length}<span class="library-scan-summary">· {scanChanges.join(' · ')}</span>{/if}
						{/if}
					</div>
				{/if}
				{#if scan?.state === 'done' && !scanning}
					<details class="library-scan-breakdown">
						<summary aria-label="Ver detalle del último escaneo" title="Ver detalle del último escaneo"><Info size={15} aria-hidden="true" /></summary>
						<div class="library-breakdown-panel">
							<strong>Último escaneo</strong>
							<ul>
								<li>{formatCount(scan.added, 'pista nueva', 'pistas nuevas')}</li>
								<li>{formatCount(scan.updated, 'pista actualizada', 'pistas actualizadas')}</li>
								<li>{formatCount(scan.missing, 'pista ausente', 'pistas ausentes')}</li>
								<li>{formatCount(scan.unchanged, 'pista sin cambios', 'pistas sin cambios')}</li>
							</ul>
						</div>
					</details>
				{/if}
				{#if directories.length > 0}
					<button type="button" class="library-scan-button" onclick={beginScan} disabled={scanning || loading}><RefreshCw size={14} aria-hidden="true" /> Escanear biblioteca</button>
				{/if}
			</div>
		{/if}
	</header>
	{#if !scanning && scan?.state === 'failed'}
		<p class="library-scan-error text-danger" role="alert">{scan.error || 'Error desconocido'}</p>
	{/if}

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

	<div class="library-workbar" role="group" aria-label="Buscar y organizar la biblioteca">
		{#if !search && hasStats && stats.tracks > 0}
			<div class="native-library-tabs" role="group" aria-label="Vista de biblioteca">
				{#each libraryViews as option (option.value)}
					<button type="button" aria-pressed={view === option.value} onclick={() => chooseView(option.value)}>{option.label}</button>
				{/each}
			</div>
		{/if}

		<form role="search" aria-label="Búsqueda en mi biblioteca" class="library-local-search" onsubmit={(event) => {
			event.preventDefault();
			void runSearch();
		}}>
			<Search size={16} aria-hidden="true" />
			<input bind:this={localSearchInput} bind:value={query} type="search" placeholder="Buscar en mi biblioteca…" aria-label="Buscar en mi biblioteca" />
			{#if query || search}
				<button type="button" class="library-search-clear" aria-label="Limpiar búsqueda local" title="Limpiar búsqueda local" onclick={() => { clearSearch(); localSearchInput?.focus(); }}><X size={15} aria-hidden="true" /></button>
			{/if}
			<button type="submit" class="library-submit" disabled={searching} aria-label="Buscar en mi biblioteca" title="Buscar en mi biblioteca">
				{#if searching}<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />{:else}<ArrowRight size={15} aria-hidden="true" />{/if}
			</button>
		</form>

		{#if !search && hasStats && stats.tracks > 0 && view !== 'artists'}
			<div class="library-browse-controls">
				<LibraryPicker label="Orden" value={sort} options={sortOptions} disabled={browseLoading} onChange={chooseSort} />
				<button bind:this={filterTrigger} type="button" class="library-filter-toggle" aria-expanded={filtersOpen} aria-controls={filtersOpen ? 'library-filters' : undefined} onclick={() => (filtersOpen = !filtersOpen)}>
					<SlidersHorizontal size={15} aria-hidden="true" /> <span>Filtros</span>
					{#if activeFilterCount > 0}<span class="library-filter-count" aria-label={`${activeFilterCount} filtros activos`}>{activeFilterCount}</span>{/if}
				</button>
			</div>
		{/if}

		{#if !search && hasStats && view === 'tracks' && tracks.length > 0}
			<button type="button" class="library-select" aria-pressed={selecting} onclick={toggleSelecting}>
				{selecting ? 'Cancelar selección' : 'Seleccionar'}
			</button>
		{/if}
	</div>
	{#if search}
		<p class="library-search-context"><strong>En mi biblioteca</strong> <span>·</span> <a href={resolve('/search') + '?q=' + encodeURIComponent(activeQuery)}>Buscar también en el catálogo</a></p>
	{/if}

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
				<div id="library-filters" class="native-facets" role="group" aria-label="Filtros de la biblioteca">
					<LibraryFacetPicker label="Género" value={genreFilter} options={genreOptions} onChange={chooseGenre} />
					<LibraryFacetPicker label="Año" value={yearFilter} options={yearOptions} onChange={chooseYear} />
					<LibraryFacetPicker label="Artista" value={selectedArtist?.id ?? ''} options={artistOptions} onChange={(id) => void chooseArtistById(id)} />
				</div>
			{/if}

			{#if browseLoading}
				<p class="text-xs text-muted" role="status">Actualizando biblioteca…</p>
			{/if}

			{#if view === 'tracks' && selecting}
				<div
					role="toolbar"
					aria-label="Acciones de selección"
					class="library-selection-bar mt-4 flex flex-wrap items-center gap-2"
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
					{#if access.admin}<button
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
					</button>{/if}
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
