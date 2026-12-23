<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onDestroy, onMount } from 'svelte';
	import { provideLibraryFavorites } from '#lib/library-favorites.svelte.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ArrowLeft, Disc3, Heart, Play } from '@lucide/svelte';
	import TrackList from '#lib/components/TrackList.svelte';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import {
		ApiError,
		albumCoverUrl,
		getAlbum,
		removeAlbumFromLibrary,
		type AlbumDetail
	} from '#lib/api/client.js';
	import { LatestRequest } from '#lib/latest.js';
	import { formatTime } from '#lib/format.js';
	import { player } from '#lib/player.svelte.js';

	let album = $state<AlbumDetail | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let coverFailed = $state(false);
	const favorites = provideLibraryFavorites();
	let starred = $derived(album ? favorites.has('album', album.id) : false);
	let starSaving = $state(false);
	let starError = $state<string | null>(null);
	let removing = $state(false);
	let removeError = $state<string | null>(null);

	onMount(() => {
		void load();
	});

	async function load() {
		loading = true;
		error = null;
		try {
			const id = page.params.id;
			if (!id) {
				error = tr('detail.albumMissing');
				return;
			}
			album = await getAlbum(id);
		} catch (cause) {
			if (cause instanceof ApiError && cause.status === 404) {
				error = tr('detail.albumRemoved');
			} else {
				error = tr('detail.albumLoadError');
			}
		} finally {
			loading = false;
		}
	}

	const refreshes = new LatestRequest();
	onDestroy(() => refreshes.cancel());

	/** Shows the album as it is after one of its tracks was removed or edited. */
	async function refresh() {
		if (!album) return;
		const signal = refreshes.start();
		removeError = null;
		try {
			const next = await getAlbum(album.id, signal);
			if (signal.aborted) return;
			if (next.tracks.length > 0) album = next;
			else await goto(resolve('/library'));
		} catch (cause) {
			if (signal.aborted) return;
			if (cause instanceof ApiError && cause.status === 404) await goto(resolve('/library'));
			else removeError = tr('detail.albumLoadError');
		}
	}

	let totalSeconds = $derived(
		album ? album.tracks.reduce((total, track) => total + (track.duration_ms || 0), 0) / 1000 : 0
	);

	function playAll() {
		if (album && album.tracks.length > 0) player.play(album.tracks, 0);
	}

	async function removeAlbum(deleteFiles: boolean) {
		if (!access.admin) return;
		if (!album || removing) return;
		const message = deleteFiles
			? tr('detail.deleteFiles', { title: album.title, count: album.tracks.length })
			: tr('detail.removeFiles', { title: album.title });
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
			await removeAlbumFromLibrary(album.id, deleteFiles);
			await goto(resolve('/library'));
		} catch (cause) {
			// Part of the files may be gone already; show what is left.
			await load();
			removeError = cause instanceof Error ? cause.message : tr('library.removeError');
		} finally {
			removing = false;
		}
	}

	async function toggleStar() {
		if (!album || !favorites.ready || starSaving) return;
		starSaving = true;
		starError = null;
		try {
			await favorites.save('album', album.id, !starred);
		} catch {
			starError = tr('detail.favoriteError');
		} finally {
			starSaving = false;
		}
	}
</script>

<svelte:head>
	<title>{album?.title ?? tr('library.album')} · Audiofonyx</title>
