import { afterEach, describe, expect, it } from 'vitest';
import {
	chooseLanguage,
	defaultLanguage,
	locale,
	pluralMessage,
	setLanguage,
	tr,
	translate
} from './i18n.svelte.js';

afterEach(() => setLanguage(defaultLanguage));

describe('interface localization', () => {
	it('chooses the saved language, then the one of the browser, then English', () => {
		expect(chooseLanguage('es', 'fr-FR')).toBe('es');
		expect(chooseLanguage(null, 'fr-FR')).toBe('fr');
		expect(chooseLanguage('xx', 'PT')).toBe('pt');
		expect(chooseLanguage(null, 'sv-SE')).toBe('en');
		expect(chooseLanguage('constructor')).toBe('en');
	});

	it('keeps the last language picked when an earlier one arrives later', async () => {
		await Promise.all([setLanguage('es'), setLanguage('en')]);
		expect(locale.language).toBe('en');
	});

	it('keeps right-to-left names apart from the sentence around them', () => {
		expect(translate('en', 'home.showDetails', { name: 'Audio & Co.' })).toBe(
			'View episodes for Audio & Co.'
		);
		expect(translate('en', 'home.showDetails', { name: 'فيروز' })).toBe(
			'View episodes for \u2068فيروز\u2069'
		);
	});

	it('changes language and inflects counts without a reload', async () => {
		expect(tr('home.heading')).toBe('Home');
		expect(pluralMessage(0, 'home.episodeOne', 'home.episodeMany')).toBe('0 episodes');
		await setLanguage('es');
		expect(locale.language).toBe('es');
		expect(tr('home.heading')).toBe('Inicio');
		expect(pluralMessage(1, 'home.episodeOne', 'home.episodeMany')).toBe('1 episodio');
		expect(pluralMessage(2, 'home.episodeOne', 'home.episodeMany')).toBe('2 episodios');
	});

	it('localizes search counts, playback errors, and request duration help', async () => {
		expect(pluralMessage(0, 'search.resultOne', 'search.resultMany')).toBe('0 results');
		expect(pluralMessage(1, 'search.trackOne', 'search.trackMany')).toBe('1 track');
		expect(tr('player.trackPlayError')).toBe('Could not play this track.');
		expect(tr('request.durationHelp')).toContain('add the duration later');

		await setLanguage('es');
		expect(pluralMessage(2, 'search.trackOne', 'search.trackMany')).toBe('2 pistas');
		expect(pluralMessage(1, 'search.resultOne', 'search.resultMany')).toBe('1 resultado');
		expect(tr('player.trackLoadError')).toBe('No se pudo cargar esta pista.');
		expect(tr('request.durationHelp')).toContain('añadir la duración más tarde');
	});
});
