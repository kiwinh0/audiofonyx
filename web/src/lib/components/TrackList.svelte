<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { goto } from '$app/navigation';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import { Heart, LoaderCircle, Pause, Play } from '@lucide/svelte';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import PlaylistPickerDialog from '#lib/components/PlaylistPickerDialog.svelte';
	import LyricsEditorDialog from '#lib/components/LyricsEditorDialog.svelte';
	import TrackEditDialog from '#lib/components/TrackEditDialog.svelte';
	import {
		ApiError,
		removeTrackFromLibrary,
		rescanTrack,
		trackCoverUrl,
		type Track
	} from '#lib/api/client.js';
	import { useLibraryFavorites } from '#lib/library-favorites.svelte.js';
	import { formatDurationMs } from '#lib/format.js';
	import { player } from '#lib/player.svelte.js';

	let {
		tracks,
		showAlbum = false,
		onRemoved,
		onChanged,
		selectable = false,
		selectedIds,
		onToggleSelect,
		onFavoriteChanged,
		desktopMaintenance = false,
		table = false
	}: {
		tracks: Track[];
		showAlbum?: boolean;
		onRemoved?: (track: Track) => void;
		onChanged?: (track: Track) => void;
		selectable?: boolean;
		selectedIds?: string[];
		onToggleSelect?: (id: string) => void;
		onFavoriteChanged?: (track: Track, starred: boolean) => void;
		desktopMaintenance?: boolean;
		/** Columns with cover, album, year and quality, for a sheet that scrolls by itself. */
		table?: boolean;
	} = $props();
	const favorites = useLibraryFavorites();
	let favoriteError = $state(false);
	let actionError = $state<string | null>(null);
	let editingTrack = $state<Track | null>(null);
	let playlistTrackIds = $state<string[] | null>(null);
	let lyricsTrack = $state<Track | null>(null);

	let desktopPointer = $state(false);
	$effect(() => {
		if (!desktopMaintenance) return;
		const media = window.matchMedia('(hover: hover) and (pointer: fine)');
		const update = () => (desktopPointer = media.matches);
		update();
		media.addEventListener('change', update);
		return () => media.removeEventListener('change', update);
	});

	function quality(track: Track): string {
		const name = track.codec.toUpperCase();
		return track.bitrate > 0 ? `${name} ${Math.round(track.bitrate / 1000)}` : name;
	}

	function playRow(index: number) {
		if (isCurrent(tracks[index])) player.toggle();
		else player.play(tracks, index);
	}

	function isCurrent(track: Track): boolean {
		return player.current?.id === track.id;
	}

	async function toggleFavorite(track: Track) {
		favoriteError = false;
		try {
			const starred = await favorites.save('track', track.id, !favorites.has('track', track.id));
			if (starred !== undefined) onFavoriteChanged?.(track, starred);
		} catch {
			favoriteError = true;
		}
	}

	function actionsFor(track: Track) {
		return [
			{ label: tr('shared.next'), onSelect: () => player.addToQueue([track], true) },
			{ label: tr('library.addQueue'), onSelect: () => player.addToQueue([track]) },
			{
				label: tr('shared.album'),
				onSelect: () => void goto(resolve('/library/albums/[id]', { id: track.album_id }))
			},
			{
				label: tr('shared.artist'),
				onSelect: () => void goto(resolve('/library/artists/[id]', { id: track.artist_id }))
			},
			...(favorites.ready
				? [
						{
							label: tr(
								favorites.has('track', track.id) ? 'collection.removeFavorite' : 'library.favorite'
							),
							disabled: favorites.busy('track', track.id),
							onSelect: () => void toggleFavorite(track)
						}
					]
				: []),
			{ label: tr('shared.playlist'), onSelect: () => (playlistTrackIds = [track.id]) },
			...(access.admin && (!desktopMaintenance || desktopPointer)
				? [
						{ label: tr('shared.editMetadata'), onSelect: () => (editingTrack = track) },
						{ label: tr('shared.editLyrics'), onSelect: () => (lyricsTrack = track) },
						{ label: tr('shared.rescan'), onSelect: () => void rescan(track) },
						{
							label: tr('library.removeLibrary'),
							danger: true,
							onSelect: () => void removeTrack(track, false)
						},
						{
							label: tr('library.deleteDisk'),
							danger: true,
							onSelect: () => void removeTrack(track, true)
						}
					]
				: [])
		];
	}

	async function rescan(track: Track) {
		actionError = null;
		try {
			const updated = await rescanTrack(track.id);
			onChanged?.(updated);
		} catch (cause) {
			actionError = cause instanceof ApiError ? cause.message : tr('shared.rescanError');
		}
	}

	async function removeTrack(track: Track, deleteFiles: boolean) {
		if (!access.admin) return;
		const message = deleteFiles
			? tr('shared.deleteTrack', { title: track.title })
			: tr('shared.removeTrack', { title: track.title });
		const confirmed = await askConfirm({
			title: deleteFiles ? tr('library.deleteDisk') : tr('library.removeLibrary'),
			message,
			confirmLabel: deleteFiles ? tr('shared.delete') : tr('shared.remove'),
			danger: deleteFiles
		});
		if (!confirmed) return;
		actionError = null;
		try {
			await removeTrackFromLibrary(track.id, deleteFiles);
			onRemoved?.(track);
		} catch (cause) {
			actionError = cause instanceof Error ? cause.message : tr('library.removeError');
		}
	}