</svelte:head>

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
		<span class="text-ink">{tr('library.album')}</span>
	</nav>

	{#if loading}
		<div
			class="mt-8 grid animate-pulse grid-cols-1 gap-6 sm:grid-cols-[14rem_minmax(0,1fr)]"
			aria-hidden="true"
		>
			<div class="aspect-square rounded-panel border border-line bg-surface"></div>
			<div class="space-y-3 pt-4">
				<div class="h-3 w-20 rounded-full bg-surface"></div>
				<div class="h-12 w-3/4 rounded-lg bg-surface"></div>
				<div class="h-4 w-36 rounded-full bg-surface"></div>
			</div>
		</div>
	{:else if error}
		<div class="mt-16 text-center">
			<p class="font-display text-3xl font-medium tracking-[-0.03em] text-ink">{error}</p>
			<a
				href={resolve('/library')}
				class="mt-5 inline-flex rounded-full bg-accent px-5 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
			>
				{tr('detail.backLibrary')}
			</a>
		</div>
	{:else if album}
		<section class="native-album-hero relative mt-4 rounded-panel border border-line">
			<div class="absolute inset-0 overflow-hidden rounded-[inherit]" aria-hidden="true">
				{#if !coverFailed}
					<img
						src={albumCoverUrl(album.id, 100)}
						alt=""
						class="pointer-events-none absolute inset-0 size-full scale-125 object-cover opacity-25 blur-3xl"
					/>
				{/if}
				<div
					class="native-album-wash absolute inset-0 bg-gradient-to-r from-surface/65 via-surface/80 to-surface"
				></div>
			</div>

			<div
				class="native-album-layout relative grid grid-cols-1 gap-4 p-4 sm:grid-cols-[12rem_minmax(0,1fr)] sm:items-center sm:p-6"
			>
				<div
					class="relative aspect-square overflow-hidden rounded-[1.4rem] border border-line bg-surface-raised shadow-[0_40px_80px_-30px_var(--shadow)]"
				>
					<div
						class="pointer-events-none absolute -end-12 -top-12 size-44 rounded-full bg-accent/15 blur-3xl"
					></div>
					{#if !coverFailed}
						<img
							src={albumCoverUrl(album.id, 800)}
							alt={tr('player.cover', { title: album.title })}
							class="size-full object-cover"
							onerror={() => (coverFailed = true)}
						/>
					{:else}
						<div class="grid size-full place-items-center text-accent/70">
							<Disc3 size={72} strokeWidth={1.2} />
						</div>
					{/if}
				</div>

				<div class="min-w-0 pb-1">
					<p class="font-mono text-[9px] font-medium tracking-[0.2em] text-accent uppercase">
						{tr('library.album')}
					</p>
					<h1
						dir="auto"
						class="mt-3 font-display text-5xl leading-[0.91] font-extrabold tracking-[-0.06em] text-balance text-ink sm:text-6xl"
					>
						{album.title}
					</h1>
					<p class="mt-3 text-base font-medium text-muted">
						<a
							href={resolve('/library/artists/[id]', { id: album.artist_id })}
							class="transition hover:text-accent"
						>
							{album.artist}
						</a>
					</p>
					<p class="mt-1.5 font-mono text-[10px] tracking-[0.08em] text-faint uppercase">
						{[
							album.year,
							pluralMessage(album.track_count, 'library.trackCountOne', 'library.trackCountMany'),
							totalSeconds > 0 ? formatTime(totalSeconds) : null
						]
							.filter(Boolean)
							.join(' · ')}
					</p>
					<div class="mt-6 flex flex-wrap items-center gap-2.5">
						<button
							type="button"
							onclick={playAll}
							class="inline-flex items-center gap-2 rounded-full bg-accent px-5 py-3 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
						>
							<Play size={15} fill="currentColor" />
							{tr('detail.playAll')}
						</button>
						<button
							type="button"
							disabled={!favorites.ready || starSaving}
							aria-pressed={starred}
							onclick={() => void toggleStar()}
							class={[
								'inline-flex items-center gap-2 rounded-full border px-4 py-3 text-sm font-medium transition disabled:opacity-50',
								starred
									? 'border-accent bg-accent/10 text-accent'
									: 'border-line-strong text-ink hover:border-accent hover:text-accent'
							]}
						>
							<Heart size={15} fill={starred ? 'currentColor' : 'none'} />
							{starred ? tr('collection.removeFavorite') : tr('library.favorite')}
						</button>
						{#if access.admin}<div class="desktop-album-actions">
								<ActionMenu
									label={tr('detail.albumMore')}
									actions={[
										{
											label: tr('library.removeLibrary'),
											danger: true,
											onSelect: () => void removeAlbum(false)
										},
										{
											label: tr('library.deleteDisk'),
											danger: true,
											onSelect: () => void removeAlbum(true)
										}
									]}
								/>
							</div>{/if}
					</div>
					{#if starError}
						<p class="mt-2 text-xs text-danger">{starError}</p>
					{/if}
					{#if removeError}
						<p class="mt-2 text-xs text-danger" role="alert">{removeError}</p>
					{/if}
				</div>
			</div>
		</section>

		<section class="mt-4 rounded-panel border border-line bg-surface p-2 sm:p-3">
			<div class="flex items-center justify-between px-3 pt-3 pb-2">
				<div>
					<p class="font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
						{tr('detail.playlist')}
					</p>
					<h2 class="mt-1 font-display text-xl font-semibold tracking-[-0.03em] text-ink">
						{tr('library.tracks')}
					</h2>
				</div>
				<span class="font-mono text-[10px] tracking-[0.14em] text-faint uppercase">
					{album.tracks.length}
				</span>
			</div>
			<TrackList
				tracks={album.tracks}
				desktopMaintenance
				onRemoved={() => void refresh()}
				onChanged={() => void refresh()}
			/>
		</section>
	{/if}
</div>
