<script lang="ts">
	import { onMount } from 'svelte';
	import { ArrowUpRight, RefreshCw } from '@lucide/svelte';
	import HeroCard from '#lib/components/HeroCard.svelte';
	import UpdateDialog from '#lib/components/UpdateDialog.svelte';
	import UpdateMark from '#lib/components/UpdateMark.svelte';
	import {
		ApiError,
		getUpdateStatus,
		runReleaseUpdate,
		setUpdateBetas,
		type UpdateStatus
	} from '#lib/api/client.js';
	import { formatLocalDate, locale, tr } from '#lib/i18n.svelte.js';
	import { useInboxSummary } from '#lib/notifications.js';
	import { parseReleaseNotes } from '#lib/release-notes.js';

	const inbox = useInboxSummary();
	let release = $state<UpdateStatus>();
	let checking = $state(false);
	let failure = $state('');
	let savingBetas = $state(false);
	let betasError = $state(false);
	let open = $state(false);
	/** The kind of change the window opens on, or none for its first view. */
	let kind = $state<number>();
	const controller = new AbortController();
	const busy = $derived(checking || savingBetas);
	const notes = $derived(parseReleaseNotes(release?.notes));
	const number = $derived(new Intl.NumberFormat(locale.language));
	const checkedAt = $derived(
		release?.checked_at
			? formatLocalDate(new Date(release.checked_at), { dateStyle: 'medium', timeStyle: 'short' })
			: ''
	);
	const phase = $derived(
		checking
			? 'busy'
			: failure
				? 'fail'
				: release?.version
					? 'new'
					: release?.checked_at
						? 'ok'
						: 'unknown'
	);
	const title = $derived(
		phase === 'new'
			? tr('updates.ready', { version: release?.version ?? '' })
			: `Audiofonyx ${release?.current ?? ''}`.trim()
	);
	const said = $derived.by(() => {
		if (phase === 'busy') return tr('updates.checking');
		if (phase === 'fail') return failure;
		if (phase === 'new') return tr('updates.have', { version: release?.current ?? '' });
		if (phase === 'ok') return tr('updates.upToDate');
		return release && !release.configured ? tr('updates.unconfigured') : '';
	});
	const tones = { new: 'new', busy: 'busy', fail: 'warn', ok: 'ok', unknown: 'rest' } as const;

	onMount(() => {
		getUpdateStatus(controller.signal)
			.then((result) => {
				release = result;
				// The page was loaded again while the server was changing.
				open = !!result.can_install && !!result.queued_version;
				if (result.configured && !result.version && !result.checked_at && !open) void check();
			})
			.catch(() => {
				if (!controller.signal.aborted) failure = tr('updates.checkFailed');
			});
		return () => controller.abort();
	});

	async function check() {
		checking = true;
		failure = '';
		try {
			release = await runReleaseUpdate(false, controller.signal);
			inbox.refresh();
		} catch (cause) {
			if (controller.signal.aborted) return;
			failure =
				cause instanceof ApiError &&
				['updates_verification_failed', 'updates_busy'].includes(cause.code)
					? cause.message
					: tr('updates.checkFailed');
		} finally {
			checking = false;
		}
	}

	function show(tab?: number) {
		kind = tab;
		open = true;
	}

	async function changeBetas(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		savingBetas = true;
		betasError = false;
		try {
			// What was found with the other choice is no longer on offer.
			release = await setUpdateBetas(input.checked, controller.signal);
			void check();
		} catch {
			if (controller.signal.aborted) return;
			input.checked = release?.betas ?? false;
			betasError = true;
		} finally {
			savingBetas = false;
		}
	}
</script>

{#snippet mark()}
	<div class="mark"><UpdateMark playing={checking} /></div>
{/snippet}

{#snippet actions()}
	{#if release?.version && !checking}
		<button type="button" class="ui-button ui-button--main" disabled={busy} onclick={() => show()}>
			{tr('updates.see')}
		</button>
	{/if}
	<button type="button" class="ui-button" disabled={busy} onclick={() => void check()}>
		<span class:motion-safe:animate-spin={checking}>
			<RefreshCw size={15} aria-hidden="true" />
		</span>
		{tr('updates.check')}
	</button>
{/snippet}

{#snippet foot()}
	<label>
		<input
			type="checkbox"
			role="switch"
			class="ui-switch"
			aria-describedby="beta-channel-help"
			checked={release?.betas}
			disabled={busy}
			onchange={(event) => void changeBetas(event)}
		/>
		<span>
			<b>{tr('updates.betas')}</b>
			<small
				id="beta-channel-help"
				class={{ failed: betasError }}
				role={betasError ? 'alert' : undefined}
			>
				{tr(betasError ? 'updates.betasError' : 'updates.betasHelp')}
			</small>
		</span>
	</label>
	<a
		class="ui-link"
		href="https://github.com/kiwinh0/audiofonyx/releases"
		target="_blank"
		rel="external noopener"
	>
		{tr('updates.history')}
		<ArrowUpRight class="inline" size={14} aria-hidden="true" />
	</a>
{/snippet}

<HeroCard
	tone={tones[phase]}
	{title}
	{said}
	{mark}
	actions={release?.configured || (!release && failure) ? actions : undefined}
	foot={release?.configured ? foot : undefined}
>
	{#if phase === 'new'}
		{#if notes.title}<p class="headline" lang="en" dir="auto">{notes.title}</p>{/if}
		{#if notes.kinds.length > 0}
			<div class="kinds">
				{#each notes.kinds as { id, items }, i (id)}
					<button type="button" data-kind={id} onclick={() => show(i)}>
						<b>{number.format(items.length)}</b>
						{tr(`updates.kind.${id}`)}
					</button>
				{/each}
			</div>
		{/if}
	{:else if phase === 'ok'}
		<p>{tr('updates.lastChecked', { time: checkedAt })}</p>
	{/if}
</HeroCard>

{#if open && release}
	<UpdateDialog {release} {kind} onclose={() => (open = false)} />
{/if}

<style>
	/* The bars of the mark are for the window: the card has its own. */
	.mark :global(.bars) {
		display: none;
	}
	p.headline {
		color: var(--ink);
	}
	.failed {
		color: var(--danger);
	}
	.kinds {
		display: flex;
		flex-wrap: wrap;
		gap: 0.45rem;
		margin-top: 0.8rem;
	}
	.kinds button {
		--kind: var(--native-mint);
		min-height: 2rem;
		padding: 0 0.75rem;
		border: 1px solid color-mix(in srgb, var(--kind) 42%, transparent);
		border-radius: 0.5625rem;
		background: color-mix(in srgb, var(--kind) 12%, var(--surface));
		color: var(--ink);
		font-size: 0.78rem;
		transition: background-color 0.2s;
	}
	.kinds button:hover {
		background: color-mix(in srgb, var(--kind) 24%, var(--surface));
	}
	.kinds button:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.kinds [data-kind='changed'] {
		--kind: var(--warning);
	}
	.kinds [data-kind='fixed'] {
		--kind: var(--success);
	}
	.kinds [data-kind='security'] {
		--kind: var(--danger);
	}
	.kinds [data-kind='removed'] {
		--kind: var(--muted);
	}
	@container (max-width: 760px) {
		.kinds {
			justify-content: center;
		}
	}
</style>
