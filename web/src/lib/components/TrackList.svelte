<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { goto } from '$app/navigation';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import { LoaderCircle, Play } from '@lucide/svelte';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import PlaylistPickerDialog from '#lib/components/PlaylistPickerDialog.svelte';
	import LyricsEditorDialog from '#lib/components/LyricsEditorDialog.svelte';
	import TrackEditDialog from '#lib/components/TrackEditDialog.svelte';
	import { ApiError, removeTrackFromLibrary, rescanTrack, type Track } from '#lib/api/client.js';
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
		desktopMaintenance = false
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
						<span dir="auto" class="mt-0.5 block truncate text-xs text-muted">{track.artist}</span>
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
