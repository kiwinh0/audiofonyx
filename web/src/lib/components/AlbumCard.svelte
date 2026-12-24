<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { Disc3, ListPlus, Play } from '@lucide/svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import {
		ApiError,
		albumCoverUrl,
		getAlbum,
		removeAlbumFromLibrary,
		type Album,
		type Track
	} from '#lib/api/client.js';
	import { player } from '#lib/player.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();

	let {
		album,
		showYear = false,
		onRemoved
	}: { album: Album; showYear?: boolean; onRemoved: () => void } = $props();
	let coverFailed = $state(false);
	let actionError = $state<string | null>(null);

	async function withTracks(use: (tracks: Track[]) => void) {
		actionError = null;
		try {
			use((await getAlbum(album.id)).tracks);
		} catch (cause) {
			actionError = cause instanceof ApiError ? cause.message : tr('detail.albumLoadError');
		}
	}

	const play = () => withTracks((tracks) => player.play(tracks, 0));
	const addAlbumToQueue = () => withTracks((tracks) => player.addToQueue(tracks));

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

<article class="card">
	<a
		href={resolve('/library/albums/[id]', { id: album.id })}
		class="open"
		aria-label={tr('shared.albumDetails', { title: album.title, artist: album.artist })}
	>
		<span class="cover">
			{#if !coverFailed}
				<img
					src={albumCoverUrl(album.id, 400)}
					alt=""
					loading="lazy"
					onerror={() => (coverFailed = true)}
				/>
			{:else}
				<Disc3 size={44} strokeWidth={1.3} aria-hidden="true" />
			{/if}
		</span>
		<span dir="auto" class="title" title={album.title}>{album.title}</span>
		<span dir="auto" class="meta">
			{[
				album.is_compilation ? tr('library.compilationLabel') : album.artist,
				showYear ? album.year : ''
			]
				.filter(Boolean)
				.join(' · ')}
		</span>
	</a>
	<div class="over">
		<button
			type="button"
			class="play"
			aria-label={`${tr('player.play')}: ${album.title}`}
			onclick={() => void play()}
		>
			<Play size={15} fill="currentColor" aria-hidden="true" />
		</button>
	</div>
	<div class="menu">
		<ActionMenu label={tr('shared.actions', { title: album.title })} actions={actionsFor()} />
	</div>
	<button
		type="button"
		class="queue"
		aria-label={tr('player.queueAlbum', { title: album.title })}
		onclick={() => void addAlbumToQueue()}
	>
		<ListPlus size={19} aria-hidden="true" />
	</button>
	{#if actionError}
		<p class="mt-2 text-xs text-danger" role="alert">{actionError}</p>
	{/if}
</article>

<style>
	.card {
		position: relative;
		min-width: 0;
		padding: 0.625rem;
		border: 1px solid var(--line);
		border-radius: 0.8125rem;
		background: var(--surface);
		transition:
			background-color 140ms ease,
			border-color 140ms ease;
	}
	.card:hover {
		border-color: var(--line-strong);
		background: var(--surface-raised);
	}
	.open {
		display: block;
	}
	.open:focus-visible {
		border-radius: 0.55rem;
		outline: 2px solid var(--native-mint);
		outline-offset: 3px;
	}
	.cover {
		display: grid;
		place-items: center;
		aspect-ratio: 1;
		margin-bottom: 0.56rem;
		overflow: hidden;
		border-radius: 0.5625rem;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.cover img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.title,
	.meta {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.title {
		color: var(--ink);
		font-size: 0.845rem;
		font-weight: 600;
	}
	.meta {
		margin-top: 1px;
		color: var(--muted);
		font-size: 0.75rem;
	}
	/* The same square as the cover, so the button keeps to its corner at any width. */
	.over {
		position: absolute;
		inset: 0.625rem 0.625rem auto;
		aspect-ratio: 1;
		pointer-events: none;
	}
	.play {
		position: absolute;
		inset-inline-end: 0.4rem;
		bottom: 0.4rem;
		display: grid;
		place-items: center;
		width: 2.125rem;
		height: 2.125rem;
		border-radius: 0.5625rem;
		background: var(--accent);
		color: var(--accent-ink);
		pointer-events: auto;
	}
	.menu,
	.queue {
		position: absolute;
		inset-block-start: 1rem;
		inset-inline-end: 1rem;
		border-radius: 0.5625rem;
		background: color-mix(in srgb, var(--surface) 92%, transparent);
	}
	.menu {
		display: none;
	}
	.queue {
		display: grid;
		place-items: center;
		width: 2.125rem;
		height: 2.125rem;
		color: var(--ink);
	}
	.play:focus-visible,
	.queue:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	/* With a pointer the buttons wait until the card is pointed at or focused. */
	@media (hover: hover) and (pointer: fine) {
		.queue {
			display: none;
		}
		.menu {
			display: block;
		}
		.menu,
		.play {
			opacity: 0;
			transition: opacity 140ms ease;
		}
		.card:is(:hover, :focus-within) :is(.menu, .play) {
			opacity: 1;
		}
	}
</style>
