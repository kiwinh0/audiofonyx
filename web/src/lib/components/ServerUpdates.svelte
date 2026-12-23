<script lang="ts">
	import { onMount } from 'svelte';
	import { ArrowUpRight, RefreshCw } from '@lucide/svelte';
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
	/** The sound at the foot of the card. */
	const bars = Array.from({ length: 72 }, (_, i) => ({
		height: 14 + 86 * Math.abs(Math.sin(i * 0.55 + 0.4) * Math.cos(i * 0.17 + 0.2)),
		delay: (i * 137) % 1400
	}));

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

<section class="updates" data-phase={phase} aria-labelledby="server-release-updates">
	<div class="hero">
		<div class="sound" aria-hidden="true">
			{#each bars as bar, i (i)}<i
					style:height={`${bar.height}%`}
					style:animation-delay={`-${bar.delay}ms`}
				></i>{/each}
		</div>
		<div class="mark"><UpdateMark playing={checking} /></div>
		<div class="text" aria-live="polite">
			<h2 id="server-release-updates">
				{#if phase === 'new'}
					{tr('updates.ready', { version: release?.version ?? '' })}
				{:else}
					<bdi>Audiofonyx {release?.current ?? '…'}</bdi>
				{/if}
			</h2>
			{#if phase === 'busy'}
				<p class="said">{tr('updates.checking')}</p>
			{:else if phase === 'fail'}
				<p class="said">{failure}</p>
			{:else if phase === 'new'}
				<p class="said">{tr('updates.have', { version: release?.current ?? '' })}</p>
				{#if notes.title}<p class="headline" lang="en" dir="auto">{notes.title}</p>{/if}
			{:else if phase === 'ok'}
				<p class="said">{tr('updates.upToDate')}</p>
				<p class="when">{tr('updates.lastChecked', { time: checkedAt })}</p>
			{:else if release && !release.configured}
				<p class="said">{tr('updates.unconfigured')}</p>
			{/if}
			{#if phase === 'new' && notes.kinds.length > 0}
				<div class="kinds">
					{#each notes.kinds as { id, items }, i (id)}
						<button type="button" data-kind={id} onclick={() => show(i)}>
							<b>{number.format(items.length)}</b>
							{tr(`updates.kind.${id}`)}
						</button>
					{/each}
				</div>
			{/if}
		</div>
		{#if release?.configured}
			<div class="acts">
				{#if release.version && !checking}
					<button type="button" class="act act--main" disabled={busy} onclick={() => show()}>
						{tr('updates.see')}
					</button>
				{/if}
				<button type="button" class="act" disabled={busy} onclick={() => void check()}>
					<span class={['turn', checking && 'turn--on']}>
						<RefreshCw size={15} aria-hidden="true" />
					</span>
					{tr('updates.check')}
				</button>
			</div>
		{/if}
	</div>
	{#if release?.configured}
		<div class="options">
			<label class="betas">
				<input
					type="checkbox"
					role="switch"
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
			<a
				class="history"
				href="https://github.com/kiwinh0/audiofonyx/releases"
				target="_blank"
				rel="external noopener"
			>
				{tr('updates.history')}
				<ArrowUpRight size={14} aria-hidden="true" />
			</a>
		</div>
		{#if betasError}<p class="betas-error" role="alert">{tr('updates.betasError')}</p>{/if}
	{/if}
</section>

{#if open && release}
	<UpdateDialog {release} {kind} onclose={() => (open = false)} />
{/if}

<style>
	.updates {
		--tone: var(--muted);
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: 1rem;
		background: var(--surface);
		transition: border-color 0.4s;
	}
	[data-phase='ok'] {
		--tone: var(--success);
	}
	[data-phase='busy'],
	[data-phase='new'] {
		--tone: var(--accent);
	}
	[data-phase='fail'] {
		--tone: var(--warning);
	}
	[data-phase='new'] {
		border-color: color-mix(in srgb, var(--tone) 55%, var(--line));
		box-shadow: 0 14px 44px -26px var(--tone);
	}
	.hero {
		position: relative;
		isolation: isolate;
		display: grid;
		min-height: 12rem;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 1rem 2.25rem;
		overflow: hidden;
		padding: 1.75rem 2.25rem;
	}
	.hero::before {
		position: absolute;
		inset: 0;
		z-index: -2;
		background: radial-gradient(
			34rem 20rem at var(--glow-x, 5.5rem) 45%,
			color-mix(in srgb, var(--tone) var(--glow, 9%), transparent),
			transparent
		);
		content: '';
	}
	:global([dir='rtl']) .hero {
		--glow-x: calc(100% - 5.5rem);
	}
	[data-phase='new'] .hero {
		--glow: 26%;
	}
	.sound {
		position: absolute;
		inset: auto 0 0;
		z-index: -1;
		display: flex;
		height: 4.5rem;
		align-items: flex-end;
		justify-content: space-between;
		mask: linear-gradient(transparent, #000);
		opacity: 0.1;
		transition: opacity 0.6s;
	}
	.sound i {
		width: 3px;
		border-radius: 3px 3px 0 0;
		background: var(--tone);
		transform-origin: bottom;
	}
	[data-phase='new'] .sound {
		opacity: 0.38;
	}
	[data-phase='busy'] .sound {
		opacity: 0.3;
	}
	[data-phase='new'] .sound i {
		animation: sound 1.9s ease-in-out infinite alternate;
	}
	[data-phase='busy'] .sound i {
		animation: sound 0.6s ease-in-out infinite alternate;
	}
	@keyframes sound {
		from {
			transform: scaleY(0.35);
		}
	}
	/* The bars of the mark are for the window: the card has its own. */
	.mark :global(.bars) {
		display: none;
	}
	.text {
		min-width: 0;
	}
	h2 {
		color: var(--ink);
		font-size: 1.5rem;
		font-weight: 680;
		letter-spacing: -0.028em;
		line-height: 1.25;
		overflow-wrap: anywhere;
	}
	.text p {
		margin-top: 0.4rem;
		color: var(--muted);
		font-size: 0.875rem;
		line-height: 1.5;
	}
	.text .said {
		display: flex;
		align-items: baseline;
		gap: 0.65rem;
	}
	.said::before {
		width: 0.45rem;
		height: 0.45rem;
		flex: none;
		border-radius: 50%;
		background: var(--tone);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--tone) 22%, transparent);
		content: '';
		translate: 0 -1px;
	}
	.text .when {
		margin-top: 0.15rem;
		font-size: 0.78rem;
	}
	.text .headline {
		color: var(--ink);
	}
	.kinds {
		display: flex;
		flex-wrap: wrap;
		gap: 0.45rem;
		margin-top: 0.8rem;
	}
	.kinds button {
		--kind: var(--accent);
		min-height: 2rem;
		padding: 0 0.75rem;
		border: 1px solid color-mix(in srgb, var(--kind) 45%, transparent);
		border-radius: 999px;
		background: color-mix(in srgb, var(--kind) 12%, var(--surface));
		color: var(--ink);
		font-size: 0.78rem;
		transition:
			background-color 0.2s,
			translate 0.2s;
	}
	.kinds button:hover {
		background: color-mix(in srgb, var(--kind) 24%, var(--surface));
		translate: 0 -1px;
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
	.acts {
		display: grid;
		gap: 0.55rem;
	}
	.act {
		display: inline-flex;
		min-height: 2.75rem;
		align-items: center;
		justify-content: center;
		gap: 0.5rem;
		padding: 0.5rem 1.1rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.65rem;
		background: var(--surface);
		color: var(--ink);
		font-size: 0.875rem;
		font-weight: 600;
		transition:
			border-color 0.2s,
			background-color 0.2s,
			translate 0.2s;
	}
	.act:hover:not(:disabled) {
		border-color: var(--accent);
		translate: 0 -1px;
	}
	.act:disabled {
		opacity: 0.55;
	}
	.act--main {
		border-color: var(--accent);
		background: var(--accent);
		box-shadow: 0 10px 26px -12px var(--accent);
		color: var(--accent-ink);
	}
	.act--main:hover:not(:disabled) {
		background: var(--accent-strong);
	}
	.turn {
		display: grid;
	}
	.turn--on {
		animation: turn 0.9s linear infinite;
	}
	@keyframes turn {
		to {
			rotate: 1turn;
		}
	}
	.options {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem 1.5rem;
		padding: 0.95rem 2.25rem;
		border-top: 1px solid var(--line);
	}
	.betas {
		display: flex;
		align-items: center;
		gap: 0.85rem;
		color: var(--ink);
		font-size: 0.875rem;
	}
	.betas input {
		position: relative;
		width: 2.4rem;
		height: 1.4rem;
		flex: none;
		appearance: none;
		border-radius: 999px;
		background: var(--line-strong);
		transition: background-color 0.25s;
	}
	.betas input::before {
		position: absolute;
		inset-block-start: 0.2rem;
		inset-inline-start: 0.2rem;
		width: 1rem;
		height: 1rem;
		border-radius: 50%;
		background: var(--surface);
		content: '';
		transition: inset-inline-start 0.25s cubic-bezier(0.16, 1, 0.3, 1);
	}
	.betas input:checked {
		background: var(--accent);
	}
	.betas input:checked::before {
		inset-inline-start: 1.2rem;
	}
	.betas input:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.betas small {
		display: block;
		color: var(--muted);
		font-size: 0.8rem;
	}
	.history {
		display: inline-flex;
		min-height: 2.25rem;
		flex: none;
		align-items: center;
		gap: 0.3rem;
		color: var(--accent);
		font-size: 0.8rem;
		font-weight: 600;
	}
	.history:hover {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.betas-error {
		padding: 0 2.25rem 0.9rem;
		color: var(--danger);
		font-size: 0.875rem;
	}
	@media (max-width: 760px) {
		.hero {
			--glow-x: 50% !important;
			grid-template-columns: minmax(0, 1fr);
			justify-items: center;
			padding: 1.75rem 1.25rem 1.5rem;
			text-align: center;
		}
		.text .said,
		.kinds {
			justify-content: center;
		}
		.acts {
			width: 100%;
		}
		.options {
			flex-wrap: wrap;
			padding-inline: 1.25rem;
		}
		.betas-error {
			padding-inline: 1.25rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.updates .sound i,
		.turn--on {
			animation: none;
		}
	}
</style>
