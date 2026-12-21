import { getLibrarySettings, getScanStatus } from './api/client.js';

// A browsing session should not request administrative maintenance data.
export async function loadLibraryMaintenance(admin: boolean, signal: AbortSignal) {
	if (!admin || signal.aborted) return null;
	const [settings, status] = await Promise.allSettled([
		getLibrarySettings(signal),
		getScanStatus(signal)
	]);
	return {
		settings: settings.status === 'fulfilled' ? settings.value : null,
		scan: status.status === 'fulfilled' ? status.value : null
	};
}
