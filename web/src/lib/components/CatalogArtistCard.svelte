<script lang="ts">
	import { resolve } from '$app/paths';
	import { ArrowUpRight } from '@lucide/svelte';
	import type { CatalogArtist } from '#lib/api/client.js';

	let { artist, inLibrary = false }: { artist: CatalogArtist; inLibrary?: boolean } = $props();

	function initial(value: string): string {
		return value.trim().charAt(0).toLocaleUpperCase() || '?';
	}
</script>

<a
	href={resolve('/catalog/artists/[id]', { id: String(artist.id) })}
	class="group flex items-center gap-3.5 rounded-2xl border border-line bg-surface p-3 transition hover:border-line-strong hover:bg-surface-raised/40"
>
	<span class="size-14 shrink-0 overflow-hidden rounded-full border border-line bg-surface-raised">
		{#if artist.picture_medium}
			<img
				src={artist.picture_medium}
				alt=""
				loading="lazy"
				class="size-full object-cover transition duration-300 group-hover:scale-105"
			/>
		{:else}
			<span
				class="grid size-full place-items-center font-display text-xl font-semibold text-accent"
			>
				{initial(artist.name)}
			</span>
		{/if}
	</span>
	<span class="min-w-0 flex-1">
		<span
			class="block truncate text-sm font-semibold tracking-[-0.01em] text-ink transition-colors group-hover:text-accent"
		>
			{artist.name}
		</span>
		<span class="mt-1 block text-xs text-muted">
			{artist.album_count}
			{artist.album_count === 1 ? 'lanzamiento' : 'lanzamientos'}
		</span>
		{#if inLibrary}
			<span
				class="mt-1.5 inline-flex items-center gap-1 rounded-full bg-success/10 px-2 py-0.5 text-[10px] font-medium text-success"
			>
				En biblioteca
			</span>
		{/if}
	</span>
	<ArrowUpRight size={15} class="shrink-0 text-faint transition group-hover:text-accent" />
</a>
