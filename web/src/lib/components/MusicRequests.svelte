<script lang="ts">
	import { tr, locale } from '#lib/i18n.svelte.js';
	import { onMount, tick } from 'svelte';
	import { Check, Music, RefreshCw, RotateCw, Search, X } from '@lucide/svelte';
	import { musicRequestTitle, useInboxSummary } from '#lib/notifications.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import {
		listMusicRequests,
		retryWanted,
		reviewMusicRequest,
		trackCoverUrl,
		type CoverSize,
		type MusicRequest
	} from '#lib/api/client.js';
	import NewRequestDialog from '#lib/components/NewRequestDialog.svelte';
	import { formatDurationMs } from '#lib/format.js';
	import { AnswerOrder } from '#lib/latest.js';
	import {
		isUnderWay,
		longestWaiting,
		requestGroup,
		requestsOf,
		requestState,
		type RequestGroup
	} from '#lib/music-requests.js';

	type Tab = 'all' | RequestGroup;

	let { admin = false }: { admin?: boolean } = $props();
	const inbox = useInboxSummary();
	const answers = new AnswerOrder();
	let requests = $state.raw<MusicRequest[]>([]);
	let error = $state('');
	let notice = $state('');
	let loading = $state(true);
	let busy = $state<string | null>(null);
	let form = $state(false);
	let chosenId = $state<string | null>(null);
	let picked = $state<Tab | null>(null);
	let query = $state('');
	let broken = $state<Record<string, boolean>>({});
	let top = $state<HTMLElement>();

	const selected = $derived(
		requests.find((item) => item.id === chosenId) ?? longestWaiting(requests) ?? requests[0]
	);
	const theirs = $derived(selected ? requestsOf(requests, selected.requester_id) : []);
	const count = $derived({
		pending: requests.filter((item) => item.status === 'pending').length,
		approved: requests.filter((item) => item.status === 'approved').length,
		rejected: requests.filter((item) => item.status === 'rejected').length
	});
	// Whoever reviews starts on what waits for them; whoever asks starts on everything.
	const tab = $derived(picked ?? (admin ? 'pending' : 'all'));
	const needle = $derived(query.trim().toLocaleLowerCase(locale.language));
	const rows = $derived(
		requests
			.filter(
				(item) =>
					(tab === 'all' || requestGroup(item) === tab) &&
					[title(item), item.artist, item.album, admin ? item.requester_username : '']
						.join(' ')
						.toLocaleLowerCase(locale.language)
						.includes(needle)
			)
			.sort((a, b) =>
				tab === 'pending'
					? a.created_at.localeCompare(b.created_at)
					: b.created_at.localeCompare(a.created_at)
			)
	);

	async function load(quiet = false) {
		const turn = answers.send();
		if (!quiet) {
			loading = true;
			error = '';
		}
		try {
			const list = (await listMusicRequests()).requests ?? [];
			if (answers.accept(turn)) requests = list;
		} catch {
			if (!quiet) error = tr('requests.loadError');
		} finally {
			if (!quiet) loading = false;
		}
	}

	onMount(() => {
		void load();
		const timer = setInterval(() => {
			if (requests.some(isUnderWay)) void load(true);
		}, 3000);
		return () => clearInterval(timer);
	});

	async function decide(item: MusicRequest, decision: 'approve' | 'reject') {
		if (!admin || busy || item.status !== 'pending') return;
		busy = item.id;
		const approve = decision === 'approve';
		try {
			if (
				!(await askConfirm({
					title: approve ? tr('requests.approveTitle') : tr('requests.rejectTitle'),
					message: approve ? tr('requests.approveDetail') : tr('requests.rejectDetail'),
					confirmLabel: approve ? tr('requests.approveAction') : tr('requests.rejectAction')
				}))
			)
				return;
			error = '';
			notice = '';
			await reviewMusicRequest(item.id, decision);
			// The next one waiting takes its place in the card.
			if (chosenId === item.id) chosenId = null;
			inbox.refresh();
			notice = approve ? tr('requests.approvedNotice') : tr('requests.rejectedNotice');
			await load(true);
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('requests.updateError');
		} finally {
			busy = null;
		}
	}

	async function retry(item: MusicRequest) {
		if (!admin || busy || !item.wanted_id) return;
		busy = item.id;
		error = '';
		try {
			await retryWanted(item.wanted_id);
			await load(true);
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('requests.updateError');
		} finally {
			busy = null;
		}
	}

	async function select(item: MusicRequest) {
		chosenId = item.id;
		await tick();
		if (admin && top && top.getBoundingClientRect().top < 0) {
			const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
			top.scrollIntoView({ behavior: still ? 'auto' : 'smooth', block: 'start' });
		}
	}

	function title(item: MusicRequest): string {
		return musicRequestTitle(item.title, item.id);
	}

	function detail(item: MusicRequest): string {
		return [item.artist, item.album].filter(Boolean).join(' · ') || (item.source_url ?? '');
	}

	function stateLabel(item: MusicRequest): string {
		const state = requestState(item);
		if (state === 'pending') return tr('requests.waiting');
		if (state === 'rejected') return tr('requests.rejected');
		if (state === 'approved') return tr('requests.approved');
		if (state === 'queued') return tr('podcasts.queued');
		if (state === 'ready') return tr('podcasts.ready');
		if (state === 'failed') return tr('requests.failed');
		if (state === 'cancelled') return tr('requests.cancelled');
		return tr('podcasts.downloading');
	}

	function note(item: MusicRequest): string {
		const state = requestState(item);
		if (state === 'pending') return tr(admin ? 'requests.willQueue' : 'requests.pending');
		if (state === 'rejected') return tr('requests.wontDownload');
		if (state === 'ready') return tr('requests.inLibrary');
		if (state === 'running' && item.wanted_state === 'downloading') {
			return tr('podcasts.percentDownloaded', { percent: percent(item.progress ?? 0) });
		}
		return stateLabel(item);
	}

	function share(item: MusicRequest): number {
		if (requestState(item) === 'ready') return 1;
		return requestState(item) === 'running' ? (item.progress ?? 0) : 0;
	}

	function percent(value: number): string {
		return new Intl.NumberFormat(locale.language, {
			style: 'percent',
			maximumFractionDigits: 0
		}).format(value);
	}

	function dateLabel(value: string, short = false): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '—';
		const thisYear = date.getFullYear() === new Date().getFullYear();
		return date.toLocaleDateString(locale.language, {
			day: 'numeric',
			month: 'short',
			year: short && thisYear ? undefined : 'numeric'
		});
	}

	/** The cover of the downloaded file, else the one of the catalogue. */
	function coverSource(item: MusicRequest, size: CoverSize): string | undefined {
		return [item.track_id && trackCoverUrl(item.track_id, size), item.cover_url].find(
			(source): source is string => Boolean(source) && !broken[source as string]
		);
	}
