/** Formats seconds as m:ss (or h:mm:ss for long tracks). */
export function formatTime(seconds: number): string {
	if (!Number.isFinite(seconds) || seconds <= 0) return '0:00';
	const total = Math.floor(seconds);
	const h = Math.floor(total / 3600);
	const m = Math.floor((total % 3600) / 60);
	const s = total % 60;
	if (h > 0) return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
	return `${m}:${String(s).padStart(2, '0')}`;
}

/** Formats a millisecond duration for lists; empty/invalid durations show a dash. */
export function formatDurationMs(ms: number): string {
	if (!Number.isFinite(ms) || ms <= 0) return '—';
	return formatTime(Math.floor(ms / 1000));
}

/** Formats a count with its singular or plural label. */
export function formatCount(count: number, singular: string, plural: string): string {
	return `${count} ${count === 1 ? singular : plural}`;
}
