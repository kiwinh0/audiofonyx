const viewportPadding = 12;
const anchorGap = 6;

type Box = Pick<DOMRect, 'left' | 'right' | 'top' | 'bottom'>;

/** Where a menu fits on screen: under its button, or over it when there is no room below. */
export function menuPosition(
	anchor: Box,
	menu: { width: number; height: number },
	viewport: { width: number; height: number },
	alignLeft: boolean
): { top: number; left: number } {
	const below = anchor.bottom + anchorGap;
	const above = anchor.top - anchorGap - menu.height;
	const fitsBelow = below + menu.height <= viewport.height - viewportPadding;
	const top = !fitsBelow && above >= viewportPadding ? above : below;
	const left = alignLeft ? anchor.left : anchor.right - menu.width;
	const clamp = (value: number, limit: number) =>
		Math.max(viewportPadding, Math.min(value, limit - viewportPadding));
	return {
		top: clamp(top, viewport.height - menu.height),
		left: clamp(left, viewport.width - menu.width)
	};
}

/** Places a fixed menu next to its button. `end` is the side where a line of text ends. */
export function placeMenu(menu: HTMLElement, trigger: HTMLElement, align: 'start' | 'end') {
	const rtl = getComputedStyle(trigger).direction === 'rtl';
	const { top, left } = menuPosition(
		trigger.getBoundingClientRect(),
		menu.getBoundingClientRect(),
		{ width: window.innerWidth, height: window.innerHeight },
		(align === 'start') !== rtl
	);
	menu.style.top = `${top}px`;
	menu.style.left = `${left}px`;
}
