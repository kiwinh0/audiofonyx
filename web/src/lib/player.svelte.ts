import { readEpisodeProgress, type PersonalPlaybackState, type Track } from '#lib/api/client.js';
import { untrack } from 'svelte';
import {
	playbackForEpisode,
	podcastPlayheadsKey,
	readPodcastPlayheads,
	updatePodcastPlayheads,
	withoutPrivatePodcastTracks,
	type PlayerTrack,
	type PodcastPlayhead
} from '#lib/podcast-playheads.js';
import {
	manualNextIndex,
	nextRound,
	orderAfterInsert,
	orderAfterJump,
	orderAfterMove,
	orderAfterRemove,
	shuffledOrder,
	type RepeatMode
} from '#lib/queue.js';

import {
	playerStorageKey,
	readPlayerSnapshot,
	writePlayerSnapshot
} from '#lib/player-persistence.js';

// A small global playback state shared by the track lists, the album page and
// the PlayerBar. The <audio> element lives in PlayerBar and follows this state.
export class PlayerStore {
	queue = $state<PlayerTrack[]>([]);
	index = $state(-1);
	/** Whether playback should be running. The audio element follows this. */
	playWhenReady = $state(false);
	playing = $state(false);
	buffering = $state(false);
	currentTime = $state(0);
	trackDuration = $state(0);
	error = $state<string | null>(null);
	/** Bumped whenever a new explicit play request happens (even for the same track). */
	playRequest = $state(0);
	importedQueue = $state.raw<{ state: PersonalPlaybackState; request: number } | null>(null);
	shuffle = $state(false);
	repeat = $state<RepeatMode>('off');
	volume = $state(1);
	muted = $state(false);
	accountId = $state<string | null>(null);
	serverInstanceId = $state<string | null>(null);
	private podcastPlayheads = $state<PodcastPlayhead[]>([]);
	private finishedPodcast: string | null = null;
	private episodeSelection = 0;
	/** Queue positions in shuffled order. Empty until shuffle needs it. */
	private order: number[] = [];

	private get shuffling(): boolean {
		return this.shuffle && this.queue.length > 1;
	}

	private shuffleOrder(): number[] {
		if (this.order.length !== this.queue.length)
			this.order = shuffledOrder(this.index, this.queue.length);
		return this.order;
	}

	private followingIndex(): number {
		if (!this.shuffling || this.index < 0)
			return manualNextIndex(this.index, this.queue.length, this.repeat);
		const order = this.shuffleOrder();
		const next = order[order.indexOf(this.index) + 1];
		if (next !== undefined) return next;
		if (this.repeat !== 'all') return -1;
		this.order = nextRound(this.index, this.queue.length);
		return this.order[0];
	}

	private precedingIndex(): number {
		const order = this.shuffling ? this.shuffleOrder() : null;
		const place = order ? order.indexOf(this.index) : this.index;
		const previous =
			place > 0
				? place - 1
				: this.repeat === 'all' && this.queue.length > 0
					? this.queue.length - 1
					: -1;
		return previous >= 0 && order ? order[previous] : previous;
	}

	private restoreAccountMusic(accountId: string) {
		let saved;
		try {
			saved = readPlayerSnapshot(localStorage.getItem(playerStorageKey(accountId)));
		} catch {
			return;
		}
		if (!saved) return;
		const index = Math.min(Math.max(saved.index, 0), saved.queue.length - 1);
		saved = withoutPrivatePodcastTracks({ ...saved, index });
		this.shuffle = saved.shuffle;
		this.repeat = saved.repeat;
		this.volume = Math.min(Math.max(saved.volume, 0), 1);
		this.muted = saved.muted;
		if (saved.queue.length > 0) {
			this.queue = saved.queue;
			this.order = [];
			this.index = Math.min(Math.max(saved.index, 0), saved.queue.length - 1);
			this.currentTime = saved.position;
		}
	}

	persist(position?: number) {
		try {
			const accountId = this.accountId;
			if (!accountId) return;
			untrack(() => this.checkpointPodcast(position ?? this.currentTime));
			localStorage.setItem(
				playerStorageKey(accountId),
				writePlayerSnapshot(
					withoutPrivatePodcastTracks({
						queue: this.queue,
						index: this.index,
						shuffle: this.shuffle,
						repeat: this.repeat,
						volume: this.volume,
						muted: this.muted,
						position: position ?? this.currentTime
					})
				)
			);
		} catch {
			// Storage can be unavailable in private contexts; playback still works.
		}
	}

	// Only call after verifying the current server session, or to clear it.
	setAccount(accountId: string | null, checkpoint = true) {
		if (accountId === this.accountId) return;
		if (checkpoint) this.persist();
		const previousRequest = this.playRequest;
		this.episodeSelection += 1;
		this.accountId = null;
		this.clear();
		this.playRequest = previousRequest + 1;
		this.shuffle = false;
		this.repeat = 'off';
		this.volume = 1;
		this.muted = false;
		this.podcastPlayheads = [];
		this.accountId = accountId;
		if (!accountId) return;
		this.restoreAccountMusic(accountId);
		try {
			this.podcastPlayheads = readPodcastPlayheads(
				localStorage.getItem(podcastPlayheadsKey(accountId))
			);
		} catch {
			// A browser with blocked storage can still play music and podcasts.
		}
	}

