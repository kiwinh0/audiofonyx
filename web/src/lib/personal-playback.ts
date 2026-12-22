import {
	ApiError,
	readEpisodeProgress,
	readPlaybackState,
	writeEpisodeProgress,
	writeNowPlaying,
	writePlaybackState,
	type PersonalPlaybackState
} from '#lib/api/client.js';

const deviceKey = 'audiofonyx.playback-device-v1';

export function playbackDeviceId(): string | null {
	try {
		const saved = localStorage.getItem(deviceKey);
		if (saved && /^[a-f0-9]{32}$/.test(saved)) return saved;
		const id = Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
			byte.toString(16).padStart(2, '0')
		).join('');
		localStorage.setItem(deviceKey, id);
		return id;
	} catch {
		// Avoid using the shared legacy device when this browser cannot persist an ID.
		return null;
	}
}

/** Coalesce rapid local observations. A conflicting remote write is never overwritten. */
export class RevisionWriter<Input, Result extends { revision: number }> {
	private running = false;
	private disabled = false;
	private waiting: Input | undefined;
	private previous: Result | undefined;

	constructor(
		private readonly signal: AbortSignal,
		private readonly read: (signal: AbortSignal) => Promise<Result>,
		private readonly write: (
			input: Input,
			previous: Result,
			signal: AbortSignal
		) => Promise<Result>,
		initial?: Result
	) {
		this.previous = initial;
	}

	update(value: Input) {
		if (this.disabled || this.signal.aborted) return;
		this.waiting = value;
		if (!this.running) void this.flush();
	}

	private async flush() {
		this.running = true;
		try {
			while (this.waiting !== undefined && !this.signal.aborted) {
				this.previous ??= await this.read(this.signal);
				if (!Number.isSafeInteger(this.previous.revision) || this.previous.revision < 0) {
					this.disabled = true;
					break;
				}
				if (this.signal.aborted) break;
				const value = this.waiting;
				this.waiting = undefined;
				this.previous = await this.write(value, this.previous, this.signal);
			}
		} catch (error) {
			this.disabled = error instanceof ApiError && [401, 403, 404, 405, 409].includes(error.status);
			// A temporary failure is retried by the next real playback event, not an idle timer.
		} finally {
			this.waiting = undefined;
			this.running = false;
		}
	}
}

type QueueSample = {
	trackIds: string[];
	currentId: string;
	currentIndex: number | null;
	playing: boolean;
	position: number;
};

export class PersonalPlaybackSync {
	private readonly controller = new AbortController();
	private readonly deviceId = playbackDeviceId();
	private queueController = new AbortController();
	private queueWriter = this.deviceId ? this.makeQueueWriter(this.deviceId) : null;
	private readonly episodes = new Map<
		string,
		RevisionWriter<
			{ position_ms: number; completed: boolean },
			Awaited<ReturnType<typeof readEpisodeProgress>>
		>
	>();
	hasQueue = false;

	constructor(readonly accountId: string) {}

	private makeQueueWriter(deviceId: string, initial?: PersonalPlaybackState) {
		return new RevisionWriter(
			this.queueController.signal,
			(signal) => readPlaybackState(deviceId, signal),
			async (sample: QueueSample, previous, signal) => {
				const state = await writePlaybackState(
					{
						device_id: deviceId,
						track_ids: sample.trackIds,
						current_id: sample.currentId,
						...(Object.hasOwn(previous, 'current_index')
							? { current_index: sample.currentIndex }
							: {}),
						position_ms: sample.position,
						revision: previous.revision
					},
					signal
				);
				const playing =
					sample.playing || !sample.currentId ? sample.currentId : state.now_playing_id;
				if (playing === state.now_playing_id || signal.aborted) return state;
				return writeNowPlaying(
					{
						device_id: deviceId,
						track_id: playing,
						position_ms: sample.position,
						revision: state.revision
					},
					signal
				);
			},
			initial
		);
	}

	adoptCopiedQueue(state: PersonalPlaybackState) {
		if (state.device_id !== this.deviceId) return;
		this.queueController.abort();
		this.queueController = new AbortController();
		this.queueWriter = this.makeQueueWriter(state.device_id, state);
		this.hasQueue = state.track_ids.length > 0;
	}

	queue(sample: QueueSample) {
		if (sample.trackIds.length > 10000) return;
		this.hasQueue = sample.trackIds.length > 0;
		this.queueWriter?.update(sample);
	}

	episode(id: string, position: number, completed: boolean) {
		let writer = this.episodes.get(id);
		if (!writer) {
			writer = new RevisionWriter(
				this.controller.signal,
				(signal) => readEpisodeProgress(id, signal),
				(sample: { position_ms: number; completed: boolean }, previous, signal) =>
					writeEpisodeProgress(id, { ...sample, revision: previous.revision }, signal)
			);
			if (this.episodes.size >= 32) {
				const oldest = this.episodes.keys().next().value;
				if (oldest) this.episodes.delete(oldest);
			}
			this.episodes.set(id, writer);
		}
		writer.update({ position_ms: position, completed });
	}

	close() {
		this.controller.abort();
		this.queueController.abort();
		this.episodes.clear();
	}
}
