// Global confirmation dialog: a promise-based replacement for window.confirm
// so destructive actions use the app's own modal instead of the browser dialog.

export interface ConfirmOptions {
	title: string;
	message?: string;
	confirmLabel?: string;
	cancelLabel?: string;
	danger?: boolean;
}

interface PendingConfirm extends ConfirmOptions {
	resolve: (value: boolean) => void;
}

class ConfirmStore {
	current = $state<PendingConfirm | null>(null);

	ask(options: ConfirmOptions): Promise<boolean> {
		if (this.current) this.current.resolve(false);
		return new Promise((resolve) => {
			this.current = { ...options, resolve };
		});
	}

	answer(value: boolean) {
		const pending = this.current;
		this.current = null;
		pending?.resolve(value);
	}
}

export const confirmDialog = new ConfirmStore();

export function askConfirm(options: ConfirmOptions): Promise<boolean> {
	return confirmDialog.ask(options);
}
