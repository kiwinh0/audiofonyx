<script lang="ts">
	import { resolve } from '$app/paths';
	import { onDestroy, tick } from 'svelte';
	import {
		ArrowLeft,
		ArrowRight,
		Check,
		CircleCheck,
		ImagePlus,
		LoaderCircle,
		ShieldCheck,
		UserRound,
		X
	} from '@lucide/svelte';
	import { ApiError, removeAvatar, saveAvatar, setupAdmin } from '#lib/api/client.js';
	import { avatarAccept, isAvatarFile } from '#lib/avatar-file.js';
	import { tr } from '#lib/i18n.svelte.js';
	import type { MessageKey } from '#lib/i18n.svelte.js';
	import { finishSetupAvatar } from '#lib/setup-avatar.js';
	import {
		setupFooterActions,
		setupStepProgress,
		submitSetupForm,
		type SetupStep
	} from '#lib/setup-mode.js';
	import logo from '#lib/assets/favicon.svg';
	import SetupLanguageMenu from './SetupLanguageMenu.svelte';
	import SetupReadyVignette from './SetupReadyVignette.svelte';
	import WelcomeVignette from './WelcomeVignette.svelte';

	let {
		onAlreadyInitialized,
		requiresSetupCode = false,
		setupCode = $bindable('')
	}: {
		onAlreadyInitialized: () => void;
		requiresSetupCode?: boolean;
		setupCode?: string;
	} = $props();

	const stages = [
		{ label: 'setup.welcome', tracker: 'setup.stepWelcome', icon: ShieldCheck },
		{ label: 'setup.account', tracker: 'setup.stepAccount', icon: UserRound },
		{ label: 'setup.ready', tracker: 'setup.stepReady', icon: CircleCheck }
	] as const;
	const fieldClass =
		'mt-2 min-h-11 w-full rounded-xl border border-line bg-canvas px-3.5 text-sm text-ink focus-visible:outline-2 focus-visible:outline-accent';
	const primaryClass =
		'inline-flex min-h-11 items-center justify-center gap-2 rounded-xl bg-accent px-4 py-2 text-sm font-semibold text-accent-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-50';
	const secondaryClass =
		'inline-flex min-h-11 items-center justify-center gap-2 rounded-xl border border-line px-4 py-2 text-sm font-medium text-ink hover:border-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-50';

	let step = $state<SetupStep>(0);
	let heading = $state<HTMLHeadingElement>();
	let username = $state('');
	let password = $state('');
	let confirmation = $state('');
	let createdUsername = $state('');
	let busy = $state(false);
	let errorKey = $state<MessageKey>();
	let fileInput = $state<HTMLInputElement>();
	let choosePhoto = $state<HTMLButtonElement>();
	let avatarFile = $state<File>();
	let previewUrl = $state('');
	let avatarError = $state<MessageKey>();
	let avatarState = $state<'none' | 'saving' | 'saved' | 'unconfirmed' | 'removing'>('none');
	const footer = $derived(setupFooterActions(step, Boolean(createdUsername)));
	const photoPending = $derived(avatarState === 'saving' || avatarState === 'removing');

	function releasePreview() {
		if (previewUrl) URL.revokeObjectURL(previewUrl);
		previewUrl = '';
	}
	onDestroy(releasePreview);

	function selectAvatar(file?: File) {
		if (!file) return;
		avatarError = undefined;
		if (!file.size || !isAvatarFile(file)) {
			avatarError = 'avatar.invalid';
			return;
		}
		releasePreview();
		avatarFile = file;
		previewUrl = URL.createObjectURL(file);
	}

	async function clearSelection() {
		releasePreview();
		avatarFile = undefined;
		avatarError = undefined;
		await tick();
		choosePhoto?.focus();
	}

	function invalidPreview() {
		releasePreview();
		avatarFile = undefined;
		avatarError = 'avatar.invalid';
	}

	async function go(next: SetupStep) {
		step = next;
		errorKey = undefined;
		await tick();
		heading?.focus();
	}

	function photoRequest(run: (signal: AbortSignal) => Promise<void>): Promise<void> {
		const controller = new AbortController();
		const timeout = setTimeout(() => controller.abort(), 8000);
		return run(controller.signal).finally(() => clearTimeout(timeout));
	}

	async function retryAvatar() {
		if (!avatarFile || avatarState !== 'unconfirmed') return;
		avatarState = 'saving';
		avatarError = undefined;
		try {
			const selected = avatarFile;
			await photoRequest((signal) => saveAvatar(selected, signal));
			avatarState = 'saved';
		} catch {
			avatarState = 'unconfirmed';
		}
	}

	async function discardAvatar() {
		if (avatarState !== 'unconfirmed') return;
		avatarState = 'removing';
		avatarError = undefined;
		try {
			// A response can get lost after storage succeeded. Use the existing
			// authenticated delete on explicit removal to cover that case.
			await photoRequest(removeAvatar);
			releasePreview();
			avatarFile = undefined;
			avatarState = 'none';
		} catch {
			avatarState = 'unconfirmed';
			avatarError = 'setup.avatarRemoveProblem';
		}
	}

	async function register() {
		if (busy || createdUsername) return;
		errorKey = undefined;
		if (!username.trim() || Array.from(password).length < 8) {
			errorKey = 'setup.accountInvalid';
			return;
		}
		if (requiresSetupCode && !/^[A-Za-z0-9_-]{32}$/.test(setupCode.trim())) {
			errorKey = 'setup.codeInvalid';
			return;
		}
		if (password !== confirmation) {
			errorKey = 'auth.mismatch';
			return;
		}

		const photo = avatarFile;
		busy = true;
		try {
			avatarState = await finishSetupAvatar(
				async () => {
					const { user } = await setupAdmin(
						username.trim(),
						password,
						requiresSetupCode ? setupCode.trim() : undefined
					);
					createdUsername = user.username;
				},
				async () => {
					password = '';
					confirmation = '';
					setupCode = '';
					if (window.location.hash.startsWith('#setup=')) {
						window.history.replaceState(
							window.history.state,
							'',
							window.location.pathname + window.location.search
						);
					}
					avatarError = undefined;
					avatarState = photo ? 'saving' : 'none';
					await go(2);
				},
				photo ? () => photoRequest((signal) => saveAvatar(photo, signal)) : undefined
			);
		} catch (cause) {
			const code = cause instanceof ApiError ? cause.code : undefined;
			if (code === 'already_initialized') {
				password = '';
				confirmation = '';
				onAlreadyInitialized();
			} else {
				errorKey =
					code === 'setup_code_invalid'
						? 'setup.codeInvalid'
						: code === 'rate_limited'
							? 'setup.rateLimited'
							: code === 'invalid_input'
								? 'setup.accountInvalid'
								: 'setup.error';
			}
		} finally {
			busy = false;
		}
	}
