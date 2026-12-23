<script lang="ts">
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { ArrowRight, Bell, BellOff, Check, CheckCheck, Trash2 } from '@lucide/svelte';
	import {
		dismissInboxNotifications,
		getInbox,
		markInboxRead,
		type InboxNotification
	} from '#lib/api/client.js';
	import UpdateNotice from '#lib/components/UpdateNotice.svelte';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	import {
		displayNotificationCount,
		unreadNotificationLabel,
		musicRequestTitle,
		notificationAction,
		notificationExplanation,
		notificationLabel,
		notificationTime,
		useInboxSummary
	} from '#lib/notifications.js';

	const access = useAcquisitionAccess();
	const summary = useInboxSummary();
	let rows = $state<InboxNotification[]>([]);
	let unread = $state(0);
	let canClearRead = $state(false);
	let cursor = $state<number>();
	let highWater = $state<number>();
	let loading = $state(true);
	let busy = $state<number | 'all' | null>(null);
	let error = $state('');
	let status = $state('');
	let controller: AbortController;

	onMount(() => {
		controller = new AbortController();
		void load();
		return () => controller.abort();
	});

	async function load(before?: number) {
		loading = true;
		error = '';
		try {
			const data = await getInbox({ limit: 30, before, signal: controller.signal });
			if (controller.signal.aborted) return;
			if (before === undefined) {
				rows = data.notifications;
				highWater = rows[0]?.id;
			} else {
				const seen = new Set(rows.map((item) => item.id));
				rows = [...rows, ...data.notifications.filter((item) => !seen.has(item.id))];
			}
			cursor = data.next_cursor;
			unread = data.unread;
			canClearRead = data.can_clear_read === true;
		} catch {
			if (!controller.signal.aborted) error = tr('inbox.loadError');
		} finally {
			if (!controller.signal.aborted) loading = false;
		}
	}

	async function read(id?: number) {
		if (busy !== null || loading || (id === undefined && highWater === undefined)) return;
		busy = id ?? 'all';
		error = '';
		status = '';
		try {
			await markInboxRead(
				id === undefined ? { through_id: highWater! } : { id },
				controller.signal
			);
			if (controller.signal.aborted) return;
			summary.refresh();
			if (id === undefined) await load();
			else {
				rows = rows.map((item) => (item.id === id ? { ...item, read: true } : item));
				unread = Math.max(0, unread - 1);
				canClearRead = true;
			}
			status = id === undefined ? tr('inbox.readAllOk') : tr('inbox.readOk');
		} catch {
			if (!controller.signal.aborted) error = tr('inbox.readError');
		} finally {
			if (!controller.signal.aborted) busy = null;
		}
	}

	async function dismiss(id?: number) {
		const through = highWater;
		if (busy !== null || loading || (id === undefined && (!canClearRead || through === undefined)))
			return;
		busy = id ?? 'all';
		error = '';
		status = '';
		try {
			if (
				id === undefined &&
				!(await askConfirm({
					title: tr('inbox.clearRead'),
					message: tr('inbox.clearReadConfirm'),
					confirmLabel: tr('inbox.clearRead')
				}))
			)
				return;
			if (controller.signal.aborted) return;
			await dismissInboxNotifications(
				id === undefined ? { through_read_id: through! } : { id },
				controller.signal
			);
			if (controller.signal.aborted) return;
			// Remove dismissed entries immediately even if the following refresh fails.
			rows = rows.filter((item) =>
				id === undefined ? !(item.read && item.id <= through!) : item.id !== id
			);
			summary.refresh();
			await load();
			status = id === undefined ? tr('inbox.clearReadOk') : tr('inbox.dismissOk');
		} catch {
			if (!controller.signal.aborted) error = tr('inbox.dismissError');
		} finally {
			if (!controller.signal.aborted) busy = null;
		}
	}
</script>

<svelte:head><title>{tr('inbox.pageTitle')}</title></svelte:head>

