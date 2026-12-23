<script lang="ts">
	import { tr, locale, pluralMessage } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { untrack } from 'svelte';
	import { isMBID, loadCatalogArtist } from '#lib/catalog-artist.js';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { ArrowLeft, ArrowUpRight, CircleCheck, Download, LoaderCircle } from '@lucide/svelte';
	import CatalogAlbumCard from '#lib/components/CatalogAlbumCard.svelte';
	import MBReleaseGroupCard from '#lib/components/MBReleaseGroupCard.svelte';
	import {
		type CatalogAlbum,
		type CatalogArtist,
		type CatalogTrack,
		type MBArtist,
		type MBArtistDetail,
		type MBReleaseGroup,
		type SearchResults,
		type Wanted
	} from '#lib/api/client.js';
	import { formatDurationMs } from '#lib/format.js';
	import { albumInLocal, inWishlist, trackInLocal } from '#lib/match.js';

	let mbProfile = $state<MBArtist | null>(null);
	let artist = $state<MBArtistDetail | null>(null);
	let deezer = $state<CatalogArtist | null>(null);
	let albums = $state<CatalogAlbum[]>([]);
	let deezerStatus = $state<'loading' | 'ready' | 'failed'>('loading');
	let mbStatus = $state<'loading' | 'ready' | 'failed'>('loading');
	let libraryPending = $state(true);
	let retry = $state(0);
	let currentSignal: AbortSignal | undefined;
	let picture = $derived(deezer?.picture_big || deezer?.picture_medium);
	let topTracks = $state<CatalogTrack[]>([]);
	let localLibrary = $state<SearchResults | null>(null);
	let wantedList = $state<Wanted[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let queued = $state<Record<string, 'loading' | 'done'>>({});
	let expandedGroups = $state<Record<string, boolean>>({});

	$effect(() => {
		const request = { id: page.params.id, retry };
		const controller = new AbortController();
		untrack(() => load(request.id, controller.signal));
		return () => controller.abort();
	});

	function load(id: string | undefined, signal: AbortSignal) {
		currentSignal = signal;
		artist = null;
		mbProfile = null;
		deezer = null;
		albums = [];
		topTracks = [];
		localLibrary = null;
		wantedList = [];
		notice = null;
		error = null;
		queued = {};
		expandedGroups = {};
		loading = true;
		libraryPending = true;
		mbStatus = 'loading';
		deezerStatus = id && isMBID(id) ? 'ready' : 'loading';
		if (!id) {
			error = tr('detail.missingArtist');
			loading = false;
			return;
		}
		void loadCatalogArtist(
			id,
			signal,
			{
				profile: (profile) => {
					deezer = profile;
					loading = false;
				},
				deezer: (detail) => {
					albums = detail?.albums ?? [];
					topTracks = detail?.top_tracks ?? [];
					deezerStatus = detail ? 'ready' : 'failed';
				},
				mbProfile: (profile) => {
					mbProfile = profile;
					loading = false;
				},
				musicBrainz: (detail) => {
					artist = detail;
					mbStatus = detail ? 'ready' : 'failed';
					loading = false;
				},
				library: (results) => {
					localLibrary = results;
					libraryPending = false;
				},
				wanted: (results) => (wantedList = results),
				error: () => {
					error = tr('detail.artistError');
					loading = false;
				}
			},
			access.admin
		);
	}

	type Group = { key: string; label: string; groups: MBReleaseGroup[] };

	function buildGroups(groups: MBReleaseGroup[]): Group[] {
		const secondary = (group: MBReleaseGroup) => group.secondary_types ?? [];
		const definitions: Group[] = [
			{
				key: 'album',
				label: tr('library.albums'),
				groups: groups.filter(
					(group) =>
						group.primary_type === 'Album' &&
						!secondary(group).some((type) => ['Compilation', 'Live', 'Soundtrack'].includes(type))
				)
			},
			{
				key: 'single',
				label: 'Singles',
				groups: groups.filter((group) => group.primary_type === 'Single')
			},
			{ key: 'ep', label: 'EPs', groups: groups.filter((group) => group.primary_type === 'EP') },
			{
				key: 'compilation',
				label: 'Recopilatorios',
				groups: groups.filter((group) => secondary(group).includes('Compilation'))
			},
			{
				key: 'live',
				label: 'Directos',
				groups: groups.filter((group) => secondary(group).includes('Live'))
			},
			{
				key: 'soundtrack',
				label: tr('detail.soundtracks'),
				groups: groups.filter((group) => secondary(group).includes('Soundtrack'))
			},
			{
				key: 'other',
				label: tr('detail.otherReleases'),
				groups: groups.filter(
					(group) =>
						!['Album', 'Single', 'EP'].includes(group.primary_type) &&
						!secondary(group).some((type) => ['Compilation', 'Live', 'Soundtrack'].includes(type))
				)
			}
		];
		return definitions.filter((group) => group.groups.length > 0);
	}

	let groups = $derived(buildGroups(artist?.release_groups ?? []));

	type DeezerGroup = { key: string; label: string; albums: CatalogAlbum[] };

	function buildDeezerGroups(albums: CatalogAlbum[]): DeezerGroup[] {
		const definitions: DeezerGroup[] = [
			{
				key: 'album',
				label: tr('library.albums'),
				albums: albums.filter((album) => album.record_type === 'album')
			},
			{
				key: 'single',
				label: 'Singles',
				albums: albums.filter((album) => album.record_type === 'single')
			},
			{ key: 'ep', label: 'EPs', albums: albums.filter((album) => album.record_type === 'ep') },
			{
				key: 'compile',
				label: 'Recopilatorios',
				albums: albums.filter((album) => album.record_type === 'compile')
			},
			{
				key: 'other',
				label: tr('detail.otherReleases'),
				albums: albums.filter(
					(album) => !['album', 'single', 'ep', 'compile'].includes(album.record_type)
				)
			}
		];
		return definitions.filter((group) => group.albums.length > 0);
	}

	let deezerGroups = $derived(buildDeezerGroups(albums));
	let useMusicBrainz = $derived(!!artist && (!deezer || groups.length > 0));
	let mbIdentity = $derived(artist ?? mbProfile);
	let displayName = $derived(mbIdentity?.name ?? deezer?.name ?? tr('library.artist'));
	let displayMeta = $derived(
		mbIdentity
			? [mbIdentity.type, mbIdentity.country, years(mbIdentity)].filter(Boolean).join(' · ') +
					(mbIdentity.disambiguation ? ` · ${mbIdentity.disambiguation}` : '')
			: deezer
				? `${pluralMessage(deezer.album_count, 'shared.releaseOne', 'shared.releaseMany')} · ${formatCount(deezer.fans)} fans`
				: ''
	);

	function formatCount(value: number): string {
		return new Intl.NumberFormat(locale.language).format(value);
	}

	function releaseGroupOwned(group: MBReleaseGroup): boolean {
		return albumInLocal(
			{ title: group.title, artist: group.artist_credit || artist?.name || '' },
			localLibrary?.albums ?? []
		);
	}

	function topTrackOwned(track: CatalogTrack): boolean {
		return trackInLocal(track, localLibrary?.tracks ?? []);
	}

	function topTrackWanted(track: CatalogTrack): boolean {
		return inWishlist(track, wantedList);
	}

	function years(artist: MBArtist): string {
		if (artist.begin && artist.end)
			return `${artist.begin.slice(0, 4)} – ${artist.end.slice(0, 4)}`;
		if (artist.begin) return `desde ${artist.begin.slice(0, 4)}`;
		return '';
	}

	async function enqueueTrack(track: CatalogTrack) {
		const signal = currentSignal;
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
			if (signal?.aborted) return;
			queued = { ...queued, [key]: 'done' };
			notice = access.admin
				? tr('discover.queuedNamed', { title: track.title })
				: tr('discover.pending');
		} catch {
			if (signal?.aborted) return;
			const next = { ...queued };
			delete next[key];
			queued = next;
			error = tr('discover.actionError');
		}
	}
