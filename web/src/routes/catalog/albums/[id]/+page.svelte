<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onDestroy, onMount } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import {
		ArrowLeft,
		ArrowUpRight,
		CircleCheck,
		Download,
		LoaderCircle,
		Play,
		Square
	} from '@lucide/svelte';
	import {
		getCatalogAlbum,
		getMusicBrainzRelease,
		getMusicBrainzReleaseGroup,
		listAcquisitionBadges,
		searchLibrary,
		type CatalogAlbumDetail,
		type CatalogTrack,
		type MBRelease,
		type MBReleaseDetail,
		type MBReleaseGroupDetail,
		type MBTrack,
		type SearchResults,
		type Wanted
	} from '#lib/api/client.js';
	import { LatestRequest } from '#lib/latest.js';
	import { formatDurationMs } from '#lib/format.js';
	import { inWishlist, trackInLocal } from '#lib/match.js';

	let mode = $state<'deezer' | 'musicbrainz'>('deezer');
	let deezerAlbum = $state<CatalogAlbumDetail | null>(null);
	let group = $state<MBReleaseGroupDetail | null>(null);
	let release = $state<MBReleaseDetail | null>(null);
	let localLibrary = $state<SearchResults | null>(null);
	let wantedList = $state<Wanted[]>([]);
	let loading = $state(true);
	let loadingRelease = $state(false);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let queued = $state<Record<string, 'loading' | 'done'>>({});
	let queueingAlbum = $state(false);
	let previewID = $state<number | null>(null);
	let previewAudio: HTMLAudioElement | null = null;

	const editions = new LatestRequest();

	onMount(() => {
		void load();
	});

	onDestroy(() => {
		editions.cancel();
		previewAudio?.pause();
		previewAudio = null;
	});

	function isMBID(value: string): boolean {
		return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value);
	}

	async function load() {
		loading = true;
		error = null;
		const id = page.params.id;
		if (!id) {
			error = tr('detail.missingRelease');
			loading = false;
			return;
		}
		try {
			if (isMBID(id)) {
				mode = 'musicbrainz';
				group = await getMusicBrainzReleaseGroup(id);
				const edition = pickEdition(group.releases);
				if (edition) await loadRelease(edition.id);
				const [libraryResult, wantedResult] = await Promise.all([
					searchLibrary(group.artist_credit || '', { limit: 200 }),
					listAcquisitionBadges(access.admin).catch(() => ({ wanted: [] }))
				]);
				localLibrary = libraryResult;
				wantedList = wantedResult.wanted;
			} else {
				mode = 'deezer';
				deezerAlbum = await getCatalogAlbum(id);
				const [libraryResult, wantedResult] = await Promise.all([
					searchLibrary(deezerAlbum.artist, { limit: 200 }),
					listAcquisitionBadges(access.admin).catch(() => ({ wanted: [] }))
				]);
				localLibrary = libraryResult;
				wantedList = wantedResult.wanted;
			}
		} catch {
			error = tr('detail.albumNoPage');
		} finally {
			loading = false;
		}
	}

	function pickEdition(releases: MBRelease[]): MBRelease | null {
		if (!releases || releases.length === 0) return null;
		const official = releases.filter((release) => release.status === 'Official');
		const pool = official.length > 0 ? official : releases;
		const dated = pool.filter((release) => release.date);
		return (dated.length > 0 ? dated : pool)[0] ?? releases[0];
	}

	async function loadRelease(id: string) {
		const signal = editions.start();
		loadingRelease = true;
		error = null;
		try {
			const loaded = await getMusicBrainzRelease(id, signal);
			if (!signal.aborted) release = loaded;
		} catch {
			if (!signal.aborted) error = tr('detail.editionError');
		} finally {
			if (!signal.aborted) loadingRelease = false;
		}
	}

	function mbTypeLabel(): string {
		if (!group) return tr('detail.release');
		const secondary = group.secondary_types ?? [];
		if (secondary.includes('Compilation')) return tr('shared.compilation');
		if (secondary.includes('Live')) return tr('shared.live');
		if (secondary.includes('Soundtrack')) return tr('detail.soundtrack');
		switch (group.primary_type) {
			case 'Album':
				return tr('library.album');
			case 'Single':
				return 'Single';
			case 'EP':
				return 'EP';
			default:
				return tr('detail.release');
		}
	}

	function deezerTrackOwned(track: CatalogTrack): boolean {
		return trackInLocal(track, localLibrary?.tracks ?? []);
	}

	function mbTrackOwned(track: MBTrack): boolean {
		if (
			track.recording_id &&
			localLibrary?.musicbrainz_recording_ids?.includes(track.recording_id)
		) {
			return true;
		}
		return trackInLocal(
			{
				title: track.title,
				artist: track.artist_credit || release?.artist_credit || group?.artist_credit || ''
			},
			localLibrary?.tracks ?? []
		);
	}

	function deezerTrackWanted(track: CatalogTrack): boolean {
		return inWishlist(track, wantedList);
	}

	function mbTrackWanted(track: MBTrack): boolean {
		return inWishlist(
			{
				title: track.title,
				artist: track.artist_credit || release?.artist_credit || group?.artist_credit || ''
			},
			wantedList
		);
	}

	function deezerTypeLabel(value: string): string {
		switch (value) {
			case 'album':
				return tr('library.album');
			case 'single':
				return 'Single';
			case 'ep':
				return 'EP';
			case 'compile':
				return tr('shared.compilation');
			default:
				return tr('detail.release');
		}
	}

	async function enqueueDeezerTrack(track: CatalogTrack) {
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
				album_artist: deezerAlbum?.artist,
				duration_ms: track.duration_ms,
				cover_url: deezerAlbum?.cover_medium || track.cover_medium,
				year: deezerAlbum?.year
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

	async function enqueueMBTrack(track: MBTrack) {
		if (!release || !group) return;
		const key = `mb:${track.recording_id || track.title}`;
		if (queued[key] === 'loading' || queued[key] === 'done') return;
		error = null;
		notice = null;
		queued = { ...queued, [key]: 'loading' };
		try {
			await access.submit({
				title: track.title,
				artist: track.artist_credit || release.artist_credit || group?.artist_credit || '',
				album: group?.title,
				album_artist: release.artist_credit || group.artist_credit,
				duration_ms: track.length_ms ?? 0,
				musicbrainz_recording_id: track.recording_id,
				musicbrainz_release_id: release.id,
				musicbrainz_release_group_id: group.id,
				cover_url: group.cover_url,
				year: group.year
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

	async function requestDeezerAlbum() {
		if (!deezerAlbum || queueingAlbum) return;
		queueingAlbum = true;
		error = null;
		notice = null;
		let added = 0;
		try {
			for (const track of deezerAlbum.tracks) {
				const key = `catalog:${track.id}`;
				if (queued[key] === 'done' || queued[key] === 'loading') continue;
				if (deezerTrackOwned(track) || deezerTrackWanted(track)) continue;
				queued = { ...queued, [key]: 'loading' };
				try {
					await access.submit({
						title: track.title,
						artist: track.artist,
						album: track.album,
						album_artist: deezerAlbum.artist,
						duration_ms: track.duration_ms,
						cover_url: deezerAlbum.cover_medium || track.cover_medium,
						year: deezerAlbum.year
					});
					queued = { ...queued, [key]: 'done' };
					added++;
				} catch {
					const next = { ...queued };
					delete next[key];
					queued = next;
					error = tr('detail.queuedTrackError', { title: track.title });
					break;
				}
			}
			if (added > 0)
				notice = access.admin
					? tr('detail.albumQueued', {
							count: pluralMessage(added, 'detail.queuedTrackOne', 'detail.queuedTrackMany')
						})
					: tr('discover.pending');
			else if (!error) notice = tr('detail.nothingToAdd');
		} finally {
			queueingAlbum = false;
		}
	}

	async function requestMBAlbum() {
		if (!release || !group || queueingAlbum) return;
		// Another edition can be chosen while this one is being requested.
		const edition = release;
		queueingAlbum = true;
		error = null;
		notice = null;
		let added = 0;
		try {
			for (const track of edition.tracks) {
				const key = `mb:${track.recording_id || track.title}`;
				if (queued[key] === 'done' || queued[key] === 'loading') continue;
				if (mbTrackOwned(track) || mbTrackWanted(track)) continue;
				queued = { ...queued, [key]: 'loading' };
				try {
					await access.submit({
						title: track.title,
						artist: track.artist_credit || edition.artist_credit || group.artist_credit,
						album: group.title,
						album_artist: edition.artist_credit || group.artist_credit,
						duration_ms: track.length_ms ?? 0,
						musicbrainz_recording_id: track.recording_id,
						musicbrainz_release_id: edition.id,
						musicbrainz_release_group_id: group.id,
						cover_url: group.cover_url,
						year: group.year
					});
					queued = { ...queued, [key]: 'done' };
					added++;
				} catch {
					const next = { ...queued };
					delete next[key];
					queued = next;
					error = tr('detail.queuedTrackError', { title: track.title });
					break;
				}
			}
			if (added > 0)
				notice = access.admin
					? tr('detail.releaseQueued', {
							count: pluralMessage(added, 'detail.queuedTrackOne', 'detail.queuedTrackMany')
						})
					: tr('discover.pending');
			else if (!error) notice = tr('detail.nothingToAdd');
		} finally {
			queueingAlbum = false;
		}
	}

	function togglePreview(track: CatalogTrack) {
		if (!track.preview_url) return;
		if (previewID === track.id) {
			previewAudio?.pause();
			previewID = null;
			return;
		}
		previewAudio?.pause();
		const audio = new Audio(track.preview_url);
		previewAudio = audio;
		previewID = track.id;
		audio.addEventListener('ended', () => {
			if (previewAudio === audio) previewID = null;
		});
		audio.play().catch(() => {
			if (previewAudio === audio) previewID = null;
			error = tr('detail.previewError');
		});
	}
</script>

<svelte:head>
	<title
		>{mode === 'musicbrainz'
			? (group?.title ?? tr('detail.release'))
			: (deezerAlbum?.title ?? tr('library.album'))} · Audiofonyx</title
	>
</svelte:head>

<div class="mx-auto max-w-[1420px]">
	<nav
		class="flex flex-wrap items-center gap-2 text-xs text-muted"
		aria-label={tr('detail.breadcrumb')}
	>
		<a href={resolve('/search')} class="inline-flex items-center gap-1.5 transition hover:text-ink">
			<ArrowLeft size={13} />
			{tr('home.shortcutSearch')}
		</a>
		{#if mode === 'musicbrainz' && group}
			<span class="text-faint">/</span>
			<span>{group.artist_credit || tr('library.artist')}</span>
		{:else if deezerAlbum}
			<span class="text-faint">/</span>
			<a
				href={resolve('/catalog/artists/[id]', { id: String(deezerAlbum.artist_id) })}
				class="transition hover:text-ink"
			>
				{deezerAlbum.artist}
			</a>
		{/if}
		<span class="text-faint">/</span>
		<span class="truncate text-ink">
			{mode === 'musicbrainz'
				? (group?.title ?? tr('detail.release'))
				: (deezerAlbum?.title ?? tr('library.album'))}
		</span>
	</nav>

	{#if loading}
		<div
			class="mt-5 grid animate-pulse grid-cols-1 gap-6 rounded-panel border border-line bg-surface p-6 sm:grid-cols-[220px_minmax(0,1fr)] sm:items-end sm:p-8"
		>
			<div class="aspect-square w-full max-w-[220px] rounded-2xl bg-ink/10"></div>
			<div class="space-y-3">
				<div class="h-3 w-20 rounded bg-ink/10"></div>
				<div class="h-14 w-80 max-w-full rounded bg-ink/10"></div>
				<div class="h-4 w-56 rounded bg-ink/10"></div>
			</div>
		</div>
	{:else if error && !group && !deezerAlbum}
		<div class="mt-6 rounded-2xl border border-danger/30 bg-danger/5 px-6 py-10 text-center">
			<p class="font-display text-2xl text-ink">{tr('detail.albumNoPage')}</p>
			<p class="mt-2 text-sm text-muted">{error}</p>
			<button
				type="button"
				onclick={() => void load()}
				class="mt-4 text-xs font-semibold text-accent underline underline-offset-4"
			>
				{tr('discover.retry')}
			</button>
		</div>
	{:else if mode === 'musicbrainz' && group}
		<header
			class="mt-5 grid grid-cols-1 gap-6 rounded-panel border border-line bg-surface p-6 shadow-[0_12px_30px_-14px_var(--shadow)] sm:grid-cols-[220px_minmax(0,1fr)] sm:items-end sm:p-8"
		>
			<div
				class="aspect-square w-full max-w-[220px] overflow-hidden rounded-2xl border border-line bg-accent/10 shadow-[0_12px_30px_-14px_var(--shadow)]"
			>
				{#if group.cover_url}
					<img src={group.cover_url} alt={group.title} class="size-full object-cover" />
				{:else}
					<span class="grid size-full place-items-center font-display text-7xl text-accent">
						{group.title.charAt(0).toUpperCase()}
					</span>
				{/if}
			</div>
			<div class="min-w-0">
				<p class="font-mono text-[9px] font-medium tracking-[0.2em] text-accent uppercase">
					{tr('shared.explore')} ·
					{mbTypeLabel()}
					{#if group.year}<span class="text-faint"> · {group.year}</span>{/if}
				</p>
				<h1
					dir="auto"
					class="mt-2 font-display text-5xl leading-[0.92] font-semibold tracking-[-0.065em] break-words text-ink sm:text-6xl"
				>
					{group.title}
				</h1>
				<p class="mt-3 text-lg font-medium text-ink">
					{group.artist_credit || tr('library.artist')}
				</p>
				<p class="mt-2 text-sm text-muted">
					{pluralMessage(group.releases.length, 'detail.releasesOne', 'detail.releasesMany')}
				</p>
				<div class="mt-5 flex flex-wrap items-center gap-3">
					<button
						type="button"
						disabled={queueingAlbum || !release || release.tracks.length === 0}
						onclick={() => void requestMBAlbum()}
						class="inline-flex h-10 items-center justify-center gap-2 rounded-full bg-accent px-5 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:cursor-not-allowed disabled:opacity-40"
					>
						{#if queueingAlbum}
							<LoaderCircle class="animate-spin" size={15} />
							{access.admin ? tr('discover.queuing') : tr('discover.sending')}
						{:else}
							<Download size={15} />
							{access.admin ? tr('detail.downloadRelease') : tr('detail.requestRelease')}
						{/if}
					</button>
					<a
						href={`https://musicbrainz.org/release-group/${group.id}`}
						target="_blank"
						rel="external noreferrer"
						class="inline-flex items-center gap-1.5 text-xs font-medium text-muted transition hover:text-accent"
					>
						{tr('detail.onMusicBrainz')}
						<ArrowUpRight size={13} />
					</a>
				</div>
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
		{#if error}
			<p class="mt-5 border-s-2 border-danger ps-4 text-sm text-danger">{error}</p>
		{/if}

		{#if group.releases.length > 0}
			<section class="mt-8">
				<label
					for="edition-select"
					class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase"
				>
					{tr('detail.edition')}
				</label>
				<select
					id="edition-select"
					value={release?.id}
					onchange={(event) => void loadRelease(event.currentTarget.value)}
					class="mt-2 h-10 w-full max-w-md rounded-2xl border border-line-strong bg-surface px-4 text-sm text-ink focus:border-accent focus:outline-none disabled:opacity-50"
				>
					{#each group.releases as edition (edition.id)}
						<option value={edition.id}>
							{edition.date || tr('detail.noDate')} · {edition.country || '—'} · {edition.status ||
								'—'} · {edition.media_format || '—'} · {pluralMessage(
								edition.track_count,
								'library.trackCountOne',
								'library.trackCountMany'
							)}
						</option>
					{/each}
				</select>
			</section>
		{/if}

		<section class="mt-6">
			<div class="flex items-baseline gap-3">
				<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
					{tr('library.tracks')}
				</h2>
				{#if loadingRelease}
					<LoaderCircle size={14} class="animate-spin text-accent" />
				{:else if release}
					<span class="font-mono text-[10px] text-faint">
						{release.tracks.length.toString().padStart(2, '0')}
					</span>
				{/if}
			</div>
			{#if release}
				<ul class="mt-3 divide-y divide-line border-y border-line">
					{#each release.tracks as track, index (track.recording_id || `${track.title}-${index}`)}
						{@const key = `mb:${track.recording_id || track.title}`}
						{@const state = queued[key]}
						{@const owned = mbTrackOwned(track)}
						{@const requested = mbTrackWanted(track)}
						<li
							class="grid grid-cols-1 items-center gap-3 py-3 sm:grid-cols-[2.25rem_minmax(0,1fr)_auto]"
						>
							<span class="font-mono text-xs text-faint">{track.number || String(index + 1)}</span>
							<div class="min-w-0">
								<p
									dir="auto"
									class="truncate font-display text-lg leading-tight font-medium tracking-[-0.025em] text-ink"
								>
									{track.title}
								</p>
								<p class="mt-1 truncate text-sm text-muted">
									{track.artist_credit || release.artist_credit || tr('library.artist')}
									{#if track.length_ms}<span class="text-faint">
											· {formatDurationMs(track.length_ms)}
										</span>{/if}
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
									disabled={state === 'loading' || state === 'done'}
									onclick={() => void enqueueMBTrack(track)}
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
			{/if}
		</section>
	{:else if deezerAlbum}
		<header
			class="mt-5 grid grid-cols-1 gap-6 rounded-panel border border-line bg-surface p-6 shadow-[0_12px_30px_-14px_var(--shadow)] sm:grid-cols-[220px_minmax(0,1fr)] sm:items-end sm:p-8"
		>
			<div
				class="aspect-square w-full max-w-[220px] overflow-hidden rounded-2xl border border-line bg-accent/10 shadow-[0_12px_30px_-14px_var(--shadow)]"
			>
				{#if deezerAlbum.cover_big || deezerAlbum.cover_medium}
					<img
						src={deezerAlbum.cover_big || deezerAlbum.cover_medium}
						alt={deezerAlbum.title}
						class="size-full object-cover"
					/>
				{:else}
					<span class="grid size-full place-items-center font-display text-7xl text-accent">
						{deezerAlbum.title.charAt(0).toUpperCase()}
					</span>
				{/if}
			</div>
			<div class="min-w-0">
				<p class="font-mono text-[9px] font-medium tracking-[0.2em] text-accent uppercase">
					{tr('shared.explore')} ·
					{deezerTypeLabel(deezerAlbum.record_type)}
					{#if deezerAlbum.year}<span class="text-faint"> · {deezerAlbum.year}</span>{/if}
				</p>
				<h1
					dir="auto"
					class="mt-2 font-display text-5xl leading-[0.92] font-semibold tracking-[-0.065em] break-words text-ink sm:text-6xl"
				>
					{deezerAlbum.title}
				</h1>
				<a
					href={resolve('/catalog/artists/[id]', { id: String(deezerAlbum.artist_id) })}
					class="mt-3 inline-block text-lg font-medium text-ink underline decoration-ink/20 underline-offset-4 transition hover:text-accent hover:decoration-accent"
				>
					{deezerAlbum.artist}
				</a>
				<p class="mt-2 text-sm text-muted">
					{pluralMessage(
						deezerAlbum.track_count,
						'library.trackCountOne',
						'library.trackCountMany'
					)}
					{#if deezerAlbum.duration_ms > 0}
						· {formatDurationMs(deezerAlbum.duration_ms)}{/if}
				</p>
				<div class="mt-5 flex flex-wrap items-center gap-3">
					<button
						type="button"
						disabled={queueingAlbum || deezerAlbum.tracks.length === 0}
						onclick={() => void requestDeezerAlbum()}
						class="inline-flex h-10 items-center justify-center gap-2 rounded-full bg-accent px-5 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:cursor-not-allowed disabled:opacity-40"
					>
						{#if queueingAlbum}
							<LoaderCircle class="animate-spin" size={15} />
							{access.admin ? tr('discover.queuing') : tr('discover.sending')}
						{:else}
							<Download size={15} />
							{access.admin ? tr('detail.downloadAlbum') : tr('detail.requestAlbum')}
						{/if}
					</button>
					<a
						href={`https://www.deezer.com/album/${deezerAlbum.id}`}
						target="_blank"
						rel="external noreferrer"
						class="inline-flex items-center gap-1.5 text-xs font-medium text-muted transition hover:text-accent"
					>
						{tr('detail.onDeezer')}
						<ArrowUpRight size={13} />
					</a>
				</div>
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
		{#if error}
			<p class="mt-5 border-s-2 border-danger ps-4 text-sm text-danger">{error}</p>
		{/if}

		<section class="mt-8">
			<div class="flex items-baseline gap-3">
				<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
					{tr('library.tracks')}
				</h2>
				<span class="font-mono text-[10px] text-faint">
					{deezerAlbum.tracks.length.toString().padStart(2, '0')}
				</span>
			</div>
			<ul class="mt-3 divide-y divide-line border-y border-line">
				{#each deezerAlbum.tracks as track, index (track.id)}
					{@const state = queued[`catalog:${track.id}`]}
					{@const owned = deezerTrackOwned(track)}
					{@const requested = deezerTrackWanted(track)}
					<li class="grid grid-cols-1 items-center gap-3 py-2 sm:grid-cols-[minmax(0,1fr)_auto]">
						<button
							type="button"
							disabled={!track.preview_url}
							onclick={() => togglePreview(track)}
							class="group grid min-w-0 grid-cols-[2.4rem_minmax(0,1fr)] items-center gap-3 rounded-[1rem] px-2 py-1.5 text-start transition enabled:hover:bg-surface-raised/55"
							aria-label={`${previewID === track.id ? tr('detail.stopPreview') : tr('detail.playPreview')}: ${track.title}`}
							title={previewID === track.id ? tr('detail.stopPreview') : tr('detail.playPreview')}
						>
							<span class="relative grid size-9 place-items-center">
								<span
									class={[
										'font-mono text-[11px] text-faint tabular-nums',
										previewID === track.id
											? 'opacity-0'
											: 'group-enabled:group-hover:opacity-0 group-enabled:group-focus-visible:opacity-0 [@media(hover:none)]:group-enabled:opacity-0'
									]}
								>
									{String(index + 1).padStart(2, '0')}
								</span>
								<span
									class={[
										'absolute inset-0 grid place-items-center rounded-full border border-accent/30 bg-accent/10 text-accent transition',
										previewID !== track.id &&
											'opacity-0 group-enabled:group-hover:opacity-100 group-enabled:group-focus-visible:opacity-100 [@media(hover:none)]:group-enabled:opacity-100'
									]}
								>
									{#if previewID === track.id}
										<Square size={12} fill="currentColor" />
									{:else}
										<Play size={13} fill="currentColor" />
									{/if}
								</span>
							</span>
							<span class="min-w-0">
								<span
									class="block truncate font-display text-lg leading-tight font-medium tracking-[-0.025em] text-ink"
								>
									{track.title}
									{#if track.explicit}
										<span
											class="ms-1 inline-grid size-4 place-items-center rounded-sm border border-line-strong align-middle font-mono text-[8px] text-faint"
											title={tr('detail.explicit')}
										>
											E
										</span>
									{/if}
								</span>
								<span dir="auto" class="mt-1 block truncate text-sm text-muted">
									{track.artist}
									<span class="text-faint">· {formatDurationMs(track.duration_ms)}</span>
								</span>
							</span>
						</button>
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
								disabled={state === 'loading' || state === 'done'}
								onclick={() => void enqueueDeezerTrack(track)}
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

		{#if deezerAlbum.label || (deezerAlbum.genres && deezerAlbum.genres.length > 0)}
			<section class="mt-8 grid gap-5 border-t border-line pt-5 text-sm sm:grid-cols-2">
				{#if deezerAlbum.label}
					<div>
						<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
							{tr('detail.label')}
						</p>
						<p dir="auto" class="mt-1 text-ink">{deezerAlbum.label}</p>
					</div>
				{/if}
				{#if deezerAlbum.genres && deezerAlbum.genres.length > 0}
					<div>
						<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
							{tr('detail.genres')}
						</p>
						<div class="mt-2 flex flex-wrap gap-1.5">
							{#each deezerAlbum.genres as genre (genre)}
								<span class="rounded-full border border-line-strong px-2.5 py-1 text-xs text-muted">
									{genre}
								</span>
							{/each}
						</div>
					</div>
				{/if}
			</section>
		{/if}
	{/if}
</div>
