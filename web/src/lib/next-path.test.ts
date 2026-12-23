import { describe, expect, it } from 'vitest';
import { nextAddress } from './next-path.js';

const origin = 'https://music.example';

describe('address after signing in', () => {
	it('keeps a page of this site with its query and fragment', () => {
		expect(nextAddress('/library/albums/a?x=1#two', origin)).toBe(
			`${origin}/library/albums/a?x=1#two`
		);
	});

	it.each([
		null,
		'',
		'library',
		'https://evil.example',
		'//evil.example',
		'/\\evil.example',
		'/\t/evil.example',
		'/\n/evil.example',
		'/login?next=/login',
		'/x/../login'
	])('goes home instead of to %j', (next) => {
		expect(nextAddress(next, origin)).toBe('/');
	});

	it('never yields an address another site could own', () => {
		expect(new URL(nextAddress('/.//evil.example', origin), origin).origin).toBe(origin);
	});
});
