<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { ArrowUpRight, LibraryBig, Podcast, Server } from '@lucide/svelte';
	import { getMusicLibrarySummary, getScanStatus, getSystemInfo, type MusicLibrarySummary, type ScanStatus, type SystemInfo } from '#lib/api/client.js';

	let info = $state<SystemInfo | null>(null);
	let scan = $state<ScanStatus | null>(null);
	let library = $state<MusicLibrarySummary | null>(null);
	let loadingLibrary = $state(true);
	let loadingInfo = $state(true);
	let loadingScan = $state(true);
	const number = new Intl.NumberFormat('es');
	const size = new Intl.NumberFormat('es', { maximumFractionDigits: 1 });
	const format = new Intl.DateTimeFormat('es', { dateStyle: 'medium', timeStyle: 'short' });
	let completed = $derived(scan?.state === 'done' ? validDate(scan.finished_at) : null);

	function validDate(value?: string) {
		const date = value ? new Date(value) : null;
		return date && Number.isFinite(date.getTime()) ? date : null;
	}

	function formatBytes(value: number): string {
		const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'];
		const index = value === 0 ? 0 : Math.min(units.length - 1, Math.max(0, Math.floor(Math.log(value) / Math.log(1024))));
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
		void getSystemInfo(controller.signal).then((value) => {
			if (!controller.signal.aborted) info = value;
		}).catch(() => {}).finally(() => { if (!controller.signal.aborted) loadingInfo = false; });
		void getScanStatus(controller.signal).then((value) => {
			if (!controller.signal.aborted) scan = value;
		}).catch(() => {}).finally(() => { if (!controller.signal.aborted) loadingScan = false; });
		void readLibrary(controller.signal);
		return () => controller.abort();
	});
</script>

