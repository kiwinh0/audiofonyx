<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { tr } from '#lib/i18n.svelte.js';
	import { getUpdateStatus, requestManagedApply, runReleaseUpdate, type UpdateStatus } from '#lib/api/client.js';

	let releaseState = $state<UpdateStatus>();
	let busy = $state(false);
	let problem = $state(false);
	let applyProblem = $state(false);
	let checked = $state(false);
	let prepared = $state(false);
	let cancellation: AbortController | undefined;

	onMount(() => {
		const controller = new AbortController();
		void getUpdateStatus(controller.signal).then(result => releaseState = result).catch(() => {
			if (!controller.signal.aborted) problem = true;
		});
		return () => { controller.abort(); cancellation?.abort(); };
	});

	async function update(stage: boolean) {
		const controller = new AbortController();
		cancellation = controller;
		busy = true;
		problem = false;
		try {
			const result = await runReleaseUpdate(stage, controller.signal);
			if (controller.signal.aborted) return;
			releaseState = result;
			checked = true;
			prepared = !!result.staged_file;
		} catch {
			if (!controller.signal.aborted) problem = true;
		} finally { if (!controller.signal.aborted) busy = false; }
	}
	async function apply() {
		const version = releaseState?.version;
		if (busy || !releaseState?.can_apply || !releaseState.staged_file || !version || releaseState.queued_version) return;
		busy = true;
		applyProblem = false;
		try {
			const approved = await askConfirm({
				title: tr('updates.apply'),
				message: tr('updates.applyConfirm', { version }),
				confirmLabel: tr('updates.apply')
			});
			if (!approved) return;
			const controller = new AbortController();
			cancellation = controller;
			try {
				const result = await requestManagedApply(version, controller.signal);
				if (!controller.signal.aborted) releaseState = result;
			} catch {
				if (!controller.signal.aborted) applyProblem = true;
			}
		} finally { busy = false; }
	}

</script>

<section class="rounded-panel border border-line bg-surface p-4" aria-labelledby="server-release-updates">
	<h2 id="server-release-updates" class="font-display text-lg font-semibold text-ink">{tr('updates.heading')}</h2>
	<p class="mt-1 text-sm text-muted">{tr('updates.description')}</p>
	{#if releaseState?.queued_version}<p class="mt-2 text-sm text-ink" role="status">{tr('updates.queued', { version: releaseState.queued_version })}</p>{/if}
	{#if releaseState?.configured}
		<div class="mt-3 flex flex-wrap items-center gap-2">
			<button class="min-h-10 rounded-lg border border-line px-3 text-sm text-ink disabled:opacity-50" type="button" disabled={busy} onclick={() => void update(false)}>{tr(busy ? 'updates.checking' : 'updates.check')}</button>
			{#if releaseState.version && releaseState.can_stage && !prepared}
				<button class="min-h-10 rounded-lg bg-accent px-3 text-sm font-medium text-accent-ink disabled:opacity-50" type="button" disabled={busy} onclick={() => void update(true)}>{tr('updates.stage')}</button>
			{/if}
			{#if releaseState.can_apply && releaseState.staged_file && !releaseState.queued_version}
				<button class="min-h-10 rounded-lg border border-line px-3 text-sm text-ink disabled:opacity-50" type="button" disabled={busy} onclick={() => void apply()}>{tr('updates.apply')}</button>
			{/if}
			{#if releaseState.release_url && releaseState.version}
				<a class="min-h-10 content-center px-2 text-sm text-accent underline" href={releaseState.release_url} target="_blank" rel="noopener noreferrer">{tr('updates.viewRelease', { version: releaseState.version })}</a>
			{/if}
		</div>
		{#if !releaseState.can_stage}<p class="mt-2 text-sm text-muted">{tr('updates.external')}</p>{/if}
		{#if checked && !releaseState.version}<p class="mt-2 text-sm text-muted" role="status">{tr('updates.none')}</p>{/if}
		{#if prepared}<p class="mt-2 text-sm text-ink" role="status">{tr('updates.prepared')}</p>{/if}
	{:else if releaseState}
		<p class="mt-3 text-sm text-muted">{tr('updates.unconfigured')}</p>
	{/if}
	{#if applyProblem}<p class="mt-2 text-sm text-danger" role="alert">{tr('updates.applyProblem')}</p>{/if}
	{#if problem}<p class="mt-2 text-sm text-danger" role="alert">{tr('updates.error')}</p>{/if}
</section>
