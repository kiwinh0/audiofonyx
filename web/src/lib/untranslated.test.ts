import { readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// Names, formats and examples that read the same in every language.
const sameInAnyLanguage =
	/^(Audiofonyx|· Audiofonyx|Error|Error · Audiofonyx|OpenSubsonic|\/rest|sha256 …|&nbsp;|· auto|audiofonyx\.db \(\+ WAL , SHM \)|Authorization: Bearer &lt;token&gt;|Bohemian Rhapsody|Queen|A Night at the Opera|https:\/\/\S+)$/;

/** The texts written straight into the markup of a component. */
function fixedTexts(source: string): string[] {
	const markup = source.replace(
		/<script[\s\S]*?<\/script>|<style[\s\S]*?<\/style>|<!--[\s\S]*?-->/g,
		''
	);
	let depth = 0;
	let plain = '';
	for (const char of markup) {
		if (char === '{') depth++;
		if (depth === 0) plain += char;
		if (char === '}') depth = Math.max(0, depth - 1);
	}
	return [
		...plain.matchAll(/>([^<>]+)</g),
		...plain.matchAll(/\b(?:aria-label|title|alt|placeholder)="([^"]+)"/g)
	]
		.map((match) => match[1].replace(/\s+/g, ' ').trim())
		.filter((text) => /\p{L}{3}/u.test(text) && !sameInAnyLanguage.test(text));
}

describe('interface texts', () => {
	it('finds fixed texts', () => {
		expect(fixedTexts('<p class="a">Hola {name}</p><img alt="Foto" /><b>{tr("x")}</b>')).toEqual([
			'Hola',
			'Foto'
		]);
	});

	it('come from the dictionary in every page and component', () => {
		const root = new URL('../', import.meta.url);
		const files = readdirSync(root, { recursive: true, encoding: 'utf8' }).filter((name) =>
			name.endsWith('.svelte')
		);
		expect(files.length).toBeGreaterThan(30);
		const found = files.flatMap((name) =>
			fixedTexts(readFileSync(new URL(name, root), 'utf8')).map((text) => `${name}: ${text}`)
		);
		expect(found).toEqual([]);
	});

	it('have a key of their own', () => {
		const folder = new URL('./', import.meta.url);
		const keys = readdirSync(folder)
			.filter((name) => /^messages(-[a-z]+)?\.ts$/.test(name))
			.flatMap((name) => [
				...readFileSync(new URL(name, folder), 'utf8').matchAll(/^\t'([\w.]+)':/gm)
			])
			.map((match) => match[1]);
		expect(keys.length).toBeGreaterThan(500);
		expect(keys.filter((key, index) => keys.indexOf(key) !== index)).toEqual([]);
	});
});
