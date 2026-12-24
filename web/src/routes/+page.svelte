<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { Disc3, LoaderCircle, Pause, Play, Podcast as PodcastIcon } from '@lucide/svelte';
	import AlbumCard from '#lib/components/AlbumCard.svelte';
	import PlaylistCover from '#lib/components/PlaylistCover.svelte';
	import ResumeFromDevice from '#lib/components/ResumeFromDevice.svelte';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	import {
		getAlbums,
		getHistory,
		getHomePodcasts,
		getPlaylist,
		getPlaylists,
		trackCoverUrl,
		type Album,
		type HomePodcastEpisode,
		type Playlist,
		type Track
	} from '#lib/api/client.js';
	import { formatTime } from '#lib/format.js';
	import { homePlayback } from '#lib/home-listening.js';
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { player } from '#lib/player.svelte.js';
	import { dayLabel, lengthLabel } from '#lib/relative-time.js';

	const access = useAcquisitionAccess();
	let loading = $state(true);
	let failed = $state(false);
	let albums = $state.raw<Album[]>([]);
	let heard = $state.raw<Track[]>([]);
	let playlists = $state.raw<Playlist[]>([]);
	let shows = $state(0);
	let newEpisodes = $state.raw<HomePodcastEpisode[]>([]);
	let started = $state.raw<HomePodcastEpisode>();
	let devices = $state(0);
	let brokenCovers = $state<Record<string, boolean>>({});
	let listProblem = $state('');
	let lifetime: AbortController | undefined;

	const current = $derived(player.current);
	const duration = $derived(player.trackDuration || (current?.duration_ms ?? 0) / 1000);
	const playback = $derived(
		homePlayback({
			hasTrack: current !== null,
			position: player.currentTime,
			duration,
			error: player.error,
			playing: player.playing,
			playWhenReady: player.playWhenReady
		})
	);
	/** What the reader can go on with: what the player holds, or else the last song heard. */
	const resume = $derived(current ?? heard[0]);
	const progress = $derived(
		duration > 0 ? Math.min(100, (player.currentTime / duration) * 100) : 0
	);
	// The one the player already holds is on the other half.
	const unfinished = $derived(
		started && current?.podcastEpisode?.id !== started.id ? started : undefined
	);
	const empty = $derived(
		!loading &&
			!failed &&
			!resume &&
			albums.length === 0 &&
			playlists.length === 0 &&
			shows === 0 &&
			devices === 0
	);

	onMount(() => {
		lifetime = new AbortController();
		void load();
		return () => lifetime?.abort();
	});

	async function load() {
		const signal = lifetime?.signal;
		if (!signal) return;
		const read = async <T,>(request: Promise<T>, use: (value: T) => void) => {
			const value = await request;
			if (!signal.aborted) use(value);
		};
		const answers = await Promise.allSettled([
			read(getHistory(60, signal), ({ history }) => {
				const seen: string[] = [];
				heard = history
					.map((entry) => entry.track)
					.filter((track) => !seen.includes(track.id) && seen.push(track.id))
					.slice(0, 8);
			}),
			read(getAlbums({ sort: 'recent', limit: 7, signal }), (result) => (albums = result.albums)),
			read(getHomePodcasts(signal), (result) => {
				shows = result.podcasts.length;
				newEpisodes = result.new_episodes;
				started = result.started_episode;
			}),
			read(getPlaylists(signal), (result) => {
				playlists = result.playlists
					.toSorted((a, b) => b.updated_at.localeCompare(a.updated_at))
					.slice(0, 3);
			})
		]);
		if (signal.aborted) return;
		failed = answers.some((answer) => answer.status === 'rejected');
		loading = false;
	}

	function resumeHere() {
		if (current) player.toggle();
		else player.play(heard, 0);
	}

	function playEpisode(episode: HomePodcastEpisode) {
		if (player.current?.podcastEpisode?.id === episode.id && player.playing) {
			player.toggle();
			return;
		}
		const show = episode.podcast_title ?? '';
		void player.playPodcast(
			{
				id: episode.track_id,
				media_kind: 'podcast',
				podcast_id: episode.podcast_id,
				podcast_title: show,
				episode_id: episode.id,
				title: episode.title,
				artist_id: '',
				artist: show,
				album_id: '',
				album: show,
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

	async function playList(id: string) {
		listProblem = '';
		try {
			const { entries } = await getPlaylist(id, lifetime?.signal);
			if (entries.length > 0)
				player.play(
					entries.map((entry) => entry.track),
					0
				);
		} catch {
			if (!lifetime?.signal.aborted) listProblem = tr('collection.openError');
		}
	}

	const joined = (...parts: string[]) => parts.filter(Boolean).join(' · ');
</script>

<svelte:head><title>{tr('home.heading')} · Audiofonyx</title></svelte:head>

{#snippet cover(url: string, podcast = false)}
	{#if url && !brokenCovers[url]}
		<img
			src={url}
			alt=""
			loading="lazy"
			referrerpolicy="no-referrer"
			onerror={() => (brokenCovers[url] = true)}
		/>
	{:else if podcast}
		<PodcastIcon size={18} aria-hidden="true" />
	{:else}
		<Disc3 size={18} aria-hidden="true" />
	{/if}
{/snippet}

{#snippet episodeRow(episode: HomePodcastEpisode, detail: string)}
	{@const playing = player.playing && current?.podcastEpisode?.id === episode.id}
	<div class="ui-line">
		<a href={resolve(`/podcasts?suscripcion=${encodeURIComponent(episode.podcast_id)}`)}>
			<span class="ui-line__cover">{@render cover(episode.image_url ?? '', true)}</span>
			<span class="ui-text">
				<b dir="auto" title={episode.title}>{episode.title}</b>
				<small dir="auto">{detail}</small>
			</span>
		</a>
		<button
			type="button"
			class="ui-icon-button"
			aria-label={tr(playing ? 'home.pauseNamed' : 'home.playNamed', { name: episode.title })}
			onclick={() => playEpisode(episode)}
		>
			{#if playing}
				<Pause size={15} fill="currentColor" aria-hidden="true" />
			{:else}
				<Play size={15} fill="currentColor" aria-hidden="true" />
			{/if}
		</button>
	</div>
{/snippet}

<div class="ui-page">
	<header class="ui-heading"><h1>{tr('home.heading')}</h1></header>

	{#if failed}
		<div class="ui-alert" role="alert">
			<p>{tr('home.loadError')}</p>
			<button type="button" class="ui-button ui-button--small" onclick={() => void load()}>
				{tr('library.retry')}
			</button>
		</div>
	{/if}

	{#if empty}
		<section class="ui-sheet ui-empty">
			<b>{tr('home.emptyTitle')}</b>
			<p>{tr(access.admin ? 'home.emptyHelp' : 'library.emptyListener')}</p>
			<div>
				{#if access.admin}
					<a class="ui-button" href={resolve('/settings?seccion=biblioteca')}>
						{tr('settings.add')}
					</a>
				{/if}
				<a class="ui-button ui-button--main" href={resolve('/discover')}>{tr('home.toDiscover')}</a>
			</div>
		</section>
	{/if}

	<section
		class="ui-sheet go"
		class:go--single={!resume || (devices === 0 && !unfinished)}
		hidden={!resume && devices === 0 && !unfinished}
		aria-label={tr('home.keepListening')}
	>
		{#if resume}
			{@const art = resume.has_cover ? trackCoverUrl(resume.id, 400) : ''}
			<div class="now">
				<span class="ui-line__cover now-cover">
					{@render cover(art, Boolean(current?.podcastEpisode))}
				</span>
				<div class="now-body">
					<div class="ui-text">
						<small class="now-kicker">
							{tr(playback === 'playing' ? 'player.playing' : 'home.keepListening')}
						</small>
						<b dir="auto" class="now-title" title={resume.title}>{resume.title}</b>
						<small dir="auto">
							{joined(resume.artist, resume.album === resume.artist ? '' : resume.album)}
						</small>
					</div>
					{#if current}
						<div class="now-time" dir="ltr">
							<span>{formatTime(player.currentTime)}</span>
							<span class="now-bar" aria-hidden="true" style:--seek={`${progress}%`}></span>
							<span>{formatTime(duration)}</span>
						</div>
					{/if}
					<div class="ui-end">
						<button type="button" class="ui-button ui-button--main" onclick={resumeHere}>
							{#if playback === 'loading'}
								<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
								{tr('player.pause')}
							{:else if playback === 'playing'}
								<Pause size={15} fill="currentColor" aria-hidden="true" />
								{tr('player.pause')}
							{:else}
								<Play size={15} fill="currentColor" aria-hidden="true" />
								{tr(playback === 'paused' ? 'home.resume' : 'player.play')}
							{/if}
						</button>
					</div>
				</div>
			</div>
		{/if}
		<div class="others" hidden={devices === 0 && !unfinished}>
			{#if unfinished}
				{@render episodeRow(
					unfinished,
					joined(
						unfinished.podcast_title ?? '',
						unfinished.duration_ms > 0
							? tr('home.left', {
									time: lengthLabel(
										unfinished.duration_ms - (unfinished.position_ms ?? 0),
										locale.language
									)
								})
							: ''
					)
				)}
			{/if}
			<ResumeFromDevice limit={unfinished ? 2 : 3} bind:count={devices} />
		</div>
	</section>

	{#if loading}
		<div class="tiles" aria-hidden="true">
			{#each [0, 1, 2, 3, 4, 5, 6, 7] as skeleton (skeleton)}
				<div class="tile tile--loading motion-safe:animate-pulse"></div>
			{/each}
		</div>
		<p class="sr-only" role="status">{tr('home.loadingAlbums')}</p>
	{/if}

	{#if heard.length > 0}
		<section aria-labelledby="home-heard">
			<div class="ui-section-head">
				<h2 id="home-heard">{tr('home.heard')}</h2>
				<a class="ui-link" href={resolve('/collection?vista=historial')}>{tr('home.seeHistory')}</a>
			</div>
			<ul class="tiles">
				{#each heard as track, index (track.id)}
					<li class="tile">
						<a href={resolve('/library/albums/[id]', { id: track.album_id })}>
							<span class="ui-line__cover">
								{@render cover(track.has_cover ? trackCoverUrl(track.id, 200) : '')}
							</span>
							<span class="ui-text">
								<b dir="auto" title={track.title}>{track.title}</b>
								<small dir="auto">{joined(track.artist, track.album)}</small>
							</span>
						</a>
						<button
							type="button"
							class="tile-play"
							aria-label={tr('collection.playTrack', { title: track.title, artist: track.artist })}
							onclick={() => player.play(heard, index)}
						>
							<Play size={15} fill="currentColor" aria-hidden="true" />
						</button>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if albums.length > 0}
		<section aria-labelledby="home-added">
			<div class="ui-section-head">
				<h2 id="home-added">{tr('home.added')}</h2>
				<a class="ui-link" href={resolve('/library?vista=albums')}>{tr('home.seeAlbums')}</a>
			</div>
			<div class="albums">
				{#each albums as album (album.id)}
					<AlbumCard {album} onRemoved={() => void load()} />
				{/each}
			</div>
		</section>
	{/if}

	{#if !loading && !empty}
		<div class="halves">
			<section aria-labelledby="home-episodes">
				<div class="ui-section-head">
					<h2 id="home-episodes">{tr('home.newEpisodes')}</h2>
					<a class="ui-link" href={resolve('/podcasts')}>{tr('serverInfo.toPodcasts')}</a>
				</div>
				<div class="ui-sheet lines">
					{#each newEpisodes as episode (episode.id)}
						{@render episodeRow(
							episode,
							joined(
								episode.podcast_title ?? '',
								episode.published_at ? dayLabel(episode.published_at, locale.language) : '',
								episode.duration_ms > 0 ? lengthLabel(episode.duration_ms, locale.language) : ''
							)
						)}
					{:else}
						<p>
							{tr(
								failed
									? 'serverInfo.unavailable'
									: shows > 0
										? 'home.episodesEmpty'
										: 'home.showEmpty'
							)}
						</p>
					{/each}
				</div>
			</section>
			<section aria-labelledby="home-lists">
				<div class="ui-section-head">
					<h2 id="home-lists">{tr('collection.inventory')}</h2>
					<a class="ui-link" href={resolve('/collection')}>{tr('home.seeLists')}</a>
				</div>
				<div class="ui-sheet lines">
					{#each playlists as playlist (playlist.id)}
						<div class="ui-line">
							<a href={resolve(`/collection?playlist=${encodeURIComponent(playlist.id)}`)}>
								<span class="ui-line__cover">
									<PlaylistCover trackIds={playlist.cover_track_ids ?? []} />
								</span>
								<span class="ui-text">
									<b dir="auto" title={playlist.name}>{playlist.name}</b>
									<small>
										{joined(
											pluralMessage(playlist.track_count, 'shared.songOne', 'shared.songMany'),
											playlist.duration_ms > 0
												? lengthLabel(playlist.duration_ms, locale.language)
												: ''
										)}
									</small>
								</span>
							</a>
							{#if playlist.track_count > 0}
								<button
									type="button"
									class="ui-icon-button"
									aria-label={tr('home.playNamed', { name: playlist.name })}
									onclick={() => void playList(playlist.id)}
								>
									<Play size={15} fill="currentColor" aria-hidden="true" />
								</button>
							{/if}
						</div>
					{:else}
						<p>{tr(failed ? 'serverInfo.unavailable' : 'collection.empty')}</p>
					{/each}
					{#if listProblem}<p class="text-danger" role="alert">{listProblem}</p>{/if}
				</div>
			</section>
		</div>
	{/if}
</div>

<style>
	[hidden] {
		display: none !important;
	}
	.go {
		display: grid;
		grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr);
	}
	.go--single {
		grid-template-columns: minmax(0, 1fr);
	}
	.now {
		display: flex;
		align-items: center;
		gap: 1.25rem;
		min-width: 0;
		padding: 1.125rem;
	}
	.now-cover {
		width: 7.75rem;
		height: 7.75rem;
		border-radius: 0.75rem;
	}
	.now-body {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: 0.75rem;
		min-width: 0;
	}
	.now-body .now-kicker {
		margin-bottom: 0.2rem;
		color: var(--native-mint);
		font-weight: 550;
	}
	.now-body .now-title {
		font-size: 1.375rem;
		letter-spacing: -0.03em;
		line-height: 1.25;
	}
	.now-time {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		color: var(--muted);
		font-size: 0.78rem;
		font-variant-numeric: tabular-nums;
	}
	/* The bar of the player, only to look at. */
	.now-bar {
		position: relative;
		flex: 1;
		min-width: 3.75rem;
		height: 10px;
		border-radius: 5px;
		background: linear-gradient(
			90deg,
			var(--accent) calc(var(--seek) - 6px),
			transparent calc(var(--seek) - 6px) calc(var(--seek) + 6px),
			var(--line-strong) calc(var(--seek) + 6px)
		);
	}
	.now-bar::after {
		position: absolute;
		inset-block: -6px;
		left: calc(var(--seek) - 2px);
		width: 4px;
		border-radius: 3px;
		background: var(--accent);
		content: '';
	}
	.others {
		display: grid;
		align-content: center;
		min-width: 0;
		padding: 0.5rem;
		border-inline-start: 1px solid var(--line);
	}
	.go--single .others {
		border: 0;
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 0.45rem;
	}
	.tile {
		position: relative;
		min-width: 0;
		border: 1px solid var(--line);
		border-radius: 0.6875rem;
		background: var(--surface);
		font-size: 0.845rem;
	}
	.tile:hover {
		border-color: var(--line-strong);
		background: var(--surface-raised);
	}
	.tile--loading {
		height: 3.9rem;
	}
	.tile a {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		padding: 0.5rem 0.56rem;
		border-radius: inherit;
	}
	.tile small {
		font-size: 0.75rem;
	}
	.tile-play {
		position: absolute;
		inset-block-start: calc(50% - 1rem);
		inset-inline-end: 0.56rem;
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		border-radius: 0.5625rem;
		background: var(--accent);
		color: var(--accent-ink);
	}
	:is(.tile a, .tile-play):focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	@media (hover: hover) and (pointer: fine) {
		.tile-play {
			opacity: 0;
			transition: opacity 140ms ease;
		}
		.tile:is(:hover, :focus-within) .tile-play {
			opacity: 1;
		}
	}
	@media (hover: none), (pointer: coarse) {
		.tile a {
			padding-inline-end: 3rem;
		}
	}
	.albums {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: 0.625rem;
	}
	.halves {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1.375rem;
	}
	.lines {
		padding: 0.375rem;
	}
	.lines > p {
		padding: 0.75rem 0.625rem;
		color: var(--muted);
		font-size: 0.84rem;
	}
	@container (max-width: 1000px) {
		.tiles {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.albums {
			grid-template-columns: repeat(6, minmax(0, 1fr));
		}
		.tiles > :nth-child(n + 7),
		.albums > :global(:nth-child(n + 7)) {
			display: none;
		}
	}
	@container (max-width: 820px) {
		.go,
		.halves {
			grid-template-columns: minmax(0, 1fr);
		}
		.others {
			border: 0;
			border-top: 1px solid var(--line);
		}
		.tiles {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.albums {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.albums > :global(:nth-child(n + 5)) {
			display: none;
		}
	}
	@container (max-width: 600px) {
		.now {
			align-items: flex-start;
			gap: 0.875rem;
			padding: 0.875rem;
		}
		.now-cover {
			width: 5.25rem;
			height: 5.25rem;
		}
		.now-body .now-title {
			font-size: 1.125rem;
		}
		.now .ui-button {
			width: 100%;
		}
		.tiles {
			grid-template-columns: minmax(0, 1fr);
		}
		.tiles > :nth-child(n + 5) {
			display: none;
		}
		.albums {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
