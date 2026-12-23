<script lang="ts">
	import { tr, pluralMessage, locale } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onMount } from 'svelte';
	import { AnswerOrder } from '#lib/latest.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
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
	import {
		createPodcast,
		deletePodcast,
		downloadPodcastEpisode,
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
	const answers = new AnswerOrder();
	const podcastAccountReady = $derived(player.accountId !== null);

	onMount(() => {
		void initialLoad();
		const timer = setInterval(() => void pollDetail(), 1000);
		return () => {
			clearInterval(timer);
		};
	});

	async function initialLoad() {
		loading = true;
		error = null;
		try {
			podcasts = (await getPodcasts()).podcasts;
			if (podcasts.length > 0) {
				const requested = page.url.searchParams.get('suscripcion');
				await selectPodcast(
					podcasts.find((podcast) => podcast.id === requested)?.id ?? podcasts[0].id
				);
			}
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_load_podcasts'));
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

	/** Ignores the answer when another podcast is open by now or a newer one is on screen. */
	function showDetail(id: string, turn: number, updated: PodcastDetail) {
		if (selectedId === id && answers.accept(turn)) detail = updated;
	}

	async function selectPodcast(id: string) {
		if (selectedId === id && detail?.id === id) return;
		selectedId = id;
		detail = null;
		detailLoading = true;
		error = null;
		notice = null;
		const turn = answers.send();
		try {
			showDetail(id, turn, await getPodcast(id));
		} catch (cause) {
			if (selectedId === id) error = errorMessage(cause, tr('podcasts.could_not_open_the_podcast'));
		} finally {
			if (selectedId === id) detailLoading = false;
		}
	}

	async function subscribe() {
		const value = feedUrl.trim();
		addError = null;
		notice = null;
		if (!value) {
			addError = tr('podcasts.paste_the_rss_feed_url_to_subscribe');
			return;
		}
		subscribing = true;
		try {
			const created = await createPodcast(value);
			feedUrl = '';
			selectedId = created.id;
			detail = created;
			detailLoading = false;
			await reloadList();
			addPodcastOpen = false;
			notice = tr('podcasts.subscribed', { title: created.title });
		} catch (cause) {
			addError = errorMessage(cause, tr('podcasts.could_not_subscribe_to_the_feed'));
		} finally {
			subscribing = false;
		}
	}

	async function searchDirectory() {
		const value = searchQuery.trim();
		addError = null;
		notice = null;
		if (!value) {
			addError = tr('podcasts.enter_a_name_to_search_podcasts');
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
			addError = errorMessage(cause, tr('podcasts.could_not_search_podcasts'));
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
			detailLoading = false;
			await reloadList();
			addPodcastOpen = false;
			notice = tr('podcasts.subscribed', { title: created.title });
		} catch (cause) {
			addError = errorMessage(cause, tr('podcasts.could_not_subscribe_to_the_feed'));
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
		if (!access.admin) return;
		if (!detail) return;
		const { id } = detail;
		refreshing = true;
		error = null;
		notice = null;
		try {
			const turn = answers.send();
			showDetail(id, turn, await refreshPodcast(id));
			await reloadList();
			notice = tr('podcasts.feed_updated');
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_update_the_feed'));
			try {
				const turn = answers.send();
				showDetail(id, turn, await getPodcast(id));
			} catch {
				// Keep the error message as the primary feedback.
			}
		} finally {
			refreshing = false;
		}
	}

	async function unsubscribe() {
		if (!access.admin) return;
		if (!detail) return;
		if (
			!(await askConfirm({
				title: tr('podcasts.unsubscribe'),
				message: tr('podcasts.unsubscribe_confirm', { title: detail.title }),
				confirmLabel: tr('podcasts.unsubscribe'),
				danger: true
			}))
		) {
			return;
		}
		deletingPodcast = true;
		error = null;
		notice = null;
		const { id, title: removedTitle } = detail;
		try {
			await deletePodcast(id);
			const wasOpen = selectedId === id;
			if (wasOpen) {
				selectedId = null;
				detail = null;
			}
			await reloadList();
			if (wasOpen && podcasts.length > 0) await selectPodcast(podcasts[0].id);
			notice = tr('podcasts.unsubscribed', { title: removedTitle });
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_remove_the_subscription'));
		} finally {
			deletingPodcast = false;
		}
	}

	async function toggleAutoDownload(event: Event) {
		if (!detail) return;
		const checkbox = event.currentTarget as HTMLInputElement;
		const enabled = checkbox.checked;
		const { id } = detail;
		togglingAuto = true;
		error = null;
		notice = null;
		try {
			const turn = answers.send();
			showDetail(id, turn, await setPodcastAutoDownload(id, enabled));
			await reloadList();
			notice = tr(
				enabled
					? 'podcasts.auto_download_is_on_new_episodes_will_be_queued_when_available'
					: 'podcasts.auto_download_is_off'
			);
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_change_auto_download'));
			checkbox.checked = !enabled;
		} finally {
			togglingAuto = false;
		}
	}

	async function download(episode: PodcastEpisode) {
		if (!access.admin) return;
		if (!detail) return;
		busyEpisode = episode.id;
		error = null;
		notice = null;
		try {
			const updated = await downloadPodcastEpisode(episode.id);
			if (!detail) return;
			detail = {
				...detail,
				episodes: detail.episodes.map((item) => (item.id === updated.id ? updated : item))
			};
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_queue_the_episode'));
		} finally {
			busyEpisode = null;
		}
	}

	async function pollDetail() {
		const current = detail;
		if (!current || detailFetching || !current.episodes.some(isPendingEpisode)) return;
		detailFetching = true;
		try {
			const turn = answers.send();
			const next = await getPodcast(current.id);
			if (detail?.id !== next.id || !answers.accept(turn)) return;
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
		void player.playPodcast(
			{
				id: episode.track_id,
				media_kind: 'podcast',
				podcast_id: detail.id,
				podcast_title: detail.title,
				episode_id: episode.id,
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
				return tr('podcasts.not_downloaded');
			case 'queued':
				return tr('podcasts.queued');
			case 'downloading':
				return tr('podcasts.downloading');
			case 'importing':
				return tr('podcasts.importing');
			case 'ready':
				return tr('podcasts.ready');
			case 'failed':
				return tr('podcasts.failed');
			default:
				return state;
		}
	}

	function episodeStateClass(state: string): string {
		switch (state) {
			case 'queued':
			case 'downloading':
			case 'importing':
				return 'text-warning';
			case 'ready':
				return 'text-mint';
			case 'failed':
				return 'text-danger';
			default:
				return 'text-muted';
		}
	}

	function dateLabel(value?: string): string {
		if (!value) return tr('podcasts.no_date');
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return tr('podcasts.no_date');
		return date.toLocaleDateString(locale.language, {
			day: '2-digit',
			month: 'short',
			year: 'numeric'
		});
	}
</script>

<svelte:head><title>{tr('podcasts.podcasts_audiofonyx')}</title></svelte:head>

<div class="podcasts-view mx-auto max-w-[1320px]">
	<header class="podcasts-heading">
		<h1>{tr('podcasts.podcasts')}</h1>
		{#if error}
			<p class="text-xs text-danger" role="alert">{error}</p>
		{:else if notice}
			<p class="text-xs text-accent" role="status">{notice}</p>
		{/if}
	</header>

	<div class="podcasts-actions">
		{#if !loading && podcasts.length > 0}
			<span class="text-xs text-muted">
				{pluralMessage(podcasts.length, 'podcasts.count.one', 'podcasts.count.other')}
			</span>
		{/if}
		{#if access.admin}<button
				type="button"
				class="podcasts-add inline-flex items-center gap-1.5 rounded-[.58rem] bg-accent px-3 py-2 text-xs font-semibold text-accent-ink hover:bg-accent-strong"
				onclick={openAddPodcast}
			>
				<Plus size={15} aria-hidden="true" />
				{tr('podcasts.add_podcast')}
			</button>{/if}
	</div>

	{#if addPodcastOpen}
		<Modal
			title={tr('podcasts.add_a_podcast')}
			description={tr('podcasts.subscribe_using_an_rss_feed_url_or_find_a_show_in_the_directory')}
			size="lg"
			onclose={closeAddPodcast}
		>
			{#snippet footer()}
				<button
					type="button"
					onclick={closeAddPodcast}
					disabled={subscribing}
					class="rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
				>
					{tr('shared.close')}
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

			<p class="text-xs font-semibold text-ink">{tr('podcasts.fromFeed')}</p>
			<form
				class="mt-2 flex flex-col gap-2 sm:flex-row"
				onsubmit={(event) => {
					event.preventDefault();
					void subscribe();
				}}
			>
				<label class="sr-only" for="podcast-feed-url">{tr('podcasts.rss_feed_url')}</label>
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
					class="inline-flex h-11 shrink-0 items-center justify-center gap-2 rounded-[.58rem] bg-accent px-5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-50"
				>
					{#if subscribing}
						<LoaderCircle class="animate-spin" size={15} />
					{:else}
						<Plus size={16} strokeWidth={2.5} />
					{/if}
					{tr('podcasts.subscribe_action')}
				</button>
			</form>

			<div class="my-5 border-t border-line"></div>

			<div class="flex items-center gap-2">
				<Search size={16} class="text-accent" />
				<h3 class="font-display text-lg font-semibold tracking-[-0.02em] text-ink">
					{tr('podcasts.directory')}
				</h3>
			</div>
			<form
				class="mt-3 flex flex-col gap-2 sm:flex-row"
				onsubmit={(event) => {
					event.preventDefault();
					void searchDirectory();
				}}
			>
				<label class="sr-only" for="podcast-search">{tr('podcasts.search_podcasts')}</label>
				<input
					id="podcast-search"
					bind:value={searchQuery}
					placeholder={tr('podcasts.podcast_name')}
					autocomplete="off"
					class="h-11 min-w-0 flex-1 rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
				/>
				<button
					type="submit"
					disabled={searching}
					class="inline-flex h-11 shrink-0 items-center justify-center gap-2 rounded-[.58rem] border border-line px-4 text-sm text-ink transition hover:border-accent/40 disabled:opacity-50"
				>
					{#if searching}
						<LoaderCircle class="animate-spin" size={15} />
					{:else}
						<Search size={15} />
					{/if}
					{tr('shared.searchAction')}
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
								<p dir="auto" class="truncate text-sm font-medium text-ink">{result.title}</p>
								<p class="truncate text-xs text-muted">
									{result.author}{result.genre ? ` · ${result.genre}` : ''}
								</p>
							</div>
							<button
								type="button"
								disabled={subscribing}
								onclick={() => void subscribeFeed(result.feed_url)}
								class="shrink-0 rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
							>
								{tr('podcasts.subscribe')}
							</button>
						</li>
					{/each}
				</ul>
			{:else if directorySearched}
				<p
					class="mt-4 rounded-xl border border-dashed border-line-strong px-4 py-6 text-center text-sm text-muted"
				>
					{tr('podcasts.no_search_results')}
				</p>
			{/if}

			<p class="mt-5 text-xs text-muted">
				{tr('podcasts.episodes_are_saved_to_the_automatic_podcast_folder')}
				<a
					href={resolve('/settings')}
					class="font-medium text-accent transition hover:text-accent-strong"
				>
					{tr('podcasts.changeFolders')}
				</a>
			</p>
		</Modal>
	{/if}

	{#if loading}
		<div class="mt-8 grid grid-cols-1 gap-4 xl:grid-cols-[280px_minmax(0,1fr)]" aria-hidden="true">
			<div class="h-64 animate-pulse rounded-panel border border-line bg-surface"></div>
			<div class="h-96 animate-pulse rounded-panel border border-line bg-surface"></div>
		</div>
	{:else if podcasts.length === 0 && error}
		<button
			type="button"
			class="mt-2 inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-2 text-xs text-accent"
			onclick={() => void initialLoad()}
		>
			<RefreshCw size={14} aria-hidden="true" />
			{tr('podcasts.retry')}
		</button>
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
				{tr('podcasts.you_don_t_follow_any_podcasts_yet')}
			</p>
			<p class="mt-2 max-w-md text-sm leading-relaxed text-muted">
				{tr('podcasts.add_a_show_from_its_rss_feed_or_find_it_in_the_directory')}
			</p>
		</div>
	{:else}
		<div class="mt-3 grid grid-cols-1 gap-3 lg:grid-cols-[minmax(12rem,15rem)_minmax(0,1fr)]">
			<aside class="h-fit rounded-panel border border-line bg-surface p-3">
				<div class="flex items-center justify-between px-2 py-2">
					<p class="text-xs font-semibold text-ink">{tr('podcasts.subscriptions')}</p>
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
									'flex w-full items-center gap-3 rounded-xl px-2 py-2 text-start transition',
									isSelected
										? 'bg-[var(--native-mint-low)] text-[var(--native-on-mint)]'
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
									<span dir="auto" class="block truncate text-sm font-medium">{podcast.title}</span>
									<span class="block truncate text-[11px] text-faint">
										{tr('podcasts.readyOf', {
											ready: podcast.ready_count,
											total: podcast.episode_count
										})}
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
					<div class="rounded-panel border border-line bg-surface p-3 sm:p-4">
						<div class="grid gap-3">
							<div class="flex min-w-0 items-start gap-4">
								{#if detail.image_url}
									<img
										src={detail.image_url}
										alt=""
										class="size-16 shrink-0 rounded-lg border border-line object-cover"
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
										dir="auto"
										class="font-display text-xl leading-tight font-semibold tracking-[-0.03em] text-ink"
									>
										{detail.title}
									</h2>
									<p class="mt-1 text-sm text-muted">
										{detail.author || tr('podcasts.unknown_author')}
									</p>
									<p dir="auto" class="mt-2 line-clamp-3 text-sm leading-relaxed text-muted">
										{detail.description}
									</p>
									<div class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-faint">
										<span>
											{pluralMessage(
												detail.episode_count,
												'podcasts.episodeOne',
												'podcasts.episodeMany'
											)}
										</span>
										<span>{tr('podcasts.inLibrary', { count: detail.ready_count })}</span>
										{#if detail.last_checked_at}
											<span>
												{tr('podcasts.updatedOn', { date: dateLabel(detail.last_checked_at) })}
											</span>
										{/if}
									</div>
									{#if access.admin}<label
											class="mt-3 inline-flex cursor-pointer items-center gap-2 text-xs text-muted"
										>
											<input
												type="checkbox"
												checked={detail.auto_download}
												disabled={togglingAuto}
												onchange={toggleAutoDownload}
												class="size-3.5 accent-[var(--accent)]"
											/>
											{tr('podcasts.automatic_download')}
											{#if togglingAuto}
												<LoaderCircle class="animate-spin" size={12} />
											{/if}
										</label>{/if}
								</div>
							</div>
							<div class="flex flex-wrap items-center gap-1.5">
								{#if access.admin}<button
										type="button"
										disabled={refreshing}
										onclick={() => void refreshSelected()}
										class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-2 text-xs text-muted transition hover:text-ink disabled:opacity-40"
									>
										{#if refreshing}
											<LoaderCircle class="animate-spin" size={14} />
										{:else}
											<RefreshCw size={14} />
										{/if}
										{tr('podcasts.refreshEpisodes')}
									</button>{/if}
								{#if detail.site_url}
									{@const siteUrl = detail.site_url}
									<button
										type="button"
										onclick={() => window.open(siteUrl, '_blank', 'noopener,noreferrer')}
										class="inline-flex items-center gap-1 rounded-[.58rem] border border-line px-3 py-2 text-xs text-muted transition hover:text-ink"
									>
										{tr('podcasts.website')}
										<ExternalLink size={13} />
									</button>
								{/if}
								{#if access.admin}<button
										type="button"
										disabled={deletingPodcast}
										onclick={() => void unsubscribe()}
										class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-2 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
									>
										<Trash2 size={13} />
										{tr('shared.delete')}
									</button>{/if}
							</div>
						</div>

						{#if detail.last_error}
							<p
								class="mt-4 rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
							>
								{tr('podcasts.error_refresh', { error: detail.last_error })}
							</p>
						{/if}
					</div>

					<div class="mt-3">
						<h2 class="mb-2 text-sm font-semibold text-ink">{tr('podcasts.episodes')}</h2>
						{#if detail.episodes.length === 0}
							<p
								class="rounded-panel border border-dashed border-line-strong bg-surface px-5 py-10 text-center text-sm text-muted"
							>
								{tr('podcasts.empty_feed')}
							</p>
						{:else}
							<ul class="space-y-2">
								{#each detail.episodes as episode (episode.id)}
									<li class="rounded-panel border border-line bg-surface p-3 sm:p-4">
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
															'podcast-episode-state font-semibold',
															episodeStateClass(episode.state)
														]}
													>
														{episodeStateLabel(episode.state)}
													</span>
												</div>
												<h3
													dir="auto"
													class="mt-1 font-display text-lg leading-snug font-medium tracking-[-0.02em] text-ink"
												>
													{episode.title}
												</h3>
												{#if episode.description}
													<p
														dir="auto"
														class="mt-1 line-clamp-2 text-xs leading-relaxed text-muted"
													>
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
											<div class="flex flex-wrap items-center gap-1.5">
												{#if episode.state === 'ready' && episode.track_id}
													{@const position = podcastAccountReady
														? player.podcastPosition(episode.id, episode.track_id)
														: 0}
													<button
														type="button"
														disabled={!podcastAccountReady}
														onclick={() => playEpisode(episode)}
														class="inline-flex items-center gap-1.5 rounded-[.58rem] bg-accent px-3.5 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong"
													>
														<Play size={13} />
														{position > 0
															? `Reanudar · ${formatTime(position)}`
															: tr('podcasts.play')}
													</button>
												{:else if access.admin && (episode.state === 'new' || episode.state === 'failed')}
													<button
														type="button"
														disabled={busyEpisode === episode.id}
														onclick={() => void download(episode)}
														class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3.5 py-2 text-xs text-muted transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
													>
														{#if busyEpisode === episode.id}
															<LoaderCircle class="animate-spin" size={13} />
														{:else}
															<Download size={13} />
														{/if}
														{episode.state === 'failed'
															? tr('podcasts.retry')
															: tr('podcasts.download')}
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
						{tr('podcasts.choose')}
					</p>
				{/if}
			</section>
		</div>
	{/if}
</div>

<style>
	.podcasts-heading,
	.podcasts-actions {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
	}
	.podcasts-heading {
		margin: 0 0 0.58rem;
	}
	.podcasts-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.podcasts-heading p {
		min-width: 0;
		max-width: 34rem;
		overflow-wrap: anywhere;
	}
	.podcasts-actions {
		min-height: 35px;
	}
	.podcasts-add {
		min-height: 35px;
		margin-inline-start: auto;
	}
	.podcasts-view :global(button:focus-visible),
	.podcasts-view :global(a:focus-visible) {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.podcast-episode-state::before {
		content: '';
		display: inline-block;
		width: 0.32rem;
		height: 0.32rem;
		margin-inline-end: 0.28rem;
		vertical-align: 0.12em;
		border-radius: 50%;
		background: currentColor;
	}
</style>
