<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onDestroy, onMount, type Component } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import {
		ArrowUpRight,
		CircleCheck,
		Disc3,
		Download,
		LibraryBig,
		ListMusic,
		LoaderCircle,
		Search,
		UserRound
	} from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import CatalogAlbumCard from '#lib/components/CatalogAlbumCard.svelte';
	import CatalogArtistCard from '#lib/components/CatalogArtistCard.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import TrackList from '#lib/components/TrackList.svelte';
	import {
		getLibraryFacets,
		searchLibrary,
		searchRemote,
		type Candidate,
		type CatalogSearchResults,
		type CatalogTrack,
		type LibraryFacets,
		type SearchResults,
		type Track,
		type Wanted
	} from '#lib/api/client.js';
	import { searchCatalogParts } from '#lib/catalog-search.js';
	import { withTrack, withoutAlbum, withoutTrack } from '#lib/search-results.js';
	import { formatDurationMs } from '#lib/format.js';
	import { albumInLocal, artistInLocal, inWishlist, trackInLocal } from '#lib/match.js';

	type Source = 'catalog' | 'library' | 'ytmusic' | 'youtube' | 'soundcloud';
	type LocalFilter = 'all' | 'artists' | 'albums' | 'tracks' | 'compilations' | 'playlists';
	type RemoteFilter = 'all' | 'artists' | 'albums' | 'tracks';

	type RemoteAlbum = {
		key: string;
		artistKey: string;
		title: string;
		artist: string;
		tracks: Candidate[];
	};
	type RemoteArtist = {
		key: string;
		name: string;
		albums: RemoteAlbum[];
		tracks: Candidate[];
	};
	const recentSearchKey = 'audiofonyx.recentSearches';

	let sources: { id: Source; label: string }[] = $derived([
		{ id: 'catalog', label: tr('search.catalog') },
		{ id: 'library', label: tr('search.my_library') },
		{ id: 'ytmusic', label: 'YouTube Music' },
		{ id: 'youtube', label: 'YouTube' },
		{ id: 'soundcloud', label: 'SoundCloud' }
	]);

	let query = $state('');
	let source = $state<Source>('catalog');
	let filter = $state<LocalFilter>('all');
	let remoteFilter = $state<RemoteFilter>('all');
	let catalogFilter = $state<RemoteFilter>('all');
	let genreFilter = $state('');
	let yearFilter = $state('');
	let facets = $state<LibraryFacets>({ genres: [], years: [] });
	let local = $state<SearchResults | null>(null);
	let catalogResults = $state<CatalogSearchResults | null>(null);
	let catalogLocal = $state<SearchResults | null>(null);
	let wantedList = $state<Wanted[]>([]);
	let remote = $state<Candidate[]>([]);
	let remoteSearched = $state(false);
	let remoteArtistKey = $state<string | null>(null);
	let remoteAlbumKey = $state<string | null>(null);
	let searching = $state(false);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let queued = $state<Record<string, 'loading' | 'done'>>({});
	let recentSearches = $state<string[]>([]);
	let activeSearch: AbortController | null = null;
	let activeQuery = $state('');
	let catalogSubmittedQuery = $state('');
	let catalogPending = $state(false);
	let catalogFailed = $state(false);
	let catalogLocalPending = $state(false);
	let catalogLocalFailed = $state(false);

	onDestroy(() => activeSearch?.abort());

	let sourceLabel = $derived(sources.find((entry) => entry.id === source)?.label ?? '');
	let artists = $derived(local?.artists ?? []);
	let albums = $derived(local?.albums ?? []);
	let tracks = $derived(local?.tracks ?? []);
	let playlists = $derived(local?.playlists ?? []);
	let compilations = $derived(albums.filter((album) => album.is_compilation));
	let localTotal = $derived(artists.length + albums.length + tracks.length + playlists.length);
	let filters = $derived([
		{ id: 'all' as LocalFilter, label: tr('search.all'), count: localTotal },
		{ id: 'artists' as LocalFilter, label: tr('search.artists'), count: artists.length },
		{ id: 'albums' as LocalFilter, label: tr('search.albums'), count: albums.length },
		{ id: 'tracks' as LocalFilter, label: tr('search.tracks'), count: tracks.length },
		{
			id: 'compilations' as LocalFilter,
			label: tr('search.compilations'),
			count: compilations.length
		},
		{ id: 'playlists' as LocalFilter, label: tr('search.playlists'), count: playlists.length }
	]);
	let currentCount = $derived(
		filter === 'all'
			? localTotal
			: filter === 'artists'
				? artists.length
				: filter === 'albums'
					? albums.length
					: filter === 'tracks'
						? tracks.length
						: filter === 'compilations'
							? compilations.length
							: playlists.length
	);
	let partialCatalog = $derived(catalogResults?.partial ?? []);
	let staleCatalog = $derived(catalogResults?.stale ?? []);
	let categoryNames = $derived({
		artists: tr('search.artists'),
		albums: tr('search.albums'),
		tracks: tr('search.tracks')
	});
	let catalogArtists = $derived(catalogResults?.artists ?? []);
	let catalogAlbums = $derived(catalogResults?.albums ?? []);
	let catalogTracks = $derived(catalogResults?.tracks ?? []);
	let catalogTotal = $derived(catalogArtists.length + catalogAlbums.length + catalogTracks.length);
	let catalogFilters = $derived([
		{ id: 'all' as RemoteFilter, label: tr('search.all'), count: catalogTotal },
		{ id: 'artists' as RemoteFilter, label: tr('search.artists'), count: catalogArtists.length },
		{ id: 'albums' as RemoteFilter, label: tr('search.albums'), count: catalogAlbums.length },
		{ id: 'tracks' as RemoteFilter, label: tr('search.tracks'), count: catalogTracks.length }
	]);
	let catalogCurrentCount = $derived(
		catalogFilter === 'all'
			? catalogTotal
			: catalogFilter === 'artists'
				? catalogArtists.length
				: catalogFilter === 'albums'
					? catalogAlbums.length
					: catalogTracks.length
	);
	let catalogVisibleTracks = $derived(
		catalogFilter === 'all' ? catalogTracks.slice(0, 8) : catalogTracks
	);
	let catalogLocalArtistNames = $derived(
		(catalogLocal?.artists ?? []).map((artist) => artist.name)
	);
	let catalogLocalAlbums = $derived(catalogLocal?.albums ?? []);
	let catalogLocalTracks = $derived(catalogLocal?.tracks ?? []);
	let catalogLocalPlaylists = $derived(catalogLocal?.playlists ?? []);
	let catalogLocalCount = $derived(
		catalogLocalArtistNames.length +
			catalogLocalAlbums.length +
			catalogLocalTracks.length +
			catalogLocalPlaylists.length
	);

	function catalogArtistOwned(artist: { name: string }): boolean {
		return artistInLocal(artist.name, catalogLocalArtistNames);
	}

	function catalogAlbumOwned(album: { title: string; artist: string }): boolean {
		return albumInLocal(album, catalogLocalAlbums);
	}

	function catalogTrackOwned(track: { title: string; artist: string }): boolean {
		return trackInLocal(track, catalogLocalTracks);
	}

	function catalogTrackWanted(track: { title: string; artist: string }): boolean {
		return inWishlist(track, wantedList);
	}

	let remoteArtists = $derived.by(() => groupRemoteCandidates(remote));
	let remoteAlbums = $derived(remoteArtists.flatMap((artist) => artist.albums));
	let remoteSelectedArtist = $derived(
		remoteArtists.find((artist) => artist.key === remoteArtistKey) ?? null
	);
	let remoteSelectedAlbum = $derived(
		remoteAlbums.find((album) => album.key === remoteAlbumKey) ?? null
	);
	let remoteVisibleAlbums = $derived(
		remoteSelectedArtist ? remoteSelectedArtist.albums : remoteAlbums
	);
	let remoteVisibleTracks = $derived(
		remoteSelectedAlbum
			? remoteSelectedAlbum.tracks
			: remoteSelectedArtist
				? remoteSelectedArtist.tracks
				: remote
	);
	let remoteFilters = $derived([
		{
			id: 'all' as RemoteFilter,
			label: tr('search.all'),
			count: remoteArtists.length + remoteAlbums.length + remote.length
		},
		{ id: 'artists' as RemoteFilter, label: tr('search.artists'), count: remoteArtists.length },
		{ id: 'albums' as RemoteFilter, label: tr('search.albums'), count: remoteAlbums.length },
		{ id: 'tracks' as RemoteFilter, label: tr('search.tracks'), count: remote.length }
	]);
	let lastNavigation = '';
	onMount(() => {
		getLibraryFacets()
			.then((result) => {
				facets = result;
			})
			.catch(() => {
				// Search still works without the optional filter dropdowns.
			});
		try {
			const stored: unknown = JSON.parse(localStorage.getItem(recentSearchKey) ?? '[]');
			if (Array.isArray(stored)) {
				recentSearches = stored
					.filter((item: unknown): item is string => typeof item === 'string')
					.slice(0, 8);
			}
		} catch {
			// A malformed history must never block search.
		}
	});

	afterNavigate(() => {
		const nextQuery = page.url.searchParams.get('q') ?? '';
		const requested = page.url.searchParams.get('source');
		const nextSource: Source =
			requested && sources.some((entry) => entry.id === requested)
				? (requested as Source)
				: 'catalog';
		const key = `${nextSource}\u0000${nextQuery}`;
		if (key === lastNavigation) return;
		lastNavigation = key;
		query = nextQuery;
		source = nextSource;
		filter = 'all';
		remoteFilter = 'all';
		catalogFilter = 'all';
		genreFilter = '';
		yearFilter = '';
		local = null;
		catalogResults = null;
		catalogLocal = null;
		wantedList = [];
		remote = [];
		remoteSearched = false;
		remoteArtistKey = null;
		remoteAlbumKey = null;
		error = null;
		notice = null;
		queued = {};
		void runSearch();
	});

	function chooseSource(next: Source) {
		if (source === next) return;
		source = next;
		lastNavigation = '';
		filter = 'all';
		remoteFilter = 'all';
		catalogFilter = 'all';
		local = null;
		catalogResults = null;
		catalogLocal = null;
		wantedList = [];
		remote = [];
		remoteSearched = false;
		remoteArtistKey = null;
		remoteAlbumKey = null;
		error = null;
		notice = null;
		void runSearch();
	}

	async function runSearch() {
		const q = query.trim();
		activeSearch?.abort();
		const controller = new AbortController();
		activeSearch = controller;
		const { signal } = controller;
		activeQuery = q;
		catalogSubmittedQuery = '';
		catalogPending = false;
		catalogFailed = false;
		catalogLocalPending = false;
		catalogLocalFailed = false;
		error = null;
		notice = null;
		if (!q) {
			local = null;
			catalogResults = null;
			catalogLocal = null;
			wantedList = [];
			remote = [];
			remoteSearched = false;
			searching = false;
			return;
		}
		rememberSearch(q);
		searching = true;
		try {
			if (source === 'catalog') {
				catalogSubmittedQuery = q;
				catalogPending = true;
				catalogLocalPending = true;
				catalogResults = null;
				catalogLocal = null;
				wantedList = [];
				catalogFilter = 'all';
				await searchCatalogParts(
					q,
					signal,
					{
						library: (result) => {
							catalogLocalPending = false;
							if ('value' in result) catalogLocal = result.value;
							else catalogLocalFailed = true;
						},
						catalog: (result) => {
							catalogPending = false;
							if ('value' in result) catalogResults = result.value;
							else catalogFailed = true;
						},
						wanted: (result) => {
							wantedList = result;
						}
					},
					access.admin
				);
			} else if (source === 'library') {
				const result = await searchLibrary(q, {
					limit: 50,
					genre: genreFilter || undefined,
					year: yearFilter || undefined,
					signal
				});
				if (!signal.aborted) local = result;
			} else {
				const result = await searchRemote(q, source, signal);
				if (!signal.aborted) {
					remote = result.candidates;
					remoteSearched = true;
					remoteFilter = 'all';
					remoteArtistKey = null;
					remoteAlbumKey = null;
				}
			}
		} catch (cause) {
			if (signal.aborted) return;
			error =
				source === 'catalog'
					? tr('search.could_not_reach_the_catalog_try_again_in_a_few_seconds')
					: source === 'library'
						? tr('search.library_search_failed_try_again')
						: tr('search.external_error', { source: sourceLabel });
			if (!(cause instanceof Error)) error = tr('search.search_failed');
		} finally {
			if (!signal.aborted) searching = false;
		}
	}

	function submitSearch() {
		// The address keeps the earlier search; asking for that one again must run it.
		lastNavigation = '';
		void runSearch();
	}

	function rememberSearch(value: string) {
		const term = value.trim();
		if (!term) return;
		recentSearches = [
			term,
			...recentSearches.filter((item) => item.toLowerCase() !== term.toLowerCase())
		].slice(0, 8);
		try {
			localStorage.setItem(recentSearchKey, JSON.stringify(recentSearches));
		} catch {
			// Storage can be unavailable; history remains in memory.
		}
	}

	function clearRecentSearches() {
		recentSearches = [];
		try {
			localStorage.removeItem(recentSearchKey);
		} catch {
			// Ignore storage failures.
		}
	}

	function chooseGenre(value: string) {
		genreFilter = value;
		if (query.trim()) void runSearch();
	}

	function chooseYear(value: string) {
		yearFilter = value;
		if (query.trim()) void runSearch();
	}

	function clearSearchFilters() {
		genreFilter = '';
		yearFilter = '';
		if (query.trim()) void runSearch();
	}

	function chooseRemoteFilter(next: RemoteFilter) {
		remoteFilter = next;
		remoteArtistKey = null;
		remoteAlbumKey = null;
	}

	function openRemoteArtist(artist: RemoteArtist) {
		remoteArtistKey = artist.key;
		remoteAlbumKey = null;
		remoteFilter = 'albums';
	}

	function openRemoteAlbum(album: RemoteAlbum) {
		remoteArtistKey = album.artistKey;
		remoteAlbumKey = album.key;
		remoteFilter = 'tracks';
	}

	function openRemoteAll() {
		remoteArtistKey = null;
		remoteAlbumKey = null;
		remoteFilter = 'all';
	}

	function groupRemoteCandidates(candidates: Candidate[]): RemoteArtist[] {
		const artists: Record<string, RemoteArtist> = {};
		for (const candidate of candidates) {
			const name = (candidate.artist || candidate.uploader || tr('search.no_artist')).trim();
			const artistKey = normalizeGroupName(name) || 'sin-artista';
			let artist = artists[artistKey];
			if (!artist) {
				artist = { key: artistKey, name, albums: [], tracks: [] };
				artists[artistKey] = artist;
			}
			artist.tracks.push(candidate);
			const albumTitle = (candidate.album || '').trim();
			if (!albumTitle) continue;
			const albumKey = `${artistKey}|${normalizeGroupName(albumTitle)}`;
			let album = artist.albums.find((entry) => entry.key === albumKey);
			if (!album) {
				album = { key: albumKey, artistKey, title: albumTitle, artist: name, tracks: [] };
				artist.albums.push(album);
			}
			album.tracks.push(candidate);
		}
		return Object.values(artists);
	}

	function normalizeGroupName(value: string): string {
		return value.trim().toLocaleLowerCase().replace(/\s+/g, ' ');
	}

	function initial(value: string): string {
		return value.trim().charAt(0).toLocaleUpperCase() || '?';
	}

	function albumRemoved(id: string) {
		local = withoutAlbum(local, id);
		catalogLocal = withoutAlbum(catalogLocal, id);
	}

	function trackRemoved(track: Track) {
		local = withoutTrack(local, track.id);
		catalogLocal = withoutTrack(catalogLocal, track.id);
	}

	function trackChanged(track: Track) {
		local = withTrack(local, track);
		catalogLocal = withTrack(catalogLocal, track);
	}

	async function enqueueCandidate(candidate: Candidate) {
		if (queued[candidate.url] === 'loading' || queued[candidate.url] === 'done') return;
		error = null;
		notice = null;
		queued = { ...queued, [candidate.url]: 'loading' };
		try {
			await access.submit({
				source_url: candidate.url,
				title: candidate.title,
				artist: candidate.artist,
				album: candidate.album,
				duration_ms: candidate.duration_ms
			});
			queued = { ...queued, [candidate.url]: 'done' };
			notice = access.admin
				? tr('search.queued_title', { title: candidate.title })
				: tr('search.request_sent_awaiting_approval');
		} catch {
			const next = { ...queued };
			delete next[candidate.url];
			queued = next;
			error = tr('search.could_not_complete_the_action_check_the_request_or_try_again');
		}
	}

	async function enqueueCatalogTrack(track: CatalogTrack) {
		const key = `catalog:${track.id}`;
		if (queued[key] === 'loading' || queued[key] === 'done') return;
		error = null;
		notice = null;
		queued = { ...queued, [key]: 'loading' };
		try {
			await access.submit({
				title: track.title,
				artist: track.artist,
				album: track.album,
				duration_ms: track.duration_ms,
				cover_url: track.cover_medium
			});
			queued = { ...queued, [key]: 'done' };
			notice = access.admin
				? tr('search.queued_title', { title: track.title })
				: tr('search.request_sent_awaiting_approval');
		} catch {
			const next = { ...queued };
			delete next[key];
			queued = next;
			error = tr('search.could_not_complete_the_action_check_the_request_or_try_again');
		}
	}
