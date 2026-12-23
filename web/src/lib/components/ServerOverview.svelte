<script lang="ts">
	import { tr, pluralMessage, locale } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { ArrowUpRight, LibraryBig, Podcast, Server } from '@lucide/svelte';
	import {
		getMusicLibrarySummary,
		getScanStatus,
		getSystemInfo,
		type MusicLibrarySummary,
		type ScanStatus,
		type SystemInfo
	} from '#lib/api/client.js';

	let info = $state<SystemInfo | null>(null);
	let scan = $state<ScanStatus | null>(null);
	let library = $state<MusicLibrarySummary | null>(null);
	let loadingLibrary = $state(true);
	let loadingInfo = $state(true);
	let loadingScan = $state(true);
	const number = $derived(new Intl.NumberFormat(locale.language));
	const size = $derived(new Intl.NumberFormat(locale.language, { maximumFractionDigits: 1 }));
	const format = $derived(
		new Intl.DateTimeFormat(locale.language, { dateStyle: 'medium', timeStyle: 'short' })
	);
	let completed = $derived(scan?.state === 'done' ? validDate(scan.finished_at) : null);

	function validDate(value?: string) {
		const date = value ? new Date(value) : null;
		return date && Number.isFinite(date.getTime()) ? date : null;
	}

	function formatBytes(value: number): string {
		const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'];
		const index =
			value === 0
				? 0
				: Math.min(units.length - 1, Math.max(0, Math.floor(Math.log(value) / Math.log(1024))));
		return `${size.format(value / 1024 ** index)} ${units[index]}`;
	}

	async function readLibrary(signal: AbortSignal) {
		loadingLibrary = true;
		try {
			const result = await getMusicLibrarySummary(signal);
			if (!signal.aborted) library = result;
		} catch {
			if (!signal.aborted) library = null;
		} finally {
			if (!signal.aborted) loadingLibrary = false;
		}
	}

	onMount(() => {
		const controller = new AbortController();
		void getSystemInfo(controller.signal)
			.then((value) => {
				if (!controller.signal.aborted) info = value;
			})
			.catch(() => {})
			.finally(() => {
				if (!controller.signal.aborted) loadingInfo = false;
			});
		void getScanStatus(controller.signal)
			.then((value) => {
				if (!controller.signal.aborted) scan = value;
			})
			.catch(() => {})
			.finally(() => {
				if (!controller.signal.aborted) loadingScan = false;
			});
		void readLibrary(controller.signal);
		return () => controller.abort();
	});
</script>

