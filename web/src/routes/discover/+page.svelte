<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { CircleCheck, Disc3, Download, LoaderCircle } from '@lucide/svelte';
	import CatalogAlbumCard from '#lib/components/CatalogAlbumCard.svelte';
	import CatalogArtistCard from '#lib/components/CatalogArtistCard.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import {
		createWanted,
		getCatalogDiscovery,
		listWanted,
		type CatalogDiscovery,
		type CatalogTrack,
		type Wanted
	} from '#lib/api/client.js';
	import { formatDurationMs } from '#lib/format.js';
	import { inWishlist } from '#lib/match.js';

	let discovery = $state<CatalogDiscovery | null>(null);
	let wantedList = $state<Wanted[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let queued = $state<Record<string, 'loading' | 'done'>>({});

	onMount(() => {
		void load();
	});

	async function load() {
		loading = true;
		error = null;
		try {
			const [result, wantedResult] = await Promise.all([
				getCatalogDiscovery(24),
				listWanted({ limit: 200 }).catch(() => null)
			]);
			discovery = result;
			wantedList = wantedResult?.wanted ?? [];
		} catch {
			error = 'No se pudo cargar el descubrimiento.';
		} finally {
			loading = false;
		}
	}

	async function enqueue(track: CatalogTrack) {
		const key = `catalog:${track.id}`;
		if (queued[key] === 'loading' || queued[key] === 'done') return;
		error = null;
		notice = null;
		queued = { ...queued, [key]: 'loading' };
		try {
			await createWanted({
				title: track.title,
				artist: track.artist,
				album: track.album,
				duration_ms: track.duration_ms
			});
			queued = { ...queued, [key]: 'done' };
			notice = `«${track.title}» está en la cola de adquisición.`;
		} catch {
			const next = { ...queued };
			delete next[key];
			queued = next;
			error = 'No se pudo añadir a la cola. Inténtalo de nuevo.';
		}
	}
</script>

<svelte:head><title>Descubrir · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1420px]">
	<PageHeader
		kicker="Descubrir"
		title="Encuentra lo que"
		accent="te mueve."
		description="Listas globales de Deezer para descubrir lo más escuchado, los álbumes y los artistas del momento. Entra en un álbum o artista, o pide una canción con un clic."
	/>

	{#if error}
		<p class="mt-5 border-l-2 border-danger pl-4 text-sm text-danger">{error}</p>
	{/if}
	{#if notice}
		<div
			class="mt-5 flex flex-wrap items-center gap-x-4 gap-y-2 border-l-2 border-success pl-4 text-sm text-ink"
		>
			<span class="inline-flex items-center gap-2">
				<CircleCheck size={16} class="text-success" />
				{notice}
			</span>
			<a
				href={resolve('/downloads')}
				class="text-xs font-medium text-accent underline decoration-accent/40 underline-offset-4"
			>
				Ver descargas
			</a>
		</div>
	{/if}

	{#if loading}
		<div class="mt-8 grid gap-3" aria-busy="true">
			{#each [0, 1, 2] as row (row)}
				<div class="h-48 animate-pulse rounded-2xl border border-line bg-surface"></div>
			{/each}
		</div>
	{:else if discovery}
		{#if !discovery.library_membership}
			<p class="mt-5 border-l-2 border-accent pl-4 text-sm text-muted" role="status">
				No se pudo comprobar qué elementos ya están en tu biblioteca.
			</p>
		{/if}
		{#if discovery.top_tracks.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline gap-3">
					<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
						Lo más escuchado
					</h2>
					<span class="font-mono text-[10px] text-faint">
						{discovery.top_tracks.length.toString().padStart(2, '0')}
					</span>
				</div>
				<ul class="mt-3 flex gap-4 overflow-x-auto pb-2">
					{#each discovery.top_tracks as track (track.id)}
						{@const state = queued[`catalog:${track.id}`]}
						{@const requested = inWishlist(track, wantedList)}
						{@const owned = discovery.library_membership?.tracks.includes(track.id)}
						<li class="w-72 shrink-0 rounded-2xl border border-line bg-surface p-3">
							<a
								href={resolve('/catalog/albums/[id]', { id: String(track.album_id) })}
								class="group flex items-center gap-3"
							>
								<span
									class="block size-12 shrink-0 overflow-hidden rounded-lg border border-line bg-accent/10"
								>
									{#if track.cover_medium}
										<img
											src={track.cover_medium}
											alt=""
											loading="lazy"
											class="size-full object-cover"
										/>
									{:else}
										<span class="grid size-full place-items-center text-accent">
											<Disc3 size={16} />
										</span>
									{/if}
								</span>
								<span class="min-w-0 flex-1">
									<span
										class="block truncate font-display text-base leading-tight font-medium tracking-tight text-ink group-hover:text-accent"
									>
										{track.title}
									</span>
									<span class="mt-1 block truncate text-xs text-muted">
										{track.artist}
										{#if track.album}<span class="text-faint"> · {track.album}</span>{/if}
									</span>
								</span>
							</a>
							<div class="mt-3 flex items-center justify-between gap-2">
								<span class="text-xs text-faint">{formatDurationMs(track.duration_ms)}</span>
								{#if owned}
									<span
										class="inline-flex items-center gap-1 rounded-full border border-success/40 bg-success/10 px-3 py-1.5 text-xs font-semibold text-success"
									>
										<CircleCheck size={13} /> En biblioteca
									</span>
								{:else if requested}
									<span
										class="inline-flex items-center gap-1 rounded-full border border-accent/40 bg-accent/10 px-3 py-1.5 text-xs font-semibold text-accent"
									>
										<LoaderCircle size={13} /> En cola
									</span>
								{:else}
									<button
										type="button"
										disabled={state === 'loading' || state === 'done'}
										onclick={() => void enqueue(track)}
										class="inline-flex items-center gap-1.5 rounded-full border border-line-strong px-3 py-1.5 text-xs font-semibold text-ink transition hover:border-accent hover:bg-accent hover:text-accent-ink disabled:opacity-50"
									>
										{#if state === 'loading'}
											<LoaderCircle class="animate-spin" size={13} /> Encolando…
										{:else if state === 'done'}
											<CircleCheck size={13} /> En cola
										{:else}
											<Download size={13} /> Pedir
										{/if}
									</button>
								{/if}
							</div>
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		{#if discovery.top_albums.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline gap-3">
					<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
						Álbumes populares
					</h2>
					<span class="font-mono text-[10px] text-faint">
						{discovery.top_albums.length.toString().padStart(2, '0')}
					</span>
				</div>
				<div class="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 xl:grid-cols-6">
					{#each discovery.top_albums as album (album.id)}
						<CatalogAlbumCard
							{album}
							inLibrary={discovery.library_membership?.albums.includes(album.id) ?? false}
						/>
					{/each}
				</div>
			</section>
		{/if}

		{#if discovery.top_artists.length > 0}
			<section class="mt-8">
				<div class="flex items-baseline gap-3">
					<h2 class="font-display text-3xl font-medium tracking-[-0.04em] text-ink">
						Artistas del momento
					</h2>
					<span class="font-mono text-[10px] text-faint">
						{discovery.top_artists.length.toString().padStart(2, '0')}
					</span>
				</div>
				<ul class="mt-3 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
					{#each discovery.top_artists as artist (artist.id)}
						<li>
							<CatalogArtistCard
								{artist}
								inLibrary={discovery.library_membership?.artists.includes(artist.id) ?? false}
							/>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	{/if}
</div>
