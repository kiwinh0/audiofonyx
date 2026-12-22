import { describe, expect, it, vi } from 'vitest';
import { copyIssuedToken } from './copy-issued-token.js';

function setup(secure: boolean, granted: boolean) {
	const copy = vi.fn<(text: string) => Promise<void>>().mockResolvedValue(undefined);
	const fallback = vi.fn<(command: string) => boolean>().mockReturnValue(granted);
	const previous = { focus: vi.fn(), isConnected: true };
	const field = {
		value: 'fixture-only',
		isConnected: true,
		ownerDocument: {
			activeElement: previous,
			defaultView: { isSecureContext: secure, navigator: { clipboard: { writeText: copy } } },
			execCommand: fallback
		},
		focus: vi.fn(),
		select: vi.fn(),
		selectionStart: 0,
		selectionEnd: 0,
		setSelectionRange(start: number, end: number) {
			this.selectionStart = start;
			this.selectionEnd = end;
		}
	};
	return { copy, fallback, field, previous, input: field as unknown as HTMLTextAreaElement };
}

describe('copy issued access token', () => {
	it('uses the modern secure clipboard without changing the selection', async () => {
		const { copy, fallback, field, input } = setup(true, false);
		await expect(copyIssuedToken(input)).resolves.toBe('copied');
		expect(copy).toHaveBeenCalledWith(field.value);
		expect(fallback).not.toHaveBeenCalled();
		expect(field.focus).not.toHaveBeenCalled();
	});

	it('copies synchronously on HTTP while transient click activation remains', async () => {
		const { copy, fallback, field, previous, input } = setup(false, true);
		fallback.mockImplementation(() => {
			expect(field.selectionStart).toBe(0);
			expect(field.selectionEnd).toBe(field.value.length);
			return true;
		});
		const result = copyIssuedToken(input);
		expect(fallback).toHaveBeenCalledWith('copy');
		await expect(result).resolves.toBe('copied');
		expect(copy).not.toHaveBeenCalled();
		expect(previous.focus).toHaveBeenCalled();
	});

	it('selects the visible token when the browser denies automatic copying', async () => {
		const { copy, fallback, field, previous, input } = setup(true, false);
		copy.mockRejectedValue(new Error('permission denied'));
		await expect(copyIssuedToken(input)).resolves.toBe('selected');
		expect(fallback).toHaveBeenCalledWith('copy');
		expect(field.selectionEnd).toBe(field.value.length);
		expect(previous.focus).not.toHaveBeenCalled();
	});

	it('does not report success when the legacy command throws', async () => {
		const { fallback, field, input } = setup(false, false);
		fallback.mockImplementation(() => {
			throw new Error('not supported');
		});
		await expect(copyIssuedToken(input)).resolves.toBe('selected');
		expect(field.selectionEnd).toBe(field.value.length);
	});

	it('does not select a token after its modal is removed', async () => {
		const { copy, fallback, field, input } = setup(true, true);
		copy.mockImplementation(() => {
			field.isConnected = false;
			return Promise.reject(new Error('permission denied'));
		});
		await expect(copyIssuedToken(input)).resolves.toBe('unavailable');
		expect(fallback).not.toHaveBeenCalled();
		expect(field.focus).not.toHaveBeenCalled();
	});
});
