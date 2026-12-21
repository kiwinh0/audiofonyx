export type RepeatMode = 'off' | 'all' | 'one';

export function manualNextIndex(
	current: number,
	length: number,
	shuffle: boolean,
	repeat: RepeatMode
): number {
	if (length <= 0 || current < 0 || current >= length) return -1;
	if (shuffle && length > 1) {
		if (length === 2) return 1 - current;
		let index = current;
		while (index === current) index = Math.floor(Math.random() * length);
		return index;
	}
	if (current < length - 1) return current + 1;
	if (repeat === 'all') return 0;
	return -1;
}

export function endedIndex(
	current: number,
	length: number,
	shuffle: boolean,
	repeat: RepeatMode
): { index: number; replay: boolean } {
	if (length <= 0 || current < 0 || current >= length) return { index: -1, replay: false };
	if (repeat === 'one') return { index: current, replay: true };
	return { index: manualNextIndex(current, length, shuffle, repeat), replay: false };
}
