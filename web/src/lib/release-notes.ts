/**
 * What a release says of itself: a headline in bold and a list for each kind of
 * change. Other sections, such as how to upgrade, are not for this window.
 */
export const noteKinds = ['added', 'changed', 'fixed', 'security', 'removed'] as const;
export type NoteKind = (typeof noteKinds)[number];

export interface ReleaseNotes {
	title: string;
	kinds: { id: NoteKind; items: string[] }[];
}

/** The words of a line of Markdown. Notes are shown as text, never as markup. */
function words(line: string): string {
	return line
		.replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
		.replace(/\*\*|`/g, '')
		.trim();
}

export function parseReleaseNotes(markdown = ''): ReleaseNotes {
	const lists = new Map<NoteKind, string[]>();
	let title = '';
	let items: string[] | undefined;
	let started = false;
	let fenced = false;
	for (const line of markdown.split(/\r?\n/)) {
		if (line.trim().startsWith('```')) fenced = !fenced;
		if (fenced) continue;
		const heading = /^#{1,6}\s+(.+?)\s*#*$/.exec(line)?.[1];
		if (heading) {
			started = true;
			const kind = noteKinds.find((id) => id === heading.toLowerCase());
			items = kind && (lists.get(kind) ?? []);
			if (kind && items) lists.set(kind, items);
			continue;
		}
		if (!started && !title) title = words(/^\*\*(.+)\*\*$/.exec(line.trim())?.[1] ?? '');
		if (!items) continue;
		const point = /^\s*[-*]\s+(.+)$/.exec(line)?.[1];
		if (point) items.push(words(point));
		// A line that is not a point goes on with the one above it.
		else if (line.trim() && items.length > 0) items[items.length - 1] += ` ${words(line)}`;
	}
	return {
		title,
		kinds: noteKinds.flatMap((id) => {
			const found = lists.get(id);
			return found?.length ? [{ id, items: found }] : [];
		})
	};
}
