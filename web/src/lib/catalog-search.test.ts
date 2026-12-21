import { afterEach, describe, expect, it, vi } from 'vitest';
import { searchCatalogParts } from './catalog-search';

const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((settle) => {
		resolve = settle;
	});
	return { promise, resolve };
}

const library = { query: 'demo', artists: [], albums: [], tracks: [], playlists: [] };
const catalog = { query: 'demo', artists: [], albums: [], tracks: [] };
const handlers = () => ({ library: vi.fn(), catalog: vi.fn(), wanted: vi.fn() });

afterEach(() => vi.unstubAllGlobals());

describe('searchCatalogParts', () => {
	it('publishes the library before a slow catalog and does not wait for queue badges', async () => {
		const slowCatalog = deferred<Response>();
		const slowQueue = deferred<Response>();
		vi.stubGlobal(
			'fetch',
			vi.fn((url: string) =>
				url.includes('/library/')
					? Promise.resolve(json(library))
					: url.includes('/catalog/')
						? slowCatalog.promise
						: slowQueue.promise
			)
		);
		const on = handlers();
		const done = searchCatalogParts('demo', new AbortController().signal, on);
		await vi.waitFor(() => expect(on.library).toHaveBeenCalledWith({ value: library }));
		expect(on.catalog).not.toHaveBeenCalled();
		slowCatalog.resolve(json(catalog));
		await done;
		expect(on.catalog).toHaveBeenCalledWith({ value: catalog });
		expect(on.wanted).not.toHaveBeenCalled();
		slowQueue.resolve(json({ wanted: [] }));
		await vi.waitFor(() => expect(on.wanted).toHaveBeenCalledWith([]));
	});

	it('preserves local results when the catalog and optional queue are unavailable', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn((url: string) =>
				Promise.resolve(url.includes('/library/') ? json(library) : json({}, 503))
			)
		);
		const on = handlers();
		await searchCatalogParts('demo', new AbortController().signal, on);
		expect(on.library).toHaveBeenCalledWith({ value: library });
		expect(on.catalog).toHaveBeenCalledWith({ failed: true });
		expect(on.wanted).not.toHaveBeenCalled();
	});

	it('ignores late responses after the search is cancelled', async () => {
		const late = deferred<Response>();
		vi.stubGlobal(
			'fetch',
			vi.fn(() => late.promise)
		);
		const controller = new AbortController();
		const on = handlers();
		const done = searchCatalogParts('demo', controller.signal, on);
		controller.abort();
		late.resolve(json(library));
		await done;
		expect(on.library).not.toHaveBeenCalled();
		expect(on.catalog).not.toHaveBeenCalled();
		expect(on.wanted).not.toHaveBeenCalled();
	});
});
