import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';
import { describe, expect, it } from 'vitest';
import {
	accentChoices,
	accentStorageKey,
	applyAccent,
	normalizeAccent,
	setAccent
} from './accent.js';

function localSelection(saved?: string) {
	const entries = new Map<string, string>(saved === undefined ? [] : [[accentStorageKey, saved]]);
	return {
		getItem: (key: string) => entries.get(key) ?? null,
		setItem: (key: string, value: string) => entries.set(key, value),
		removeItem: (key: string) => entries.delete(key)
	} as unknown as Storage;
}

function relativeLuminance(color: string) {
	const components = color
		.slice(1)
		.match(/.{2}/g)
		?.map((part) => {
			const value = parseInt(part, 16) / 255;
			return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
		});
	if (!components || components.length !== 3)
		throw new Error('Invalid color for contrast calculation');
	return components[0] * 0.2126 + components[1] * 0.7152 + components[2] * 0.0722;
}

function contrast(a: string, b: string) {
	const values = [relativeLuminance(a), relativeLuminance(b)].sort((x, y) => y - x);
	return (values[0] + 0.05) / (values[1] + 0.05);
}

describe('personal appearance accent', () => {
	it('is default-green unless a known accent is selected', () => {
		const root = { dataset: { theme: 'dark', accent: 'outdated' } } as unknown as HTMLElement;
		for (const value of [null, undefined, ' BLUE ', 'unknown', '#110011', 'amber; color:red']) {
			expect(normalizeAccent(value)).toBe('green');
		}
		expect(applyAccent(root, 'unknown')).toBe('green');
		expect(root.dataset).toEqual({ theme: 'dark' });
	});

	it('updates immediately, persists the choice, and resets without changing the theme', () => {
		const root = {
			dataset: { theme: 'light', themePreference: 'system' }
		} as unknown as HTMLElement;
		const storage = localSelection();
		expect(setAccent(root, 'blue', storage)).toBe('blue');
		expect(root.dataset.accent).toBe('blue');
		expect(storage.getItem(accentStorageKey)).toBe('blue');
		expect(setAccent(root, 'green', storage)).toBe('green');
		expect(root.dataset).toEqual({ theme: 'light', themePreference: 'system' });
		expect(storage.getItem(accentStorageKey)).toBeNull();
	});

	it('still applies an accent if browser storage is blocked', () => {
		const root = { dataset: {} } as unknown as HTMLElement;
		const storage = {
			setItem: () => {
				throw new Error('Blocked');
			}
		} as unknown as Storage;
		expect(setAccent(root, 'amber', storage)).toBe('amber');
		expect(root.dataset.accent).toBe('amber');
	});

	it('paints known saved accents before rendering the app, without accepting invalid data', () => {
		const html = readFileSync(new URL('../app.html', import.meta.url), 'utf8');
		const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)];
		const bootstrap = scripts.find((match) => match[1].includes(accentStorageKey))?.[1];
		if (!bootstrap) throw new Error('Missing pre-paint accent bootstrap');
		for (const accent of [...accentChoices, 'unknown']) {
			const root = { dataset: {} as Record<string, string> };
			runInNewContext(bootstrap, {
				document: { documentElement: root },
				localStorage: localSelection(accent)
			});
			expect(root.dataset.accent).toBe(
				accent === 'green' || accent === 'unknown' ? undefined : accent
			);
		}
	});

	it('maintains readable text on accent and selected surfaces in both themes', () => {
		const css = readFileSync(new URL('../routes/accent.css', import.meta.url), 'utf8');
		for (const [theme, surfaces] of [
			['light', ['#ffffff', '#f3f8f8', '#eaebec']],
			['dark', ['#161619', '#11191f', '#162128']]
		] as const) {
			for (const accent of accentChoices.slice(1)) {
				const selector = "html[data-theme='" + theme + "'][data-accent='" + accent + "']";
				const decl = css.split(selector)[1]?.split('}')[0] ?? '';
				const find = (name: string) =>
					decl.match(new RegExp('--palette-' + name + ': (#[0-9a-f]{6})'))?.[1];
				const [main, hover, ink, soft, onSoft] = ['accent', 'hover', 'ink', 'soft', 'on-soft'].map(
					(name) => {
						const value = find(name);
						if (!value) throw new Error('Missing palette value ' + name);
						return value;
					}
				);
				expect(contrast(main, ink)).toBeGreaterThanOrEqual(4.5);
				expect(contrast(hover, ink)).toBeGreaterThanOrEqual(4.5);
				expect(contrast(soft, onSoft)).toBeGreaterThanOrEqual(4.5);
				for (const surface of surfaces) expect(contrast(main, surface)).toBeGreaterThanOrEqual(4.5);
			}
		}
	});
});
