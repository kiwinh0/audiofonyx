<script lang="ts">
	import type { Wanted } from '#lib/api/client.js';
	import { albumSegments } from '#lib/download-albums.js';

	// The same figures are written next to it, so it is hidden from screen readers.
	let { items }: { items: Wanted[] } = $props();
	let segments = $derived(albumSegments(items));
</script>

<span class="line" aria-hidden="true">
	{#each segments as segment (segment.key)}
		<i data-tone={segment.tone} style:flex-grow={segment.songs} style:--filled="{segment.filled}%"
		></i>
	{/each}
</span>

<style>
	.line {
		display: flex;
		gap: var(--line-gap, 3px);
		min-width: 0;
	}
	i {
		flex: 1 1 0;
		min-width: 0;
		height: var(--line-height, 4px);
		background: var(--native-outline);
	}
	i[data-tone='ready'] {
		background: var(--native-mint);
	}
	i[data-tone='missing'] {
		background: var(--danger);
	}
	i[data-tone='running'] {
		background: linear-gradient(
			90deg,
			var(--native-mint) var(--filled),
			color-mix(in srgb, var(--native-mint) 38%, var(--native-outline)) var(--filled)
		);
	}
	:global([dir='rtl']) i[data-tone='running'] {
		background: linear-gradient(
			270deg,
			var(--native-mint) var(--filled),
			color-mix(in srgb, var(--native-mint) 38%, var(--native-outline)) var(--filled)
		);
	}
</style>
