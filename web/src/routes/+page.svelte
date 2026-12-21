<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import {
		ArrowRight,
		Disc3,
		ListMusic,
		Play,
		Podcast as PodcastIcon,
		ShieldCheck
	} from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import {
		albumCoverUrl,
		getAlbums,
		getAuthStatus,
		getLibraryStats,
		getPodcasts,
		trackCoverUrl,
		type Album,
		type AuthStatus,
		type LibraryStats,
		type Podcast
	} from '#lib/api/client.js';
	import { formatTime } from '#lib/format.js';
	import { homePlayback } from '#lib/home-listening.js';
	import { homeOnboarding } from '#lib/home-onboarding.js';
	import { player } from '#lib/player.svelte.js';

	type Shelf<T> = { state: 'loading' } | { state: 'error' } | { state: 'ready'; items: T[] };
	let stats = $state<LibraryStats | null>(null);
	let auth = $state<AuthStatus | null>(null);
	let onboarding = $derived(homeOnboarding(auth, stats));
	let albums = $state<Shelf<Album>>({ state: 'loading' });
	let podcasts = $state<Shelf<Podcast>>({ state: 'loading' });
	let failedCover = $state('');

	let current = $derived(player.current);
	let duration = $derived(player.trackDuration || (current?.duration_ms ?? 0) / 1000);
	let playback = $derived(
		homePlayback({
			hasTrack: current !== null,
			position: player.currentTime,
			duration,
			error: player.error,
			playing: player.playing,
			playWhenReady: player.playWhenReady
		})
	);
	let firstAlbum = $derived(albums.state === 'ready' ? albums.items[0] : undefined);
	let heroCover = $derived(
		playback !== 'editorial'
			? current?.has_cover
				? trackCoverUrl(current.id)
				: ''
			: firstAlbum?.has_cover
				? albumCoverUrl(firstAlbum.id)
				: ''
	);

	async function loadAlbums(signal?: AbortSignal) {
		albums = { state: 'loading' };
		try {
			const result = await getAlbums({ limit: 4, signal });
			if (!signal?.aborted) albums = { state: 'ready', items: result.albums };
		} catch {
			if (!signal?.aborted) albums = { state: 'error' };
		}
	}

	onMount(() => {
		const controller = new AbortController();
		const signal = controller.signal;
		void getAuthStatus(signal)
			.then((result) => {
				if (!signal.aborted) auth = result;
			})
			.catch(() => {});
		void getLibraryStats(signal)
			.then((result) => {
				if (!signal.aborted) stats = result;
			})
			.catch(() => {});
		void loadAlbums(signal);
		void getPodcasts(signal)
			.then((result) => {
				if (!signal.aborted) podcasts = { state: 'ready', items: result.podcasts.slice(0, 4) };
			})
			.catch(() => {
				if (!signal.aborted) podcasts = { state: 'error' };
			});
		return () => controller.abort();
	});

	function handleAlbumRemoved(id: string) {
		if (albums.state === 'ready') {
			albums = { state: 'ready', items: albums.items.filter((album) => album.id !== id) };
		}
		void loadAlbums();
		void getLibraryStats()
			.then((result) => {
				stats = result;
			})
			.catch(() => {});
	}
</script>