	podcastPosition(episodeId: string, trackId: string): number {
		if (!this.accountId) return 0;
		return playbackForEpisode(this.podcastPlayheads, episodeId, trackId);
	}

	async playPodcast(track: Track, episodeId: string) {
		const accountId = this.accountId;
		if (!accountId) return;
		if (
			this.current?.id === track.id &&
			this.current.podcastEpisode?.id === episodeId &&
			this.current.podcastEpisode.accountId === accountId &&
			!this.error &&
			this.finishedPodcast !== this.podcastRequestKey()
		) {
			if (!this.playWhenReady) this.toggle();
			return;
		}
		const selection = ++this.episodeSelection;
		const request = this.playRequest;
		let position = this.podcastPosition(episodeId, track.id);
		if (!position) {
			const controller = new AbortController();
			const timeout = setTimeout(() => controller.abort(), 750);
			try {
				const saved = await readEpisodeProgress(episodeId, controller.signal);
				if (
					saved.episode_id === episodeId &&
					!saved.completed &&
					Number.isFinite(saved.position_ms)
				) {
					position = Math.max(0, saved.position_ms / 1000);
					if (track.duration_ms > 0 && position >= track.duration_ms / 1000) position = 0;
				}
			} catch {
				// An older server or flaky network must not prevent playback.
			} finally {
				clearTimeout(timeout);
			}
		}
		if (
			this.accountId !== accountId ||
			this.playRequest !== request ||
			this.episodeSelection !== selection
		)
			return;
		this.play([{ ...track, podcastEpisode: { id: episodeId, accountId } }], 0, position);
	}

	private podcastRequestKey(): string {
		return `${this.current?.id ?? ''}:${this.playRequest}`;
	}

	private checkpointPodcast(position: number, completed = false) {
		const episode = this.current?.podcastEpisode;
		const account = this.accountId;
		if (!episode || !account || episode.accountId !== account || !this.current) return;
		if (!completed && this.finishedPodcast === this.podcastRequestKey()) return;
		try {
			const key = podcastPlayheadsKey(account);
			const previous = readPodcastPlayheads(localStorage.getItem(key));
			const next = updatePodcastPlayheads(previous, episode.id, this.current.id, position);
			if (next !== previous) localStorage.setItem(key, JSON.stringify(next));
			this.podcastPlayheads = next;
		} catch {
			// Playback remains usable when browser storage is unavailable.
		}
	}

	get podcastCompleted(): boolean {
		return this.finishedPodcast === this.podcastRequestKey();
	}

	notePodcastSeek() {
		if (this.current?.podcastEpisode) this.finishedPodcast = null;
	}

	setVolume(value: number) {
		this.volume = Math.min(Math.max(value, 0), 1);
	}

	toggleMuted() {
		this.muted = !this.muted;
	}

	get current(): PlayerTrack | null {
		return this.index >= 0 ? (this.queue[this.index] ?? null) : null;
	}

	private markPodcast(track: PlayerTrack): PlayerTrack {
		if (track.media_kind !== 'podcast' || !track.episode_id || !this.accountId) return track;
		return { ...track, podcastEpisode: { id: track.episode_id, accountId: this.accountId } };
	}

	play(tracks: PlayerTrack[], index = 0, position?: number) {
		if (!this.accountId || tracks.length === 0) return;
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		const safeIndex = Math.min(Math.max(index, 0), tracks.length - 1);
		this.queue = tracks.map((track) => this.markPodcast(track));
		this.order = [];
		this.index = safeIndex;
		this.playWhenReady = true;
		this.playing = false;
		this.buffering = false;
		const episode = this.current?.podcastEpisode;
		this.currentTime =
			position ?? (episode && this.current ? this.podcastPosition(episode.id, this.current.id) : 0);
		this.trackDuration = 0;
		this.error = null;
		this.playRequest += 1;
	}

	restoreDeviceQueue(
		state: PersonalPlaybackState,
		tracks: Track[],
		index: number,
		position: number
	) {
		if (
			!this.accountId ||
			index < 0 ||
			tracks[index]?.id !== state.current_id ||
			tracks.length !== state.track_ids.length ||
			tracks.some((track, i) => track.id !== state.track_ids[i])
		)
			return;
		this.episodeSelection += 1;
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		this.queue = tracks.map((track) => this.markPodcast(track));
		this.order = [];
		this.index = index;
		this.playWhenReady = false;
		this.playing = false;
		this.buffering = false;
		this.currentTime = position;
		this.trackDuration = 0;
		this.error = null;
		this.playRequest += 1;
		this.importedQueue = { state, request: this.playRequest };
		this.persist();
	}

