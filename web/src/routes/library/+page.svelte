<script lang="ts">
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onMount } from 'svelte';
	import { provideLibraryFavorites } from '#lib/library-favorites.svelte.js';
	const favorites = provideLibraryFavorites();
	let bulkFavoriteError = $state(false);
	import { facetName } from '#lib/facet-text.js';
	import { isComposing } from '#lib/keyboard.js';
	import { LatestRequest } from '#lib/latest.js';
	import { loadLibraryMaintenance } from '#lib/library-maintenance.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { afterNavigate } from '$app/navigation';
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
		ApiError,
		getAlbums,
		getArtists,
		getLibraryFacets,
		getLibraryStats,
		getScanStatus,
		getTracks,
		removeTrackFromLibrary,
		searchLibrary,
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
	import {
		libraryViewAfterNavigation,
		libraryViewFromURL,
		localArtistArtwork,
		type LibraryView
	} from '#lib/library-presentation.js';

	let loading = $state(true);
	let error = $state<string | null>(null);
	let stats = $state<LibraryStats>({ tracks: 0, albums: 0, artists: 0 });
	let hasStats = $state(false);
	let artists = $state<Artist[]>([]);
	let artistArtwork = $state<Record<string, { trackId: string; album: string }>>({});
	let artworkFailed = $state<Record<string, boolean>>({});
	let artistOptions = $derived([
		{ value: '', label: tr('library.allArtists') },
		...artists.map((artist) => ({ value: artist.id, label: artist.name }))
	]);
	let selecting = $state(false);
	let selectedIds = $state<string[]>([]);
	let filtersOpen = $state(false);
	let albums = $state<Album[]>([]);
	let tracks = $state<Track[]>([]);
	let facets = $state<LibraryFacets>({ genres: [], years: [] });
	let genreOptions = $derived([
		{ value: '', label: tr('library.allGenres') },
		...facets.genres.map((value) => ({ value, label: value }))
	]);
	let yearOptions = $derived([
		{ value: '', label: tr('library.allYears') },
		...[...facets.years]
			.sort((a, b) => b.localeCompare(a, locale.language, { numeric: true }))
			.map((value) => ({ value, label: value }))
	]);
	let selectedArtist = $state<Artist | null>(null);
	let view = $state<LibraryView>('albums');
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
	const browseRequests = new LatestRequest();
	let localSearchInput: HTMLInputElement | undefined = $state();
	let filterTrigger: HTMLButtonElement | undefined = $state();
	const libraryViews = $derived([
		{ value: 'artists', label: tr('library.artists') },
		{ value: 'albums', label: tr('library.albums') },
		{ value: 'tracks', label: tr('library.songs') }
	] as const);

	function closeFiltersWithEscape(event: KeyboardEvent) {
		if (
			event.key !== 'Escape' ||
			isComposing(event) ||
			event.defaultPrevented ||
			!filtersOpen ||
			!filterTrigger
		)
			return;
		const target = event.target;
		if (
			target !== filterTrigger &&
			!(target instanceof Node && document.getElementById('library-filters')?.contains(target))
		)
			return;
		event.preventDefault();
		filtersOpen = false;
		filterTrigger.focus();
	}

	let sortOptions = $derived(
		view === 'albums'
			? [
					{ value: 'artist', label: tr('library.artist') },
					{ value: 'title', label: tr('library.title') },
					{ value: 'year', label: tr('library.year') },
					{ value: 'tracks', label: tr('library.tracks') }
				]
			: [
					{ value: 'artist', label: tr('library.artist') },
					{ value: 'title', label: tr('library.title') },
					{ value: 'album', label: tr('library.album') },
					{ value: 'year', label: tr('library.year') },
					{ value: 'recent', label: tr('library.recent') },
					{ value: 'duration', label: tr('library.duration') }
				]
	);

	onMount(() => {
		view = libraryViewFromURL(page.url.searchParams.get('vista'));
		void loadLibrary();
		const maintenance = new AbortController();
		void loadLibraryMaintenance(access.admin, maintenance.signal).then((result) => {
			if (maintenance.signal.aborted || !result) return;
			directories = result.settings?.directories ?? [];
			scan = result.scan;
			if (scan?.state === 'running') {
				scanning = true;
				pollScan();
			}
		});
		if (query.trim()) void runSearch();
		return () => {
			maintenance.abort();
			if (pollHandle) clearInterval(pollHandle);
			localRequest?.abort();
			browseRequests.cancel();
		};
	});

	afterNavigate(({ from, to }) => {
		if (!from || !to || from.url.pathname !== to.url.pathname) return;
		const next = libraryViewAfterNavigation(
			from.url.searchParams.get('vista'),
			to.url.searchParams.get('vista')
		);
		if (next === undefined) return;
		if (!to.url.searchParams.has('q') && (query || search || searching)) clearSearch();
		chooseView(next);
	});

	async function loadLibrary() {
		const signal = browseRequests.start();
		loading = true;
		browseLoading = false;
		error = null;
		try {
			const [statsResult, artistsResult, albumsResult, facetsResult, tracksResult] =
				await Promise.all([
					getLibraryStats(signal),
					getArtists(signal),
					getAlbums({ limit: 120, signal }),
					getLibraryFacets(signal),
					getTracks({ limit: 300, signal })
				]);
			if (signal.aborted) return;
			stats = statsResult;
			hasStats = true;
			artists = artistsResult.artists;
			albums = albumsResult.albums;
			tracks = tracksResult.tracks;
			artistArtwork = localArtistArtwork(tracksResult.tracks);
			facets = facetsResult;
			selectedArtist = null;
			const requestedArtist = page.url.searchParams.get('artist');
			if (requestedArtist) {
				const found = artistsResult.artists.find((artist) => artist.id === requestedArtist);
				if (found) {
					selectedArtist = found;
					const [artistAlbums, artistTracks] = await Promise.all([
						getAlbums({ limit: 120, artistId: found.id, signal }),
						getTracks({ limit: 300, artistId: found.id, signal })
					]);
					if (signal.aborted) return;
					albums = artistAlbums.albums;
					tracks = artistTracks.tracks;
				}
			}
		} catch (cause) {
			if (!signal.aborted) error = cause instanceof Error ? cause.message : tr('library.loadError');
		} finally {
			loading = false;
		}
	}

	async function refreshBrowse() {
		const signal = browseRequests.start();
		browseLoading = true;
		error = null;
		try {
			const [statsResult, artistsResult, albumsResult, tracksResult, facetsResult] =
				await Promise.all([
					getLibraryStats(signal),
					getArtists(signal),
					getAlbums({
						limit: 120,
						artistId: selectedArtist?.id,
						genre: genreFilter || undefined,
						year: yearFilter || undefined,
						sort: view === 'albums' ? sort : 'artist',
						signal
					}),
					getTracks({
						limit: 300,
						artistId: selectedArtist?.id,
						genre: genreFilter || undefined,
						year: yearFilter || undefined,
						sort: view === 'tracks' ? sort : 'artist',
						signal
					}),
					getLibraryFacets(signal)
				]);
			if (signal.aborted) return;
			stats = statsResult;
			hasStats = true;
			artists = artistsResult.artists;
			albums = albumsResult.albums;
			tracks = tracksResult.tracks;
			selectedIds = selectedIds.filter((id) => tracks.some((track) => track.id === id));
			if (!selectedArtist && !genreFilter && !yearFilter) {
				artistArtwork = localArtistArtwork(tracksResult.tracks);
			}
			facets = facetsResult;
		} catch (cause) {
			if (!signal.aborted)
				error = cause instanceof Error ? cause.message : tr('library.filterError');
		} finally {
			if (!signal.aborted) browseLoading = false;
		}
	}

	function chooseView(next: LibraryView) {
		if (view === next) return;
		view = next;
		selectedIds = [];
		sort = 'artist';
		if (next === 'artists') {
			selectedArtist = null;
			return;
		}
		void refreshBrowse();
	}

	function chooseGenre(value: string) {
		genreFilter = value;
		selectedIds = [];
		void refreshBrowse();
	}

	function chooseYear(value: string) {
		yearFilter = value;
		selectedIds = [];
		void refreshBrowse();
	}

	function chooseSort(value: string) {
		sort = value;
		selectedIds = [];
		void refreshBrowse();
	}

	function clearAllFilters() {
		genreFilter = '';
		yearFilter = '';
		selectedArtist = null;
		selectedIds = [];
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
		bulkFavoriteError = false;
		for (const id of selectedIds) {
			if (favorites.has('track', id)) continue;
			try {
				await favorites.save('track', id, true);
			} catch {
				bulkFavoriteError = true;
			}
		}
		if (!bulkFavoriteError) clearSelection();
	}

	async function bulkRemove(deleteFiles: boolean) {
		if (!access.admin) return;
		const ids = [...selectedIds];
		const count = ids.length;
		if (count === 0) return;
		const message = deleteFiles
			? tr('library.confirmDisk', { count })
			: tr('library.confirmRemove', { count });
		const confirmed = await askConfirm({
			title: deleteFiles ? tr('library.deleteDisk') : tr('library.removeLibrary'),
			message,
			confirmLabel: deleteFiles ? tr('shared.delete') : tr('shared.remove'),
			danger: deleteFiles
		});
		if (!confirmed) return;
		let failure: string | null = null;
		try {
			for (const id of ids) await removeTrackFromLibrary(id, deleteFiles);
			clearSelection();
		} catch (cause) {
			failure = cause instanceof Error ? cause.message : tr('library.removeError');
		}
		// After a failure this leaves selected only the tracks that are still there.
		await refreshBrowse();
		if (failure) error = failure;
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
			if (cause instanceof ApiError && cause.code === 'scan_in_progress') {
				scan = await getScanStatus();
				scanning = true;
				pollScan();
				return;
			}
			scanning = false;
			error = cause instanceof Error ? cause.message : tr('library.scanStartError');
		}
	}

	async function pickArtist(artist: Artist | null) {
		selectedArtist = artist;
		selectedIds = [];
		await refreshBrowse();
	}

	/** Something in the search results was removed or edited. */
	function refreshResults() {
		if (activeQuery) void runSearch(activeQuery);
		void refreshBrowse();
	}

	async function runSearch(q = query.trim()) {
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
			if (!request.signal.aborted)
				searchError = cause instanceof Error ? cause.message : tr('library.searchError');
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
			scan.added ? pluralMessage(scan.added, 'library.addedOne', 'library.addedMany') : '',
			scan.updated ? pluralMessage(scan.updated, 'library.updatedOne', 'library.updatedMany') : '',
			scan.missing ? pluralMessage(scan.missing, 'library.missingOne', 'library.missingMany') : ''
		].filter(Boolean);
	});

	let noSearchResults = $derived(
		search !== null &&
			search.artists.length === 0 &&
			search.albums.length === 0 &&
			search.tracks.length === 0
	);
