import { describe, expect, it } from 'vitest';
import { AnswerOrder, LatestRequest } from './latest.js';

describe('LatestRequest', () => {
	it('cancels only the request that was replaced', () => {
		const requests = new LatestRequest();
		const first = requests.start();
		const second = requests.start();
		expect(first.aborted).toBe(true);
		expect(second.aborted).toBe(false);
		requests.cancel();
		expect(second.aborted).toBe(true);
	});
});

describe('AnswerOrder', () => {
	it('shows answers as they come but never goes back to an older one', () => {
		const answers = new AnswerOrder();
		const first = answers.send();
		const second = answers.send();
		const third = answers.send();
		expect(answers.accept(first)).toBe(true);
		expect(answers.accept(third)).toBe(true);
		expect(answers.accept(second)).toBe(false);
	});
});