	/** Append tracks to the queue, or insert them right after the current track. */
	addToQueue(tracks: Track[], playNext = false) {
		if (!this.accountId || tracks.length === 0) return;
		if (this.queue.length === 0) {
			this.play(tracks, 0);
			return;
		}
		const insertAt = playNext ? Math.max(this.index + 1, 0) : this.queue.length;
		if (this.shuffling)
			this.order = orderAfterInsert(
				this.shuffleOrder(),
				this.index,
				insertAt,
				tracks.length,
				playNext
			);
		this.queue = [
			...this.queue.slice(0, insertAt),
			...tracks.map((track) => this.markPodcast(track)),
			...this.queue.slice(insertAt)
		];
	}

	toggle() {
		if (!this.current) return;
		this.playWhenReady = !this.playWhenReady;
		if (this.playWhenReady) this.error = null;
	}

	next() {
		const nextIndex = this.followingIndex();
		if (nextIndex < 0) return;
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		this.index = nextIndex;
		this.playWhenReady = true;
		this.currentTime = 0;
		this.trackDuration = 0;
		this.error = null;
		this.playRequest += 1;
	}

	jump(index: number) {
		if (index < 0 || index >= this.queue.length) return;
		if (this.shuffling) this.order = orderAfterJump(this.shuffleOrder(), this.index, index);
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		this.index = index;
		this.playWhenReady = true;
		this.currentTime = 0;
		this.trackDuration = 0;
		this.error = null;
		this.playRequest += 1;
	}

	moveQueueItem(from: number, to: number) {
		if (from === to) return;
		if (from < 0 || to < 0 || from >= this.queue.length || to >= this.queue.length) return;
		if (this.shuffling) this.order = orderAfterMove(this.shuffleOrder(), from, to);
		const next = this.queue.slice();
		const [moved] = next.splice(from, 1);
		next.splice(to, 0, moved);
		this.queue = next;
		if (this.index === from) {
			this.index = to;
		} else if (from < this.index && to >= this.index) {
			this.index -= 1;
		} else if (from > this.index && to <= this.index) {
			this.index += 1;
		}
	}

	removeAt(index: number) {
		if (index < 0 || index >= this.queue.length) return;
		const previousIndex = this.index;
		const wasCurrent = index === previousIndex;
		if (wasCurrent) {
			this.checkpointPodcast(this.currentTime);
		}
		// The track that takes over when the current one is removed, if any is left to play.
		let following = index + 1 < this.queue.length ? index : -1;
		if (this.shuffling) {
			const order = this.shuffleOrder();
			const next = order[order.indexOf(index) + 1];
			following = next === undefined ? -1 : next > index ? next - 1 : next;
			this.order = orderAfterRemove(order, index);
		}
		const nextQueue = this.queue.slice();
		nextQueue.splice(index, 1);
		this.queue = nextQueue;
		if (nextQueue.length === 0) {
			this.clear();
			return;
		}
		if (index < previousIndex) {
			this.index = previousIndex - 1;
			return;
		}
		if (!wasCurrent) return;
		this.index =
			following >= 0 ? following : this.shuffling ? this.order.at(-1)! : nextQueue.length - 1;
		this.currentTime = 0;
		this.trackDuration = 0;
		this.error = null;
		if (following >= 0) {
			this.playRequest += 1;
		} else {
			this.playWhenReady = false;
			this.playing = false;
			this.buffering = false;
		}
	}

	previous() {
		const nextIndex = this.precedingIndex();
		if (nextIndex < 0) return;
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		this.index = nextIndex;
		this.playWhenReady = true;
		this.currentTime = 0;
		this.trackDuration = 0;
		this.error = null;
		this.playRequest += 1;
	}

	ended() {
		if (this.current?.podcastEpisode) {
			this.checkpointPodcast(0, true);
			this.finishedPodcast = this.podcastRequestKey();
		}
		if (this.repeat === 'one') {
			this.currentTime = 0;
			this.trackDuration = 0;
			this.playWhenReady = true;
			this.playRequest += 1;
			return;
		}
		const nextIndex = this.followingIndex();
		if (nextIndex >= 0) {
			this.index = nextIndex;
			this.currentTime = 0;
			this.trackDuration = 0;
			this.error = null;
			this.playWhenReady = true;
			this.playRequest += 1;
		} else {
			this.playWhenReady = false;
			this.playing = false;
			this.buffering = false;
		}
	}

	toggleShuffle() {
		this.shuffle = !this.shuffle;
		this.order = [];
	}

	cycleRepeat() {
		this.repeat = this.repeat === 'off' ? 'all' : this.repeat === 'all' ? 'one' : 'off';
	}

	clear() {
		this.episodeSelection += 1;
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		this.queue = [];
		this.order = [];
		this.index = -1;
		this.playWhenReady = false;
		this.playing = false;
		this.buffering = false;
		this.currentTime = 0;
		this.trackDuration = 0;
		this.error = null;
		this.playRequest = 0;
		this.importedQueue = null;
	}
}

export const player = new PlayerStore();
