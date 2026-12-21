import type { Track } from '#lib/api/client.js';

export type PlayerTrack = Track & {
	podcastEpisode?: { id: string; accountId: string | null };
};

export type PodcastPlayhead = { episodeId: string; trackId: string; position: number };
const MAX_EPISODES = 100;

export function podcastPlayheadsKey(accountId: string): string {
	return `audiofonyx.podcast-playheads-v1.${encodeURIComponent(accountId)}`;
}

export function readPodcastPlayheads(raw: string | null): PodcastPlayhead[] {
	try {
		const value: unknown = JSON.parse(raw ?? '[]');
		if (!Array.isArray(value)) return [];
		return value.filter(isPlayhead).slice(0, MAX_EPISODES);
	} catch {
		return [];
	}
}

function isPlayhead(value: unknown): value is PodcastPlayhead {
	if (!value || typeof value !== 'object') return false;
	const row = value as Partial<PodcastPlayhead>;
	return (
		typeof row.episodeId === 'string' &&
		!!row.episodeId &&
		typeof row.trackId === 'string' &&
		!!row.trackId &&
		typeof row.position === 'number' &&
		Number.isFinite(row.position) &&
		row.position > 0
	);
}

export function updatePodcastPlayheads(
	previous: PodcastPlayhead[],
	episodeId: string,
	trackId: string,
	position: number
): PodcastPlayhead[] {
	if (!Number.isFinite(position) || position < 0) return previous;
	const saved = previous.find((entry) => entry.episodeId === episodeId);
	if ((!saved && position === 0) || (saved?.trackId === trackId && saved.position === position)) {
		return previous;
	}
	const remaining = previous.filter((entry) => entry.episodeId !== episodeId);
	if (position === 0) return remaining;
	return [{ episodeId, trackId, position }, ...remaining].slice(0, MAX_EPISODES);
}

export function playbackForEpisode(
	playheads: PodcastPlayhead[],
	episodeId: string,
	trackId: string
): number {
	return (
		playheads.find((entry) => entry.episodeId === episodeId && entry.trackId === trackId)
			?.position ?? 0
	);
}

export function isPrivatePodcastTrack(track: PlayerTrack): boolean {
	// Old Podcast UI produced this specific synthetic metadata without a marker.
	return (
		Boolean(track.podcastEpisode) ||
		(track.artist_id === '' &&
			track.album_id === '' &&
			track.track_number === 0 &&
			track.codec === '')
	);
}

export function withoutPrivatePodcastTracks<
	T extends {
		queue: PlayerTrack[];
		index: number;
		position: number;
	}
>(snapshot: T): T {
	const queue = snapshot.queue.filter((track) => !isPrivatePodcastTrack(track));
	if (queue.length === snapshot.queue.length) return snapshot;
	const index = snapshot.queue
		.slice(0, Math.max(0, snapshot.index))
		.filter((track) => !isPrivatePodcastTrack(track)).length;
	if (!snapshot.queue[snapshot.index] || isPrivatePodcastTrack(snapshot.queue[snapshot.index])) {
		return { ...snapshot, queue, index: Math.min(index, queue.length - 1), position: 0 };
	}
	return { ...snapshot, queue, index };
}
