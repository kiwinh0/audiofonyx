<script lang="ts">
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onMount } from 'svelte';
	import { provideLibraryFavorites } from '#lib/library-favorites.svelte.js';
	const favorites = provideLibraryFavorites();
	let bulkFavoriteError = $state(false);
	import { fitHeight } from '#lib/fit-height.js';
	import { dayLabel } from '#lib/relative-time.js';
	import { isComposing } from '#lib/keyboard.js';
	import { LatestRequest } from '#lib/latest.js';
	import { loadLibraryMaintenance } from '#lib/library-maintenance.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { afterNavigate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { MediaQuery } from 'svelte/reactivity';
	import { Info, LoaderCircle, RefreshCw, Search, SlidersHorizontal, X } from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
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
	let sort = $state('recent');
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
	let typing: ReturnType<typeof setTimeout> | undefined;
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
					{ value: 'recent', label: tr('library.addedLately') },
					{ value: 'title', label: tr('library.title') },
					{ value: 'artist', label: tr('library.artist') },
					{ value: 'year', label: tr('library.year') },
					{ value: 'tracks', label: tr('library.tracks') }
				]
			: [
					{ value: 'recent', label: tr('library.addedLately') },
					{ value: 'title', label: tr('library.title') },
					{ value: 'artist', label: tr('library.artist') },
					{ value: 'album', label: tr('library.album') },
					{ value: 'year', label: tr('library.year') },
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
			clearTimeout(typing);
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
					getAlbums({ limit: 500, sort, signal }),
					getLibraryFacets(signal),
					getTracks({ limit: 300, sort, signal })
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
					filtersOpen = true;
					const [artistAlbums, artistTracks] = await Promise.all([
						getAlbums({ limit: 500, artistId: found.id, sort, signal }),
						getTracks({ limit: 300, artistId: found.id, sort, signal })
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
						limit: 500,
						artistId: selectedArtist?.id,
						genre: genreFilter || undefined,
						year: yearFilter || undefined,
						sort: view === 'albums' ? sort : 'recent',
						signal
					}),
					getTracks({
						limit: 300,
						artistId: selectedArtist?.id,
						genre: genreFilter || undefined,
						year: yearFilter || undefined,
						sort: view === 'tracks' ? sort : 'recent',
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
		sort = 'recent';
		if (next === 'artists') {
			selectedArtist = null;
			return;
		}
		void refreshBrowse();
	}

	function chooseGenre(value: string) {
		genreFilter = value;
		refreshFiltered();
	}

	function chooseYear(value: string) {
		yearFilter = value;
		refreshFiltered();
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
		refreshFiltered();
	}

	function refreshFiltered() {
		selectedIds = [];
		refreshResults();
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
		const chosen = shownTracks.filter((track) => selectedIds.includes(track.id));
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
		if (activeQuery) void runSearch(activeQuery);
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
			const results = await searchLibrary(q, {
				limit: 100,
				genre: genreFilter || undefined,
				year: yearFilter || undefined,
				signal: request.signal
			});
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

	/** Filters while the reader types, once the typing pauses. */
	function typed() {
		clearTimeout(typing);
		typing = setTimeout(() => void runSearch(), 250);
	}

	function clearSearch() {
		clearTimeout(typing);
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

	const scannedAt = $derived.by(() => {
		if (scan?.state !== 'done' || !scan.finished_at) return '';
		const day = dayLabel(scan.finished_at, locale.language);
		if (!day) return '';
		const time = new Intl.DateTimeFormat(locale.language, {
			hour: 'numeric',
			minute: '2-digit'
		}).format(new Date(scan.finished_at));
		return `${tr('library.scannedAt', { time: `${day}, ${time}` })}`;
	});

	// The text of the filter narrows whichever view is open.
	const shownArtists = $derived(search ? search.artists : artists);
	const shownAlbums = $derived(
		(search ? search.albums : albums).filter(
			(album) => !search || !selectedArtist || album.artist_id === selectedArtist.id
		)
	);
	const shownTracks = $derived(
		(search ? search.tracks : tracks).filter(
			(track) => !search || !selectedArtist || track.artist_id === selectedArtist.id
		)
	);
	const counts = $derived(
		search
			? { artists: shownArtists.length, albums: shownAlbums.length, tracks: shownTracks.length }
			: stats
	);
	const nothing = $derived(
		(view === 'artists' ? shownArtists : view === 'albums' ? shownAlbums : shownTracks).length === 0
	);
	const number = $derived(new Intl.NumberFormat(locale.language));
	// On narrow windows the page scrolls; on wide ones the sheet fills the window and scrolls.
	const wide = new MediaQuery('(min-width: 1024px)');
</script>

<svelte:head><title>{tr('library.heading')} · Audiofonyx</title></svelte:head>
<svelte:window onkeydown={closeFiltersWithEscape} />

<div class="ui-page library">
	<header class="ui-heading">
		<div class="min-w-0">
			<h1>{tr('library.heading')}</h1>
			{#if access.admin && (scanning || scan)}
				<div class="scan">
					<p role="status" aria-atomic="true">
						{#if scanning}
							{tr('library.scanning')}{scan?.found
								? ` · ${pluralMessage(scan.found, 'library.foundOne', 'library.foundMany')}`
								: '…'}
						{:else if scan?.state === 'failed'}
							{tr('library.scanFailed')}
						{:else if scan?.state === 'done'}
							{[scannedAt || tr('library.scanComplete'), ...scanChanges].join(' · ')}
						{/if}
					</p>
					{#if scan?.state === 'done' && !scanning}
						<details>
							<summary aria-label={tr('library.scanDetails')} title={tr('library.scanDetails')}>
								<Info size={14} aria-hidden="true" />
							</summary>
							<div class="scan-details">
								<strong>{tr('library.lastScan')}</strong>
								<p>{tr('library.scanIncludesAllMedia')}</p>
								<ul>
									<li>{pluralMessage(scan.added, 'library.addedOne', 'library.addedMany')}</li>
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
				</div>
			{/if}
		</div>
		{#if access.admin && directories.length > 0}
			<div class="ui-heading__actions">
				<button type="button" class="ui-button" onclick={beginScan} disabled={scanning || loading}>
					<span class:motion-safe:animate-spin={scanning}>
						<RefreshCw size={15} aria-hidden="true" />
					</span>
					{tr('library.scanAction')}
				</button>
			</div>
		{/if}
	</header>

	{#if !scanning && scan?.state === 'failed'}
		<div class="ui-alert" role="alert">
			<p>
				{scan.empty_folders?.length
					? tr('library.scanEmptyFolder', { folders: scan.empty_folders.join(', ') })
					: scan.error || tr('library.unknown')}
			</p>
		</div>
	{/if}
	{#if error}
		<div class="ui-alert" role="alert">
			<p>{error}</p>
			<button type="button" class="ui-button ui-button--small" onclick={() => void loadLibrary()}>
				{tr('library.retry')}
			</button>
		</div>
	{/if}

	{#if hasStats && stats.tracks === 0}
		<section class="ui-sheet ui-empty">
			<b>{tr('library.emptyTitle')}</b>
			<p>{tr(access.admin ? 'library.emptyHelp' : 'library.emptyListener')}</p>
			{#if access.admin}
				<div>
					<a class="ui-button ui-button--main" href={resolve('/settings?seccion=biblioteca')}>
						{tr('settings.add')}
					</a>
				</div>
			{/if}
		</section>
	{:else if loading || hasStats}
		<section
			class="ui-sheet sheet"
			aria-label={tr('library.content')}
			aria-busy={loading || browseLoading || searching}
			{@attach wide.current && fitHeight}
		>
			<div class="tools" role="group" aria-label={tr('library.organize')}>
				<div class="ui-tabs" role="group" aria-label={tr('library.view')}>
					{#each libraryViews as option (option.value)}
						<button
							type="button"
							aria-pressed={view === option.value}
							onclick={() => chooseView(option.value)}
						>
							{option.label}
							{#if hasStats}<small>{number.format(counts[option.value])}</small>{/if}
						</button>
					{/each}
				</div>
				<form
					role="search"
					aria-label={tr('library.localSearch')}
					class="filter"
					onsubmit={(event) => {
						event.preventDefault();
						void runSearch();
					}}
				>
					<Search size={15} aria-hidden="true" />
					<input
						bind:this={localSearchInput}
						bind:value={query}
						oninput={typed}
						type="search"
						placeholder={tr('library.filterHint')}
						aria-label={tr('library.localSubmit')}
					/>
					{#if searching}
						<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
					{:else if query}
						<button
							type="button"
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
				</form>
				{#if view !== 'artists'}
					<select
						class="ui-select"
						aria-label={tr('library.sort')}
						value={sort}
						disabled={search !== null}
						onchange={(event) => chooseSort(event.currentTarget.value)}
					>
						{#each sortOptions as option (option.value)}
							<option value={option.value}>{option.label}</option>
						{/each}
					</select>
					<button
						bind:this={filterTrigger}
						type="button"
						class="ui-button toggle"
						aria-expanded={filtersOpen}
						aria-controls={filtersOpen ? 'library-filters' : undefined}
						onclick={() => (filtersOpen = !filtersOpen)}
					>
						<SlidersHorizontal size={15} aria-hidden="true" />
						{tr('library.filters')}
						{#if activeFilterCount > 0}
							<b
								aria-label={pluralMessage(
									activeFilterCount,
									'library.activeOne',
									'library.activeMany'
								)}
							>
								{activeFilterCount}
							</b>
						{/if}
					</button>
				{/if}
				{#if view === 'tracks'}
					<button
						type="button"
						class="ui-button toggle"
						aria-pressed={selecting}
						onclick={toggleSelecting}
					>
						{tr(selecting ? 'library.cancel' : 'library.select')}
					</button>
				{/if}
			</div>

			{#if filtersOpen && view !== 'artists'}
				<div
					id="library-filters"
					class="strip facets"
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
					<button
						type="button"
						class="ui-button"
						disabled={activeFilterCount === 0}
						onclick={clearAllFilters}
					>
						{tr('library.clearAll')}
					</button>
				</div>
			{/if}

			{#if view === 'tracks' && selecting}
				<div role="toolbar" aria-label={tr('library.selectionActions')} class="strip">
					<span class="selected">{tr('library.selected', { count: selectedIds.length })}</span>
					<button
						type="button"
						class="ui-button ui-button--small"
						disabled={selectedIds.length === 0}
						onclick={bulkQueue}
					>
						{tr('library.addQueue')}
					</button>
					<button
						type="button"
						class="ui-button ui-button--small"
						disabled={!favorites.ready || selectedIds.length === 0}
						onclick={() => void bulkFavorite()}
					>
						{tr('library.favorite')}
					</button>
					{#if access.admin}
						<button
							type="button"
							class="ui-button ui-button--small"
							disabled={selectedIds.length === 0}
							onclick={() => void bulkRemove(false)}
						>
							{tr('library.removeLibrary')}
						</button>
						<button
							type="button"
							class="ui-button ui-button--small ui-button--danger"
							disabled={selectedIds.length === 0}
							onclick={() => void bulkRemove(true)}
						>
							{tr('library.deleteDisk')}
						</button>
					{/if}
				</div>
			{/if}
			{#if bulkFavoriteError}
				<p class="problem" role="alert">{tr('detail.favoriteError')}</p>
			{/if}
			{#if searchError}<p class="problem" role="alert">{searchError}</p>{/if}

			<div class="body" class:body--songs={view === 'tracks'}>
				{#if loading && !hasStats}
					<div class="grid" aria-hidden="true">
						{#each Array.from({ length: 14 }, (_, index) => index) as skeleton (skeleton)}
							<div class="skeleton motion-safe:animate-pulse"></div>
						{/each}
					</div>
					<p class="sr-only" role="status">{tr('library.refresh')}</p>
				{:else if nothing}
					<div class="ui-empty">
						<b>
							{search
								? tr('library.noResults', { query: activeQuery })
								: tr(
										view === 'artists'
											? 'library.noArtists'
											: view === 'albums'
												? 'library.noAlbums'
												: 'library.noSongs'
									)}
						</b>
						{#if search}
							<p>{tr('library.tryAgain')}</p>
						{/if}
					</div>
				{:else if view === 'artists'}
					<ul class="grid">
						{#each shownArtists as artist (artist.id)}
							{@const art = artistArtwork[artist.id]}
							<li class="min-w-0">
								<a
									href={resolve('/library/artists/[id]', { id: artist.id })}
									aria-label={tr('library.openArtist', { name: artist.name })}
									class="artist"
								>
									<span class="portrait">
										{#if art && !artworkFailed[art.trackId]}
											<img
												src={trackCoverUrl(art.trackId, 400)}
												alt=""
												loading="lazy"
												onerror={() => (artworkFailed[art.trackId] = true)}
											/>
										{:else}
											<span aria-hidden="true">
												{artist.name.charAt(0).toLocaleUpperCase()}
											</span>
										{/if}
									</span>
									<span class="ui-text">
										<b dir="auto" title={artist.name}>{artist.name}</b>
										<small>
											{pluralMessage(
												artist.album_count,
												'library.albumCountOne',
												'library.albumCountMany'
											)} · {pluralMessage(artist.track_count, 'shared.songOne', 'shared.songMany')}
										</small>
									</span>
								</a>
							</li>
						{/each}
					</ul>
				{:else if view === 'albums'}
					<div class="grid">
						{#each shownAlbums as album (album.id)}
							<AlbumCard {album} showYear onRemoved={refreshResults} />
						{/each}
					</div>
				{:else}
					<TrackList
						tracks={shownTracks}
						table
						onRemoved={refreshResults}
						onChanged={refreshResults}
						selectable={selecting}
						{selectedIds}
						onToggleSelect={toggleSelect}
					/>
					{#if !search && tracks.length >= 300}
						<p class="note">{tr('library.songLimit')}</p>
					{/if}
				{/if}
				{#if search}
					<p class="note">
						<a class="ui-link" href={resolve(`/search?q=${encodeURIComponent(activeQuery)}`)}>
							{tr('library.alsoCatalog')}
						</a>
					</p>
				{/if}
			</div>
		</section>
	{/if}
</div>

<style>
	.scan {
		display: flex;
		align-items: center;
		gap: 0.35rem;
		margin-top: 0.3rem;
	}
	.scan > p {
		margin: 0;
	}
	.scan details {
		position: relative;
	}
	.scan summary {
		display: grid;
		place-items: center;
		width: 1.5rem;
		height: 1.5rem;
		border-radius: 0.4rem;
		color: var(--muted);
		cursor: pointer;
		list-style: none;
	}
	.scan summary::-webkit-details-marker {
		display: none;
	}
	.scan summary:hover {
		background: var(--surface-raised);
		color: var(--ink);
	}
	.scan-details {
		position: absolute;
		inset-block-start: calc(100% + 0.35rem);
		inset-inline-end: 0;
		z-index: 30;
		width: min(17rem, 80vw);
		padding: 0.8rem 0.9rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.75rem;
		background: var(--surface);
		box-shadow: 0 10px 30px -14px var(--shadow);
		color: var(--ink);
		font-size: 0.78rem;
	}
	.scan-details li {
		margin-top: 0.3rem;
	}
	@media (min-width: 640px) {
		.scan-details {
			inset-inline: 0 auto;
		}
	}

	.sheet {
		display: flex;
		flex-direction: column;
	}
	.tools {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		padding: 0.625rem 0.75rem;
		border-bottom: 1px solid var(--line);
	}
	.filter {
		display: flex;
		flex: 1;
		align-items: center;
		gap: 0.56rem;
		min-width: 0;
		height: 2.25rem;
		padding: 0 0.75rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.625rem;
		color: var(--faint);
	}
	.filter:focus-within {
		border-color: var(--native-mint);
	}
	.filter input {
		flex: 1;
		min-width: 0;
		background: none;
		color: var(--ink);
		font-size: 0.8125rem;
		outline: 0;
	}
	.filter input::-webkit-search-cancel-button {
		display: none;
	}
	.filter button {
		color: var(--muted);
	}
	.toggle:is([aria-pressed='true'], [aria-expanded='true']) {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.toggle b {
		color: var(--native-mint);
		font-variant-numeric: tabular-nums;
	}
	.strip {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
		padding: 0.625rem 0.75rem;
		border-bottom: 1px solid var(--line);
	}
	.facets {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr)) auto;
	}
	.selected {
		margin-inline-end: auto;
		color: var(--ink);
		font-size: 0.8125rem;
		font-weight: 550;
	}
	.problem {
		padding: 0.5rem 0.9rem 0;
		color: var(--danger);
		font-size: 0.8125rem;
	}
	.body {
		flex: 1;
		min-height: 0;
		overflow: auto;
		padding: 0.75rem;
		border-radius: 0 0 1rem 1rem;
		overscroll-behavior: contain;
	}
	.body--songs {
		padding-block: 0 0.5rem;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(142px, 1fr));
		gap: 0.625rem;
	}
	.skeleton {
		aspect-ratio: 0.8;
		border-radius: 0.8125rem;
		background: var(--surface-raised);
	}
	.artist {
		display: block;
		padding: 0.625rem;
		border: 1px solid var(--line);
		border-radius: 0.8125rem;
		font-size: 0.845rem;
		text-align: center;
	}
	.artist:hover {
		border-color: var(--line-strong);
		background: var(--surface-raised);
	}
	.artist:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.artist small {
		font-size: 0.75rem;
	}
	.portrait {
		display: grid;
		place-items: center;
		aspect-ratio: 1;
		margin-bottom: 0.56rem;
		overflow: hidden;
		border-radius: 50%;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
		font-size: 2.25rem;
		font-weight: 600;
	}
	.portrait img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.note {
		padding: 0.75rem 0.25rem 0.25rem;
		color: var(--muted);
		font-size: 0.78rem;
	}
	@container (max-width: 820px) {
		.tools {
			flex-wrap: wrap;
		}
		.tools .ui-tabs {
			margin-inline-end: auto;
		}
		.filter {
			order: 3;
			flex-basis: 100%;
		}
	}
	@container (max-width: 600px) {
		.tools .ui-tabs {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
			width: 100%;
		}
		.tools .ui-tabs button {
			padding-inline: 0.3rem;
		}
		.filter {
			order: 0;
		}
		.tools > :is(.ui-select, .ui-button) {
			flex: 1;
		}
		.facets,
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
