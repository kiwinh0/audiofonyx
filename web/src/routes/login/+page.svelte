<script lang="ts">
	import { onMount } from 'svelte';
	import { LoaderCircle, ShieldCheck, UserRound } from '@lucide/svelte';
	import BrandMark from '#lib/components/BrandMark.svelte';
	import { ApiError, getAuthStatus, login, setupAdmin, type AuthStatus } from '#lib/api/client.js';

	let status = $state<AuthStatus | null>(null);
	let loading = $state(true);
	let submitting = $state(false);
	let error = $state<string | null>(null);
	let username = $state('');
	let password = $state('');
	let confirmPassword = $state('');
	let totpRequired = $state(false);
	let totpCode = $state('');

	onMount(() => {
		void loadStatus();
	});

	function nextTarget(): string {
		const next = new URLSearchParams(window.location.search).get('next');
		if (next && next.startsWith('/') && !next.startsWith('//') && !next.startsWith('/login')) {
			return next;
		}
		return '/';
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
			error = cause instanceof Error ? cause.message : 'No se pudo leer el estado de acceso.';
		} finally {
			loading = false;
		}
	}

	async function submit() {
		error = null;
		if (!username.trim() || !password) {
			error = 'Escribe tu usuario y contraseña.';
			return;
		}
		if (status?.setup_required && password !== confirmPassword) {
			error = 'Las dos contraseñas no coinciden.';
			return;
		}
		submitting = true;
		try {
			if (status?.setup_required) {
				await setupAdmin(username.trim(), password);
			} else {
				await login(username.trim(), password, totpRequired ? totpCode.trim() : undefined);
			}
			window.location.assign(nextTarget());
		} catch (cause) {
			if (cause instanceof ApiError && cause.code === 'totp_required') {
				totpRequired = true;
				error = 'Introduce el código de autenticación en dos pasos.';
			} else {
				error = cause instanceof Error ? cause.message : 'No se pudo iniciar sesión.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head><title>Acceso · Audiofonyx</title></svelte:head>

<div class="flex min-h-screen items-center justify-center px-4 py-10">
	<div class="w-full max-w-[26rem]">
		<div class="mb-8 text-center">
			<BrandMark />
		</div>

		<section
			class="rounded-3xl border border-line bg-surface p-6 shadow-[0_20px_60px_-40px_var(--shadow)] sm:p-8"
		>
			{#if loading}
				<p class="flex items-center justify-center gap-2 py-6 text-sm text-muted">
					<LoaderCircle class="animate-spin" size={15} /> Comprobando acceso…
				</p>
			{:else if status}
				<div>
					<span class="grid size-11 place-items-center rounded-2xl bg-accent/10 text-accent">
						{#if status.setup_required}
							<ShieldCheck size={19} />
						{:else}
							<UserRound size={19} />
						{/if}
					</span>
					<p class="mt-5 text-xs font-medium tracking-[0.12em] text-accent uppercase">
						{status.setup_required ? 'Primer arranque' : 'Acceso privado'}
					</p>
					<h1 class="mt-2 font-display text-3xl font-semibold tracking-[-0.035em] text-ink">
						{status.setup_required ? 'Crear administrador' : 'Vuelve a tu sala.'}
					</h1>
					<p class="mt-3 text-sm leading-relaxed text-muted">
						{status.setup_required
							? 'Crea la primera cuenta para proteger el acceso a tu servidor.'
							: 'Usa tu usuario y contraseña. La sesión queda guardada en una cookie HttpOnly.'}
					</p>
				</div>

				<form
					class="mt-7 space-y-4"
					onsubmit={(event) => {
						event.preventDefault();
						void submit();
					}}
				>
					<div>
						<label class="block text-xs font-medium text-muted" for="auth-username">Usuario</label>
						<input
							id="auth-username"
							bind:value={username}
							autocomplete="username"
							class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-3.5 text-sm text-ink transition focus:border-accent focus:outline-none"
						/>
					</div>
					<div>
						<label class="block text-xs font-medium text-muted" for="auth-password">
							Contraseña
						</label>
						<input
							id="auth-password"
							bind:value={password}
							type="password"
							autocomplete={status.setup_required ? 'new-password' : 'current-password'}
							class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-3.5 text-sm text-ink transition focus:border-accent focus:outline-none"
						/>
					</div>
					{#if status.setup_required}
						<div>
							<label class="block text-xs font-medium text-muted" for="auth-confirm">
								Repite la contraseña
							</label>
							<input
								id="auth-confirm"
								bind:value={confirmPassword}
								type="password"
								autocomplete="new-password"
								class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-3.5 text-sm text-ink transition focus:border-accent focus:outline-none"
							/>
							<p class="mt-1.5 text-xs text-faint">Mínimo 8 caracteres.</p>
						</div>
					{/if}
					{#if totpRequired}
						<div>
							<label class="block text-xs font-medium text-muted" for="auth-totp">
								Código de 6 dígitos
							</label>
							<input
								id="auth-totp"
								bind:value={totpCode}
								inputmode="numeric"
								autocomplete="one-time-code"
								maxlength={6}
								class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-3.5 text-sm tracking-[0.3em] text-ink transition focus:border-accent focus:outline-none"
							/>
						</div>
					{/if}
					{#if error}
						<p
							class="rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-sm text-danger"
							role="alert"
						>
							{error}
						</p>
					{/if}
					<button
						type="submit"
						disabled={submitting}
						class="inline-flex h-11 w-full items-center justify-center gap-2 rounded-full bg-accent px-4 text-sm font-semibold text-accent-ink transition disabled:opacity-50"
					>
						{#if submitting}
							<LoaderCircle class="animate-spin" size={15} />
						{/if}
						{status.setup_required ? 'Crear administrador' : 'Entrar'}
					</button>
				</form>
			{:else if error}
				<p class="py-6 text-sm text-danger" role="alert">{error}</p>
				<button
					type="button"
					onclick={() => void loadStatus()}
					class="mt-4 rounded-full border border-line px-4 py-2 text-sm text-muted hover:text-ink"
				>
					Reintentar
				</button>
			{/if}
		</section>

		<p class="mt-6 text-center text-xs text-faint">Audiofonyx · acceso local y privado</p>
	</div>
</div>
