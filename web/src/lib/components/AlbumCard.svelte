<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { Disc3, ListPlus, Play } from '@lucide/svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import {
		ApiError,
		albumCoverUrl,
		getAlbum,
		removeAlbumFromLibrary,
		type Album
	} from '#lib/api/client.js';
	import { player } from '#lib/player.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();

	let { album, onRemoved }: { album: Album; onRemoved: () => void } = $props();
	let coverFailed = $state(false);
	let actionError = $state<string | null>(null);

	async function addAlbumToQueue() {
		actionError = null;
		try {
			const detail = await getAlbum(album.id);
			player.addToQueue(detail.tracks);
		} catch (cause) {
			actionError = cause instanceof ApiError ? cause.message : tr('detail.albumLoadError');
		}
	}

	async function removeAlbum(deleteFiles: boolean) {
		const message = deleteFiles
			? tr('shared.deleteAlbum', { title: album.title })
			: tr('shared.removeAlbum', { title: album.title });
		const confirmed = await askConfirm({
			title: deleteFiles ? tr('library.deleteDisk') : tr('library.removeLibrary'),
			message,
			confirmLabel: deleteFiles ? tr('shared.delete') : tr('shared.remove'),
			danger: deleteFiles
		});
		if (!confirmed) return;
		actionError = null;
		try {
			await removeAlbumFromLibrary(album.id, deleteFiles);
			onRemoved();
		} catch (cause) {
			actionError = cause instanceof Error ? cause.message : tr('library.removeError');
		}
	}

	function actionsFor() {
		return [
			{ label: tr('library.addQueue'), onSelect: () => void addAlbumToQueue() },
			...(access.admin
				? [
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
					]
				: [])
		];
	}
</script>

<article class="album-card group p-3">
	<a
		href={resolve('/library/albums/[id]', { id: album.id })}
		class="block"
		aria-label={tr('shared.albumDetails', { title: album.title, artist: album.artist })}
	>
		<div class="album-card__cover">
			{#if !coverFailed}
				<img
					src={albumCoverUrl(album.id, 400)}
					alt=""
					loading="lazy"
					class="size-full object-cover"
					onerror={() => (coverFailed = true)}
				/>
			{:else}
				<div class="grid size-full place-items-center text-accent/60">
					<Disc3 size={44} strokeWidth={1.3} />
				</div>
			{/if}
			<span class="album-card__play" aria-hidden="true">
				<Play size={14} fill="currentColor" />
			</span>
			{#if album.is_compilation}
				<span
					class="absolute start-2.5 top-2.5 rounded-full bg-surface/85 px-2.5 py-1 text-[10px] font-medium text-ink backdrop-blur-sm"
				>
					{tr('library.compilationLabel')}
				</span>
			{/if}
		</div>

		<div class="mt-3 px-0.5">
			<p dir="auto" class="album-card__title truncate">{album.title}</p>
			<p dir="auto" class="mt-1 truncate text-xs text-muted">{album.artist}</p>
			<p class="mt-1.5 truncate font-mono text-[10px] tracking-[0.04em] text-faint">
				{[
					album.year,
					pluralMessage(album.track_count, 'library.trackCountOne', 'library.trackCountMany')
				]
					.filter(Boolean)
					.join(' · ')}
			</p>
		</div>
	</a>
	{#if actionError}
		<p class="mt-2 px-0.5 text-xs text-danger" role="alert">{actionError}</p>
	{/if}
	<div
		class="desktop-album-actions absolute end-4 top-4 z-10 rounded-full bg-surface/95 backdrop-blur-sm"
	>
		<ActionMenu label={tr('shared.actions', { title: album.title })} actions={actionsFor()} />
	</div>
	<button
		type="button"
		class="touch-queue absolute end-4 top-4 z-10 size-11 place-items-center rounded-full border border-line bg-surface text-ink"
		aria-label={tr('player.queueAlbum', { title: album.title })}
		onclick={() => void addAlbumToQueue()}
	>
		<ListPlus size={19} aria-hidden="true" />
	</button>
</article>

<style>
	.touch-queue {
		display: grid;
	}
	@media (hover: hover) and (pointer: fine) {
		.touch-queue {
			display: none;
		}
		.desktop-album-actions {
			opacity: 0;
			transition: opacity 140ms ease;
		}
		article:hover .desktop-album-actions,
		article:focus-within .desktop-album-actions {
			opacity: 1;
		}
	}
</style>
