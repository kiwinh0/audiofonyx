import type { PersonalPlaybackState, Track } from '#lib/api/client.js';

export const maxSnapshotTracks = 100;

export function selectedOccurrence(state: PersonalPlaybackState): number {
	const selected = state.current_index;
	if (typeof selected === 'number') {
		return Number.isSafeInteger(selected) &&
			selected >= 0 &&
			state.track_ids[selected] === state.current_id
			? selected
			: -1;
	}
	const first = state.track_ids.indexOf(state.current_id);
	return first >= 0 && first === state.track_ids.lastIndexOf(state.current_id) ? first : -1;
}

export function validDeviceSnapshot(state: PersonalPlaybackState) {
	return (
		state.track_ids.length > 0 &&
		state.track_ids.length <= maxSnapshotTracks &&
		selectedOccurrence(state) >= 0 &&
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
	const index = selectedOccurrence(snapshot);
	const duration = tracks[index].duration_ms;
	const position = duration > 0 ? Math.min(duration, snapshot.position_ms) : snapshot.position_ms;
	return { tracks, index, seconds: position / 1000 };
}
