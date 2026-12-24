<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { CircleCheck, Disc3, Download, LoaderCircle, Play } from '@lucide/svelte';
	import { formatDurationMs } from '#lib/format.js';

	let {
		title,
		artist = '',
		album = '',
		durationMs,
		cover,
		href,
		owned = false,
		requested = '',
		progress,
		disabled = false,
		play = false,
		label,
		onaction
	}: {
		title: string;
		artist?: string;
		album?: string;
		durationMs: number;
		cover?: string;
		/** A path that already went through resolve(). */
		href: string;
		owned?: boolean;
		/** What to say when it was already asked for. */
		requested?: string;
		/** How far the request made from here has got. */
		progress?: 'loading' | 'done';
		disabled?: boolean;
		/** The button plays the song instead of asking for it. */
		play?: boolean;
		label: string;
		onaction: () => void;
	} = $props();
</script>

<div class="tile">
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved by the caller -->
	<a {href} class="link group">
		<span class="thumb">
			{#if cover}
				<img src={cover} alt="" loading="lazy" class="size-full object-cover" />
			{:else}
				<span class="grid size-full place-items-center text-accent"><Disc3 size={16} /></span>
			{/if}
		</span>
		<span class="min-w-0 flex-1">
			<span
				dir="auto"
				{title}
				class="name block font-display leading-tight font-medium tracking-tight text-ink group-hover:text-accent"
			>
				{title}
			</span>
			<span dir="auto" class="meta text-muted" title={[artist, album].filter(Boolean).join(' · ')}>
				{artist}
				{#if album}<span class={artist ? 'text-faint' : ''}>{artist ? ' · ' : ''}{album}</span>{/if}
			</span>
		</span>
	</a>
	<div class="actions">
		<span class="text-xs text-faint">{formatDurationMs(durationMs)}</span>
		{#if owned}
			<span class="state"><CircleCheck size={13} />{tr('discover.inLibrary')}</span>
		{:else if requested}
			<span class="state"><LoaderCircle size={13} />{requested}</span>
		{:else}
			<button
				type="button"
				disabled={disabled || progress !== undefined}
				onclick={onaction}
				class="get"
				title={label}
				aria-label={play ? label : `${label}: ${title}`}
			>
				{#if progress === 'loading'}
					<LoaderCircle class="motion-safe:animate-spin" size={16} aria-hidden="true" />
				{:else if progress === 'done'}
					<CircleCheck size={16} aria-hidden="true" />
				{:else if play}
					<Play size={14} fill="currentColor" aria-hidden="true" />
				{:else}
					<Download size={16} aria-hidden="true" />
				{/if}
			</button>
		{/if}
	</div>
</div>

<style>
	.tile {
		min-width: 0;
		height: 100%;
		display: grid;
		grid-template-rows: 1fr auto;
		gap: 0.45rem;
		padding: 0.54rem 0.59rem;
		border: 1px solid color-mix(in srgb, var(--native-outline) 55%, transparent);
		border-radius: 0.68rem;
		background: var(--surface);
	}
	.link {
		display: flex;
		align-items: flex-start;
		gap: 0.45rem;
		min-width: 0;
		text-decoration: none;
	}
	.link:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 3px;
		border-radius: 0.28rem;
	}
	.thumb {
		display: block;
		width: 40px;
		height: 40px;
		flex-shrink: 0;
		overflow: hidden;
		border-radius: 0.41rem;
		background: var(--native-mint-low);
		border: 1px solid var(--line);
	}
	.name {
		font-size: 0.87rem;
		font-weight: 650;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.meta {
		display: block;
		margin-top: 0.19rem;
		font-size: 0.7rem;
		line-height: 1.2;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.actions {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.3rem;
		flex-wrap: wrap;
		min-width: 0;
		min-height: 32px;
	}
	.state {
		display: inline-flex;
		align-items: center;
		gap: 0.32rem;
		color: var(--native-mint);
		font-size: 0.7rem;
		font-weight: 625;
	}
	.get {
		display: grid;
		place-items: center;
		width: 32px;
		height: 32px;
		margin-inline-start: auto;
		border-radius: 0.5rem;
		background: var(--native-mint);
		color: var(--accent-ink);
		cursor: pointer;
	}
	.get:disabled {
		cursor: default;
	}
	.get:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	/* With a pointer, the button waits until its card is pointed at or focused. */
	@media (hover: hover) {
		.get:not(:disabled) {
			opacity: 0;
			transition: opacity 140ms ease;
		}
		.tile:hover .get,
		.tile:focus-within .get {
			opacity: 1;
		}
	}
	@media (max-width: 639px) {
		.tile {
			padding: 0.49rem;
		}
		.meta {
			font-size: 0.68rem;
		}
	}
</style>
