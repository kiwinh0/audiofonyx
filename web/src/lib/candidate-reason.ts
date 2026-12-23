import { isMessageKey, tr } from './i18n.svelte.js';

/** Puts in words a reason such as "title_match 87". Older requests keep plain sentences. */
export function candidateReason(reason: string): string {
	const [code, ...value] = reason.split(' ');
	const key = `downloads.reason.${code}`;
	return isMessageKey(key) ? tr(key, { value: value.join(' ') }) : reason;
}
