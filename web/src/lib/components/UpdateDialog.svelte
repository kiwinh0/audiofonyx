<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { fly } from 'svelte/transition';
	import { prefersReducedMotion } from 'svelte/motion';
	import { ArrowLeft, Check, ChevronRight, Copy, X } from '@lucide/svelte';
	import UpdateMark from '#lib/components/UpdateMark.svelte';
	import {
		ApiError,
		getSystemInfo,
		getUpdateStatus,
		installRelease,
		runReleaseUpdate,
		type UpdateStatus
	} from '#lib/api/client.js';
	import { locale, tr } from '#lib/i18n.svelte.js';
	import { parseReleaseNotes } from '#lib/release-notes.js';
	import { confirmInstalledUpdate, waitForUpdatePoll } from '#lib/update-confirmation.js';
	import { updateOutcome, updateSteps, versionRoll } from '#lib/update-steps.js';

	let {
		release,
		kind: opened,
		onclose
	}: { release: UpdateStatus; kind?: number; onclose: () => void } = $props();

	const restart = updateSteps.length - 1;
	/** Long enough to read what a quick step was. */
	const stepTime = 700;
	/** How long "you now have it" stays before the page loads again. */
	const reloadDelay = 2700;

	let dialog: HTMLDialogElement;
	let heading = $state<HTMLElement>();
	// svelte-ignore state_referenced_locally
	let phase = $state<'new' | 'notes' | 'run' | 'done' | 'failed'>(
		opened === undefined ? 'new' : 'notes'
	);
	// svelte-ignore state_referenced_locally
	let kind = $state(opened ?? 0);
	/** Where the server is, and where the reader has been told it is. */
	let reached = $state(0);
	let shown = $state(0);
	let failure = $state('');
	/** Whether the version there was is known to be still running. */
	let unchanged = $state(true);
	let copied = $state(false);
	// The page can be opened again halfway, when only the version awaited is known.
	// svelte-ignore state_referenced_locally
	let version = $state(release.version ?? release.queued_version ?? '');
	const controller = new AbortController();
	const signal = controller.signal;

	const number = $derived(new Intl.NumberFormat(locale.language));
	const busy = $derived(phase === 'run' || phase === 'done');
	const notes = $derived(parseReleaseNotes(release.notes));
	const changes = $derived(notes.kinds.reduce((sum, { items }) => sum + items.length, 0));
	/** Servers from before beta 6, or run by hand, update with the installer. */
	const roll = $derived(versionRoll(tr('updates.done', { version }), release.current, version));
	const motion = $derived(prefersReducedMotion.current ? 0 : 1);
	const needsInstaller = $derived(release.launcher_outdated || release.can_stage);
	const command = $derived(
		release.can_install
			? ''
			: needsInstaller
				? 'curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash'
				: 'docker compose pull && docker compose up -d'
	);

	onMount(() => {
		dialog.showModal();
		if (release.can_install && release.queued_version) {
			reached = shown = restart;
			phase = 'run';
			void waitForRestart();
		}
		return () => controller.abort();
	});

	async function show(next: typeof phase) {
		phase = next;
		await tick();
		heading?.focus({ preventScroll: true });
	}

	/** Follows the server from step to step while a request waits for its answer. */
	async function follow(request: AbortSignal) {
		while (!request.aborted) {
			await waitForUpdatePoll(300, request);
			const status = request.aborted ? null : await getUpdateStatus(request).catch(() => null);
			reached = Math.max(
				reached,
				updateSteps.findIndex((step) => step === status?.step)
			);
		}
	}

	async function pace() {
		while (phase === 'run' && !signal.aborted) {
			await waitForUpdatePoll(stepTime, signal);
			if (shown < reached) shown++;
		}
	}

	async function start() {
		reached = shown = 0;
		failure = '';
		await show('run');
		void pace();
		const request = new AbortController();
		const stop = () => request.abort();
		signal.addEventListener('abort', stop, { once: true });
		void follow(request.signal);
		let installing = false;
		try {
			const staged = await runReleaseUpdate(true, signal);
			if (!staged.version) throw new Error('nothing to install');
			version = staged.version;
			reached = Math.max(reached, 2);
			installing = true;
			await installRelease(version, signal);
		} catch (cause) {
			if (signal.aborted) return;
			if (updateOutcome(cause, installing) === 'failed') {
				stop();
				await fail(cause instanceof ApiError ? cause.message : tr('updates.checkFailed'), true);
				return;
			}
		} finally {
			stop();
			signal.removeEventListener('abort', stop);
		}
		reached = restart;
		await waitForRestart();
	}

	async function waitForRestart() {
		const result = await confirmInstalledUpdate(version, getSystemInfo, signal);
		if (result === 'cancelled') return;
		if (result === 'uncertain') {
			await fail(tr('updates.restartTimeout'), false);
			return;
		}
		while (shown < restart && !signal.aborted) await waitForUpdatePoll(100, signal);
		await waitForUpdatePoll(stepTime, signal);
		if (signal.aborted) return;
		await show('done');
		await waitForUpdatePoll(reloadDelay, signal);
		if (!signal.aborted) window.location.reload();
	}

	async function fail(message: string, still: boolean) {
		failure = message;
		unchanged = still;
		await show('failed');
	}

	async function copy() {
		try {
			await navigator.clipboard.writeText(command);
			copied = true;
			await waitForUpdatePoll(1600, signal);
			copied = false;
		} catch {
			// The command can still be selected and copied by hand.
		}
	}

	function closed() {
		// A browser asks before closing only once. An update cannot be left halfway.
		if (busy && !signal.aborted) dialog.showModal();
		else onclose();
	}
