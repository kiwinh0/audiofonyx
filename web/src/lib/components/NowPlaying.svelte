<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import { BookOpen, ChevronDown, Heart, ListMusic, Music2, Radio } from '@lucide/svelte';
	import { trackCoverUrl } from '#lib/api/client.js';
	import { sampleCoverPalette } from '#lib/cover-palette.js';
	import { tr } from '#lib/i18n.svelte.js';
	import { useLibraryFavorites } from '#lib/library-favorites.svelte.js';
	import type { PlayerTrack } from '#lib/podcast-playheads.js';

	let {
		track,
		podcast,
		controls,
		queue,
		lyrics,
		tab,
		onTab,
		onClose
	}: {
		track: PlayerTrack;
		podcast: boolean;
		controls: Snippet<[boolean]>;
		queue: Snippet<[boolean]>;
		lyrics: Snippet<[boolean]>;
		tab: 'cover' | 'lyrics' | 'queue';
		onTab: (tab: 'cover' | 'lyrics' | 'queue') => void;
		onClose: () => void;
	} = $props();

	let dialog: HTMLDialogElement | undefined = $state();
	let coverFailed = $state(false);
	let tint = $state<string | null>(null);
	let coverId = $state('');
	let favoriteError = $state(false);
	const favorites = useLibraryFavorites();
	let starred = $derived(favorites.has('track', track.id));
	const heading = $props.id();

	$effect(() => {
		const surface = dialog;
		if (!surface || surface.open) return;
		surface.showModal();
		return () => {
			if (surface.open) surface.close();
		};
	});

	$effect(() => {
		const id = track.id;
		if (coverId !== id) {
			coverId = id;
			coverFailed = false;
			tint = null;
			favoriteError = false;
		}
	});

	async function favorite() {
		const id = track.id;
		favoriteError = false;
		try {
			await favorites.save('track', id, !starred);
		} catch {
			if (track.id === id) favoriteError = true;
		}
	}

	function focusTab(next: 'cover' | 'lyrics' | 'queue') {
		onTab(next);
		void tick().then(() =>
			dialog?.querySelector<HTMLElement>('[data-player-scroll]')?.scrollTo(0, 0)
		);
	}

	let audioFacts = $derived(
		[
			track.codec ? track.codec.toUpperCase() : null,
			track.bitrate > 0 ? `${Math.round(track.bitrate / 1000)} kbps` : null,
			track.sample_rate > 0 ? `${track.sample_rate / 1000} kHz` : null,
			track.channels > 0 ? tr('player.channelCount', { count: track.channels }) : null
		].filter(Boolean)
	);
</script>

<dialog
	bind:this={dialog}
	aria-labelledby={heading}
	class="now-playing"
	style:--art-tint={tint ?? 'var(--accent)'}
	oncancel={(event) => {
		event.preventDefault();
		onClose();
	}}
