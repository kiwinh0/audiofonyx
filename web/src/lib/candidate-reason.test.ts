import { readFileSync } from 'node:fs';
import { afterEach, describe, expect, it } from 'vitest';
import { candidateReason } from './candidate-reason.js';
import { setLanguage } from './i18n.svelte.js';
import { messages } from './messages.js';

describe('download candidate reasons', () => {
	afterEach(() => setLanguage('en'));

	it('uses the selected language', () => {
		expect(candidateReason('title_match 87')).toBe('Title: 87% match');
		expect(candidateReason('rejected_version sped up')).toBe(
			'Rejected: it looks like a different version (sped up)'
		);
		setLanguage('es');
		expect(candidateReason('title_match 87')).toBe('Título: 87 % de coincidencia');
	});

	it('leaves the sentences of older requests alone', () => {
		expect(candidateReason('Duración: sin datos para comparar')).toBe(
			'Duración: sin datos para comparar'
		);
	});

	it('has a text for every reason the server sends', () => {
		const folder = new URL('../../../internal/acquisition/', import.meta.url);
		const source = ['score.go', 'manager.go']
			.map((name) => readFileSync(new URL(name, folder), 'utf8'))
			.join('');
		const codes = new Set(
			[...source.matchAll(/"((?:title|artist|duration|rejected|direct)_[a-z]+)/g)].map((m) => m[1])
		);
		expect(codes.size).toBe(11);
		expect(
			[...codes].filter((code) => !Object.hasOwn(messages, `downloads.reason.${code}`))
		).toEqual([]);
	});
});
