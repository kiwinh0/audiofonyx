<script lang="ts">
	import { ListMusic } from '@lucide/svelte';
	import { trackCoverUrl } from '#lib/api/client.js';

	/** Up to four covers of a playlist: a mosaic, a single picture or an icon. */
	let { trackIds }: { trackIds: string[] } = $props();
	const shown = $derived(trackIds.length >= 4 ? trackIds.slice(0, 4) : trackIds.slice(0, 1));
</script>

<span class="playlist-cover" class:playlist-cover--mosaic={shown.length === 4} aria-hidden="true">
	{#each shown as id (id)}
		<img src={trackCoverUrl(id, 200)} alt="" width="200" height="200" loading="lazy" />
	{:else}
		<ListMusic size={22} />
	{/each}
</span>

<style>
	.playlist-cover {
		display: grid;
		place-items: center;
		width: 100%;
		aspect-ratio: 1;
		overflow: hidden;
		border-radius: 0.6rem;
		background: var(--surface-raised);
		color: var(--muted);
	}
	.playlist-cover--mosaic {
		grid-template-columns: 1fr 1fr;
		gap: 2px;
	}
	img {
		width: 100%;
		height: 100%;
		min-width: 0;
		object-fit: cover;
	}
</style>