>
	<div class="now-layout">
		<header class="now-header">
			<button
				type="button"
				class="player-icon"
				aria-label={tr('player.collapse')}
				onclick={onClose}
			>
				<ChevronDown size={25} aria-hidden="true" />
			</button>
			<h2 id={heading}>{tr('player.playing')}</h2>
			<span class="now-header-mark" aria-hidden="true">
				{#if podcast}<Radio size={20} />{:else}<Music2 size={20} />{/if}
			</span>
		</header>

		<nav class="now-tabs" aria-label={tr('player.views')}>
			<button type="button" aria-pressed={tab === 'cover'} onclick={() => focusTab('cover')}>
				<Music2 size={16} aria-hidden="true" />{tr('player.artwork')}
			</button>
			{#if !podcast}
				<button type="button" aria-pressed={tab === 'lyrics'} onclick={() => focusTab('lyrics')}>
					<BookOpen size={16} aria-hidden="true" />{tr('player.lyrics')}
				</button>
			{/if}
			<button
				class="now-queue-tab"
				type="button"
				aria-pressed={tab === 'queue'}
				onclick={() => focusTab('queue')}
			>
				<ListMusic size={16} aria-hidden="true" />{tr('player.queue')}
			</button>
		</nav>

		<div class="now-content">
			<div class="now-main" data-player-scroll>
				{#if tab === 'lyrics' && !podcast}
					<div class="now-primary">
						{@render lyrics(true)}
					</div>
				{:else}
					<div class="now-cover" class:mobile-hidden={tab === 'queue'}>
						{#key track.id}
							{#if !coverFailed}
								<img
									src={trackCoverUrl(track.id, 800)}
									alt={tr('player.cover', { title: track.title })}
									onload={(event) =>
										(tint = sampleCoverPalette(event.currentTarget as HTMLImageElement))}
									onerror={() => (coverFailed = true)}
								/>
							{:else}
								<Music2 size={84} aria-hidden="true" />
							{/if}
						{/key}
					</div>
				{/if}
			</div>

			<aside
				class="now-queue"
				class:mobile-visible={tab === 'queue'}
				aria-label={tr('player.queue')}
			>
				{@render queue(true)}
			</aside>

			<div class="now-controls">
				<div class="now-track">
					<div class="min-w-0">
						<h3 dir="auto" class="truncate">{track.title}</h3>
						<p dir="auto" class="truncate text-muted">
							{[track.artist, track.album].filter(Boolean).join(' · ')}
						</p>
					</div>
					<button
						type="button"
						class={['player-icon', starred && 'player-icon--on']}
						aria-label={tr(starred ? 'player.removeFavorite' : 'player.addFavorite')}
						aria-pressed={starred}
						disabled={!favorites.ready || favorites.busy('track', track.id)}
						onclick={() => void favorite()}
					>
						<Heart size={22} fill={starred ? 'currentColor' : 'none'} aria-hidden="true" />
					</button>
				</div>
				{#if favoriteError || favorites.failed}
					<p class="mt-1 text-xs text-danger" role="status">{tr('player.favoriteError')}</p>
				{/if}
				{@render controls(true)}
				{#if audioFacts.length}
					<p class="now-facts" aria-label={tr('player.audioInfo')}>
						{audioFacts.join(' · ')}
					</p>
				{/if}
			</div>
		</div>
	</div>
</dialog>

<style>
	.now-playing {
		position: fixed;
		inset: 0;
		width: 100%;
		height: 100%;
		max-width: none;
		max-height: none;
		margin: 0;
		overflow: hidden;
		color-scheme: dark;
		--canvas: var(--player-night);
		--surface: var(--player-panel);
		--surface-raised: color-mix(in srgb, var(--player-text) 12%, var(--player-panel));
		--ink: var(--player-text);
		--muted: var(--player-muted);
		--faint: var(--player-muted);
		--line: color-mix(in srgb, var(--player-muted) 24%, transparent);
		--line-strong: color-mix(in srgb, var(--player-muted) 40%, transparent);
		--accent: var(--player-accent);
		--accent-ink: var(--player-night);
		color: var(--ink);
		background:
			radial-gradient(
				ellipse at 33% 7%,
				color-mix(in srgb, var(--art-tint) 37%, var(--player-night)) 0%,
				var(--player-night) 68%
			),
			var(--player-night);
	}
	.now-playing::backdrop {
		background: var(--player-night);
	}
	.now-layout {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: auto auto minmax(0, 1fr);
		width: 100%;
		height: 100%;
		max-width: 90rem;
		margin-inline: auto;
	}
	.now-header {
		display: grid;
		grid-template-columns: 2.75rem minmax(0, 1fr) 2.75rem;
		align-items: center;
		gap: 0.75rem;
		padding: max(0.75rem, env(safe-area-inset-top)) 1rem 0.5rem;
		text-align: center;
	}
	.now-header h2 {
		font-size: 0.85rem;
		font-weight: 650;
	}
	.now-header-mark {
		display: grid;
		place-items: center;
		color: var(--muted);
	}
	.now-tabs {
		display: flex;
		min-width: 0;
		flex-wrap: wrap;
		justify-content: center;
		gap: 0.35rem;
		padding: 0.2rem 0.75rem 0.65rem;
	}
	.now-tabs button {
		display: inline-flex;
		min-height: 2.6rem;
		align-items: center;
		justify-content: center;
		gap: 0.4rem;
		padding: 0 0.7rem;
		border: 1px solid transparent;
		border-radius: 0.6rem;
		color: var(--muted);
		font-size: 0.8rem;
	}
	.now-tabs button[aria-pressed='true'] {
		border-color: var(--line);
		background: var(--surface);
		color: var(--accent);
	}
	.now-content {
		display: grid;
		min-width: 0;
		min-height: 0;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: minmax(0, 1fr) auto;
		padding-inline: clamp(0.75rem, 3vw, 2rem);
	}
	.now-main {
		display: grid;
		min-height: 0;
		place-items: center;
		overflow: auto;
		overscroll-behavior: contain;
	}
	.now-cover {
		display: grid;
		width: min(100%, 68vw, 43dvh, 29rem);
		aspect-ratio: 1;
		place-items: center;
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: var(--radius-2xl);
		background: var(--surface);
		color: var(--accent);
	}
	.now-cover img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.now-primary {
		align-self: start;
		width: min(100%, 32rem);
	}
	.now-controls {
		min-width: 0;
		width: min(100%, 32rem);
		justify-self: center;
		padding: 0.7rem 0 max(0.8rem, env(safe-area-inset-bottom));
	}
	.now-track {
		display: flex;
		min-width: 0;
		align-items: center;
		justify-content: space-between;
		gap: 0.6rem;
		margin-bottom: 0.55rem;
	}
	.now-track h3 {
		font-size: clamp(1.05rem, 3vw, 1.65rem);
		font-weight: 650;
	}
	.now-facts {
		margin-top: 0.55rem;
		color: var(--muted);
		font-size: 0.72rem;
		text-align: center;
	}
	.now-queue {
		display: none;
		min-height: 0;
		overflow: auto;
		overscroll-behavior: contain;
		border: 1px solid var(--line);
		border-radius: var(--radius-2xl);
		background: var(--surface);
	}
	.now-queue.mobile-visible {
		display: block;
		grid-row: 1;
	}
	.now-cover.mobile-hidden {
		display: none;
	}
	@media (min-width: 960px) {
		.now-tabs .now-queue-tab {
			display: none;
		}
		.now-content {
			grid-template-columns: minmax(0, 1fr) minmax(19rem, 0.58fr);
			gap: 0.6rem 2rem;
			padding-inline: clamp(1.5rem, 4vw, 3rem);
		}
		.now-queue {
			display: block;
			grid-row: 1 / 3;
			grid-column: 2;
			margin-bottom: max(0.8rem, env(safe-area-inset-bottom));
		}
		.now-cover,
		.now-cover.mobile-hidden {
			display: grid;
			width: min(100%, 48dvh, 30rem);
		}
	}
	@media (max-width: 959px) {
		.now-content:has(.now-queue.mobile-visible) .now-main {
			display: none;
		}
	}
</style>
