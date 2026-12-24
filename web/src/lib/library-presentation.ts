export type LibraryView = 'artists' | 'albums' | 'tracks';

export function libraryViewFromURL(value: string | null): LibraryView {
	return value === 'artists' || value === 'tracks' ? value : 'albums';
}

// Navigation without a change to the view parameter must not undo a manual choice.
export function libraryViewAfterNavigation(
	before: string | null,
	after: string | null
): LibraryView | undefined {
	if (before !== after) return libraryViewFromURL(after);
}
