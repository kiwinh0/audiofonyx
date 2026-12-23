<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { Play, Plus } from '@lucide/svelte';
	import PlaylistCover from '#lib/components/PlaylistCover.svelte';
	import type { Playlist } from '#lib/api/client.js';
	import { formatDurationMs } from '#lib/format.js';
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';

	let {
		playlists,
		selectedId,
		onSelect,
		onPlay,
		onCreate
	}: {
		playlists: Playlist[];
		selectedId: string | null;
		onSelect: (id: string) => void;
		onPlay: (id: string) => void;
		onCreate: () => void;
	} = $props();

	// Small or low windows get one row of short cards, so the songs keep the room.
	const compact = new MediaQuery('(max-width: 1100px), (max-height: 900px)');
	const phone = new MediaQuery('(max-width: 700px)');
	let width = $state(0);
	let every = $state(false);

	// 150px cards and 8px gaps, as in the grid below. Phones show two rows.
	const room = $derived(
		Math.max(1, Math.floor((width + 8) / 158)) * (phone.current && width < 466 ? 2 : 1)
	);
	const visible = $derived.by(() => {
		if (!compact.current || every || playlists.length <= room) return playlists;
		const first = playlists.slice(0, room);
		const chosen = playlists.find((playlist) => playlist.id === selectedId);
		// The open list stays in sight even when it would be among the hidden ones.
		if (chosen && !first.includes(chosen)) first[first.length - 1] = chosen;
		return first;
	});
</script>

<div class="shelf" class:shelf--compact={compact.current} bind:clientWidth={width}>
	{#each visible as playlist (playlist.id)}
		<div class="shelf-card" class:shelf-card--open={playlist.id === selectedId}>
			<button
				type="button"
				class="shelf-open"
				aria-pressed={playlist.id === selectedId}
				onclick={() => onSelect(playlist.id)}
			>
				<span class="shelf-art">
					<PlaylistCover trackIds={playlist.cover_track_ids ?? []} />
				</span>
				<span class="shelf-copy">
					<span dir="auto" class="shelf-name" title={playlist.name}>{playlist.name}</span>
					<span class="shelf-meta">
						{pluralMessage(
							playlist.track_count,
							'library.trackCountOne',
							'library.trackCountMany'
						)}{playlist.track_count > 0 ? ' · ' + formatDurationMs(playlist.duration_ms) : ''}
					</span>
				</span>
			</button>
			{#if playlist.track_count > 0 && !compact.current}
				<button
					type="button"
					class="shelf-play"
					aria-label={`${tr('collection.play')}: ${playlist.name}`}
					onclick={() => onPlay(playlist.id)}
				>
					<Play size={15} fill="currentColor" aria-hidden="true" />
				</button>
			{/if}
		</div>
	{/each}
	{#if !compact.current}
		<button type="button" class="shelf-new" onclick={onCreate}>
			<Plus size={22} aria-hidden="true" />
			{tr('collection.newList')}
		</button>
	{/if}
</div>
{#if compact.current && playlists.length > room}
	<button type="button" class="shelf-all" aria-expanded={every} onclick={() => (every = !every)}>
		{every ? tr('discover.showLess') : tr('collection.showAllLists', { count: playlists.length })}
	</button>
{/if}

<style>
	.shelf {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
		gap: 8px;
	}
	.shelf-card {
		position: relative;
		min-width: 0;
		border: 1px solid color-mix(in srgb, var(--native-outline) 58%, transparent);
		border-radius: 0.78rem;
		background: var(--surface);
	}
	.shelf-card:hover {
		background: var(--surface-raised);
	}
	.shelf-card--open,
	.shelf-card--open:hover {
		border-color: var(--native-mint);
		background: var(--native-mint-low);
	}
	.shelf-open {
		display: grid;
		gap: 0.45rem;
		width: 100%;
		padding: 0.55rem;
		text-align: start;
	}
	.shelf-copy {
		display: block;
		min-width: 0;
	}
	.shelf-name,
	.shelf-meta {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.shelf-name {
		color: var(--ink);
		font-size: 0.82rem;
		font-weight: 650;
	}
	.shelf-meta {
		color: var(--muted);
		font-size: 0.7rem;
	}
	.shelf-card--open .shelf-name {
		color: var(--native-on-mint);
	}
	.shelf-play {
		position: absolute;
		inset-inline-end: 0.9rem;
		bottom: 3.3rem;
		display: grid;
		place-items: center;
		width: 34px;
		height: 34px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink);
		opacity: 0;
	}
	.shelf-card:hover .shelf-play,
	.shelf-play:focus-visible {
		opacity: 1;
	}
	@media (hover: none) {
		.shelf-play {
			opacity: 1;
		}
	}
	.shelf-new {
		display: grid;
		place-content: center;
		justify-items: center;
		gap: 0.4rem;
		min-width: 0;
		border: 1px dashed color-mix(in srgb, var(--native-outline) 75%, transparent);
		border-radius: 0.78rem;
		color: var(--native-mint);
		font-size: 0.78rem;
		font-weight: 625;
	}
	.shelf--compact .shelf-open {
		grid-template-columns: 40px minmax(0, 1fr);
		align-items: center;
		gap: 0.55rem;
		padding: 0.42rem;
	}
	.shelf-all {
		margin-top: 0.5rem;
		color: var(--native-mint);
		font-size: 0.76rem;
		font-weight: 600;
	}
	button:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
</style>
