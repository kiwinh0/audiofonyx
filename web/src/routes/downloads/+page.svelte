<script lang="ts">
	import { candidateReason } from '#lib/candidate-reason.js';
	import { tr, pluralMessage, locale, type MessageKey } from '#lib/i18n.svelte.js';
	import MusicRequests from '#lib/components/MusicRequests.svelte';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { resolve } from '$app/paths';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import {
		ChevronDown,
		CircleCheck,
		CircleX,
		Inbox,
		LoaderCircle,
		Plus,
		RotateCcw,
		RefreshCw,
		Trash2,
		X
	} from '@lucide/svelte';
	import NewRequestDialog from '#lib/components/NewRequestDialog.svelte';
	import {
		acquisitionEventsUrl,
		cancelWanted,
		clearWantedHistory,
		deleteWanted,
		getWantedDetail,
		listWanted,
		retryWanted,
		type Wanted,
		type WantedDetail
	} from '#lib/api/client.js';
	import {
		isWantedActive,
		isWantedTerminal,
		wantedStateClass,
		acquisitionEventLabel,
		transferPercent,
		wantedGroup,
		wantedGroups,
		wantedStateLabel,
		type WantedGroup
	} from '#lib/acquisition-ui.js';
	import { formatDurationMs } from '#lib/format.js';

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
	const emptyLabels: Record<WantedGroup, MessageKey> = {
		active: 'downloads.no_active_downloads',
		ready: 'downloads.empty.ready',
		failed: 'downloads.empty.failed',
		cancelled: 'downloads.empty.cancelled'
	};

	let wanted = $state<Wanted[]>([]);
	let view = $state<WantedGroup>('active');
	let queueLoaded = $state(false);
	let initializedView = false;

	let loading = $state(true);
	let error = $state<string | null>(null);
	let liveUnavailable = $state(false);
	let expanded = $state<string | null>(null);
	let details = $state<Record<string, WantedDetail>>({});
	let detailLoading = $state<string | null>(null);
	let busy = $state<string | null>(null);
	let eventSource: EventSource | undefined;
	let newRequestOpen = $state(false);

	$effect(() => {
		if (!access.admin) return;
		void load();
		eventSource = new EventSource(acquisitionEventsUrl);
		eventSource.onopen = () => {
			// Changes made while the connection was down were not announced.
			if (liveUnavailable) void load(true);
			liveUnavailable = false;
		};
		eventSource.onerror = () => {
			liveUnavailable = true;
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
		return () => {
			eventSource?.close();
		};
	});

	async function load(quiet = false) {
		if (!quiet) loading = true;
		error = null;
		try {
			wanted = (await listWanted({ limit: listLimit, eachStatus: true })).wanted;
			queueLoaded = true;
			if (!initializedView) {
				initializedView = true;
				view =
					wantedGroups.find((id) => wanted.some((item) => wantedGroup(item) === id)) ?? 'active';
			}
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_load_the_queue');
		} finally {
			loading = false;
		}
	}

	function switchView(next: WantedGroup) {
		view = next;
		expanded = null;
	}

	function apply(item: Wanted) {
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

	function clock(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleTimeString(locale.language, { hour: '2-digit', minute: '2-digit' });
	}

	let groups = $derived(
		wantedGroups.map((id) => ({
			id,
			items: wanted
				.filter((item) => wantedGroup(item) === id)
				.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
		}))
	);
	let shown = $derived(groups.find(({ id }) => id === view)?.items ?? []);

	function countLabel(count: number): string {
		const text = new Intl.NumberFormat(locale.language).format(Math.min(count, listLimit));
		return count < listLimit ? text : `${text}+`;
	}
</script>

<svelte:head><title>{tr('downloads.downloads_audiofonyx')}</title></svelte:head>

{#if access.admin}
	<div class="downloads-view mx-auto max-w-[1320px]">
		<header class="downloads-heading">
			<h1>{tr('downloads.downloads')}</h1>
			<div class="downloads-header-tools">
				{#if error}
					<p class="downloads-heading-error" role="alert">{error}</p>
				{/if}
				{#if liveUnavailable && queueLoaded}
					<span class="downloads-connection" role="status">{tr('downloads.no_live_updates')}</span>
					<button
						type="button"
						class="downloads-control"
						onclick={() => void load()}
						disabled={loading}
					>
						<RefreshCw size={14} aria-hidden="true" />
						{tr('downloads.refresh')}
					</button>
				{/if}
			</div>
		</header>

		{#if newRequestOpen}
			<NewRequestDialog
				compact
				onClose={() => (newRequestOpen = false)}
				onCreated={() => {
					newRequestOpen = false;
					switchView('active');
					void load();
				}}
			/>
		{/if}

		<div
			class="library-workbar downloads-workbar"
			role="group"
			aria-label={tr('downloads.organize_downloads')}
		>
			{#if queueLoaded}
				<div class="native-library-tabs" role="group" aria-label={tr('downloads.download_views')}>
					{#each groups as { id, items } (id)}
						<button type="button" aria-pressed={view === id} onclick={() => switchView(id)}>
							{tr(groupLabels[id])}
							{#if items.length > 0}
								<span class="downloads-count" data-group={id}>{countLabel(items.length)}</span>
							{/if}
						</button>
					{/each}
				</div>
			{/if}
			<div class="downloads-workbar-actions">
				{#if view !== 'active' && shown.length > 0}
					{@const state = view}
					<button
						type="button"
						class="downloads-control downloads-muted"
						onclick={() => void clearList(state)}
						disabled={busy === 'clear'}
					>
						<Trash2 size={14} aria-hidden="true" />
						{tr('downloads.clear')}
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
		</div>

		{#if loading && !queueLoaded}
			<p class="downloads-inline-status" role="status">{tr('downloads.loading_downloads')}</p>
		{:else if !queueLoaded}
			<div class="downloads-empty">
				<button type="button" class="downloads-control" onclick={() => void load()}>
					{tr('downloads.retry')}
				</button>
			</div>
		{:else if shown.length === 0}
			<section class="downloads-empty" aria-label={tr(groupLabels[view])}>
				<Inbox size={20} aria-hidden="true" />
				<h2>{tr(emptyLabels[view])}</h2>
			</section>
		{:else}
			<div class="downloads-list">
				{#each shown as item (item.id)}
					{@const active = isWantedActive(item)}
					{@const terminal = isWantedTerminal(item)}
					<article class="downloads-card" data-state={item.state}>
						<div class="downloads-card-head">
							<div class="downloads-card-main">
								<h2 dir="auto" class="downloads-title">{item.title}</h2>
								{#if item.artist || item.album}<p class="downloads-track-meta">
										{[item.artist, item.album].filter(Boolean).join(' · ')}
									</p>{/if}
								<div class="downloads-state-line">
									<span class={['downloads-state', wantedStateClass(item.state)]}>
										{#if item.state === 'ready'}<CircleCheck size={12} aria-hidden="true" />
										{:else if item.state === 'failed'}<CircleX size={12} aria-hidden="true" />
										{:else if active && item.state !== 'queued'}<LoaderCircle
												class="motion-safe:animate-spin"
												size={11}
												aria-hidden="true"
											/>{/if}
										{!terminal && item.import_pending
											? tr('downloads.saving_to_library')
											: item.state === 'ready'
												? tr('downloads.in_library')
												: wantedStateLabel(item.state)}
									</span>
									{#if item.source}<span class="downloads-state-meta">
											{sourceLabel(item.source)}
										</span>{/if}
									{#if item.attempts > 0}<span class="downloads-state-meta">
											{pluralMessage(
												item.attempts,
												'downloads.attempt.one',
												'downloads.attempt.other'
											)}
										</span>{/if}
									{#if item.duration_ms > 0}<span class="downloads-state-meta">
											{formatDurationMs(item.duration_ms)}
										</span>{/if}
								</div>
							</div>
							<div class="downloads-actions">
								{#if !terminal && !item.import_pending}
									<button
										type="button"
										disabled={busy === item.id}
										onclick={() => void cancelItem(item.id)}
										class="downloads-control downloads-muted downloads-danger"
									>
										<X size={13} />
										{tr('downloads.cancel')}
									</button>
								{:else if item.state === 'failed' || item.state === 'cancelled'}
									<button
										type="button"
										disabled={busy === item.id}
										onclick={() => void retryItem(item.id)}
										class="downloads-control"
									>
										<RotateCcw size={13} />
										{tr('downloads.retry')}
									</button>
								{/if}
								<button
									type="button"
									onclick={() => void toggleDetail(item.id)}
									aria-expanded={expanded === item.id}
									class="downloads-control downloads-muted"
								>
									<ChevronDown size={14} aria-hidden="true" />
									{item.state === 'ready' ? tr('downloads.source') : tr('downloads.details')}
								</button>
								{#if terminal}
									<button
										type="button"
										disabled={busy === item.id}
										onclick={() => void deleteItem(item.id)}
										aria-label={tr('downloads.remove_title', { title: item.title })}
										class="downloads-control downloads-icon downloads-muted downloads-danger"
									>
										<Trash2 size={13} />
									</button>
								{/if}
							</div>
						</div>

						{#if item.state === 'downloading'}
							{@const percent = transferPercent(item.progress)}
							{#if percent !== undefined}
								<div class="downloads-progress-row">
									<progress
										max={100}
										value={percent}
										aria-label={tr('downloads.progress', { title: item.title })}
									></progress>
									<span>{percent}%</span>
								</div>
							{:else}
								<p class="downloads-followup">{tr('downloads.transferPending')}</p>
							{/if}
						{/if}
						{#if item.error}<p class="downloads-job-error">{item.error}</p>{/if}
						{#if item.state === 'queued' && item.next_attempt_at}
							<p class="downloads-followup">
								{tr('downloads.retry_time', {
									time: clock(new Date(item.next_attempt_at * 1000).toISOString())
								})}
							</p>
						{/if}
						{#if item.state === 'ready' && item.track_id}
							<p class="downloads-followup">
								<a
									class="downloads-library-link"
									href={resolve(`/library?q=${encodeURIComponent(item.title)}`)}
								>
									{tr('downloads.find_in_library')}
								</a>
							</p>
						{/if}

						{#if expanded === item.id}
							<div class="downloads-detail">
								{#if detailLoading === item.id}
									<p class="flex items-center gap-2 text-sm text-muted">
										<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
										{tr('downloads.loading_details')}
									</p>
								{:else if details[item.id]}
									{@const detail = details[item.id]}
									{#if detail.candidates.length > 0}
										<p class="downloads-detail-title">
											{tr('downloads.candidates')}
										</p>
										<ul class="mt-3 space-y-2">
											{#each detail.candidates as candidate (candidate.id ?? candidate.url)}
												<li class="rounded-xl border border-line bg-canvas/40 p-3">
													<div class="flex flex-wrap items-start justify-between gap-2">
														<div class="min-w-0">
															<p dir="auto" class="truncate text-sm text-ink">{candidate.title}</p>
															<p dir="auto" class="truncate text-xs text-muted">
																{candidate.artist}{candidate.album ? ` · ${candidate.album}` : ''}
															</p>
														</div>
														<div class="flex shrink-0 items-center gap-2 text-xs">
															<span class="text-faint">
																{candidate.provider} · {candidate.score.toFixed(0)}
															</span>
															<span
																class={[
																	'text-[10px] font-medium',
																	candidate.accepted ? 'text-mint' : 'text-faint'
																]}
															>
																{candidate.accepted
																	? tr('downloads.accepted')
																	: tr('downloads.rejected')}
															</span>
														</div>
													</div>
													<ul class="mt-2 space-y-1 text-xs leading-relaxed text-muted">
														{#each candidate.reasons as reason (reason)}
															<li>· {candidateReason(reason)}</li>
														{/each}
													</ul>
												</li>
											{/each}
										</ul>
									{:else}
										<p class="text-sm text-muted">
											{tr('downloads.there_are_no_candidates_for_this_request_yet')}
										</p>
									{/if}

									{#if detail.tool_versions}
										<p class="downloads-detail-title mt-5">
											{tr('downloads.tools_used')}
										</p>
										<p class="mt-2 text-xs leading-relaxed break-words text-muted">
											{detail.tool_versions}
										</p>
									{/if}

									{#if detail.events.length > 0}
										<p class="downloads-detail-title mt-5">
											{tr('downloads.history')}
										</p>
										<ul class="mt-2 space-y-1.5">
											{#each detail.events as event (event.id)}
												<li class="flex gap-3 text-xs leading-relaxed text-muted">
													<span class="w-10 shrink-0 text-faint tabular-nums">
														{clock(event.created_at)}
													</span>
													<span class="min-w-0">
														{acquisitionEventLabel(event, locale.language)}
													</span>
												</li>
											{/each}
										</ul>
									{/if}
								{/if}
							</div>
						{/if}
					</article>
				{/each}
			</div>
		{/if}
	</div>
{:else}
	<MusicRequests />
{/if}

<style>
	.downloads-view {
		--downloads-border: color-mix(in srgb, var(--native-outline) 57%, transparent);
	}
	.downloads-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
		margin: 0 0 0.58rem;
	}
	.downloads-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.downloads-header-tools,
	.downloads-actions,
	.downloads-workbar-actions {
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
	.downloads-workbar-actions {
		margin-inline-start: auto;
		justify-content: flex-end;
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
	.downloads-control:hover,
	.downloads-control[aria-expanded='true'] {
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
	.downloads-control.downloads-muted {
		color: var(--muted);
	}
	.downloads-control.downloads-danger:hover {
		color: var(--danger);
		background: var(--native-body);
		border-color: var(--danger);
	}
	.downloads-control.downloads-icon {
		width: 35px;
		padding: 0;
	}
	.downloads-count {
		margin-inline-start: 0.2rem;
		font-variant-numeric: tabular-nums;
		opacity: 0.75;
	}
	[aria-pressed='false'] > .downloads-count[data-group='failed'] {
		color: var(--danger);
		opacity: 1;
	}
	.downloads-list {
		display: grid;
		gap: 0.46rem;
		margin-top: 0.62rem;
	}
	.downloads-card {
		min-width: 0;
		padding: 0.58rem 0.68rem;
		border: 1px solid var(--downloads-border);
		border-radius: 0.72rem;
		background: var(--surface);
	}
	.downloads-card[data-state='failed'] {
		border-inline-start-color: color-mix(in srgb, var(--danger) 65%, var(--line));
	}
	.downloads-card-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.43rem 0.63rem;
		flex-wrap: wrap;
	}
	.downloads-card-main {
		min-width: 0;
		flex: 1 1 11rem;
	}
	.downloads-title {
		color: var(--ink);
		font-family: var(--font-display);
		font-size: 0.94rem;
		font-weight: 655;
		line-height: 1.16;
		letter-spacing: -0.021em;
		overflow-wrap: anywhere;
	}
	.downloads-track-meta {
		margin-top: 0.11rem;
		color: var(--muted);
		font-size: 0.71rem;
		overflow-wrap: anywhere;
	}
	.downloads-state-line {
		display: flex;
		align-items: center;
		gap: 0.33rem;
		flex-wrap: wrap;
		margin-top: 0.23rem;
	}
	.downloads-state {
		display: inline-flex;
		align-items: center;
		gap: 0.24rem;
		font-size: 0.7rem;
		line-height: 1.2;
		font-weight: 650;
	}
	.downloads-state-meta {
		color: var(--muted);
		font-size: 0.65rem;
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
		background: var(--surface);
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
	.downloads-progress-row {
		display: flex;
		align-items: center;
		gap: 0.44rem;
		margin-top: 0.37rem;
		color: var(--muted);
		font-size: 0.65rem;
	}
	.downloads-progress-row progress {
		display: block;
		flex: 1;
		min-width: 0;
		height: 5px;
		border: 0;
		border-radius: 999px;
		background: var(--surface-raised);
		accent-color: var(--accent);
	}
	.downloads-progress-row progress::-webkit-progress-bar {
		background: var(--surface-raised);
		border-radius: inherit;
	}
	.downloads-progress-row progress::-webkit-progress-value {
		background: var(--accent);
		border-radius: inherit;
	}
	.downloads-progress-row progress::-moz-progress-bar {
		background: var(--accent);
		border-radius: inherit;
	}
	.downloads-job-error {
		margin-top: 0.34rem;
		color: var(--danger);
		font-size: 0.74rem;
		overflow-wrap: anywhere;
	}
	.downloads-followup {
		margin-top: 0.32rem;
		color: var(--muted);
		font-size: 0.7rem;
	}
	.downloads-library-link {
		color: var(--native-mint);
		text-underline-offset: 0.2em;
		text-decoration: underline;
	}
	.downloads-detail {
		margin-top: 0.58rem;
		padding-top: 0.45rem;
		border-top: 1px solid var(--line);
		overflow-wrap: anywhere;
	}
	.downloads-detail-title {
		font-size: 0.73rem;
		font-weight: 660;
		color: var(--ink);
	}
	@media (max-width: 599px) {
		:global(.native-context main) .downloads-workbar {
			display: flex;
			flex-wrap: wrap;
			gap: 0.35rem;
		}
		.downloads-connection {
			font-size: 0.65rem;
		}
		.downloads-card {
			padding: 0.49rem 0.55rem;
		}
		.downloads-control {
			min-height: 36px;
			padding: 0 0.44rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.downloads-control {
			transition: none !important;
		}
	}
</style>
