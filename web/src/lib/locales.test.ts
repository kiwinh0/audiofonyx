import { readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { languages } from './i18n.svelte.js';

const folder = new URL('./locales/', import.meta.url);
const read = (language: string) =>
	JSON.parse(readFileSync(new URL(`${language}.json`, folder), 'utf8')) as Record<string, string>;
const english = read('en');
const placeholders = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort().join();

/** The plural forms a language has besides the two every file carries. */
function extraForms(language: string): string[] {
	const forms = new Intl.PluralRules(language).resolvedOptions().pluralCategories;
	return forms.filter((form) => form === 'two' || form === 'few');
}

const plurals = Object.keys(english).filter(
	(key) =>
		/(Many|Other|\.other)$/.test(key) &&
		Object.hasOwn(english, key.replace(/Many$|Other$/, 'One').replace(/\.other$/, '.one'))
);

describe('language files', () => {
	it('has one for each language on offer', () => {
		expect(readdirSync(folder).sort()).toEqual(languages.map((name) => `${name}.json`).sort());
		expect(plurals.length).toBeGreaterThan(20);
	});

	it.each(languages)('%s says everything, with the same values', (language) => {
		const texts = read(language);
		const expected = [
			...Object.keys(english),
			...plurals.flatMap((key) => extraForms(language).map((form) => `${key}#${form}`))
		];
		expect(Object.keys(texts).filter((key) => !expected.includes(key))).toEqual([]);
		expect(expected.filter((key) => !texts[key]?.trim())).toEqual([]);
		expect(
			expected.filter(
				(key) => placeholders(texts[key]) !== placeholders(english[key.replace(/#.*/, '')])
			)
		).toEqual([]);
	});
});