</script>

{#snippet foot()}
	<div class="foot">
		{#if command}
			<div class="command" dir="ltr">
				<code>{command}</code>
				{#if window.isSecureContext}
					<button
						type="button"
						aria-label={tr(copied ? 'updates.copied' : 'updates.copy')}
						onclick={() => void copy()}
					>
						{#if copied}<Check size={16} />{:else}<Copy size={16} />{/if}
					</button>
				{/if}
			</div>
			<p>
				{needsInstaller ? tr('updates.launcherOutdated', { version }) : tr('updates.outside')}
			</p>
		{:else}
			<button type="button" class="main" onclick={() => void start()}>
				{tr('updates.install')}
			</button>
			<p>{tr('updates.backupFirst')}</p>
		{/if}
	</div>
{/snippet}

<dialog
	bind:this={dialog}
	aria-labelledby="update-title"
	data-phase={phase}
	onkeydown={(event) => {
		if (busy && event.key === 'Escape') event.preventDefault();
	}}
	oncancel={(event) => {
		if (busy) event.preventDefault();
	}}
	onclose={closed}
	onclick={(event) => {
		if (event.target === dialog && !busy) dialog.close();
	}}
>
	<div class="stage">
		<div class="mark">
			<UpdateMark
				lit={phase === 'run' ? (shown + 1) / updateSteps.length : phase === 'failed' ? 0 : 1}
				playing={phase === 'run'}
			/>
		</div>

		{#if phase === 'notes'}
			<button
				type="button"
				class="corner corner--back"
				aria-label={tr('updates.back')}
				onclick={() => void show('new')}
			>
				<ArrowLeft size={18} />
			</button>
		{/if}
		{#if !busy}
			<button
				type="button"
				class="corner corner--close"
				aria-label={tr('shared.close')}
				onclick={() => dialog.close()}
			>
				<X size={18} />
			</button>
		{/if}

		{#if phase === 'new'}
			<div class="view view--new">
				<h3 bind:this={heading} id="update-title" tabindex="-1"><bdi>Audiofonyx {version}</bdi></h3>
				<p class="sub">{tr('updates.have', { version: release.current })}</p>
				{#if notes.title}
					<p class="what" lang="en" dir="auto">{notes.title}</p>
				{:else if changes > 0}
					<p class="what">{tr('updates.changes', { count: number.format(changes) })}</p>
				{/if}
				{#if notes.kinds.length > 0}
					<div class="kinds">
						{#each notes.kinds as { id, items }, i (id)}
							<button
								type="button"
								onclick={() => {
									kind = i;
									void show('notes');
								}}
							>
								<b>{number.format(items.length)}</b>
								<span><i data-kind={id} aria-hidden="true"></i>{tr(`updates.kind.${id}`)}</span>
							</button>
						{/each}
					</div>
				{/if}
				<!-- With a command at the foot there is only room for one of the two. -->
				{#if release.release_url && !(command && notes.kinds.length > 0)}
					<a
						class={['page', notes.kinds.length > 0 && 'page--small']}
						href={release.release_url}
						target="_blank"
						rel="external noopener"
					>
						{tr('updates.viewRelease', { version })}
						<ChevronRight size={16} />
					</a>
				{/if}
			</div>
			{@render foot()}
		{:else if phase === 'notes'}
			<div class="view view--notes">
				<h3 bind:this={heading} id="update-title" tabindex="-1">
					{tr('updates.whatsNew', { version })}
				</h3>
				<div class="tabs" role="group" aria-labelledby="update-title">
					{#each notes.kinds as { id, items }, i (id)}
						<button
							type="button"
							data-kind={id}
							aria-pressed={i === kind}
							onclick={() => (kind = i)}
						>
							{tr(`updates.kind.${id}`)} <small>{number.format(items.length)}</small>
						</button>
					{/each}
				</div>
				{#key kind}
					<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
					<ul lang="en" dir="ltr" tabindex="0">
						{#each notes.kinds[kind].items as item, i (i)}
							<li style:--i={Math.min(i, 8)}>{item}</li>
						{/each}
					</ul>
				{/key}
			</div>
			{@render foot()}
		{:else if phase === 'run'}
			<div class="view view--run" aria-busy="true">
				<h3 bind:this={heading} id="update-title" class="sr-only" tabindex="-1">
					{tr('updates.heading')}
				</h3>
				<div class="phrase" aria-live="polite">
					{#key shown}
						<span
							in:fly={{ y: 14, duration: motion * 380, delay: motion * 170 }}
							out:fly={{ y: -10, duration: motion * 170 }}
						>
							{tr(`updates.step.${updateSteps[shown]}`)}
						</span>
					{/key}
				</div>
				<p class="sub">
					{tr('updates.stepOf', {
						step: number.format(shown + 1),
						total: number.format(updateSteps.length)
					})}
				</p>
				<div class="track" aria-hidden="true">
					{#each updateSteps as step, i (step)}
						<span class={{ past: i < shown, now: i === shown }}></span>
					{/each}
				</div>
				<p class="keep">{tr('updates.keepOpen')}</p>
			</div>
		{:else if phase === 'done'}
			<div class="view view--done">
				<h3
					bind:this={heading}
					id="update-title"
					tabindex="-1"
					aria-label={tr('updates.done', { version })}
				>
					{#if roll}{roll.before}<bdi dir="ltr">
							{roll.same}<span class="roll"><span>{roll.old}</span><span>{roll.next}</span></span>
						</bdi>{roll.after}{:else}{tr('updates.done', { version })}{/if}
				</h3>
				<p class="sub">{tr('updates.reloading')}</p>
				<div class="load" style:--time={`${reloadDelay}ms`}></div>
			</div>
		{:else}
			<div class="view view--failed">
				<h3 bind:this={heading} id="update-title" tabindex="-1">{tr('updates.failed')}</h3>
				<p class="why" role="alert">{failure}</p>
				{#if unchanged}
					<p class="still">{tr('updates.stillOn', { version: release.current })}</p>
				{/if}
			</div>
			<div class="foot">
				<button
					type="button"
					class="main"
					onclick={() => (unchanged ? void start() : window.location.reload())}
				>
					{tr('library.retry')}
				</button>
			</div>
		{/if}
	</div>
</dialog>

<style>
	/* One size in every view: what changes happens inside. */
	dialog {
		width: min(27rem, calc(100vw - 1.5rem));
		height: min(33rem, calc(100dvh - 1.5rem));
		max-width: none;
		max-height: none;
		margin: auto;
		padding: 0;
		overflow: hidden auto;
		border: 1px solid var(--line-strong);
		border-radius: 1.5rem;
		background: linear-gradient(var(--surface-raised), var(--surface) 60%);
		box-shadow: 0 30px 80px -30px var(--shadow);
		color: var(--ink);
	}
	dialog[open] {
		animation: open 0.6s cubic-bezier(0.16, 1, 0.3, 1);
	}
	dialog::backdrop {
		background: rgb(0 0 0 / 0.55);
		backdrop-filter: blur(4px);
	}
	@keyframes open {
		from {
			opacity: 0;
			transform: translateY(16px) scale(0.97);
		}
	}
	.stage {
		position: relative;
		height: calc(33rem - 2px);
		overflow: hidden;
		text-align: center;
	}
	.stage::before {
		position: absolute;
		inset: 0;
		background: radial-gradient(
			17rem 15rem at 50% var(--glow-y, 5.75rem),
			color-mix(in srgb, var(--glow, var(--accent)) 24%, transparent),
			transparent
		);
		content: '';
		transition: opacity 0.4s;
	}
	:is([data-phase='run'], [data-phase='done']) .stage {
		--glow-y: 11.25rem;
	}
	[data-phase='done'] .stage {
		--glow: var(--success);
	}
	[data-phase='failed'] .stage {
		--glow: var(--danger);
	}
	[data-phase='notes'] .stage::before {
		opacity: 0;
	}
	.mark {
		position: absolute;
		top: 2.75rem;
		left: calc(50% - 48px);
		pointer-events: none;
		transition:
			transform 0.85s cubic-bezier(0.16, 1, 0.3, 1),
			opacity 0.3s;
	}
	[data-phase='run'] .mark,
	[data-phase='done'] .mark {
		transform: translateY(5.5rem) scale(1.4);
	}
	[data-phase='done'] .mark {
		--mark-tone: var(--success);
	}
	[data-phase='done'] .mark :global(line) {
		animation: cheer 0.7s var(--delay) ease-out;
	}
	[data-phase='done'] .mark :global(.ring) {
		animation: ring 1.3s 0.2s ease-out 2;
	}
	@keyframes cheer {
		35% {
			transform: scaleY(1.9);
		}
	}
	@keyframes ring {
		from {
			opacity: 0.8;
		}
		to {
			opacity: 0;
			transform: scale(2.6);
		}
	}
	[data-phase='failed'] .mark {
		--mark-tone: var(--danger);
		--logo-tone: var(--danger);
		transform: translateY(1rem);
	}
	[data-phase='notes'] .mark {
		opacity: 0;
		transform: translateY(-1rem) scale(0.8);
	}
	.corner {
		position: absolute;
		top: 0.85rem;
		z-index: 2;
		display: grid;
		width: 2.4rem;
		height: 2.4rem;
		place-items: center;
		border-radius: 999px;
		color: var(--muted);
		transition:
			background-color 0.2s,
			rotate 0.35s;
	}
	.corner--close:hover {
		rotate: 90deg;
	}
	.corner:hover {
		background: color-mix(in srgb, var(--ink) 8%, transparent);
		color: var(--ink);
	}
	.corner--close {
		inset-inline-end: 0.85rem;
	}
	.corner--back {
		inset-inline-start: 0.85rem;
	}
	.view {
		position: absolute;
		inset: 0;
		padding: 0 2rem;
	}
	.view > * {
		animation: rise 0.5s cubic-bezier(0.16, 1, 0.3, 1) backwards;
	}
	.view > :nth-child(2) {
		animation-delay: 0.07s;
	}
	.view > :nth-child(3) {
		animation-delay: 0.14s;
	}
	.view > :nth-child(n + 4) {
		animation-delay: 0.21s;
	}
	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(10px);
		}
	}
	h3 {
		font-size: 1.45rem;
		font-weight: 680;
		letter-spacing: -0.028em;
		line-height: 1.25;
		overflow-wrap: anywhere;
	}
	h3:focus {
		outline: none;
	}
	.sub {
		margin-top: 0.3rem;
		color: var(--muted);
		font-size: 0.85rem;
	}
	.view--new {
		padding-top: 10rem;
	}
	.what {
		display: -webkit-box;
		max-width: 38ch;
		margin: 1.1rem auto 0;
		overflow: hidden;
		font-size: 0.92rem;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		line-height: 1.5;
		text-wrap: balance;
	}
	.kinds {
		display: grid;
		grid-auto-columns: minmax(0, 1fr);
		grid-auto-flow: column;
		gap: 1px;
		margin-top: 1.3rem;
		overflow: hidden;
		border: 1px solid var(--line-strong);
		border-radius: 0.85rem;
		background: var(--line-strong);
	}
	.kinds button {
		display: grid;
		min-width: 0;
		min-height: 4.1rem;
		place-content: center;
		padding: 0 0.25rem;
		background: var(--surface);
		color: var(--muted);
		font-size: 0.78rem;
		line-height: 1.35;
		transition:
			background-color 0.2s,
			color 0.2s;
	}
	.kinds button:hover {
		background: color-mix(in srgb, var(--accent) 10%, var(--surface));
		color: var(--ink);
	}
	.kinds button:focus-visible {
		outline-offset: -3px;
	}
	.kinds b {
		color: var(--ink);
		font-size: 1.2rem;
	}
	.kinds span {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	i {
		display: inline-block;
		width: 0.4rem;
		height: 0.4rem;
		margin-inline-end: 0.35rem;
		border-radius: 50%;
		background: var(--accent);
		vertical-align: 0.1em;
	}
	[data-kind='changed'] {
		background: var(--warning);
	}
	[data-kind='fixed'] {
		background: var(--success);
	}
	[data-kind='security'] {
		background: var(--danger);
	}
	[data-kind='removed'] {
		background: var(--muted);
	}
	.page {
		display: flex;
		min-height: 3rem;
		align-items: center;
		justify-content: space-between;
		margin-top: 1.3rem;
		padding: 0 1rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.85rem;
		background: var(--surface);
		font-size: 0.875rem;
	}
	.page--small {
		min-height: 2.25rem;
		justify-content: center;
		gap: 0.25rem;
		margin-top: 0.6rem;
		border: 0;
		background: none;
		color: var(--accent);
		font-size: 0.8rem;
		font-weight: 600;
	}
	.page:hover {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.foot {
		position: absolute;
		inset: auto 2rem 1.4rem;
		z-index: 1;
	}
	.foot p {
		margin-top: 0.7rem;
		color: var(--muted);
		font-size: 0.78rem;
		line-height: 1.45;
	}
	.main {
		width: 100%;
		min-height: 2.9rem;
		border-radius: 0.85rem;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 0.95rem;
		font-weight: 650;
		box-shadow: 0 12px 28px -14px var(--accent);
		transition:
			background-color 0.2s,
			translate 0.2s;
	}
	.main:hover {
		translate: 0 -1px;
		background: var(--accent-strong);
	}
	.command {
		display: flex;
		align-items: stretch;
		border: 1px solid var(--line-strong);
		border-radius: 0.85rem;
		background: var(--canvas);
		text-align: left;
	}
	.command code {
		min-width: 0;
		flex: 1;
		padding: 0.6rem 0.9rem;
		font-family: var(--font-mono);
		font-size: 0.72rem;
		line-height: 1.8;
		overflow-x: auto;
		user-select: all;
		white-space: nowrap;
	}
	.command button {
		display: grid;
		width: 2.9rem;
		flex: none;
		place-items: center;
		border-left: 1px solid var(--line-strong);
		color: var(--muted);
	}
	.view--notes {
		display: flex;
		flex-direction: column;
		padding: 0 0 9.25rem;
		text-align: start;
	}
	.view--notes h3 {
		display: grid;
		min-height: 4.1rem;
		flex: none;
		place-items: center;
		padding: 0 3.6rem;
		font-size: 0.95rem;
		text-align: center;
	}
	.tabs {
		display: flex;
		flex: none;
		overflow-x: auto;
		padding: 0 1.4rem;
		border-bottom: 1px solid var(--line-strong);
		scrollbar-width: none;
	}
	.tabs button {
		min-height: 2.6rem;
		flex: 1 0 auto;
		padding: 0 0.6rem;
		border-bottom: 2px solid transparent;
		color: var(--muted);
		font-size: 0.82rem;
		font-weight: 600;
		white-space: nowrap;
		transition:
			border-color 0.3s,
			color 0.3s;
	}
	.tabs button:focus-visible {
		outline-offset: -3px;
	}
	.tabs [data-kind] {
		--kind: var(--accent);
		background: none;
	}
	.tabs [data-kind='changed'] {
		--kind: var(--warning);
	}
	.tabs [data-kind='fixed'] {
		--kind: var(--success);
	}
	.tabs [data-kind='security'] {
		--kind: var(--danger);
	}
	.tabs [data-kind='removed'] {
		--kind: var(--muted);
	}
	.tabs [aria-pressed='true'] {
		border-color: var(--kind);
		color: var(--ink);
	}
	ul {
		min-height: 0;
		flex: 1;
		overflow-y: auto;
		padding: 1.2rem 2rem 2rem;
		mask: linear-gradient(transparent, #000 0.9rem calc(100% - 2rem), transparent);
		color: var(--muted);
		font-size: 0.85rem;
		line-height: 1.55;
	}
	ul:focus-visible {
		outline-offset: -3px;
	}
	li {
		animation: rise 0.5s calc(var(--i) * 0.045s) cubic-bezier(0.16, 1, 0.3, 1) backwards;
	}
	li + li {
		margin-top: 0.9rem;
	}
	.view--run,
	.view--done {
		padding-top: 19.5rem;
	}
	.phrase {
		display: grid;
		font-size: 1.12rem;
		font-weight: 620;
		letter-spacing: -0.015em;
		line-height: 1.5;
	}
	.phrase span {
		grid-area: 1 / 1;
	}
	.track {
		display: flex;
		justify-content: center;
		gap: 0.4rem;
		margin-top: 1.1rem;
	}
	.track span {
		width: 2.1rem;
		height: 0.3rem;
		border-radius: 999px;
		background: var(--line-strong);
		transition: background-color 0.4s;
	}
	.track .past {
		background: var(--accent);
	}
	.track .now {
		background: linear-gradient(
			90deg,
			var(--line-strong) 25%,
			var(--accent),
			var(--line-strong) 75%
		);
		background-size: 300% 100%;
		animation: sweep 1.3s linear infinite;
	}
	@keyframes sweep {
		from {
			background-position: 100% 0;
		}
		to {
			background-position: 0 0;
		}
	}
	.roll {
		display: inline-block;
		height: 1.25em;
		overflow: hidden;
		vertical-align: bottom;
	}
	.roll span {
		display: block;
		height: 1.25em;
		animation: roll 0.8s 0.25s cubic-bezier(0.16, 1, 0.3, 1) both;
	}
	@keyframes roll {
		to {
			transform: translateY(-100%);
		}
	}
	.keep {
		position: absolute;
		inset: auto 2rem 1.6rem;
		color: var(--muted);
		font-size: 0.78rem;
		line-height: 1.45;
	}
	.view .load {
		position: absolute;
		inset: auto 0 0;
		height: 3px;
		animation: load var(--time) linear both;
		background: var(--success);
		transform-origin: left;
	}
	:global([dir='rtl']) .view .load {
		transform-origin: right;
	}
	@keyframes load {
		from {
			transform: scaleX(0);
		}
	}
	.view--failed {
		padding-top: 11.75rem;
	}
	.why {
		max-width: 40ch;
		margin: 0.7rem auto 0;
		color: var(--muted);
		font-size: 0.9rem;
		line-height: 1.5;
	}
	.still {
		display: inline-flex;
		align-items: center;
		gap: 0.65rem;
		margin-top: 1.2rem;
		padding: 0.55rem 0.9rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.75rem;
		font-size: 0.82rem;
	}
	.still::before {
		width: 0.45rem;
		height: 0.45rem;
		flex: none;
		border-radius: 50%;
		background: var(--success);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--success) 20%, transparent);
		content: '';
	}
	@media (max-width: 440px) {
		.view:not(.view--notes) {
			padding-inline: 1.25rem;
		}
		.foot,
		.keep {
			inset-inline: 1.25rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		dialog[open],
		.view > *,
		li,
		.track .now {
			animation: none;
		}
		.roll span {
			animation: none;
			transform: translateY(-100%);
		}
		[data-phase='done'] .mark :global(:is(line, .ring)) {
			animation: none;
		}
		.mark {
			transition: none;
		}
	}
</style>
