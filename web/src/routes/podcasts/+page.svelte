<script lang="ts">
	import { tr, locale } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { onMount, tick } from 'svelte';
	import { AnswerOrder } from '#lib/latest.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import {
		ChevronDown,
		Download,
		ExternalLink,
		LoaderCircle,
		Pause,
		Play,
		Plus,
		Radio,
		RefreshCw,
		RotateCw,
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
		getPodcastProgress,
		getPodcasts,
		refreshPodcast,
		searchPodcasts,
		setPodcastAutoDownload,
		type EpisodePlaybackProgress,
		type Podcast,
		type PodcastDetail,
		type PodcastEpisode,
		type PodcastSearchResult
	} from '#lib/api/client.js';
	import { formatDurationMs, formatTime } from '#lib/format.js';
	import { player } from '#lib/player.svelte.js';
	import {
		episodeGroup,
		episodeLine,
		isPending,
		listening,
		openingEpisode,
		type EpisodeGroup
	} from '#lib/podcast-episodes.js';

	type Tab = 'all' | EpisodeGroup;
	interface Entry {
		episode: PodcastEpisode;
		show: PodcastDetail;
	}

	let podcasts = $state<Podcast[]>([]);
	let details = $state<Record<string, PodcastDetail>>({});
	let saved = $state.raw<EpisodePlaybackProgress[]>([]);
	let finishedHere = $state<Record<string, boolean>>({});
	let opened = $state<Record<string, boolean>>({});
	let chosenId = $state<string | null>(null);
	let tab = $state<Tab>('all');
	let query = $state('');
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let feedUrl = $state('');
	let subscribing = $state(false);
	let refreshing = $state<string | null>(null);
	let deleting = $state<string | null>(null);
	let togglingAuto = $state<string | null>(null);
	let busyEpisode = $state<string | null>(null);
	let searchQuery = $state('');
	let podcastResults = $state<PodcastSearchResult[]>([]);
	let searching = $state(false);
	let addPodcastOpen = $state(false);
	let addError = $state<string | null>(null);
	let directorySearched = $state(false);
	let top = $state<HTMLElement>();
	let polling = false;
	const orders: Record<string, AnswerOrder> = {};
	const podcastAccountReady = $derived(player.accountId !== null);
	const requested = page.url.searchParams.get('suscripcion');

	const shows = $derived(podcasts.flatMap((podcast) => details[podcast.id] ?? []));
	const entries = $derived(
		shows.flatMap((show) => show.episodes.map((episode): Entry => ({ episode, show })))
	);
	const savedById = $derived(new Map(saved.map((row) => [row.episode_id, row])));
	const playingId = $derived(player.current?.podcastEpisode?.id);
	const opening = $derived.by(() => {
		const playing = entries.find((entry) => entry.episode.id === playingId);
		if (playing) return playing;
		const asked = entries.filter((entry) => entry.show.id === requested);
		const from = asked.length > 0 ? asked : entries;
		const episode = openingEpisode(
			from.map((entry) => entry.episode),
			saved.map((row) => row.episode_id),
			(item) => heardOf(item).position
		);
		return from.find((entry) => entry.episode === episode);
	});
	const selected = $derived(entries.find((entry) => entry.episode.id === chosenId) ?? opening);
	const selectedShow = $derived(selected?.show ?? shows[0]);
	const total = $derived({
		ready: entries.filter((entry) => episodeGroup(entry.episode) === 'ready').length,
		failed: entries.filter((entry) => episodeGroup(entry.episode) === 'failed').length,
		new: entries.filter((entry) => episodeGroup(entry.episode) === 'new').length
	});
	const needle = $derived(query.trim().toLocaleLowerCase(locale.language));
	const visible = $derived(
		shows
			.map((show) => {
				const named = show.title.toLocaleLowerCase(locale.language).includes(needle);
				const episodes = show.episodes.filter(
					(episode) =>
						(tab === 'all' || episodeGroup(episode) === tab) &&
						(named || episode.title.toLocaleLowerCase(locale.language).includes(needle))
				);
				return { show, episodes };
			})
			.filter(
				({ show, episodes }) =>
					episodes.length > 0 || (tab === 'all' && needle === '' && show.episodes.length === 0)
			)
	);

	onMount(() => {
		void initialLoad();
		const timer = setInterval(() => {
			const id = player.current?.podcastEpisode?.id;
			if (id && player.podcastCompleted) finishedHere[id] = true;
			void pollPending();
		}, 1000);
		return () => {
			clearInterval(timer);
		};
	});

	async function initialLoad() {
		loading = true;
		error = null;
		try {
			const [list, progress] = await Promise.all([
				getPodcasts(),
				// Without it the page still lists and plays; this device remembers its own positions.
				getPodcastProgress().catch(() => ({ progress: [] }))
			]);
			podcasts = list.podcasts;
			saved = progress.progress;
			const answers = await Promise.allSettled(podcasts.map((podcast) => loadShow(podcast.id)));
			const failed = answers.find((answer) => answer.status === 'rejected');
			if (failed) error = errorMessage(failed.reason, tr('podcasts.could_not_open_the_podcast'));
			const first = requested && details[requested] ? requested : selected?.show.id;
			if (first) opened[first] = true;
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
			// The episodes remain usable; the list refreshes again on navigation.
		}
	}

	/** Applies an answer about a show unless a newer one is already on screen. */
	async function applyShow(id: string, ask: () => Promise<PodcastDetail>) {
		const order = (orders[id] ??= new AnswerOrder());
		const turn = order.send();
		const answer = await ask();
		if (order.accept(turn)) details[id] = answer;
	}

	function loadShow(id: string) {
		return applyShow(id, () => getPodcast(id));
	}

	async function pollPending() {
		const pending = shows.filter((show) => show.episodes.some(isPending));
		if (polling || pending.length === 0) return;
		polling = true;
		try {
			await Promise.all(pending.map((show) => loadShow(show.id)));
			if (pending.some((show) => !details[show.id]?.episodes.some(isPending))) await reloadList();
		} catch {
			// Polling is best-effort; the next tick retries.
		} finally {
			polling = false;
		}
	}

	async function added(created: PodcastDetail) {
		details[created.id] = created;
		await reloadList();
		opened[created.id] = true;
		chosenId = created.episodes[0]?.id ?? chosenId;
		addPodcastOpen = false;
		notice = tr('podcasts.subscribed', { title: created.title });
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
			await added(created);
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
			await added(created);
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

	async function refresh(id: string) {
		if (!access.admin) return;
		refreshing = id;
		error = null;
		notice = null;
		try {
			await applyShow(id, () => refreshPodcast(id));
			await reloadList();
			notice = tr('podcasts.feed_updated');
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_update_the_feed'));
			await loadShow(id).catch(() => {
				// Keep the error message as the primary feedback.
			});
		} finally {
			refreshing = null;
		}
	}

	async function unsubscribe(show: PodcastDetail) {
		if (!access.admin) return;
		if (
			!(await askConfirm({
				title: tr('podcasts.unsubscribe'),
				message: tr('podcasts.unsubscribe_confirm', { title: show.title }),
				confirmLabel: tr('podcasts.unsubscribe'),
				danger: true
			}))
		) {
			return;
		}
		const { id, title: removedTitle } = show;
		deleting = id;
		error = null;
		notice = null;
		try {
			await deletePodcast(id);
			delete details[id];
			await reloadList();
			notice = tr('podcasts.unsubscribed', { title: removedTitle });
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_remove_the_subscription'));
		} finally {
			deleting = null;
		}
	}

	async function toggleAutoDownload(id: string, event: Event) {
		const checkbox = event.currentTarget as HTMLInputElement;
		const enabled = checkbox.checked;
		togglingAuto = id;
		error = null;
		notice = null;
		try {
			await applyShow(id, () => setPodcastAutoDownload(id, enabled));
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
			togglingAuto = null;
		}
	}

	async function download({ episode, show }: Entry) {
		if (!access.admin) return;
		busyEpisode = episode.id;
		error = null;
		notice = null;
		try {
			const updated = await downloadPodcastEpisode(episode.id);
			const current = details[show.id];
			if (!current) return;
			details[show.id] = {
				...current,
				episodes: current.episodes.map((item) => (item.id === updated.id ? updated : item))
			};
		} catch (cause) {
			error = errorMessage(cause, tr('podcasts.could_not_queue_the_episode'));
		} finally {
			busyEpisode = null;
		}
	}

	function heardOf(episode: PodcastEpisode) {
		if (playingId === episode.id) {
			return player.podcastCompleted
				? { position: 0, finished: true }
				: { position: player.currentTime, finished: false };
		}
		return listening(
			episode,
			episode.track_id ? player.podcastPosition(episode.id, episode.track_id) : 0,
			savedById.get(episode.id),
			finishedHere[episode.id]
		);
	}

	function isSounding(episode: PodcastEpisode): boolean {
		return playingId === episode.id && player.playWhenReady && !player.podcastCompleted;
	}

	async function select(entry: Entry) {
		chosenId = entry.episode.id;
		await tick();
		if (top && top.getBoundingClientRect().top < 0) {
			const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
			top.scrollIntoView({ behavior: still ? 'auto' : 'smooth', block: 'start' });
		}
	}

	function play({ episode, show }: Entry) {
		if (episodeGroup(episode) !== 'ready' || !episode.track_id || !podcastAccountReady) return;
		finishedHere[episode.id] = false;
		void player.playPodcast(
			{
				id: episode.track_id,
				media_kind: 'podcast',
				podcast_id: show.id,
				podcast_title: show.title,
				episode_id: episode.id,
				title: episode.title,
				artist_id: '',
				artist: show.title,
				album_id: '',
				album: show.title,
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

	/** The button of an episode: play or pause what is in the library, fetch what is not. */
	function act(entry: Entry) {
		void select(entry);
		if (episodeGroup(entry.episode) !== 'ready') void download(entry);
		else if (isSounding(entry.episode)) player.toggle();
		else play(entry);
	}

	function actionLabel(episode: PodcastEpisode): string {
		if (isPending(episode)) return stateLabel(episode);
		const group = episodeGroup(episode);
		if (group === 'failed') return tr('podcasts.retry');
		if (group === 'new') return tr('podcasts.download');
		if (isSounding(episode)) return tr('podcasts.pause');
		return heardOf(episode).position > 0 ? tr('podcasts.resume') : tr('podcasts.play');
	}

	function canAct(episode: PodcastEpisode): boolean {
		if (isPending(episode)) return false;
		return episodeGroup(episode) === 'ready' ? podcastAccountReady : access.admin;
	}

	function stateLabel(episode: PodcastEpisode): string {
		if (episode.state === 'queued') return tr('podcasts.queued');
		if (episode.state === 'importing') return tr('podcasts.importing');
		if (episode.state === 'downloading') return tr('podcasts.downloading');
		const group = episodeGroup(episode);
		if (group === 'failed') return tr('podcasts.failed');
		if (group === 'new') return tr('podcasts.not_downloaded');
		const { position, finished } = heardOf(episode);
		if (position > 0) return tr('podcasts.halfway');
		return finished ? tr('podcasts.finished') : tr('podcasts.ready');
	}

	function share(episode: PodcastEpisode): number {
		const { position, finished } = heardOf(episode);
		if (finished) return 1;
		return episode.duration_ms > 0 ? Math.min(1, (position * 1000) / episode.duration_ms) : 0;
	}

	function minutesLeft(episode: PodcastEpisode): string {
		const { position } = heardOf(episode);
		if (position <= 0 || episode.duration_ms <= 0) return '';
		const minutes = Math.max(1, Math.round((episode.duration_ms / 1000 - position) / 60));
		return tr('podcasts.minutesLeft', { minutes });
	}

	function percent(value: number): string {
		return new Intl.NumberFormat(locale.language, { style: 'percent' }).format(value);
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}

	function dateLabel(value?: string, short = false): string {
		const date = new Date(value ?? '');
		if (Number.isNaN(date.getTime())) return tr('podcasts.no_date');
		const thisYear = date.getFullYear() === new Date().getFullYear();
		return date.toLocaleDateString(locale.language, {
			day: 'numeric',
			month: 'short',
			year: short && thisYear ? undefined : 'numeric'
		});
	}
</script>

{#snippet cover(show: Podcast)}
	<span class="cover">
		{#if show.image_url}
			<img src={show.image_url} alt="" loading="lazy" referrerpolicy="no-referrer" />
		{:else}
			<Radio aria-hidden="true" />
		{/if}
	</span>
{/snippet}

{#snippet line(show: PodcastDetail)}
	<span class="line" aria-hidden="true">
		{#each episodeLine(show.episodes) as part, index (index)}
			<i data-tone={part.tone} style:flex-grow={part.episodes}></i>
		{/each}
	</span>
{/snippet}

{#snippet actionIcon(episode: PodcastEpisode, size: number)}
	{#if isPending(episode) || busyEpisode === episode.id}
		<LoaderCircle class="animate-spin" {size} aria-hidden="true" />
	{:else if episodeGroup(episode) === 'failed'}
		<RotateCw {size} aria-hidden="true" />
	{:else if episodeGroup(episode) === 'new'}
		<Download {size} aria-hidden="true" />
	{:else if isSounding(episode)}
		<Pause {size} aria-hidden="true" />
	{:else}
		<Play {size} aria-hidden="true" />
	{/if}
{/snippet}

<svelte:head><title>{tr('podcasts.podcasts_audiofonyx')}</title></svelte:head>

<div class="podcasts-view mx-auto max-w-[1480px]">
	<header class="podcasts-heading">
		<h1>{tr('podcasts.podcasts')}</h1>
		<div class="tools">
			{#if error}
				<p class="message danger" role="alert">{error}</p>
			{:else if notice}
				<p class="message" role="status">{notice}</p>
			{/if}
			{#if access.admin}<button type="button" class="control primary" onclick={openAddPodcast}>
					<Plus size={15} aria-hidden="true" />
					{tr('podcasts.add_podcast')}
				</button>{/if}
		</div>
	</header>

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
		<div class="now" aria-hidden="true">
			<div class="sheet h-64 animate-pulse"></div>
			<div class="sheet h-64 animate-pulse"></div>
		</div>
	{:else if podcasts.length === 0 && error}
		<button type="button" class="control" onclick={() => void initialLoad()}>
			<RefreshCw size={14} aria-hidden="true" />
			{tr('podcasts.retry')}
		</button>
	{:else if podcasts.length === 0}
		<div class="sheet empty">
			<Rss size={28} aria-hidden="true" />
			<p class="title">{tr('podcasts.you_don_t_follow_any_podcasts_yet')}</p>
			<p>{tr('podcasts.add_a_show_from_its_rss_feed_or_find_it_in_the_directory')}</p>
		</div>
	{:else}
		<div class="now" bind:this={top} data-alone={selected ? undefined : ''}>
			{#if selected}
				{@const episode = selected.episode}
				{@const heard = heardOf(episode)}
				<section class="sheet card">
					<div class="card-head">
						{@render cover(selected.show)}
						<div class="who">
							<p class={['eyebrow', isSounding(episode) && 'live']}>
								{#if isSounding(episode)}
									{tr('podcasts.nowPlaying')}
								{:else if chosenId}
									{tr('podcasts.episode')}
								{:else if heard.position > 0}
									{tr('podcasts.continueListening')}
								{:else}
									{tr('podcasts.latestEpisode')}
								{/if}
							</p>
							<h2 dir="auto">{episode.title}</h2>
							<p class="by">
								<bdi>{selected.show.title}</bdi>{episode.duration_ms > 0
									? ` · ${formatDurationMs(episode.duration_ms)}`
									: ''}
							</p>
						</div>
						{#if isPending(episode) || canAct(episode)}
							<button
								type="button"
								class={['control', episodeGroup(episode) === 'ready' && 'primary']}
								disabled={!canAct(episode) || busyEpisode === episode.id}
								onclick={() => act(selected)}
							>
								{@render actionIcon(episode, 15)}
								{actionLabel(episode)}
							</button>
						{/if}
					</div>
					<p class="about" dir="auto">{episode.description}</p>
					<div>
						<div class="bar" aria-hidden="true">
							<i
								style:width="{(episode.state === 'downloading'
									? episode.progress
									: share(episode)) * 100}%"
							></i>
						</div>
						<p class="bar-text">
							{#if episode.state === 'downloading'}
								<span>
									{tr('podcasts.percentDownloaded', { percent: percent(episode.progress) })}
								</span>
							{:else if episodeGroup(episode) === 'failed'}
								<span class="danger">{episode.error || tr('podcasts.failed')}</span>
							{:else if heard.position > 0}
								<span>{tr('podcasts.heardTime', { time: formatTime(heard.position) })}</span>
								<span>{minutesLeft(episode)}</span>
							{:else if episodeGroup(episode) === 'ready' && !heard.finished}
								<span>{tr('podcasts.notStarted')}</span>
							{:else}
								<span>{stateLabel(episode)}</span>
							{/if}
						</p>
					</div>
					<dl class="facts">
						<div>
							<dt>{tr('podcasts.published')}</dt>
							<dd>{dateLabel(episode.published_at)}</dd>
						</div>
						<div>
							<dt>{tr('podcasts.duration')}</dt>
							<dd>{episode.duration_ms > 0 ? formatDurationMs(episode.duration_ms) : '—'}</dd>
						</div>
						<div>
							<dt>{tr('podcasts.status')}</dt>
							<dd>{stateLabel(episode)}</dd>
						</div>
						<div>
							<dt>{tr('podcasts.listened')}</dt>
							<dd>
								{episodeGroup(episode) === 'ready' && (heard.finished || episode.duration_ms > 0)
									? percent(share(episode))
									: '—'}
							</dd>
						</div>
					</dl>
				</section>
			{/if}
			{#if selectedShow}
				{@const failures = selectedShow.episodes.filter((item) => item.state === 'failed').length}
				<section class="sheet card">
					<div class="card-head">
						{@render cover(selectedShow)}
						<div class="who">
							<p class="eyebrow">{tr('podcasts.show')}</p>
							<h2 dir="auto">{selectedShow.title}</h2>
							<p class="by">{selectedShow.author || tr('podcasts.unknown_author')}</p>
						</div>
					</div>
					<p class="about" dir="auto">{selectedShow.description}</p>
					<div>
						{@render line(selectedShow)}
						<p class="bar-text">
							<span>{tr('podcasts.episodes')}</span>
							<span>
								{tr('podcasts.readyCount', {
									ready: selectedShow.ready_count,
									total: selectedShow.episode_count
								})}
							</span>
						</p>
					</div>
					<dl class="facts">
						<div>
							<dt>{tr('podcasts.updated')}</dt>
							<dd>{dateLabel(selectedShow.last_checked_at, true)}</dd>
						</div>
						<div>
							<dt>{tr('podcasts.newOnes')}</dt>
							<dd>{tr(selectedShow.auto_download ? 'podcasts.autoOn' : 'podcasts.autoOff')}</dd>
						</div>
						<div>
							<dt>{tr('podcasts.failures')}</dt>
							<dd class={[failures > 0 && 'danger']}>{failures}</dd>
						</div>
					</dl>
				</section>
			{/if}
		</div>

		<section class="sheet pane">
			<div class="pane-tools">
				<div class="tabs">
					{#each [['all', 'search.all'], ['ready', 'podcasts.tabLibrary'], ['new', 'podcasts.not_downloaded'], ['failed', 'podcasts.tabFailed']] as const as [value, label] (value)}
						<button type="button" aria-pressed={tab === value} onclick={() => (tab = value)}>
							{tr(label)}
							{#if value !== 'all'}<span data-group={value}>{total[value]}</span>{/if}
						</button>
					{/each}
				</div>
				<label class="filter">
					<Search size={14} aria-hidden="true" />
					<input
						type="search"
						bind:value={query}
						placeholder={tr('podcasts.filter')}
						aria-label={tr('podcasts.filter')}
					/>
				</label>
			</div>
			<div class="list">
				{#if visible.length === 0}
					<p class="none">{tr('shared.noMatches')}</p>
				{/if}
				{#each visible as { show, episodes } (show.id)}
					{@const open = needle !== '' || Boolean(opened[show.id])}
					{@const newest = show.episodes[0]}
					<article>
						<button
							type="button"
							class="show-row"
							aria-expanded={open}
							onclick={() => (opened[show.id] = !opened[show.id])}
						>
							{@render cover(show)}
							<span class="who">
								<strong dir="auto">{show.title}</strong>
								<small>{show.author || tr('podcasts.unknown_author')}</small>
							</span>
							{@render line(show)}
							<span class="count">
								{tr('downloads.ready_of', {
									ready: show.ready_count,
									total: show.episode_count
								})}
							</span>
							<span class="latest">
								{#if show.episodes.some(isPending)}
									<span class="live">{tr('podcasts.downloading')}</span>
								{:else if newest?.published_at}
									{tr('podcasts.latest', { date: dateLabel(newest.published_at, true) })}
								{/if}
							</span>
							<ChevronDown size={16} aria-hidden="true" />
						</button>
						{#if open}
							<div class="show-tools">
								<p dir="auto">{show.description}</p>
								{#if access.admin}
									<label class="switch">
										<input
											type="checkbox"
											role="switch"
											checked={show.auto_download}
											disabled={togglingAuto === show.id}
											onchange={(event) => void toggleAutoDownload(show.id, event)}
										/>
										{tr('podcasts.downloadNew')}
									</label>
									<button
										type="button"
										class="control"
										disabled={refreshing === show.id}
										onclick={() => void refresh(show.id)}
									>
										<RefreshCw
											size={14}
											class={refreshing === show.id ? 'animate-spin' : ''}
											aria-hidden="true"
										/>
										{tr('podcasts.refresh')}
									</button>
								{/if}
								{#if show.site_url}
									<button
										type="button"
										class="control"
										onclick={() => window.open(show.site_url, '_blank', 'noopener,noreferrer')}
									>
										<ExternalLink size={14} aria-hidden="true" />
										{tr('podcasts.website')}
									</button>
								{/if}
								{#if access.admin}
									<button
										type="button"
										class="icon-button remove"
										disabled={deleting === show.id}
										title={tr('podcasts.unsubscribe')}
										aria-label="{tr('podcasts.unsubscribe')}: {show.title}"
										onclick={() => void unsubscribe(show)}
									>
										<Trash2 size={15} aria-hidden="true" />
									</button>
								{/if}
							</div>
							{#if show.last_error}
								<p class="feed-error">
									{tr('podcasts.error_refresh', { error: show.last_error })}
								</p>
							{/if}
							{#if show.episodes.length === 0}
								<p class="none">{tr('podcasts.empty_feed')}</p>
							{/if}
							<ul>
								{#each episodes as episode (episode.id)}
									{@const entry = { episode, show }}
									{@const heard = heardOf(episode)}
									<li
										class="episode-row"
										data-selected={selected?.episode.id === episode.id ? '' : undefined}
										data-live={isSounding(episode) ? '' : undefined}
									>
										<span class="date">{dateLabel(episode.published_at, true)}</span>
										<button
											type="button"
											class="pick"
											aria-current={selected?.episode.id === episode.id ? 'true' : undefined}
											onclick={() => void select(entry)}
											ondblclick={() => play(entry)}
										>
											<strong dir="auto">{episode.title}</strong>
											{#if episode.duration_ms > 0}
												<small>{formatDurationMs(episode.duration_ms)}</small>
											{/if}
										</button>
										<span class="state">
											{#if heard.position > 0 && episodeGroup(episode) === 'ready'}
												<span class="bar" aria-hidden="true">
													<i style:width="{share(episode) * 100}%"></i>
												</span>
												<span>{minutesLeft(episode) || stateLabel(episode)}</span>
											{:else if episode.state === 'downloading'}
												<span class="live">{stateLabel(episode)} {percent(episode.progress)}</span>
											{:else}
												<span class={[episode.state === 'failed' && 'danger']}>
													{stateLabel(episode)}
												</span>
											{/if}
										</span>
										{#if canAct(episode)}
											<button
												type="button"
												class="icon-button"
												disabled={busyEpisode === episode.id}
												title={actionLabel(episode)}
												aria-label="{actionLabel(episode)}: {episode.title}"
												onclick={() => act(entry)}
											>
												{@render actionIcon(episode, 15)}
											</button>
										{:else}
											<span></span>
										{/if}
									</li>
								{/each}
							</ul>
						{/if}
					</article>
				{/each}
			</div>
		</section>
	{/if}
</div>

<style>
	.podcasts-view {
		--border: color-mix(in srgb, var(--native-outline) 57%, transparent);
		--sheet: light-dark(
			var(--surface),
			color-mix(in srgb, var(--native-rail) 78%, var(--native-body))
		);
	}
	.podcasts-view :global(button:focus-visible) {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.podcasts-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
		margin: 0 0 1.25rem;
	}
	.podcasts-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.tools {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.35rem 0.75rem;
		margin-inline-start: auto;
	}
	.message {
		max-width: 34rem;
		color: var(--muted);
		font-size: 0.74rem;
		overflow-wrap: anywhere;
	}
	.danger {
		color: var(--danger);
	}
	.live {
		color: var(--native-mint);
	}
	.control {
		display: inline-flex;
		flex: none;
		align-items: center;
		justify-content: center;
		gap: 0.37rem;
		min-height: 35px;
		padding: 0 0.75rem;
		border: 1px solid var(--border);
		border-radius: 0.58rem;
		color: var(--ink);
		font-size: 0.76rem;
		font-weight: 560;
	}
	.control.primary {
		border-color: transparent;
		background: var(--native-mint);
		color: var(--accent-ink);
	}
	.control:disabled,
	.icon-button:disabled {
		opacity: 0.55;
	}
	.icon-button {
		display: grid;
		place-items: center;
		flex: none;
		width: 32px;
		height: 32px;
		border-radius: 0.5rem;
		color: var(--native-mint);
	}
	.icon-button:hover {
		background: var(--border);
	}
	.icon-button.remove {
		color: var(--muted);
	}
	.icon-button.remove:hover {
		color: var(--danger);
	}
	.sheet {
		min-width: 0;
		border: 1px solid var(--border);
		border-radius: 1rem;
		background: var(--sheet);
	}
	.empty {
		display: grid;
		justify-items: center;
		gap: 0.5rem;
		padding: 4rem 1.5rem;
		color: var(--muted);
		font-size: 0.85rem;
		text-align: center;
	}
	.empty .title {
		color: var(--ink);
		font-family: var(--font-display);
		font-size: 1.25rem;
		font-weight: 600;
	}
	.now {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		gap: 1rem;
		margin-bottom: 1rem;
		scroll-margin-top: 5rem;
	}
	.now[data-alone] {
		grid-template-columns: minmax(0, 1fr);
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		padding: 1.1rem 1.25rem 1rem;
	}
	.card-head {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.75rem 1rem;
	}
	.cover {
		display: grid;
		place-items: center;
		flex: none;
		width: var(--cover-size, 36px);
		aspect-ratio: 1;
		overflow: hidden;
		border-radius: var(--cover-radius, 5px);
		background: color-mix(in srgb, var(--native-outline) 40%, var(--surface));
		color: var(--muted);
	}
	.cover > :global(svg) {
		width: 42%;
		height: 42%;
	}
	.cover img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.card-head .cover {
		--cover-size: 72px;
		--cover-radius: 9px;
	}
	.card-head .who {
		flex: 1 1 12rem;
		min-width: 0;
	}
	.eyebrow {
		color: var(--muted);
		font-size: 0.75rem;
	}
	.eyebrow.live {
		color: var(--native-mint);
	}
	h2 {
		color: var(--ink);
		font-family: var(--font-display);
		font-size: 1.2rem;
		font-weight: 620;
		line-height: 1.2;
		letter-spacing: -0.02em;
		overflow-wrap: anywhere;
	}
	.by {
		color: var(--muted);
		font-size: 0.82rem;
	}
	.about {
		display: -webkit-box;
		min-height: 2.9em;
		overflow: hidden;
		color: var(--muted);
		font-size: 0.82rem;
		line-height: 1.45;
		overflow-wrap: anywhere;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
	}
	.bar {
		display: block;
		height: 4px;
		overflow: hidden;
		border-radius: 2px;
		background: var(--native-outline);
	}
	.bar i {
		display: block;
		height: 100%;
		background: var(--native-mint);
	}
	.bar-text {
		display: flex;
		justify-content: space-between;
		gap: 0.75rem;
		margin-top: 0.4rem;
		color: var(--ink);
		font-size: 0.76rem;
		font-variant-numeric: tabular-nums;
		overflow-wrap: anywhere;
	}
	.bar-text > span + span {
		color: var(--muted);
	}
	.line {
		display: flex;
		gap: 3px;
		min-width: 0;
	}
	.line i {
		flex: 1 1 0;
		min-width: 0;
		height: 4px;
		background: var(--native-outline);
	}
	.line i[data-tone='ready'] {
		background: var(--native-mint);
	}
	.line i[data-tone='missing'] {
		background: var(--danger);
	}
	.line i[data-tone='running'] {
		background: color-mix(in srgb, var(--native-mint) 38%, var(--native-outline));
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem 2rem;
		margin-top: auto;
		padding-top: 0.875rem;
		border-top: 1px solid var(--border);
	}
	.facts > div {
		flex: 1 1 auto;
		min-width: 0;
	}
	.facts dt {
		color: var(--muted);
		font-size: 0.75rem;
	}
	.facts dd {
		color: var(--ink);
		font-size: 0.84rem;
		font-weight: 560;
		font-variant-numeric: tabular-nums;
	}
	.facts dd.danger {
		color: var(--danger);
	}
	.pane {
		display: flex;
		flex-direction: column;
		max-height: max(520px, calc(100dvh - 450px));
		overflow: hidden;
	}
	.pane-tools {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.6rem 0.75rem;
		padding: 0.62rem 1rem;
		border-bottom: 1px solid var(--border);
	}
	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: 2px;
	}
	.tabs button {
		min-height: 32px;
		padding: 0 0.75rem;
		border-radius: 999px;
		color: var(--muted);
		font-size: 0.81rem;
	}
	.tabs button:hover {
		color: var(--ink);
	}
	.tabs button[aria-pressed='true'] {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.tabs span {
		margin-inline-start: 0.15rem;
		font-variant-numeric: tabular-nums;
	}
	.tabs [aria-pressed='false'] > span[data-group='failed'] {
		color: var(--danger);
	}
	.filter {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		width: 290px;
		max-width: 100%;
		height: 36px;
		padding: 0 0.75rem;
		border: 1px solid var(--border);
		border-radius: 0.62rem;
		color: var(--muted);
	}
	.filter:focus-within {
		border-color: var(--native-mint);
	}
	.filter input {
		flex: 1;
		min-width: 0;
		background: none;
		color: var(--ink);
		font-size: 0.81rem;
		outline: 0;
		text-overflow: ellipsis;
	}
	.filter input::placeholder {
		color: var(--muted);
		opacity: 1;
	}
	.list {
		min-height: 0;
		overflow: auto;
		padding: 0.35rem 0.6rem 0.6rem;
	}
	.none {
		padding: 1.5rem 1rem;
		color: var(--muted);
		font-size: 0.82rem;
		text-align: center;
	}
	.show-row {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) minmax(0, 18rem) 4.5rem 8.5rem auto;
		align-items: center;
		gap: 0.9rem;
		width: 100%;
		padding: 0.55rem 0.5rem;
		border-radius: 0.6rem;
		color: var(--muted);
		font-size: 0.8rem;
		text-align: start;
	}
	.show-row:hover {
		background: color-mix(in srgb, var(--native-outline) 18%, transparent);
	}
	.show-row .who {
		display: grid;
		min-width: 0;
	}
	.show-row strong {
		overflow: hidden;
		color: var(--ink);
		font-size: 0.86rem;
		font-weight: 620;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.show-row[aria-expanded='true'] > :global(svg:last-child) {
		transform: rotate(180deg);
	}
	.count {
		font-variant-numeric: tabular-nums;
		text-align: end;
	}
	.show-tools {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		flex-wrap: wrap;
		gap: 0.5rem;
		padding: 0.35rem 0.5rem 0.6rem 3.4rem;
	}
	.show-tools p {
		flex: 1 1 18rem;
		min-width: 0;
		color: var(--muted);
		font-size: 0.78rem;
		overflow-wrap: anywhere;
	}
	.switch {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		margin-inline-end: 0.35rem;
		color: var(--ink);
		font-size: 0.76rem;
		cursor: pointer;
	}
	.switch input {
		position: relative;
		width: 30px;
		height: 17px;
		appearance: none;
		border-radius: 999px;
		background: var(--native-outline);
		cursor: pointer;
	}
	.switch input::after {
		content: '';
		position: absolute;
		top: 2px;
		inset-inline-start: 2px;
		width: 13px;
		height: 13px;
		border-radius: 50%;
		background: var(--surface);
	}
	.switch input:checked {
		background: var(--native-mint);
	}
	.switch input:checked::after {
		inset-inline-start: 15px;
	}
	.switch input:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.feed-error {
		padding: 0 0.5rem 0.5rem 3.4rem;
		color: var(--danger);
		font-size: 0.76rem;
		overflow-wrap: anywhere;
	}
	.episode-row {
		position: relative;
		display: grid;
		grid-template-columns: 5.5rem minmax(0, 1fr) 13rem 32px;
		align-items: center;
		gap: 0.75rem;
		min-height: 40px;
		margin-inline-start: 2.9rem;
		padding: 0.2rem 0.5rem;
		border-top: 1px solid var(--border);
	}
	.episode-row:hover {
		background: color-mix(in srgb, var(--native-outline) 18%, transparent);
	}
	.episode-row[data-selected] {
		background: var(--native-mint-low);
	}
	.episode-row[data-selected] :is(.date, strong, small, .state, .state span, .icon-button) {
		color: var(--native-on-mint);
	}
	.date {
		color: var(--muted);
		font-size: 0.76rem;
		font-variant-numeric: tabular-nums;
	}
	/* The whole row picks the episode; a double click plays it. */
	.pick {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
		min-width: 0;
		text-align: start;
		user-select: none;
	}
	.pick::after {
		content: '';
		position: absolute;
		inset: 0;
	}
	.pick strong {
		min-width: 0;
		overflow: hidden;
		color: var(--ink);
		font-size: 0.82rem;
		font-weight: 520;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.pick small {
		color: var(--muted);
		font-size: 0.72rem;
		font-variant-numeric: tabular-nums;
	}
	.episode-row[data-live] strong {
		color: var(--native-mint);
	}
	.state {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 0.5rem;
		color: var(--muted);
		font-size: 0.76rem;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.state .bar {
		width: 4.5rem;
	}
	.state .danger {
		color: var(--danger);
	}
	.episode-row > .icon-button {
		position: relative;
	}
	@media (max-width: 1100px) {
		.now {
			grid-template-columns: minmax(0, 1fr);
		}
		.show-row {
			grid-template-columns: auto minmax(0, 1fr) auto auto;
			gap: 0.35rem 0.75rem;
		}
		.show-row .line {
			grid-row: 2;
			grid-column: 2 / -1;
		}
		.show-row .latest {
			display: none;
		}
	}
	@media (max-width: 640px) {
		.pane {
			max-height: none;
		}
		.card-head .control {
			width: 100%;
		}
		.filter {
			width: 100%;
		}
		.show-tools {
			justify-content: flex-start;
			padding-inline-start: 0.5rem;
		}
		.feed-error {
			padding-inline-start: 0.5rem;
		}
		.episode-row {
			grid-template-columns: minmax(0, 1fr) auto 32px;
			grid-template-areas: 'pick state act' 'date state act';
			gap: 0 0.6rem;
			margin-inline-start: 0;
		}
		.episode-row .pick {
			grid-area: pick;
		}
		.episode-row .date {
			grid-area: date;
		}
		.episode-row .state {
			grid-area: state;
		}
		.episode-row .state .bar {
			display: none;
		}
		.episode-row > :last-child {
			grid-area: act;
		}
	}
</style>
