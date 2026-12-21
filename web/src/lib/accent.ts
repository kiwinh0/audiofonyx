export const accentChoices = ['green', 'blue', 'violet', 'amber'] as const;
export type Accent = (typeof accentChoices)[number];
export const defaultAccent: Accent = 'green';
export const accentStorageKey = 'audiofonyx.accent';

export function normalizeAccent(value: unknown): Accent {
	return accentChoices.find((choice) => choice === value) ?? defaultAccent;
}

export function applyAccent(root: HTMLElement, value: unknown): Accent {
	const accent = normalizeAccent(value);
	if (accent === defaultAccent) delete root.dataset.accent;
	else root.dataset.accent = accent;
	return accent;
}

export function setAccent(root: HTMLElement, value: unknown, storage?: Storage): Accent {
	const accent = applyAccent(root, value);
	try {
		const previous = storage ?? window.localStorage;
		if (accent === defaultAccent) previous.removeItem(accentStorageKey);
		else previous.setItem(accentStorageKey, accent);
	} catch {
		/* The visual choice still applies if storage is unavailable. */
	}
	return accent;
}
