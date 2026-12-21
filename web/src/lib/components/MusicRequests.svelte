<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { musicRequestTitle, useInboxSummary } from '#lib/notifications.js';
	const inbox = useInboxSummary();
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { listMusicRequests, reviewMusicRequest, type MusicRequest } from '#lib/api/client.js';
	import NewRequestDialog from '#lib/components/NewRequestDialog.svelte';
	let { admin = false }: { admin?: boolean } = $props();
	let requests = $state<MusicRequest[]>([]);
	let error = $state('');
	let notice = $state('');
	let loading = $state(true);
	let busy = $state<string | null>(null);
	let form = $state(false);
	let status = $derived({
		pending: tr('requests.pending'),
		approved: tr('requests.approved'),
		rejected: tr('requests.rejected')
	});
	let rows = $derived(
		[...requests].sort((a, b) => Number(b.status === 'pending') - Number(a.status === 'pending'))
	);
	async function load(signal?: AbortSignal) {
		loading = true;
		error = '';
		try {
			requests = (await listMusicRequests(signal)).requests ?? [];
		} catch {
			if (!signal?.aborted) error = tr('requests.loadError');
		} finally {
			if (!signal?.aborted) loading = false;
		}
	}
	onMount(() => {
		const controller = new AbortController();
		void load(controller.signal);
		return () => controller.abort();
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
			const updated = await reviewMusicRequest(item.id, decision);
			requests = requests.map((entry) => (entry.id === item.id ? updated : entry));
			inbox.refresh();
			notice = approve ? tr('requests.approvedNotice') : tr('requests.rejectedNotice');
			await load();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('requests.updateError');
		} finally {
			busy = null;
		}
	}
</script>

<section class="mx-auto max-w-[1320px]" aria-labelledby="music-requests-heading">
	<div class="mb-4 flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 id="music-requests-heading" class="font-display text-3xl font-semibold text-ink">
				{admin ? tr('requests.title') : tr('requests.personalTitle')}
			</h1>
			<p class="mt-1 text-sm text-muted">
				{admin ? tr('requests.adminIntro') : tr('requests.userIntro')}
			</p>
		</div>
		<div class="flex flex-wrap gap-2">
			<button
				type="button"
				class="rounded-lg border border-line px-3 py-2 text-sm text-ink"
				onclick={() => void load()}
				disabled={loading || busy !== null}
			>
				{tr('requests.refresh')}
			</button>
			{#if !admin}<button
					type="button"
					class="rounded-lg bg-accent px-3 py-2 text-sm font-semibold text-accent-ink"
					onclick={() => (form = true)}
				>
					{tr('requests.request')}
				</button>{/if}
		</div>
	</div>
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
	{#if error}<p class="mb-3 text-sm text-danger" role="alert">{error}</p>{/if}
	{#if notice}<p class="mb-3 text-sm text-muted" role="status">{notice}</p>{/if}
	{#if loading}<p class="text-sm text-muted" role="status">{tr('requests.loading')}</p>
	{:else if rows.length === 0 && !error}<p
			class="rounded-panel border border-line bg-surface p-5 text-sm text-muted"
		>
			{admin ? tr('requests.adminEmpty') : tr('requests.userEmpty')}
		</p>
	{:else}
		<ul class="grid gap-2">
			{#each rows as item (item.id)}
				<li
					class="flex flex-wrap items-center justify-between gap-3 rounded-panel border border-line bg-surface p-4"
				>
					<div class="min-w-0 flex-1">
						<h2 class="font-semibold break-words text-ink">
							{musicRequestTitle(item.title, item.id)}
						</h2>
						{#if item.artist || item.album}<p class="text-sm text-muted">
								{[item.artist, item.album].filter(Boolean).join(' · ')}
							</p>{/if}
						{#if admin}<p class="mt-1 text-xs text-muted">
								{tr('requests.requestedBy', {
									user: item.requester_username || tr('requests.unknownUser')
								})}
							</p>{/if}
						<p class="mt-1 text-sm text-accent">{status[item.status]}</p>
					</div>
					{#if admin && item.status === 'pending'}
						<div class="flex flex-wrap gap-2">
							<button
								type="button"
								class="rounded-lg border border-line px-3 py-2 text-sm text-ink"
								disabled={busy !== null || loading}
								onclick={() => void decide(item, 'reject')}
							>
								{tr('requests.rejectAction')}
							</button>
							<button
								type="button"
								class="rounded-lg bg-accent px-3 py-2 text-sm font-semibold text-accent-ink"
								disabled={busy !== null || loading}
								onclick={() => void decide(item, 'approve')}
							>
								{tr('requests.approve')}
							</button>
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>
