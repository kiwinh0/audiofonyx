// The session must be created before any authenticated photo request. An
// optional upload is a separate outcome and cannot undo the account.
export async function finishSetupAvatar(
	install: () => Promise<unknown>,
	onCreated: () => void | Promise<void>,
	upload?: () => Promise<unknown>
): Promise<'none' | 'saved' | 'unconfirmed'> {
	await install();
	await onCreated();
	if (!upload) return 'none';
	try {
		await upload();
		return 'saved';
	} catch {
		return 'unconfirmed';
	}
}