</script>

<svelte:head><title>{tr('search.search_audiofonyx')}</title></svelte:head>

{#snippet searchStarter(data: {
	icon: Component;
	title: string;
	description: string;
	hints: string[];
	link?: { href: '/downloads'; label: string };
})}
	{@const Icon = data.icon}
	<section
		class="mt-5 grid grid-cols-1 gap-6 rounded-panel border border-dashed border-line-strong bg-surface/55 p-6 sm:grid-cols-[minmax(0,1fr)_minmax(15rem,0.55fr)] sm:items-center sm:p-8"
	>
		<div class="flex items-start gap-4">
			<span
				class="grid size-12 shrink-0 place-items-center rounded-full border border-line bg-surface text-accent"
			>
				<Icon size={21} />
			</span>
			<div>
				<h2 class="font-display text-3xl font-bold tracking-[-0.045em] text-ink sm:text-[2.1rem]">
					{data.title}
				</h2>
				<p class="mt-2 max-w-2xl text-sm leading-relaxed text-muted">{data.description}</p>
				{#if data.link}
					<a
						href={resolve(data.link.href)}
						class="mt-4 inline-flex items-center gap-1.5 text-xs font-semibold text-accent underline decoration-accent/40 underline-offset-4 transition hover:decoration-accent"
					>
						{data.link.label}
					</a>
				{/if}
			</div>
		</div>
		<ul class="grid gap-2.5 border-t border-line pt-4 sm:border-s sm:border-t-0 sm:ps-6 sm:pt-0">
			{#each data.hints as hint, index (hint)}
				<li class="flex items-baseline gap-3 text-xs leading-relaxed text-muted">
					<span class="font-mono text-[9px] text-accent">{String(index + 1).padStart(2, '0')}</span>
					<span>{hint}</span>
				</li>
			{/each}
		</ul>
	</section>
{/snippet}

<div class="mx-auto max-w-[1480px]">
	<PageHeader
		kicker={tr('search.explore')}
		title={tr('search.find_your_next')}
		accent={tr('search.favorite')}
		description={tr('search.description')}
	>
		<form
			class="flex flex-col gap-2.5 sm:flex-row"
			role="search"
			onsubmit={(event) => {
				event.preventDefault();
				submitSearch();
			}}
		>
			<label class="sr-only" for="global-search-query">
				{tr('search.searchIn', { source: sourceLabel })}
			</label>
			<div class="relative min-w-0 flex-1">
				<Search
					class="pointer-events-none absolute start-5 top-1/2 -translate-y-1/2 text-accent"
					size={20}
					aria-hidden="true"
				/>
				<input
					id="global-search-query"
					bind:value={query}
					type="search"
					name="q"
					autocomplete="off"
					placeholder={source === 'library'
						? tr('search.artist_album_track_playlist')
						: tr('search.artist_album_or_track')}
					class="h-14 w-full rounded-[1.15rem] border border-line-strong/70 bg-canvas/55 ps-14 pe-5 text-base text-ink transition placeholder:text-faint focus:border-accent/70 focus:bg-canvas focus:outline-none"
				/>
			</div>
			<button
				type="submit"
				disabled={!query.trim() || (searching && query.trim() === activeQuery)}
				class="inline-flex h-14 items-center justify-center gap-2 rounded-[1.15rem] bg-accent px-7 text-sm font-semibold text-accent-ink transition disabled:cursor-not-allowed disabled:opacity-40"
			>
				{#if searching}
					<LoaderCircle class="animate-spin" size={17} />
				{:else}
					<Search size={17} />
				{/if}
				{tr('shared.searchAction')}
			</button>
		</form>

		<div class="mt-4 flex flex-wrap items-center justify-between gap-3">
			<div
				class="flex flex-wrap items-center gap-2"
				role="group"
				aria-label={tr('search.choose_search_source')}
			>
				{#each sources as entry (entry.id)}
					<button
						type="button"
						aria-pressed={source === entry.id}
						onclick={() => chooseSource(entry.id)}
						class={[
							'rounded-full border px-3.5 py-1.5 text-xs font-medium transition',
							source === entry.id
								? 'border-accent bg-accent text-accent-ink'
								: 'border-line bg-canvas/30 text-muted hover:border-line-strong hover:text-ink'
						]}
					>
						{entry.label}
					</button>
				{/each}
			</div>
			<p class="hidden font-mono text-[9px] tracking-[0.16em] text-faint uppercase sm:block">
				{tr('search.activeSource')} · <span class="text-ink">{sourceLabel}</span>
			</p>
		</div>
	</PageHeader>

	{#if !query.trim() && recentSearches.length > 0}
		<div class="mt-3 flex flex-wrap items-center gap-2">
			<span class="font-mono text-[10px] tracking-[0.16em] text-faint uppercase">
				{tr('search.recent_searches')}
			</span>
			{#each recentSearches as term (term)}
				<button
					type="button"
					onclick={() => {
						query = term;
						void runSearch();
					}}
					class="rounded-full border border-line bg-surface px-3 py-1.5 text-xs text-muted transition hover:border-accent hover:text-accent"
				>
					{term}
				</button>
			{/each}
			<button
				type="button"
				onclick={clearRecentSearches}
				class="text-xs text-faint underline decoration-ink/20 underline-offset-4 hover:text-ink"
			>
				{tr('shared.clear')}
			</button>
		</div>
	{/if}

	{#if error}
		<p class="mt-5 border-s-2 border-danger ps-4 text-sm text-danger">{error}</p>
	{/if}
	{#if notice}
		<div
			class="mt-5 flex flex-wrap items-center gap-x-4 gap-y-2 border-s-2 border-success ps-4 text-sm text-ink"
		>
			<span class="inline-flex items-center gap-2">
				<CircleCheck size={16} class="text-success" />
				{notice}
			</span>
			<a
				href={resolve('/downloads')}
				class="text-xs font-medium text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent"
			>
				{tr('search.seeDownloads')}
			</a>
		</div>
	{/if}

	{#if searching && source !== 'catalog'}
		<div class="mt-8 grid gap-3" aria-busy="true">
			<p class="text-sm text-muted">
				{tr('search.searchingIn', { source: sourceLabel })}
				{#if source !== 'library'}{tr('search.canTakeAMinute')}{/if}
			</p>
			{#each [0, 1, 2, 3, 4] as row (row)}
				<div class="h-20 animate-pulse rounded-2xl border border-line bg-surface"></div>
			{/each}
		</div>
	{:else if source === 'catalog'}
		{#if catalogSubmittedQuery}
			<section
				class="mt-6 rounded-2xl border border-line bg-surface px-4 py-4 sm:px-6"
				aria-labelledby="catalog-library-heading"
			>
				<div class="flex flex-wrap items-baseline justify-between gap-2">
					<h2 id="catalog-library-heading" class="font-display text-xl font-medium text-ink">
						{tr('search.in_my_library')}
					</h2>
					{#if catalogLocalCount > 0}
						<button
							type="button"
							onclick={() => {
								query = catalogSubmittedQuery;
								chooseSource('library');
							}}
							class="inline-flex items-center gap-1 text-xs font-medium text-accent hover:underline"
						>
							{tr('shared.seeAllCount', { count: catalogLocalCount })}
							<ArrowUpRight size={14} />
						</button>
					{/if}
				</div>
				{#if catalogLocalPending}
					<p class="mt-2 text-sm text-muted" role="status">{tr('search.searching_your_library')}</p>
				{:else if catalogLocalFailed}
					<p class="mt-2 text-sm text-danger" role="status">
						{tr('search.could_not_search_your_library')}
					</p>
				{:else if catalogLocalCount === 0}
					<p class="mt-2 text-sm text-muted">{tr('search.no_matches_in_your_library')}</p>
				{:else}
					{#if catalogLocalTracks.length > 0}
						<TrackList
							tracks={catalogLocalTracks.slice(0, 5)}
							showAlbum
							onRemoved={trackRemoved}
							onChanged={trackChanged}
						/>
					{/if}
					{#if catalogLocalAlbums.length || catalogLocalArtistNames.length || catalogLocalPlaylists.length}
						<ul class="mt-3 flex flex-wrap gap-2">
							{#each (catalogLocal?.artists ?? []).slice(0, 4) as artist (artist.id)}
								<li>
									<a
										class="inline-flex items-center gap-1 rounded-full border border-line px-3 py-1 text-xs text-ink hover:border-accent"
										href={resolve('/library/artists/[id]', { id: artist.id })}
									>
										<UserRound size={14} aria-hidden="true" />
										{artist.name}
									</a>
								</li>
							{/each}
							{#each catalogLocalAlbums.slice(0, 4) as album (album.id)}
								<li>
									<a
										class="inline-flex items-center gap-1 rounded-full border border-line px-3 py-1 text-xs text-ink hover:border-accent"
										href={resolve('/library/albums/[id]', { id: album.id })}
									>
										<Disc3 size={14} aria-hidden="true" />
										{album.title}
									</a>
								</li>
							{/each}
							{#each catalogLocalPlaylists.slice(0, 4) as playlist (playlist.id)}
								<li>
									<a
										class="inline-flex items-center gap-1 rounded-full border border-line px-3 py-1 text-xs text-ink hover:border-accent"
										href={resolve(`/collection?playlist=${encodeURIComponent(playlist.id)}`)}
									>
										<ListMusic size={14} aria-hidden="true" />
										{playlist.name}
									</a>
								</li>
							{/each}
						</ul>
					{/if}
				{/if}
			</section>
		{/if}
		{#if catalogPending}
			<p class="mt-6 flex items-center gap-2 text-sm text-muted" role="status">
				<LoaderCircle class="animate-spin" size={16} aria-hidden="true" />
				{tr('search.searching_the_external_catalog')}
			</p>
		{:else if catalogFailed}
			<p class="mt-6 border-s-2 border-danger ps-4 text-sm text-danger" role="status">
				{tr('search.could_not_reach_the_external_catalog_try_again_in_a_few_seconds')}
			</p>
		{:else if catalogResults}
			<div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-[13rem_minmax(0,1fr)]">
				<aside>
					<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
						{tr('search.results')}
					</p>
					<div
						class="mt-2 flex gap-2 overflow-x-auto pb-1 lg:flex-col lg:gap-1 lg:overflow-visible lg:pb-0"
					>
						{#each catalogFilters as option (option.id)}
							<button
								type="button"
								aria-pressed={catalogFilter === option.id}
								onclick={() => (catalogFilter = option.id)}
								class={[
									'flex shrink-0 items-center justify-between gap-3 rounded-lg border px-3 py-2 text-start text-xs font-medium transition lg:w-full',
									catalogFilter === option.id
										? 'border-accent bg-accent text-accent-ink'
										: 'border-transparent text-muted hover:border-line-strong hover:bg-surface'
								]}
							>
								<span>{option.label}</span>
								<span
									class={[
										'font-mono text-[10px]',
										catalogFilter === option.id ? 'text-accent-ink/60' : 'text-faint'
									]}
								>
									{option.count}
								</span>
							</button>
						{/each}
					</div>
					<p class="mt-4 text-xs leading-relaxed text-muted">
						{tr('search.deezer_help')}
					</p>
				</aside>

				<section class="min-w-0">
					<div class="flex flex-wrap items-end justify-between gap-3">
						<div>
							<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
								{tr('search.catalog')}
							</p>
							<h2 class="mt-1 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
								«{catalogResults.query}»
							</h2>
						</div>
						<p class="text-xs text-faint">
							{pluralMessage(catalogArtists.length, 'search.artistOne', 'search.artistMany')} · {pluralMessage(
								catalogAlbums.length,
								'shared.releaseOne',
								'shared.releaseMany'
							)} · {pluralMessage(catalogTracks.length, 'shared.songOne', 'shared.songMany')}
						</p>
					</div>

					{#if partialCatalog.length > 0}
						<p class="mt-4 border-s-2 border-danger ps-4 text-sm text-muted" role="status">
							{tr('search.partial')}
							{partialCatalog.map((part) => categoryNames[part]).join(', ')}.
						</p>
					{/if}
					{#if staleCatalog.length > 0}
						<p class="mt-4 border-s-2 border-warning ps-4 text-sm text-muted" role="status">
							{tr('search.cached')}
							{staleCatalog.map((part) => categoryNames[part]).join(', ')}.
						</p>
					{/if}
					{#if catalogCurrentCount === 0}
						<div
							class="mt-6 rounded-2xl border border-dashed border-line-strong bg-surface/60 px-6 py-12 text-center"
						>
							<Disc3 size={28} class="mx-auto text-faint" />
							<p class="mt-4 font-display text-2xl tracking-tight text-ink">
								{partialCatalog.length || staleCatalog.length
									? tr('search.no_matches_in_the_available_sections')
									: tr('search.no_catalog_results')}
							</p>
							<p class="mx-auto mt-2 max-w-md text-sm leading-relaxed text-muted">
								{tr('search.catalog_tip')}
							</p>
						</div>
					{:else}
						{#if catalogFilter === 'all' || catalogFilter === 'artists'}
							{#if catalogArtists.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline gap-3">
										<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
											{tr('search.artists')}
										</h3>
										<span class="font-mono text-[10px] text-faint">
											{catalogArtists.length.toString().padStart(2, '0')}
										</span>
									</div>
									<ul class="mt-3 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
										{#each catalogArtists as artist (artist.id)}
											<li><CatalogArtistCard {artist} inLibrary={catalogArtistOwned(artist)} /></li>
										{/each}
									</ul>
								</section>
							{/if}
						{/if}

						{#if catalogFilter === 'all' || catalogFilter === 'albums'}
							{#if catalogAlbums.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline gap-3">
										<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
											{tr('search.albums_and_releases')}
										</h3>
										<span class="font-mono text-[10px] text-faint">
											{catalogAlbums.length.toString().padStart(2, '0')}
										</span>
									</div>
									<div
										class="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6"
									>
										{#each catalogAlbums as album (album.id)}
											<CatalogAlbumCard {album} inLibrary={catalogAlbumOwned(album)} />
										{/each}
									</div>
								</section>
							{/if}
						{/if}

						{#if catalogFilter === 'all' || catalogFilter === 'tracks'}
							{#if catalogTracks.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline justify-between gap-3">
										<div class="flex items-baseline gap-3">
											<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
												{tr('search.tracks')}
											</h3>
											<span class="font-mono text-[10px] text-faint">
												{catalogTracks.length.toString().padStart(2, '0')}
											</span>
										</div>
										{#if catalogFilter === 'all' && catalogTracks.length > catalogVisibleTracks.length}
											<button
												type="button"
												onclick={() => (catalogFilter = 'tracks')}
												class="text-xs font-medium text-accent"
											>
												{tr('shared.seeAll')}
											</button>
										{/if}
									</div>
									<ul class="mt-3 divide-y divide-line border-y border-line">
										{#each catalogVisibleTracks as track, index (track.id)}
											{@const key = `catalog:${track.id}`}
											{@const state = queued[key]}
											{@const owned = catalogTrackOwned(track)}
											{@const requested = catalogTrackWanted(track)}
											<li
												class="grid grid-cols-1 items-center gap-3 py-3 sm:grid-cols-[2.25rem_3rem_minmax(0,1fr)_auto]"
											>
												<span class="font-mono text-xs text-faint">
													{(index + 1).toString().padStart(2, '0')}
												</span>
												<a
													href={resolve('/catalog/albums/[id]', { id: String(track.album_id) })}
													tabindex="-1"
													aria-hidden="true"
													class="block size-11 overflow-hidden rounded-lg border border-line bg-accent/10"
												>
													{#if track.cover_medium}
														<img
															src={track.cover_medium}
															alt=""
															loading="lazy"
															class="size-full object-cover"
														/>
													{:else}
														<span class="grid size-full place-items-center text-accent">
															<Disc3 size={16} />
														</span>
													{/if}
												</a>
												<div class="min-w-0">
													<a
														href={resolve('/catalog/albums/[id]', { id: String(track.album_id) })}
														class="block truncate font-display text-lg leading-tight font-medium tracking-[-0.025em] text-ink hover:text-accent"
													>
														{track.title}
													</a>
													<p class="mt-1 truncate text-sm text-muted">
														{track.artist}
														{#if track.album}<span class="text-faint"> · {track.album}</span>{/if}
														<span class="text-faint"> · {formatDurationMs(track.duration_ms)}</span>
													</p>
												</div>
												{#if owned}
													<span
														class="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-success/40 bg-success/10 px-4 py-2 text-xs font-semibold text-success"
													>
														<CircleCheck size={14} />
														{tr('shared.inLibrary')}
													</span>
												{:else if catalogLocalPending}
													<span class="text-xs text-muted">
														{tr('search.checking_your_library')}
													</span>
												{:else if requested}
													<span
														class="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-accent/40 bg-accent/10 px-4 py-2 text-xs font-semibold text-accent"
													>
														<LoaderCircle size={14} />
														{access.admin ? tr('search.queued') : tr('search.requested')}
													</span>
												{:else}
													<button
														type="button"
														disabled={state === 'loading' || state === 'done'}
														onclick={() => void enqueueCatalogTrack(track)}
														class={[
															'inline-flex shrink-0 items-center justify-center gap-1.5 rounded-full border px-4 py-2 text-xs font-semibold transition',
															state === 'done'
																? 'border-success/40 bg-success/10 text-success'
																: 'border-line-strong text-ink hover:border-accent hover:bg-accent hover:text-accent-ink disabled:opacity-50'
														]}
													>
														{#if state === 'loading'}
															<LoaderCircle class="animate-spin" size={14} />
															{access.admin ? tr('search.queuing') : tr('search.sending')}
														{:else if state === 'done'}
															<CircleCheck size={14} />
															{access.admin ? tr('search.queued') : tr('search.requested')}
														{:else}
															<Download size={14} />
															{access.admin ? tr('search.download') : tr('search.request')}
														{/if}
													</button>
												{/if}
											</li>
										{/each}
									</ul>
								</section>
							{/if}
						{/if}
					{/if}
				</section>
			</div>
		{:else}
			{@render searchStarter({
				icon: Disc3,
				title: tr('search.the_whole_catalog'),
				description: tr('search.catalog_help'),
				hints: [
					tr('search.open_an_artist_to_see_their_canonical_discography'),
					tr('search.open_an_album_to_see_editions_and_tracks'),
					tr('search.request_a_track_and_follow_its_download')
				]
			})}
		{/if}
	{:else if source === 'library'}
		{#if local}
			<div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-[13rem_minmax(0,1fr)]">
				<aside>
					<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
						{tr('search.results')}
					</p>
					<div
						class="mt-2 flex gap-2 overflow-x-auto pb-1 lg:flex-col lg:gap-1 lg:overflow-visible lg:pb-0"
					>
						{#each filters as option (option.id)}
							<button
								type="button"
								aria-pressed={filter === option.id}
								onclick={() => (filter = option.id)}
								class={[
									'flex shrink-0 items-center justify-between gap-3 rounded-lg border px-3 py-2 text-start text-xs font-medium transition lg:w-full',
									filter === option.id
										? 'border-accent bg-accent text-accent-ink'
										: 'border-transparent text-muted hover:border-line-strong hover:bg-surface'
								]}
							>
								<span>{option.label}</span>
								<span
									class={[
										'font-mono text-[10px]',
										filter === option.id ? 'text-accent-ink/60' : 'text-faint'
									]}
								>
									{option.count}
								</span>
							</button>
						{/each}
					</div>
					<div class="mt-5 border-t border-line pt-4">
						<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
							{tr('search.filters')}
						</p>
						<div class="mt-2 flex flex-wrap items-center gap-2 lg:flex-col lg:items-stretch">
							<label
								class="inline-flex items-center gap-2 text-xs text-muted lg:flex-col lg:items-start"
							>
								{tr('search.genre')}
								<select
									value={genreFilter}
									disabled={searching}
									onchange={(event) => chooseGenre(event.currentTarget.value)}
									class="h-8 rounded-full border border-line bg-surface px-3 text-xs text-ink focus:border-accent/50 focus:outline-none disabled:opacity-50"
								>
									<option value="">{tr('search.all_filters')}</option>
									{#each facets.genres as genre (genre)}
										<option value={genre}>{genre}</option>
									{/each}
								</select>
							</label>
							<label
								class="inline-flex items-center gap-2 text-xs text-muted lg:flex-col lg:items-start"
							>
								{tr('search.year')}
								<select
									value={yearFilter}
									disabled={searching}
									onchange={(event) => chooseYear(event.currentTarget.value)}
									class="h-8 rounded-full border border-line bg-surface px-3 text-xs text-ink focus:border-accent/50 focus:outline-none disabled:opacity-50"
								>
									<option value="">{tr('search.all_filters')}</option>
									{#each facets.years as year (year)}
										<option value={year}>{year}</option>
									{/each}
								</select>
							</label>
							{#if genreFilter || yearFilter}
								<button
									type="button"
									disabled={searching}
									onclick={clearSearchFilters}
									class="self-start font-medium text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent disabled:opacity-40"
								>
									{tr('shared.clearFilters')}
								</button>
							{/if}
						</div>
					</div>
				</aside>

				<section class="min-w-0">
					<div class="flex flex-wrap items-end justify-between gap-3">
						<div>
							<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
								{tr('search.library')}
							</p>
							<h2 class="mt-1 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
								«{local.query}»
							</h2>
						</div>
						<p class="text-xs text-faint">
							{pluralMessage(currentCount, 'search.resultOne', 'search.resultMany')}
						</p>
					</div>

					{#if currentCount === 0}
						<div
							class="mt-6 rounded-2xl border border-dashed border-line-strong bg-surface/60 px-6 py-12 text-center"
						>
							<Disc3 size={28} class="mx-auto text-faint" />
							<p class="mt-4 font-display text-2xl tracking-tight text-ink">
								{tr('search.nothing_to_show_yet')}
							</p>
							<p class="mx-auto mt-2 max-w-md text-sm leading-relaxed text-muted">
								{tr('search.no_library_match', { query: local.query })}
							</p>
							<button
								type="button"
								onclick={() => chooseSource('ytmusic')}
								class="mt-5 inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink"
							>
								{tr('search.searchIn', { source: 'YouTube Music' })}
								<ArrowUpRight size={14} />
							</button>
						</div>
					{:else}
						{#if filter === 'all' || filter === 'artists'}
							{#if artists.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline gap-3">
										<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
											{tr('search.artists')}
										</h3>
										<span class="font-mono text-[10px] text-faint">
											{artists.length.toString().padStart(2, '0')}
										</span>
									</div>
									<ul class="mt-3 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
										{#each artists as artist (artist.id)}
											<li>
												<a
													href={resolve('/library/artists/[id]', { id: artist.id })}
													class="group flex items-center gap-4 rounded-2xl border border-line bg-surface px-4 py-3 transition hover:border-accent hover:bg-surface-raised"
												>
													<span
														class="grid size-12 shrink-0 place-items-center rounded-full border border-line-strong bg-accent/15 text-accent"
													>
														<UserRound size={20} />
													</span>
													<span class="min-w-0 flex-1">
														<span dir="auto" class="block truncate text-sm font-semibold text-ink">
															{artist.name}
														</span>
														<span class="mt-0.5 block text-xs text-muted">
															{artist.album_count}
															{artist.album_count === 1
																? tr('search.album_one')
																: tr('search.album_many')} · {pluralMessage(
																artist.track_count,
																'search.trackOne',
																'search.trackMany'
															)}
														</span>
													</span>
													<ArrowUpRight
														size={15}
														class="shrink-0 text-faint transition group-hover:text-accent"
													/>
												</a>
											</li>
										{/each}
									</ul>
								</section>
							{/if}
						{/if}

						{#if filter === 'all' || filter === 'albums'}
							{#if albums.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline gap-3">
										<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
											{tr('search.albums')}
										</h3>
										<span class="font-mono text-[10px] text-faint">
											{albums.length.toString().padStart(2, '0')}
										</span>
									</div>
									<div
										class="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6"
									>
										{#each albums as album (album.id)}
											<AlbumCard {album} onRemoved={() => albumRemoved(album.id)} />
										{/each}
									</div>
								</section>
							{/if}
						{/if}

						{#if filter === 'compilations'}
							{#if compilations.length > 0}
								<section class="mt-6">
									<p class="max-w-2xl text-sm text-muted">
										{tr('search.compilation_help')}
									</p>
									<div
										class="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6"
									>
										{#each compilations as album (album.id)}
											<AlbumCard {album} onRemoved={() => albumRemoved(album.id)} />
										{/each}
									</div>
								</section>
							{:else}
								<p class="mt-6 text-sm text-muted">
									{tr('search.no_compilations_match_this_search')}
								</p>
							{/if}
						{/if}

						{#if filter === 'all' || filter === 'tracks'}
							{#if tracks.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline gap-3">
										<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
											{tr('search.tracks')}
										</h3>
										<span class="font-mono text-[10px] text-faint">
											{tracks.length.toString().padStart(2, '0')}
										</span>
									</div>
									<div class="mt-3 rounded-2xl border border-line bg-surface px-3 sm:px-5">
										<TrackList
											{tracks}
											showAlbum
											onRemoved={trackRemoved}
											onChanged={trackChanged}
										/>
									</div>
								</section>
							{/if}
						{/if}

						{#if filter === 'all' || filter === 'playlists'}
							{#if playlists.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline gap-3">
										<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
											{tr('search.playlists')}
										</h3>
										<span class="font-mono text-[10px] text-faint">
											{playlists.length.toString().padStart(2, '0')}
										</span>
									</div>
									<ul class="mt-3 grid gap-3 sm:grid-cols-2">
										{#each playlists as playlist (playlist.id)}
											<li>
												<a
													href={resolve(`/collection?playlist=${encodeURIComponent(playlist.id)}`)}
													class="group flex items-center gap-4 rounded-2xl border border-line bg-surface px-4 py-3 transition hover:border-accent"
												>
													<span
														class="grid size-11 shrink-0 place-items-center rounded-xl border border-line bg-accent/12 text-accent"
													>
														<ListMusic size={19} />
													</span>
													<span class="min-w-0 flex-1">
														<span dir="auto" class="block truncate text-sm font-semibold text-ink">
															{playlist.name}
														</span>
														<span class="mt-0.5 block text-xs text-muted">
															{pluralMessage(
																playlist.track_count,
																'search.trackOne',
																'search.trackMany'
															)} · {formatDurationMs(playlist.duration_ms)}
														</span>
													</span>
													<ArrowUpRight
														size={15}
														class="shrink-0 text-faint transition group-hover:text-accent"
													/>
												</a>
											</li>
										{/each}
									</ul>
								</section>
							{/if}
						{/if}
					{/if}
				</section>
			</div>
		{:else}
			{@render searchStarter({
				icon: LibraryBig,
				title: tr('search.your_library_starts_here'),
				description: tr('search.library_help'),
				hints: [
					tr('search.search_by_artist_album_track_or_playlist'),
					tr('search.switch_sources_to_search_beyond_your_library'),
					tr('search.add_a_folder_and_scan_it_if_the_library_is_still_empty')
				],
				link: { href: '/downloads', label: tr('search.have_a_link_go_to_downloads') }
			})}
		{/if}
	{:else}
		{#if remoteSearched}
			{#if remote.length > 0}
				<div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-[13rem_minmax(0,1fr)]">
					<aside>
						<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
							{tr('search.results')}
						</p>
						<div
							class="mt-2 flex gap-2 overflow-x-auto pb-1 lg:flex-col lg:gap-1 lg:overflow-visible lg:pb-0"
						>
							{#each remoteFilters as option (option.id)}
								<button
									type="button"
									aria-pressed={remoteFilter === option.id}
									onclick={() => chooseRemoteFilter(option.id)}
									class={[
										'flex shrink-0 items-center justify-between gap-3 rounded-lg border px-3 py-2 text-start text-xs font-medium transition lg:w-full',
										remoteFilter === option.id
											? 'border-accent bg-accent text-accent-ink'
											: 'border-transparent text-muted hover:border-line-strong hover:bg-surface'
									]}
								>
									<span>{option.label}</span>
									<span
										class={[
											'font-mono text-[10px]',
											remoteFilter === option.id ? 'text-accent-ink/60' : 'text-faint'
										]}
									>
										{option.count}
									</span>
								</button>
							{/each}
						</div>
						<p class="mt-4 text-xs leading-relaxed text-muted">
							{tr('search.remote_tip', { source: sourceLabel })}
						</p>
					</aside>

					<section class="min-w-0">
						<div class="flex flex-wrap items-end justify-between gap-3">
							<div>
								<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
									{sourceLabel}
								</p>
								<h2 class="mt-1 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
									«{query.trim()}»
								</h2>
							</div>
							<p class="text-xs text-faint">
								{pluralMessage(remoteArtists.length, 'search.artistOne', 'search.artistMany')} · {pluralMessage(
									remoteAlbums.length,
									'search.albumOne',
									'search.albumMany'
								)} · {pluralMessage(remote.length, 'shared.songOne', 'shared.songMany')}
							</p>
						</div>

						{#if remoteArtistKey || remoteAlbumKey}
							<nav
								class="mt-3 flex flex-wrap items-center gap-1.5 text-xs"
								aria-label={tr('search.results_navigation')}
							>
								<button
									type="button"
									onclick={openRemoteAll}
									class="rounded-full border border-line px-2.5 py-1 text-muted hover:border-line-strong hover:text-ink"
								>
									{tr('search.all')}
								</button>
								{#if remoteSelectedArtist}
									<span class="text-faint">›</span>
									<button
										type="button"
										onclick={() => {
											remoteAlbumKey = null;
											remoteFilter = 'albums';
										}}
										class="rounded-full border border-line px-2.5 py-1 text-muted hover:border-line-strong hover:text-ink"
									>
										{remoteSelectedArtist.name}
									</button>
								{/if}
								{#if remoteSelectedAlbum}
									<span class="text-faint">›</span>
									<span dir="auto" class="rounded-full bg-accent/10 px-2.5 py-1 text-accent">
										{remoteSelectedAlbum.title}
									</span>
								{/if}
							</nav>
						{/if}

						{#if remoteFilter === 'all'}
							{#if remoteArtists.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline justify-between gap-3">
										<div class="flex items-baseline gap-3">
											<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
												{tr('search.artists')}
											</h3>
											<span class="font-mono text-[10px] text-faint">
												{remoteArtists.length.toString().padStart(2, '0')}
											</span>
										</div>
										{#if remoteArtists.length > 6}
											<button
												type="button"
												onclick={() => chooseRemoteFilter('artists')}
												class="text-xs font-medium text-accent"
											>
												{tr('shared.seeAll')}
											</button>
										{/if}
									</div>
									<ul class="mt-3 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
										{#each remoteArtists.slice(0, 6) as artist (artist.key)}
											<li>
												<button
													type="button"
													onclick={() => openRemoteArtist(artist)}
													class="group flex w-full items-center gap-4 rounded-2xl border border-line bg-surface px-4 py-3 text-start transition hover:border-accent"
												>
													<span
														class="grid size-11 shrink-0 place-items-center rounded-full border border-line-strong bg-accent/15 font-display text-lg text-accent"
													>
														{initial(artist.name)}
													</span>
													<span class="min-w-0 flex-1">
														<span dir="auto" class="block truncate text-sm font-semibold text-ink">
															{artist.name}
														</span>
														<span class="mt-0.5 block text-xs text-muted">
															{artist.albums.length}
															{artist.albums.length === 1
																? tr('search.album_one')
																: tr('search.album_many')} · {pluralMessage(
																artist.tracks.length,
																'search.trackOne',
																'search.trackMany'
															)}
														</span>
													</span>
													<ArrowUpRight
														size={15}
														class="shrink-0 text-faint transition group-hover:text-accent"
													/>
												</button>
											</li>
										{/each}
									</ul>
								</section>
							{/if}

							{#if remoteAlbums.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline gap-3">
										<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
											{tr('search.albums')}
										</h3>
										<span class="font-mono text-[10px] text-faint">
											{remoteAlbums.length.toString().padStart(2, '0')}
										</span>
									</div>
									<div
										class="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6"
									>
										{#each remoteAlbums as album (album.key)}
											<button
												type="button"
												onclick={() => openRemoteAlbum(album)}
												class="group block rounded-2xl border border-line bg-surface p-3 text-start transition hover:border-accent"
											>
												<div
													class="relative grid aspect-square place-items-end overflow-hidden rounded-xl border border-line bg-accent/10 p-4"
												>
													<span class="font-display text-6xl leading-none text-accent/40 italic">
														{initial(album.title)}
													</span>
													<span
														class="absolute end-3 bottom-3 rounded-full border border-line-strong bg-surface px-2 py-1 font-mono text-[9px] text-faint"
													>
														{pluralMessage(
															album.tracks.length,
															'search.trackOne',
															'search.trackMany'
														)}
													</span>
												</div>
												<div class="px-1 pt-3 pb-1">
													<p
														dir="auto"
														class="truncate font-display text-[15px] font-medium tracking-tight text-ink"
													>
														{album.title}
													</p>
													<p dir="auto" class="mt-0.5 truncate text-xs text-muted">
														{album.artist}
													</p>
												</div>
											</button>
										{/each}
									</div>
								</section>
							{/if}

							{#if remote.length > 0}
								<section class="mt-6">
									<div class="flex items-baseline justify-between gap-3">
										<div class="flex items-baseline gap-3">
											<h3 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
												{tr('search.tracks')}
											</h3>
											<span class="font-mono text-[10px] text-faint">
												{remote.length.toString().padStart(2, '0')}
											</span>
										</div>
										{#if remote.length > 6}
											<button
												type="button"
												onclick={() => chooseRemoteFilter('tracks')}
												class="text-xs font-medium text-accent"
											>
												{tr('shared.seeAll')}
											</button>
										{/if}
									</div>
									<ul class="mt-3 divide-y divide-line border-y border-line">
										{#each remote.slice(0, 6) as candidate, index (candidate.url + index)}
											{@const state = queued[candidate.url]}
											<li
												class="grid grid-cols-1 gap-4 py-4 sm:grid-cols-[2.5rem_minmax(0,1fr)_auto] sm:items-start"
											>
												<span class="font-mono text-xs text-faint">
													{(index + 1).toString().padStart(2, '0')}
												</span>
												<div class="min-w-0">
													<a
														href={candidate.url}
														target="_blank"
														rel="external noreferrer"
														class="group inline-flex max-w-full items-start gap-2"
													>
														<span
															dir="auto"
															class="font-display text-lg leading-tight font-medium tracking-[-0.025em] text-ink underline decoration-transparent decoration-1 underline-offset-4 transition group-hover:decoration-accent"
														>
															{candidate.title}
														</span>
														<ArrowUpRight
															size={13}
															class="mt-1 shrink-0 text-faint transition group-hover:text-accent"
														/>
													</a>
													<p class="mt-1 text-sm text-muted">
														{candidate.artist || candidate.uploader || tr('search.unknown_artist')}
														{#if candidate.album}<span class="text-faint">
																· {candidate.album}
															</span>{/if}
														{#if candidate.duration_ms}<span class="text-faint">
																· {formatDurationMs(candidate.duration_ms)}
															</span>{/if}
													</p>
												</div>
												<button
													type="button"
													disabled={state === 'loading' || state === 'done'}
													onclick={() => void enqueueCandidate(candidate)}
													class={[
														'inline-flex shrink-0 items-center justify-center gap-1.5 rounded-full border px-4 py-2 text-xs font-semibold transition',
														state === 'done'
															? 'border-success/40 bg-success/10 text-success'
															: 'border-line-strong text-ink hover:border-accent hover:bg-accent hover:text-accent-ink disabled:opacity-50'
													]}
												>
													{#if state === 'loading'}
														<LoaderCircle class="animate-spin" size={14} />
														{access.admin ? tr('search.queuing') : tr('search.sending')}
													{:else if state === 'done'}
														<CircleCheck size={14} />
														{access.admin ? tr('search.queued') : tr('search.requested')}
													{:else}
														<Download size={14} />
														{access.admin ? tr('search.download') : tr('search.request')}
													{/if}
												</button>
											</li>
										{/each}
									</ul>
								</section>
							{/if}
						{:else if remoteFilter === 'artists'}
							{#if remoteArtists.length === 0}
								<p class="mt-6 text-sm text-muted">
									{tr('search.ungrouped_artists')}
								</p>
							{:else}
								<ul class="mt-5 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
									{#each remoteArtists as artist (artist.key)}
										<li>
											<button
												type="button"
												onclick={() => openRemoteArtist(artist)}
												class="group flex w-full items-center gap-4 rounded-2xl border border-line bg-surface px-4 py-3 text-start transition hover:border-accent"
											>
												<span
													class="grid size-12 shrink-0 place-items-center rounded-full border border-line-strong bg-accent/15 font-display text-lg text-accent"
												>
													{initial(artist.name)}
												</span>
												<span class="min-w-0 flex-1">
													<span dir="auto" class="block truncate text-sm font-semibold text-ink">
														{artist.name}
													</span>
													<span class="mt-0.5 block text-xs text-muted">
														{artist.albums.length}
														{artist.albums.length === 1
															? tr('search.album_one')
															: tr('search.album_many')} · {pluralMessage(
															artist.tracks.length,
															'search.trackOne',
															'search.trackMany'
														)}
													</span>
												</span>
												<ArrowUpRight
													size={15}
													class="shrink-0 text-faint transition group-hover:text-accent"
												/>
											</button>
										</li>
									{/each}
								</ul>
							{/if}
						{:else if remoteFilter === 'albums'}
							{#if remoteVisibleAlbums.length === 0}
								<p class="mt-6 text-sm text-muted">
									{tr('search.no_grouped_albums_in_these_results')}
								</p>
							{:else}
								<div
									class="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6"
								>
									{#each remoteVisibleAlbums as album (album.key)}
										<button
											type="button"
											onclick={() => openRemoteAlbum(album)}
											class="group block rounded-2xl border border-line bg-surface p-3 text-start transition hover:border-accent"
										>
											<div
												class="relative grid aspect-square place-items-end overflow-hidden rounded-xl border border-line bg-accent/10 p-4"
											>
												<span class="font-display text-6xl leading-none text-accent/40 italic">
													{initial(album.title)}
												</span>
												<span
													class="absolute end-3 bottom-3 rounded-full border border-line-strong bg-surface px-2 py-1 font-mono text-[9px] text-faint"
												>
													{pluralMessage(
														album.tracks.length,
														'search.trackOne',
														'search.trackMany'
													)}
												</span>
											</div>
											<div class="px-1 pt-3 pb-1">
												<p
													dir="auto"
													class="truncate font-display text-[15px] font-medium tracking-tight text-ink"
												>
													{album.title}
												</p>
												<p dir="auto" class="mt-0.5 truncate text-xs text-muted">{album.artist}</p>
											</div>
										</button>
									{/each}
								</div>
							{/if}
						{:else}
							{#if remoteVisibleTracks.length === 0}
								<p class="mt-6 text-sm text-muted">{tr('search.no_tracks_match_this_selection')}</p>
							{:else}
								<ul class="mt-5 divide-y divide-line border-y border-line">
									{#each remoteVisibleTracks as candidate, index (candidate.url + index)}
										{@const state = queued[candidate.url]}
										<li
											class="grid grid-cols-1 gap-4 py-4 sm:grid-cols-[2.5rem_minmax(0,1fr)_auto] sm:items-start"
										>
											<span class="font-mono text-xs text-faint">
												{(index + 1).toString().padStart(2, '0')}
											</span>
											<div class="min-w-0">
												<a
													href={candidate.url}
													target="_blank"
													rel="external noreferrer"
													class="group inline-flex max-w-full items-start gap-2"
												>
													<span
														dir="auto"
														class="font-display text-lg leading-tight font-medium tracking-[-0.025em] text-ink underline decoration-transparent decoration-1 underline-offset-4 transition group-hover:decoration-accent"
													>
														{candidate.title}
													</span>
													<ArrowUpRight
														size={13}
														class="mt-1 shrink-0 text-faint transition group-hover:text-accent"
													/>
												</a>
												<p class="mt-1 text-sm text-muted">
													{candidate.artist || candidate.uploader || tr('search.unknown_artist')}
													{#if candidate.album}<span class="text-faint">
															· {candidate.album}
														</span>{/if}
													{#if candidate.duration_ms}<span class="text-faint">
															· {formatDurationMs(candidate.duration_ms)}
														</span>{/if}
												</p>
											</div>
											<button
												type="button"
												disabled={state === 'loading' || state === 'done'}
												onclick={() => void enqueueCandidate(candidate)}
												class={[
													'inline-flex shrink-0 items-center justify-center gap-1.5 rounded-full border px-4 py-2 text-xs font-semibold transition',
													state === 'done'
														? 'border-success/40 bg-success/10 text-success'
														: 'border-line-strong text-ink hover:border-accent hover:bg-accent hover:text-accent-ink disabled:opacity-50'
												]}
											>
												{#if state === 'loading'}
													<LoaderCircle class="animate-spin" size={14} />
													{access.admin ? tr('search.queuing') : tr('search.sending')}
												{:else if state === 'done'}
													<CircleCheck size={14} />
													{access.admin ? tr('search.queued') : tr('search.requested')}
												{:else}
													<Download size={14} />
													{access.admin ? tr('search.download') : tr('search.request')}
												{/if}
											</button>
										</li>
									{/each}
								</ul>
							{/if}
						{/if}
					</section>
				</div>
			{:else}
				<div
					class="mt-8 rounded-2xl border border-dashed border-line-strong bg-surface/60 px-6 py-14 text-center"
				>
					<p class="font-display text-2xl tracking-tight text-ink">
						{tr('search.no_source_results', { source: sourceLabel })}
					</p>
					<p class="mx-auto mt-2 max-w-md text-sm leading-relaxed text-muted">
						{tr('search.provider_tip')}
					</p>
				</div>
			{/if}
		{:else}
			{@render searchStarter({
				icon: Disc3,
				title: tr('search.search_beyond_your_library'),
				description: tr('search.external_help', { source: sourceLabel }),
				hints: [
					tr('search.search_for_an_artist_album_or_track'),
					tr('search.results_are_grouped_by_artists_albums_and_tracks'),
					tr('search.check_downloads_to_track_your_requests')
				],
				link: { href: '/downloads', label: tr('search.have_a_link_go_to_downloads') }
			})}
		{/if}
	{/if}
</div>
