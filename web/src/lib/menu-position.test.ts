import { describe, expect, it } from 'vitest';
import { menuPosition } from './menu-position.js';

const viewport = { width: 400, height: 800 };
const menu = { width: 200, height: 300 };
const button = (left: number, top: number) => ({ left, top, right: left + 30, bottom: top + 30 });

describe('menuPosition', () => {
	it('opens under the button, on the asked side', () => {
		expect(menuPosition(button(300, 100), menu, viewport, false)).toEqual({ top: 136, left: 130 });
		expect(menuPosition(button(50, 100), menu, viewport, true)).toEqual({ top: 136, left: 50 });
	});

	it('opens over a button near the bottom', () => {
		expect(menuPosition(button(300, 700), menu, viewport, false).top).toBe(394);
	});

	it('never leaves the screen', () => {
		expect(menuPosition(button(20, 100), menu, viewport, false).left).toBe(12);
		expect(menuPosition(button(350, 100), menu, viewport, true).left).toBe(188);
		expect(menuPosition(button(300, 400), { width: 200, height: 500 }, viewport, false).top).toBe(
			288
		);
	});
});
