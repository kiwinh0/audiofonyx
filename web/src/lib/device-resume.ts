import type { PersonalPlaybackState, Track } from '#lib/api/client.js';

export const maxSnapshotTracks = 100;

export function validDeviceSnapshot(state: PersonalPlaybackState) {
	return (
		state.track_ids.length > 0 &&
		state.track_ids.length <= maxSnapshotTracks &&
		state.track_ids.includes(state.current_id) &&
		Number.isSafeInteger(state.revision) &&
		state.revision > 0 &&
		Number.isSafeInteger(state.position_ms) &&
		state.position_ms >= 0
	);
}

export async function hydrateDeviceQueue(
	snapshot: PersonalPlaybackState,
	loadTrack: (id: string) => Promise<Track>
) {
	if (!validDeviceSnapshot(snapshot)) throw new Error('Unsupported device queue');
	const ids = [...new Set(snapshot.track_ids)];
	const byId = new Map<string, Track>();
	// Bound simultaneous requests, never silently drop unavailable tracks.
	for (let start = 0; start < ids.length; start += 6) {
		await Promise.all(
			ids.slice(start, start + 6).map(async (id) => {
				const track = await loadTrack(id);
				if (track.id !== id) throw new Error('Unexpected track response');
				byId.set(id, track);
			})
		);
	}
	const tracks = snapshot.track_ids.map((id) => byId.get(id)!);
	const index = snapshot.track_ids.indexOf(snapshot.current_id);
	const duration = tracks[index].duration_ms;
	const position = duration > 0 ? Math.min(duration, snapshot.position_ms) : snapshot.position_ms;
	return { tracks, index, seconds: position / 1000 };
}