</script>

<svelte:head><title>{tr('library.heading')} · Audiofonyx</title></svelte:head>
<svelte:window onkeydown={closeFiltersWithEscape} />

<div class="library-page mx-auto max-w-[1480px]">
	<header class="library-compact-head">
		<div class="library-compact-title">
			<h1 class="font-display font-semibold text-ink">{tr('library.heading')}</h1>
			{#if hasStats}
				<ul class="library-compact-counts" aria-label={tr('library.counts')}>
					<li>
						<Music2 size={13} aria-hidden="true" /><span>
							{pluralMessage(stats.tracks, 'library.trackCountOne', 'library.trackCountMany')}
						</span>
					</li>
					<li>
						<Disc3 size={13} aria-hidden="true" /><span>
							{pluralMessage(stats.albums, 'library.albumCountOne', 'library.albumCountMany')}
						</span>
					</li>
					<li>
						<UsersRound size={13} aria-hidden="true" /><span>
							{pluralMessage(stats.artists, 'library.artistCountOne', 'library.artistCountMany')}
						</span>
					</li>
				</ul>
			{/if}
		</div>
		{#if access.admin && (directories.length > 0 || scanning || scan?.state === 'failed')}
			<div class="library-scan-row">
				{#if scan || scanning}
					<div class="library-scan-state" role="status" aria-atomic="true">
						{#if scanning}
							<LoaderCircle class="motion-safe:animate-spin" size={14} aria-hidden="true" />
							<span>
								{tr('library.scanning')}{scan?.found
									? ` · ${pluralMessage(scan.found, 'library.foundOne', 'library.foundMany')}`
									: '…'}
							</span>
						{:else if scan?.state === 'failed'}
							<CircleX class="text-danger" size={14} aria-hidden="true" />
							<span class="text-danger">{tr('library.scanFailed')}</span>
						{:else if scan?.state === 'done'}
							<CircleCheck size={14} aria-hidden="true" />
							<span>
								{scanChanges.length ? tr('library.scanComplete') : tr('library.scanNoChanges')}
							</span>
							{#if scanChanges.length}<span class="library-scan-summary">
									· {scanChanges.join(' · ')}
								</span>{/if}
						{/if}
					</div>
				{/if}
				{#if scan?.state === 'done' && !scanning}
					<details class="library-scan-breakdown">
						<summary aria-label={tr('library.scanDetails')} title={tr('library.scanDetails')}>
							<Info size={15} aria-hidden="true" />
						</summary>
						<div class="library-breakdown-panel">
							<strong>{tr('library.lastScan')}</strong>
							<p>{tr('library.scanIncludesAllMedia')}</p>
							<ul>
								<li>
									{pluralMessage(scan.added, 'library.addedOne', 'library.addedMany')}
								</li>
								<li>
									{pluralMessage(scan.updated, 'library.updatedOne', 'library.updatedMany')}
								</li>
								<li>
									{pluralMessage(scan.missing, 'library.missingOne', 'library.missingMany')}
								</li>
								<li>
									{pluralMessage(scan.unchanged, 'library.unchangedOne', 'library.unchangedMany')}
								</li>
							</ul>
						</div>
					</details>
				{/if}
				{#if directories.length > 0}
					<button
						type="button"
						class="library-scan-button"
						onclick={beginScan}
						disabled={scanning || loading}
					>
						<RefreshCw size={14} aria-hidden="true" />
						{tr('library.scan')}
					</button>
				{/if}
			</div>
		{/if}
	</header>
	{#if !scanning && scan?.state === 'failed'}
		<p class="library-scan-error text-danger" role="alert">
			{scan.empty_folders?.length
				? tr('library.scanEmptyFolder', { folders: scan.empty_folders.join(', ') })
				: scan.error || tr('library.unknown')}
		</p>
	{/if}

	{#if error}
		<div class="mt-4 flex flex-wrap items-center gap-3 text-sm text-danger">
			<p role="alert">{error}</p>
			<button
				type="button"
				class="rounded-full border border-danger/30 px-3 py-1.5 text-xs font-medium transition-colors hover:bg-danger/10"
				onclick={() => void loadLibrary()}
			>
				{tr('library.retry')}
			</button>
		</div>
	{/if}

	<div class="library-workbar" role="group" aria-label={tr('library.organize')}>
		{#if !search && hasStats && stats.tracks > 0}
			<div class="native-library-tabs" role="group" aria-label={tr('library.view')}>
				{#each libraryViews as option (option.value)}
					<button
						type="button"
						aria-pressed={view === option.value}
						onclick={() => chooseView(option.value)}
					>
						{option.label}
					</button>
				{/each}
			</div>
		{/if}

		<form
			role="search"
			aria-label={tr('library.localSearch')}
			class="library-local-search"
			onsubmit={(event) => {
				event.preventDefault();
				void runSearch();
			}}
		>
			<Search size={16} aria-hidden="true" />
			<input
				bind:this={localSearchInput}
				bind:value={query}
				type="search"
				placeholder={tr('library.localHint')}
				aria-label={tr('library.localSubmit')}
			/>
			{#if query || search}
				<button
					type="button"
					class="library-search-clear"
					aria-label={tr('library.clearSearch')}
					title={tr('library.clearSearch')}
					onclick={() => {
						clearSearch();
						localSearchInput?.focus();
					}}
				>
					<X size={15} aria-hidden="true" />
				</button>
			{/if}
			<button
				type="submit"
				class="library-submit"
				disabled={searching}
				aria-label={tr('library.localSubmit')}
				title={tr('library.localSubmit')}
			>
				{#if searching}<LoaderCircle
						class="motion-safe:animate-spin"
						size={15}
						aria-hidden="true"
					/>{:else}<ArrowRight size={15} aria-hidden="true" />{/if}
			</button>
		</form>

		{#if !search && hasStats && stats.tracks > 0 && view !== 'artists'}
			<div class="library-browse-controls">
				<LibraryPicker
					label={tr('library.sort')}
					value={sort}
					options={sortOptions}
					disabled={browseLoading}
					onChange={chooseSort}
				/>
				<button
					bind:this={filterTrigger}
					type="button"
					class="library-filter-toggle"
					aria-expanded={filtersOpen}
					aria-controls={filtersOpen ? 'library-filters' : undefined}
					onclick={() => (filtersOpen = !filtersOpen)}
				>
					<SlidersHorizontal size={15} aria-hidden="true" /> <span>{tr('library.filters')}</span>
					{#if activeFilterCount > 0}<span
							class="library-filter-count"
							aria-label={pluralMessage(
								activeFilterCount,
								'library.activeOne',
								'library.activeMany'
							)}
						>
							{activeFilterCount}
						</span>{/if}
				</button>
			</div>
		{/if}

		{#if !search && hasStats && view === 'tracks' && tracks.length > 0}
			<button
				type="button"
				class="library-select"
				aria-pressed={selecting}
				onclick={toggleSelecting}
			>
				{selecting ? tr('library.cancelSelect') : tr('library.select')}
			</button>
		{/if}
	</div>
	{#if search}
		<p class="library-search-context">
			<strong>{tr('library.inMyLibrary')}</strong> <span>·</span>
			<a href={resolve(`/search?q=${encodeURIComponent(activeQuery)}`)}>
				{tr('library.alsoCatalog')}
			</a>
		</p>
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
					{tr('library.noResults', { query: search.query })}
				</p>
				<p class="mt-1 text-sm text-muted">{tr('library.tryAgain')}</p>
			</div>
		{:else}
			<div class="mt-8 space-y-8">
				{#if search.artists.length > 0}
					<section>
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
							{tr('library.artists')}
						</h2>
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
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
							{tr('library.albums')}
						</h2>
						<div class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
							{#each search.albums as album (album.id)}
								<AlbumCard {album} onRemoved={refreshResults} />
							{/each}
						</div>
					</section>
				{/if}
				{#if search.tracks.length > 0}
					<section class="rounded-panel border border-line bg-surface p-4 sm:p-5">
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
							{tr('library.tracks')}
						</h2>
						<div class="mt-2">
							<TrackList
								tracks={search.tracks}
								showAlbum
								onRemoved={refreshResults}
								onChanged={refreshResults}
							/>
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
				{tr('library.empty')}
			</p>
			<p class="mt-2 max-w-md text-sm leading-relaxed text-muted">
				{tr('library.emptyHelp')}
			</p>
		</div>
	{:else if hasStats}
		<section class="mt-4" aria-label={tr('library.content')} aria-busy={browseLoading}>
			{#if view !== 'artists' && activeFilterCount > 0}
				<div class="mt-3 flex flex-wrap items-center gap-1.5">
					<span class="me-1 font-mono text-[10px] tracking-[0.16em] text-faint uppercase">
						{tr('shared.activeFilters')}
					</span>
					{#if selectedArtist}
						<button
							type="button"
							onclick={() => void pickArtist(null)}
							aria-label={tr('shared.facetClear', {
								name: facetName(tr('library.artist'), locale.language)
							}) +
								': ' +
								selectedArtist.name}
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
							aria-label={tr('shared.facetClear', {
								name: facetName(tr('library.genre'), locale.language)
							}) +
								': ' +
								genreFilter}
							class="inline-flex items-center gap-1.5 rounded-full border border-accent/40 bg-accent/10 px-3 py-1 text-xs text-accent transition hover:bg-accent/15"
						>
							{tr('library.genre')}: {genreFilter}
							<X size={12} />
						</button>
					{/if}
					{#if yearFilter}
						<button
							type="button"
							onclick={() => chooseYear('')}
							aria-label={tr('shared.facetClear', {
								name: facetName(tr('library.year'), locale.language)
							}) +
								': ' +
								yearFilter}
							class="inline-flex items-center gap-1.5 rounded-full border border-accent/40 bg-accent/10 px-3 py-1 text-xs text-accent transition hover:bg-accent/15"
						>
							{tr('library.year')}: {yearFilter}
							<X size={12} />
						</button>
					{/if}
					<button
						type="button"
						onclick={clearAllFilters}
						class="ms-1 text-xs font-medium text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent"
					>
						{tr('library.clearAll')}
					</button>
				</div>
			{/if}

			{#if filtersOpen && view !== 'artists'}
				<div
					id="library-filters"
					class="native-facets"
					role="group"
					aria-label={tr('library.filtersGroup')}
				>
					<LibraryFacetPicker
						label={tr('library.genre')}
						value={genreFilter}
						options={genreOptions}
						onChange={chooseGenre}
					/>
					<LibraryFacetPicker
						label={tr('library.year')}
						value={yearFilter}
						options={yearOptions}
						onChange={chooseYear}
					/>
					<LibraryFacetPicker
						label={tr('library.artist')}
						value={selectedArtist?.id ?? ''}
						options={artistOptions}
						onChange={(id: string) => void chooseArtistById(id)}
					/>
				</div>
			{/if}

			{#if browseLoading}
				<p class="text-xs text-muted" role="status">{tr('library.refresh')}</p>
			{/if}

			{#if bulkFavoriteError}<p class="text-sm text-danger" role="alert">
					{tr('detail.favoriteError')}
				</p>{/if}
			{#if view === 'tracks' && selecting}
				<div
					role="toolbar"
					aria-label={tr('library.selectionActions')}
					class="library-selection-bar mt-4 flex flex-wrap items-center gap-2"
				>
					<span class="text-xs font-medium text-ink">
						{tr('library.selected', { count: selectedIds.length })}
					</span>
					<button
						type="button"
						onclick={() => void bulkQueue()}
						class="rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40"
					>
						{tr('library.addQueue')}
					</button>
					<button
						type="button"
						onclick={() => void bulkFavorite()}
						disabled={!favorites.ready}
						class="rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40"
					>
						{tr('library.favorite')}
					</button>
					{#if access.admin}<button
							type="button"
							onclick={() => void bulkRemove(false)}
							class="rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40"
						>
							{tr('library.removeLibrary')}
						</button>
						<button
							type="button"
							onclick={() => void bulkRemove(true)}
							class="rounded-full border border-danger/40 px-3 py-1.5 text-xs text-danger transition hover:bg-danger/10"
						>
							{tr('library.deleteDisk')}
						</button>{/if}
					<button
						type="button"
						onclick={clearSelection}
						class="ms-auto text-xs text-muted underline underline-offset-4 hover:text-ink"
					>
						{tr('library.cancel')}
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
								{tr('library.noArtists')}
							</div>
						{:else}
							<ul class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5">
								{#each artists as artist (artist.id)}
									{@const art = artistArtwork[artist.id]}
									<li class="min-w-0">
										<a
											href={resolve('/library/artists/[id]', { id: artist.id })}
											aria-label={tr('library.openArtist', { name: artist.name })}
											class="artist-card block rounded-2xl border border-line bg-surface p-3 transition-colors"
										>
											<div
												class="artist-cover relative grid aspect-square place-items-center overflow-hidden rounded-xl border border-line bg-accent/10 text-accent"
											>
												{#if art && !artworkFailed[art.trackId]}
													<img
														src={trackCoverUrl(art.trackId, 400)}
														alt=""
														loading="lazy"
														class="size-full object-cover"
														onerror={() => (artworkFailed[art.trackId] = true)}
													/>
													<span
														class="absolute inset-x-1.5 bottom-1.5 truncate rounded-md bg-canvas/90 px-1.5 py-1 text-[10px] font-medium text-ink"
														title={art.album}
													>
														{tr('library.cover', { name: art.album })}
													</span>
												{:else}
													<span class="font-display text-4xl font-semibold" aria-hidden="true">
														{artist.name.charAt(0).toLocaleUpperCase()}
													</span>
												{/if}
											</div>
											<p
												dir="auto"
												class="mt-3 truncate text-sm font-semibold text-ink"
												title={artist.name}
											>
												{artist.name}
											</p>
											<p class="mt-1 text-xs text-muted">
												{pluralMessage(
													artist.album_count,
													'library.albumCountOne',
													'library.albumCountMany'
												)} ·
												{pluralMessage(
													artist.track_count,
													'library.trackCountOne',
													'library.trackCountMany'
												)}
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
								{tr('library.noAlbums')}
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
								{tr('library.noSongs')}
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
									{tr('library.songLimit')}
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
