<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { CircleCheck, LoaderCircle, RefreshCw } from '@lucide/svelte';
	import CatalogAlbumCard from '#lib/components/CatalogAlbumCard.svelte';
	import CatalogArtistCard from '#lib/components/CatalogArtistCard.svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import TrackTile from '#lib/components/TrackTile.svelte';
	import {
		ApiError,
		getAlbums,
		getCatalogAlbum,
		getCatalogDiscovery,
		getTracks,
		listAcquisitionBadges,
		searchLibrary,
		trackCoverUrl,
		type Album,
		type CatalogAlbum,
		type CatalogDiscovery,
		type CatalogTrack,
		type Track,
		type Wanted
	} from '#lib/api/client.js';
	import { localArtistArtwork, type LibraryView } from '#lib/library-presentation.js';
	import { inWishlist, trackInLocal } from '#lib/match.js';
	import { player } from '#lib/player.svelte.js';

	let discovery = $state<CatalogDiscovery | null>(null);
	let wantedList = $state<Wanted[]>([]);
	const catalogPreview = import.meta.env.VITE_AUDIOFONYX_CATALOG_PREVIEW === '1';
	let providerState = $state<'loading' | 'ready' | 'empty' | 'unavailable'>('loading');
	let providerReason = $state<'discover.timeout' | 'discover.catalogError'>(
		'discover.catalogError'
	);
	const fromLibrary = $derived(page.url.searchParams.get('vista') === 'library');
	let localAlbums = $state<Album[]>([]);
	/** The latest additions to the library, newest first. */
	let localTracks = $state.raw<Track[]>([]);
	const localArtwork = $derived(localArtistArtwork(localTracks));
	const localArtists = $derived([
		...new Map(
			localTracks.filter((track) => track.artist_id).map((track) => [track.artist_id, track.artist])
		)
	]);
	let localLoading = $state(true);
	let localUnavailable = $state(false);
	let lifetime: AbortController | undefined;
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let queued = $state<Record<string, 'loading' | 'done'>>({});

	let rowHost: HTMLDivElement | undefined = $state();
	let contentWidth = $state(0);
	let remPx = $state(16);
	const tracksPerRow = $derived(rowCapacity(13, 0.45));
	const albumsPerRow = $derived(rowCapacity(9.3, 0.64));
	const artistsPerRow = $derived(rowCapacity(8.55, 0.64));

	/* Each list shows these rows until it is opened. */
	let open = $state({ tracks: false, albums: false, artists: false });
	const trackSlots = $derived(open.tracks ? Infinity : Math.max(4, tracksPerRow * 2));
	const albumSlots = $derived(open.albums ? Infinity : albumsPerRow * 2);
	const artistSlots = $derived(open.artists ? Infinity : artistsPerRow);

	function rowCapacity(minimum: number, gap: number): number {
		return Math.max(1, Math.floor((contentWidth + gap * remPx) / ((minimum + gap) * remPx)));
	}

	function observeRows() {
		function measure() {
			if (!rowHost) return;
			contentWidth = rowHost.clientWidth;
			remPx = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
		}
		measure();
		const resize = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(measure);
		if (rowHost) resize?.observe(rowHost);
		window.addEventListener('resize', measure, { passive: true });
		return () => {
			resize?.disconnect();
			window.removeEventListener('resize', measure);
		};
	}

	onMount(() => {
		const controller = new AbortController();
		lifetime = controller;
		const stopRows = observeRows();
		const signal = controller.signal;
		void loadCharts();
		void loadLocal();
		void listAcquisitionBadges(access.admin, signal)
			.then((result) => {
				if (!signal.aborted) wantedList = result.wanted;
			})
			.catch(() => {});
		return () => {
			stopRows();
			controller.abort();
			lifetime = undefined;
		};
	});

	/** Asks for the songs of an album that are neither in the library nor already asked for. */
	async function enqueueAlbum(album: CatalogAlbum) {
		const key = `album:${album.id}`;
		if (queued[key]) return;
		error = null;
		notice = null;
		queued = { ...queued, [key]: 'loading' };
		try {
			const detail = await getCatalogAlbum(String(album.id));
			const [library, badges] = await Promise.all([
				searchLibrary(detail.artist, { limit: 200 }),
				listAcquisitionBadges(access.admin).catch(() => ({ wanted: wantedList }))
			]);
			let added = 0;
			for (const track of detail.tracks) {
				if (trackInLocal(track, library.tracks) || inWishlist(track, badges.wanted)) continue;
				await access.submit({
					title: track.title,
					artist: track.artist,
					album: track.album,
					duration_ms: track.duration_ms,
					cover_url: detail.cover_medium || track.cover_medium,
					year: detail.year
				});
				added++;
			}
			queued = { ...queued, [key]: 'done' };
			if (added === 0) notice = tr('detail.nothingToAdd');
			else
				notice = access.admin
					? tr('detail.albumQueued', {
							count: pluralMessage(added, 'detail.queuedTrackOne', 'detail.queuedTrackMany')
						})
					: tr('discover.pending');
		} catch {
			const next = { ...queued };
			delete next[key];
			queued = next;
			error = tr('discover.actionError');
		}
	}

	async function loadCharts() {
		const signal = lifetime?.signal;
		if (!signal || signal.aborted) return;
		providerState = 'loading';
		try {
			const result = await getCatalogDiscovery(24, signal);
			if (signal.aborted) return;
			discovery = result;
			providerState =
				result.top_tracks.length || result.top_albums.length || result.top_artists.length
					? 'ready'
					: 'empty';
		} catch (cause) {
			if (signal.aborted) return;
			discovery = null;
			providerReason =
				cause instanceof ApiError && cause.code === 'catalog_timeout'
					? 'discover.timeout'
					: 'discover.catalogError';
			providerState = 'unavailable';
		}
	}

	async function loadLocal() {
		const signal = lifetime?.signal;
		if (!signal || signal.aborted) return;
		localLoading = true;
		localUnavailable = false;
		try {
			const [albums, tracks] = await Promise.all([
				getAlbums({ sort: 'recent', limit: 24, signal }),
				getTracks({ sort: 'recent', limit: 200, signal })
			]);
			if (signal.aborted) return;
			localAlbums = albums.albums;
			localTracks = tracks.tracks;
		} catch {
			if (!signal.aborted) localUnavailable = true;
		} finally {
			if (!signal.aborted) localLoading = false;
		}
	}

	async function enqueue(track: CatalogTrack) {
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
				? tr('discover.queuedNamed', { title: track.title })
				: tr('discover.pending');
		} catch {
			const next = { ...queued };
			delete next[key];
			queued = next;
			error = tr('discover.actionError');
		}
	}
