import {
	listAcquisitionBadges,
	searchCatalog,
	searchLibrary,
	type CatalogSearchResults,
	type SearchResults,
	type Wanted
} from './api/client.js';

export type SearchOutcome<T> = { value: T } | { failed: true };

export async function searchCatalogParts(
	query: string,
	signal: AbortSignal,
	on: {
		library: (result: SearchOutcome<SearchResults>) => void;
		catalog: (result: SearchOutcome<CatalogSearchResults>) => void;
		wanted: (result: Wanted[]) => void;
	},
	admin = true
): Promise<void> {
	async function settle<T>(work: Promise<T>, publish: (result: SearchOutcome<T>) => void) {
		const result: SearchOutcome<T> = await work.then(
			(value) => ({ value }),
			() => ({ failed: true })
		);
		if (!signal.aborted) publish(result);
	}

	const library = settle(searchLibrary(query, { limit: 50, signal }), on.library);
	const catalog = settle(searchCatalog(query, 24, signal), on.catalog);
	// Queue badges are optional; they must never delay either set of results.
	void settle(listAcquisitionBadges(admin, signal), (result) => {
		if ('value' in result) on.wanted(result.value.wanted);
	});
	await Promise.all([library, catalog]);
}
