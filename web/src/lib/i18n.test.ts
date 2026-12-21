import { afterEach, describe, expect, it } from 'vitest';
import { defaultLanguage, locale, normalizeLanguage, pluralMessage, setLanguage, tr, translate } from './i18n.svelte.js';
import { messages } from './messages.js';

afterEach(() => setLanguage(defaultLanguage));

describe('interface localization', () => {
	it('uses English when no supported language is saved', () => {
		expect(defaultLanguage).toBe('en');
		for (const language of [undefined, null, '', 'en', 'fr', 'es-MX']) {
			expect(normalizeLanguage(language)).toBe('en');
		}
		expect(normalizeLanguage('es')).toBe('es');
	});

	it('provides both strings with matching interpolation keys for every message', () => {
		for (const [en, es] of Object.values(messages)) {
			expect(en.trim()).not.toBe('');
			expect(es.trim()).not.toBe('');
			expect([...en.matchAll(/\{\w+\}/g)].map((match) => match[0]).sort())
				.toEqual([...es.matchAll(/\{\w+\}/g)].map((match) => match[0]).sort());
		}
		expect(translate('en', 'home.showDetails', { name: 'Audio & Co.' })).toBe('View episodes for Audio & Co.');
	});

	it('changes language and inflects counts without a reload', () => {
		expect(tr('home.heading')).toBe('Home');
		expect(pluralMessage(0, 'home.episodeOne', 'home.episodeMany')).toBe('0 episodes');
		setLanguage('es');
		expect(locale.language).toBe('es');
		expect(tr('home.heading')).toBe('Inicio');
		expect(pluralMessage(1, 'home.episodeOne', 'home.episodeMany')).toBe('1 episodio');
		expect(pluralMessage(2, 'home.episodeOne', 'home.episodeMany')).toBe('2 episodios');
	});

  it('localizes search counts, playback errors, and request duration help', () => {
    expect(pluralMessage(0, 'search.resultOne', 'search.resultMany')).toBe('0 results');
    expect(pluralMessage(1, 'search.trackOne', 'search.trackMany')).toBe('1 track');
    expect(tr('player.trackPlayError')).toBe('Could not play this track.');
    expect(tr('request.durationHelp')).toContain('add the duration later');

    setLanguage('es');
    expect(pluralMessage(2, 'search.trackOne', 'search.trackMany')).toBe('2 pistas');
    expect(pluralMessage(1, 'search.resultOne', 'search.resultMany')).toBe('1 resultado');
    expect(tr('player.trackLoadError')).toBe('No se pudo cargar esta pista.');
    expect(tr('request.durationHelp')).toContain('añadir la duración más tarde');
  });
});
