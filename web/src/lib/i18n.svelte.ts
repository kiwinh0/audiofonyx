import english from './locales/en.json';

export type MessageKey = keyof typeof english;
type Dictionary = Record<string, string>;

// In the order of the language menu. Each one has a file in ./locales.
export const languageNames = {
	en: 'English',
	zh: '简体中文',
	hi: 'हिन्दी',
	es: 'Español',
	ar: 'العربية',
	fr: 'Français',
	bn: 'বাংলা',
	pt: 'Português',
	ru: 'Русский',
	de: 'Deutsch',
	ja: '日本語',
	it: 'Italiano',
	tr: 'Türkçe',
	ko: '한국어',
	id: 'Bahasa Indonesia',
	pl: 'Polski',
	ur: 'اردو',
	nl: 'Nederlands',
	fa: 'فارسی',
	el: 'Ελληνικά'
} as const;
export type Language = keyof typeof languageNames;
export const languages = Object.keys(languageNames) as Language[];
export const languageStorageKey = 'audiofonyx.language';
export const defaultLanguage: Language = 'en';

const loaders = import.meta.glob<Dictionary>(['./locales/*.json', '!./locales/en.json'], {
	import: 'default'
});
// Not reactive: `current` changes only once its texts are here.
// eslint-disable-next-line svelte/prefer-svelte-reactivity
const dictionaries = new Map<Language, Dictionary>([['en', english]]);

/** The saved language, else the browser's, else English. */
export function chooseLanguage(saved: unknown, browser?: string): Language {
	const code = browser?.split('-')[0].toLowerCase();
	return (
		languages.find((language) => language === saved) ??
		languages.find((language) => language === code) ??
		defaultLanguage
	);
}

function readLanguage(): Language {
	if (typeof window === 'undefined') return defaultLanguage;
	let saved: string | null = null;
	try {
		saved = window.localStorage.getItem(languageStorageKey);
	} catch {
		/* Storage is blocked; the browser language still applies. */
	}
	return chooseLanguage(saved, navigator.language);
}

let current = $state<Language>(defaultLanguage);
let requested: Language = defaultLanguage;

export const locale = {
	get language() {
		return current;
	}
};

export function directionOf(language: Language): 'rtl' | 'ltr' {
	return ['ar', 'fa', 'ur'].includes(language) ? 'rtl' : 'ltr';
}

/** Fetches the texts of a language, once. */
export async function loadLanguage(language: Language): Promise<void> {
	if (dictionaries.has(language)) return;
	dictionaries.set(language, await loaders[`./locales/${language}.json`]());
}

async function show(language: Language): Promise<void> {
	requested = language;
	await loadLanguage(language);
	// Another language was picked while this one was loading.
	if (requested !== language) return;
	current = language;
	if (typeof document !== 'undefined') {
		document.documentElement.lang = language;
		document.documentElement.dir = directionOf(language);
	}
}

/** Shows the page in the reader's language, or in English if its texts cannot be fetched. */
export async function startLanguage(): Promise<void> {
	await show(readLanguage()).catch(() => show(defaultLanguage));
}

export async function setLanguage(next: Language): Promise<void> {
	await show(next);
	if (current !== next) return;
	try {
		if (typeof window !== 'undefined') window.localStorage.setItem(languageStorageKey, next);
	} catch {
		/* The selection still applies until the browser reloads. */
	}
}

const rightToLeftText = /[\u0590-\u08ff\ufb1d-\ufefc]/;

const FIRST_STRONG_ISOLATE = String.fromCharCode(0x2068);
const POP_ISOLATE = String.fromCharCode(0x2069);

/** Keeps a title or a number from reordering the punctuation around it. */
function isolate(language: Language, value: string | number): string {
	const text = String(value);
	return directionOf(language) === 'rtl' || rightToLeftText.test(text)
		? FIRST_STRONG_ISOLATE + text + POP_ISOLATE
		: text;
}

export function translate(
	language: Language,
	key: MessageKey,
	args?: Record<string, string | number>
): string {
	return fill(language, dictionaries.get(language)?.[key] ?? english[key], args);
}

function fill(language: Language, message: string, args?: Record<string, string | number>): string {
	return args
		? message.replace(/\{(\w+)\}/g, (match, name: string) =>
				Object.hasOwn(args, name) ? isolate(language, args[name]) : match
			)
		: message;
}

export function tr(key: MessageKey, args?: Record<string, string | number>): string {
	return translate(current, key, args);
}

export function isMessageKey(key: string): key is MessageKey {
	return Object.hasOwn(english, key);
}

export function formatLocalDate(value: string | Date, options: Intl.DateTimeFormatOptions): string {
	const time = typeof value === 'string' ? Date.parse(value) : value.getTime();
	return Number.isNaN(time) ? '' : new Intl.DateTimeFormat(current, options).format(time);
}

/**
 * Says a count in the current language. Languages with more forms than one and
 * many keep the others beside the plural, as in "library.trackCountMany#few".
 */
export function pluralMessage(count: number, one: MessageKey, other: MessageKey): string {
	const form = new Intl.PluralRules(current).select(count);
	const args = { count: new Intl.NumberFormat(current).format(count) };
	const special = dictionaries.get(current)?.[`${other}#${form}`];
	if (special) return fill(current, special, args);
	return tr(form === 'one' ? one : other, args);
}
