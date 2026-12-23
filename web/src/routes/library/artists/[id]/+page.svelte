<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onDestroy, onMount } from 'svelte';
	import { provideLibraryFavorites } from '#lib/library-favorites.svelte.js';
	import { LatestRequest } from '#lib/latest.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ArrowLeft, Heart, Music2, UserRound } from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import TrackList from '#lib/components/TrackList.svelte';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import {
		getAlbums,
		getArtists,
		removeArtistFromLibrary,
		searchCatalog,
		searchLibrary,
		type Album,
		type Artist,
		type Track
	} from '#lib/api/client.js';

	let loading = $state(true);
	let error = $state<string | null>(null);
	let artist = $state<Artist | null>(null);
	let albums = $state<Album[]>([]);
	let tracks = $state<Track[]>([]);
	const favorites = provideLibraryFavorites();
	let starred = $derived(artist ? favorites.has('artist', artist.id) : false);
	let starSaving = $state(false);
	let starError = $state<string | null>(null);
	let artistImage = $state<string | null>(null);
	let removing = $state(false);
	let removeError = $state<string | null>(null);

	onMount(() => {
		void load();
	});

	async function load() {
		loading = true;
		error = null;
		try {
			const [artistsResult, albumsResult] = await Promise.all([
				getArtists(),
				getAlbums({ limit: 200, artistId: page.params.id })
			]);
			artist = artistsResult.artists.find((entry) => entry.id === page.params.id) ?? null;
			if (!artist) {
				error = tr('detail.artistRemoved');
				return;
			}
			albums = albumsResult.albums;
			const artistName = artist.name;
			const catalog = await searchCatalog(artistName, 3).catch(() => null);
			if (catalog) {
				const match = catalog.artists.find(
					(entry) => entry.name.trim().toLocaleLowerCase() === artistName.trim().toLocaleLowerCase()
				);
				artistImage = match ? (match.picture_big ?? match.picture_medium ?? null) : null;
			}
			const found = await searchLibrary(artistName, { limit: 100 });
			tracks = found.tracks.filter((track) => track.artist_id === artist?.id);
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('detail.artistLoadError');
		} finally {
			loading = false;
		}
	}

	const refreshes = new LatestRequest();
	onDestroy(() => refreshes.cancel());

	/** Shows the artist as it is after something of theirs was removed or edited. */
	async function refresh() {
		if (!artist) return;
		const { id, name } = artist;
		const signal = refreshes.start();
		removeError = null;
		try {
			const [artistsResult, albumsResult, found] = await Promise.all([
				getArtists(signal),
				getAlbums({ limit: 200, artistId: id, signal }),
				searchLibrary(name, { limit: 100, signal })
			]);
			if (signal.aborted) return;
			const next = artistsResult.artists.find((entry) => entry.id === id);
			if (!next || next.track_count === 0) {
				await goto(resolve('/library'));
				return;
			}
			artist = next;
			albums = albumsResult.albums;
			tracks = found.tracks.filter((track) => track.artist_id === id);
		} catch {
			if (!signal.aborted) removeError = tr('detail.artistLoadError');
		}
	}

	async function toggleStar() {
		if (!artist || !favorites.ready || starSaving) return;
		starSaving = true;
		starError = null;
		try {
			await favorites.save('artist', artist.id, !starred);
		} catch {
			starError = tr('detail.favoriteError');
		} finally {
			starSaving = false;
		}
	}

	async function removeArtist(deleteFiles: boolean) {
		if (!access.admin) return;
		if (!artist || removing) return;
		const message = deleteFiles
			? tr('detail.deleteFiles', { title: artist.name, count: artist.track_count })
			: tr('detail.removeFiles', { title: artist.name });
		const confirmed = await askConfirm({
			title: deleteFiles ? tr('library.deleteDisk') : tr('library.removeLibrary'),
			message,
			confirmLabel: deleteFiles ? tr('shared.delete') : tr('shared.remove'),
			danger: deleteFiles
		});
		if (!confirmed) return;
		removing = true;
		removeError = null;
		try {
			await removeArtistFromLibrary(artist.id, deleteFiles);
			await goto(resolve('/library'));
		} catch (cause) {
			// Part of the files may be gone already; show what is left.
			await load();
			removeError = cause instanceof Error ? cause.message : tr('library.removeError');
		} finally {
			removing = false;
		}
	}
</script>

