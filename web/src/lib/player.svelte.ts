import type { Track } from '#lib/api/client.js';
import { untrack } from 'svelte';
import {
	isPrivatePodcastTrack,
	playbackForEpisode,
	podcastPlayheadsKey,
	readPodcastPlayheads,
	updatePodcastPlayheads,
	withoutPrivatePodcastTracks,
	type PlayerTrack,
	type PodcastPlayhead
} from '#lib/podcast-playheads.js';
import { endedIndex, manualNextIndex, type RepeatMode } from '#lib/queue.js';

import {
	PLAYER_STORAGE_KEY,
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
	currentTime = $state(0);
	trackDuration = $state(0);
	error = $state<string | null>(null);
	/** Bumped whenever a new explicit play request happens (even for the same track). */
	playRequest = $state(0);
	shuffle = $state(false);
	repeat = $state<RepeatMode>('off');
	volume = $state(1);
	muted = $state(false);
	podcastAccountId = $state<string | null>(null);
	private podcastPlayheads = $state<PodcastPlayhead[]>([]);
	private finishedPodcast: string | null = null;

	constructor() {
		let saved;
		try {
			if (typeof localStorage === 'undefined') return;
			saved = readPlayerSnapshot(localStorage.getItem(PLAYER_STORAGE_KEY));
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
			this.index = Math.min(Math.max(saved.index, 0), saved.queue.length - 1);
			this.currentTime = saved.position;
		}
	}

	persist(position?: number) {
		try {
			if (typeof localStorage === 'undefined') return;
			untrack(() => this.checkpointPodcast(position ?? this.currentTime));
			localStorage.setItem(
				PLAYER_STORAGE_KEY,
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

	setPodcastAccount(accountId: string | null) {
		if (accountId === this.podcastAccountId) return;
		this.checkpointPodcast(this.currentTime);
		if (this.podcastAccountId !== null && this.queue.some(isPrivatePodcastTrack)) {
			const wasPrivate = this.current && isPrivatePodcastTrack(this.current);
			const safe = withoutPrivatePodcastTracks({
				queue: this.queue,
				index: this.index,
				position: this.currentTime
			});
			if (safe.index < 0) {
				this.clear();
			} else {
				this.queue = safe.queue;
				this.index = safe.index;
				if (wasPrivate) {
					this.playWhenReady = false;
					this.playing = false;
					this.currentTime = 0;
					this.trackDuration = 0;
					this.error = null;
					this.playRequest += 1;
				}
			}
		}
		this.podcastAccountId = accountId;
		try {
			this.podcastPlayheads = accountId
				? readPodcastPlayheads(localStorage.getItem(podcastPlayheadsKey(accountId)))
				: [];
		} catch {
			this.podcastPlayheads = [];
		}
	}

	podcastPosition(episodeId: string, trackId: string): number {
		if (!this.podcastAccountId) return 0;
		return playbackForEpisode(this.podcastPlayheads, episodeId, trackId);
	}

	playPodcast(track: Track, episodeId: string) {
		const accountId = this.podcastAccountId;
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
		this.play(
			[{ ...track, podcastEpisode: { id: episodeId, accountId } }],
			0,
			this.podcastPosition(episodeId, track.id)
		);
	}

	private podcastRequestKey(): string {
		return `${this.current?.id ?? ''}:${this.playRequest}`;
	}

	private checkpointPodcast(position: number, completed = false) {
		const episode = this.current?.podcastEpisode;
		const account = this.podcastAccountId;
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

	play(tracks: PlayerTrack[], index = 0, position = 0) {
		if (tracks.length === 0) return;
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		const safeIndex = Math.min(Math.max(index, 0), tracks.length - 1);
		this.queue = tracks.slice();
		this.index = safeIndex;
		this.playWhenReady = true;
		this.playing = false;
		this.currentTime = position;
		this.trackDuration = 0;
		this.error = null;
		this.playRequest += 1;
	}

	/** Append tracks to the queue, or insert them right after the current track. */
	addToQueue(tracks: Track[], playNext = false) {
		if (tracks.length === 0) return;
		if (this.queue.length === 0) {
			this.play(tracks, 0);
			return;
		}
		const insertAt = playNext ? Math.max(this.index + 1, 0) : this.queue.length;
		this.queue = [...this.queue.slice(0, insertAt), ...tracks, ...this.queue.slice(insertAt)];
	}

	toggle() {
		if (!this.current) return;
		this.playWhenReady = !this.playWhenReady;
		if (this.playWhenReady) this.error = null;
	}

	next() {
		const nextIndex = manualNextIndex(this.index, this.queue.length, this.shuffle, this.repeat);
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
		this.index = Math.min(index, nextQueue.length - 1);
		this.currentTime = 0;
		this.trackDuration = 0;
		this.error = null;
		if (index < nextQueue.length) {
			this.playWhenReady = true;
			this.playRequest += 1;
		} else {
			this.playWhenReady = false;
			this.playing = false;
		}
	}

	previous() {
		const nextIndex =
			this.index > 0
				? this.index - 1
				: this.repeat === 'all' && this.queue.length > 0
					? this.queue.length - 1
					: -1;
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
		const result = endedIndex(this.index, this.queue.length, this.shuffle, this.repeat);
		if (result.replay) {
			this.currentTime = 0;
			this.trackDuration = 0;
			this.playWhenReady = true;
			this.playRequest += 1;
		} else if (result.index >= 0) {
			this.index = result.index;
			this.currentTime = 0;
			this.trackDuration = 0;
			this.error = null;
			this.playWhenReady = true;
			this.playRequest += 1;
		} else {
			this.playWhenReady = false;
			this.playing = false;
		}
	}

	toggleShuffle() {
		this.shuffle = !this.shuffle;
	}

	cycleRepeat() {
		this.repeat = this.repeat === 'off' ? 'all' : this.repeat === 'all' ? 'one' : 'off';
	}

	clear() {
		this.checkpointPodcast(this.currentTime);
		this.finishedPodcast = null;
		this.queue = [];
		this.index = -1;
		this.playWhenReady = false;
		this.playing = false;
		this.currentTime = 0;
		this.trackDuration = 0;
		this.error = null;
		this.playRequest = 0;
	}
}

export const player = new PlayerStore();
