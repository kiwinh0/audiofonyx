import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const base = new URL('../../', import.meta.url);

function assertPNGSize(path: string, size: number) {
	const bytes = readFileSync(new URL(path, base));
	expect(bytes.subarray(0, 8).toString('hex')).toBe('89504e470d0a1a0a');
	expect(bytes.readUInt32BE(16)).toBe(size);
	expect(bytes.readUInt32BE(20)).toBe(size);
}

describe('Audiofonyx web app assets', () => {
	it('uses a stable app root rather than capturing the current page or login redirect', () => {
		const manifest = JSON.parse(
			readFileSync(new URL('static/manifest.webmanifest', base), 'utf8')
		) as {
			name: string;
			id: string;
			start_url: string;
			scope: string;
			display: string;
			icons: { src: string; sizes: string; type: string }[];
		};
		const location = new URL('https://audiofonyx.test/manifest.webmanifest');
		expect(manifest.name).toBe('Audiofonyx');
		expect(manifest.display).toBe('standalone');
		for (const url of [manifest.id, manifest.scope, manifest.start_url]) {
			expect(new URL(url, location).href).toBe('https://audiofonyx.test/');
		}
		expect(manifest.icons.map((icon) => icon.sizes)).toEqual(['192x192', '512x512']);
		for (const icon of manifest.icons) {
			expect(icon.type).toBe('image/png');
			assertPNGSize('static/' + icon.src, Number(icon.sizes.split('x')[0]));
		}
	});

	it('declares absolute shell asset paths and an actual Apple touch icon', () => {
		const html = readFileSync(new URL('src/app.html', base), 'utf8');
		expect(html).toContain('<link rel="manifest" href="/manifest.webmanifest"');
		expect(html).toContain('<link rel="apple-touch-icon" href="/icons/apple-touch-icon.png"');
		assertPNGSize('static/icons/apple-touch-icon.png', 180);
	});
});
