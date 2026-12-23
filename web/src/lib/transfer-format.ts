const unit = (language: string, name: string, value: number, digits: number) =>
	new Intl.NumberFormat(language, {
		style: 'unit',
		unit: name,
		maximumFractionDigits: digits
	}).format(value);

/** Bytes as megabytes, or as gigabytes from one of them on. */
export function formatSize(bytes: number, language: string): string {
	return bytes >= 1e9
		? unit(language, 'gigabyte', bytes / 1e9, 2)
		: unit(language, 'megabyte', bytes / 1e6, 1);
}

export function formatSpeed(bytesPerSecond: number, language: string): string {
	return bytesPerSecond >= 1e6
		? unit(language, 'megabyte-per-second', bytesPerSecond / 1e6, 1)
		: unit(language, 'kilobyte-per-second', bytesPerSecond / 1e3, 0);
}

/** What is left of a transfer, at the speed it has now. */
export function formatTimeLeft(
	{
		downloaded_bytes = 0,
		total_bytes = 0,
		speed = 0
	}: { downloaded_bytes?: number; total_bytes?: number; speed?: number },
	language: string
): string | undefined {
	if (speed <= 0 || total_bytes <= 0) return undefined;
	const seconds = Math.ceil(Math.max(0, total_bytes - downloaded_bytes) / speed);
	return seconds < 60
		? unit(language, 'second', seconds, 0)
		: unit(language, 'minute', Math.round(seconds / 60), 0);
}

/** For example "AAC 128 kbps"; the bitrate is left out when it is not known. */
export function formatAudio({ codec, bitrate }: { codec?: string; bitrate?: number }): string {
	if (!codec) return '—';
	return [codec.toUpperCase(), bitrate && `${Math.round(bitrate / 1000)} kbps`]
		.filter(Boolean)
		.join(' ');
}

/** The points of a small line chart, 100 wide and 40 high, from its highest value. */
export function sparkline(values: number[]): string {
	const top = Math.max(...values);
	if (values.length < 2 || top <= 0) return '';
	return values
		.map(
			(value, index) =>
				`${((index / (values.length - 1)) * 100).toFixed(1)},${(38 - (value / top) * 34).toFixed(1)}`
		)
		.join(' ');
}