</script>

<div class="setup-shell mx-auto flex w-full max-w-[50rem] flex-col px-4 py-5 sm:px-7 sm:py-7">
	<section
		class="setup-card flex flex-col overflow-hidden rounded-3xl border border-line bg-surface shadow-[0_24px_70px_-45px_var(--shadow)]"
		aria-labelledby="setup-heading"
	>
		<header class="flex shrink-0 items-center justify-center gap-3 px-5 pt-5 pb-3">
			<img src={logo} alt="" class="size-10" />
			<span class="font-display text-xl font-semibold tracking-tight text-ink">Audiofonyx</span>
		</header>
		<ol
			class="setup-track relative isolate grid shrink-0 grid-cols-3 border-b border-line bg-canvas/40"
			aria-label={tr('setup.progress')}
			style:--setup-progress={setupStepProgress(step, stages.length)}
		>
			{#each stages as stage, index (stage.label)}
				{@const Icon = stage.icon}
				<li
					class="relative z-10 min-w-0 px-1 py-3 text-center sm:px-2"
					aria-current={index === step ? 'step' : undefined}
				>
					<span
						class={[
							'setup-dot mx-auto mb-1.5 grid size-8 place-items-center rounded-full border bg-surface',
							index === step
								? 'setup-current text-accent'
								: index < step
									? 'setup-complete text-accent'
									: 'border-line text-muted'
						]}
					>
						{#if index < step}<Check size={16} aria-hidden="true" />{:else}<Icon
								size={16}
								aria-hidden="true"
							/>{/if}
					</span>
					<span
						class={[
							'text-[0.7rem] font-medium sm:text-xs',
							index === step ? 'text-ink' : 'text-muted'
						]}
					>
						{tr(stage.tracker)}
					</span>
				</li>
			{/each}
		</ol>

		<div
			class={[
				'setup-stage flex min-w-0 flex-col justify-center',
				step === 0
					? 'setup-welcome'
					: step === 2
						? 'px-5 pt-4 pb-7 text-center sm:px-9 sm:pt-5 sm:pb-9'
						: 'px-5 py-7 sm:px-8 sm:py-9'
			]}
		>
			<div
				class={step === 0
					? 'setup-intro px-5 pt-7 sm:px-9 sm:py-11'
					: step === 1
						? 'mx-auto w-full max-w-[39rem]'
						: 'mx-auto w-full max-w-[26rem]'}
			>
				<p id="setup-position" class="sr-only">
					{tr('setup.progress')} · {step + 1} / {stages.length}
				</p>
				{#if createdUsername}
					<div
						class={step === 2 ? '' : 'pointer-events-none invisible absolute w-0 overflow-hidden'}
					>
						<SetupReadyVignette />
					</div>
				{/if}
				<h1
					id="setup-heading"
					bind:this={heading}
					tabindex="-1"
					aria-describedby="setup-position"
					class={[
						step === 1
							? 'font-display text-[clamp(1.625rem,4vw,2rem)] leading-[1.13] font-semibold tracking-tight text-ink outline-none'
							: 'font-display text-3xl font-semibold tracking-tight text-ink outline-none sm:text-4xl',
						step === 2 ? 'mt-2 sm:mt-2.5' : ''
					]}
				>
					{tr(stages[step].label)}
				</h1>

				{#if step === 0}
					<p class="mt-3 max-w-[28ch] text-sm leading-relaxed text-muted sm:text-base">
						{tr('setup.welcomeHelp')}
					</p>
				{:else if step === 1 && createdUsername}
					<p class="mt-2 max-w-[52ch] text-sm leading-relaxed text-muted">
						{tr('setup.accountCreatedHelp')}
					</p>
					<dl class="mt-5 grid gap-1 border-y border-line py-4">
						<dt class="text-sm text-muted">{tr('auth.username')}</dt>
						<dd class="text-base font-semibold break-words text-ink" dir="auto">
							{createdUsername}
						</dd>
					</dl>
				{:else if step === 1}
					<p class="mt-2 max-w-[45ch] text-sm leading-relaxed text-muted">
						{tr('setup.accountHelp')}
					</p>
					<form
						id="setup-account-form"
						class="mt-5"
						onsubmit={(event) =>
							submitSetupForm(event, !busy && !createdUsername, () => void register())}
					>
						{#if requiresSetupCode}
							<div class="mb-4">
								<label class="block text-sm font-medium text-ink" for="first-run-setup-code">
									{tr('setup.codeLabel')}
								</label>
								<input
									id="first-run-setup-code"
									class={fieldClass}
									type="password"
									bind:value={setupCode}
									autocomplete="off"
									autocapitalize="off"
									spellcheck={false}
									aria-describedby="first-run-code-help"
								/>
								<p id="first-run-code-help" class="mt-1 text-xs text-muted">
									{tr('setup.codeHelp')}
								</p>
							</div>
						{/if}
						<div
							class="grid items-start gap-4 border-t border-line pt-4 sm:grid-cols-2 sm:items-center sm:gap-x-6"
						>
							<div class="grid min-w-0 grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-1">
								<div
									class="grid size-12 shrink-0 place-items-center overflow-hidden rounded-full border border-line bg-canvas text-muted sm:size-14"
								>
									{#if previewUrl}
										<img
											class="size-full object-cover"
											src={previewUrl}
											alt=""
											onerror={invalidPreview}
										/>
									{:else}
										<UserRound size={25} aria-hidden="true" />
									{/if}
								</div>
								<div class="min-w-0">
									<p class="text-sm font-semibold text-ink">{tr('setup.avatarOptional')}</p>
									<p class="mt-1 text-xs leading-relaxed text-muted">
										{tr(previewUrl ? 'setup.avatarSelected' : 'setup.photoFormat')}
									</p>
									<input
										type="file"
										accept={avatarAccept}
										class="hidden"
										bind:this={fileInput}
										onchange={(event) => {
											selectAvatar(event.currentTarget.files?.[0]);
											event.currentTarget.value = '';
										}}
									/>
									<div class="mt-1 flex flex-wrap items-center gap-x-3">
										<button
											bind:this={choosePhoto}
											type="button"
											class="setup-text-action text-accent"
											disabled={busy}
											onclick={() => fileInput?.click()}
										>
											<ImagePlus size={14} aria-hidden="true" />{tr(
												previewUrl ? 'avatar.change' : 'avatar.add'
											)}
										</button>
										{#if previewUrl}<button
												type="button"
												class="setup-text-action text-muted"
												disabled={busy}
												onclick={() => void clearSelection()}
											>
												<X size={14} aria-hidden="true" />{tr('avatar.remove')}
											</button>{/if}
									</div>
								</div>
								{#if avatarError}<p class="col-span-full text-xs text-danger" role="alert">
										{tr(avatarError)}
									</p>{/if}
								<span class="sr-only" aria-live="polite">
									{previewUrl ? tr('setup.avatarSelected') : ''}
								</span>
							</div>
							<div>
								<label class="block text-sm font-medium text-ink" for="first-run-username">
									{tr('auth.username')}
								</label>
								<input
									id="first-run-username"
									class={fieldClass}
									autocomplete="username"
									autocapitalize="off"
									spellcheck={false}
									minlength={2}
									maxlength={64}
									bind:value={username}
									required
									disabled={busy}
								/>
							</div>
						</div>
						<div class="mt-4 grid items-start gap-4 sm:grid-cols-2 sm:gap-x-6">
							<div>
								<label class="block text-sm font-medium text-ink" for="first-run-password">
									{tr('auth.password')}
								</label>
								<input
									id="first-run-password"
									class={fieldClass}
									type="password"
									autocomplete="new-password"
									aria-describedby="first-run-password-help"
									minlength={8}
									bind:value={password}
									required
									disabled={busy}
								/>
								<p id="first-run-password-help" class="mt-1 text-xs text-muted">
									{tr('auth.minLength')}
								</p>
							</div>
							<div>
								<label class="block text-sm font-medium text-ink" for="first-run-confirm">
									{tr('auth.repeat')}
								</label>
								<input
									id="first-run-confirm"
									class={fieldClass}
									type="password"
									autocomplete="new-password"
									bind:value={confirmation}
									required
									disabled={busy}
								/>
							</div>
						</div>
						<div class="mt-4">
							<p class="mb-2 text-sm font-medium text-ink">{tr('locale.title')}</p>
							<SetupLanguageMenu align="start" />
						</div>
						{#if errorKey}<p class="mt-3 text-sm text-danger" role="alert">{tr(errorKey)}</p>{/if}
					</form>
				{:else}
					<ul
						class="mx-auto mt-3 flex max-w-fit flex-wrap justify-center gap-x-4 gap-y-1.5 text-sm text-muted"
					>
						<li class="inline-flex items-center gap-1.5">
							<Check size={15} class="text-accent" aria-hidden="true" />{tr('setup.readyAdmin')}
						</li>
						<li class="inline-flex items-center gap-1.5">
							<Check size={15} class="text-accent" aria-hidden="true" />{tr('setup.readySession')}
						</li>
					</ul>
					<p class="mx-auto mt-4 max-w-[36ch] text-sm leading-relaxed text-muted sm:text-base">
						{tr('setup.readyHelp')}
					</p>
					{#if avatarState === 'saving' || avatarState === 'removing'}
						<p class="mt-5 flex items-center justify-center gap-2 text-sm text-muted" role="status">
							<LoaderCircle class="animate-spin" size={16} aria-hidden="true" />{tr(
								avatarState === 'saving' ? 'setup.avatarSaving' : 'setup.avatarRemoving'
							)}
						</p>
					{:else if avatarState === 'saved'}
						<p
							class="mt-5 flex items-center justify-center gap-2 text-sm font-medium text-ink"
							role="status"
						>
							<CircleCheck size={16} class="text-accent" aria-hidden="true" />{tr(
								'setup.avatarSaved'
							)}
						</p>
					{:else if avatarState === 'unconfirmed'}
						<div class="mt-5 rounded-xl border border-line bg-canvas px-3 py-3">
							<p class="text-sm leading-relaxed text-ink" role="alert">
								{tr(avatarError ?? 'setup.avatarUnconfirmed')}
							</p>
							<div class="mt-1 flex flex-wrap justify-center gap-x-3">
								<button
									type="button"
									class="setup-text-action text-accent"
									onclick={() => void retryAvatar()}
								>
									{tr('setup.avatarRetry')}
								</button>
								<button
									type="button"
									class="setup-text-action text-muted"
									onclick={() => void discardAvatar()}
								>
									{tr('avatar.remove')}
								</button>
							</div>
						</div>
					{/if}
				{/if}
			</div>

			{#if step === 0}
				<WelcomeVignette />
			{/if}
		</div>
		<div
			class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-t border-line px-5 py-4 sm:px-8"
		>
			{#if footer.back !== null}
				{@const back = footer.back}
				<button
					type="button"
					class={secondaryClass}
					onclick={() => void go(back)}
					disabled={busy || photoPending}
				>
					<ArrowLeft size={16} aria-hidden="true" />
					{tr('setup.back')}
				</button>
			{/if}
			{#if footer.forward.kind === 'step'}
				{@const next = footer.forward.step}
				<button type="button" class="{primaryClass} ms-auto" onclick={() => void go(next)}>
					{tr('setup.continue')}
					<ArrowRight size={16} aria-hidden="true" />
				</button>
			{:else if footer.forward.kind === 'submit-account'}
				<button
					type="submit"
					form="setup-account-form"
					class="{primaryClass} ms-auto"
					disabled={busy}
				>
					{#if busy}<LoaderCircle class="animate-spin" size={16} aria-hidden="true" />{/if}{tr(
						'setup.continue'
					)}
					{#if !busy}<ArrowRight size={16} aria-hidden="true" />{/if}
				</button>
			{:else if photoPending}
				<button type="button" class="{primaryClass} ms-auto" disabled>
					{tr('setup.openApp')}
					<ArrowRight size={16} aria-hidden="true" />
				</button>
			{:else}
				<a class="{primaryClass} ms-auto" data-sveltekit-reload href={resolve('/')}>
					{tr('setup.openApp')}
					<ArrowRight size={16} aria-hidden="true" />
				</a>
			{/if}
		</div>
	</section>
</div>

<style>
	.setup-shell {
		min-height: 100svh;
	}
	/* A shared minimum anchors the footer; longer help, validation, zoom and
	   translated labels may still grow the card and scroll normally. */
	.setup-card {
		min-block-size: clamp(45rem, calc(100svh - 6.25rem), 46.5rem);
	}
	.setup-stage {
		flex: 1 0 auto;
	}
	@media (min-width: 640px) {
		.setup-shell {
			justify-content: safe center;
		}
		.setup-card {
			min-block-size: 35rem;
		}
	}
	.setup-track::before,
	.setup-track::after {
		content: '';
		position: absolute;
		inset-inline-start: calc(100% / 6);
		inset-inline-end: calc(100% / 6);
		top: calc(0.75rem + 1rem);
		height: 2px;
		pointer-events: none;
	}
	.setup-track::before {
		background: var(--line);
	}
	.setup-track::after {
		background: var(--accent);
		transform: scaleX(var(--setup-progress, 0));
		transform-origin: left center;
		transition: transform 280ms cubic-bezier(0.2, 0.75, 0.26, 1);
	}
	.setup-dot {
		transition:
			border-color 180ms ease,
			box-shadow 180ms ease;
	}
	.setup-current {
		border-color: var(--accent);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 15%, transparent);
	}
	.setup-complete {
		border-color: color-mix(in srgb, var(--accent) 64%, var(--line));
	}
	.setup-text-action {
		display: inline-flex;
		min-height: 2.5rem;
		align-items: center;
		gap: 0.35rem;
		border-radius: 0.4rem;
		padding: 0 0.12rem;
		font-size: 0.75rem;
		font-weight: 600;
	}
	.setup-text-action:hover {
		text-decoration: underline;
	}
	.setup-text-action:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	@media (min-width: 640px) {
		.setup-welcome {
			display: grid;
			align-content: center;
			grid-template-columns: minmax(0, 1fr) minmax(13rem, 1fr);
			gap: 0.65rem;
			padding-inline-end: 1rem;
		}
		.setup-intro {
			align-self: center;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.setup-track::after,
		.setup-dot {
			transition: none;
		}
	}
</style>