<section id="servidor" class="overview" aria-labelledby="server-overview-title">
	<h2 id="server-overview-title">Versión y entorno</h2>
	<div class="overview-grid">
		<article class="server-version">
			<header><Server size={17} aria-hidden="true" /><h3>Audiofonyx</h3></header>
			<dl>
				<div><dt>Versión instalada</dt><dd>{loadingInfo ? 'Consultando…' : (info?.version || 'No disponible')}</dd></div>
			</dl>
		</article>

		<article class="music-overview">
			<header><LibraryBig size={17} aria-hidden="true" /><h3>Biblioteca musical</h3></header>
			<p class="catalog-scope">Un catálogo musical, organizado por carpetas. No incluye pódcasts.</p>
			{#if loadingLibrary}
				<p class="catalog-scope" role="status">Consultando la biblioteca…</p>
			{:else if library}
				<dl class="catalog-totals" aria-label="Totales de la biblioteca musical">
					<div><dt>Pistas</dt><dd>{number.format(library.tracks)}</dd></div>
					<div><dt>Álbumes</dt><dd>{number.format(library.albums)}</dd></div>
					<div><dt>Artistas</dt><dd>{number.format(library.artists)}</dd></div>
					<div><dt>Espacio indexado</dt><dd>{formatBytes(library.sizeBytes)}</dd></div>
				</dl>
				<div class="folders-summary">
					<h4>{number.format(library.folders.length)} {library.folders.length === 1 ? 'carpeta de música' : 'carpetas de música'}</h4>
					{#if library.folders.length > 0 || library.unassignedTracks > 0}
						<ul aria-label="Espacio de las pistas indexadas por carpeta">
							{#each library.folders as folder}
								<li><span>{folder.name}</span><small>{number.format(folder.tracks)} {folder.tracks === 1 ? 'pista' : 'pistas'}</small><strong>{formatBytes(folder.sizeBytes)}</strong></li>
							{/each}
							{#if library.unassignedTracks > 0}
								<li><span>Sin carpeta asignada</span><small>{number.format(library.unassignedTracks)} {library.unassignedTracks === 1 ? 'pista' : 'pistas'}</small><strong>{formatBytes(library.unassignedBytes)}</strong></li>
							{/if}
						</ul>
					{/if}
				</div>
			{:else}
				<p class="catalog-scope" role="status">No se pudo consultar la biblioteca.</p>
			{/if}
			<dl>
				<div>
					<dt>Último escaneo</dt>
					<dd>
						{#if loadingScan}Consultando…
						{:else if !scan}No disponible
						{:else if scan.state === 'running'}En curso
						{:else if scan.state === 'failed'}Falló
						{:else if scan.state === 'idle'}No hay un escaneo registrado
						{:else if completed}
							<time datetime={completed.toISOString()}>{format.format(completed)}</time>
							{#if scan.failed > 0}<span class="overview-note">Con archivos que no se pudieron leer</span>{/if}
						{:else}Completado · fecha no disponible{/if}
					</dd>
				</div>
			</dl>
			<footer>
				<a href={resolve('/library')}>Biblioteca <ArrowUpRight size={13} aria-hidden="true" /></a>
				<a href={resolve('/maintenance')}>Copias y almacenamiento <ArrowUpRight size={13} aria-hidden="true" /></a>
			</footer>
		</article>
		<article class="podcast-overview">
			<header><Podcast size={17} aria-hidden="true" /><h3>Pódcasts</h3></header>
			{#if loadingLibrary}
				<p class="catalog-scope" role="status">Consultando pódcasts…</p>
			{:else if library?.podcasts}
				{@const podcasts = library.podcasts}
				{#if podcasts.shows === 0}<p class="catalog-scope">No hay programas suscritos.</p>{/if}
				<dl class="catalog-totals" aria-label="Totales de pódcasts">
					<div><dt>Programas</dt><dd>{number.format(podcasts.shows)}</dd></div>
					<div><dt>Episodios</dt><dd>{number.format(podcasts.episodes)}</dd></div>
					<div><dt>Descargados</dt><dd>{number.format(podcasts.downloaded)}</dd></div>
					<div><dt>Espacio del audio</dt><dd>{formatBytes(podcasts.sizeBytes)}</dd></div>
				</dl>
			{:else}
				<p class="catalog-scope" role="status">No se pudieron consultar los pódcasts.</p>
			{/if}
			<footer><a href={resolve('/podcasts')}>Ir a Pódcasts <ArrowUpRight size={13} aria-hidden="true" /></a></footer>
		</article>
	</div>
</section>

<style>
.overview{min-width:0;margin:.65rem 0;scroll-margin-top:5rem}
.overview h2{color:var(--ink);font:650 1rem var(--font-display);margin:0 0 .45rem}
.overview-grid{display:grid;grid-template-columns:minmax(0,1fr);gap:.5rem}
.overview article{min-width:0;padding:.7rem;border:1px solid var(--line);border-radius:.65rem;background:var(--surface)}
.overview header{display:flex;align-items:center;gap:.45rem;color:var(--native-mint)}
.overview h3{color:var(--ink);font-size:.85rem;font-weight:650}
.overview dl{display:grid;gap:.32rem;margin-top:.45rem}
.overview dl div{display:flex;align-items:baseline;justify-content:space-between;flex-wrap:wrap;gap:.25rem .55rem;font-size:.75rem}
.overview dt,.overview-note{color:var(--muted)}
.overview dd{min-width:0;color:var(--ink);overflow-wrap:anywhere;font-weight:580;font-variant-numeric:tabular-nums}
.overview-note{display:block;font-size:.7rem;font-weight:400}
.overview footer{display:flex;align-items:center;gap:.32rem .75rem;flex-wrap:wrap;margin-top:.47rem;padding-top:.45rem;border-top:1px solid var(--line)}
.overview a{display:inline-flex;align-items:center;gap:.22rem;color:var(--native-mint);font-size:.74rem;min-height:26px}
.overview a:hover{text-decoration:underline;text-underline-offset:.2em}
.overview a:focus-visible{outline:2px solid var(--native-mint);outline-offset:2px}
.catalog-scope{margin-top:.3rem;color:var(--muted);font-size:.72rem}
.overview .catalog-totals{grid-template-columns:repeat(auto-fit,minmax(min(100%,7.3rem),1fr));gap:.5rem;margin:.5rem 0}
.overview .catalog-totals div{display:grid;gap:.12rem;padding:.38rem .48rem;border:1px solid var(--line);border-radius:.45rem;background:var(--native-body)}
.catalog-totals dd{font-size:.83rem}
.folders-summary{margin:.52rem 0}
.folders-summary h4{font-size:.74rem;font-weight:650;color:var(--ink)}
.folders-summary ul{margin:.25rem 0;list-style:none;padding:0}
.folders-summary li{display:grid;grid-template-columns:minmax(0,1fr) max-content max-content;gap:.35rem .6rem;align-items:baseline;padding:.27rem 0;border-bottom:1px solid var(--line);font-size:.74rem}
.folders-summary li span{overflow-wrap:anywhere}
.folders-summary li small{font-size:.68rem;color:var(--muted);white-space:nowrap}
.folders-summary li strong{font-weight:620;white-space:nowrap;min-width:4rem;text-align:right;font-variant-numeric:tabular-nums}
@media(min-width:730px){
	.overview-grid{grid-template-columns:minmax(12rem,1fr) minmax(0,2fr);grid-template-areas:'version music' 'podcasts music';grid-template-rows:auto 1fr;align-items:start}
	.server-version{grid-area:version}.music-overview{grid-area:music}.podcast-overview{grid-area:podcasts}
}
</style>
