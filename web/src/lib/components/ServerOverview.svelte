<script lang="ts">
	import { onMount } from 'svelte';
	import { Library, Podcast } from '@lucide/svelte';
	import {
		getMusicLibrarySummary,
		getScanStatus,
		type MusicLibrarySummary
	} from '#lib/api/client.js';
	import { formatBytes } from '#lib/format.js';
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { momentLabel } from '#lib/relative-time.js';

	/** What the server holds: the music with its folders, and the podcasts. */
	let { host = '' }: { host?: string } = $props();

	let library = $state.raw<MusicLibrarySummary>();
	let scannedAt = $state('');
	let failed = $state(false);
	const number = $derived(new Intl.NumberFormat(locale.language));
	const size = (bytes: number) => formatBytes(bytes, locale.language);
	const figure = (value?: number) => (value === undefined ? '—' : number.format(value));
	const music = $derived([
		{ label: tr('library.songs'), value: figure(library?.tracks) },
		{ label: tr('serverInfo.albums'), value: figure(library?.albums) },
		{ label: tr('serverInfo.artists'), value: figure(library?.artists) },
		{ label: tr('maintenance.storage'), value: library ? size(library.sizeBytes) : '—' }
	]);
	const podcasts = $derived([
		{ label: tr('serverInfo.shows'), value: figure(library?.podcasts.shows) },
		{ label: tr('serverInfo.episodes'), value: figure(library?.podcasts.episodes) }
	]);
	const folders = $derived.by(() => {
		if (!library) return [];
		const { unassignedTracks, unassignedBytes, sizeBytes } = library;
		return [
			...library.folders,
			...(unassignedTracks > 0
				? [
						{
							name: tr('serverInfo.unassigned'),
							tracks: unassignedTracks,
							sizeBytes: unassignedBytes
						}
					]
				: [])
		].map((folder) => ({
			...folder,
			percent: sizeBytes > 0 ? (folder.sizeBytes / sizeBytes) * 100 : 0
		}));
	});
	const downloaded = $derived(library?.podcasts.downloaded ?? 0);
	const episodes = $derived(library?.podcasts.episodes ?? 0);

	onMount(() => {
		const controller = new AbortController();
		getMusicLibrarySummary(controller.signal)
			.then((result) => (library = result))
			.catch(() => {
				if (!controller.signal.aborted) failed = true;
			});
		// When it was scanned is a detail: without it the figures still stand.
		getScanStatus(controller.signal)
			.then((scan) => (scannedAt = scan.finished_at ?? ''))
			.catch(() => {});
		return () => controller.abort();
	});
</script>

{#snippet numbers(figures: { label: string; value: string }[])}
	<dl class="ui-numbers">
		{#each figures as { label, value } (label)}
			<div>
				<dt>{label}</dt>
				<dd>{value}</dd>
			</div>
		{/each}
	</dl>
{/snippet}

<div class="ui-grid ui-grid--wide">
	<section class="ui-panel" aria-labelledby="server-music">
		<h2 id="server-music" class="ui-panel__title">
			<Library size={17} aria-hidden="true" />{tr('nav.music')}
			{#if scannedAt}
				<small>
					{tr('library.scannedAt', { time: momentLabel(scannedAt, locale.language) })}
				</small>
			{/if}
		</h2>
		{@render numbers(music)}
		{#if failed}
			<p role="alert">{tr('serverInfo.libraryFailure')}</p>
		{/if}
		<div class="folders">
			{#each folders as folder, i (i)}
				<div class="ui-share">
					<bdi title={folder.name}>{folder.name}</bdi>
					<span>
						{pluralMessage(folder.tracks, 'shared.songOne', 'shared.songMany')} · {size(
							folder.sizeBytes
						)}
					</span>
					<span class="ui-meter music"><i style:width={`${folder.percent}%`}></i></span>
				</div>
			{/each}
		</div>
	</section>
	<section class="ui-panel" aria-labelledby="server-podcasts">
		<h2 id="server-podcasts" class="ui-panel__title">
			<Podcast size={17} aria-hidden="true" />{tr('nav.podcasts')}
		</h2>
		{@render numbers(podcasts)}
		{#if library}
			<div class="ui-share downloaded">
				<span>{tr('serverInfo.downloaded')}</span>
				<span>
					{tr('serverInfo.usedOf', {
						used: number.format(downloaded),
						total: number.format(episodes)
					})} · {size(library.podcasts.sizeBytes)}
				</span>
				<span class="ui-meter podcasts">
					<i style:width={`${episodes > 0 ? Math.min(100, (downloaded / episodes) * 100) : 0}%`}
					></i>
				</span>
			</div>
		{/if}
		{#if host}<div class="ui-panel__foot"><bdi>{host}</bdi></div>{/if}
	</section>
</div>

<style>
	.folders {
		margin-top: 0.375rem;
	}
	bdi {
		color: var(--ink);
	}
	.ui-panel__foot bdi {
		color: inherit;
	}
	.downloaded {
		margin-top: 1.25rem;
	}
	.music {
		--meter: var(--storage-music);
	}
	.podcasts {
		--meter: var(--storage-podcasts);
	}
</style>
