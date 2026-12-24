<script lang="ts">
	import { tr, pluralMessage, locale, type MessageKey } from '#lib/i18n.svelte.js';
	import MusicRequests from '#lib/components/MusicRequests.svelte';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { resolve } from '$app/paths';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import {
		ChevronDown,
		CircleCheck,
		Inbox,
		Pause,
		Play,
		Plus,
		RotateCcw,
		RefreshCw,
		Search,
		Trash2,
		X
	} from '@lucide/svelte';
	import DownloadCover from '#lib/components/DownloadCover.svelte';
	import DownloadDecision from '#lib/components/DownloadDecision.svelte';
	import DownloadLine from '#lib/components/DownloadLine.svelte';
	import NewRequestDialog from '#lib/components/NewRequestDialog.svelte';
	import {
		acquisitionEventsUrl,
		cancelWanted,
		clearWantedHistory,
		deleteWanted,
		getWantedDetail,
		listWanted,
		retryWanted,
		setQueuePaused,
		type Wanted,
		type WantedDetail
	} from '#lib/api/client.js';
	import {
		isWantedTerminal,
		wantedStateClass,
		transferPercent,
		wantedGroup,
		wantedGroups,
		wantedStateLabel,
		type WantedGroup
	} from '#lib/acquisition-ui.js';
	import {
		currentDownload,
		downloadFilled,
		downloadStep,
		groupDownloads,
		matchScore,
		stepDurations,
		unfinishedAlbum,
		type DownloadAlbum
	} from '#lib/download-albums.js';
	import { formatDurationMs } from '#lib/format.js';
	import {
		formatAudio,
		formatSize,
		formatSpeed,
		formatTimeLeft,
		sparkline
	} from '#lib/transfer-format.js';

	/** Brand names, which are not translated; anything else is a plain link. */
	const sourceNames: Record<string, string> = {
		ytmusic: 'YouTube Music',
		youtube: 'YouTube',
		soundcloud: 'SoundCloud',
		bandcamp: 'Bandcamp',
		'archive-org': 'Internet Archive'
	};
	const sourceLabel = (source: string) => sourceNames[source] ?? 'URL';

	/** The newest of each list that the server sends. */
	const listLimit = 200;
	const groupLabels: Record<WantedGroup, MessageKey> = {
		active: 'downloads.view.active',
		ready: 'downloads.view.ready',
		failed: 'downloads.view.failed',
		cancelled: 'downloads.view.cancelled'
	};
	const emptyLabels: Record<'all' | WantedGroup, MessageKey> = {
		all: 'downloads.no_active_downloads',
		active: 'downloads.no_active_downloads',
		ready: 'downloads.empty.ready',
		failed: 'downloads.empty.failed',
		cancelled: 'downloads.empty.cancelled'
	};

	const stepLabels: MessageKey[] = [
		'downloads.step.search',
		'downloads.step.transfer',
		'downloads.step.tag',
		'downloads.step.save'
	];

	let wanted = $state.raw<Wanted[]>([]);
	let view = $state<'all' | WantedGroup>('all');
	let query = $state('');
	/** The albums opened or closed by hand, and the one that was under way at the start. */
	let opened = $state<Record<string, boolean>>({});
	let currentDetail = $state.raw<WantedDetail>();
	let queueLoaded = $state(false);
	let paused = $state(false);
	/** The last speeds of the song under way, for its small chart. */
	let speeds = $state.raw<{ id: string; values: number[] }>({ id: '', values: [] });

	let loading = $state(true);
	let error = $state<string | null>(null);
	let liveUnavailable = $state(false);
	let expanded = $state<string | null>(null);
	let details = $state<Record<string, WantedDetail>>({});
	let detailLoading = $state<string | null>(null);
	let busy = $state<string | null>(null);
	let eventSource: EventSource | undefined;
	let reconnectTimer: ReturnType<typeof setTimeout> | undefined;
	let newRequestOpen = $state(false);

	$effect(() => {
		if (!access.admin) return;
		void load();
		connect();
		return disconnect;
	});

	function disconnect() {
		clearTimeout(reconnectTimer);
		eventSource?.close();
	}

	function reconnect() {
		connect();
		void load();
	}

	function connect() {
		disconnect();
		eventSource = new EventSource(acquisitionEventsUrl);
		eventSource.onopen = () => {
			// Changes made while the connection was down were not announced.
			if (liveUnavailable) void load(true);
			liveUnavailable = false;
		};
		eventSource.onerror = () => {
			liveUnavailable = true;
			// The browser tries again by itself unless it was answered with an error,
			// as a proxy does while the server restarts.
			if (eventSource?.readyState === EventSource.CLOSED) {
				clearTimeout(reconnectTimer);
				reconnectTimer = setTimeout(connect, 5000);
			}
		};
		eventSource.addEventListener('wanted', (event) => {
			if (!(event instanceof MessageEvent)) return;
			try {
				const payload: unknown = event.data;
				if (typeof payload !== 'string') return;
				const update = JSON.parse(payload) as { wanted?: Wanted };
				if (update.wanted) apply(update.wanted);
			} catch {
				// Ignore malformed SSE frames; the next snapshot or reload wins.
			}
		});
		eventSource.addEventListener('queue', (event) => {
			try {
				paused = (JSON.parse(String(event.data)) as { paused?: boolean }).paused === true;
			} catch {
				// Ignore malformed SSE frames; the next reload wins.
			}
		});
	}

	async function load(quiet = false) {
		if (!quiet) loading = true;
		error = null;
		try {
			const queue = await listWanted({ limit: listLimit, eachStatus: true });
			wanted = queue.wanted;
			paused = queue.paused === true;
			if (!queueLoaded && currentAlbum) opened = { [currentAlbum.key]: true };
			queueLoaded = true;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_load_the_queue');
		} finally {
			loading = false;
		}
	}

	function switchView(next: 'all' | WantedGroup) {
		view = next;
		expanded = null;
	}

	async function togglePause() {
		busy = 'queue';
		error = null;
		try {
			paused = (await setQueuePaused(!paused)).paused;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_change_the_queue');
		} finally {
			busy = null;
		}
	}

	function apply(item: Wanted) {
		if (item.speed) {
			const values = speeds.id === item.id ? speeds.values : [];
			speeds = { id: item.id, values: [...values, item.speed].slice(-40) };
		}
		const index = wanted.findIndex((entry) => entry.id === item.id);
		if (index >= 0) {
			wanted = wanted.map((entry) => (entry.id === item.id ? item : entry));
		} else {
			wanted = [item, ...wanted];
		}
		const existing = details[item.id];
		if (existing) {
			details = { ...details, [item.id]: { ...existing, ...item } };
		}
	}

	async function toggleDetail(id: string) {
		if (expanded === id) {
			expanded = null;
			return;
		}
		expanded = id;
		detailLoading = id;
		try {
			const detail = await getWantedDetail(id);
			details = { ...details, [id]: detail };
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_load_the_decision');
		} finally {
			if (detailLoading === id) detailLoading = null;
		}
	}

	async function cancelItem(id: string) {
		busy = id;
		error = null;
		try {
			apply(await cancelWanted(id));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_cancel_the_request');
		} finally {
			busy = null;
		}
	}

	async function retryItem(id: string) {
		busy = id;
		error = null;
		try {
			apply(await retryWanted(id));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_retry_the_request');
		} finally {
			busy = null;
		}
	}

	async function deleteItem(id: string) {
		if (
			!(await askConfirm({
				title: tr('downloads.remove_entry'),
				message: tr('downloads.remove_this_entry_from_download_history'),
				confirmLabel: tr('downloads.remove'),
				danger: true
			}))
		)
			return;
		busy = id;
		error = null;
		try {
			await deleteWanted(id);
			wanted = wanted.filter((entry) => entry.id !== id);
			if (expanded === id) expanded = null;
			const nextDetails = { ...details };
			delete nextDetails[id];
			details = nextDetails;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_remove_the_entry');
		} finally {
			busy = null;
		}
	}

	async function deleteAlbum(album: DownloadAlbum) {
		const shown = new Set(album.items.map(({ id }) => id));
		if (
			!(await askConfirm({
				title: tr('downloads.remove_album'),
				message: tr('downloads.remove_these_songs_from_download_history', {
					title: album.title || tr('downloads.loose')
				}),
				confirmLabel: tr('downloads.remove'),
				danger: true
			}))
		)
			return;
		busy = album.key;
		error = null;
		try {
			// Some may have ended, or started again, while the question was open.
			for (const { id } of wanted.filter((item) => shown.has(item.id) && isWantedTerminal(item))) {
				await deleteWanted(id);
				wanted = wanted.filter((entry) => entry.id !== id);
				if (expanded === id) expanded = null;
			}
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_remove_the_entry');
		} finally {
			busy = null;
		}
	}

	async function clearList(state: Exclude<WantedGroup, 'active'>) {
		if (
			!(await askConfirm({
				title: tr(groupLabels[state]),
				message: tr('downloads.clear_list'),
				confirmLabel: tr('downloads.clear'),
				danger: true
			}))
		)
			return;
		busy = 'clear';
		error = null;
		try {
			await clearWantedHistory(state);
			// There may be more of them than the page shows, and some may have moved on.
			await load(true);
			expanded = null;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_clear_the_history');
		} finally {
			busy = null;
		}
	}

	const retryTime = (at: number) =>
		new Date(at * 1000).toLocaleTimeString(locale.language, { hour: '2-digit', minute: '2-digit' });

	let albums = $derived(groupDownloads(wanted));
	let current = $derived(currentDownload(wanted));
	let currentAlbum = $derived(
		current && albums.find(({ items }) => items.some(({ id }) => id === current.id))
	);
	let currentStep = $derived(current ? downloadStep(current) : -1);
	// What the server found out about the song changes with its state, not with its progress.
	let currentKey = $derived(current ? `${current.id} ${current.state}` : '');
	let detail = $derived(currentDetail?.id === current?.id ? currentDetail : undefined);
	let durations = $derived(stepDurations(detail?.events ?? []));
	let score = $derived(matchScore(detail?.candidates ?? []));

	$effect(() => {
		const [id] = currentKey.split(' ');
		if (!id) return;
		const controller = new AbortController();
		getWantedDetail(id, controller.signal)
			.then((next) => (currentDetail = next))
			.catch(() => {
				// The card does without these figures.
			});
		return () => controller.abort();
	});

	let counts = $derived(
		wantedGroups.map((id) => ({
			id,
			count: wanted.filter((item) => wantedGroup(item) === id).length
		}))
	);
	let shown = $derived.by(() => {
		const text = query.trim().toLocaleLowerCase();
		const has = (value: string | undefined) => (value ?? '').toLocaleLowerCase().includes(text);
		// Under way means the songs, not the rest of their album.
		const listed =
			view === 'active'
				? albums.map(unfinishedAlbum).filter((album) => album !== undefined)
				: albums;
		return listed.filter(
			({ title, artist, items }) =>
				(view === 'all' || items.some((item) => wantedGroup(item) === view)) &&
				(!text ||
					has(title) ||
					has(artist) ||
					items.some((item) => has(item.title) || has(item.artist)))
		);
	});
	let sections = $derived(
		[
			{ label: 'downloads.view.active' as const, albums: shown.filter(({ active }) => active > 0) },
			{ label: 'downloads.view.ready' as const, albums: shown.filter(({ active }) => active === 0) }
		].filter(({ albums }) => albums.length > 0)
	);
	let clearable = $derived.by(() => {
		if (view === 'active') return undefined;
		const state = view === 'all' ? 'ready' : view;
		return counts.some(({ id, count }) => id === state && count > 0) ? state : undefined;
	});

	const number = (value: number) => new Intl.NumberFormat(locale.language).format(value);
	const percentLabel = (value: number) =>
		new Intl.NumberFormat(locale.language, { style: 'percent' }).format(value / 100);
	const seconds = (ms: number) =>
		new Intl.NumberFormat(locale.language, {
			style: 'unit',
			unit: 'second',
			maximumFractionDigits: ms < 10_000 ? 1 : 0
		}).format(ms / 1000);
	const songs = (count: number) => pluralMessage(count, 'shared.songOne', 'shared.songMany');
	const readyOf = ({ ready, items }: DownloadAlbum) =>
		tr('downloads.ready_of', { ready: number(ready), total: number(items.length) });
	const sizeLabel = (bytes: number | undefined) =>
		bytes ? formatSize(bytes, locale.language) : '—';
	function receivedLabel({ downloaded_bytes, total_bytes }: Wanted): string {
		if (!total_bytes) return '—';
		return tr('downloads.ready_of', {
			ready: sizeLabel(downloaded_bytes),
			total: sizeLabel(total_bytes)
		});
	}

	function sectionLabel(list: DownloadAlbum[]): string {
		const named = list.filter(({ title }) => title).length;
		const total = list.reduce((sum, { items }) => sum + items.length, 0);
		return [
			named > 0 && pluralMessage(named, 'library.albumCountOne', 'library.albumCountMany'),
			songs(total)
		]
			.filter(Boolean)
			.join(' · ');
	}

	function stateLabel(item: Wanted): string {
		if (!isWantedTerminal(item) && item.import_pending) return tr('downloads.saving_to_library');
		if (item.state === 'ready') return tr('downloads.in_library');
		const percent = item.state === 'downloading' ? transferPercent(item.progress) : undefined;
		const label = wantedStateLabel(item.state);
		return percent === undefined ? label : `${label} ${percentLabel(percent)}`;
	}

	function stepNote(index: number, item: Wanted): string {
		if (index > currentStep) return tr('downloads.state.queued');
		if (index < currentStep) {
			const took = durations[index];
			return took === undefined ? tr('action.done') : seconds(took);
		}
		const percent = index === 1 ? transferPercent(item.progress) : undefined;
		return percent === undefined ? wantedStateLabel(item.state) : percentLabel(percent);
	}

	function countLabel(count: number): string {
		const text = number(Math.min(count, listLimit));
		return count < listLimit ? text : `${text}+`;
	}