</script>

<svelte:head><title>{tr('discover.heading')} · Audiofonyx</title></svelte:head>

{#snippet expander(kind: keyof typeof open, shown: number, total: number)}
	<span class="text-xs text-faint">{tr('discover.shownOf', { shown, total })}</span>
	{#if open[kind] || shown < total}
		<button
			type="button"
			class="discover-more"
			aria-expanded={open[kind]}
			onclick={() => (open[kind] = !open[kind])}
		>
			{open[kind] ? tr('discover.showLess') : tr('discover.showAll', { count: total })}
		</button>
	{/if}
{/snippet}

{#snippet libraryHead(title: string, view: LibraryView)}
	<div class="flex items-baseline gap-3">
		<h2 class="discover-section-title">{title}</h2>
		<a class="discover-more" href={resolve(`/library?vista=${view}`)}>
			{tr('discover.viewLibrary')}
		</a>
	</div>
{/snippet}

{#snippet library()}
	{#if localLoading && localTracks.length === 0}
		<div class="discover-state" role="status">
			<LoaderCircle class="motion-safe:animate-spin" size={16} aria-hidden="true" />
			<span>{tr('serverInfo.readingMusic')}</span>
		</div>
	{:else if localUnavailable}
		<div class="discover-state" role="status">
			<span>{tr('serverInfo.libraryFailure')}</span>
			<button type="button" class="discover-control" onclick={() => void loadLocal()}>
				<RefreshCw size={14} aria-hidden="true" />
				{tr('discover.retry')}
			</button>
		</div>
	{:else if localTracks.length === 0}
		<p class="discover-local-empty">{tr('discover.localEmpty')}</p>
	{:else}
		<section class="mt-8">
			{@render libraryHead(tr('library.songs'), 'tracks')}
			<ul class="discover-row discover-track-grid" style={`--slots:${tracksPerRow}`}>
				{#each localTracks.slice(0, Math.max(4, tracksPerRow * 2)) as track, index (track.id)}
					<li>
						<TrackTile
							title={track.title}
							artist={track.artist}
							album={track.album}
							durationMs={track.duration_ms}
							cover={track.has_cover ? trackCoverUrl(track.id, 200) : undefined}
							href={resolve('/library/albums/[id]', { id: track.album_id })}
							play
							label={tr('collection.playTrack', { title: track.title, artist: track.artist })}
							onaction={() => player.play(localTracks, index)}
						/>
					</li>
				{/each}
			</ul>
		</section>
		<section class="mt-8">
			{@render libraryHead(tr('library.albums'), 'albums')}
			<div class="discover-row discover-album-grid" style={`--slots:${albumsPerRow}`}>
				{#each localAlbums.slice(0, albumsPerRow * 2) as album (album.id)}
					<AlbumCard {album} onRemoved={() => void loadLocal()} />
				{/each}
			</div>
		</section>
		<section class="mt-8">
			{@render libraryHead(tr('library.artists'), 'artists')}
			<ul class="discover-row discover-artist-grid" style={`--slots:${artistsPerRow}`}>
				{#each localArtists.slice(0, artistsPerRow) as [id, name] (id)}
					<li>
						<CatalogArtistCard
							artist={{
								id,
								name,
								picture_medium: localArtwork[id] ? trackCoverUrl(localArtwork[id].trackId, 400) : ''
							}}
							href={resolve('/library/artists/[id]', { id })}
							discoveryTile
						/>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
{/snippet}

<div class="mx-auto w-full min-w-0" bind:this={rowHost}>
	<header class="discover-heading">
		<h1>{tr('discover.heading')}</h1>
	</header>

	<nav class="discover-sources" aria-label={tr('discover.heading')}>
		<a href={resolve('/discover')} aria-current={fromLibrary ? undefined : 'page'}>
			{catalogPreview ? tr('discover.preview') : tr('discover.charts')}
		</a>
		<a href={resolve('/discover?vista=library')} aria-current={fromLibrary ? 'page' : undefined}>
			{tr('nav.library')}
		</a>
	</nav>

	{#if fromLibrary}
		{@render library()}
	{:else if providerState !== 'ready'}
		<div class="discover-state" role="status" aria-live="polite">
			{#if providerState === 'loading'}
				<LoaderCircle class="motion-safe:animate-spin" size={16} aria-hidden="true" />
				<span>{tr('discover.checking')}</span>
			{:else}
				<span>
					{providerState === 'empty'
						? tr('discover.noResults')
						: catalogPreview
							? tr('discover.previewError')
							: tr(providerReason)}
				</span>
				<button type="button" class="discover-control" onclick={() => void loadCharts()}>
					<RefreshCw size={14} aria-hidden="true" />
					{tr('discover.retry')}
				</button>
			{/if}
		</div>
		{#if localAlbums.length > 0}
			<section class="discover-local" aria-labelledby="discover-local-title">
				<div class="discover-source-head">
					<h2 id="discover-local-title">{tr('discover.fromLibrary')}</h2>
					<a href={resolve('/library')}>{tr('discover.viewLibrary')}</a>
				</div>
				<div class="discover-row discover-album-grid" style={`--slots:${albumsPerRow}`}>
					{#each localAlbums.slice(0, albumsPerRow) as album (album.id)}<AlbumCard
							{album}
							onRemoved={() => void loadLocal()}
						/>{/each}
				</div>
			</section>
		{:else if !localLoading}
			<p class="discover-local-empty">
				{localUnavailable ? tr('discover.localError') : tr('discover.localEmpty')}
				<a href={resolve('/library')}>{tr('discover.openLibrary')}</a>
			</p>
		{/if}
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
				class="text-xs font-medium text-accent underline decoration-accent/40 underline-offset-4"
			>
				{tr('discover.viewDownloads')}
			</a>
		</div>
	{/if}

	{#if !fromLibrary && providerState === 'ready' && discovery}
		{#if catalogPreview}
			<p class="mt-3 text-xs text-muted">{tr('discover.sampleNotice')}</p>
		{/if}
		{#if !discovery.library_membership}
			<p class="mt-5 border-s-2 border-accent ps-4 text-sm text-muted" role="status">
				{tr('discover.matchError')}
			</p>
		{/if}
		{#if discovery.top_tracks.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline gap-3">
					<h2 class="discover-section-title">
						{catalogPreview ? tr('discover.sampleTracks') : tr('discover.topTracks')}
					</h2>
					{@render expander(
						'tracks',
						Math.min(discovery.top_tracks.length, trackSlots),
						discovery.top_tracks.length
					)}
				</div>
				<ul class="discover-row discover-track-grid" style={`--slots:${tracksPerRow}`}>
					{#each discovery.top_tracks.slice(0, trackSlots) as track (track.id)}
						<li>
							<TrackTile
								title={track.title}
								artist={track.artist}
								album={track.album}
								durationMs={track.duration_ms}
								cover={track.cover_medium}
								href={resolve('/catalog/albums/[id]', { id: String(track.album_id) })}
								owned={discovery.library_membership?.tracks.includes(track.id)}
								requested={inWishlist(track, wantedList)
									? access.admin
										? tr('discover.queued')
										: tr('discover.requested')
									: ''}
								progress={queued[`catalog:${track.id}`]}
								label={access.admin ? tr('discover.download') : tr('discover.request')}
								onaction={() => void enqueue(track)}
							/>
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		{#if discovery.top_albums.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline gap-3">
					<h2 class="discover-section-title">
						{catalogPreview ? tr('discover.sampleAlbums') : tr('discover.topAlbums')}
					</h2>
					{@render expander(
						'albums',
						Math.min(discovery.top_albums.length, albumSlots),
						discovery.top_albums.length
					)}
				</div>
				<div class="discover-row discover-album-grid" style={`--slots:${albumsPerRow}`}>
					{#each discovery.top_albums.slice(0, albumSlots) as album (album.id)}
						<CatalogAlbumCard
							{album}
							discoveryCover
							inLibrary={discovery.library_membership?.albums.includes(album.id) ?? false}
							download={() => void enqueueAlbum(album)}
							downloadLabel={access.admin ? tr('discover.download') : tr('discover.request')}
							downloadState={queued[`album:${album.id}`]}
						/>
					{/each}
				</div>
			</section>
		{/if}

		{#if discovery.top_artists.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline gap-3">
					<h2 class="discover-section-title">
						{catalogPreview ? tr('discover.sampleArtists') : tr('discover.topArtists')}
					</h2>
					{@render expander(
						'artists',
						Math.min(discovery.top_artists.length, artistSlots),
						discovery.top_artists.length
					)}
				</div>
				<ul class="discover-row discover-artist-grid" style={`--slots:${artistsPerRow}`}>
					{#each discovery.top_artists.slice(0, artistSlots) as artist (artist.id)}
						<li>
							<CatalogArtistCard
								{artist}
								discoveryTile
								inLibrary={discovery.library_membership?.artists.includes(artist.id) ?? false}
							/>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	{/if}
</div>

<style>
	.discover-heading {
		margin: 0 0 0.58rem;
	}
	.discover-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.discover-state {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem;
		min-height: 44px;
		padding: 0.42rem 0.65rem;
		background: var(--surface);
		border: 1px solid color-mix(in srgb, var(--native-outline) 58%, transparent);
		border-radius: 0.68rem;
		color: var(--native-copy);
		font-size: 0.77rem;
	}
	.discover-state > span {
		min-width: 0;
		flex: 1;
	}
	.discover-state :global(svg) {
		color: var(--native-mint);
		flex-shrink: 0;
	}
	.discover-control {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.36rem;
		min-height: 35px;
		padding: 0 0.57rem;
		border: 1px solid color-mix(in srgb, var(--native-outline) 60%, transparent);
		border-radius: 0.55rem;
		background: var(--native-body);
		color: var(--native-copy);
		font-size: 0.74rem;
		font-weight: 625;
		white-space: nowrap;
	}
	.discover-control:hover {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.discover-control:focus-visible,
	.discover-source-head a:focus-visible,
	.discover-local-empty a:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.discover-control:disabled {
		opacity: 0.55;
	}
	.discover-source-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem;
	}
	.discover-source-head h2,
	.discover-more {
		margin-inline-start: auto;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--native-mint);
		cursor: pointer;
	}
	.discover-more:hover {
		text-decoration: underline;
	}
	.discover-section-title {
		font-family: var(--font-display);
		font-size: 1.22rem;
		font-weight: 650;
		letter-spacing: -0.03em;
		color: var(--ink);
	}
	.discover-source-head a,
	.discover-local-empty a {
		font-size: 0.75rem;
		color: var(--native-mint);
		text-underline-offset: 0.18em;
		text-decoration: underline;
	}
	.discover-local {
		margin-top: 0.77rem;
	}
	.discover-local-empty {
		margin-top: 0.69rem;
		color: var(--muted);
		font-size: 0.77rem;
	}
	.discover-sources {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem;
		margin-bottom: 0.6rem;
	}
	.discover-sources a {
		padding: 0.36rem 0.6rem;
		border-radius: 0.42rem;
		color: var(--muted);
		font-size: 0.75rem;
		font-weight: 650;
	}
	.discover-sources a:hover {
		color: var(--ink);
	}
	.discover-sources a[aria-current] {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.discover-sources a:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	@media (max-width: 640px) {
		.discover-state {
			font-size: 0.74rem;
		}
		.discover-control {
			min-height: 33px;
		}
	}

	.discover-row {
		display: grid;
		grid-template-columns: repeat(var(--slots), minmax(0, 1fr));
		align-items: stretch;
		min-width: 0;
		margin-top: 0.54rem;
		padding: 0;
		list-style: none;
	}
	.discover-row > li {
		min-width: 0;
	}
	.discover-track-grid {
		gap: 0.45rem;
	}
	.discover-album-grid,
	.discover-artist-grid {
		gap: 0.64rem;
	}
</style>
