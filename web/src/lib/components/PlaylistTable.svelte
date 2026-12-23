<script lang="ts">
	import { ChevronDown, ChevronUp, LoaderCircle, X } from '@lucide/svelte';
	import { trackCoverUrl, type PlaylistEntry } from '#lib/api/client.js';
	import { fitHeight } from '#lib/fit-height.js';
	import { formatDurationMs } from '#lib/format.js';
	import { tr } from '#lib/i18n.svelte.js';
	import { player } from '#lib/player.svelte.js';

	let {
		entries,
		removingEntry,
		reordering,
		onPlay,
		onMove,
		onRemove
	}: {
		entries: PlaylistEntry[];
		removingEntry: number | null;
		reordering: boolean;
		onPlay: (index: number) => void;
		onMove: (index: number, delta: -1 | 1) => void;
		onRemove: (entryId: number) => void;
	} = $props();

	let filter = $state('');
	// Each row keeps its place in the whole list, which playing and moving need.
	const rows = $derived.by(() => {
		const wanted = filter.trim().toLocaleLowerCase();
		return entries
			.map((entry, index) => ({ entry, index }))
			.filter(({ entry }) =>
				`${entry.track.title}\n${entry.track.artist}\n${entry.track.album}`
					.toLocaleLowerCase()
					.includes(wanted)
			);
	});

	function quality(codec: string, bitrate: number): string {
		const name = codec.toUpperCase();
		return bitrate > 0 ? `${name} · ${Math.round(bitrate / 1000)} kbps` : name;
	}
</script>

<input
	class="filter"
	type="search"
	bind:value={filter}
	placeholder={tr('collection.filter')}
	aria-label={tr('collection.filter')}
/>
<div class="songs" {@attach fitHeight}>
	<div class="row head" aria-hidden="true">
		<span>#</span>
		<span></span>
		<span>{tr('collection.columnTitle')}</span>
		<span class="artist">{tr('collection.columnArtist')}</span>
		<span class="album">{tr('collection.columnAlbum')}</span>
		<span class="year">{tr('library.year')}</span>
		<span class="genre">{tr('library.genre')}</span>
		<span class="quality">{tr('collection.columnQuality')}</span>
		<span class="time">{tr('collection.columnDuration')}</span>
		<span></span>
	</div>
	<ul>
		{#each rows as { entry, index } (entry.entry_id)}
			{@const track = entry.track}
			<li class="row" class:row--current={player.current?.id === track.id}>
				<span class="number">{index + 1}</span>
				<span class="art">
					{#if track.has_cover}
						<img src={trackCoverUrl(track.id, 100)} alt="" width="34" height="34" loading="lazy" />
					{:else}
						<span aria-hidden="true">{track.title.charAt(0)}</span>
					{/if}
				</span>
				<button
					type="button"
					class="title"
					onclick={() => onPlay(index)}
					aria-label={tr('collection.playTrack', { title: track.title, artist: track.artist })}
				>
					<span dir="auto" title={track.title}>{track.title}</span>
					<span dir="auto" class="under">{track.artist}</span>
				</button>
				<span dir="auto" class="artist" title={track.artist}>{track.artist}</span>
				<span dir="auto" class="album" title={track.album}>{track.album}</span>
				<span class="year">{track.year}</span>
				<span dir="auto" class="genre" title={track.genre}>{track.genre}</span>
				<span class="quality">{quality(track.codec, track.bitrate)}</span>
				<span class="time">{formatDurationMs(track.duration_ms)}</span>
				<span class="actions">
					<button
						type="button"
						disabled={index === 0 || reordering}
						onclick={() => onMove(index, -1)}
						aria-label={tr('collection.up', { title: track.title })}
					>
						<ChevronUp size={14} aria-hidden="true" />
					</button>
					<button
						type="button"
						disabled={index === entries.length - 1 || reordering}
						onclick={() => onMove(index, 1)}
						aria-label={tr('collection.down', { title: track.title })}
					>
						<ChevronDown size={14} aria-hidden="true" />
					</button>
					<button
						type="button"
						class="remove"
						disabled={removingEntry === entry.entry_id || reordering}
						onclick={() => onRemove(entry.entry_id)}
						aria-label={tr('collection.remove', { title: track.title })}
					>
						{#if removingEntry === entry.entry_id}
							<LoaderCircle class="animate-spin" size={14} aria-hidden="true" />
						{:else}
							<X size={14} aria-hidden="true" />
						{/if}
					</button>
				</span>
			</li>
		{:else}
			<li class="nothing">{tr('collection.filterEmpty')}</li>
		{/each}
	</ul>
</div>

<style>
	.filter {
		width: 100%;
		height: 36px;
		margin-bottom: 0.5rem;
		padding: 0 0.75rem;
		border: 1px solid color-mix(in srgb, var(--native-outline) 58%, transparent);
		border-radius: 0.65rem;
		background: var(--surface);
		color: var(--ink);
		font-size: 0.8rem;
	}
	.songs {
		overflow: auto;
		container-type: inline-size;
		border: 1px solid color-mix(in srgb, var(--native-outline) 58%, transparent);
		border-radius: 0.78rem;
		background: var(--surface);
		overscroll-behavior: contain;
	}
	.row {
		display: grid;
		grid-template-columns:
			28px 34px minmax(0, 1.5fr) minmax(0, 1.1fr) minmax(0, 1.1fr)
			44px 90px 116px 60px 90px;
		align-items: center;
		gap: 0.65rem;
		padding: 0.3rem 0.65rem;
		color: var(--muted);
		font-size: 0.75rem;
	}
	li.row {
		border-top: 1px solid color-mix(in srgb, var(--native-outline) 30%, transparent);
	}
	li.row:hover,
	li.row--current {
		background: var(--native-mint-low);
	}
	.head {
		position: sticky;
		top: 0;
		z-index: 2;
		background: var(--surface);
		font-size: 0.68rem;
		font-weight: 700;
	}
	.row > span {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.number,
	.year,
	.time {
		font-variant-numeric: tabular-nums;
	}
	.art {
		display: grid;
		place-items: center;
		width: 34px;
		height: 34px;
		border-radius: 0.4rem;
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
	.title span {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.title > span:first-child {
		color: var(--ink);
		font-size: 0.82rem;
		font-weight: 625;
	}
	.row--current .title > span:first-child {
		color: var(--native-mint);
	}
	.under {
		display: none !important;
	}
	.actions {
		display: flex;
		justify-content: flex-end;
	}
	.actions button {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: 999px;
	}
	.actions button:hover:enabled {
		background: var(--surface-raised);
		color: var(--native-mint);
	}
	.actions button.remove:hover:enabled {
		color: var(--danger);
	}
	.actions button:disabled {
		opacity: 0.25;
	}
	.nothing {
		padding: 1rem;
		color: var(--muted);
		font-size: 0.8rem;
	}
	button:focus-visible,
	.filter:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	@container (max-width: 1000px) {
		.row {
			grid-template-columns:
				28px 34px minmax(0, 1.5fr) minmax(0, 1fr) minmax(0, 1fr)
				44px 60px 90px;
		}
		.genre,
		.quality {
			display: none;
		}
	}
	@container (max-width: 640px) {
		.row {
			grid-template-columns: 34px minmax(0, 1fr) auto;
		}
		.head,
		.number,
		.row > .artist,
		.row > .album,
		.row > .year,
		.row > .time {
			display: none;
		}
		.under {
			display: block !important;
		}
	}
</style>
