<script lang="ts">
	import { resolve } from '$app/paths';
	import type { CatalogAlbum } from '#lib/api/client.js';

	let {
		album,
		showArtist = true,
		inLibrary = false
	}: { album: CatalogAlbum; showArtist?: boolean; inLibrary?: boolean } = $props();

	function initial(value: string): string {
		return value.trim().charAt(0).toLocaleUpperCase() || '?';
	}
</script>

<a href={resolve('/catalog/albums/[id]', { id: String(album.id) })} class="catalog-card group p-3">
	<div class="catalog-card__media">
		{#if album.cover_medium}
			<img src={album.cover_medium} alt="" loading="lazy" class="size-full object-cover" />
		{:else}
			<div class="grid size-full place-items-center bg-accent/10">
				<span class="font-display text-6xl font-semibold text-accent/50">
					{initial(album.title)}
				</span>
			</div>
		{/if}
		{#if album.year}
			<span
				class="absolute right-2.5 bottom-2.5 rounded-full bg-surface/85 px-2 py-0.5 font-mono text-[10px] text-muted backdrop-blur-sm"
			>
				{album.year}
			</span>
		{/if}
	</div>
	<div class="mt-3 px-0.5">
		<p
			class="truncate text-sm font-semibold tracking-[-0.01em] text-ink transition-colors group-hover:text-accent"
		>
			{album.title}
		</p>
		{#if showArtist}
			<p class="mt-1 truncate text-xs text-muted">{album.artist}</p>
		{/if}
		{#if inLibrary}
			<span
				class="mt-2 inline-flex items-center gap-1 rounded-full bg-success/10 px-2 py-0.5 text-[10px] font-medium text-success"
			>
				En biblioteca
			</span>
		{/if}
	</div>
</a>
