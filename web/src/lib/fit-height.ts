/**
 * Makes a scrolling box fill the height the window has left below it, so that the
 * box scrolls and the page does not.
 */
export function fitHeight(box: HTMLElement): () => void {
	const fit = () => {
		// offsetTop ignores the transforms of the page entrance animation.
		let top = 0;
		for (let node: HTMLElement | null = box; node; node = node.offsetParent as HTMLElement | null)
			top += node.offsetTop;
		const main = box.closest('main');
		const below = main ? parseFloat(getComputedStyle(main).paddingBottom) : 0;
		box.style.height = `${Math.max(220, Math.floor(window.innerHeight - top - below - 1))}px`;
	};
	const observer = new ResizeObserver(fit);
	// The border box also grows when the player opens and adds bottom padding.
	observer.observe(box.closest('main') ?? document.body, { box: 'border-box' });
	window.addEventListener('resize', fit);
	fit();
	return () => {
		observer.disconnect();
		window.removeEventListener('resize', fit);
		box.style.height = '';
	};
}
