<script lang="ts">
	import { Music } from '@lucide/svelte';
	import { trackCoverUrl, type CoverSize, type Wanted } from '#lib/api/client.js';

	// The cover of the file, and until it arrives the one of the catalogue.
	let { items, size }: { items: Wanted[]; size: CoverSize } = $props();
	let sources = $derived.by(() => {
		const trackId = items.find(({ state, track_id }) => state === 'ready' && track_id)?.track_id;
		const remote = items.find(({ cover_url }) => cover_url)?.cover_url;
		return [trackId && trackCoverUrl(trackId, size), remote].filter((source) => !!source);
	});
	let failed = $state.raw<(string | undefined)[]>([]);
	let source = $derived(sources.find((candidate) => !failed.includes(candidate)));
</script>

<span class="cover">
	{#if source}
		<img
			src={source}
			alt=""
			loading="lazy"
			referrerpolicy="no-referrer"
			onerror={() => (failed = [...failed, source])}
		/>
	{:else}
		<Music aria-hidden="true" />
	{/if}
</span>

<style>
	.cover {
		display: grid;
		place-items: center;
		flex: none;
		width: var(--cover-size, 36px);
		aspect-ratio: 1;
		overflow: hidden;
		border-radius: var(--cover-radius, 5px);
		background: color-mix(in srgb, var(--native-outline) 40%, var(--surface));
		color: var(--muted);
	}
	.cover > :global(svg) {
		width: 42%;
		height: 42%;
	}
	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
</style>
