<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { tick, untrack } from 'svelte';
	import NowPlaying from '#lib/components/NowPlaying.svelte';
	import {
		BookOpen,
		ChevronDown,
		ChevronUp,
		ListMusic,
		Music2,
		LoaderCircle,
		Pause,
		Play,
		Repeat,
		Repeat1,
		Shuffle,
		SkipBack,
		SkipForward,
		Trash2,
		Volume2,
		VolumeX,
		X
	} from '@lucide/svelte';
	import { getTrackLyrics, streamUrl, trackCoverUrl, type TrackLyrics } from '#lib/api/client.js';
	import { formatTime } from '#lib/format.js';
	import { activeLineIndex, parseLrc } from '#lib/lrc.js';
	import { lyricsRevision } from '#lib/lyrics-revision.svelte.js';
	import { player } from '#lib/player.svelte.js';
	import {
		hasCurrentMetadata,
		pausedFromOutside,
		reloadFailedMedia,
		restoreMediaPosition
	} from '#lib/player-persistence.js';
	import { PersonalPlaybackSync } from '#lib/personal-playback.js';
	import { ListenMeter, ListenOutbox } from '#lib/qualified-listens.js';

	let audio: HTMLAudioElement | undefined = $state();
	let loadedId: string | null = null;
	let loadedMedia: HTMLAudioElement | null = null;
	let lastRequest = -1;
	let listenMeter = new ListenMeter();
	let listens: ListenOutbox | undefined;
	let listenAccount: string | null = null;
	let pendingRestore: number | null = null;

	let current = $derived(player.current);
	let podcast = $derived(current?.media_kind === 'podcast' || !!current?.podcastEpisode);
	let podcastSpeed = $state(1);
	let expanded = $state(false);
	let expandedTab = $state<'cover' | 'lyrics' | 'queue'>('cover');
	let expandButton: HTMLButtonElement | undefined = $state();
	let queueOpen = $state(false);
	let lyricsOpen = $state(false);
	let showLyrics = $derived(!podcast && (lyricsOpen || (expanded && expandedTab === 'lyrics')));
	let lyrics = $state<TrackLyrics | null>(null);
	let lyricsLoading = $state(false);
	let syncedLines = $derived(lyrics?.synced_lyrics ? parseLrc(lyrics.synced_lyrics) : []);
	let activeLine = $derived(
		syncedLines.length > 0 ? activeLineIndex(syncedLines, player.currentTime) : -1
	);
	let lastScrolledLine = -1;
	let lyricSize = $state(1);
	let lyricTextClass = $derived(
		lyricSize === 0 ? 'text-sm' : lyricSize === 2 ? 'text-lg' : 'text-base'
	);
	let coverFailed = $state(false);
	let coverTrackId = $state<string | null>(null);
	let duration = $derived(
		player.trackDuration > 0 ? player.trackDuration : (current?.duration_ms ?? 0) / 1000
	);
	let progress = $derived(duration > 0 ? Math.min(player.currentTime, duration) : 0);
	let progressPercent = $derived(duration > 0 ? (progress / duration) * 100 : 0);

	$effect(() => {
		if (!current) {
			queueOpen = false;
			lyricsOpen = false;
			expanded = false;
		}
	});
	$effect(() => {
		if (podcast && expandedTab === 'lyrics') expandedTab = 'cover';
	});

	$effect(() => {
		const track = current;
		if (!track) {
			coverTrackId = null;
			coverFailed = false;
			return;
		}
		if (coverTrackId !== track.id) {
			coverTrackId = track.id;
			coverFailed = false;
		}
	});

	$effect(() => {
		if (!audio) return;
		audio.volume = player.volume;
		audio.muted = player.muted;
		const rate = podcast ? podcastSpeed : 1;
		// Loading the next source goes back to the default speed.
		audio.defaultPlaybackRate = rate;
		audio.playbackRate = rate;
	});

	let remote = $state.raw<PersonalPlaybackSync>();
	let adoptedQueue: typeof player.importedQueue = null;
	let waitingForDevicePlay = false;
	let remoteBucket = $derived(Math.floor(player.currentTime / 10));
	$effect(() => {
		const account = player.accountId;
		if (!account) {
			remote = undefined;
			return;
		}
		const scoped = new PersonalPlaybackSync(account);
		adoptedQueue = null;
		waitingForDevicePlay = false;
		remote = scoped;
		return () => scoped.close();
	});

	$effect(() => {
		const account = player.accountId;
		const instance = player.serverInstanceId;
		if (!account || !instance) return;
		const outbox = new ListenOutbox(
			account,
			instance,
			() => player.accountId === account && player.serverInstanceId === instance
		);
		listens = outbox;
		const replay = () => void outbox.flush();
		window.addEventListener('online', replay);
		window.addEventListener('focus', replay);
		replay();
		return () => {
			window.removeEventListener('online', replay);
			window.removeEventListener('focus', replay);
			outbox.close();
			if (listens === outbox) listens = undefined;
		};
	});

	function checkpointRemote(completed = false, explicitClear = false) {
		const scoped = remote;
		if (!scoped || !player.accountId || scoped.accountId !== player.accountId) return;
		const imported = player.importedQueue;
		if (imported && imported !== adoptedQueue) {
			scoped.adoptCopiedQueue(imported.state);
			adoptedQueue = imported;
			waitingForDevicePlay = true;
		}
		if (waitingForDevicePlay) {
			if (!explicitClear && imported?.request === player.playRequest && !player.playWhenReady)
				return;
			waitingForDevicePlay = false;
		}

		const position = Math.max(0, Math.round(player.currentTime * 1000));
		const track = player.current;
		if (track && !player.playRequest) return;
		if (track || scoped.hasQueue || explicitClear) {
			scoped.queue({
				trackIds: player.queue.map((entry) => entry.id),
				currentId: track?.id ?? '',
				currentIndex: track ? player.index : null,
				playing: player.playing,
				position
			});
		}
		const episode = track?.podcastEpisode;
		if (
			episode?.accountId === player.accountId &&
			episode.id &&
			(completed || !player.podcastCompleted)
		) {
			scoped.episode(episode.id, position, completed);
		}
	}

	$effect(() => {
		void remote;
		void remoteBucket;
		void player.current;
		void player.playRequest;
		void player.playing;
		void player.importedQueue;
		void player.playWhenReady;
		void player.queue.map((entry) => entry.id);
		untrack(checkpointRemote);
	});

	function clearQueue() {
		player.clear();
		checkpointRemote(false, true);
	}

	let checkpointSecond = $derived(Math.floor(player.currentTime));
	$effect(() => {
		void checkpointSecond;
		// Track queue and preferences, and checkpoint position once a second.
		player.persist(untrack(() => player.currentTime));
	});

	$effect(() => {
		void lyricsRevision.value;
		const trackId = current?.id;
		const accountId = player.accountId;
		if (!trackId || !accountId || !showLyrics) return;
		const controller = new AbortController();
		lyrics = null;
		lyricsLoading = true;
		lastScrolledLine = -1;
		void getTrackLyrics(trackId, controller.signal)
			.then((loaded) => {
				if (
					!controller.signal.aborted &&
					player.current?.id === trackId &&
					player.accountId === accountId
				)
					lyrics = loaded;
			})
			.catch(() => {})
			.finally(() => {
				if (!controller.signal.aborted) lyricsLoading = false;
			});
		return () => controller.abort();
	});

	$effect(() => {
		if (!showLyrics || activeLine < 0 || lastScrolledLine === activeLine || lyricsLoading) return;
		const index = activeLine;
		void tick().then(() => {
			if (!showLyrics || activeLine !== index) return;
			const line = document.getElementById(`lyric-${index}`);
			const scroller = line?.closest<HTMLElement>('[data-lyrics-scroll]');
			if (!line || !scroller) return;
			lastScrolledLine = index;
			const offset = line.getBoundingClientRect().top - scroller.getBoundingClientRect().top;
			scroller.scrollTo({
				top: scroller.scrollTop + offset - (scroller.clientHeight - line.clientHeight) / 2,
				behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches
					? 'instant'
					: 'smooth'
			});
		});
	});

	$effect(() => {
		const media = audio;
		const track = current;
		if (!media || !track) {
			const previous = loadedMedia;
			loadedId = null;
			loadedMedia = null;
			lastRequest = -1;
			listenMeter = new ListenMeter();
			listenAccount = null;
			pendingRestore = null;
			if (previous && !previous.paused) previous.pause();
			return;
		}

		const newTrack = loadedId !== track.id || loadedMedia !== media;
		const newRequest = lastRequest !== player.playRequest;
		if (!newTrack && media.error && player.playWhenReady) {
			pendingRestore = reloadFailedMedia(
				media,
				untrack(() => player.currentTime)
			);
		}
		if (newTrack || newRequest) {
			loadedId = track.id;
			loadedMedia = media;
			lastRequest = player.playRequest;
			listenMeter = new ListenMeter();
			listenAccount = player.accountId;
			if (newTrack) {
				player.playing = false;
				player.buffering = player.playWhenReady;
				const position = untrack(() => player.currentTime);
				pendingRestore = position > 0 ? position : null;
				// The HTML media default start position also covers a play
				// click that happens before metadata arrives.
				if (pendingRestore !== null) media.currentTime = pendingRestore;
				player.trackDuration = 0;
				player.error = null;
			} else if (newRequest) {
				const position = untrack(() => player.currentTime);
				const restored = restoreMediaPosition(media, position);
				pendingRestore = restored === null && position > 0 ? position : null;
				if (restored === null) media.currentTime = position;
				player.currentTime = restored ?? position;
			}
		}

		if (player.playWhenReady) {
			if (media.paused) {
				const requested = lastRequest;
				media.play().catch((cause) => {
					if (!isRequestedSource(media) || requested !== lastRequest) return;
					// Paused or reloaded before the sound started; nothing went wrong.
					if (cause instanceof DOMException && cause.name === 'AbortError') return;
					player.playWhenReady = false;
					player.buffering = false;
					player.error = tr('player.trackPlayError');
				});
			}
		} else if (!media.paused) {
			media.pause();
		}
	});

	function onPrevious() {
		if (audio && player.currentTime > 3) {
			seekTo(0);
			return;
		}
		player.previous();
	}

	function expand(tab: 'cover' | 'lyrics' | 'queue' = 'cover') {
		if (!current) return;
		queueOpen = false;
		lyricsOpen = false;
		expandedTab = tab;
		expanded = true;
	}

	function changeExpandedTab(tab: 'cover' | 'lyrics' | 'queue') {
		expandedTab = tab;
	}

	function collapse() {
		expanded = false;
		void tick().then(() => expandButton?.focus({ preventScroll: true }));
	}

	function onSeek(event: Event) {
		seekTo(Number((event.currentTarget as HTMLInputElement).value));
	}

	function seekTo(seconds: number) {
		if (!Number.isFinite(seconds)) return;
		seconds = Math.max(0, duration > 0 ? Math.min(seconds, duration) : seconds);
		listenMeter.breakSegment();
		player.notePodcastSeek();
		if (audio && isRequestedSource(audio) && hasCurrentMetadata(audio)) {
			pendingRestore = null;
			audio.currentTime = seconds;
		} else {
			pendingRestore = seconds;
		}
		player.currentTime = seconds;
		player.persist();
		checkpointRemote();
	}

	function isRequestedSource(media: HTMLAudioElement): boolean {
		return (
			media === audio &&
			media === loadedMedia &&
			loadedId === player.current?.id &&
			lastRequest === player.playRequest
		);
	}

	function onLoadedMetadata(event: Event) {
		const media = event.currentTarget as HTMLAudioElement;
		if (!isRequestedSource(media) || pendingRestore === null) return;
		const position = restoreMediaPosition(media, pendingRestore);
		if (position === null) return;
		pendingRestore = null;
		player.currentTime = position;
	}

	function onTimeUpdate(event: Event) {
		const media = event.currentTarget as HTMLAudioElement;
		if (pendingRestore === null && isRequestedSource(media) && hasCurrentMetadata(media)) {
			player.currentTime = media.currentTime;
			if (!media.paused && !media.seeking && player.playing) sampleListen(media);
		}
	}

	function onDurationChange(event: Event) {
		const media = event.currentTarget as HTMLAudioElement;
		if (isRequestedSource(media) && hasCurrentMetadata(media) && Number.isFinite(media.duration)) {
			player.trackDuration = media.duration;
		}
	}

	function onPause(event: Event) {
		const media = event.currentTarget as HTMLAudioElement;
		if (!isRequestedSource(media)) return;
		if (player.playing && !media.seeking) sampleListen(media);
		listenMeter.breakSegment();
		if (pausedFromOutside(media)) player.playWhenReady = false;
		player.playing = false;
		player.buffering = false;
		onTimeUpdate(event);
		player.persist();
		checkpointRemote();
	}

	function onEnded(event: Event) {
		if (
			player.accountId &&
			player.playWhenReady &&
			isRequestedSource(event.currentTarget as HTMLAudioElement)
		) {
			sampleListen(event.currentTarget as HTMLAudioElement);
			listenMeter.breakSegment();
			checkpointRemote(true);
			player.ended();
		}
	}

	function onError(event: Event) {
		if (!isRequestedSource(event.currentTarget as HTMLAudioElement)) return;
		listenMeter.breakSegment();
		player.playWhenReady = false;
		player.buffering = false;
		player.playing = false;
		player.error = tr('player.trackLoadError');
	}

	function onBuffer(event: Event) {
		if (!player.playWhenReady || !isRequestedSource(event.currentTarget as HTMLAudioElement))
			return;
		listenMeter.breakSegment();
		player.playing = false;
		player.buffering = true;
	}

	function onPlaying(event: Event) {
		if (
			!player.accountId ||
			!player.playWhenReady ||
			!isRequestedSource(event.currentTarget as HTMLAudioElement)
		)
			return;
		player.playing = true;
		player.buffering = false;
		listenMeter.breakSegment();
		sampleListen(event.currentTarget as HTMLAudioElement);
	}

	function sampleListen(media: HTMLAudioElement) {
		const track = player.current;
		if (
			!track ||
			!listens ||
			listens.account !== listenAccount ||
			listenAccount !== player.accountId ||
			media.seeking ||
			!hasCurrentMetadata(media)
		)
			return;
		const playedMs = listenMeter.sample(
			media.currentTime,
			performance.now(),
			media.playbackRate,
			track.duration_ms
		);
		if (playedMs !== undefined) listens.add(track.id, playedMs);
	}

	$effect(() => {
		const track = current;
		if (!track || !player.accountId || !('mediaSession' in navigator)) return;
		const session = navigator.mediaSession;
		if (typeof MediaMetadata !== 'undefined') {
			session.metadata = new MediaMetadata({
				title: track.title,
				artist: track.artist,
				album: track.album,
				artwork: track.has_cover
					? [{ src: new URL(trackCoverUrl(track.id, 800), location.href).href }]
					: []
			});
		}
		const handlers = {
			play: () => {
				if (!player.playWhenReady) player.toggle();
			},
			pause: () => {
				if (player.playWhenReady) player.toggle();
			},
			previoustrack: onPrevious,
			nexttrack: () => player.next(),
			seekbackward: (details: MediaSessionActionDetails) =>
				seekTo(player.currentTime - (details.seekOffset ?? 15)),
			seekforward: (details: MediaSessionActionDetails) =>
				seekTo(player.currentTime + (details.seekOffset ?? 30)),
			seekto: (details: MediaSessionActionDetails) => {
				if (typeof details.seekTime === 'number') seekTo(details.seekTime);
			}
		} satisfies Partial<Record<MediaSessionAction, MediaSessionActionHandler>>;
		for (const [action, handler] of Object.entries(handlers)) {
			try {
				session.setActionHandler(action as MediaSessionAction, handler);
			} catch {
				/* Optional platform action. */
			}
		}
		return () => {
			session.metadata = null;
			session.playbackState = 'none';
			for (const action of Object.keys(handlers)) {
				try {
					session.setActionHandler(action as MediaSessionAction, null);
				} catch {
					/* Optional platform action. */
				}
			}
			try {
				session.setPositionState();
			} catch {
				/* Optional platform feedback. */
			}
		};
	});

	$effect(() => {
		if (!current || !('mediaSession' in navigator)) return;
		navigator.mediaSession.playbackState = player.playWhenReady ? 'playing' : 'paused';
	});

	$effect(() => {
		if (!current || !('mediaSession' in navigator)) return;
		const length = player.trackDuration;
		const position = Math.min(checkpointSecond, length);
		try {
			if (length > 0 && position >= 0)
				navigator.mediaSession.setPositionState({
					duration: length,
					position,
					playbackRate: podcast ? podcastSpeed : 1
				});
		} catch {
			/* Lock-screen position support varies by browser. */
		}
	});
