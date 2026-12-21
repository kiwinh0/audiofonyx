<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import {
		Download,
		ExternalLink,
		LoaderCircle,
		Play,
		Plus,
		Radio,
		RefreshCw,
		Rss,
		Search,
		Trash2
	} from '@lucide/svelte';
	import Modal from '#lib/components/Modal.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import {
		createPodcast,
		deletePodcast,
		downloadPodcastEpisode,
		getAuthStatus,
		getPodcast,
		getPodcasts,
		refreshPodcast,
		searchPodcasts,
		setPodcastAutoDownload,
		type Podcast,
		type PodcastDetail,
		type PodcastEpisode,
		type PodcastSearchResult
	} from '#lib/api/client.js';
	import { formatDurationMs, formatTime } from '#lib/format.js';
	import { player } from '#lib/player.svelte.js';

	let podcasts = $state<Podcast[]>([]);
	let selectedId = $state<string | null>(null);
	let detail = $state<PodcastDetail | null>(null);
	let loading = $state(true);
	let detailLoading = $state(false);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let feedUrl = $state('');
	let subscribing = $state(false);
	let refreshing = $state(false);
	let deletingPodcast = $state(false);
	let togglingAuto = $state(false);
	let busyEpisode = $state<string | null>(null);
	let searchQuery = $state('');
	let podcastResults = $state<PodcastSearchResult[]>([]);
	let searching = $state(false);
	let detailFetching = false;
	let addPodcastOpen = $state(false);
	let addError = $state<string | null>(null);
	let directorySearched = $state(false);
	let podcastAccountReady = $state(false);

	onMount(() => {
		const controller = new AbortController();
		let authRevision = 0;
		function verifyAccount() {
			const revision = ++authRevision;
			podcastAccountReady = false;
			void getAuthStatus(controller.signal)
				.then((status) => {
					if (!controller.signal.aborted && revision === authRevision) {
						player.setPodcastAccount(status.authenticated ? (status.user?.id ?? null) : null);
					}
				})
				.catch(() => {
					if (!controller.signal.aborted && revision === authRevision)
						player.setPodcastAccount(null);
				})
				.finally(() => {
					if (!controller.signal.aborted && revision === authRevision) podcastAccountReady = true;
				});
		}
		verifyAccount();
		window.addEventListener('focus', verifyAccount);
		void initialLoad();
		const timer = setInterval(() => void pollDetail(), 1000);
		return () => {
			controller.abort();
			window.removeEventListener('focus', verifyAccount);
			clearInterval(timer);
		};
	});

	async function initialLoad() {
		loading = true;
		error = null;
		try {
			podcasts = (await getPodcasts()).podcasts;
			if (podcasts.length > 0) await selectPodcast(podcasts[0].id);
		} catch (cause) {
			error = errorMessage(cause, 'No se pudieron cargar los podcasts.');
		} finally {
			loading = false;
		}
	}

	async function reloadList() {
		try {
			podcasts = (await getPodcasts()).podcasts;
		} catch {
			// The detail view remains usable; the list refreshes again on navigation.
		}
	}

	async function selectPodcast(id: string) {
		if (selectedId === id && detail?.id === id) return;
		selectedId = id;
		detail = null;
		detailLoading = true;
		error = null;
		notice = null;
		try {
			detail = await getPodcast(id);
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo abrir el podcast.');
		} finally {
			detailLoading = false;
		}
	}

	async function subscribe() {
		const value = feedUrl.trim();
		addError = null;
		notice = null;
		if (!value) {
			addError = 'Pega la URL del feed RSS para suscribirte.';
			return;
		}
		subscribing = true;
		try {
			const created = await createPodcast(value);
			feedUrl = '';
			selectedId = created.id;
			detail = created;
			await reloadList();
			addPodcastOpen = false;
			notice = `Suscripción añadida: ${created.title}.`;
		} catch (cause) {
			addError = errorMessage(cause, 'No se pudo suscribir al feed.');
		} finally {
			subscribing = false;
		}
	}

	async function searchDirectory() {
		const value = searchQuery.trim();
		addError = null;
		notice = null;
		if (!value) {
			addError = 'Escribe un nombre para buscar podcasts.';
			return;
		}
		searching = true;
		podcastResults = [];
		directorySearched = false;
		try {
			const result = await searchPodcasts(value);
			podcastResults = result.results;
			directorySearched = true;
		} catch (cause) {
			addError = errorMessage(cause, 'No se pudo buscar podcasts.');
		} finally {
			searching = false;
		}
	}

	async function subscribeFeed(url: string) {
		addError = null;
		notice = null;
		subscribing = true;
		try {
			const created = await createPodcast(url);
			selectedId = created.id;
			detail = created;
			await reloadList();
			addPodcastOpen = false;
			notice = `Suscripción añadida: ${created.title}.`;
		} catch (cause) {
			addError = errorMessage(cause, 'No se pudo suscribir al feed.');
		} finally {
			subscribing = false;
		}
	}

	function openAddPodcast() {
		feedUrl = '';
		searchQuery = '';
		podcastResults = [];
		directorySearched = false;
		addError = null;
		addPodcastOpen = true;
	}

	function closeAddPodcast() {
		if (subscribing) return;
		addPodcastOpen = false;
		addError = null;
	}

	async function refreshSelected() {
		if (!detail) return;
		refreshing = true;
		error = null;
		notice = null;
		try {
			detail = await refreshPodcast(detail.id);
			await reloadList();
			notice = 'Feed actualizado.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo actualizar el feed.');
			try {
				detail = await getPodcast(detail.id);
			} catch {
				// Keep the error message as the primary feedback.
			}
		} finally {
			refreshing = false;
		}
	}

	async function unsubscribe() {
		if (!detail) return;
		if (
			!(await askConfirm({
				title: 'Dejar de seguir',
				message: `¿Dejar de seguir «${detail.title}»? Las pistas ya importadas seguirán en tu biblioteca.`,
				confirmLabel: 'Dejar de seguir',
				danger: true
			}))
		) {
			return;
		}
		deletingPodcast = true;
		error = null;
		notice = null;
		const removedTitle = detail.title;
		try {
			await deletePodcast(detail.id);
			selectedId = null;
			detail = null;
			await reloadList();
			if (podcasts.length > 0) await selectPodcast(podcasts[0].id);
			notice = `Suscripción eliminada: ${removedTitle}.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo eliminar la suscripción.');
		} finally {
			deletingPodcast = false;
		}
	}

	async function toggleAutoDownload(event: Event) {
		if (!detail) return;
		const enabled = (event.currentTarget as HTMLInputElement).checked;
		togglingAuto = true;
		error = null;
		notice = null;
		try {
			detail = await setPodcastAutoDownload(detail.id, enabled);
			await reloadList();
			if (enabled) {
				const queued = detail.episodes.filter((episode) => episode.state === 'queued').length;
				notice =
					queued > 0
						? `Auto-descarga activada; ${queued} ${queued === 1 ? 'episodio nuevo en cola' : 'episodios nuevos en cola'}.`
						: 'Auto-descarga activada; los episodios nuevos se encolarán al aparecer.';
			} else {
				notice = 'Auto-descarga desactivada.';
			}
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo cambiar la auto-descarga.');
			detail = { ...detail, auto_download: !enabled };
		} finally {
			togglingAuto = false;
		}
	}

	async function download(episode: PodcastEpisode) {
		if (!detail) return;
		busyEpisode = episode.id;
		error = null;
		notice = null;
		try {
			const updated = await downloadPodcastEpisode(episode.id);
			detail = {
				...detail,
				episodes: detail.episodes.map((item) => (item.id === updated.id ? updated : item))
			};
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo poner el episodio en la cola.');
		} finally {
			busyEpisode = null;
		}
	}

	async function pollDetail() {
		const current = detail;
		if (!current || detailFetching || !current.episodes.some(isPendingEpisode)) return;
		detailFetching = true;
		try {
			const next = await getPodcast(current.id);
			if (detail?.id !== next.id) return;
			const hadPending = detail.episodes.some(isPendingEpisode);
			detail = next;
			if (hadPending && !next.episodes.some(isPendingEpisode)) {
				await reloadList();
			}
		} catch {
			// Polling is best-effort; the next tick retries.
		} finally {
			detailFetching = false;
		}
	}

	function isPendingEpisode(episode: PodcastEpisode): boolean {
		return (
			episode.state === 'queued' || episode.state === 'downloading' || episode.state === 'importing'
		);
	}

	function playEpisode(episode: PodcastEpisode) {
		if (!episode.track_id || !detail || !podcastAccountReady) return;
		player.playPodcast(
			{
				id: episode.track_id,
				title: episode.title,
				artist_id: '',
				artist: detail.title,
				album_id: '',
				album: detail.title,
				track_number: 0,
				disc_number: 0,
				year: episode.published_at ? String(new Date(episode.published_at).getFullYear()) : '',
				genre: '',
				duration_ms: episode.duration_ms,
				codec: '',
				bitrate: 0,
				sample_rate: 0,
				channels: 0,
				has_cover: false
			},
			episode.id
		);
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}

	function episodeStateLabel(state: string): string {
		switch (state) {
			case 'new':
				return 'Sin descargar';
			case 'queued':
				return 'En cola';
			case 'downloading':
				return 'Descargando';
			case 'importing':
				return 'Importando';
			case 'ready':
				return 'Lista';
			case 'failed':
				return 'Fallida';
			default:
				return state;
		}
	}

	function episodeStateClass(state: string): string {
		switch (state) {
			case 'queued':
			case 'downloading':
			case 'importing':
				return 'border-warning/30 text-warning';
			case 'ready':
				return 'border-mint/30 text-mint';
			case 'failed':
				return 'border-danger/30 text-danger';
			default:
				return 'border-line text-muted';
		}
	}

	function dateLabel(value?: string): string {
		if (!value) return 'Sin fecha';
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return 'Sin fecha';
		return date.toLocaleDateString('es', { day: '2-digit', month: 'short', year: 'numeric' });
	}
</script>

<svelte:head><title>Podcasts · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1320px]">
	{#snippet headerActions()}
		<button
			type="button"
			onclick={openAddPodcast}
			class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
		>
			<Plus size={15} />
			Añadir podcast
		</button>
	{/snippet}

	<PageHeader
		kicker="Podcasts"
		title="Historias para"
		accent="tus oídos."
		description="Suscríbete a un feed RSS, elige episodios y descárgalos directamente al servidor. Sin proveedores intermedios: el audio viene del enlace que publica el podcast."
		actions={headerActions}
	/>

	{#if addPodcastOpen}
		<Modal
			title="Añadir un podcast"
			description="Suscríbete con la URL de un feed RSS o búscalo en el directorio."
			size="lg"
			onclose={closeAddPodcast}
		>
			{#snippet footer()}
				<button
					type="button"
					onclick={closeAddPodcast}
					disabled={subscribing}
					class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
				>
					Cerrar
				</button>
			{/snippet}

			{#if addError}
				<p
					class="mb-4 rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
					role="alert"
				>
					{addError}
				</p>
			{/if}

			<p class="text-[10px] font-medium tracking-[0.18em] text-accent uppercase">
				Desde una URL RSS
			</p>
			<form
				class="mt-2 flex flex-col gap-2 sm:flex-row"
				onsubmit={(event) => {
					event.preventDefault();
					void subscribe();
				}}
			>
				<label class="sr-only" for="podcast-feed-url">URL del feed RSS</label>
				<input
					id="podcast-feed-url"
					bind:value={feedUrl}
					type="url"
					placeholder="https://ejemplo.com/podcast/feed.xml"
					autocomplete="off"
					class="h-11 min-w-0 flex-1 rounded-xl border border-line bg-canvas px-4 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
				/>
				<button
					type="submit"
					disabled={subscribing}
					class="inline-flex h-11 shrink-0 items-center justify-center gap-2 rounded-full bg-accent px-5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-50"
				>
					{#if subscribing}
						<LoaderCircle class="animate-spin" size={15} />
					{:else}
						<Plus size={16} strokeWidth={2.5} />
					{/if}
					Suscribirse
				</button>
			</form>

			<div class="my-5 border-t border-line"></div>

			<div class="flex items-center gap-2">
				<Search size={16} class="text-accent" />
				<h3 class="font-display text-lg font-semibold tracking-[-0.02em] text-ink">
					Buscar en el directorio
				</h3>
			</div>
			<form
				class="mt-3 flex flex-col gap-2 sm:flex-row"
				onsubmit={(event) => {
					event.preventDefault();
					void searchDirectory();
				}}
			>
				<label class="sr-only" for="podcast-search">Buscar podcasts</label>
				<input
					id="podcast-search"
					bind:value={searchQuery}
					placeholder="Nombre del podcast…"
					autocomplete="off"
					class="h-11 min-w-0 flex-1 rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
				/>
				<button
					type="submit"
					disabled={searching}
					class="inline-flex h-11 shrink-0 items-center justify-center gap-2 rounded-full border border-line px-4 text-sm text-ink transition hover:border-accent/40 disabled:opacity-50"
				>
					{#if searching}
						<LoaderCircle class="animate-spin" size={15} />
					{:else}
						<Search size={15} />
					{/if}
					Buscar
				</button>
			</form>

			{#if podcastResults.length > 0}
				<ul class="mt-4 grid gap-2 sm:grid-cols-2">
					{#each podcastResults as result (result.feed_url)}
						<li class="flex items-center gap-3 rounded-xl border border-line bg-canvas/40 p-3">
							{#if result.artwork_url}
								<img
									src={result.artwork_url}
									alt=""
									class="size-12 shrink-0 rounded-lg border border-line object-cover"
								/>
							{/if}
							<div class="min-w-0 flex-1">
								<p class="truncate text-sm font-medium text-ink">{result.title}</p>
								<p class="truncate text-xs text-muted">
									{result.author}{result.genre ? ` · ${result.genre}` : ''}
								</p>
							</div>
							<button
								type="button"
								disabled={subscribing}
								onclick={() => void subscribeFeed(result.feed_url)}
								class="shrink-0 rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
							>
								Suscribirse
							</button>
						</li>
					{/each}
				</ul>
			{:else if directorySearched}
				<p
					class="mt-4 rounded-xl border border-dashed border-line-strong px-4 py-6 text-center text-sm text-muted"
				>
					No hay resultados para esa búsqueda.
				</p>
			{/if}

			<p class="mt-5 text-xs text-muted">
				Los episodios se guardan en la carpeta automática de podcasts.
				<a
					href={resolve('/settings')}
					class="font-medium text-accent transition hover:text-accent-strong"
				>
					Cambiar carpetas
				</a>
			</p>
		</Modal>
	{/if}

	{#if error}
		<p
			class="mt-6 rounded-2xl border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
			role="alert"
		>
			{error}
		</p>
	{/if}
	{#if notice}
		<p class="mt-6 rounded-2xl border border-mint/25 bg-mint/5 px-4 py-3 text-sm text-mint">
			{notice}
		</p>
	{/if}

	{#if loading}
		<div class="mt-8 grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]" aria-hidden="true">
			<div class="h-64 animate-pulse rounded-panel border border-line bg-surface"></div>
			<div class="h-96 animate-pulse rounded-panel border border-line bg-surface"></div>
		</div>
	{:else if podcasts.length === 0}
		<div
			class="mt-8 grid place-items-center rounded-panel border border-dashed border-line-strong bg-surface px-6 py-16 text-center"
		>
			<span
				class="grid size-12 place-items-center rounded-2xl border border-line bg-surface-raised text-muted"
			>
				<Rss size={22} />
			</span>
			<p class="mt-4 font-display text-2xl font-medium tracking-[-0.03em] text-ink">
				Todavía no sigues ningún podcast.
			</p>
			<p class="mt-2 max-w-md text-sm leading-relaxed text-muted">
				Usa «Añadir podcast» para pegar la URL de un feed RSS o buscarlo en el directorio. Verás sus
				episodios y podrás descargar cada uno a tu biblioteca.
			</p>
		</div>
	{:else}
		<div class="mt-8 grid gap-5 xl:grid-cols-[280px_minmax(0,1fr)]">
			<aside class="h-fit rounded-panel border border-line bg-surface p-3">
				<div class="flex items-center justify-between px-2 py-2">
					<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">Tus podcasts</p>
					<span class="text-[11px] text-faint">{podcasts.length}</span>
				</div>
				<ul class="space-y-1">
					{#each podcasts as podcast (podcast.id)}
						{@const isSelected = podcast.id === selectedId}
						<li>
							<button
								type="button"
								onclick={() => void selectPodcast(podcast.id)}
								aria-pressed={isSelected}
								class={[
									'flex w-full items-center gap-3 rounded-xl px-2 py-2 text-left transition',
									isSelected
										? 'bg-accent/10 text-ink'
										: 'text-muted hover:bg-surface-raised hover:text-ink'
								]}
							>
								{#if podcast.image_url}
									<img
										src={podcast.image_url}
										alt=""
										class="size-10 shrink-0 rounded-lg border border-line object-cover"
									/>
								{:else}
									<span
										class="grid size-10 shrink-0 place-items-center rounded-lg border border-line bg-surface-raised text-faint"
									>
										<Radio size={16} />
									</span>
								{/if}
								<span class="min-w-0 flex-1">
									<span class="block truncate text-sm font-medium">{podcast.title}</span>
									<span class="block truncate text-[11px] text-faint">
										{podcast.ready_count}/{podcast.episode_count} episodios listos
										{#if podcast.auto_download}
											· auto{/if}
									</span>
								</span>
							</button>
						</li>
					{/each}
				</ul>
			</aside>

			<section class="min-w-0">
				{#if detailLoading}
					<div class="h-96 animate-pulse rounded-panel border border-line bg-surface"></div>
				{:else if detail}
					<div class="rounded-panel border border-line bg-surface p-5 sm:p-6">
						<div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
							<div class="flex min-w-0 items-start gap-4">
								{#if detail.image_url}
									<img
										src={detail.image_url}
										alt=""
										class="size-20 shrink-0 rounded-2xl border border-line object-cover"
									/>
								{:else}
									<span
										class="grid size-20 shrink-0 place-items-center rounded-2xl border border-line bg-surface-raised text-muted"
									>
										<Radio size={28} />
									</span>
								{/if}
								<div class="min-w-0">
									<h2
										class="font-display text-2xl leading-tight font-medium tracking-[-0.03em] text-ink"
									>
										{detail.title}
									</h2>
									<p class="mt-1 text-sm text-muted">{detail.author || 'Autor desconocido'}</p>
									<p class="mt-2 line-clamp-3 text-sm leading-relaxed text-muted">
										{detail.description}
									</p>
									<div class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-faint">
										<span>{detail.episode_count} episodios</span>
										<span>{detail.ready_count} en la biblioteca</span>
										{#if detail.last_checked_at}
											<span>Actualizado {dateLabel(detail.last_checked_at)}</span>
										{/if}
									</div>
									<label
										class="mt-3 inline-flex cursor-pointer items-center gap-2 text-xs text-muted"
									>
										<input
											type="checkbox"
											checked={detail.auto_download}
											disabled={togglingAuto}
											onchange={toggleAutoDownload}
											class="size-3.5 accent-[var(--accent)]"
										/>
										Auto-descargar episodios nuevos
										{#if togglingAuto}
											<LoaderCircle class="animate-spin" size={12} />
										{/if}
									</label>
								</div>
							</div>
							<div class="flex shrink-0 items-center gap-2">
								<button
									type="button"
									disabled={refreshing}
									onclick={() => void refreshSelected()}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-2 text-xs text-muted transition hover:text-ink disabled:opacity-40"
								>
									{#if refreshing}
										<LoaderCircle class="animate-spin" size={14} />
									{:else}
										<RefreshCw size={14} />
									{/if}
									Actualizar feed
								</button>
								{#if detail.site_url}
									{@const siteUrl = detail.site_url}
									<button
										type="button"
										onclick={() => window.open(siteUrl, '_blank', 'noopener,noreferrer')}
										class="inline-flex items-center gap-1 rounded-full border border-line px-3 py-2 text-xs text-muted transition hover:text-ink"
									>
										Web
										<ExternalLink size={13} />
									</button>
								{/if}
								<button
									type="button"
									disabled={deletingPodcast}
									onclick={() => void unsubscribe()}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-2 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
								>
									<Trash2 size={13} /> Eliminar
								</button>
							</div>
						</div>

						{#if detail.last_error}
							<p
								class="mt-4 rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
							>
								Último error al actualizar: {detail.last_error}
							</p>
						{/if}
					</div>

					<div class="mt-4">
						{#if detail.episodes.length === 0}
							<p
								class="rounded-panel border border-dashed border-line-strong bg-surface px-5 py-10 text-center text-sm text-muted"
							>
								El feed no contiene episodios con audio.
							</p>
						{:else}
							<ul class="space-y-2">
								{#each detail.episodes as episode (episode.id)}
									<li class="rounded-panel border border-line bg-surface p-4 sm:p-5">
										<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
											<div class="min-w-0 flex-1">
												<div
													class="flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-faint"
												>
													<span>{dateLabel(episode.published_at)}</span>
													{#if episode.duration_ms > 0}
														<span>·</span>
														<span>{formatDurationMs(episode.duration_ms)}</span>
													{/if}
													<span
														class={[
															'rounded-full border px-2 py-0.5 text-[10px]',
															episodeStateClass(episode.state)
														]}
													>
														{episodeStateLabel(episode.state)}
													</span>
												</div>
												<h3
													class="mt-1 font-display text-lg leading-snug font-medium tracking-[-0.02em] text-ink"
												>
													{episode.title}
												</h3>
												{#if episode.description}
													<p class="mt-1 line-clamp-2 text-xs leading-relaxed text-muted">
														{episode.description}
													</p>
												{/if}
												{#if episode.error}
													<p class="mt-2 text-xs leading-relaxed text-danger">{episode.error}</p>
												{/if}
												{#if isPendingEpisode(episode)}
													<div
														class="mt-3 h-1.5 max-w-md overflow-hidden rounded-full bg-surface-raised"
													>
														<div
															class="h-full rounded-full bg-accent transition-[width] duration-300"
															style={`width: ${Math.round(episode.progress * 100)}%`}
														></div>
													</div>
												{/if}
											</div>
											<div class="flex shrink-0 items-center gap-2">
												{#if episode.state === 'ready' && episode.track_id}
													{@const position = podcastAccountReady
														? player.podcastPosition(episode.id, episode.track_id)
														: 0}
													<button
														type="button"
														disabled={!podcastAccountReady}
														onclick={() => playEpisode(episode)}
														class="inline-flex items-center gap-1.5 rounded-full bg-accent px-3.5 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong"
													>
														<Play size={13} />
														{position > 0 ? `Reanudar · ${formatTime(position)}` : 'Reproducir'}
													</button>
												{:else if episode.state === 'new' || episode.state === 'failed'}
													<button
														type="button"
														disabled={busyEpisode === episode.id}
														onclick={() => void download(episode)}
														class="inline-flex items-center gap-1.5 rounded-full border border-line px-3.5 py-2 text-xs text-muted transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
													>
														{#if busyEpisode === episode.id}
															<LoaderCircle class="animate-spin" size={13} />
														{:else}
															<Download size={13} />
														{/if}
														{episode.state === 'failed' ? 'Reintentar' : 'Descargar'}
													</button>
												{:else}
													<span class="inline-flex items-center gap-1.5 px-1 text-xs text-warning">
														<LoaderCircle class="animate-spin" size={12} />
														{episodeStateLabel(episode.state)}
													</span>
												{/if}
											</div>
										</div>
									</li>
								{/each}
							</ul>
						{/if}
					</div>
				{:else}
					<p
						class="rounded-panel border border-dashed border-line-strong bg-surface px-5 py-10 text-center text-sm text-muted"
					>
						Elige un podcast de la lista.
					</p>
				{/if}
			</section>
		</div>
	{/if}

	<p class="mt-8 text-sm leading-relaxed text-muted">
		Los episodios descargados se etiquetan y se importan a
		<code class="text-ink/80">Podcasts/…</code> dentro de tu biblioteca, así que también puedes encontrarlos
		con el buscador y el player habituales.
	</p>

	<a
		href={resolve('/')}
		class="mt-8 inline-flex items-center gap-2 text-sm text-muted transition hover:text-ink"
	>
		Volver al inicio
	</a>
</div>
