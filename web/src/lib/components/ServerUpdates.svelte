<script lang="ts">
	import { onMount } from 'svelte';
	import UpdateDialog from '#lib/components/UpdateDialog.svelte';
	import UpdateMark from '#lib/components/UpdateMark.svelte';
	import {
		ApiError,
		getUpdateStatus,
		runReleaseUpdate,
		setUpdateBetas,
		type UpdateStatus
	} from '#lib/api/client.js';
	import { tr } from '#lib/i18n.svelte.js';
	import { parseReleaseNotes } from '#lib/release-notes.js';

	let release = $state<UpdateStatus>();
	let checking = $state(false);
	let checked = $state(false);
	let failure = $state('');
	let savingBetas = $state(false);
	let betasError = $state(false);
	let open = $state(false);
	const controller = new AbortController();
	const busy = $derived(checking || savingBetas);
	const headline = $derived(parseReleaseNotes(release?.notes).title);

	onMount(() => {
		getUpdateStatus(controller.signal)
			.then((result) => {
				release = result;
				// The page was loaded again while the server was changing.
				open = !!result.can_install && !!result.queued_version;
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
			checked = true;
		} catch (cause) {
			if (controller.signal.aborted) return;
			// Not knowing is never "up to date".
			checked = false;
			failure =
				cause instanceof ApiError &&
				['updates_verification_failed', 'updates_busy'].includes(cause.code)
					? cause.message
					: tr('updates.checkFailed');
		} finally {
			checking = false;
		}
	}

	async function changeBetas(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		savingBetas = true;
		betasError = false;
		try {
			// What was found with the other choice is no longer on offer.
			release = await setUpdateBetas(input.checked, controller.signal);
			checked = false;
			failure = '';
		} catch {
			if (controller.signal.aborted) return;
			input.checked = release?.betas ?? false;
			betasError = true;
		} finally {
			savingBetas = false;
		}
	}
</script>

<section class="updates" aria-labelledby="server-release-updates">
	<div class="hero">
		<div class="mark">
			<UpdateMark lit={release?.version && !checking ? 1 : 0} playing={checking} />
		</div>
		<div class="text" aria-live="polite">
			<h2 id="server-release-updates">
				{#if release?.version && !checking}
					{tr('updates.ready', { version: release.version })}
				{:else}
					<bdi>Audiofonyx {release?.current ?? '…'}</bdi>
				{/if}
			</h2>
			{#if checking}
				<p>{tr('updates.checking')}</p>
			{:else if failure}
				<p class="failure">{failure}</p>
			{:else if release?.version}
				<p>{tr('updates.have', { version: release.current })}</p>
				{#if headline}<p class="headline" lang="en" dir="auto">{headline}</p>{/if}
			{:else if release && !release.configured}
				<p>{tr('updates.unconfigured')}</p>
			{:else if checked}
				<p>{tr('updates.upToDate')}</p>
			{/if}
		</div>
		{#if release?.configured}
			{#if release.version && !checking}
				<button type="button" class="act act--main" disabled={busy} onclick={() => (open = true)}>
					{tr('updates.see')}
				</button>
			{:else}
				<button type="button" class="act" disabled={busy} onclick={() => void check()}>
					{tr('updates.check')}
				</button>
			{/if}
		{/if}
	</div>
	{#if release?.configured}
		<label class="betas">
			<input
				type="checkbox"
				aria-describedby="beta-channel-help"
				checked={release.betas}
				disabled={busy}
				onchange={(event) => void changeBetas(event)}
			/>
			<span>
				{tr('updates.betas')}
				<small id="beta-channel-help">{tr('updates.betasHelp')}</small>
			</span>
		</label>
		{#if betasError}<p class="betas-error" role="alert">{tr('updates.betasError')}</p>{/if}
	{/if}
</section>

{#if open && release}
	<UpdateDialog {release} onclose={() => (open = false)} />
{/if}

<style>
	.updates {
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: 1rem;
		background: var(--surface);
	}
	.hero {
		position: relative;
		display: grid;
		min-height: 10.5rem;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.75rem 1.75rem;
		overflow: hidden;
		padding: 1.25rem 1.75rem;
	}
	.mark {
		pointer-events: none;
	}
	/* The bars stop where the words begin. */
	.mark :global(svg) {
		mask: linear-gradient(90deg, #000 64%, transparent 67%);
	}
	:global([dir='rtl']) .mark :global(svg) {
		scale: -1 1;
	}
	.text {
		position: relative;
		min-width: 0;
	}
	h2 {
		color: var(--ink);
		font-size: 1.4rem;
		font-weight: 650;
		letter-spacing: -0.025em;
		line-height: 1.25;
		overflow-wrap: anywhere;
	}
	.text p {
		margin-top: 0.3rem;
		color: var(--muted);
		font-size: 0.875rem;
		line-height: 1.5;
	}
	.text .headline {
		color: var(--ink);
	}
	.text .failure,
	.betas-error {
		color: var(--danger);
	}
	.act {
		position: relative;
		min-height: 2.75rem;
		padding: 0.5rem 1.1rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.65rem;
		background: var(--surface);
		color: var(--ink);
		font-size: 0.875rem;
		font-weight: 600;
	}
	.act:hover {
		border-color: var(--accent);
	}
	.act:disabled {
		opacity: 0.55;
	}
	.act--main {
		border-color: var(--accent);
		background: var(--accent);
		color: var(--accent-ink);
	}
	.act--main:hover {
		background: var(--accent-strong);
	}
	.betas {
		display: flex;
		align-items: flex-start;
		gap: 0.7rem;
		padding: 0.9rem 1.75rem;
		border-top: 1px solid var(--line);
		color: var(--ink);
		font-size: 0.875rem;
	}
	.betas input {
		width: 1.1rem;
		height: 1.1rem;
		margin-top: 0.1rem;
		accent-color: var(--accent);
	}
	.betas small {
		display: block;
		color: var(--muted);
		font-size: 0.8rem;
	}
	.betas-error {
		padding: 0 1.75rem 0.9rem;
		font-size: 0.875rem;
	}
	@media (max-width: 640px) {
		.hero {
			grid-template-columns: minmax(0, 1fr);
			justify-items: center;
			padding: 1.5rem 1.25rem 1.25rem;
			text-align: center;
		}
		.mark :global(svg) {
			mask: none;
		}
		.act {
			width: 100%;
			margin-top: 0.35rem;
		}
		.betas {
			padding-inline: 1.25rem;
		}
	}
</style>
