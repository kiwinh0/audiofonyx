<script lang="ts">
	import { pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { untrack } from 'svelte';
	import {
		BookOpen,
		ChevronDown,
		ChevronUp,
		ListMusic,
		Music2,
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
	import {
		getTrackLyrics,
		recordListen,
		setNowPlaying,
		setPlaybackQueue,
		streamUrl,
		trackCoverUrl,
		type TrackLyrics
	} from '#lib/api/client.js';
	import { formatTime } from '#lib/format.js';
	import { activeLineIndex, parseLrc } from '#lib/lrc.js';
	import { lyricsRevision } from '#lib/lyrics-revision.svelte.js';
	import { player } from '#lib/player.svelte.js';
	import { hasCurrentMetadata, restoreMediaPosition } from '#lib/player-persistence.js';

	let audio: HTMLAudioElement | undefined = $state();
	let loadedId: string | null = null;
	let loadedMedia: HTMLAudioElement | null = null;
	let lastRequest = -1;
	let lastHistoryKey = '';
	let pendingRestore: number | null = null;

	let current = $derived(player.current);
	let queueOpen = $state(false);
	let lyricsOpen = $state(false);
	let lyrics = $state<TrackLyrics | null>(null);
	let lyricsLoading = $state(false);
	let lyricsTrackId = $state<string | null>(null);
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
		}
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
	});

	let checkpointSecond = $derived(Math.floor(player.currentTime));
	$effect(() => {
		void checkpointSecond;
		// Track queue and preferences, and checkpoint position once a second.
		player.persist(untrack(() => player.currentTime));
	});

	let lyricsRevisionSeen = 0;
	$effect(() => {
		const revision = lyricsRevision.value;
		if (revision === lyricsRevisionSeen) return;
		lyricsRevisionSeen = revision;
		const track = current;
		if (!track) return;
		lyrics = null;
		lyricsTrackId = null;
		lastScrolledLine = -1;
		if (lyricsOpen) {
			lyricsLoading = true;
			lyricsTrackId = track.id;
			getTrackLyrics(track.id)
				.then((loaded) => {
					lyrics = loaded;
				})
				.catch(() => {})
				.finally(() => {
					lyricsLoading = false;
				});
		}
	});

	$effect(() => {
		if (!lyricsOpen || activeLine < 0 || activeLine === lastScrolledLine) return;
		lastScrolledLine = activeLine;
		document.getElementById(`lyric-${activeLine}`)?.scrollIntoView({
			behavior: 'smooth',
			block: 'center'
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
			pendingRestore = null;
			if (previous && !previous.paused) previous.pause();
			return;
		}

		const newTrack = loadedId !== track.id || loadedMedia !== media;
		const newRequest = lastRequest !== player.playRequest;
		if (newTrack || newRequest) {
			loadedId = track.id;
			loadedMedia = media;
			lastRequest = player.playRequest;
			if (newTrack) {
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
				media.play().catch(() => {
					if (!isRequestedSource(media) || requested !== lastRequest) return;
					player.playWhenReady = false;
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

	async function toggleLyrics() {
		const track = current;
		if (!track) return;
		if (lyricsOpen) {
			lyricsOpen = false;
			return;
		}
		lyricsOpen = true;
		if (lyricsTrackId === track.id && lyrics) return;
		lyricsLoading = true;
		lyricsTrackId = track.id;
		lyrics = null;
		lastScrolledLine = -1;
		try {
			lyrics = await getTrackLyrics(track.id);
		} catch {
			lyrics = { plain_lyrics: '', source: '' };
		} finally {
			lyricsLoading = false;
		}
	}

	function onSeek(event: Event) {
		seekTo(Number((event.currentTarget as HTMLInputElement).value));
	}

	function seekTo(seconds: number) {
		player.notePodcastSeek();
		if (audio && isRequestedSource(audio) && hasCurrentMetadata(audio)) {
			pendingRestore = null;
			audio.currentTime = seconds;
		} else {
			pendingRestore = seconds;
		}
		player.currentTime = seconds;
		player.persist();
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
		player.playing = false;
		onTimeUpdate(event);
		player.persist();
	}

	function onEnded(event: Event) {
		if (
			player.accountId &&
			player.playWhenReady &&
			isRequestedSource(event.currentTarget as HTMLAudioElement)
		) {
			player.ended();
		}
	}

	function onError() {
		player.playWhenReady = false;
		player.playing = false;
		player.error = tr('player.trackLoadError');
	}

	function onPlay(event: Event) {
		if (
			!player.accountId ||
			!player.playWhenReady ||
			!isRequestedSource(event.currentTarget as HTMLAudioElement)
		)
			return;
		player.playing = true;
		const track = player.current;
		if (!track) return;
		const key = `${track.id}:${player.playRequest}`;
		if (lastHistoryKey === key) return;
		lastHistoryKey = key;
		void recordListen(track.id).catch(() => {
			// Listening history is best-effort and must never break playback.
		});
		void setNowPlaying(track.id).catch(() => {});
		void setPlaybackQueue(
			player.queue.map((entry) => entry.id),
			track.id
		).catch(() => {});
	}
</script>

<svelte:window onpagehide={() => player.persist()} />

{#if current}
	<div class="player-shell mx-2 mb-2 sm:mx-3 sm:mb-2.5">
		<div class="player-progress" aria-hidden="true">
			<div
				class="player-wave transition-[width] duration-200"
				style={`width: ${progressPercent}%`}
			></div>
		</div>

		{#if queueOpen}
			<div id="player-queue" class="player-panel max-h-[70vh] overflow-hidden">
				<div
					class="flex items-center justify-between gap-3 border-b border-line px-4 py-3.5 sm:px-6 lg:px-8"
				>
					<p class="font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
						{pluralMessage(player.queue.length, 'player.queueOne', 'player.queueMany')}
					</p>
					<button
						type="button"
						onclick={() => player.clear()}
						class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-[11px] text-muted transition hover:border-danger/40 hover:text-danger"
					>
						<Trash2 size={12} />
						{tr('player.clearQueue')}
					</button>
				</div>
				<ol class="max-h-[56vh] divide-y divide-line/60 overflow-y-auto">
					{#each player.queue as track, index (track.id + ':' + index)}
						{@const active = index === player.index}
						<li class={['flex items-center gap-2 px-3 sm:px-5', active ? 'bg-accent/[0.07]' : '']}>
							<button
								type="button"
								onclick={() => {
									player.jump(index);
									queueOpen = false;
								}}
								aria-current={active ? 'true' : undefined}
								class="flex min-w-0 flex-1 items-center gap-3 py-2.5 text-left"
							>
								<span class="w-6 shrink-0 text-right font-mono text-[10px] text-faint">
									{String(index + 1).padStart(2, '0')}
								</span>
								<span class="min-w-0 flex-1">
									<span class="block truncate text-sm font-medium text-ink">{track.title}</span>
									<span class="block truncate text-xs text-muted">{track.artist}</span>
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
		{/if}

		{#if lyricsOpen}
			<div class="player-panel max-h-[70vh] overflow-y-auto p-5 sm:p-6 lg:px-9">
				<div class="flex items-center justify-between gap-3">
					<p class="font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
						{tr('player.lyricsTitle', { title: current.title })}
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
							onclick={() => (lyricsOpen = false)}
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
										'rounded-xl border-l-2 px-3 py-1.5 leading-relaxed transition-all duration-300',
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
		{/if}

		{#key player.accountId}
			<audio
				bind:this={audio}
				src={streamUrl(current.id)}
				preload="metadata"
				class="hidden"
				onloadedmetadata={onLoadedMetadata}
				ontimeupdate={onTimeUpdate}
				ondurationchange={onDurationChange}
				onplay={onPlay}
				onpause={onPause}
				onended={onEnded}
				onerror={onError}
			></audio>
		{/key}

		<div
			class="mx-auto grid max-w-[1720px] grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-3 px-4 py-3.5 sm:px-6 lg:px-7 xl:grid-cols-[minmax(14rem,1fr)_minmax(21rem,1.4fr)_minmax(15.5rem,1fr)] xl:gap-x-6 xl:px-8 xl:py-4"
		>
			<div class="flex min-w-0 items-center gap-3">
				<div
					class={[
						'player-cover size-12 shrink-0 overflow-hidden rounded-xl sm:size-[3.35rem]',
						player.playing ? 'player-cover--playing' : ''
					]}
				>
					{#if !coverFailed}
						<img
							src={trackCoverUrl(current.id)}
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
						{player.playing ? tr('player.playing') : tr('player.paused')}
					</p>
					<p
						class="truncate font-display text-[15px] leading-tight font-semibold tracking-[-0.02em] text-ink sm:text-base"
					>
						{current.title}
					</p>
					<p class="mt-0.5 truncate text-[11px] text-muted">
						{current.artist}{current.album ? ` · ${current.album}` : ''}
					</p>
				</div>
			</div>

			<div class="order-3 col-span-2 min-w-0 xl:order-none xl:col-span-1">
				<div class="flex items-center justify-center gap-1 sm:gap-1.5">
					<button
						type="button"
						onclick={() => player.toggleShuffle()}
						aria-pressed={player.shuffle}
						aria-label={tr('player.shuffle')}
						class={['player-icon', player.shuffle ? 'player-icon--on' : '']}
					>
						<Shuffle size={16} />
					</button>
					<button
						type="button"
						onclick={onPrevious}
						aria-label={tr('player.previous')}
						class="player-icon"
					>
						<SkipBack size={17} />
					</button>
					<button
						type="button"
						onclick={() => player.toggle()}
						aria-label={player.playing ? tr('player.pause') : tr('player.play')}
						class="player-play mx-1"
					>
						{#if player.playing}
							<Pause size={17} fill="currentColor" />
						{:else}
							<Play size={17} fill="currentColor" />
						{/if}
					</button>
					<button
						type="button"
						onclick={() => player.next()}
						disabled={player.queue.length <= 1 && player.repeat !== 'all'}
						aria-label={tr('player.next')}
						class="player-icon"
					>
						<SkipForward size={17} />
					</button>
					<button
						type="button"
						onclick={() => player.cycleRepeat()}
						aria-label={player.repeat === 'one'
							? tr('player.repeatOne')
							: player.repeat === 'all'
								? tr('player.repeatAll')
								: tr('player.repeatOff')}
						class={['player-icon', player.repeat !== 'off' ? 'player-icon--on' : '']}
					>
						{#if player.repeat === 'one'}
							<Repeat1 size={16} />
						{:else}
							<Repeat size={16} />
						{/if}
					</button>
				</div>
				<div class="mt-2 flex items-center gap-2.5">
					<span class="w-8 text-right font-mono text-[9px] text-faint tabular-nums">
						{formatTime(progress)}
					</span>
					<input
						class="seek-range w-full"
						type="range"
						min="0"
						max={Math.max(duration, 1)}
						step="0.1"
						value={progress}
						oninput={onSeek}
						aria-label={tr('player.seek')}
						style={`--seek: ${progressPercent}%`}
					/>
					<span class="w-8 font-mono text-[9px] text-faint tabular-nums">
						{formatTime(duration)}
					</span>
				</div>
				{#if player.error}
					<p class="mt-1 text-center text-[10px] text-danger">{player.error}</p>
				{/if}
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
						class="volume-range"
					/>
				</div>
				<button
					type="button"
					onclick={() => {
						queueOpen = false;
						void toggleLyrics();
					}}
					aria-pressed={lyricsOpen}
					aria-label={tr('player.lyrics')}
					class={['player-icon', lyricsOpen ? 'player-icon--on' : '']}
				>
					<BookOpen size={17} />
				</button>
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
						class="absolute -top-0.5 -right-0.5 grid min-w-4 place-items-center rounded-full bg-accent px-1 font-mono text-[8px] leading-4 text-accent-ink"
					>
						{player.queue.length}
					</span>
				</button>
				<button
					type="button"
					onclick={() => player.clear()}
					aria-label={tr('player.close')}
					class="player-icon hidden sm:grid"
				>
					<X size={17} />
				</button>
			</div>
		</div>
	</div>
{/if}
