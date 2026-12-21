export type HomePlayback = 'editorial' | 'paused' | 'playing' | 'loading';

export function homePlayback({
	hasTrack,
	position,
	duration,
	error,
	playing,
	playWhenReady
}: {
	hasTrack: boolean;
	position: number;
	duration: number;
	error: string | null;
	playing: boolean;
	playWhenReady: boolean;
}): HomePlayback {
	if (!hasTrack || error) return 'editorial';
	if (playing) return 'playing';
	if (playWhenReady) return 'loading';
	if (!Number.isFinite(position) || position <= 0) return 'editorial';
	if (Number.isFinite(duration) && duration > 0 && position >= duration - 0.25) return 'editorial';
	return 'paused';
}
