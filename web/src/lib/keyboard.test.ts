import { describe, expect, it } from 'vitest';
import { isComposing, wrapFocus } from './keyboard.js';

describe('input method composition', () => {
	it('recognises both ways browsers report it', () => {
		expect(isComposing({ isComposing: true, keyCode: 13 })).toBe(true);
		expect(isComposing({ isComposing: false, keyCode: 229 })).toBe(true);
		expect(isComposing({ isComposing: false, keyCode: 13 })).toBe(false);
	});
});

describe('focus inside a dialog', () => {
	it('wraps at the ends and leaves the middle to the browser', () => {
		expect(wrapFocus(2, 3, false)).toBe(0);
		expect(wrapFocus(0, 3, true)).toBe(2);
		expect(wrapFocus(1, 3, false)).toBeNull();
		expect(wrapFocus(1, 3, true)).toBeNull();
	});

	it('comes back in when the focus was lost', () => {
		expect(wrapFocus(-1, 3, false)).toBe(0);
		expect(wrapFocus(-1, 3, true)).toBe(2);
		expect(wrapFocus(-1, 0, false)).toBeNull();
	});
});
