export type TokenCopyResult = 'copied' | 'selected' | 'unavailable';

/** Copy only the visible, one-time value and leave it selected if copying fails. */
export async function copyIssuedToken(field: HTMLTextAreaElement): Promise<TokenCopyResult> {
	const value = field.value;
	const doc = field.ownerDocument;
	const view = doc.defaultView;
	if (!value || !field.isConnected) return 'unavailable';

	if (view?.isSecureContext) {
		try {
			const clipboard = view.navigator.clipboard;
			if (clipboard?.writeText) {
				await clipboard.writeText(value);
				return 'copied';
			}
		} catch {
			// A browser can deny clipboard access even in a secure context.
		}
	}

	if (!field.isConnected || field.value !== value) return 'unavailable';
	const previous = doc.activeElement;
	try {
		field.focus({ preventScroll: true });
		field.select();
		field.setSelectionRange(0, value.length);
	} catch {
		return 'unavailable';
	}
	if (field.selectionStart !== 0 || field.selectionEnd !== value.length) return 'unavailable';

	try {
		// In an HTTP context this runs synchronously during the original click.
		if (!doc.execCommand?.('copy')) return 'selected';
	} catch {
		return 'selected';
	}

	field.setSelectionRange(0, 0);
	if (
		previous &&
		previous !== field &&
		previous.isConnected &&
		'focus' in previous &&
		typeof previous.focus === 'function'
	) {
		(previous as HTMLElement).focus({ preventScroll: true });
	}
	return 'copied';
}
