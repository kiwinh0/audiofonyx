/** Enter and Escape that belong to an input method (Japanese, Chinese, Korean…), not to the page. */
export function isComposing(event: Pick<KeyboardEvent, 'isComposing' | 'keyCode'>): boolean {
	// Safari reports the Enter that ends a composition as finished, but still with code 229.
	return event.isComposing || event.keyCode === 229;
}

/** Position to focus when Tab would leave a dialog, or null to let the browser move. */
export function wrapFocus(current: number, count: number, backwards: boolean): number | null {
	if (count === 0) return null;
	if (backwards) return current <= 0 ? count - 1 : null;
	return current < 0 || current === count - 1 ? 0 : null;
}

const focusable =
	'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

/** Keeps Tab inside a dialog. */
export function trapTab(event: KeyboardEvent, dialog: HTMLElement | undefined) {
	if (event.key !== 'Tab' || !dialog) return;
	const items = Array.from(dialog.querySelectorAll<HTMLElement>(focusable)).filter(
		(element) => element.offsetParent !== null
	);
	const active = document.activeElement;
	const position = items.findIndex((element) => element === active);
	// An open list inside the dialog holds the focus itself and knows where Tab goes.
	if (position < 0 && active !== dialog && dialog.contains(active)) return;
	const target = wrapFocus(position, items.length, event.shiftKey);
	if (target !== null) items[target].focus();
	if (target !== null || items.length === 0) event.preventDefault();
}
