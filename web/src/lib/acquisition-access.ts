import { createWanted, submitMusicRequest, type WantedInput } from '#lib/api/client.js';
import { getContext, setContext } from 'svelte';
const key = Symbol('acquisition-access');
export function provideAcquisitionAccess(canDownload: () => boolean) {
	setContext(key, canDownload);
}
export function useAcquisitionAccess() {
	const canDownload = getContext<() => boolean>(key) ?? (() => false);
	return {
		get admin() {
			return canDownload();
		},
		submit(input: WantedInput) {
			return canDownload() ? createWanted(input) : submitMusicRequest(input);
		}
	};
}
