<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import {
		Copy,
		KeyRound,
		LoaderCircle,
		LogOut,
		Plus,
		ShieldCheck,
		Users,
		X
	} from '@lucide/svelte';
	import {
		changePassword,
		createAPIToken,
		createUser,
		deleteAPIToken,
		deleteUser,
		getAPITokens,
		getAuthStatus,
		getBrowserSessions,
		getUsers,
		logout,
		revokeOtherSessions,
		totpConfirm,
		totpDisable,
		totpSetup,
		type APIToken,
		type AuthStatus,
		type AuthUser,
		type BrowserSession
	} from '#lib/api/client.js';

	import Modal from '#lib/components/Modal.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { player } from '#lib/player.svelte.js';

	let status = $state<AuthStatus | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let tokens = $state<APIToken[]>([]);
	let sessions = $state<BrowserSession[]>([]);
	let users = $state<AuthUser[]>([]);
	let tokenLabel = $state('');
	let tokenModalOpen = $state(false);
	let tokenError = $state<string | null>(null);
	let userModalOpen = $state(false);
	let userError = $state<string | null>(null);
	let issuedToken = $state('');
	let copied = $state(false);
	let creatingToken = $state(false);
	let deletingToken = $state<string | null>(null);
	let newUsername = $state('');
	let newPassword = $state('');
	let newRole = $state<'admin' | 'listener'>('listener');
	let creatingUser = $state(false);
	let deletingUser = $state<string | null>(null);
	let loggingOut = $state(false);
	let passwordCurrent = $state('');
	let passwordNew = $state('');
	let passwordConfirm = $state('');
	let changingPassword = $state(false);
	let revokingOthers = $state(false);
	let totpSecret = $state('');
	let totpUri = $state('');
	let totpCode = $state('');
	let totpPassword = $state('');
	let totpBusy = $state(false);

	let user = $derived(status?.user);
	let isAdmin = $derived(user?.role === 'admin');

	onMount(() => {
		void load();
	});

	async function load() {
		loading = true;
		error = null;
		try {
			const next = await getAuthStatus();
			if (!next.authenticated || next.setup_required) {
				window.location.assign('/login?next=/access');
				return;
			}
			status = next;
			const [tokenResult, sessionResult] = await Promise.all([
				getAPITokens(),
				getBrowserSessions()
			]);
			tokens = tokenResult.tokens;
			sessions = sessionResult.sessions;
			if (next.user?.role === 'admin') users = (await getUsers()).users;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo leer el estado de acceso.');
		} finally {
			loading = false;
		}
	}

	async function createToken() {
		if (!tokenLabel.trim()) {
			tokenError = 'Escribe un nombre para reconocer el token.';
			return;
		}
		creatingToken = true;
		tokenError = null;
		try {
			const result = await createAPIToken(tokenLabel.trim());
			issuedToken = result.token;
			tokenLabel = '';
			copied = false;
			tokens = (await getAPITokens()).tokens;
		} catch (cause) {
			tokenError = errorMessage(cause, 'No se pudo crear el token.');
		} finally {
			creatingToken = false;
		}
	}

	async function copyToken() {
		try {
			await navigator.clipboard.writeText(issuedToken);
			copied = true;
		} catch {
			tokenError = 'No se pudo copiar al portapapeles. Selecciona el texto manualmente.';
		}
	}

	async function revokeToken(id: string) {
		if (
			!(await askConfirm({
				title: 'Revocar token',
				message: '¿Revocar este token? Los clientes que lo usen dejarán de autenticarse.',
				confirmLabel: 'Revocar',
				danger: true
			}))
		)
			return;
		deletingToken = id;
		error = null;
		try {
			await deleteAPIToken(id);
			tokens = (await getAPITokens()).tokens;
			notice = 'Token revocado.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo revocar el token.');
		} finally {
			deletingToken = null;
		}
	}

	function openTokenModal() {
		tokenLabel = '';
		issuedToken = '';
		tokenError = null;
		copied = false;
		tokenModalOpen = true;
	}

	function closeTokenModal() {
		if (creatingToken) return;
		tokenModalOpen = false;
		issuedToken = '';
		tokenError = null;
	}

	function openUserModal() {
		newUsername = '';
		newPassword = '';
		newRole = 'listener';
		userError = null;
		userModalOpen = true;
	}

	function closeUserModal() {
		if (creatingUser) return;
		userModalOpen = false;
		userError = null;
	}

	async function addUser() {
		userError = null;
		if (!newUsername.trim() || !newPassword) {
			userError = 'Escribe usuario y contraseña para el nuevo usuario.';
			return;
		}
		creatingUser = true;
		try {
			await createUser(newUsername.trim(), newPassword, newRole);
			newUsername = '';
			newPassword = '';
			newRole = 'listener';
			users = (await getUsers()).users;
			userModalOpen = false;
			notice = 'Usuario creado.';
		} catch (cause) {
			userError = errorMessage(cause, 'No se pudo crear el usuario.');
		} finally {
			creatingUser = false;
		}
	}

	async function removeUser(target: AuthUser) {
		if (
			!(await askConfirm({
				title: 'Borrar usuario',
				message: `¿Borrar al usuario «${target.username}»?`,
				confirmLabel: 'Borrar',
				danger: true
			}))
		)
			return;
		deletingUser = target.id;
		error = null;
		notice = null;
		try {
			await deleteUser(target.id);
			users = (await getUsers()).users;
			notice = 'Usuario borrado.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo borrar el usuario.');
		} finally {
			deletingUser = null;
		}
	}

	async function signOut() {
		loggingOut = true;
		try {
			await logout();
			player.setPodcastAccount(null);
			window.location.assign('/login');
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo cerrar la sesión.');
		} finally {
			loggingOut = false;
		}
	}

	async function updatePassword() {
		error = null;
		notice = null;
		if (!passwordCurrent || !passwordNew) {
			error = 'Escribe la contraseña actual y la nueva.';
			return;
		}
		if (passwordNew !== passwordConfirm) {
			error = 'Las dos contraseñas nuevas no coinciden.';
			return;
		}
		changingPassword = true;
		try {
			await changePassword(passwordCurrent, passwordNew);
			passwordCurrent = '';
			passwordNew = '';
			passwordConfirm = '';
			notice = 'Contraseña actualizada. Las demás sesiones se han cerrado.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo cambiar la contraseña.');
		} finally {
			changingPassword = false;
		}
	}

	async function setupTotp() {
		error = null;
		notice = null;
		totpBusy = true;
		try {
			const result = await totpSetup();
			totpSecret = result.secret;
			totpUri = result.otpauth_uri;
			totpCode = '';
			notice = 'Escanea el código con tu app autenticadora o copia el secreto.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo iniciar la configuración de 2FA.');
		} finally {
			totpBusy = false;
		}
	}

	async function confirmTotp() {
		error = null;
		notice = null;
		if (!totpCode.trim()) {
			error = 'Introduce el código de 6 dígitos.';
			return;
		}
		totpBusy = true;
		try {
			await totpConfirm(totpCode.trim());
			totpSecret = '';
			totpUri = '';
			totpCode = '';
			status = await getAuthStatus();
			notice = 'Autenticación en dos pasos activada.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo confirmar el código.');
		} finally {
			totpBusy = false;
		}
	}

	async function disableTotp() {
		error = null;
		notice = null;
		if (!totpPassword) {
			error = 'Escribe tu contraseña para desactivar 2FA.';
			return;
		}
		totpBusy = true;
		try {
			await totpDisable(totpPassword);
			totpPassword = '';
			status = await getAuthStatus();
			notice = 'Autenticación en dos pasos desactivada.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo desactivar 2FA.');
		} finally {
			totpBusy = false;
		}
	}

	async function closeOtherSessions() {
		if (
			!(await askConfirm({
				title: 'Cerrar otras sesiones',
				message: '¿Cerrar todas las demás sesiones? Este navegador seguirá conectado.',
				confirmLabel: 'Cerrar sesiones'
			}))
		) {
			return;
		}
		revokingOthers = true;
		error = null;
		notice = null;
		try {
			const result = await revokeOtherSessions();
			sessions = (await getBrowserSessions()).sessions;
			notice =
				result.revoked === 0
					? 'No había otras sesiones que cerrar.'
					: `Sesiones cerradas: ${result.revoked}.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudieron cerrar las otras sesiones.');
		} finally {
			revokingOthers = false;
		}
	}

	function roleLabel(role: string): string {
		return role === 'admin' ? 'Administrador' : 'Listener';
	}

	function formatDate(value?: string): string {
		if (!value) return '';
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleString('es', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}
</script>

<svelte:head><title>Acceso · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1320px]">
	{#snippet headerActions()}
		<a
			href={resolve('/settings')}
			class="inline-flex items-center justify-center rounded-full border border-line px-4 py-2.5 text-xs font-medium text-muted transition hover:border-accent/40 hover:text-ink"
		>
			Volver a Ajustes
		</a>
	{/snippet}

	<PageHeader
		kicker="Sistema"
		title="Llaves y puertas."
		description="Usuarios, sesiones del navegador y tokens para clientes. Las cuentas de OpenSubsonic mantienen su propio usuario y contraseña."
		actions={headerActions}
	/>

	{#if tokenModalOpen}
		<Modal
			title={issuedToken ? 'Token creado' : 'Crear token de acceso'}
			description={issuedToken
				? 'Cópialo ahora. No se volverá a mostrar.'
				: 'Un token permite a un cliente HTTP autenticarse con Authorization: Bearer.'}
			onclose={closeTokenModal}
		>
			{#snippet footer()}
				{#if issuedToken}
					<button
						type="button"
						onclick={closeTokenModal}
						class="rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong"
					>
						Hecho
					</button>
				{:else}
					<button
						type="button"
						onclick={closeTokenModal}
						disabled={creatingToken}
						class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
					>
						Cancelar
					</button>
					<button
						type="submit"
						form="new-token-form"
						disabled={creatingToken || !tokenLabel.trim()}
						class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:opacity-40"
					>
						{#if creatingToken}
							<LoaderCircle class="animate-spin" size={13} />
						{:else}
							<Plus size={13} />
						{/if}
						Crear token
					</button>
				{/if}
			{/snippet}

			{#if issuedToken}
				<div class="rounded-2xl border border-accent/30 bg-accent/5 p-4">
					<p class="text-sm font-medium text-ink">Copia este token ahora</p>
					<p class="mt-1 text-xs leading-relaxed text-muted">
						No se volverá a mostrar. Si lo pierdes, revócalo y crea otro.
					</p>
					<div class="mt-3 flex items-center gap-2">
						<code
							class="min-w-0 flex-1 rounded-xl border border-line bg-surface px-3 py-2 font-mono text-xs break-all text-ink"
						>
							{issuedToken}
						</code>
						<button
							type="button"
							onclick={() => void copyToken()}
							class="inline-flex shrink-0 items-center gap-1 rounded-full border border-line bg-surface px-2.5 py-1.5 text-xs text-muted transition hover:text-ink"
						>
							<Copy size={12} />
							{copied ? 'Copiado' : 'Copiar'}
						</button>
					</div>
					{#if copied}
						<p class="mt-2 text-xs text-success">Token copiado al portapapeles.</p>
					{/if}
				</div>
				{#if tokenError}
					<p
						class="mt-3 rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
						role="alert"
					>
						{tokenError}
					</p>
				{/if}
			{:else}
				<form
					id="new-token-form"
					class="space-y-4"
					onsubmit={(event) => {
						event.preventDefault();
						void createToken();
					}}
				>
					<div>
						<label for="token-label" class="text-xs font-medium text-muted">Nombre del token</label>
						<input
							id="token-label"
							bind:value={tokenLabel}
							placeholder="p. ej. portátil o cliente CLI"
							autocomplete="off"
							class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/40 focus:outline-none"
						/>
						<p class="mt-1.5 text-xs text-faint">
							El nombre solo te ayuda a reconocerlo. El token se guarda como hash.
						</p>
					</div>
					{#if tokenError}
						<p
							class="rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
							role="alert"
						>
							{tokenError}
						</p>
					{/if}
				</form>
			{/if}
		</Modal>
	{/if}

	{#if userModalOpen}
		<Modal
			title="Añadir usuario"
			description="Crea una cuenta local. Entrará con este usuario y contraseña."
			onclose={closeUserModal}
		>
			{#snippet footer()}
				<button
					type="button"
					onclick={closeUserModal}
					disabled={creatingUser}
					class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
				>
					Cancelar
				</button>
				<button
					type="submit"
					form="new-user-form"
					disabled={creatingUser}
					class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:opacity-40"
				>
					{#if creatingUser}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<Plus size={13} />
					{/if}
					Crear usuario
				</button>
			{/snippet}
			<form
				id="new-user-form"
				class="space-y-4"
				onsubmit={(event) => {
					event.preventDefault();
					void addUser();
				}}
			>
				<div>
					<label for="new-user-name" class="text-xs font-medium text-muted">Usuario</label>
					<input
						id="new-user-name"
						bind:value={newUsername}
						placeholder="Nombre de usuario"
						autocomplete="off"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/40 focus:outline-none"
					/>
				</div>
				<div>
					<label for="new-user-password" class="text-xs font-medium text-muted">Contraseña</label>
					<input
						id="new-user-password"
						bind:value={newPassword}
						type="password"
						placeholder="Mínimo 8 caracteres"
						autocomplete="new-password"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/40 focus:outline-none"
					/>
				</div>
				<div>
					<label for="new-user-role" class="text-xs font-medium text-muted">Rol</label>
					<select
						id="new-user-role"
						bind:value={newRole}
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink focus:border-accent/40 focus:outline-none"
					>
						<option value="listener">Listener · biblioteca y su perfil</option>
						<option value="admin">Administrador · acceso total</option>
					</select>
				</div>
				{#if userError}
					<p
						class="rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
						role="alert"
					>
						{userError}
					</p>
				{/if}
			</form>
		</Modal>
	{/if}

	{#if error}
		<p
			class="mt-6 rounded-2xl border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
			role="alert"
		>
			{error}
		</p>
	{/if}
	{#if notice}
		<p class="mt-6 rounded-2xl border border-mint/25 bg-mint/5 px-4 py-3 text-sm text-mint">
			{notice}
		</p>
	{/if}

	{#if loading}
		<div class="mt-8 h-64 animate-pulse rounded-panel border border-line bg-surface"></div>
	{:else if status && user}
		<div class="mt-4 grid gap-5 xl:grid-cols-[minmax(0,1.35fr)_minmax(18rem,0.75fr)]">
			<div class="min-w-0 space-y-5">
				<section id="cuenta" class="rounded-panel border border-line bg-surface p-5 sm:p-6">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div>
							<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
								Sesión actual
							</p>
							<p class="mt-1 font-display text-2xl font-medium tracking-[-0.03em] text-ink">
								{user.username}
							</p>
							<p class="mt-1 text-xs text-muted">
								{roleLabel(user.role)} · sesión en este navegador
							</p>
						</div>
						<button
							type="button"
							disabled={loggingOut}
							onclick={() => void signOut()}
							class="inline-flex items-center gap-1.5 rounded-full border border-line px-3.5 py-2 text-xs text-muted transition hover:text-ink disabled:opacity-40"
						>
							<LogOut size={13} /> Cerrar sesión
						</button>
					</div>
				</section>

				<section id="tokens" class="rounded-panel border border-line bg-surface p-5 sm:p-6">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div class="flex items-center gap-2">
							<KeyRound size={16} class="text-accent" />
							<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
								Tokens de acceso
							</h2>
						</div>
						<button
							type="button"
							onclick={openTokenModal}
							class="inline-flex items-center gap-1.5 rounded-full border border-line-strong px-3 py-1.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:text-accent"
						>
							<Plus size={13} /> Crear token
						</button>
					</div>
					<p class="mt-1 text-sm text-muted">
						Para clientes HTTP: envía <code class="text-ink/80">
							Authorization: Bearer &lt;token&gt;
						</code>. Los tokens se guardan como hash y no se pueden volver a leer.
					</p>
					{#if tokens.length === 0}
						<p class="mt-4 text-sm text-muted">Todavía no hay tokens personales.</p>
					{:else}
						<ul class="mt-4 divide-y divide-line/70">
							{#each tokens as token (token.id)}
								<li class="flex items-center gap-3 py-2.5">
									<div class="min-w-0 flex-1">
										<p class="truncate text-sm text-ink">{token.label || 'Token sin nombre'}</p>
										<p class="mt-0.5 text-xs text-faint">
											{formatDate(token.created_at)}
											{token.last_used_at
												? ` · usado ${formatDate(token.last_used_at)}`
												: ' · sin usar'}
										</p>
									</div>
									<button
										type="button"
										disabled={deletingToken === token.id}
										onclick={() => void revokeToken(token.id)}
										class="inline-flex shrink-0 items-center gap-1 rounded-full border border-line px-2.5 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
									>
										<X size={12} /> Revocar
									</button>
								</li>
							{/each}
						</ul>
					{/if}
				</section>

				<section id="seguridad" class="rounded-panel border border-line bg-surface p-5 sm:p-6">
					<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
						Cambiar contraseña
					</h2>
					<form
						class="mt-3 grid gap-2 sm:grid-cols-3"
						onsubmit={(event) => {
							event.preventDefault();
							void updatePassword();
						}}
					>
						<label class="sr-only" for="current-password">Contraseña actual</label>
						<input
							id="current-password"
							bind:value={passwordCurrent}
							type="password"
							autocomplete="current-password"
							placeholder="Contraseña actual"
							class="h-10 rounded-full border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
						/>
						<label class="sr-only" for="new-password">Nueva contraseña</label>
						<input
							id="new-password"
							bind:value={passwordNew}
							type="password"
							autocomplete="new-password"
							placeholder="Nueva (mín. 8)"
							class="h-10 rounded-full border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
						/>
						<label class="sr-only" for="confirm-new-password">Repite la nueva contraseña</label>
						<input
							id="confirm-new-password"
							bind:value={passwordConfirm}
							type="password"
							autocomplete="new-password"
							placeholder="Repite la nueva"
							class="h-10 rounded-full border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
						/>
						<button
							type="submit"
							disabled={changingPassword}
							class="mt-1 inline-flex items-center justify-center gap-1.5 rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:text-ink disabled:opacity-40 sm:col-span-3 sm:w-fit"
						>
							{#if changingPassword}
								<LoaderCircle class="animate-spin" size={13} />
							{:else}
								<KeyRound size={13} />
							{/if}
							Actualizar contraseña
						</button>
					</form>
					<div class="my-5 border-t border-line"></div>
					<div class="flex items-center gap-2">
						<ShieldCheck size={16} class="text-accent" />
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
							Autenticación en dos pasos
						</h2>
					</div>
					<p class="mt-1 text-sm text-muted">
						Añade una capa extra de seguridad con una app TOTP (Aegis, 1Password, etc.).
					</p>
					{#if user?.totp_enabled}
						<p class="mt-2 text-xs font-medium text-mint">Activada para {user.username}.</p>
						<form
							class="mt-3 flex flex-wrap items-center gap-2"
							onsubmit={(event) => {
								event.preventDefault();
								void disableTotp();
							}}
						>
							<input
								bind:value={totpPassword}
								type="password"
								autocomplete="current-password"
								placeholder="Contraseña para desactivar"
								class="h-10 rounded-full border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
							/>
							<button
								type="submit"
								disabled={totpBusy}
								class="inline-flex items-center gap-1.5 rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
							>
								{#if totpBusy}
									<LoaderCircle class="animate-spin" size={13} />
								{/if}
								Desactivar
							</button>
						</form>
					{:else if totpSecret}
						<div class="mt-3 space-y-2">
							<p class="text-xs text-muted">Secreto:</p>
							<code
								class="block rounded-lg border border-line bg-canvas px-3 py-2 font-mono text-xs break-all text-ink"
							>
								{totpSecret}
							</code>
							<p class="text-xs text-muted">URI para apps compatibles:</p>
							<code
								class="block rounded-lg border border-line bg-canvas px-3 py-2 font-mono text-xs break-all text-faint"
							>
								{totpUri}
							</code>
							<form
								class="mt-2 flex flex-wrap items-center gap-2"
								onsubmit={(event) => {
									event.preventDefault();
									void confirmTotp();
								}}
							>
								<input
									bind:value={totpCode}
									inputmode="numeric"
									maxlength={6}
									placeholder="Código de 6 dígitos"
									class="h-10 rounded-full border border-line bg-canvas px-4 text-sm tracking-[0.3em] text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
								/>
								<button
									type="submit"
									disabled={totpBusy}
									class="inline-flex items-center gap-1.5 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
								>
									{#if totpBusy}
										<LoaderCircle class="animate-spin" size={13} />
									{/if}
									Confirmar
								</button>
							</form>
						</div>
					{:else}
						<button
							type="button"
							disabled={totpBusy}
							onclick={() => void setupTotp()}
							class="mt-3 inline-flex items-center gap-1.5 rounded-full border border-line px-4 py-2 text-xs text-ink transition hover:border-accent/40 disabled:opacity-40"
						>
							{#if totpBusy}
								<LoaderCircle class="animate-spin" size={13} />
							{:else}
								<ShieldCheck size={13} />
							{/if}
							Activar 2FA
						</button>
					{/if}
				</section>

				<section id="sesiones" class="rounded-panel border border-line bg-surface p-5 sm:p-6">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div>
							<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
								Sesiones activas
							</h2>
							<p class="mt-1 text-xs text-muted">
								{sessions.length}
								{sessions.length === 1 ? 'sesión de navegador' : 'sesiones de navegador'}. Los
								tokens API no aparecen aquí.
							</p>
						</div>
						{#if sessions.some((session) => !session.current)}
							<button
								type="button"
								disabled={revokingOthers}
								onclick={() => void closeOtherSessions()}
								class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
							>
								{revokingOthers ? 'Cerrando…' : 'Cerrar otras sesiones'}
							</button>
						{/if}
					</div>
					{#if sessions.length > 0}
						<ul class="mt-3 space-y-1.5">
							{#each sessions as session, index (session.created_at + ':' + index)}
								<li
									class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-xl border border-line bg-canvas/40 px-3 py-2"
								>
									<span class="text-xs font-medium text-ink">
										{session.current ? 'Este navegador' : 'Otro navegador'}
									</span>
									{#if session.current}
										<span
											class="rounded-full border border-accent/40 px-2 py-0.5 text-[10px] text-accent"
										>
											Actual
										</span>
									{/if}
									<span class="text-xs text-faint">
										desde {formatDate(session.created_at)} · caduca {formatDate(session.expires_at)}
									</span>
								</li>
							{/each}
						</ul>
					{/if}
				</section>

				{#if isAdmin}
					<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
						<div class="flex flex-wrap items-center justify-between gap-3">
							<div class="flex items-center gap-2">
								<Users size={17} class="text-accent" />
								<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
									Usuarios
								</h2>
							</div>
							<button
								type="button"
								onclick={openUserModal}
								class="inline-flex items-center gap-1.5 rounded-full border border-line-strong px-3 py-1.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:text-accent"
							>
								<Plus size={13} /> Añadir usuario
							</button>
						</div>
						<p class="mt-1 text-sm text-muted">
							<strong class="font-medium text-ink">Administrador</strong>: acceso total.
							<strong class="font-medium text-ink">Listener</strong>: biblioteca, adquisición,
							playlists, podcasts y su propio perfil, sin ajustes ni herramientas.
						</p>

						<ul class="mt-4 divide-y divide-line/70">
							{#each users as listed (listed.id)}
								<li class="flex items-center gap-3 py-2.5">
									<div class="min-w-0 flex-1">
										<p class="truncate text-sm text-ink">
											{listed.username}
											{#if listed.id === user.id}
												<span class="text-xs text-faint"> · tú</span>
											{/if}
										</p>
										<p class="mt-0.5 text-xs text-faint">
											{roleLabel(listed.role)} · {formatDate(listed.created_at)}
										</p>
									</div>
									{#if listed.id !== user.id}
										<button
											type="button"
											disabled={deletingUser === listed.id}
											onclick={() => void removeUser(listed)}
											class="inline-flex shrink-0 items-center gap-1 rounded-full border border-line px-2.5 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
										>
											<X size={12} /> Borrar
										</button>
									{/if}
								</li>
							{/each}
						</ul>
					</section>
				{/if}
			</div>

			<aside class="h-fit space-y-5 xl:sticky xl:top-24">
				<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
					<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
						Acceso remoto
					</h2>
					<ul class="mt-4 space-y-3 text-sm leading-relaxed text-muted">
						<li>
							Audiofonyx escucha en <code class="text-ink/80">127.0.0.1</code> por defecto. No publiques
							el puerto directamente a internet.
						</li>
						<li>
							Para acceso remoto, pon delante un reverse proxy con HTTPS (Caddy, nginx) y exige
							autenticación.
						</li>
						<li>
							Las sesiones del navegador son cookies <code class="text-ink/80">HttpOnly</code> +
							<code class="text-ink/80">SameSite=Lax</code> de 30 días. Los clientes usan tokens Bearer
							revocables.
						</li>
						<li>
							OpenSubsonic sigue usando su propia cuenta y su URL <code class="text-ink/80">
								/rest
							</code>.
						</li>
						<li>
							Mientras no exista ningún usuario, la API propia queda abierta en el loopback. Crear
							el primer administrador activa la protección.
						</li>
					</ul>
				</section>
			</aside>
		</div>
	{/if}
</div>
