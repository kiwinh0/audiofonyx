<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { resolve } from '$app/paths';
	import { ArrowUpRight, CircleCheck } from '@lucide/svelte';
	import type { CatalogArtist } from '#lib/api/client.js';

	let {
		artist,
		inLibrary = false,
		discoveryTile = false,
		href
	}: {
		artist: Pick<CatalogArtist, 'name' | 'picture_medium'> & {
			id: string | number;
			album_count?: number;
		};
		inLibrary?: boolean;
		discoveryTile?: boolean;
		/** Where it leads when it is not to its page in the catalog. */
		href?: string;
	} = $props();
	const target = $derived(href ?? resolve('/catalog/artists/[id]', { id: String(artist.id) }));
	let portraitFailed = $state(false);

	function initial(value: string): string {
		return value.trim().charAt(0).toLocaleUpperCase() || '?';
	}
</script>

{#if discoveryTile}
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved above -->
	<a href={target} class="artist-tile" aria-label={tr('library.openArtist', { name: artist.name })}>
		<span class="artist-portrait">
			{#if artist.picture_medium && !portraitFailed}
				<img
					src={artist.picture_medium}
					alt=""
					loading="lazy"
					onerror={() => (portraitFailed = true)}
				/>
			{:else}
				<span class="artist-initial" aria-hidden="true">{initial(artist.name)}</span>
			{/if}
		</span>
		<span dir="auto" class="artist-tile-name" title={artist.name}>{artist.name}</span>
		{#if inLibrary}<span class="artist-tile-owned">
				<CircleCheck size={11} aria-hidden="true" />
				{tr('discover.inLibrary')}
			</span>{/if}
	</a>
{:else}
	<a
		href={resolve('/catalog/artists/[id]', { id: String(artist.id) })}
		class="group flex items-center gap-3.5 rounded-2xl border border-line bg-surface p-3 transition hover:border-line-strong hover:bg-surface-raised/40"
	>
		<span
			class="size-14 shrink-0 overflow-hidden rounded-full border border-line bg-surface-raised"
		>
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
				dir="auto"
				class="block truncate text-sm font-semibold tracking-[-0.01em] text-ink transition-colors group-hover:text-accent"
			>
				{artist.name}
			</span>
			<span class="mt-1 block text-xs text-muted">
				{pluralMessage(artist.album_count ?? 0, 'shared.releaseOne', 'shared.releaseMany')}
			</span>
			{#if inLibrary}
				<span
					class="mt-1.5 inline-flex items-center gap-1 rounded-full bg-success/10 px-2 py-0.5 text-[10px] font-medium text-success"
				>
					{tr('discover.inLibrary')}
				</span>
			{/if}
		</span>
		<ArrowUpRight size={15} class="shrink-0 text-faint transition group-hover:text-accent" />
	</a>
{/if}

<style>
	.artist-tile {
		position: relative;
		display: grid;
		justify-items: center;
		gap: 0.38rem;
		width: 100%;
		min-width: 0;
		height: 100%;
		padding: 0.46rem 0.42rem 0.48rem;
		border: 1px solid var(--line);
		border-radius: 0.68rem;
		background: var(--surface);
		text-align: center;
		text-decoration: none;
	}
	.artist-tile:hover {
		border-color: var(--native-outline);
		background: var(--surface-raised);
	}
	.artist-tile:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.artist-portrait {
		display: grid;
		place-items: center;
		aspect-ratio: 1/1;
		width: 90%;
		max-width: 8.55rem;
		overflow: hidden;
		border-radius: 50%;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.artist-portrait img {
		display: block;
		width: 100%;
		height: auto;
		aspect-ratio: 1/1;
		object-fit: cover;
	}
	.artist-initial {
		font-family: var(--font-display);
		font-size: clamp(1.3rem, 4vw, 2.4rem);
		font-weight: 620;
		line-height: 1;
	}
	.artist-tile-name {
		display: block;
		max-width: 100%;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		font-size: 0.77rem;
		font-weight: 650;
		color: var(--ink);
		line-height: 1.16;
	}
	.artist-tile-owned {
		position: absolute;
		top: 0.35rem;
		inset-inline-start: 0.35rem;
		display: inline-flex;
		align-items: center;
		gap: 0.16rem;
		max-width: calc(100% - 0.7rem);
		overflow: hidden;
		white-space: nowrap;
		border-radius: 0.32rem;
		padding: 0.15rem 0.25rem;
		background: var(--surface);
		color: var(--ink);
		box-shadow: 0 1px 3px #0002;
		font-size: 0.57rem;
		font-weight: 620;
	}
	.artist-tile-owned :global(svg) {
		color: var(--native-mint);
		flex-shrink: 0;
	}
</style>
