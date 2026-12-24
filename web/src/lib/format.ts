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

/** A size on disk with the numbers of the language, such as 41.2 GB. */
export function formatBytes(value: number, language: string): string {
	const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
	const bytes = Number.isFinite(value) && value > 0 ? value : 0;
	const unit = Math.min(units.length - 1, Math.max(0, Math.floor(Math.log2(bytes || 1) / 10)));
	const amount = bytes / 1024 ** unit;
	const number = new Intl.NumberFormat(language, {
		maximumFractionDigits: unit > 0 && amount < 100 ? 1 : 0
	});
	const text = `${number.format(amount)} ${units[unit]}`;
	// The Latin unit would jump ahead of the number inside a right-to-left line.
	return ['ar', 'fa', 'ur'].includes(language) ? `\u2066${text}\u2069` : text;
}
