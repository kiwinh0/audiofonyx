import type { EpisodePlaybackProgress, PodcastEpisode } from '#lib/api/client.js';

export type EpisodeGroup = 'ready' | 'failed' | 'new';

export function isPending(episode: PodcastEpisode): boolean {
	return (
		episode.state === 'queued' || episode.state === 'downloading' || episode.state === 'importing'
	);
}

export function episodeGroup(episode: PodcastEpisode): EpisodeGroup {
	if (episode.state === 'ready' && episode.track_id) return 'ready';
	return episode.state === 'failed' ? 'failed' : 'new';
}

export interface Listening {
	/** Seconds already heard of an unfinished episode. */
	position: number;
	finished: boolean;
}

/** What was last heard on this device wins over the copy the server sent with the page. */
export function listening(
	episode: PodcastEpisode,
	local: number,
	saved?: EpisodePlaybackProgress,
	finishedHere = false
): Listening {
	let position =
		local > 0 ? local : !finishedHere && saved && !saved.completed ? saved.position_ms / 1000 : 0;
	if (episode.duration_ms > 0 && position >= episode.duration_ms / 1000) position = 0;
	return { position, finished: position === 0 && (finishedHere || Boolean(saved?.completed)) };
}

export type LineTone = 'ready' | 'running' | 'missing' | 'waiting';
export interface LinePart {
	tone: LineTone;
	episodes: number;
}

const MAX_PARTS = 40;

function tone(episode: PodcastEpisode): LineTone {
	if (isPending(episode)) return 'running';
	const group = episodeGroup(episode);
	return group === 'ready' ? 'ready' : group === 'failed' ? 'missing' : 'waiting';
}

/** One part per episode; a long feed is drawn as one part per kind, sized by its share. */
export function episodeLine(episodes: PodcastEpisode[]): LinePart[] {
	const tones = episodes.map(tone);
	if (tones.length <= MAX_PARTS) return tones.map((value) => ({ tone: value, episodes: 1 }));
	return (['ready', 'running', 'missing', 'waiting'] as const)
		.map((value) => ({ tone: value, episodes: tones.filter((item) => item === value).length }))
		.filter((part) => part.episodes > 0);
}

/**
 * The episode shown before the reader picks one: the unfinished one heard last, else the newest
 * in the library, else the newest of all. `heardOrder` lists episode ids, latest first.
 */
export function openingEpisode(
	episodes: PodcastEpisode[],
	heardOrder: string[],
	position: (episode: PodcastEpisode) => number
): PodcastEpisode | undefined {
	const place = (episode: PodcastEpisode) => {
		const index = heardOrder.indexOf(episode.id);
		return index < 0 ? heardOrder.length : index;
	};
	const started = episodes
		.filter((episode) => episodeGroup(episode) === 'ready' && position(episode) > 0)
		.sort((a, b) => place(a) - place(b));
	if (started.length > 0) return started[0];
	const newest = [...episodes].sort((a, b) =>
		(b.published_at ?? '').localeCompare(a.published_at ?? '')
	);
	return newest.find((episode) => episodeGroup(episode) === 'ready') ?? newest[0];
}
