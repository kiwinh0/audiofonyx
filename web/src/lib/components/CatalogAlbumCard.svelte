<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { resolve } from '$app/paths';
	import { CircleCheck } from '@lucide/svelte';
	import type { CatalogAlbum } from '#lib/api/client.js';

	let {
		album,
		showArtist = true,
		inLibrary = false,
		discoveryCover = false
	}: {
		album: CatalogAlbum;
		showArtist?: boolean;
		inLibrary?: boolean;
		discoveryCover?: boolean;
	} = $props();

	let failed = $state(false);

	function initial(value: string): string {
		return value.trim().charAt(0).toLocaleUpperCase() || '?';
	}
</script>

<a href={resolve('/catalog/albums/[id]', { id: String(album.id) })} class="catalog-card group p-3">
	<div class="catalog-card__media">
		{#if album.cover_medium && !failed}
			<img
				src={album.cover_medium}
				alt=""
				loading="lazy"
				onerror={() => (failed = true)}
				class="size-full object-cover"
			/>
		{:else}
			<div class="grid size-full place-items-center bg-accent/10">
				<span class="font-display text-6xl font-semibold text-accent/50">
					{initial(album.title)}
				</span>
			</div>
		{/if}
		{#if discoveryCover && inLibrary}
			<span
				class="absolute start-2 top-2 inline-flex max-w-[calc(100%-1rem)] items-center gap-1 rounded-md bg-surface/95 px-1.5 py-0.5 text-[10px] font-medium text-ink shadow-sm"
			>
				<CircleCheck size={12} class="shrink-0 text-accent" aria-hidden="true" />
				{tr('discover.inLibrary')}
			</span>
		{/if}
		{#if album.year && !discoveryCover}
			<span
				class="absolute end-2.5 bottom-2.5 rounded-full bg-surface/85 px-2 py-0.5 font-mono text-[10px] text-muted backdrop-blur-sm"
			>
				{album.year}
			</span>
		{/if}
	</div>
	<div class="mt-3 px-0.5">
		<p
			dir="auto"
			class="truncate text-sm font-semibold tracking-[-0.01em] text-ink transition-colors group-hover:text-accent"
		>
			{album.title}
		</p>
		{#if showArtist}
			<p dir="auto" class="mt-1 truncate text-xs text-muted">{album.artist}</p>
		{/if}
		{#if discoveryCover && (album.track_count > 0 || album.year)}
			<p class="mt-1 truncate text-[11px] text-muted">
				{[
					album.track_count > 0
						? pluralMessage(album.track_count, 'shared.songOne', 'shared.songMany')
						: '',
					album.year
				]
					.filter(Boolean)
					.join(' · ')}
			</p>
		{/if}
		{#if inLibrary && !discoveryCover}
			<span
				class="mt-2 inline-flex items-center gap-1 rounded-full bg-success/10 px-2 py-0.5 text-[10px] font-medium text-success"
			>
				{tr('discover.inLibrary')}
			</span>
		{/if}
	</div>
</a>
