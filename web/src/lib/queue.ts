export type RepeatMode = 'off' | 'all' | 'one';

type Random = () => number;

export function manualNextIndex(current: number, length: number, repeat: RepeatMode): number {
	if (length <= 0 || current < 0 || current >= length) return -1;
	if (current < length - 1) return current + 1;
	if (repeat === 'all') return 0;
	return -1;
}

// While shuffling, the queue on screen keeps its order and these lists say in
// which order its positions are played: each one once per round.

export function shuffledOrder(first: number, length: number, random: Random = Math.random) {
	const rest = Array.from({ length }, (_, index) => index).filter((index) => index !== first);
	for (let last = rest.length - 1; last > 0; last--) {
		const other = Math.floor(random() * (last + 1));
		[rest[last], rest[other]] = [rest[other], rest[last]];
	}
	return [first, ...rest];
}

/** A new round that does not start with the track that has just finished. */
export function nextRound(finished: number, length: number, random: Random = Math.random) {
	const others = Math.floor(random() * (length - 1));
	return shuffledOrder(others < finished ? others : others + 1, length, random);
}

export function orderAfterInsert(
	order: number[],
	current: number,
	at: number,
	count: number,
	playNext: boolean,
	random: Random = Math.random
): number[] {
	const next = order.map((index) => (index >= at ? index + count : index));
	const start = next.indexOf(current >= at ? current + count : current) + 1;
	for (let added = 0; added < count; added++) {
		const place = playNext
			? start + added
			: start + Math.floor(random() * (next.length - start + 1));
		next.splice(place, 0, at + added);
	}
	return next;
}

export function orderAfterRemove(order: number[], removed: number): number[] {
	return order
		.filter((index) => index !== removed)
		.map((index) => (index > removed ? index - 1 : index));
}

export function orderAfterMove(order: number[], from: number, to: number): number[] {
	return order.map((index) => {
		if (index === from) return to;
		if (from < index && index <= to) return index - 1;
		if (to <= index && index < from) return index + 1;
		return index;
	});
}

/** The listener picked a track: it plays now and the rest of the round follows. */
export function orderAfterJump(order: number[], current: number, chosen: number): number[] {
	if (chosen === current) return order;
	const next = order.filter((index) => index !== chosen);
	next.splice(next.indexOf(current) + 1, 0, chosen);
	return next;
}
