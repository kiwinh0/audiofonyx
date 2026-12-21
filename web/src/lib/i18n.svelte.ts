import { messages, type MessageKey } from './messages.js';

export const languages = ['en', 'es'] as const;
export type Language = (typeof languages)[number];
export const languageStorageKey = 'audiofonyx.language';
export const defaultLanguage: Language = 'en';

export function normalizeLanguage(value: unknown): Language {
	return value === 'es' ? 'es' : defaultLanguage;
}

function readLanguage(): Language {
	try {
		return normalizeLanguage(
			typeof window === 'undefined' ? undefined : window.localStorage.getItem(languageStorageKey)
		);
	} catch {
		return defaultLanguage;
	}
}

let current = $state<Language>(readLanguage());

export const locale = {
	get language() {
		return current;
	}
};

export function applyDocumentLanguage(): void {
	if (typeof document !== 'undefined') document.documentElement.lang = current;
}

export function setLanguage(next: Language): void {
	current = normalizeLanguage(next);
	applyDocumentLanguage();
	try {
		if (typeof window !== 'undefined') window.localStorage.setItem(languageStorageKey, current);
	} catch {
		/* The selection still applies until the browser reloads. */
	}
}

export function translate(
	language: Language,
	key: MessageKey,
	args?: Record<string, string | number>
): string {
	const message = messages[key][normalizeLanguage(language) === 'es' ? 1 : 0];
	return args
		? message.replace(/\{(\w+)\}/g, (match, name: string) => String(args[name] ?? match))
		: message;
}

export function tr(key: MessageKey, args?: Record<string, string | number>): string {
	return translate(current, key, args);
}

export function formatLocalDate(value: string | Date, options: Intl.DateTimeFormatOptions): string {
	const time = typeof value === 'string' ? Date.parse(value) : value.getTime();
	return Number.isNaN(time) ? '' : new Intl.DateTimeFormat(current, options).format(time);
}

export function pluralMessage(count: number, one: MessageKey, other: MessageKey): string {
	const key = new Intl.PluralRules(current).select(count) === 'one' ? one : other;
	return tr(key, { count: new Intl.NumberFormat(current).format(count) });
}