</script>

{#if favoriteError || favorites.failed}
	<p class="mb-2 text-sm text-danger" role="alert">
		{tr(favoriteError ? 'detail.favoriteError' : 'detail.favoriteLoadError')}
	</p>
{/if}
{#if actionError}
	<p class="mb-2 text-sm text-danger" role="alert">{actionError}</p>
{/if}
{#if table}
	<div class="songs">
		<div class="row head" aria-hidden="true">
			<span class="number">#</span>
			<span></span>
			<span>{tr('collection.columnTitle')}</span>
			<span class="artist">{tr('collection.columnArtist')}</span>
			<span class="album">{tr('collection.columnAlbum')}</span>
			<span class="year">{tr('library.year')}</span>
			<span class="quality">{tr('collection.columnQuality')}</span>
			<span>{tr('collection.columnDuration')}</span>
			<span></span>
		</div>
		<ul>
			{#each tracks as track, index (track.id)}
				{@const current = isCurrent(track)}
				{@const favorite = favorites.has('track', track.id)}
				<li class="row" class:row--current={current} class:row--selectable={selectable}>
					{#if selectable}
						<input
							type="checkbox"
							aria-label={tr('shared.selectTrack', { title: track.title })}
							checked={selectedIds?.includes(track.id) ?? false}
							onchange={() => onToggleSelect?.(track.id)}
						/>
					{:else}
						<span class="number">{index + 1}</span>
					{/if}
					<span class="art">
						{#if track.has_cover}
							<img src={trackCoverUrl(track.id, 100)} alt="" loading="lazy" />
						{:else}
							<span aria-hidden="true">{track.title.charAt(0)}</span>
						{/if}
					</span>
					<button
						type="button"
						class="title"
						onclick={() => player.play(tracks, index)}
						aria-label={tr('collection.playTrack', { title: track.title, artist: track.artist })}
					>
						<b dir="auto" title={track.title}>{track.title}</b>
						<small dir="auto">{track.artist}</small>
					</button>
					<span dir="auto" class="artist" title={track.artist}>{track.artist}</span>
					<span dir="auto" class="album" title={track.album}>{track.album}</span>
					<span class="year">{track.year}</span>
					<span class="quality" title={track.bitrate > 0 ? 'kbps' : undefined}>
						{quality(track)}
					</span>
					<span class="time">{formatDurationMs(track.duration_ms)}</span>
					<div class="actions">
						<button
							type="button"
							class="ui-icon-button only-pointer"
							aria-label={tr(current && player.playing ? 'home.pauseNamed' : 'home.playNamed', {
								name: track.title
							})}
							onclick={() => playRow(index)}
						>
							{#if current && player.playing}
								<Pause size={14} fill="currentColor" aria-hidden="true" />
							{:else}
								<Play size={14} fill="currentColor" aria-hidden="true" />
							{/if}
						</button>
						<button
							type="button"
							class="ui-icon-button only-pointer"
							class:favorite
							aria-pressed={favorite}
							disabled={!favorites.ready || favorites.busy('track', track.id)}
							aria-label={`${tr(favorite ? 'collection.removeFavorite' : 'library.favorite')}: ${track.title}`}
							onclick={() => void toggleFavorite(track)}
						>
							<Heart size={15} fill={favorite ? 'currentColor' : 'none'} aria-hidden="true" />
						</button>
						<ActionMenu
							label={tr('shared.actions', { title: track.title })}
							actions={actionsFor(track)}
						/>
					</div>
				</li>
			{/each}
		</ul>
	</div>
{:else}
	<ul class="divide-y divide-line/60">
		{#each tracks as track, index (track.id)}
			{@const current = isCurrent(track)}
			<li class={['track-row', current ? 'track-row--active' : '']}>
				<div class="flex items-center gap-1">
					{#if selectable}
						<input
							type="checkbox"
							class="ms-3 size-4 shrink-0 accent-[var(--accent)]"
							aria-label={tr('shared.selectTrack', { title: track.title })}
							checked={selectedIds?.includes(track.id) ?? false}
							onchange={() => onToggleSelect?.(track.id)}
						/>
					{/if}
					<button
						type="button"
						onclick={() => player.play(tracks, index)}
						aria-label={tr('collection.playTrack', { title: track.title, artist: track.artist })}
						class="group grid min-w-0 flex-1 grid-cols-[2.4rem_minmax(0,1fr)_auto] items-center gap-3 rounded-[1rem] px-3 py-3 text-start transition duration-200 hover:bg-surface-raised/55 sm:gap-4"
					>
						<span class="relative flex size-9 shrink-0 items-center justify-center">
							{#if current}
								<span class="grid size-9 place-items-center rounded-full bg-accent/10 text-accent">
									{#if player.playing}
										<span class="mini-eq" aria-hidden="true">
											<span></span><span></span><span></span>
										</span>
									{:else if player.buffering && player.playWhenReady}
										<LoaderCircle size={15} class="motion-safe:animate-spin" aria-hidden="true" />
									{:else}
										<Play size={13} fill="currentColor" aria-hidden="true" />
									{/if}
								</span>
							{:else}
								<span
									class="font-mono text-[11px] text-faint tabular-nums transition group-hover:opacity-0"
								>
									{String(index + 1).padStart(2, '0')}
								</span>
								<span
									class="absolute inset-0 grid place-items-center rounded-full border border-accent/30 bg-accent/10 text-accent opacity-0 transition duration-200 group-hover:opacity-100"
								>
									<Play size={13} fill="currentColor" />
								</span>
							{/if}
						</span>
						<span class="min-w-0">
							<span class="flex min-w-0 items-baseline gap-2">
								<span
									dir="auto"
									class="truncate font-display text-[16px] leading-snug font-semibold tracking-[-0.025em] text-ink transition-colors group-hover:text-accent"
								>
									{track.title}
								</span>
								{#if showAlbum}
									<span dir="auto" class="hidden truncate text-[11px] text-faint sm:inline">
										{track.album}
									</span>
								{/if}
							</span>
							<span dir="auto" class="mt-0.5 block truncate text-xs text-muted">
								{track.artist}
							</span>
						</span>
						<span class="font-mono text-[10px] text-faint tabular-nums">
							{formatDurationMs(track.duration_ms)}
						</span>
					</button>
					<div class="pe-1">
						<ActionMenu
							label={tr('shared.actions', { title: track.title })}
							actions={actionsFor(track)}
						/>
					</div>
				</div>
			</li>
		{/each}
	</ul>
{/if}

{#if editingTrack}
	<TrackEditDialog
		track={editingTrack}
		onClose={() => (editingTrack = null)}
		onSaved={(updated: Track) => onChanged?.(updated)}
	/>
{/if}

{#if playlistTrackIds}
	<PlaylistPickerDialog trackIds={playlistTrackIds} onClose={() => (playlistTrackIds = null)} />
{/if}

{#if lyricsTrack}
	<LyricsEditorDialog track={lyricsTrack} onClose={() => (lyricsTrack = null)} />
{/if}

<style>
	.songs {
		container-type: inline-size;
	}
	.row {
		display: grid;
		grid-template-columns:
			26px 36px minmax(0, 1.5fr) minmax(0, 1fr) minmax(0, 1.1fr)
			46px 76px 52px 100px;
		align-items: center;
		gap: 0 0.8rem;
		min-height: 2.94rem;
		padding: 0.3rem 0.5rem;
		border-top: 1px solid var(--line);
		color: var(--muted);
		font-size: 0.8125rem;
	}
	li.row:hover {
		background: var(--surface-raised);
	}
	li.row--current,
	li.row--current:hover {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.head {
		position: sticky;
		top: 0;
		z-index: 1;
		min-height: 2.25rem;
		border: 0;
		background: var(--surface);
		color: var(--faint);
		font-size: 0.75rem;
	}
	.row > span,
	.title > * {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.number,
	.year,
	.quality,
	.time {
		font-variant-numeric: tabular-nums;
	}
	.row > input {
		width: 1rem;
		height: 1rem;
		accent-color: var(--accent);
	}
	.art {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border-radius: 0.375rem;
		background: var(--surface-raised);
		font-weight: 700;
		text-transform: uppercase;
	}
	.art img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.title {
		min-width: 0;
		text-align: start;
	}
	.title > * {
		display: block;
	}
	.title b {
		color: var(--ink);
		font-weight: 600;
	}
	.row--current .title b {
		color: inherit;
	}
	.title small {
		display: none;
		font-size: 0.75rem;
	}
	.title:focus-visible {
		border-radius: 0.375rem;
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.actions {
		display: flex;
		justify-content: flex-end;
	}
	.favorite {
		color: var(--native-mint);
	}
	@media (hover: hover) and (pointer: fine) {
		.actions {
			opacity: 0;
		}
		.row:is(:hover, :focus-within) .actions {
			opacity: 1;
		}
	}
	@container (max-width: 960px) {
		.row {
			grid-template-columns: 26px 36px minmax(0, 1.5fr) minmax(0, 1fr) minmax(0, 1.1fr) 52px 100px;
		}
		.year,
		.quality {
			display: none;
		}
	}
	@container (max-width: 600px) {
		.row {
			grid-template-columns: 36px minmax(0, 1fr) auto 32px;
		}
		.row--selectable {
			grid-template-columns: 20px 36px minmax(0, 1fr) auto 32px;
		}
		.head,
		.number,
		.artist,
		.album,
		.only-pointer {
			display: none;
		}
		.title small {
			display: block;
		}
	}
</style>