</script>

<svelte:window onpagehide={() => player.persist()} />

{#snippet controls(large: boolean)}
	<div dir="ltr" class="flex items-center justify-center gap-1 sm:gap-1.5">
		{#if podcast}
			{#if large}
				<select
					aria-label={tr('player.speed')}
					value={podcastSpeed}
					onchange={(event) => (podcastSpeed = Number(event.currentTarget.value))}
					class="min-h-10 rounded-lg border border-line bg-surface px-2 text-sm text-ink"
				>
					{#each [0.75, 1, 1.25, 1.5, 1.75, 2] as rate (rate)}
						<option value={rate}>{rate}×</option>
					{/each}
				</select>
			{/if}
			<button
				type="button"
				class="player-icon text-xs font-semibold"
				aria-label={tr('player.back15')}
				onclick={() => seekTo(progress - 15)}
			>
				−15
			</button>
		{:else}
			<button
				type="button"
				class:player-icon--on={player.shuffle}
				class="player-icon"
				aria-pressed={player.shuffle}
				aria-label={tr('player.shuffle')}
				onclick={() => player.toggleShuffle()}
			>
				<Shuffle size={16} aria-hidden="true" />
			</button>
			<button
				type="button"
				class="player-icon"
				aria-label={tr('player.previous')}
				onclick={onPrevious}
			>
				<SkipBack size={17} aria-hidden="true" />
			</button>
		{/if}
		<button
			type="button"
			class={['player-play mx-1', large && 'size-14']}
			aria-label={tr(player.playWhenReady ? 'player.pause' : 'player.play')}
			onclick={() => player.toggle()}
		>
			{#if player.buffering && player.playWhenReady}
				<LoaderCircle size={20} class="motion-safe:animate-spin" aria-hidden="true" />
			{:else if player.playWhenReady}
				<Pause size={large ? 22 : 17} fill="currentColor" aria-hidden="true" />
			{:else}
				<Play size={large ? 22 : 17} fill="currentColor" aria-hidden="true" />
			{/if}
		</button>
		{#if podcast}
			<button
				type="button"
				class="player-icon text-xs font-semibold"
				aria-label={tr('player.forward30')}
				onclick={() => seekTo(progress + 30)}
			>
				+30
			</button>
		{:else}
			<button
				type="button"
				class="player-icon"
				disabled={player.queue.length <= 1 && player.repeat !== 'all'}
				aria-label={tr('player.next')}
				onclick={() => player.next()}
			>
				<SkipForward size={17} aria-hidden="true" />
			</button>
			<button
				type="button"
				class:player-icon--on={player.repeat !== 'off'}
				class="player-icon"
				aria-label={tr(
					player.repeat === 'one'
						? 'player.repeatOne'
						: player.repeat === 'all'
							? 'player.repeatAll'
							: 'player.repeatOff'
				)}
				onclick={() => player.cycleRepeat()}
			>
				{#if player.repeat === 'one'}<Repeat1 size={16} aria-hidden="true" />{:else}<Repeat
						size={16}
						aria-hidden="true"
					/>{/if}
			</button>
		{/if}
	</div>
	<div dir="ltr" class="mt-1 flex items-center gap-2.5">
		<span class="w-10 text-end font-mono text-[11px] text-muted tabular-nums">
			{formatTime(progress)}
		</span>
		<input
			class={['seek-range', large ? 'min-w-0 flex-1' : 'w-full']}
			type="range"
			min="0"
			max={Math.max(duration, 1)}
			step="0.1"
			value={progress}
			disabled={duration <= 0}
			oninput={onSeek}
			aria-label={tr('player.seek')}
			aria-valuetext={tr('player.position', {
				current: formatTime(progress),
				duration: formatTime(duration)
			})}
			style={`--seek: ${progressPercent}%`}
		/>
		<span class="w-10 font-mono text-[11px] text-muted tabular-nums">{formatTime(duration)}</span>
	</div>
	{#if player.error}<p class="mt-1 text-center text-xs text-danger" role="status">
			{player.error}
		</p>{/if}
{/snippet}

{#snippet queuePanel(large: boolean)}
	<div
		id={large ? undefined : 'player-queue'}
		class={large ? '' : 'player-panel max-h-[70vh] overflow-hidden'}
	>
		<div
			class="flex items-center justify-between gap-3 border-b border-line px-4 py-3.5 sm:px-6 lg:px-8"
		>
			<p class="font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
				{pluralMessage(player.queue.length, 'player.queueOne', 'player.queueMany')}
			</p>
			<button
				type="button"
				onclick={clearQueue}
				class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-[11px] text-muted transition hover:border-danger/40 hover:text-danger"
			>
				<Trash2 size={12} />
				{tr('player.clearQueue')}
			</button>
		</div>
		<ol class={['divide-y divide-line/60', !large && 'max-h-[56vh] overflow-y-auto']}>
			{#each player.queue as track, index (track.id + ':' + index)}
				{@const active = index === player.index}
				<li class={['flex items-center gap-2 px-3 sm:px-5', active ? 'bg-accent/[0.07]' : '']}>
					<button
						type="button"
						onclick={() => {
							player.jump(index);
							if (!large) queueOpen = false;
						}}
						aria-current={active ? 'true' : undefined}
						class="flex min-w-0 flex-1 items-center gap-3 py-2.5 text-start"
					>
						<span class="w-6 shrink-0 text-end font-mono text-[10px] text-faint">
							{String(index + 1).padStart(2, '0')}
						</span>
						<span class="min-w-0 flex-1">
							<span dir="auto" class="block truncate text-sm font-medium text-ink">
								{track.title}
							</span>
							<span dir="auto" class="block truncate text-xs text-muted">{track.artist}</span>
						</span>
						<span class="hidden text-xs text-faint tabular-nums sm:block">
							{formatTime((track.duration_ms || 0) / 1000)}
						</span>
					</button>
					<button
						type="button"
						disabled={index === 0}
						onclick={() => player.moveQueueItem(index, index - 1)}
						aria-label={tr('player.up', { title: track.title })}
						class="grid size-8 shrink-0 place-items-center rounded-full text-faint transition hover:bg-surface-raised hover:text-ink disabled:pointer-events-none disabled:opacity-30"
					>
						<ChevronUp size={14} />
					</button>
					<button
						type="button"
						disabled={index === player.queue.length - 1}
						onclick={() => player.moveQueueItem(index, index + 1)}
						aria-label={tr('player.down', { title: track.title })}
						class="grid size-8 shrink-0 place-items-center rounded-full text-faint transition hover:bg-surface-raised hover:text-ink disabled:pointer-events-none disabled:opacity-30"
					>
						<ChevronDown size={14} />
					</button>
					<button
						type="button"
						onclick={() => player.removeAt(index)}
						aria-label={tr('player.remove', { title: track.title })}
						class="grid size-8 shrink-0 place-items-center rounded-full text-faint transition hover:bg-danger/10 hover:text-danger"
					>
						<X size={14} />
					</button>
				</li>
			{/each}
		</ol>
	</div>
{/snippet}

{#snippet lyricsPanel(large: boolean)}
	<div
		data-lyrics-scroll
		class={[
			'overflow-y-auto p-4 sm:p-6',
			large ? 'max-h-[43dvh]' : 'player-panel max-h-[70vh] lg:px-9'
		]}
	>
		<div class="flex items-center justify-between gap-3">
			<p class="font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
				{tr('player.lyricsTitle', { title: current?.title ?? '' })}
			</p>
			<div class="flex items-center gap-1">
				<button
					type="button"
					onclick={() => (lyricSize = Math.max(0, lyricSize - 1))}
					aria-label={tr('player.smallLyrics')}
					class="player-icon text-xs"
				>
					A−
				</button>
				<button
					type="button"
					onclick={() => (lyricSize = Math.min(2, lyricSize + 1))}
					aria-label={tr('player.largeLyrics')}
					class="player-icon text-sm"
				>
					A+
				</button>
				<button
					type="button"
					onclick={() => {
						if (large) expandedTab = 'cover';
						else lyricsOpen = false;
					}}
					aria-label={tr('player.closeLyrics')}
					class="player-icon"
				>
					<X size={14} />
				</button>
			</div>
		</div>
		<div class="mt-4 max-w-2xl">
			{#if lyricsLoading}
				<p class="text-sm text-muted">{tr('player.loadingLyrics')}</p>
			{:else if syncedLines.length > 0}
				<ol class="space-y-1 pb-2">
					{#each syncedLines as line, index (line.time + '-' + index)}
						<li
							id={`lyric-${index}`}
							class={[
								'rounded-xl border-s-2 px-3 py-1.5 leading-relaxed transition-all duration-300',
								lyricTextClass,
								index === activeLine
									? 'scale-[1.015] border-accent bg-accent/5 font-medium text-ink'
									: index < activeLine
										? 'border-transparent text-faint'
										: 'border-transparent text-muted'
							]}
						>
							{line.text || '♪'}
						</li>
					{/each}
				</ol>
			{:else if lyrics?.plain_lyrics}
				<p class="text-sm leading-relaxed whitespace-pre-line text-ink">
					{lyrics.plain_lyrics}
				</p>
			{:else}
				<p class="text-sm text-muted">{tr('player.noLyrics')}</p>
			{/if}
		</div>
	</div>
{/snippet}

{#if current}
	<div class="player-shell mx-2 mb-2 sm:mx-3 sm:mb-2.5">
		<div class="player-progress" aria-hidden="true">
			<div
				class="player-wave transition-[width] duration-200"
				style={`width: ${progressPercent}%`}
			></div>
		</div>

		{#if queueOpen && !expanded}
			{@render queuePanel(false)}
		{/if}
		{#if lyricsOpen && !expanded}
			{@render lyricsPanel(false)}
		{/if}

		{#key player.accountId}
			<audio
				bind:this={audio}
				src={streamUrl(current.id)}
				preload="metadata"
				class="hidden"
				onloadedmetadata={onLoadedMetadata}
				ontimeupdate={onTimeUpdate}
				onseeking={() => listenMeter.breakSegment()}
				onratechange={() => listenMeter.breakSegment()}
				ondurationchange={onDurationChange}
				onplay={onBuffer}
				onwaiting={onBuffer}
				onplaying={onPlaying}
				onpause={onPause}
				onended={onEnded}
				onerror={onError}
			></audio>
		{/key}

		<div
			class="mx-auto grid max-w-[1720px] grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-3 px-4 py-3.5 sm:px-6 lg:px-7 xl:grid-cols-[minmax(14rem,1fr)_minmax(21rem,1.4fr)_minmax(15.5rem,1fr)] xl:gap-x-6 xl:px-8 xl:py-4"
		>
			<button
				bind:this={expandButton}
				type="button"
				onclick={() => expand()}
				aria-label={tr('player.expand')}
				aria-haspopup="dialog"
				class="flex min-w-0 items-center gap-3 rounded-xl text-start"
			>
				<div
					class={[
						'player-cover size-12 shrink-0 overflow-hidden rounded-xl sm:size-[3.35rem]',
						player.playing ? 'player-cover--playing' : ''
					]}
				>
					{#if !coverFailed}
						<img
							src={trackCoverUrl(current.id, 200)}
							alt={tr('player.cover', { title: current.title })}
							class="size-full object-cover"
							onerror={() => (coverFailed = true)}
						/>
					{:else}
						<span class="grid size-full place-items-center text-accent"><Music2 size={18} /></span>
					{/if}
				</div>
				<div class="min-w-0 flex-1">
					<p
						class="hidden items-center gap-2 font-mono text-[8px] font-medium tracking-[0.16em] text-faint uppercase xl:flex"
					>
						{#if player.playing}
							<span class="mini-eq text-accent" aria-hidden="true">
								<span></span>
								<span></span>
								<span></span>
							</span>
						{/if}
						{player.buffering
							? tr('player.buffering')
							: player.playing
								? tr('player.playing')
								: tr('player.paused')}
					</p>
					<p
						dir="auto"
						class="truncate font-display text-[15px] leading-tight font-semibold tracking-[-0.02em] text-ink sm:text-base"
					>
						{current.title}
					</p>
					<p dir="auto" class="mt-0.5 truncate text-[11px] text-muted">
						{current.artist}{current.album ? ` · ${current.album}` : ''}
					</p>
				</div>
			</button>

			<div class="order-3 col-span-2 min-w-0 xl:order-none xl:col-span-1">
				{@render controls(false)}
			</div>

			<div class="flex min-w-0 items-center justify-end gap-0.5 sm:gap-1">
				<div class="hidden items-center gap-1 md:flex">
					<button
						type="button"
						onclick={() => player.toggleMuted()}
						aria-label={player.muted ? tr('player.unmute') : tr('player.mute')}
						aria-pressed={player.muted}
						class="player-icon"
					>
						{#if player.muted || player.volume === 0}
							<VolumeX size={17} />
						{:else}
							<Volume2 size={17} />
						{/if}
					</button>
					<input
						type="range"
						min="0"
						max="1"
						step="0.01"
						value={player.volume}
						oninput={(event) => player.setVolume(Number(event.currentTarget.value))}
						aria-label={tr('player.volume')}
						dir="ltr"
						class="seek-range volume-range"
						style={`--seek: ${player.volume * 100}%`}
					/>
				</div>
				{#if !podcast}
					<button
						type="button"
						onclick={() => {
							queueOpen = false;
							lyricsOpen = !lyricsOpen;
						}}
						aria-pressed={lyricsOpen}
						aria-label={tr('player.lyrics')}
						class={['player-icon', lyricsOpen ? 'player-icon--on' : '']}
					>
						<BookOpen size={17} />
					</button>
				{/if}
				<button
					type="button"
					onclick={() => {
						lyricsOpen = false;
						queueOpen = !queueOpen;
					}}
					aria-expanded={queueOpen}
					aria-controls="player-queue"
					aria-label={tr('player.queue')}
					class={['player-icon relative', queueOpen ? 'player-icon--on' : '']}
				>
					<ListMusic size={17} />
					<span
						class="absolute -end-0.5 -top-0.5 grid min-w-4 place-items-center rounded-full bg-accent px-1 font-mono text-[8px] leading-4 text-accent-ink"
					>
						{player.queue.length}
					</span>
				</button>
			</div>
		</div>
	</div>
{/if}

{#if expanded && current && player.accountId}
	{#key player.accountId}
		<NowPlaying
			track={current}
			{podcast}
			{controls}
			queue={queuePanel}
			lyrics={lyricsPanel}
			tab={expandedTab}
			onTab={changeExpandedTab}
			onClose={collapse}
		/>
	{/key}
{/if}
