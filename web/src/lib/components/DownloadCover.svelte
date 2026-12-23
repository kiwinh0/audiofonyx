<script lang="ts">
	import { Music } from '@lucide/svelte';
	import { trackCoverUrl, type CoverSize } from '#lib/api/client.js';

	// The cover comes with the file, so there is none until a song has arrived.
	let { trackId, size }: { trackId: string | undefined; size: CoverSize } = $props();
	let failed = $state<string>();
</script>

<span class="cover">
	{#if trackId && failed !== trackId}
		<img
			src={trackCoverUrl(trackId, size)}
			alt=""
			loading="lazy"
			onerror={() => (failed = trackId)}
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
