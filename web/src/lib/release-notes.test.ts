import { describe, expect, it } from 'vitest';
import { parseReleaseNotes } from './release-notes.js';

describe('release notes', () => {
	it('reads the headline and the kinds in a fixed order', () => {
		const notes = parseReleaseNotes(
			[
				'**A quieter server**',
				'',
				'Some words.',
				'### Fixed',
				'- One **thing** in `code`',
				'  that goes on.',
				'### Added',
				'- See [the guide](https://example.com)',
				'### Upgrading',
				'- Not a change',
				'```bash',
				'### Removed',
				'```'
			].join('\r\n')
		);
		expect(notes).toEqual({
			title: 'A quieter server',
			kinds: [
				{ id: 'added', items: ['See the guide'] },
				{ id: 'fixed', items: ['One thing in code that goes on.'] }
			]
		});
	});

	it('has nothing to show for a release without notes', () => {
		expect(parseReleaseNotes()).toEqual({ title: '', kinds: [] });
		expect(parseReleaseNotes('### Added\n')).toEqual({ title: '', kinds: [] });
	});
});