<svelte:head><title>Inicio · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1480px] space-y-9 md:space-y-12">
	<section
		class="listening-hero grid items-center gap-6 overflow-hidden rounded-panel p-6 sm:grid-cols-[minmax(0,1.3fr)_minmax(12rem,0.7fr)] sm:gap-9 sm:p-9 lg:p-12"
	>
		<div class="min-w-0">
			<p class="text-xs font-semibold tracking-[0.14em] text-[var(--home-mint)] uppercase">
				{playback === 'paused'
					? 'Seguir escuchando'
					: playback === 'playing'
						? 'Ahora suena'
						: playback === 'loading'
							? 'Preparando el audio'
							: 'Fonoteca personal'}
			</p>
			{#if playback !== 'editorial' && current}
				<h1
					class="mt-4 font-display text-4xl leading-none font-semibold tracking-[-0.04em] break-words sm:text-5xl"
				>
					{current.title}
				</h1>
				<p class="mt-3 text-sm text-[var(--home-muted)]">{current.artist}</p>
				{#if playback === 'paused'}
					<p class="mt-5 text-sm text-[var(--home-muted)]">
						En pausa en {formatTime(player.currentTime)}
					</p>
				{/if}
			{:else}
				<h1
					class="mt-4 font-display text-4xl leading-[0.98] font-semibold tracking-[-0.045em] sm:text-6xl"
				>
					Toda tu música.<br /><span class="text-[var(--home-mint)]">Sin ruido.</span>
				</h1>
				<p class="mt-4 max-w-md text-sm leading-relaxed text-[var(--home-muted)] sm:text-base">
					Tu colección de música y pódcast, en el mismo sitio.
				</p>
			{/if}
			<div class="mt-6 flex flex-wrap items-center gap-3">
				{#if onboarding.needsAdmin}
					<a href={resolve('/login')} class="hero-action hero-action-primary">
						<ShieldCheck size={16} aria-hidden="true" /> Crear administrador
					</a>
				{/if}
				{#if playback === 'paused'}
					<button
						type="button"
						class={[
							'hero-action',
							onboarding.needsAdmin ? 'hero-action-secondary' : 'hero-action-primary'
						]}
						onclick={() => player.toggle()}
					>
						<Play size={16} aria-hidden="true" /> Reanudar
					</button>
				{/if}
				{#if onboarding.emptyLibrary}
					<a
						href={resolve('/library')}
						class={[
							'hero-action',
							onboarding.needsAdmin || playback === 'paused'
								? 'hero-action-secondary'
								: 'hero-action-primary'
						]}
					>
						<ListMusic size={16} aria-hidden="true" /> Añadir mi música
					</a>
				{:else if playback === 'editorial'}
					<a
						href={resolve('/library')}
						class={[
							'hero-action',
							onboarding.needsAdmin ? 'hero-action-secondary' : 'hero-action-primary'
						]}
					>
						Abrir biblioteca <ArrowRight size={16} aria-hidden="true" />
					</a>
				{/if}
			</div>
		</div>
		<div
			class="hero-cover mx-auto w-full max-w-[17rem]"
			class:hero-cover-empty={!heroCover || heroCover === failedCover}
			aria-hidden="true"
		>
			{#if heroCover && heroCover !== failedCover}
				{#key heroCover}
					<img
						src={heroCover}
						alt=""
						class="aspect-square size-full object-cover"
						onerror={() => (failedCover = heroCover)}
					/>
				{/key}
			{:else}
				<Disc3 size={66} strokeWidth={1} />
			{/if}
		</div>
	</section>

	<section aria-labelledby="home-albums">
		<div class="flex flex-wrap items-baseline justify-between gap-2">
			<h2
				id="home-albums"
				class="font-display text-2xl font-semibold tracking-[-0.03em] text-ink sm:text-3xl"
			>
				Álbumes
			</h2>
			<a
				href={resolve('/library')}
				class="inline-flex items-center gap-2 text-sm font-medium text-muted hover:text-ink"
			>
				Ver biblioteca <ArrowRight size={15} aria-hidden="true" />
			</a>
		</div>
		{#if albums.state === 'loading'}
			<p class="mt-4 text-sm text-muted" role="status">Cargando álbumes…</p>
		{:else if albums.state === 'error'}
			<p class="mt-4 text-sm text-muted" role="status">No se pudieron cargar los álbumes.</p>
		{:else if albums.items.length === 0}
			<p class="mt-4 text-sm text-muted">
				Tus álbumes aparecerán aquí al añadir música a la biblioteca.
			</p>
		{:else}
			<div class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4 sm:gap-5">
				{#each albums.items as album (album.id)}
					<AlbumCard {album} onRemoved={() => handleAlbumRemoved(album.id)} />
				{/each}
			</div>
		{/if}
	</section>

	<section aria-labelledby="home-podcasts">
		<div class="flex flex-wrap items-baseline justify-between gap-2">
			<h2
				id="home-podcasts"
				class="font-display text-2xl font-semibold tracking-[-0.03em] text-ink sm:text-3xl"
			>
				Tus pódcast
			</h2>
			<a
				href={resolve('/podcasts')}
				class="inline-flex items-center gap-2 text-sm font-medium text-muted hover:text-ink"
			>
				Ir a pódcast <ArrowRight size={15} aria-hidden="true" />
			</a>
		</div>
		{#if podcasts.state === 'loading'}
			<p class="mt-4 text-sm text-muted" role="status">Cargando suscripciones…</p>
		{:else if podcasts.state === 'error'}
			<p class="mt-4 text-sm text-muted" role="status">No se pudieron cargar los pódcast.</p>
		{:else if podcasts.items.length === 0}
			<p class="mt-4 text-sm text-muted">
				Aún no hay suscripciones. Puedes añadir una desde Pódcast.
			</p>
		{:else}
			<ul class="mt-4 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
				{#each podcasts.items as podcast (podcast.id)}
					<li class="flex min-w-0 items-center gap-3 rounded-2xl border border-line bg-surface p-3">
						<span class="podcast-mark grid size-11 shrink-0 place-items-center rounded-xl">
							<PodcastIcon size={20} aria-hidden="true" />
						</span>
						<div class="min-w-0">
							<p class="truncate text-sm font-semibold text-ink">{podcast.title}</p>
							{#if podcast.author}
								<p class="mt-1 truncate text-xs text-muted">{podcast.author}</p>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>

<style>
	.listening-hero {
		--home-mint: #a4f3cd;
		--home-muted: #b7c8c0;
		background: radial-gradient(ellipse at 86% 30%, #25453a 0%, #142823 47%, #10201c 100%);
		color: #f2faf6;
	}
	.hero-action {
		display: inline-flex;
		min-height: 2.75rem;
		align-items: center;
		gap: 0.5rem;
		border: 1px solid transparent;
		border-radius: 999px;
		padding-inline: 1rem;
		font-size: 0.875rem;
		font-weight: 600;
	}
	.hero-action:focus-visible {
		outline: 2px solid #fff;
		outline-offset: 3px;
	}
	.hero-action-primary {
		background: var(--home-mint);
		color: #10251c;
	}
	.hero-action-primary:hover {
		background: #c4f8de;
	}
	.hero-action-secondary {
		border-color: #709285;
		color: #f2faf6;
	}
	.hero-action-secondary:hover {
		background: #25453a;
	}
	.hero-cover {
		display: grid;
		aspect-ratio: 1;
		place-items: center;
		overflow: hidden;
		border-radius: 1.15rem;
		background: #284a3d;
		color: var(--home-mint);
		box-shadow: 0 1.25rem 3rem #08140eb0;
	}
	.podcast-mark {
		background: #c7f3df;
		color: #174f38;
	}
	@media (max-width: 39.99rem) {
		.hero-cover {
			width: 7rem;
			margin-inline: 0;
		}
		.hero-cover-empty {
			display: none;
		}
	}
</style>
