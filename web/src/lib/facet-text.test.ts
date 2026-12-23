import { describe, expect, it } from 'vitest';
import { facetName, facetSearchText } from './facet-text.js';

describe('filter names', () => {
	it('are lower case inside a sentence, except German nouns', () => {
		expect(facetName('Künstler', 'de')).toBe('Künstler');
		expect(facetName('Artista', 'es')).toBe('artista');
		expect(facetName('Yıl', 'tr')).toBe('yıl');
	});

	it('are found without accents or capitals in every language', () => {
		expect(facetSearchText(' Música ', 'es')).toBe('musica');
		expect(facetSearchText('Indie', 'tr')).toBe(facetSearchText('indie', 'tr'));
		expect(facetSearchText('İstanbul', 'tr')).toBe('istanbul');
	});
});
