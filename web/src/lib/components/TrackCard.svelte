<script lang="ts">
	import { Disc3, Play } from '@lucide/svelte';
	import { resolve } from '$app/paths';
	import { trackCoverUrl, type Track } from '#lib/api/client.js';
	import { tr } from '#lib/i18n.svelte.js';

	/** A song as a card: its cover plays it and its name opens the album. */
	let { track, onplay }: { track: Track; onplay: () => void } = $props();
	let failed = $state(false);
</script>

<article>
	<button
		type="button"
		aria-label={tr('collection.playTrack', { title: track.title, artist: track.artist })}
		onclick={onplay}
	>
		{#if track.has_cover && !failed}
			<img
				src={trackCoverUrl(track.id, 400)}
				alt=""
				loading="lazy"
				onerror={() => (failed = true)}
			/>
		{:else}
			<Disc3 size={44} strokeWidth={1.3} aria-hidden="true" />
		{/if}
		<span class="play"><Play size={15} fill="currentColor" aria-hidden="true" /></span>
	</button>
	<a href={resolve('/library/albums/[id]', { id: track.album_id })} class="ui-text">
		<b dir="auto" title={track.title}>{track.title}</b>
		<small dir="auto" title={track.artist}>{track.artist}</small>
	</a>
</article>

<style>
	article {
		min-width: 0;
		padding: 0.625rem;
		border: 1px solid var(--line);
		border-radius: 0.8125rem;
		background: var(--surface);
		font-size: 0.845rem;
		transition: background-color 140ms ease;
	}
	article:hover {
		border-color: var(--line-strong);
		background: var(--surface-raised);
	}
	button {
		position: relative;
		display: grid;
		place-items: center;
		width: 100%;
		aspect-ratio: 1;
		margin-bottom: 0.56rem;
		overflow: hidden;
		border-radius: 0.5625rem;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	a {
		display: block;
	}
	:is(a, button):focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.play {
		position: absolute;
		inset-block-end: 0.4rem;
		inset-inline-end: 0.4rem;
		display: grid;
		place-items: center;
		width: 2.125rem;
		height: 2.125rem;
		border-radius: 0.5625rem;
		background: var(--accent);
		color: var(--accent-ink);
	}
	@media (hover: hover) and (pointer: fine) {
		.play {
			opacity: 0;
			transition: opacity 140ms ease;
		}
		article:is(:hover, :focus-within) .play {
			opacity: 1;
		}
	}
</style>