</script>

{#snippet cover(item: MusicRequest, size: CoverSize)}
	{@const source = coverSource(item, size)}
	<span class="cover">
		{#if source}
			<img
				src={source}
				alt=""
				loading="lazy"
				referrerpolicy="no-referrer"
				onerror={() => (broken[source] = true)}
			/>
		{:else}
			<Music aria-hidden="true" />
		{/if}
	</span>
{/snippet}

<section class="requests-view mx-auto max-w-[1480px]" aria-labelledby="music-requests-heading">
	<header class="requests-heading">
		<div>
			<h1 id="music-requests-heading">
				{admin ? tr('requests.title') : tr('requests.personalTitle')}
			</h1>
			{#if !admin}<p class="intro">{tr('requests.userIntro')}</p>{/if}
		</div>
		<div class="tools">
			{#if error}<p class="message danger" role="alert">{error}</p>{/if}
			{#if notice}<p class="message" role="status">{notice}</p>{/if}
			<button
				type="button"
				class="control"
				onclick={() => void load()}
				disabled={loading || busy !== null}
			>
				<RefreshCw size={14} aria-hidden="true" />
				{tr('requests.refresh')}
			</button>
			{#if !admin}<button type="button" class="control primary" onclick={() => (form = true)}>
					{tr('requests.request')}
				</button>{/if}
		</div>
	</header>

	{#if form}
		<NewRequestDialog
			compact
			onClose={() => (form = false)}
			onCreated={() => {
				form = false;
				notice = tr('requests.sent');
				void load();
			}}
		/>
	{/if}

	{#if loading}
		<p class="sheet empty" role="status">{tr('requests.loading')}</p>
	{:else if requests.length === 0}
		{#if !error}
			<p class="sheet empty">{admin ? tr('requests.adminEmpty') : tr('requests.userEmpty')}</p>
		{/if}
	{:else}
		{#if admin && selected}
			{@const state = requestState(selected)}
			<div class="now" bind:this={top}>
				<section class="sheet card">
					<div class="card-head">
						{@render cover(selected, 200)}
						<div class="who">
							<p class={['eyebrow', state === 'pending' && 'live']}>
								{#if state !== 'pending'}
									{tr(state === 'rejected' ? 'requests.rejected' : 'requests.approved')}
								{:else if chosenId}
									{tr('requests.pending')}
								{:else}
									{tr('requests.longestWaiting')}
								{/if}
							</p>
							<h2 dir="auto">{title(selected)}</h2>
							<p class="by" dir="auto">{detail(selected)}</p>
						</div>
						{#if state === 'pending'}
							<div class="actions">
								<button
									type="button"
									class="control"
									disabled={busy !== null}
									onclick={() => void decide(selected, 'reject')}
								>
									<X size={15} aria-hidden="true" />
									{tr('requests.rejectAction')}
								</button>
								<button
									type="button"
									class="control primary"
									disabled={busy !== null}
									onclick={() => void decide(selected, 'approve')}
								>
									<Check size={15} aria-hidden="true" />
									{tr('requests.approve')}
								</button>
							</div>
						{:else if state === 'failed' || state === 'cancelled'}
							<div class="actions">
								<button
									type="button"
									class="control"
									disabled={busy !== null}
									onclick={() => void retry(selected)}
								>
									<RotateCw size={15} aria-hidden="true" />
									{tr('podcasts.retry')}
								</button>
							</div>
						{/if}
					</div>
					<div>
						<div class="bar" aria-hidden="true">
							<i style:width="{share(selected) * 100}%"></i>
						</div>
						<p class="bar-text">
							<span class={[state === 'failed' && 'danger']}>{note(selected)}</span>
						</p>
					</div>
					<dl class="facts">
						<div>
							<dt>{tr('requests.requester')}</dt>
							<dd>{selected.requester_username || tr('requests.unknownUser')}</dd>
						</div>
						<div>
							<dt>{tr('requests.date')}</dt>
							<dd>{dateLabel(selected.created_at)}</dd>
						</div>
						<div>
							<dt>{tr('podcasts.duration')}</dt>
							<dd>{selected.duration_ms ? formatDurationMs(selected.duration_ms) : '—'}</dd>
						</div>
						<div>
							<dt>{tr('requests.askedAs')}</dt>
							<dd>{tr(selected.source_url ? 'requests.asLink' : 'requests.asSong')}</dd>
						</div>
					</dl>
				</section>
				<section class="sheet card">
					<div class="card-head">
						<span class="cover initial" aria-hidden="true">
							{(selected.requester_username || '?').slice(0, 1).toLocaleUpperCase(locale.language)}
						</span>
						<div class="who">
							<p class="eyebrow">{tr('requests.whoAsks')}</p>
							<h2 dir="auto">{selected.requester_username || tr('requests.unknownUser')}</h2>
							<p class="by">
								{tr('requests.lastOn', { date: dateLabel(theirs[0].created_at, true) })}
							</p>
						</div>
					</div>
					<div>
						<span class="line" aria-hidden="true">
							{#if theirs.length <= 40}
								{#each theirs as item (item.id)}
									<i data-tone={item.status}></i>
								{/each}
							{:else}
								{#each ['approved', 'rejected', 'pending'] as const as group (group)}
									{@const some = theirs.filter((item) => item.status === group).length}
									{#if some > 0}<i data-tone={group} style:flex-grow={some}></i>{/if}
								{/each}
							{/if}
						</span>
						<p class="bar-text">
							<span>{tr('requests.theirs')}</span>
							<span>{tr('requests.total', { count: theirs.length })}</span>
						</p>
					</div>
					<dl class="facts">
						{#each [['pending', 'requests.tabPending'], ['approved', 'requests.tabApproved'], ['rejected', 'requests.tabRejected']] as const as [group, label] (group)}
							<div>
								<dt>{tr(label)}</dt>
								<dd>{theirs.filter((item) => item.status === group).length}</dd>
							</div>
						{/each}
					</dl>
				</section>
			</div>
		{/if}

		<section class="sheet pane">
			<div class="pane-tools">
				<div class="tabs">
					{#each [['pending', 'requests.tabPending'], ['approved', 'requests.tabApproved'], ['rejected', 'requests.tabRejected'], ['all', 'requests.tabAll']] as const as [value, label] (value)}
						<button type="button" aria-pressed={tab === value} onclick={() => (picked = value)}>
							{tr(label)}
							{#if value !== 'all'}<span>{count[value]}</span>{/if}
						</button>
					{/each}
				</div>
				<label class="filter">
					<Search size={14} aria-hidden="true" />
					<input
						type="search"
						bind:value={query}
						placeholder={tr(admin ? 'requests.filter' : 'requests.filterOwn')}
						aria-label={tr(admin ? 'requests.filter' : 'requests.filterOwn')}
					/>
				</label>
			</div>
			<div class="list">
				{#if rows.length === 0}
					<p class="none">{tr(needle ? 'shared.noMatches' : 'requests.nothingHere')}</p>
				{/if}
				<ul>
					{#each rows as item (item.id)}
						{@const state = requestState(item)}
						<li
							class="request-row"
							data-admin={admin ? '' : undefined}
							data-selected={admin && selected?.id === item.id ? '' : undefined}
						>
							{@render cover(item, 200)}
							<button
								type="button"
								class="pick"
								disabled={!admin}
								aria-current={admin && selected?.id === item.id ? 'true' : undefined}
								onclick={() => void select(item)}
							>
								<strong dir="auto">{title(item)}</strong>
								<small dir="auto">{detail(item)}</small>
							</button>
							{#if admin}<span class="requester" dir="auto">{item.requester_username}</span>{/if}
							<span class="date">{dateLabel(item.created_at, true)}</span>
							<span
								class={[
									'state',
									(state === 'pending' || state === 'running') && 'live',
									state === 'failed' && 'danger'
								]}
							>
								{stateLabel(item)}
							</span>
							{#if admin}
								<span class="row-actions">
									{#if state === 'pending'}
										<button
											type="button"
											class="icon-button"
											disabled={busy !== null}
											title={tr('requests.approve')}
											aria-label="{tr('requests.approve')}: {title(item)}"
											onclick={() => void decide(item, 'approve')}
										>
											<Check size={16} aria-hidden="true" />
										</button>
										<button
											type="button"
											class="icon-button remove"
											disabled={busy !== null}
											title={tr('requests.rejectAction')}
											aria-label="{tr('requests.rejectAction')}: {title(item)}"
											onclick={() => void decide(item, 'reject')}
										>
											<X size={16} aria-hidden="true" />
										</button>
									{:else if state === 'failed' || state === 'cancelled'}
										<button
											type="button"
											class="icon-button"
											disabled={busy !== null}
											title={tr('podcasts.retry')}
											aria-label="{tr('podcasts.retry')}: {title(item)}"
											onclick={() => void retry(item)}
										>
											<RotateCw size={15} aria-hidden="true" />
										</button>
									{/if}
								</span>
							{/if}
						</li>
					{/each}
				</ul>
			</div>
		</section>
	{/if}
</section>

<style>
	.requests-view {
		--border: color-mix(in srgb, var(--native-outline) 57%, transparent);
		--sheet: light-dark(
			var(--surface),
			color-mix(in srgb, var(--native-rail) 78%, var(--native-body))
		);
	}
	.requests-view :global(button:focus-visible) {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.requests-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
		margin: 0 0 1.25rem;
	}
	.requests-heading h1 {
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
	.intro {
		margin-top: 0.3rem;
		color: var(--muted);
		font-size: 0.82rem;
	}
	.empty {
		padding: 3rem 1.5rem;
		color: var(--muted);
		font-size: 0.85rem;
		text-align: center;
	}
	.now {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		gap: 1rem;
		margin-bottom: 1rem;
		scroll-margin-top: 5rem;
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
	.cover.initial {
		color: var(--native-mint);
		font-size: 1.75rem;
		font-weight: 650;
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
	.actions {
		display: flex;
		gap: 0.5rem;
		margin-inline-start: auto;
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
	.line i[data-tone='approved'] {
		background: var(--native-mint);
	}
	.line i[data-tone='rejected'] {
		background: var(--danger);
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
	.request-row {
		position: relative;
		display: grid;
		grid-template-columns: 36px minmax(0, 1fr) 6rem 10rem;
		align-items: center;
		gap: 0.9rem;
		padding: 0.4rem 0.5rem;
		border-top: 1px solid var(--border);
	}
	.request-row:first-child {
		border-top: 0;
	}
	.request-row[data-admin] {
		grid-template-columns: 36px minmax(0, 1fr) 8rem 6rem 10rem 68px;
	}
	.request-row[data-admin]:hover {
		background: color-mix(in srgb, var(--native-outline) 18%, transparent);
	}
	.request-row[data-selected] {
		background: var(--native-mint-low);
	}
	.request-row[data-selected] :is(.requester, .date, .state, strong, small, .icon-button) {
		color: var(--native-on-mint);
	}
	.pick {
		display: grid;
		min-width: 0;
		text-align: start;
	}
	.pick:disabled {
		cursor: default;
	}
	/* The whole row picks the request; its own buttons sit above. */
	.pick:not(:disabled)::after {
		content: '';
		position: absolute;
		inset: 0;
	}
	.pick strong,
	.pick small,
	.requester {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.pick strong {
		color: var(--ink);
		font-size: 0.83rem;
		font-weight: 560;
	}
	.pick small,
	.requester,
	.date,
	.state {
		color: var(--muted);
		font-size: 0.76rem;
		font-variant-numeric: tabular-nums;
	}
	.state.live {
		color: var(--native-mint);
	}
	.state.danger {
		color: var(--danger);
	}
	.row-actions {
		position: relative;
		display: flex;
		justify-content: flex-end;
		gap: 4px;
	}
	@media (max-width: 1100px) {
		.now {
			grid-template-columns: minmax(0, 1fr);
		}
		.request-row[data-admin] {
			grid-template-columns: 36px minmax(0, 1fr) 8rem 68px;
		}
		.request-row .requester,
		.request-row .date {
			display: none;
		}
		.request-row {
			grid-template-columns: 36px minmax(0, 1fr) 8rem;
		}
	}
	@media (max-width: 640px) {
		.pane {
			max-height: none;
		}
		.actions {
			width: 100%;
		}
		.actions .control {
			flex: 1;
		}
		.filter {
			width: 100%;
		}
		.request-row,
		.request-row[data-admin] {
			grid-template-columns: 36px minmax(0, 1fr) auto;
			gap: 0.1rem 0.7rem;
		}
		.request-row .cover {
			grid-row: 1 / 3;
		}
		.request-row .pick {
			grid-column: 2;
		}
		.request-row .state {
			grid-column: 2;
			grid-row: 2;
		}
		.row-actions {
			grid-column: 3;
			grid-row: 1 / 3;
		}
	}
</style>
