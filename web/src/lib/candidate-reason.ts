import { tr } from './i18n.svelte.js';
import { messages, type MessageKey } from './messages.js';

/** Puts in words a reason such as "title_match 87". Older requests keep plain sentences. */
export function candidateReason(reason: string): string {
	const [code, ...value] = reason.split(' ');
	const key = `downloads.reason.${code}`;
	return Object.hasOwn(messages, key) ? tr(key as MessageKey, { value: value.join(' ') }) : reason;
}
