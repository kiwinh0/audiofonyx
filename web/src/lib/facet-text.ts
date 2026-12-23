import type { Language } from '#lib/i18n.svelte.js';

/** A filter name inside a sentence. German nouns keep their capital. */
export function facetName(name: string, language: Language): string {
	return language === 'de' ? name : name.toLocaleLowerCase(language);
}

/** Text to compare while searching a list of filters, whatever its accents and capitals. */
export function facetSearchText(text: string, language: Language): string {
	return text
		.normalize('NFD')
		.replace(/\p{Diacritic}/gu, '')
		.toLocaleLowerCase(language)
		.replaceAll('ı', 'i') // In Turkish, "Indie" would not be found by typing "indie".
		.trim();
}
