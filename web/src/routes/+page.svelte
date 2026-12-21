<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import {
		ArrowRight,
		HardDriveDownload,
		Heart,
		LibraryBig,
		UsersRound,
		Pause,
		Play,
		Podcast as PodcastIcon,
		ShieldCheck
	} from '@lucide/svelte';
	import ActionMenu from '#lib/components/ActionMenu.svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import {
		albumCoverUrl,
		getAlbums,
		getAuthStatus,
		getLibrarySettings,
		getLibraryStats,
		getHomePodcasts,
		trackCoverUrl,
		type Album,
		type AuthStatus,
		type LibraryStats,
		type LibrarySettings,
		type HomePodcastEpisode,
		type Podcast
	} from '#lib/api/client.js';
	import { formatTime } from '#lib/format.js';
	import { homePlayback } from '#lib/home-listening.js';
	import {
		homeGuideNextAction,
		homeOnboarding,
		showHomeFirstLibraryGuide
	} from '#lib/home-onboarding.js';
	import { player } from '#lib/player.svelte.js';

	type Shelf<T> = { state: 'loading' } | { state: 'error' } | { state: 'ready'; items: T[] };
	let stats = $state<LibraryStats | null>(null);
	let auth = $state<AuthStatus | null>(null);
	let onboarding = $derived(homeOnboarding(auth, stats));
	const showGuide = $derived(showHomeFirstLibraryGuide(auth, stats));
	let guideSettings = $state<LibrarySettings | null>(null);
	const guideNextAction = $derived(homeGuideNextAction(guideSettings));
	const guideSteps = [
		['home.firstFolder', 'home.firstFolderHelp'],
		['home.firstScan', 'home.firstScanHelp'],
		['home.firstSong', 'home.firstSongHelp']
	] as const;

	let albums = $state<Shelf<Album>>({ state: 'loading' });
	let podcasts = $state<Shelf<Podcast>>({ state: 'loading' });
	let readyEpisodes = $state<Record<string, HomePodcastEpisode>>({});
	let brokenCovers = $state<Record<string, boolean>>({});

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
	let stackCovers = $derived(
		albums.state === 'ready'
			? albums.items
					.filter((album) => album.has_cover)
					.map((album) => albumCoverUrl(album.id))
					.filter((url) => !brokenCovers[url])
					.slice(0, 3)
			: []
	);
	let resumeCover = $derived(current?.has_cover ? trackCoverUrl(current.id) : '');
	function markBrokenCover(url: string) {
		brokenCovers[url] = true;
	}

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
		void getHomePodcasts(signal)
			.then((result) => {
				if (!signal.aborted) {
					podcasts = { state: 'ready', items: result.podcasts };
					readyEpisodes = result.ready_episodes || {};
				}
			})
			.catch(() => {
				if (!signal.aborted) podcasts = { state: 'error' };
			});
		return () => controller.abort();
	});

	$effect(() => {
		if (!showGuide) return;
		const controller = new AbortController();
		void getLibrarySettings(controller.signal)
			.then((settings) => {
				if (!controller.signal.aborted) guideSettings = settings;
			})
			.catch(() => {});
		return () => controller.abort();
	});

	function podcastURL(id: string) {
		return resolve('/podcasts') + '?suscripcion=' + encodeURIComponent(id);
	}

	function playHomeEpisode(podcast: Podcast, episode: HomePodcastEpisode) {
		const accountId = auth?.authenticated ? auth.user?.id : null;
		if (
			!accountId ||
			player.accountId !== accountId ||
			episode.podcast_id !== podcast.id ||
			!episode.track_id
		)
			return;
		player.playPodcast(
			{
				id: episode.track_id,
				title: episode.title,
				artist_id: '',
				artist: podcast.title,
				album_id: '',
				album: podcast.title,
				track_number: 0,
				disc_number: 0,
				year: episode.published_at ? String(new Date(episode.published_at).getFullYear()) : '',
				genre: '',
				duration_ms: episode.duration_ms,
				codec: '',
				bitrate: 0,
				sample_rate: 0,
				channels: 0,
				has_cover: false
			},
			episode.id
		);
	}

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

<svelte:head><title>{tr('home.heading')} · Audiofonyx</title></svelte:head>