<section id="servidor" class="overview" aria-labelledby="server-overview-title">
	<h2 id="server-overview-title">{tr('serverInfo.environment')}</h2>
	<div class="overview-grid">
		<article class="server-version">
			<header>
				<Server size={17} aria-hidden="true" />
				<h3>Audiofonyx</h3>
			</header>
			<dl>
				<div>
					<dt>{tr('serverInfo.installed')}</dt>
					<dd>
						{loadingInfo ? tr('serverInfo.reading') : info?.version || tr('serverInfo.unavailable')}
					</dd>
				</div>
			</dl>
		</article>

		<article class="music-overview">
			<header>
				<LibraryBig size={17} aria-hidden="true" />
				<h3>{tr('serverInfo.musicLibrary')}</h3>
			</header>
			<p class="catalog-scope">{tr('serverInfo.musicScope')}</p>
			{#if loadingLibrary}
				<p class="catalog-scope" role="status">{tr('serverInfo.readingMusic')}</p>
			{:else if library}
				<dl class="catalog-totals" aria-label={tr('serverInfo.musicTotals')}>
					<div>
						<dt>{tr('serverInfo.tracks')}</dt>
						<dd>{number.format(library.tracks)}</dd>
					</div>
					<div>
						<dt>{tr('serverInfo.albums')}</dt>
						<dd>{number.format(library.albums)}</dd>
					</div>
					<div>
						<dt>{tr('serverInfo.artists')}</dt>
						<dd>{number.format(library.artists)}</dd>
					</div>
					<div>
						<dt>{tr('serverInfo.indexedSize')}</dt>
						<dd>{formatBytes(library.sizeBytes)}</dd>
					</div>
				</dl>
				<div class="folders-summary">
					<h4>
						{pluralMessage(
							library.folders.length,
							'serverInfo.musicFolderOne',
							'serverInfo.musicFolderOther'
						)}
					</h4>
					{#if library.folders.length > 0 || library.unassignedTracks > 0}
						<ul aria-label={tr('serverInfo.storageByFolder')}>
							{#each library.folders as folder (folder)}
								<li>
									<span dir="auto">{folder.name}</span><small>
										{pluralMessage(folder.tracks, 'serverInfo.trackOne', 'serverInfo.trackOther')}
									</small><strong>{formatBytes(folder.sizeBytes)}</strong>
								</li>
							{/each}
							{#if library.unassignedTracks > 0}
								<li>
									<span>{tr('serverInfo.unassigned')}</span><small>
										{pluralMessage(
											library.unassignedTracks,
											'serverInfo.trackOne',
											'serverInfo.trackOther'
										)}
									</small><strong>{formatBytes(library.unassignedBytes)}</strong>
								</li>
							{/if}
						</ul>
					{/if}
				</div>
			{:else}
				<p class="catalog-scope" role="status">{tr('serverInfo.libraryFailure')}</p>
			{/if}
			<dl>
				<div>
					<dt>{tr('serverInfo.lastScan')}</dt>
					<dd>
						{#if loadingScan}{tr('serverInfo.reading')}
						{:else if !scan}{tr('serverInfo.unavailable')}
						{:else if scan.state === 'running'}{tr('serverInfo.running')}
						{:else if scan.state === 'failed'}{tr('serverInfo.failed')}
						{:else if scan.state === 'idle'}{tr('serverInfo.noScan')}
						{:else if completed}
							<time datetime={completed.toISOString()}>{format.format(completed)}</time>
							{#if scan.failed > 0}<span class="overview-note">
									{tr('serverInfo.readErrors')}
								</span>{/if}
						{:else}{tr('serverInfo.unknownScanDate')}{/if}
					</dd>
				</div>
			</dl>
			<footer>
				<a href={resolve('/library')}>
					{tr('serverInfo.library')}
					<ArrowUpRight size={13} aria-hidden="true" />
				</a>
				<a href={resolve('/maintenance')}>
					{tr('serverInfo.backups')}
					<ArrowUpRight size={13} aria-hidden="true" />
				</a>
			</footer>
		</article>
		<article class="podcast-overview">
			<header>
				<Podcast size={17} aria-hidden="true" />
				<h3>{tr('serverInfo.podcasts')}</h3>
			</header>
			{#if loadingLibrary}
				<p class="catalog-scope" role="status">{tr('serverInfo.loadingPodcasts')}</p>
			{:else if library?.podcasts}
				{@const podcasts = library.podcasts}
				{#if podcasts.shows === 0}<p class="catalog-scope">{tr('serverInfo.noShows')}</p>{/if}
				<dl class="catalog-totals" aria-label={tr('serverInfo.podcastTotals')}>
					<div>
						<dt>{tr('serverInfo.shows')}</dt>
						<dd>{number.format(podcasts.shows)}</dd>
					</div>
					<div>
						<dt>{tr('serverInfo.episodes')}</dt>
						<dd>{number.format(podcasts.episodes)}</dd>
					</div>
					<div>
						<dt>{tr('serverInfo.downloaded')}</dt>
						<dd>{number.format(podcasts.downloaded)}</dd>
					</div>
					<div>
						<dt>{tr('serverInfo.audioStorage')}</dt>
						<dd>{formatBytes(podcasts.sizeBytes)}</dd>
					</div>
				</dl>
			{:else}
				<p class="catalog-scope" role="status">{tr('serverInfo.podcastsError')}</p>
			{/if}
			<footer>
				<a href={resolve('/podcasts')}>
					{tr('serverInfo.toPodcasts')}
					<ArrowUpRight size={13} aria-hidden="true" />
				</a>
			</footer>
		</article>
	</div>
</section>

<style>
	.overview {
		min-width: 0;
		margin: 0.65rem 0;
		scroll-margin-top: 5rem;
	}
	.overview h2 {
		color: var(--ink);
		font: 650 1rem var(--font-display);
		margin: 0 0 0.45rem;
	}
	.overview-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 0.5rem;
	}
	.overview article {
		min-width: 0;
		padding: 0.7rem;
		border: 1px solid var(--line);
		border-radius: 0.65rem;
		background: var(--surface);
	}
	.overview header {
		display: flex;
		align-items: center;
		gap: 0.45rem;
		color: var(--native-mint);
	}
	.overview h3 {
		color: var(--ink);
		font-size: 0.85rem;
		font-weight: 650;
	}
	.overview dl {
		display: grid;
		gap: 0.32rem;
		margin-top: 0.45rem;
	}
	.overview dl div {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.25rem 0.55rem;
		font-size: 0.75rem;
	}
	.overview dt,
	.overview-note {
		color: var(--muted);
	}
	.overview dd {
		min-width: 0;
		color: var(--ink);
		overflow-wrap: anywhere;
		font-weight: 580;
		font-variant-numeric: tabular-nums;
	}
	.overview-note {
		display: block;
		font-size: 0.7rem;
		font-weight: 400;
	}
	.overview footer {
		display: flex;
		align-items: center;
		gap: 0.32rem 0.75rem;
		flex-wrap: wrap;
		margin-top: 0.47rem;
		padding-top: 0.45rem;
		border-top: 1px solid var(--line);
	}
	.overview a {
		display: inline-flex;
		align-items: center;
		gap: 0.22rem;
		color: var(--native-mint);
		font-size: 0.74rem;
		min-height: 26px;
	}
	.overview a:hover {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.overview a:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.catalog-scope {
		margin-top: 0.3rem;
		color: var(--muted);
		font-size: 0.72rem;
	}
	.overview .catalog-totals {
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 7.3rem), 1fr));
		gap: 0.5rem;
		margin: 0.5rem 0;
	}
	.overview .catalog-totals div {
		display: grid;
		gap: 0.12rem;
		padding: 0.38rem 0.48rem;
		border: 1px solid var(--line);
		border-radius: 0.45rem;
		background: var(--native-body);
	}
	.catalog-totals dd {
		font-size: 0.83rem;
	}
	.folders-summary {
		margin: 0.52rem 0;
	}
	.folders-summary h4 {
		font-size: 0.74rem;
		font-weight: 650;
		color: var(--ink);
	}
	.folders-summary ul {
		margin: 0.25rem 0;
		list-style: none;
		padding: 0;
	}
	.folders-summary li {
		display: grid;
		grid-template-columns: minmax(0, 1fr) max-content max-content;
		gap: 0.35rem 0.6rem;
		align-items: baseline;
		padding: 0.27rem 0;
		border-bottom: 1px solid var(--line);
		font-size: 0.74rem;
	}
	.folders-summary li span {
		overflow-wrap: anywhere;
	}
	.folders-summary li small {
		font-size: 0.68rem;
		color: var(--muted);
		white-space: nowrap;
	}
	.folders-summary li strong {
		font-weight: 620;
		white-space: nowrap;
		min-width: 4rem;
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	@media (min-width: 730px) {
		.overview-grid {
			grid-template-columns: minmax(12rem, 1fr) minmax(0, 2fr);
			grid-template-areas: 'version music' 'podcasts music';
			grid-template-rows: auto 1fr;
			align-items: start;
		}
		.server-version {
			grid-area: version;
		}
		.music-overview {
			grid-area: music;
		}
		.podcast-overview {
			grid-area: podcasts;
		}
	}
</style>