</script>

<svelte:head><title>{tr('downloads.downloads_audiofonyx')}</title></svelte:head>

{#if access.admin}
	<div class="downloads-view mx-auto max-w-[1480px]">
		<header class="downloads-heading">
			<h1>{tr('downloads.downloads')}</h1>
			<div class="downloads-header-tools">
				{#if error}
					<p class="downloads-heading-error" role="alert">{error}</p>
				{/if}
				{#if liveUnavailable && queueLoaded}
					<span class="downloads-connection" role="status">{tr('downloads.disconnected')}</span>
					<button type="button" class="downloads-control" onclick={reconnect} disabled={loading}>
						<RefreshCw size={14} aria-hidden="true" />
						{tr('downloads.reconnect')}
					</button>
				{/if}
				{#if queueLoaded && (paused || current)}
					<button
						type="button"
						class="downloads-control"
						onclick={() => void togglePause()}
						disabled={busy === 'queue'}
					>
						{#if paused}<Play size={14} aria-hidden="true" />{:else}<Pause
								size={14}
								aria-hidden="true"
							/>{/if}
						{tr(paused ? 'downloads.resume' : 'downloads.pause')}
					</button>
				{/if}
				<button
					type="button"
					onclick={() => (newRequestOpen = true)}
					class="downloads-control downloads-primary"
				>
					<Plus size={15} aria-hidden="true" />
					{tr('downloads.new_download')}
				</button>
			</div>
		</header>

		{#if newRequestOpen}
			<NewRequestDialog
				compact
				onClose={() => (newRequestOpen = false)}
				onCreated={() => {
					newRequestOpen = false;
					switchView('all');
					void load();
				}}
			/>
		{/if}

		{#if loading && !queueLoaded}
			<p class="downloads-inline-status" role="status">{tr('downloads.loading_downloads')}</p>
		{:else if !queueLoaded}
			<div class="downloads-empty">
				<button type="button" class="downloads-control" onclick={() => void load()}>
					{tr('downloads.retry')}
				</button>
			</div>
		{:else if wanted.length === 0}
			<section class="downloads-empty" aria-label={tr('downloads.downloads')}>
				<Inbox size={20} aria-hidden="true" />
				<h2>{tr(emptyLabels.all)}</h2>
			</section>
		{:else}
			<div class="downloads-body">
				{#if current}
					<div class="now" data-alone={currentAlbum?.title ? undefined : ''}>
						{@render songCard(current)}
						{#if currentAlbum?.title}{@render albumCard(currentAlbum)}{/if}
					</div>
				{/if}
				{@render list()}
			</div>
		{/if}
	</div>
{:else}
	<MusicRequests />
{/if}

{#snippet songCard(item: Wanted)}
	<section class="sheet card" aria-labelledby="downloads-current">
		<div class="card-head">
			<DownloadCover
				items={currentAlbum?.title ? [item, ...currentAlbum.items] : [item]}
				size={200}
			/>
			<div class="card-text">
				<p class="eyebrow">
					{tr(
						currentStep >= 0
							? 'downloads.now'
							: paused
								? 'downloads.queue_paused'
								: 'downloads.next'
					)}
				</p>
				<h2 id="downloads-current" dir="auto" title={item.title}>
					{item.title || item.source_url}
				</h2>
				<p class="by">
					<bdi>{item.artist}</bdi>{item.artist && item.duration_ms > 0
						? ' · '
						: ''}{item.duration_ms > 0 ? formatDurationMs(item.duration_ms) : ''}
				</p>
			</div>
			{#if item.speed}
				{@const line = sparkline(speeds.id === item.id ? speeds.values : [])}
				<div class="speed">
					<span>
						<small>{tr('downloads.speed')}</small>
						<b>{formatSpeed(item.speed, locale.language)}</b>
					</span>
					{#if line}
						<svg viewBox="0 0 100 40" preserveAspectRatio="none" aria-hidden="true">
							<path class="area" d="{line} L100,40 L0,40 Z" />
							<path class="line" d={line} />
						</svg>
					{/if}
				</div>
			{/if}
			{#if !item.import_pending}
				<button
					type="button"
					class="icon-button"
					disabled={busy === item.id}
					onclick={() => void cancelItem(item.id)}
					aria-label={`${tr('downloads.cancel')}: ${item.title}`}
					title={tr('downloads.cancel')}
				>
					<X size={16} aria-hidden="true" />
				</button>
			{/if}
		</div>
		<ol class="steps">
			{#each stepLabels as label, index (label)}
				{@const running = index === currentStep}
				{@const percent = running && index === 1 ? transferPercent(item.progress) : undefined}
				<li
					data-step={index < currentStep ? 'done' : running ? 'running' : 'waiting'}
					aria-current={running ? 'step' : undefined}
				>
					<span
						class="step-line"
						role={percent === undefined ? undefined : 'progressbar'}
						aria-label={percent === undefined
							? undefined
							: tr('downloads.progress', { title: item.title })}
						aria-valuenow={percent}
						aria-valuemin={percent === undefined ? undefined : 0}
						aria-valuemax={percent === undefined ? undefined : 100}
					>
						{#if index <= currentStep}
							<i
								style:width="{index < currentStep ? 100 : index === 1 ? downloadFilled(item) : 50}%"
							></i>
						{/if}
					</span>
					<b>{tr(label)}</b>
					<small>{stepNote(index, item)}</small>
				</li>
			{/each}
		</ol>
		<dl class="facts">
			<div>
				<dt>{tr('downloads.time_left')}</dt>
				<dd>{formatTimeLeft(item, locale.language) ?? '—'}</dd>
			</div>
			<div>
				<dt>{tr('downloads.received')}</dt>
				<dd>{receivedLabel(item)}</dd>
			</div>
			<div>
				<dt>{tr('downloads.source')}</dt>
				<dd>{item.source ? sourceLabel(item.source) : '—'}</dd>
			</div>
			<div>
				<dt>{tr('downloads.format')}</dt>
				<dd>{formatAudio(item)}</dd>
			</div>
			<div>
				<dt>{tr('downloads.match')}</dt>
				<dd>{score === undefined ? '—' : percentLabel(Math.round(score))}</dd>
			</div>
			{#if item.attempts > 0}
				<div>
					<dt>
						{pluralMessage(item.attempts, 'downloads.attempt.one', 'downloads.attempt.other')}
					</dt>
					<dd>
						{item.next_attempt_at && item.state === 'queued'
							? tr('downloads.retry_time', { time: retryTime(item.next_attempt_at) })
							: wantedStateLabel(item.state)}
					</dd>
				</div>
			{/if}
		</dl>
	</section>
{/snippet}

{#snippet albumCard(album: DownloadAlbum)}
	<section class="sheet card" aria-labelledby="downloads-current-album">
		<div class="card-head">
			<DownloadCover items={album.items} size={200} />
			<div class="card-text">
				<p class="eyebrow muted">{tr('downloads.album')}</p>
				<h2 id="downloads-current-album" dir="auto" title={album.title}>{album.title}</h2>
				<p class="by">
					<bdi>{album.artist}</bdi>{album.year ? ` · ${album.year}` : ''}
				</p>
			</div>
		</div>
		<div class="album-line">
			<DownloadLine items={album.items} />
			<p>
				<span>{tr('search.tracks')}</span>
				<span>{readyOf(album)}</span>
			</p>
		</div>
		<dl class="facts">
			<div>
				<dt>{tr('library.duration')}</dt>
				<dd>{formatDurationMs(album.durationMs)}</dd>
			</div>
			<div>
				<dt>{tr('downloads.received')}</dt>
				<dd>{sizeLabel(album.sizeBytes)}</dd>
			</div>
			<div>
				<dt>{tr('downloads.missing')}</dt>
				<dd class={{ danger: album.missing > 0 }}>{number(album.missing)}</dd>
			</div>
		</dl>
	</section>
{/snippet}

{#snippet list()}
	<section class="sheet pane" aria-label={tr('downloads.organize_downloads')}>
		<div class="pane-tools">
			<div class="tabs" role="group" aria-label={tr('downloads.download_views')}>
				<button type="button" aria-pressed={view === 'all'} onclick={() => switchView('all')}>
					{tr('search.all')}
				</button>
				{#each counts as { id, count } (id)}
					{#if id !== 'cancelled' || count > 0 || view === id}
						<button type="button" aria-pressed={view === id} onclick={() => switchView(id)}>
							{tr(groupLabels[id])}
							{#if count > 0}<span data-group={id}>{countLabel(count)}</span>{/if}
						</button>
					{/if}
				{/each}
			</div>
			<label class="filter">
				<Search size={14} aria-hidden="true" />
				<input
					type="search"
					bind:value={query}
					placeholder={tr('downloads.filter')}
					aria-label={tr('downloads.filter')}
				/>
			</label>
		</div>
		<div class="scroll">
			{#each sections as section (section.label)}
				<h2 class="section-title">
					{tr(section.label)} <span>{sectionLabel(section.albums)}</span>
				</h2>
				{#each section.albums as album (album.key)}{@render albumRow(album)}{/each}
			{:else}
				<p class="nothing" role="status">
					{tr(query.trim() ? 'shared.noMatches' : emptyLabels[view])}
				</p>
			{/each}
		</div>
		{#if clearable}
			{@const state = clearable}
			<div class="pane-foot">
				<button
					type="button"
					class="clear"
					onclick={() => void clearList(state)}
					disabled={busy === 'clear'}
				>
					{tr(view === 'all' ? 'downloads.clear_finished' : 'downloads.clear')}
				</button>
			</div>
		{/if}
	</section>
{/snippet}

{#snippet albumRow(album: DownloadAlbum)}
	{@const open = opened[album.key] ?? false}
	{@const whole = albums.find(({ key }) => key === album.key) ?? album}
	{@const underWay = album.key === currentAlbum?.key ? current : undefined}
	<div class="album-row">
		<button
			type="button"
			class="album"
			aria-expanded={open}
			onclick={() => (opened = { ...opened, [album.key]: !open })}
		>
			<DownloadCover items={album.title ? whole.items : []} size={100} />
			<span class="names">
				<b dir="auto">{album.title || tr('downloads.loose')}</b>
				{#if album.artist}<small dir="auto">{album.artist}</small>{/if}
			</span>
			<span class="album-row-line"><DownloadLine items={album.items} /></span>
			<span class="figure count">
				{view === 'active' ? songs(album.items.length) : readyOf(album)}
			</span>
			<span class="figure length">{formatDurationMs(album.durationMs)}</span>
			<span class="state">
				{#if underWay}
					<span class="text-accent">{wantedStateLabel(underWay.state)}</span>
				{:else if album.active > 0}
					<span class="text-muted">{tr('downloads.state.queued')}</span>
				{:else if album.missing === 0}
					<CircleCheck size={13} aria-hidden="true" />{tr('downloads.in_library')}
				{/if}
				{#if album.missing > 0}
					<span class={['text-danger', album.active > 0 && 'sr-only']}>
						{tr('downloads.missing_count', { count: number(album.missing) })}
					</span>
				{/if}
			</span>
			<ChevronDown size={15} aria-hidden="true" />
		</button>
		{#if album.items.some(isWantedTerminal)}
			<button
				type="button"
				class="icon-button album-remove"
				disabled={busy === album.key}
				onclick={() => void deleteAlbum(album)}
				aria-label={tr('downloads.remove_title', { title: album.title || tr('downloads.loose') })}
				title={tr('downloads.remove_album')}
			>
				<Trash2 size={14} aria-hidden="true" />
			</button>
		{/if}
	</div>
	{#if open}
		<ol class="songs">
			{#each album.items as item, index (item.id)}{@render songRow(item, index + 1)}{/each}
		</ol>
	{/if}
{/snippet}

{#snippet songRow(item: Wanted, place: number)}
	{@const terminal = isWantedTerminal(item)}
	{@const open = expanded === item.id}
	<li class="song" data-current={item.id === current?.id ? '' : undefined}>
		<div class="song-row">
			<span class="place">{number(place)}</span>
			<button
				type="button"
				class="song-name"
				aria-expanded={open}
				title={tr('downloads.details')}
				onclick={() => void toggleDetail(item.id)}
			>
				<b dir="auto">{item.title || item.source_url}</b>
				{#if item.duration_ms > 0}<span>{formatDurationMs(item.duration_ms)}</span>{/if}
			</button>
			<span class="figure from">{item.source ? sourceLabel(item.source) : '—'}</span>
			<span class="figure format">{formatAudio(item)}</span>
			<span class="figure size">{sizeLabel(item.size_bytes)}</span>
			<span class={['state', wantedStateClass(item.state)]}>
				{#if item.state === 'ready'}<CircleCheck size={13} aria-hidden="true" />{/if}
				{stateLabel(item)}
			</span>
			<span class="song-actions">
				{#if !terminal && !item.import_pending}
					<button
						type="button"
						class="icon-button"
						disabled={busy === item.id}
						onclick={() => void cancelItem(item.id)}
						aria-label={`${tr('downloads.cancel')}: ${item.title}`}
						title={tr('downloads.cancel')}
					>
						<X size={14} aria-hidden="true" />
					</button>
				{/if}
				{#if item.state === 'failed' || item.state === 'cancelled'}
					<button
						type="button"
						class="icon-button"
						disabled={busy === item.id}
						onclick={() => void retryItem(item.id)}
						aria-label={`${tr('downloads.retry')}: ${item.title}`}
						title={tr('downloads.retry')}
					>
						<RotateCcw size={14} aria-hidden="true" />
					</button>
				{/if}
				{#if terminal}
					<button
						type="button"
						class="icon-button"
						disabled={busy === item.id}
						onclick={() => void deleteItem(item.id)}
						aria-label={tr('downloads.remove_title', { title: item.title })}
						title={tr('downloads.remove')}
					>
						<Trash2 size={14} aria-hidden="true" />
					</button>
				{/if}
			</span>
		</div>
		{#if item.error}<p class="song-note text-danger">{item.error}</p>{/if}
		{#if item.state === 'queued' && item.next_attempt_at}
			<p class="song-note">
				{tr('downloads.retry_time', { time: retryTime(item.next_attempt_at) })}
			</p>
		{/if}
		{#if open}
			<div class="song-detail">
				{#if item.attempts > 0}
					<p class="song-fact">
						{pluralMessage(item.attempts, 'downloads.attempt.one', 'downloads.attempt.other')}
					</p>
				{/if}
				{#if item.state === 'ready' && item.track_id}
					<p class="song-fact">
						<a href={resolve(`/library?q=${encodeURIComponent(item.title)}`)}>
							{tr('downloads.find_in_library')}
						</a>
					</p>
				{/if}
				<DownloadDecision detail={details[item.id]} loading={detailLoading === item.id} />
			</div>
		{/if}
	</li>
{/snippet}

<style>
	.downloads-view {
		--downloads-border: color-mix(in srgb, var(--native-outline) 57%, transparent);
		--sheet: light-dark(
			var(--surface),
			color-mix(in srgb, var(--native-rail) 78%, var(--native-body))
		);
	}
	.downloads-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
		margin: 0 0 1.25rem;
	}
	.downloads-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.downloads-header-tools {
		display: flex;
		align-items: center;
		gap: 0.35rem;
		flex-wrap: wrap;
	}
	.downloads-header-tools {
		justify-content: flex-end;
		min-width: 0;
		max-width: 100%;
	}
	.downloads-heading-error {
		max-width: 34rem;
		color: var(--danger);
		font-size: 0.74rem;
		overflow-wrap: anywhere;
	}
	.downloads-connection {
		display: inline-flex;
		align-items: center;
		gap: 0.31rem;
		color: var(--muted);
		font-size: 0.68rem;
		white-space: nowrap;
		margin-inline-end: 0.16rem;
	}
	.downloads-control {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.37rem;
		min-height: 35px;
		padding: 0 0.58rem;
		border: 1px solid var(--downloads-border);
		border-radius: 0.58rem;
		background: var(--native-body);
		color: var(--native-copy);
		font-size: 0.74rem;
		font-weight: 625;
		white-space: nowrap;
		transition: background 0.16s;
	}
	.downloads-control :global(svg) {
		flex-shrink: 0;
	}
	.downloads-control:hover {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.downloads-control:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.downloads-control:disabled {
		opacity: 0.55;
	}
	.downloads-control.downloads-primary {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--accent-ink);
	}
	.downloads-control.downloads-primary:hover {
		background: var(--accent-strong);
	}
	.downloads-empty {
		display: grid;
		align-content: center;
		justify-items: start;
		gap: 0.34rem;
		min-height: 114px;
		margin-top: 0.64rem;
		padding: 0.68rem 0.82rem;
		border: 1px solid var(--downloads-border);
		border-radius: 0.7rem;
		background: var(--sheet);
		text-align: start;
	}
	.downloads-empty > :global(svg) {
		color: var(--native-mint);
	}
	.downloads-empty h2 {
		color: var(--ink);
		font-size: 0.92rem;
		font-weight: 650;
	}
	.downloads-inline-status {
		color: var(--muted);
		font-size: 0.74rem;
	}
	.downloads-body {
		container-type: inline-size;
	}
	.sheet {
		min-width: 0;
		border: 1px solid var(--downloads-border);
		border-radius: 1rem;
		background: var(--sheet);
	}
	.now {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		gap: 1rem;
		margin-bottom: 1rem;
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
		--cover-size: 72px;
		--cover-radius: 9px;
		display: flex;
		align-items: center;
		gap: 1rem;
	}
	.card-text {
		flex: 1;
		min-width: 0;
	}
	.eyebrow {
		color: var(--native-mint);
		font-size: 0.75rem;
		font-weight: 550;
		white-space: nowrap;
	}
	.eyebrow.muted {
		color: var(--muted);
	}
	.card h2 {
		overflow: hidden;
		text-align: match-parent;
		color: var(--ink);
		font-size: 1.19rem;
		font-weight: 640;
		line-height: 1.3;
		letter-spacing: -0.02em;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.by {
		min-height: 1.2em;
		text-align: match-parent;
		overflow: hidden;
		color: var(--muted);
		font-size: 0.81rem;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.speed {
		display: flex;
		align-items: center;
		flex: 0 0 min(300px, 36%);
		gap: 1rem;
	}
	.speed small {
		display: block;
		color: var(--muted);
		font-size: 0.75rem;
	}
	.speed b {
		color: var(--ink);
		font-size: 1rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.speed svg {
		flex: 1;
		min-width: 0;
		height: 38px;
	}
	.speed .line {
		fill: none;
		stroke: var(--native-mint);
		stroke-width: 2;
		vector-effect: non-scaling-stroke;
	}
	.speed .area {
		fill: color-mix(in srgb, var(--native-mint) 12%, transparent);
	}
	.icon-button {
		display: grid;
		place-items: center;
		flex: none;
		width: 32px;
		height: 32px;
		border-radius: 0.5rem;
		color: var(--muted);
	}
	.icon-button:hover {
		background: color-mix(in srgb, var(--native-outline) 24%, transparent);
		color: var(--ink);
	}
	.icon-button:disabled {
		opacity: 0.55;
	}
	.card .icon-button {
		align-self: flex-start;
		margin: -0.35rem -0.5rem 0 0;
		margin-inline: 0 -0.5rem;
	}
	.steps {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 6px;
	}
	.steps li {
		color: var(--muted);
	}
	.step-line {
		display: block;
		height: 3px;
		margin-bottom: 7px;
		background: var(--native-outline);
	}
	.step-line i {
		display: block;
		height: 100%;
		background: var(--native-mint);
	}
	.steps b,
	.steps small {
		display: block;
		overflow-wrap: anywhere;
	}
	.steps b {
		font-size: 0.78rem;
		font-weight: 560;
	}
	.steps small {
		font-size: 0.75rem;
		font-variant-numeric: tabular-nums;
	}
	.steps li:not([data-step='waiting']) b {
		color: var(--ink);
	}
	.steps li[data-step='running'] small {
		color: var(--native-mint);
	}
	.album-line p {
		display: flex;
		justify-content: space-between;
		gap: 0.75rem;
		padding-top: 7px;
		color: var(--muted);
		font-size: 0.78rem;
		font-variant-numeric: tabular-nums;
	}
	.album-line {
		--line-gap: 4px;
		--line-height: 3px;
	}
	.album-line p > :first-child {
		color: var(--ink);
		font-weight: 560;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem 2rem;
		margin-top: auto;
		padding-top: 0.875rem;
		border-top: 1px solid var(--downloads-border);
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
		border-bottom: 1px solid var(--downloads-border);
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
		border: 1px solid var(--downloads-border);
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
	.scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 0 0.75rem 0.75rem;
		scrollbar-width: thin;
		scrollbar-color: var(--native-outline) transparent;
	}
	.section-title {
		padding: 1rem 0.62rem 0.38rem;
		color: var(--ink);
		font-size: 0.78rem;
		font-weight: 550;
	}
	.section-title span {
		margin-inline-start: 0.4rem;
		color: var(--muted);
		font-weight: 450;
	}
	.nothing {
		padding: 1.5rem 0.62rem;
		color: var(--muted);
		font-size: 0.81rem;
	}
	.album-row {
		position: relative;
	}
	.album-remove {
		position: absolute;
		inset-block-start: calc(50% - 16px);
		inset-inline-end: 0;
	}
	.album {
		display: grid;
		grid-template-columns: 36px minmax(0, 1.6fr) minmax(60px, 1fr) 92px 60px 148px 54px;
		align-items: center;
		gap: 1rem;
		width: 100%;
		padding: 7px 10px;
		border-radius: 0.62rem;
		text-align: start;
	}
	.album:hover {
		background: color-mix(in srgb, var(--native-outline) 24%, transparent);
	}
	.album:focus-visible,
	.song-name:focus-visible,
	.icon-button:focus-visible,
	.tabs button:focus-visible,
	.clear:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: -2px;
	}
	.album > :global(svg) {
		justify-self: end;
		margin-inline-end: 29px;
		color: var(--muted);
		transition: rotate 0.15s;
	}
	.album[aria-expanded='true'] > :global(svg) {
		rotate: 180deg;
	}
	.names {
		min-width: 0;
	}
	.names > * {
		display: block;
		overflow: hidden;
		text-align: match-parent;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.names b {
		color: var(--ink);
		font-size: 0.875rem;
		font-weight: 600;
	}
	.names small {
		color: var(--muted);
		font-size: 0.78rem;
	}
	.figure {
		overflow: hidden;
		color: var(--muted);
		font-size: 0.8rem;
		font-variant-numeric: tabular-nums;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.count,
	.length,
	.size {
		text-align: end;
	}
	.state {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		min-width: 0;
		font-size: 0.8rem;
		font-variant-numeric: tabular-nums;
	}
	.album .state {
		color: var(--muted);
	}
	.state > :global(svg) {
		flex: none;
		color: var(--native-mint);
	}
	.songs {
		margin: 2px 0 10px;
		padding-inline-start: 52px;
	}
	.song + .song {
		border-top: 1px solid var(--downloads-border);
	}
	.song-row {
		display: grid;
		grid-template-columns: 22px minmax(0, 1fr) 108px 96px 64px 148px 64px;
		align-items: center;
		gap: 1rem;
		min-height: 34px;
		padding: 0 0 0 10px;
		padding-inline: 10px 0;
	}
	.song[data-current] {
		border-radius: 0.5rem;
		background: var(--native-mint-low);
	}
	.song[data-current] :is(.place, .song-name, .song-name b, .song-name span, .figure, .state) {
		color: var(--native-on-mint);
	}
	.place {
		color: var(--muted);
		font-size: 0.75rem;
		font-variant-numeric: tabular-nums;
		text-align: end;
	}
	.song-name {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
		min-width: 0;
		min-height: 32px;
		line-height: 32px;
		text-align: start;
	}
	.song-name b {
		overflow: hidden;
		color: var(--native-copy);
		font-size: 0.81rem;
		font-weight: 500;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.song-name:hover b {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.song-name span {
		color: var(--muted);
		font-size: 0.75rem;
		font-variant-numeric: tabular-nums;
	}
	.song-actions {
		display: flex;
		justify-content: flex-end;
	}
	.song-note,
	.song-detail {
		padding-inline: 48px 10px;
		overflow-wrap: anywhere;
	}
	.song-note {
		padding-bottom: 7px;
		font-size: 0.75rem;
	}
	.song-note:not(:global(.text-danger)) {
		color: var(--muted);
	}
	.song-detail {
		padding-block: 0.4rem 0.9rem;
	}
	.song-fact {
		margin-bottom: 0.5rem;
		color: var(--muted);
		font-size: 0.75rem;
	}
	.song-fact a {
		color: var(--native-mint);
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.pane-foot {
		display: flex;
		justify-content: flex-end;
		padding: 0.4rem 1rem;
		border-top: 1px solid var(--downloads-border);
	}
	.clear {
		min-height: 30px;
		padding: 0 0.4rem;
		border-radius: 0.4rem;
		color: var(--native-mint);
		font-size: 0.78rem;
		font-weight: 550;
	}
	.clear:disabled {
		opacity: 0.55;
	}
	@container (max-width: 1100px) {
		.speed {
			flex-basis: 30%;
			gap: 0.6rem;
		}
		.facts {
			column-gap: 1.1rem;
		}
	}
	@container (max-width: 860px) {
		.now {
			grid-template-columns: minmax(0, 1fr);
		}
		.pane {
			max-height: none;
		}
		.album {
			grid-template-columns: 36px minmax(0, 1.4fr) minmax(60px, 1fr) 80px 148px 54px;
		}
		.length,
		.format,
		.size {
			display: none;
		}
		.song-row {
			grid-template-columns: 22px minmax(0, 1fr) 116px 148px 64px;
		}
	}
	@container (max-width: 640px) {
		.card {
			padding: 1rem;
		}
		.card-head {
			--cover-size: 64px;
			gap: 0.875rem;
			flex-wrap: wrap;
		}
		.card-text {
			flex: 1 1 0;
		}
		.speed {
			order: 1;
			flex: 1 0 100%;
		}
		.filter {
			width: 100%;
		}
		.pane-tools {
			padding: 0.62rem 0.75rem;
		}
		.scroll {
			padding: 0 0.25rem 0.5rem;
		}
		.album {
			grid-template-columns: 36px minmax(0, 1fr) auto 44px;
			gap: 0.4rem 0.75rem;
		}
		.album-remove {
			inset-block-start: calc(50% - 21px);
		}
		.album .state {
			display: none;
		}
		.album-row-line {
			grid-row: 2;
			grid-column: 2 / -1;
		}
		.songs {
			padding-inline-start: 0;
		}
		.song-row {
			grid-template-columns: 18px minmax(0, 1fr) auto auto;
			gap: 0.6rem;
			min-height: 40px;
		}
		.from {
			display: none;
		}
		.song-note,
		.song-detail {
			padding-inline-start: 38px;
		}
	}
	@media (max-width: 599px) {
		.downloads-connection {
			font-size: 0.65rem;
		}
		.downloads-control {
			min-height: 36px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.downloads-control,
		.album > :global(svg) {
			transition: none !important;
		}
	}
</style>
