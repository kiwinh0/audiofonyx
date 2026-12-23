<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { resolve } from '$app/paths';
	import { CircleCheck, Download, LoaderCircle } from '@lucide/svelte';
	import type { CatalogAlbum } from '#lib/api/client.js';

	let {
		album,
		showArtist = true,
		inLibrary = false,
		discoveryCover = false,
		download,
		downloadLabel = '',
		downloadState
	}: {
		album: CatalogAlbum;
		showArtist?: boolean;
		inLibrary?: boolean;
		discoveryCover?: boolean;
		/** Offers a button on the cover that fetches the whole album. */
		download?: () => void;
		downloadLabel?: string;
		downloadState?: 'loading' | 'done';
	} = $props();

	let failed = $state(false);

	function initial(value: string): string {
		return value.trim().charAt(0).toLocaleUpperCase() || '?';
	}
</script>

{#snippet card()}
	<a
		href={resolve('/catalog/albums/[id]', { id: String(album.id) })}
		class="catalog-card group p-3"
	>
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
				title={album.title}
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
{/snippet}

{#if download && !inLibrary}
	<div class="with-action" data-state={downloadState}>
		{@render card()}
		<span class="action">
			<button
				type="button"
				disabled={downloadState !== undefined}
				title={downloadLabel}
				aria-label="{downloadLabel}: {album.title}"
				onclick={download}
			>
				{#if downloadState === 'loading'}
					<LoaderCircle class="motion-safe:animate-spin" size={16} aria-hidden="true" />
				{:else if downloadState === 'done'}
					<CircleCheck size={16} aria-hidden="true" />
				{:else}
					<Download size={16} aria-hidden="true" />
				{/if}
			</button>
		</span>
	</div>
{:else}
	{@render card()}
{/if}

<style>
	.with-action {
		position: relative;
		min-width: 0;
	}
	.with-action > :global(.catalog-card) {
		height: 100%;
	}
	/* The button sits beside the link, so the card keeps its hover while the pointer is on it. */
	.with-action:hover > :global(.catalog-card) {
		border-color: var(--line-strong);
		box-shadow: 0 14px 30px -22px var(--shadow);
		transform: translateY(-2px);
	}
	/* Covers the same square as the artwork, inside the card's border and padding. */
	.action {
		position: absolute;
		top: calc(0.75rem + 1px);
		inset-inline: calc(0.75rem + 1px);
		aspect-ratio: 1;
		pointer-events: none;
		transition: transform 160ms ease;
	}
	.with-action:hover .action {
		transform: translateY(-2px);
	}
	button {
		position: absolute;
		inset-inline-end: 0.4rem;
		bottom: 0.4rem;
		display: grid;
		place-items: center;
		width: 32px;
		height: 32px;
		border-radius: 0.5rem;
		background: var(--native-mint);
		color: var(--accent-ink);
		box-shadow: 0 4px 12px -4px var(--shadow);
		pointer-events: auto;
		cursor: pointer;
	}
	button:disabled {
		cursor: default;
	}
	button:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	@media (hover: hover) {
		button {
			opacity: 0;
			transition: opacity 140ms ease;
		}
		.with-action:hover button,
		.with-action:focus-within button,
		.with-action[data-state] button {
			opacity: 1;
		}
	}
</style>
