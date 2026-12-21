// Minimal LRC (synced lyrics) parser.

export interface LyricLine {
	/** Start time in seconds. */
	time: number;
	text: string;
}

const TIMESTAMP = /\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?\]/g;

export function parseLrc(source: string): LyricLine[] {
	const lines: LyricLine[] = [];
	for (const rawLine of source.split(/\r?\n/)) {
		TIMESTAMP.lastIndex = 0;
		const stamps: number[] = [];
		let lastEnd = 0;
		let match: RegExpExecArray | null;
		while ((match = TIMESTAMP.exec(rawLine)) !== null) {
			const minutes = Number(match[1]);
			const seconds = Number(match[2]);
			const fraction = match[3] ? Number(`0.${match[3]}`) : 0;
			stamps.push(minutes * 60 + seconds + fraction);
			lastEnd = match.index + match[0].length;
		}
		if (stamps.length === 0) continue;
		const text = rawLine.slice(lastEnd).trim();
		for (const time of stamps) lines.push({ time, text });
	}
	lines.sort((a, b) => a.time - b.time);
	return lines;
}

/** Index of the last line whose timestamp is at or before `position`, or -1. */
export function activeLineIndex(lines: LyricLine[], position: number): number {
	let index = -1;
	for (let i = 0; i < lines.length; i += 1) {
		if (lines[i].time <= position) index = i;
		else break;
	}
	return index;
}