</script>

<svelte:head>
	<title>{displayName} · Audiofonyx</title>
</svelte:head>

<div class="mx-auto max-w-[1420px]">
	<nav class="flex items-center gap-2 text-xs text-muted" aria-label={tr('detail.breadcrumb')}>
		<a href={resolve('/search')} class="inline-flex items-center gap-1.5 transition hover:text-ink">
			<ArrowLeft size={13} />
			{tr('home.shortcutSearch')}
		</a>
		<span class="text-faint">/</span>
		<span>{tr('library.artist')}</span>
	</nav>

	{#if loading}
		<p class="mt-5 text-sm text-muted" role="status">{tr('detail.artistLoading')}</p>
		<div
			aria-hidden="true"
			class="mt-5 grid animate-pulse grid-cols-1 gap-6 rounded-panel border border-line bg-surface p-6 sm:grid-cols-[190px_minmax(0,1fr)] sm:items-end"
		>
			<div class="aspect-square w-44 rounded-full bg-ink/10"></div>
			<div class="space-y-3">
				<div class="h-3 w-24 rounded bg-ink/10"></div>
				<div class="h-14 w-80 max-w-full rounded bg-ink/10"></div>
				<div class="h-4 w-56 rounded bg-ink/10"></div>
			</div>
		</div>
	{:else if !mbIdentity && !deezer}
		<div class="mt-6 rounded-2xl border border-danger/30 bg-danger/5 px-6 py-10 text-center">
			<p class="font-display text-2xl text-ink">{tr('detail.artistNoPage')}</p>
			<p class="mt-2 text-sm text-muted">{error ?? tr('detail.missingArtist')}</p>
			<button
				type="button"
				onclick={() => (retry += 1)}
				class="mt-4 text-xs font-semibold text-accent underline underline-offset-4"
			>
				{tr('discover.retry')}
			</button>
		</div>
	{:else}
		<header
			class="mt-5 grid grid-cols-1 gap-6 rounded-panel border border-line bg-surface p-6 shadow-[0_12px_30px_-14px_var(--shadow)] sm:grid-cols-[190px_minmax(0,1fr)] sm:items-end sm:p-8"
		>
			<div
				class="mx-auto aspect-square w-44 overflow-hidden rounded-full border-2 border-line bg-accent/10 sm:mx-0 sm:w-full"
			>
				{#if picture}
					<img src={picture} alt={displayName} class="size-full object-cover" />
				{:else}
					<span class="grid size-full place-items-center font-display text-7xl text-accent">
						{displayName.charAt(0).toUpperCase()}
					</span>
				{/if}
			</div>
			<div>
				<p class="font-mono text-[9px] font-medium tracking-[0.2em] text-accent uppercase">
					{tr('detail.exploreArtist')}
				</p>
				<h1
					dir="auto"
					class="mt-2 font-display text-5xl leading-[0.92] font-semibold tracking-[-0.065em] break-words text-ink sm:text-6xl"
				>
					{displayName}
				</h1>
				<p class="mt-3 text-sm text-muted">{displayMeta}</p>
				{#if mbIdentity && (!deezer || useMusicBrainz)}
					<a
						href={`https://musicbrainz.org/artist/${mbIdentity.id}`}
						target="_blank"
						rel="external noreferrer"
						class="mt-5 inline-flex items-center gap-1.5 text-xs font-medium text-muted transition hover:text-accent"
					>
						{tr('detail.musicbrainzDisco')}{deezer ? tr('detail.matched') : ''}
						<ArrowUpRight size={13} />
					</a>
				{:else if deezer}
					<a
						href={`https://www.deezer.com/artist/${deezer.id}`}
						target="_blank"
						rel="external noreferrer"
						class="mt-5 inline-flex items-center gap-1.5 text-xs font-medium text-muted transition hover:text-accent"
					>
						{tr('detail.deezerDisco')}
						<ArrowUpRight size={13} />
					</a>
				{/if}
			</div>
		</header>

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
		{#if mbStatus === 'loading'}
			<p class="mt-5 text-sm text-muted" role="status">
				{tr('detail.musicbrainzLoading')}
			</p>
		{:else if mbStatus === 'failed' && deezer}
			<p class="mt-5 border-s-2 border-warning ps-4 text-sm text-muted" role="status">
				{tr('detail.musicbrainzError')}
			</p>
		{:else if mbStatus === 'failed'}
			<p class="mt-5 text-sm text-muted" role="status">
				{tr('detail.discoError')}
			</p>
		{/if}
		{#if deezerStatus === 'loading'}
			<p class="mt-5 text-sm text-muted" role="status">{tr('detail.deezerLoading')}</p>
		{:else if deezerStatus === 'failed'}
			<p class="mt-5 text-sm text-muted" role="status">
				{tr('detail.deezerError')}
			</p>
		{/if}
		{#if error}
			<p class="mt-5 border-s-2 border-danger ps-4 text-sm text-danger">{error}</p>
		{/if}

		{#if topTracks.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline gap-3">
					<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
						{tr('detail.popular')}
					</h2>
					<span class="font-mono text-[10px] text-faint">
						{Math.min(topTracks.length, 8).toString().padStart(2, '0')}
					</span>
				</div>
				<ul class="mt-3 divide-y divide-line border-y border-line">
					{#each topTracks.slice(0, 8) as track, index (track.id)}
						{@const state = queued[`catalog:${track.id}`]}
						{@const owned = topTrackOwned(track)}
						{@const requested = topTrackWanted(track)}
						<li
							class="grid grid-cols-1 items-center gap-3 py-3 sm:grid-cols-[2.25rem_minmax(0,1fr)_auto]"
						>
							<span class="font-mono text-xs text-faint">
								{(index + 1).toString().padStart(2, '0')}
							</span>
							<div class="min-w-0">
								<p
									dir="auto"
									class="truncate font-display text-lg leading-tight font-medium tracking-[-0.025em] text-ink"
								>
									{track.title}
								</p>
								<p dir="auto" class="mt-1 truncate text-sm text-muted">
									{track.album}
									<span class="text-faint">· {formatDurationMs(track.duration_ms)}</span>
								</p>
							</div>
							{#if owned}
								<span
									class="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-success/40 bg-success/10 px-4 py-2 text-xs font-semibold text-success"
								>
									<CircleCheck size={14} />
									{tr('discover.inLibrary')}
								</span>
							{:else if requested}
								<span
									class="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-accent/40 bg-accent/10 px-4 py-2 text-xs font-semibold text-accent"
								>
									<LoaderCircle size={14} />
									{access.admin ? tr('discover.queued') : tr('discover.requested')}
								</span>
							{:else}
								<button
									type="button"
									disabled={libraryPending || state === 'loading' || state === 'done'}
									onclick={() => void enqueueTrack(track)}
									class={[
										'inline-flex shrink-0 items-center justify-center gap-1.5 rounded-full border px-4 py-2 text-xs font-semibold transition',
										state === 'done'
											? 'border-success/40 bg-success/10 text-success'
											: 'border-line-strong text-ink hover:border-accent hover:bg-accent hover:text-accent-ink disabled:opacity-50'
									]}
								>
									{#if state === 'loading'}
										<LoaderCircle class="animate-spin" size={14} />
										{access.admin ? tr('discover.queuing') : tr('discover.sending')}
									{:else if state === 'done'}
										<CircleCheck size={14} />
										{access.admin ? tr('discover.queued') : tr('discover.requested')}
									{:else}
										<Download size={14} />
										{access.admin ? tr('discover.download') : tr('discover.request')}
									{/if}
								</button>
							{/if}
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		{#if useMusicBrainz}
			{#if groups.length === 0}
				<p class="mt-8 text-sm text-muted">
					{tr('detail.noReleases')}
				</p>
			{:else}
				{#each groups as group (group.key)}
					<section class="mt-8">
						<div class="flex items-baseline gap-3">
							<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
								{group.label}
							</h2>
							<span class="font-mono text-[10px] text-faint">
								{group.groups.length.toString().padStart(2, '0')}
							</span>
						</div>
						<div class="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6">
							{#each expandedGroups[group.key] ? group.groups : group.groups.slice(0, 12) as item (item.id)}
								<MBReleaseGroupCard
									group={item}
									showArtist={false}
									inLibrary={releaseGroupOwned(item)}
								/>
							{/each}
						</div>
						{#if group.groups.length > 12}
							<button
								type="button"
								onclick={() =>
									(expandedGroups = { ...expandedGroups, [group.key]: !expandedGroups[group.key] })}
								class="mt-3 text-xs font-medium text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent"
							>
								{expandedGroups[group.key]
									? tr('detail.less')
									: tr('shared.seeAllCount', { count: group.groups.length })}
							</button>
						{/if}
					</section>
				{/each}
			{/if}
		{:else if deezer && deezerStatus === 'ready'}
			{#if deezerGroups.length === 0}
				<p class="mt-8 text-sm text-muted">{tr('detail.noDiscography')}</p>
			{:else}
				{#each deezerGroups as group (group.key)}
					<section class="mt-8">
						<div class="flex items-baseline gap-3">
							<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
								{group.label}
							</h2>
							<span class="font-mono text-[10px] text-faint">
								{group.albums.length.toString().padStart(2, '0')}
							</span>
						</div>
						<div class="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6">
							{#each expandedGroups[group.key] ? group.albums : group.albums.slice(0, 12) as album (album.id)}
								<CatalogAlbumCard {album} showArtist={false} />
							{/each}
						</div>
						{#if group.albums.length > 12}
							<button
								type="button"
								onclick={() =>
									(expandedGroups = { ...expandedGroups, [group.key]: !expandedGroups[group.key] })}
								class="mt-3 text-xs font-medium text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent"
							>
								{expandedGroups[group.key]
									? tr('detail.less')
									: tr('shared.seeAllCount', { count: group.albums.length })}
							</button>
						{/if}
					</section>
				{/each}
			{/if}
		{/if}
	{/if}
</div>
