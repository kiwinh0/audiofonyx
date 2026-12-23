<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { submitLoginForm, type LoginMethod } from '#lib/login-method.js';
	import { loginWithPasskey, passkeysAvailable, passkeyProblem } from '#lib/passkeys.js';
	import { ArrowRight, Eye, EyeOff, KeyRound, LoaderCircle } from '@lucide/svelte';
	import logo from '#lib/assets/favicon.svg';
	import SetupWizard from '#lib/components/SetupWizard.svelte';
	import { nextAddress } from '#lib/next-path.js';
	import { showSetupWizard, setupCodeFromHash } from '#lib/setup-mode.js';
	import { announcePlayerSessionChange } from '#lib/player-session.js';
	import { ApiError, getAuthStatus, login, type AuthStatus } from '#lib/api/client.js';

	let status = $state<AuthStatus | null>(null);
	let loading = $state(true);
	let setupCode = $state('');
	let submitting = $state(false);
	let error = $state<string | null>(null);
	let username = $state('');
	let password = $state('');
	let totpRequired = $state(false);
	let method = $state<LoginMethod>('password');
	let totpCode = $state('');
	let revealPassword = $state(false);

	onMount(() => {
		setupCode = setupCodeFromHash(window.location.hash);
		void loadStatus();
	});

	function nextTarget(): string {
		const next = new URLSearchParams(window.location.search).get('next');
		return nextAddress(next, window.location.origin);
	}

	async function loadStatus() {
		loading = true;
		error = null;
		try {
			status = await getAuthStatus();
			if (status.authenticated) {
				window.location.replace(nextTarget());
			}
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('auth.statusError');
		} finally {
			loading = false;
		}
	}

	function usePassword() {
		method = 'password';
		totpRequired = false;
		totpCode = '';
		error = null;
	}

	async function submitPasskey() {
		if (submitting) return;
		if (method !== 'passkey') {
			method = 'passkey';
			password = '';
			totpRequired = false;
			totpCode = '';
		}
		error = null;
		if (totpRequired && !/^\d{6}$/.test(totpCode.trim())) {
			error = tr('auth.enterCode');
			return;
		}
		submitting = true;
		try {
			await loginWithPasskey(totpRequired ? totpCode.trim() : undefined);
			announcePlayerSessionChange();
			window.location.assign(nextTarget());
		} catch (cause) {
			if (cause instanceof ApiError && cause.code === 'totp_required') {
				totpRequired = true;
				error = null;
			} else {
				error = passkeyProblem(cause);
			}
		} finally {
			submitting = false;
		}
	}

	async function submitPassword() {
		error = null;
		if (!username.trim() || !password) {
			error = tr('auth.missingCredentials');
			return;
		}
		submitting = true;
		try {
			await login(username.trim(), password, totpRequired ? totpCode.trim() : undefined);
			announcePlayerSessionChange();
			window.location.assign(nextTarget());
		} catch (cause) {
			if (cause instanceof ApiError && cause.code === 'totp_required') {
				totpRequired = true;
				error = tr('auth.enterCode');
			} else {
				error =
					cause instanceof ApiError && cause.code === 'rate_limited'
						? cause.message
						: cause instanceof ApiError && cause.code === 'invalid_credentials'
							? tr('auth.invalid')
							: cause instanceof ApiError &&
								  (cause.code === 'invalid_totp' || cause.code === 'totp_invalid')
								? tr('auth.invalidCode')
								: cause instanceof ApiError
									? cause.message
									: tr('auth.error');
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>{tr(showSetupWizard(status?.setup_required) ? 'setup.pageTitle' : 'auth.title')}</title>
</svelte:head>

{#if !loading && showSetupWizard(status?.setup_required)}
	<SetupWizard
		bind:setupCode
		requiresSetupCode={status?.setup_code_required === true}
		onAlreadyInitialized={() => void loadStatus()}
	/>
{:else}
	<div class="login-shell mx-auto flex w-full max-w-[27rem] flex-col px-4 py-5 sm:py-8">
		<section
			class="login-card rounded-3xl border border-line bg-surface shadow-[0_24px_70px_-45px_var(--shadow)]"
			aria-label={tr('auth.loginHeading')}
		>
			<header class="px-5 pt-8 text-center sm:px-8 sm:pt-9">
				<img src={logo} alt="" class="mx-auto size-16" />
				<h1 class="mt-3 font-display text-2xl leading-tight font-semibold tracking-tight text-ink">
					{totpRequired ? tr('twoFactor.title') : 'Audiofonyx'}
				</h1>
				{#if !totpRequired}
					<p class="login-subtitle">{tr('auth.loginContext')}</p>
				{/if}
			</header>
			<div class="px-5 pb-6 sm:px-8 sm:pb-7">
				{#if loading}
					<p class="mt-5 flex items-center gap-2 text-sm text-muted" role="status">
						<LoaderCircle class="animate-spin" size={15} aria-hidden="true" />{tr('auth.checking')}
					</p>
				{:else if status}
					<form
						class="mt-6 grid gap-4"
						onsubmit={(event) => {
							event.preventDefault();
							revealPassword = false;
							void submitLoginForm(method, submitPassword, submitPasskey);
						}}
					>
						{#if method === 'password'}
							<div>
								<label class="login-label" for="auth-username">
									{tr('auth.username')}
								</label>
								<input
									id="auth-username"
									bind:value={username}
									autocomplete="username"
									autocapitalize="off"
									spellcheck={false}
									class="login-field"
								/>
							</div>
							<div>
								<label class="login-label" for="auth-password">
									{tr('auth.password')}
								</label>
								<div class="login-password">
									<input
										id="auth-password"
										bind:value={password}
										type={revealPassword ? 'text' : 'password'}
										autocomplete="current-password"
										class="login-field"
									/>
									<button
										type="button"
										class="login-reveal"
										aria-controls="auth-password"
										aria-label={tr(revealPassword ? 'auth.hidePassword' : 'auth.showPassword')}
										onclick={() => (revealPassword = !revealPassword)}
									>
										{#if revealPassword}<EyeOff size={17} aria-hidden="true" />{:else}<Eye
												size={17}
												aria-hidden="true"
											/>{/if}
									</button>
								</div>
							</div>
						{/if}
						{#if totpRequired}
							<div class="login-challenge rounded-xl border border-line p-3.5">
								<label class="login-label" for="auth-totp">
									{tr('auth.code')}
								</label>
								<input
									id="auth-totp"
									aria-describedby={method === 'passkey' || error === tr('auth.enterCode')
										? 'login-totp-instructions'
										: undefined}
									bind:value={totpCode}
									inputmode="numeric"
									autocomplete="one-time-code"
									maxlength={6}
									class="login-field tracking-[0.3em]"
								/>
								{#if method === 'passkey' || error === tr('auth.enterCode')}
									<p
										id="login-totp-instructions"
										class="mt-2 text-sm leading-relaxed text-muted"
										role="status"
									>
										{tr(method === 'passkey' ? 'auth.passkeyConfirmAgain' : 'auth.enterCode')}
									</p>
								{/if}
							</div>
						{/if}
						{#if error && !(totpRequired && error === tr('auth.enterCode'))}<p
								class="rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-sm text-danger"
								role="alert"
							>
								{error}
							</p>{/if}
						<div class="flex items-stretch gap-2">
							<button
								type="submit"
								disabled={submitting}
								class="login-action login-primary border border-accent bg-accent text-accent-ink"
							>
								{#if submitting}<LoaderCircle
										class="animate-spin"
										size={15}
										aria-hidden="true"
									/>{/if}
								{tr(
									totpRequired
										? 'auth.verifyAndEnter'
										: method === 'passkey'
											? 'auth.passkeySignIn'
											: 'auth.signIn'
								)}
								{#if !submitting}<ArrowRight size={16} aria-hidden="true" />{/if}
							</button>
							{#if method === 'password' && passkeysAvailable(status.passkey_origin)}
								<button
									type="button"
									class="login-passkey"
									aria-label={tr('auth.passkeySignIn')}
									title={tr('auth.passkeySignIn')}
									disabled={submitting}
									onclick={() => {
										revealPassword = false;
										void submitPasskey();
									}}
								>
									<KeyRound size={18} aria-hidden="true" />
								</button>
							{/if}
						</div>
					</form>
					{#if method === 'passkey'}
						<button
							type="button"
							onclick={() => {
								revealPassword = false;
								usePassword();
							}}
							disabled={submitting}
							class="login-action login-alternate mt-3 text-ink"
						>
							{tr('auth.passwordSignIn')}
						</button>
					{/if}
				{:else if error}
					<p class="mt-6 text-sm text-danger" role="alert">{error}</p>
					<button
						type="button"
						onclick={() => void loadStatus()}
						class="login-action mt-4 border border-line text-ink hover:border-accent"
					>
						{tr('auth.retry')}
					</button>
				{/if}
			</div>
		</section>
	</div>
{/if}

<style>
	.login-shell {
		min-height: 100svh;
		justify-content: safe center;
	}
	.login-challenge {
		background: color-mix(in srgb, var(--canvas) 48%, var(--surface));
	}
	.login-primary {
		margin-top: 0.125rem;
		min-height: 2.9rem;
		box-shadow: 0 10px 22px -10px color-mix(in srgb, var(--accent) 55%, transparent);
	}
	.login-primary:hover:not(:disabled) {
		filter: brightness(1.07);
	}
	.login-alternate {
		border: 1px solid var(--line);
		background: color-mix(in srgb, var(--canvas) 61%, var(--surface));
	}
	.login-subtitle,
	.login-label {
		font-size: 0.72rem;
		font-weight: 600;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.login-subtitle {
		margin-top: 0.35rem;
	}
	.login-label {
		display: block;
	}
	/* Connected scripts break apart when their letters are spaced. */
	:global([dir='rtl']) .login-subtitle,
	:global([dir='rtl']) .login-label {
		letter-spacing: 0;
	}
	.login-passkey {
		display: grid;
		flex: none;
		width: 2.9rem;
		margin-top: 0.125rem;
		place-items: center;
		border: 1px solid var(--line-strong, var(--line));
		border-radius: 0.75rem;
		color: var(--muted);
	}
	.login-passkey:hover:not(:disabled) {
		border-color: var(--accent);
		color: var(--accent);
	}
	.login-passkey:disabled {
		opacity: 0.55;
	}
	.login-alternate:hover:not(:disabled) {
		border-color: var(--line-strong, var(--muted));
		background: var(--canvas);
	}
	.login-field {
		width: 100%;
		min-height: 2.75rem;
		margin-top: 0.375rem;
		padding: 0.5rem 0.875rem;
		border: 1px solid color-mix(in srgb, var(--muted) 28%, var(--line));
		border-radius: 0.7rem;
		background: color-mix(in srgb, var(--canvas) 85%, var(--surface));
		font-size: 0.875rem;
	}
	.login-field:hover {
		border-color: color-mix(in srgb, var(--muted) 57%, var(--line));
	}
	.login-password {
		position: relative;
	}
	.login-password .login-field {
		padding-inline-end: 3.1rem;
	}
	.login-reveal {
		position: absolute;
		inset-inline-end: 1px;
		inset-block: calc(0.375rem + 1px) 1px;
		display: grid;
		place-items: center;
		width: 2.75rem;
		border-radius: 0.6rem;
		color: var(--muted);
	}
	.login-reveal:hover {
		color: var(--accent);
		background: color-mix(in srgb, var(--accent) 10%, transparent);
	}
	.login-action {
		display: inline-flex;
		width: 100%;
		min-height: 2.75rem;
		align-items: center;
		justify-content: center;
		gap: 0.5rem;
		padding: 0.5rem 1rem;
		border-radius: 0.75rem;
		font-size: 0.875rem;
		font-weight: 600;
	}
	.login-field:focus-visible,
	.login-action:focus-visible,
	.login-passkey:focus-visible,
	.login-reveal:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.login-action:disabled {
		opacity: 0.55;
	}
</style>
