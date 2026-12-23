import { describe, expect, it } from 'vitest';
import {
	manualNextIndex,
	nextRound,
	orderAfterInsert,
	orderAfterJump,
	orderAfterMove,
	orderAfterRemove,
	shuffledOrder
} from './queue.js';

const sorted = (order: number[]) => [...order].sort((a, b) => a - b);

describe('manualNextIndex', () => {
	it('advances normally and stops at the end', () => {
		expect(manualNextIndex(0, 3, 'off')).toBe(1);
		expect(manualNextIndex(2, 3, 'off')).toBe(-1);
	});

	it('wraps with repeat all', () => {
		expect(manualNextIndex(2, 3, 'all')).toBe(0);
	});
});

describe('shuffled order', () => {
	it('holds every position once, starting with the current one', () => {
		const order = shuffledOrder(3, 6);
		expect(order[0]).toBe(3);
		expect(sorted(order)).toEqual([0, 1, 2, 3, 4, 5]);
	});

	it('never starts a new round with the track that just finished', () => {
		for (let finished = 0; finished < 4; finished++)
			for (const value of [0, 0.34, 0.67, 0.999]) {
				const order = nextRound(finished, 4, () => value);
				expect(order[0]).not.toBe(finished);
				expect(sorted(order)).toEqual([0, 1, 2, 3]);
			}
	});

	it('plays an addition next, or somewhere in what is left of the round', () => {
		expect(orderAfterInsert([2, 0, 1], 0, 1, 2, true)).toEqual([4, 0, 1, 2, 3]);
		for (const value of [0, 0.5, 0.999]) {
			const order = orderAfterInsert([2, 0, 1], 0, 3, 2, false, () => value);
			expect(order.slice(0, 2)).toEqual([2, 0]);
			expect(sorted(order)).toEqual([0, 1, 2, 3, 4]);
		}
	});

	it('follows tracks that are removed, moved or picked', () => {
		expect(orderAfterRemove([2, 0, 3, 1], 0)).toEqual([1, 2, 0]);
		expect(orderAfterMove([2, 0, 3, 1], 0, 2)).toEqual([1, 2, 3, 0]);
		expect(orderAfterMove([2, 0, 3, 1], 3, 1)).toEqual([3, 0, 1, 2]);
		expect(orderAfterJump([2, 0, 3, 1], 0, 1)).toEqual([2, 0, 1, 3]);
		expect(orderAfterJump([2, 0, 3, 1], 0, 2)).toEqual([0, 2, 3, 1]);
	});
});
