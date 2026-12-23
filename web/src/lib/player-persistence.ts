import type { Track } from '#lib/api/client.js';
import type { RepeatMode } from '#lib/queue.js';

export function playerStorageKey(accountId: string): string {
	return 'audiofonyx.player-account-v1:' + encodeURIComponent(accountId);
}

export interface PlayerSnapshot {
	queue: Track[];
	index: number;
	shuffle: boolean;
	repeat: RepeatMode;
	volume: number;
	muted: boolean;
	position: number;
}

export function readPlayerSnapshot(raw: string | null): PlayerSnapshot | null {
	try {
		if (!raw) return null;
		const value = JSON.parse(raw) as Partial<PlayerSnapshot> & { positionTrackId?: string };
		if (!Array.isArray(value.queue)) return null;
		const index = Number.isInteger(value.index) ? (value.index ?? 0) : 0;
		const active = value.queue[Math.min(Math.max(index, 0), value.queue.length - 1)];
		const position =
			active &&
			active.id === value.positionTrackId &&
			typeof value.position === 'number' &&
			Number.isFinite(value.position) &&
			value.position >= 0
				? value.position
				: 0;
		return {
			queue: value.queue,
			index,
			shuffle: !!value.shuffle,
			repeat: value.repeat === 'all' || value.repeat === 'one' ? value.repeat : 'off',
			volume: typeof value.volume === 'number' ? value.volume : 1,
			muted: !!value.muted,
			position
		};
	} catch {
		return null;
	}
}

export function writePlayerSnapshot(snapshot: PlayerSnapshot): string {
	return JSON.stringify({
		...snapshot,
		positionTrackId: snapshot.queue[snapshot.index]?.id
	});
}

type Media = Pick<
	HTMLAudioElement,
	'src' | 'currentSrc' | 'readyState' | 'currentTime' | 'duration'
>;

export function hasCurrentMetadata(media: Media): boolean {
	return media.readyState >= 1 && !!media.currentSrc && media.currentSrc === media.src;
}

/**
 * The system or the browser stopped the sound: headphones unplugged, another
 * app playing, a media key. The end of a track, a failure and a change of track
 * also report a pause, but there the listener still wants to hear music.
 */
export function pausedFromOutside(
	media: Pick<HTMLAudioElement, 'paused' | 'ended' | 'error'>
): boolean {
	return media.paused && !media.ended && !media.error;
}

/** After a failure the source only plays again once reloaded, which drops its position. */
export function reloadFailedMedia(
	media: Pick<HTMLAudioElement, 'load' | 'currentTime'>,
	position: number
): number | null {
	media.load();
	if (position <= 0) return null;
	media.currentTime = position;
	return position;
}

/** null means metadata for the requested source is not available yet. */
export function restoreMediaPosition(media: Media, position: number): number | null {
	if (!hasCurrentMetadata(media)) return null;
	const restored = Number.isFinite(media.duration)
		? Math.min(position, Math.max(media.duration, 0))
		: position;
	try {
		media.currentTime = restored;
		return restored;
	} catch {
		return media.currentTime;
	}
}