<div class="native-home mx-auto max-w-[1480px]">
	<header class="native-heading flex flex-wrap items-center justify-between gap-2">
		<div>
			<p class="native-kicker">{tr('home.kicker')}</p>
			<h1>{tr('home.heading')}</h1>
		</div>
	</header>

	{#if showGuide}
		<section class="native-first-guide" aria-labelledby="first-guide-title">
			<h2 id="first-guide-title">{tr('home.firstGuide')}</h2>
			<p class="guide-intro">{tr('home.firstGuideIntro')}</p>
			<ol class="guide-steps" role="list">
				{#each guideSteps as [label, detail], i (label)}
					<li class="guide-step">
						<span class="guide-step-number" aria-hidden="true">{i + 1}</span>
						<div class="guide-step-copy">
							<h3>{tr(label)}</h3>
							<p>{tr(detail)}</p>
						</div>
					</li>
				{/each}
			</ol>
			<div class="guide-actions">
				{#if guideNextAction === 'scan'}
					<a href={resolve('/library')} class="hero-action hero-action-primary">
						{tr('home.firstOpenLibrary')}
						<ArrowRight size={16} aria-hidden="true" />
					</a>
				{:else}
					<a
						href={resolve('/settings') + '?seccion=biblioteca'}
						class="hero-action hero-action-primary"
					>
						{tr('home.firstOpenFolders')}
						<ArrowRight size={16} aria-hidden="true" />
					</a>
				{/if}
			</div>
		</section>
	{:else}
		<section class="native-feature" aria-labelledby="home-feature-title">
			<div class="native-feature-copy">
				<p class="native-feature-kicker">{tr('home.featureKicker')}</p>
				<h2 id="home-feature-title">{tr('home.featureTitle')}</h2>
				<p class="native-feature-author">{tr('home.featureDesc')}</p>
				<div class="native-feature-actions">
					{#if onboarding.needsAdmin}
						<a href={resolve('/login')} class="hero-action hero-action-primary">
							<ShieldCheck size={16} aria-hidden="true" />
							{tr('home.admin')}
						</a>
					{:else}
						<a href={resolve('/library') + '?vista=albums'} class="hero-action hero-action-primary">
							<LibraryBig size={16} aria-hidden="true" />
							{tr('home.browse')}
						</a>
					{/if}
				</div>
			</div>
			<div
				class="native-feature-art"
				class:single-cover={stackCovers.length < 2}
				aria-hidden="true"
			>
				{#each stackCovers as cover, i (cover)}
					<img
						src={cover}
						alt=""
						class={`stack-cover stack-cover-${i}`}
						onerror={() => markBrokenCover(cover)}
					/>
				{:else}
					<div class="native-art-fallback"><LibraryBig size={38} strokeWidth={1.35} /></div>
				{/each}
			</div>
		</section>
	{/if}
	{#if playback === 'paused' && current}
		<section class="native-resume-row" aria-label={tr('home.keepListening')}>
			<div class="native-resume-art" aria-hidden="true">
				{#if resumeCover && !brokenCovers[resumeCover]}<img
						src={resumeCover}
						alt=""
						onerror={() => markBrokenCover(resumeCover)}
					/>{:else}<LibraryBig size={18} />{/if}
			</div>
			<div class="native-resume-info">
				<p class="native-resume-kicker">{tr('home.keepListening')}</p>
				<p class="native-resume-title">{current.title} <span>· {current.artist}</span></p>
			</div>
			<span class="native-resume-position">
				{tr('home.resumeTime', { time: formatTime(player.currentTime) })}
			</span>
			<button type="button" class="native-resume-button" onclick={() => player.toggle()}>
				<Play size={15} aria-hidden="true" />
				{tr('home.resume')}
			</button>
		</section>
	{/if}
	{#if !showGuide}
		<nav class="native-quick" aria-label={tr('home.shortcuts')}>
			<a href={resolve('/library') + '?vista=artists'}>
				<UsersRound size={17} aria-hidden="true" /> <span>{tr('home.artists')}</span>
			</a>
			<a href={resolve('/collection')}>
				<Heart size={17} aria-hidden="true" /> <span>{tr('home.favorites')}</span>
			</a>
			<a href={resolve('/downloads')}>
				<HardDriveDownload size={17} aria-hidden="true" /> <span>{tr('home.downloads')}</span>
			</a>
			<a href={resolve('/podcasts')}>
				<PodcastIcon size={17} aria-hidden="true" /> <span>{tr('home.podcasts')}</span>
			</a>
		</nav>

		<section aria-labelledby="home-albums">
			<div class="flex flex-wrap items-baseline justify-between gap-2">
				<h2 id="home-albums" class="native-shelf-title">
					{tr('home.browseAlbums')}
				</h2>
				<a
					href={resolve('/library')}
					class="native-shelf-link inline-flex items-center gap-2 text-sm font-medium text-muted hover:text-ink"
				>
					{tr('home.seeAll')}
					<ArrowRight size={15} aria-hidden="true" />
				</a>
			</div>
			{#if albums.state === 'loading'}
				<p class="mt-4 text-sm text-muted" role="status">{tr('home.loadingAlbums')}</p>
			{:else if albums.state === 'error'}
				<p class="mt-4 text-sm text-muted" role="status">{tr('home.albumsError')}</p>
			{:else if albums.items.length === 0}
				<p class="mt-4 text-sm text-muted">
					{tr('home.albumsEmpty')}
				</p>
			{:else}
				<div class="native-home-shelf native-album-shelf">
					{#each albums.items as album (album.id)}
						<AlbumCard {album} onRemoved={() => handleAlbumRemoved(album.id)} />
					{/each}
				</div>
			{/if}
		</section>
	{/if}

	{#if !showGuide || podcasts.state !== 'ready' || podcasts.items.length > 0}
		<section aria-labelledby="home-podcasts">
			<div class="flex flex-wrap items-baseline justify-between gap-2">
				<h2 id="home-podcasts" class="native-shelf-title">
					{tr('home.yourShows')}
				</h2>
				<a
					href={resolve('/podcasts')}
					class="native-shelf-link inline-flex items-center gap-2 text-sm font-medium text-muted hover:text-ink"
				>
					{tr('home.openShows')}
					<ArrowRight size={15} aria-hidden="true" />
				</a>
			</div>
			{#if podcasts.state === 'loading'}
				<p class="mt-4 text-sm text-muted" role="status">{tr('home.loadingShows')}</p>
			{:else if podcasts.state === 'error'}
				<p class="mt-4 text-sm text-muted" role="status">{tr('home.showError')}</p>
			{:else if podcasts.items.length === 0}
				<p class="mt-4 text-sm text-muted">
					{tr('home.showEmpty')}
				</p>
			{:else}
				<ul class="native-home-shelf">
					{#each podcasts.items as podcast (podcast.id)}
						{@const ready = readyEpisodes[podcast.id]}
						{@const canPlay = Boolean(ready && auth?.authenticated && auth.user?.id)}
						{@const playingEpisode = Boolean(
							ready && player.current?.podcastEpisode?.id === ready.id && player.playing
						)}
						<li class="album-card native-podcast-card min-w-0 p-3">
							<div class="album-card__cover native-podcast-media">
								<a
									href={podcastURL(podcast.id)}
									aria-label={tr('home.showDetails', { name: podcast.title })}
									class="native-podcast-cover-link"
								>
									{#if podcast.image_url && !brokenCovers[podcast.image_url]}
										<img
											src={podcast.image_url}
											alt=""
											class="size-full object-cover"
											loading="lazy"
											referrerpolicy="no-referrer"
											onerror={() => markBrokenCover(podcast.image_url)}
										/>
									{:else}
										<div class="native-podcast-cover" aria-hidden="true">
											<PodcastIcon size={34} strokeWidth={1.35} />
										</div>
									{/if}
								</a>
								{#if canPlay && ready}
									<button
										type="button"
										class="album-card__play native-podcast-play"
										aria-label={tr(playingEpisode ? 'home.pauseNamed' : 'home.playNamed', {
											name: ready.title
										})}
										onclick={() => playHomeEpisode(podcast, ready)}
									>
										{#if playingEpisode}<Pause
												size={15}
												fill="currentColor"
												aria-hidden="true"
											/>{:else}<Play size={15} fill="currentColor" aria-hidden="true" />{/if}
									</button>
								{/if}
							</div>
							<div class="mt-3 px-0.5">
								<p class="album-card__title truncate" title={podcast.title}>{podcast.title}</p>
								{#if podcast.author}<p class="mt-1 truncate text-xs text-muted">
										{podcast.author}
									</p>{/if}
								<p class="mt-1.5 truncate font-mono text-[10px] text-faint">
									{pluralMessage(podcast.episode_count, 'home.episodeOne', 'home.episodeMany')}
								</p>
							</div>
							<div class="native-podcast-actions">
								<ActionMenu
									label={tr('home.showActions', { name: podcast.title })}
									actions={[
										{
											label: tr('home.showEpisodes'),
											onSelect: () => void goto(podcastURL(podcast.id))
										},
										...(canPlay && ready
											? [
													{
														label: playingEpisode
															? tr('home.pauseEpisode')
															: tr('home.playEpisode'),
														onSelect: () => playHomeEpisode(podcast, ready)
													}
												]
											: [])
									]}
								/>
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}
</div>

<style>
	.native-home {
		display: grid;
		gap: 14px;
	}
	.native-heading {
		margin-bottom: 3px;
	}
	.native-heading h1 {
		font-size: 2rem;
		font-weight: 650;
		letter-spacing: -0.043em;
		line-height: 1.04;
	}
	.native-first-guide {
		padding: clamp(16px, 3vw, 26px);
		border: 1px solid color-mix(in srgb, var(--native-outline) 70%, transparent);
		border-radius: 20px;
		background: color-mix(in srgb, var(--native-mint-low) 31%, var(--surface));
		color: var(--ink);
	}
	.native-first-guide h2 {
		font-size: clamp(1.35rem, 3vw, 1.9rem);
		line-height: 1.15;
		letter-spacing: -0.03em;
		font-weight: 650;
	}
	.guide-intro {
		margin-top: 0.3rem;
		color: var(--muted);
		font-size: 0.875rem;
		line-height: 1.5;
	}
	.guide-steps {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.9rem 1.15rem;
		margin: 1.15rem 0 0;
		padding-top: 1rem;
		border-top: 1px solid var(--line);
	}
	.guide-step {
		display: flex;
		align-items: flex-start;
		gap: 0.55rem;
		min-width: 0;
	}
	.guide-step-number {
		display: grid;
		place-items: center;
		flex: none;
		width: 1.55rem;
		height: 1.55rem;
		border-radius: 0.43rem;
		border: 1px solid color-mix(in srgb, var(--accent) 25%, var(--line));
		background: color-mix(in srgb, var(--accent) 8%, var(--surface));
		color: var(--accent);
		font-size: 0.76rem;
		font-weight: 680;
	}
	.guide-step-copy {
		min-width: 0;
	}
	.guide-step h3 {
		margin: 0.06rem 0 0.18rem;
		font-size: 0.88rem;
		line-height: 1.28;
		font-weight: 650;
	}
	.guide-step p {
		color: var(--muted);
		font-size: 0.79rem;
		line-height: 1.5;
	}
	.guide-actions {
		margin-top: 1.05rem;
	}
	@media (max-width: 820px) {
		.guide-steps {
			grid-template-columns: 1fr;
			gap: 0.82rem;
		}
	}

	.native-kicker {
		display: none;
	}
	.native-feature {
		display: grid;
		grid-template-columns: minmax(0, 1fr) clamp(87px, 22%, 128px);
		align-items: center;
		min-height: 155px;
		padding: clamp(14px, 2.4vw, 25px);
		gap: clamp(12px, 4vw, 34px);
		border-radius: 20px;
		background:
			radial-gradient(
				ellipse at 84% 31%,
				color-mix(in srgb, var(--native-mint-low) 83%, var(--native-body)),
				transparent 65%
			),
			color-mix(in srgb, var(--native-mint-low) 43%, var(--native-body));
		color: var(--native-copy);
		border: 1px solid color-mix(in srgb, var(--native-outline) 58%, transparent);
		isolation: isolate;
		overflow: hidden;
	}
	.native-feature-copy {
		min-width: 0;
	}
	.native-feature-kicker {
		color: var(--native-mint);
		font-size: 0.73rem;
		font-weight: 650;
		letter-spacing: 0.018em;
		margin: 0 0 0.32rem;
	}
	.native-feature h2 {
		color: var(--native-copy);
		font-size: clamp(1.63rem, 3.8vw, 2.52rem);
		letter-spacing: -0.032em;
		font-weight: 645;
		line-height: 1.06;
		overflow-wrap: anywhere;
	}
	.native-feature-author {
		color: var(--muted);
		margin: 0.25rem 0 0;
		font-size: 0.82rem;
		overflow-wrap: anywhere;
	}
	.native-feature-actions {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.45rem 0.66rem;
		margin-top: 0.72rem;
	}
	.hero-action {
		display: inline-flex;
		min-height: 39px;
		align-items: center;
		gap: 0.43rem;
		border: 1px solid transparent;
		border-radius: 0.73rem;
		padding: 0 0.71rem;
		font-size: 0.8rem;
		font-weight: 690;
	}
	.hero-action:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 3px;
	}
	.hero-action-primary {
		background: var(--accent);
		color: var(--accent-ink);
	}
	.hero-action-primary:hover {
		background: var(--accent-strong);
	}
	.native-feature-art {
		width: 100%;
		aspect-ratio: 1/1;
		display: grid;
		place-items: center;
		position: relative;
		overflow: visible;
		isolation: isolate;
	}
	.native-feature-art .stack-cover {
		position: absolute;
		width: 72%;
		height: auto;
		aspect-ratio: 1/1;
		object-fit: cover;
		display: block;
		top: 14%;
		border-radius: 0.48rem;
		box-shadow: 0 0.38rem 0.73rem color-mix(in srgb, var(--ink) 23%, transparent);
	}
	.native-feature-art .stack-cover-0 {
		left: 14%;
		z-index: 3;
	}
	.native-feature-art .stack-cover-1 {
		left: 5%;
		rotate: -11deg;
		z-index: 1;
	}
	.native-feature-art .stack-cover-2 {
		left: 23%;
		rotate: 11deg;
		z-index: 2;
	}
	@media (prefers-reduced-motion: no-preference) {
		.native-feature-art:not(.single-cover) .stack-cover {
			transition:
				translate 275ms cubic-bezier(0.2, 0.72, 0.26, 1),
				rotate 275ms cubic-bezier(0.2, 0.72, 0.26, 1);
		}
		.native-feature-art:not(.single-cover):hover .stack-cover-0,
		.native-feature:has(.hero-action:focus-visible)
			.native-feature-art:not(.single-cover)
			.stack-cover-0 {
			translate: 0 -5%;
		}
		.native-feature-art:not(.single-cover):hover .stack-cover-1,
		.native-feature:has(.hero-action:focus-visible)
			.native-feature-art:not(.single-cover)
			.stack-cover-1 {
			translate: -6% 3%;
			rotate: -18deg;
		}
		.native-feature-art:not(.single-cover):hover .stack-cover-2,
		.native-feature:has(.hero-action:focus-visible)
			.native-feature-art:not(.single-cover)
			.stack-cover-2 {
			translate: 6% 3%;
			rotate: 18deg;
		}
	}
	.native-feature-art.single-cover .stack-cover-0 {
		width: 87%;
		left: 6.5%;
		top: 6.5%;
	}
	.native-art-fallback {
		height: 74%;
		width: 74%;
		display: grid;
		place-items: center;
		color: #95f4d6;
		background: linear-gradient(150deg, #1d374a, #24504f);
		border-radius: 0.58rem;
		border: 1px solid #95f4d64a;
	}
	.native-resume-row {
		display: flex;
		align-items: center;
		gap: 0.45rem 0.66rem;
		min-height: 56px;
		padding: 0.42rem 0.62rem;
		background: color-mix(in srgb, var(--native-mint-low) 31%, var(--native-body));
		border: 1px solid color-mix(in srgb, var(--native-outline) 54%, transparent);
		border-radius: 0.64rem;
		min-width: 0;
	}
	.native-resume-art {
		width: 38px;
		aspect-ratio: 1/1;
		display: grid;
		place-items: center;
		flex-shrink: 0;
		border-radius: 0.32rem;
		overflow: hidden;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.native-resume-art img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.native-resume-info {
		min-width: 0;
		flex: 1;
	}
	.native-resume-kicker {
		color: var(--native-mint);
		font-size: 0.64rem;
		font-weight: 650;
		line-height: 1.04;
		margin-bottom: 0.16rem;
	}
	.native-resume-title {
		color: var(--native-copy);
		font-size: 0.8rem;
		font-weight: 650;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		line-height: 1.17;
	}
	.native-resume-title span {
		font-weight: 490;
		opacity: 0.72;
	}
	.native-resume-position {
		font-size: 0.72rem;
		color: var(--native-copy);
		opacity: 0.74;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.native-resume-button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.35rem;
		min-height: 35px;
		padding: 0 0.53rem;
		border-radius: 0.47rem;
		color: var(--native-on-mint);
		background: var(--native-mint-low);
		font-size: 0.73rem;
		font-weight: 690;
		white-space: nowrap;
	}
	.native-resume-button:hover {
		background: var(--native-mint);
		color: var(--native-body);
	}
	.native-resume-button:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 3px;
	}
	@media (min-width: 640px) {
		.native-feature {
			min-height: 155px;
			grid-template-columns: minmax(0, 1fr) clamp(96px, 19%, 133px);
		}
		.native-feature-art {
			margin-right: 0.25rem;
		}
	}
	@media (max-width: 639px) {
		.native-resume-row {
			gap: 0.32rem;
			padding: 0.36rem 0.42rem;
		}
		.native-resume-art {
			width: 30px;
		}
		.native-resume-title {
			font-size: 0.72rem;
		}
		.native-resume-position {
			font-size: 0.59rem;
		}
		.native-resume-button {
			font-size: 0.65rem;
			min-height: 34px;
			padding-inline: 0.35rem;
		}
		.native-feature-art .stack-cover {
			border-radius: 0.34rem;
		}
	}
	@media (max-width: 385px) {
		.native-resume-title span {
			display: none;
		}
	}
	.native-quick {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		border-block: 1px solid color-mix(in srgb, var(--native-outline) 54%, transparent);
		gap: 0;
		align-items: stretch;
	}
	.native-quick a {
		display: flex;
		align-items: center;
		justify-content: center;
		min-width: 0;
		gap: 0.45rem;
		color: var(--native-copy);
		min-height: 42px;
		padding: 0.32rem 0.3rem;
		font-size: 0.8rem;
		font-weight: 635;
		border-inline-end: 1px solid color-mix(in srgb, var(--native-outline) 42%, transparent);
		border-radius: 0;
		transition:
			background 0.16s,
			color 0.16s;
	}
	.native-quick a:last-child {
		border-inline-end: 0;
	}
	.native-quick a :global(svg) {
		color: var(--native-mint);
		flex-shrink: 0;
	}
	.native-quick a:hover {
		background: color-mix(in srgb, var(--native-mint) 7%, var(--native-body));
		color: var(--native-mint);
	}
	.native-quick a:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: -3px;
		border-radius: 0.25rem;
	}
	.native-home-shelf {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 15px;
		margin-top: 12px;
	}
	.native-shelf-title {
		font-size: 1.23rem;
		letter-spacing: -0.02em;
		font-weight: 650;
	}
	.native-shelf-link {
		color: var(--native-mint) !important;
	}
	.native-podcast-card:hover {
		transform: none;
		box-shadow: inherit;
		border-color: var(--line);
	}
	.native-podcast-card:hover img {
		transform: none;
	}
	.native-podcast-cover {
		display: grid;
		place-items: center;
		width: 100%;
		height: 100%;
		color: var(--native-on-mint);
		background: radial-gradient(
			circle at 54% 37%,
			var(--native-mint-low),
			color-mix(in srgb, var(--native-mint-low) 43%, var(--native-body))
		);
	}
	@media (max-width: 639px) {
		.native-home {
			gap: 13px;
		}
		.native-heading {
			margin: 0 0 7px;
		}
		.native-heading h1 {
			font-size: 2rem;
			font-weight: 500;
			letter-spacing: -0.04em;
		}
		.native-kicker {
			display: block;
			color: var(--native-mint);
			font-size: 0.87rem;
			margin-bottom: 4px;
		}
		.native-feature {
			min-height: 137px;
			padding: 0.81rem;
			grid-template-columns: minmax(0, 1fr) clamp(71px, 27%, 98px);
			gap: 0.65rem;
			border-radius: 0.95rem;
		}
		.native-feature h2 {
			font-size: clamp(1.18rem, 5.6vw, 1.56rem);
			font-weight: 585;
		}
		.native-feature-kicker {
			font-size: 0.64rem;
			margin-bottom: 0.3rem;
		}
		.native-feature-author {
			font-size: 0.7rem;
			margin-top: 0.16rem;
		}
		.native-feature-actions {
			margin-top: 0.49rem;
			gap: 0.21rem 0.4rem;
		}
		.hero-action {
			font-size: 0.72rem;
			min-height: 37px;
			padding: 0 0.53rem;
		}

		.native-quick a {
			font-size: 0.72rem;
			gap: 0.28rem;
			min-height: 43px;
		}
		.native-quick a :global(svg) {
			width: 14px;
			height: 14px;
		}
		.native-home-shelf {
			grid-auto-flow: column;
			grid-auto-columns: minmax(113px, 38%);
			grid-template-columns: none;
			gap: 11px;
			overflow: auto;
			scrollbar-width: none;
			margin-top: 10px;
		}
		.native-shelf-title {
			font-size: 1.19rem;
			font-weight: 550;
		}
	}
	@media (max-width: 405px) {
		.native-quick {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.native-quick a {
			font-size: 0.77rem;
			justify-content: flex-start;
			padding-inline: 0.63rem;
		}
		.native-quick a:nth-child(even) {
			border-inline-end: 0;
		}
		.native-quick a:nth-child(-n + 2) {
			border-bottom: 1px solid color-mix(in srgb, var(--native-outline) 42%, transparent);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.native-quick a {
			transition: none;
		}
	}

	/* Match the Play circle: card padding + cover inset + difference in radii. */
	.native-album-shelf :global(.album-card > .absolute) {
		right: calc(0.75rem + 0.75rem + (2.35rem - 2rem) / 2);
	}
	@media (hover: hover) and (pointer: fine) {
		.native-album-shelf :global(.album-card > .absolute) {
			opacity: 0;
			pointer-events: none;
		}
		.native-album-shelf :global(.album-card:hover > .absolute),
		.native-album-shelf :global(.album-card:focus-within > .absolute),
		.native-album-shelf :global(.album-card > .absolute:has(button[aria-expanded='true'])) {
			opacity: 1;
			pointer-events: auto;
		}
	}
	@media (hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference) {
		.native-album-shelf :global(.album-card > .absolute) {
			transition: opacity 130ms ease;
		}
	}
	@media (max-width: 600px),
		(max-width: 950px) and (max-height: 520px) and (hover: none) and (pointer: coarse) {
		.native-album-shelf :global(.album-card > .absolute) {
			display: none;
		}
	}
	.native-podcast-media {
		isolation: isolate;
	}
	.native-podcast-cover-link {
		display: block;
		width: 100%;
		height: 100%;
	}
	.native-podcast-cover-link:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: -3px;
		border-radius: inherit;
	}
	.native-podcast-card .native-podcast-actions {
		position: absolute;
		top: 1rem;
		right: calc(0.75rem + 0.75rem + (2.35rem - 2rem) / 2);
		z-index: 10;
		border-radius: 999px;
		background: color-mix(in srgb, var(--surface) 85%, transparent);
		backdrop-filter: blur(4px);
	}
	.native-podcast-card .native-podcast-play {
		pointer-events: none;
	}
	.native-podcast-card:hover .native-podcast-play,
	.native-podcast-card:focus-within .native-podcast-play {
		pointer-events: auto;
	}
	.native-podcast-play:focus-visible {
		outline: 2px solid currentColor;
		outline-offset: -4px;
	}
	@media (hover: hover) and (pointer: fine) {
		.native-podcast-actions {
			opacity: 0;
			pointer-events: none;
		}
		.native-podcast-card:hover .native-podcast-actions,
		.native-podcast-card:focus-within .native-podcast-actions,
		.native-podcast-actions:has(:global(button[aria-expanded='true'])) {
			opacity: 1;
			pointer-events: auto;
		}
	}
	@media (hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference) {
		.native-podcast-actions {
			transition: opacity 130ms ease;
		}
	}
	@media (hover: none), (pointer: coarse), (max-width: 600px) {
		.native-podcast-card .native-podcast-play {
			opacity: 1;
			transform: none;
			pointer-events: auto;
		}
	}
	@media (max-width: 600px),
		(max-width: 950px) and (max-height: 520px) and (hover: none) and (pointer: coarse) {
		.native-podcast-card .native-podcast-actions {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.native-podcast-card .native-podcast-play {
			transition: none;
		}
	}
</style>