<svelte:head><title>{artist?.name ?? tr('library.artist')} · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1320px]">
	<nav class="flex items-center gap-2 text-xs text-muted" aria-label={tr('detail.breadcrumb')}>
		<a
			href={resolve('/library')}
			class="inline-flex items-center gap-1.5 transition hover:text-accent"
		>
			<ArrowLeft size={13} />
			{tr('library.heading')}
		</a>
		<span class="text-faint">/</span>
		<span class="text-ink">{tr('library.artist')}</span>
	</nav>

	{#if loading}
		<div class="mt-8 grid gap-4">
			<div class="h-9 w-40 animate-pulse rounded-full bg-surface-raised"></div>
			<div class="h-24 w-2/3 animate-pulse rounded-2xl bg-surface-raised"></div>
			<div class="h-40 w-full animate-pulse rounded-2xl bg-surface-raised"></div>
		</div>
	{:else if error}
		<div
			class="mt-8 rounded-2xl border border-dashed border-line-strong bg-surface px-6 py-14 text-center"
		>
			<UserRound size={26} class="mx-auto text-faint" />
			<p class="mt-4 font-display text-2xl text-ink">{error}</p>
			<a
				href={resolve('/search')}
				class="mt-4 inline-flex items-center gap-2 text-sm font-medium text-accent"
			>
				{tr('detail.backSearch')}
			</a>
		</div>
	{:else if artist}
		<header
			class="mt-4 flex flex-col gap-6 rounded-panel border border-line bg-surface p-6 sm:flex-row sm:items-end sm:justify-between sm:p-8"
		>
			<div class="flex min-w-0 items-center gap-5">
				{#if artistImage}
					<img
						src={artistImage}
						alt=""
						class="size-24 shrink-0 rounded-full border border-line object-cover shadow-[0_16px_36px_-18px_var(--shadow)] sm:size-32"
					/>
				{:else}
					<span
						class="grid size-24 shrink-0 place-items-center rounded-full border border-line bg-accent/10 font-display text-5xl font-bold text-accent shadow-[0_16px_36px_-18px_var(--shadow)] sm:size-32"
					>
						{artist.name.charAt(0).toLocaleUpperCase()}
					</span>
				{/if}
				<div class="min-w-0">
					<p class="font-mono text-[9px] font-medium tracking-[0.2em] text-accent uppercase">
						{tr('detail.archiveArtist')}
					</p>
					<h1
						dir="auto"
						class="mt-2 font-display text-5xl leading-[0.92] font-extrabold tracking-[-0.06em] break-words text-ink sm:text-6xl"
					>
						{artist.name}
					</h1>
					<p class="mt-2 font-mono text-[10px] tracking-[0.08em] text-muted uppercase">
						{pluralMessage(artist.album_count, 'library.albumCountOne', 'library.albumCountMany')} · {pluralMessage(
							artist.track_count,
							'library.trackCountOne',
							'library.trackCountMany'
						)}
					</p>
				</div>
			</div>
			<div class="flex shrink-0 flex-col gap-2 sm:items-end">
				<div class="flex flex-wrap items-center gap-2">
					<button
						type="button"
						disabled={!favorites.ready || starSaving}
						aria-pressed={starred}
						onclick={() => void toggleStar()}
						class={[
							'inline-flex items-center gap-1.5 rounded-full border px-4 py-2.5 text-xs font-medium transition disabled:opacity-50',
							starred
								? 'border-accent bg-accent/10 text-accent'
								: 'border-line-strong text-ink hover:border-accent hover:text-accent'
						]}
					>
						<Heart size={14} fill={starred ? 'currentColor' : 'none'} />
						{starred ? tr('collection.removeFavorite') : tr('library.favorite')}
					</button>
					{#if access.admin}<ActionMenu
							label={tr('detail.artistMore')}
							actions={[
								{
									label: tr('library.removeLibrary'),
									danger: true,
									onSelect: () => void removeArtist(false)
								},
								{
									label: tr('library.deleteDisk'),
									danger: true,
									onSelect: () => void removeArtist(true)
								}
							]}
						/>{/if}
				</div>
				{#if starError}
					<p class="text-xs text-danger">{starError}</p>
				{/if}
				{#if removeError}
					<p class="text-xs text-danger" role="alert">{removeError}</p>
				{/if}
			</div>
		</header>

		{#if albums.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline justify-between gap-3">
					<div>
						<p class="font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
							{tr('detail.localDisco')}
						</p>
						<h2 class="mt-1.5 font-display text-3xl font-bold tracking-[-0.045em] text-ink">
							{tr('library.albums')}
						</h2>
					</div>
					<span class="font-mono text-[10px] text-faint">
						{albums.length.toString().padStart(2, '0')}
					</span>
				</div>
				<div class="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6">
					{#each albums as album (album.id)}
						<AlbumCard {album} onRemoved={() => void refresh()} />
					{/each}
				</div>
			</section>
		{/if}

		{#if tracks.length > 0}
			<section class="mt-10">
				<div class="flex items-baseline justify-between gap-3">
					<div>
						<p class="font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
							{tr('detail.allTracks')}
						</p>
						<h2 class="mt-1.5 font-display text-3xl font-bold tracking-[-0.045em] text-ink">
							{tr('library.tracks')}
						</h2>
					</div>
					<span class="font-mono text-[10px] text-faint">
						{tracks.length.toString().padStart(2, '0')}
					</span>
				</div>
				<div class="mt-4 rounded-panel border border-line bg-surface px-3 sm:px-5">
					<TrackList
						{tracks}
						showAlbum
						onRemoved={() => void refresh()}
						onChanged={() => void refresh()}
					/>
				</div>
			</section>
		{:else}
			<p class="mt-9 flex items-center gap-2 text-sm text-muted">
				<Music2 size={16} />
				{tr('detail.noStandalone')}
			</p>
		{/if}
	{/if}
</div>