<section class="mx-auto max-w-[960px]" aria-labelledby="inbox-title">
	<header class="mb-5 flex flex-wrap items-end justify-between gap-3">
		<div>
			<h1 id="inbox-title" class="font-display text-3xl font-semibold text-ink">
				{tr('inbox.title')}
			</h1>
			<p class="mt-1 text-sm text-muted">
				{#if unread > 0}{displayNotificationCount(unread)} {unreadNotificationLabel(unread)}
				{:else}{tr('inbox.accountNotices')}{/if}
			</p>
		</div>
		<div class="flex flex-wrap gap-2">
			<button
				class="min-h-10 rounded-lg border border-line px-3 py-2 text-sm text-ink disabled:opacity-50"
				type="button"
				disabled={loading || busy !== null}
				onclick={() => void load()}
			>
				{tr('inbox.refresh')}
			</button>
			{#if unread > 0 && highWater !== undefined}
				<button
					class="inline-flex min-h-10 items-center gap-2 rounded-lg border border-line px-3 py-2 text-sm text-ink disabled:opacity-50"
					type="button"
					disabled={loading || busy !== null}
					onclick={() => void read()}
				>
					<CheckCheck size={16} aria-hidden="true" />{tr('inbox.markAll')}
				</button>
			{/if}
			{#if canClearRead && highWater !== undefined}
				<button
					class="inline-flex min-h-10 items-center gap-2 rounded-lg border border-line px-3 py-2 text-sm text-ink disabled:opacity-50"
					type="button"
					disabled={loading || busy !== null}
					onclick={() => void dismiss()}
				>
					<Trash2 size={16} aria-hidden="true" />{tr('inbox.clearRead')}
				</button>
			{/if}
		</div>
	</header>

	<div class="mb-3 empty:hidden"><UpdateNotice /></div>
	{#if status}<p class="mb-3 text-sm text-muted" role="status">{status}</p>{/if}
	{#if error}<p class="mb-3 text-sm text-danger" role="alert">{error}</p>{/if}

	{#if loading && rows.length === 0}
		<p class="rounded-panel border border-line bg-surface p-5 text-sm text-muted" role="status">
			{tr('inbox.loading')}
		</p>
	{:else if rows.length === 0 && !error && !summary.update}
		<div
			class="flex items-center gap-3 rounded-panel border border-line bg-surface p-5 text-sm text-muted"
		>
			<BellOff size={20} aria-hidden="true" />{tr('inbox.empty')}
		</div>
	{:else if rows.length > 0}
		<ul class="grid gap-2" aria-label={tr('inbox.history')}>
			{#each rows as item (item.id)}
				{@const action = notificationAction(item.href, access.admin)}
				{@const title = item.kind.startsWith('request_')
					? musicRequestTitle(item.title ?? '', item.reference_id)
					: item.title}
				{@const label = notificationLabel(item.kind, action?.href)}
				{@const detail = notificationExplanation(item.kind, action?.href)}
				{@const time = notificationTime(item.created_at)}
				<li
					class={[
						'flex items-start gap-3 rounded-panel border px-4 py-3',
						item.read ? 'border-line bg-surface' : 'border-accent/30 bg-accent/5'
					]}
				>
					<Bell
						size={17}
						aria-hidden="true"
						class={['mt-0.5 shrink-0', item.read ? 'text-muted' : 'text-accent']}
					/>
					<div class="min-w-0 flex-1">
						<div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
							<h2 class="text-sm font-semibold break-words text-ink">{label}</h2>
							{#if !item.read}<span class="text-xs font-medium text-accent">
									{tr('inbox.unread')}
								</span>{/if}
						</div>
						{#if title}<p class="mt-1 text-sm break-words text-ink">{title}</p>{/if}
						{#if detail}<p class="mt-0.5 text-xs text-muted">{detail}</p>{/if}
						{#if time}<time class="mt-1 block text-xs text-muted" datetime={item.created_at}>
								{time}
							</time>{/if}
						<div class="mt-2 flex flex-wrap gap-x-3 gap-y-1">
							{#if action}<a
									class="inline-flex min-h-9 items-center gap-1 text-sm font-medium text-accent underline-offset-2 hover:underline"
									href={action.href === '/wishlist'
										? resolve('/wishlist')
										: action.href === '/downloads'
											? resolve('/downloads')
											: resolve('/library/albums/[id]', {
													id: action.href.slice('/library/albums/'.length)
												})}
								>
									{action.label}<ArrowRight size={14} aria-hidden="true" />
								</a>{/if}
							{#if !item.read}<button
									class="inline-flex min-h-9 items-center gap-1 text-sm text-muted underline-offset-2 hover:text-ink hover:underline disabled:opacity-50"
									type="button"
									aria-label={tr('inbox.markReadAria', {
										item: label + (title ? ' · ' + title : '')
									})}
									disabled={loading || busy !== null}
									onclick={() => void read(item.id)}
								>
									<Check size={14} aria-hidden="true" />{tr('inbox.markRead')}
								</button>{/if}
							<button
								class="inline-flex min-h-9 items-center gap-1 text-sm text-muted underline-offset-2 hover:text-danger hover:underline disabled:opacity-50"
								type="button"
								aria-label={tr('inbox.dismissAria', { item: label + (title ? ' · ' + title : '') })}
								disabled={loading || busy !== null}
								onclick={() => void dismiss(item.id)}
							>
								<Trash2 size={14} aria-hidden="true" />{tr('inbox.dismiss')}
							</button>
						</div>
					</div>
				</li>
			{/each}
		</ul>
		{#if cursor !== undefined}<button
				class="mt-3 min-h-10 rounded-lg border border-line px-3 py-2 text-sm text-ink disabled:opacity-50"
				type="button"
				disabled={loading || busy !== null}
				onclick={() => void load(cursor)}
			>
				{loading ? tr('inbox.loadingMore') : tr('inbox.loadMore')}
			</button>{/if}
	{/if}
</section>
