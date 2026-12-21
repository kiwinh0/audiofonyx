<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import {
		Copy,
		Eye,
		EyeOff,
		KeyRound,
		LoaderCircle,
		Pencil,
		Plus,
		ShieldCheck,
		Trash2,
		UserRound,
		X
	} from '@lucide/svelte';
	import {
		changePassword,
		closeBrowserSession,
		createAPIToken,
		createUser,
		deleteAPIToken,
		deleteUser,
		getAPITokens,
		getAvatar,
		getAuthStatus,
		getBrowserSessions,
		getUsers,
		revokeOtherSessions,
		removeAvatar,
		saveAvatar,
		totpConfirm,
		totpDisable,
		totpSetup,
		updateUser,
		type APIToken,
		type AuthStatus,
		type AuthUser,
		type BrowserSession
	} from '#lib/api/client.js';

	import Modal from '#lib/components/Modal.svelte';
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
	let editingUser = $state<AuthUser | null>(null);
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
	let passwordCurrent = $state('');
	let passwordNew = $state('');
	let passwordConfirm = $state('');
	let revealPassword = $state({ current: false, next: false, confirm: false });
	let changingPassword = $state(false);
	let revokingOthers = $state(false);
	let closingSession = $state<string | null>(null);
	let sessionsHeading = $state<HTMLHeadingElement>();
	let totpSecret = $state('');
	let totpUri = $state('');
	let totpCode = $state('');
	let totpPassword = $state('');
	let totpBusy = $state(false);

	let user = $derived(status?.user);
	let isAdmin = $derived(user?.role === 'admin');

	const accessViews = [
		{ id: 'cuenta', label: 'Mi perfil' },
		{ id: 'seguridad', label: 'Seguridad' },
		{ id: 'sesiones', label: 'Sesiones' },
		{ id: 'tokens', label: 'Tokens' },
		{ id: 'apariencia', label: 'Apariencia' },
		{ id: 'usuarios', label: 'Usuarios' }
	] as const;
	let accessView = $derived.by(() => {
		const requested = page.url.searchParams.get('vista');
		if (requested === 'usuarios' && !isAdmin) return 'seguridad';
		return accessViews.find((choice) => choice.id === requested)?.id ?? 'seguridad';
	});

	let avatar = $state('');
	let avatarError = $state('');
	let avatarBusy = $state(false);
	let avatarInput = $state<HTMLInputElement>();
	let theme = $state<'light' | 'dark' | 'system'>('light');
	const themes = ['light', 'dark', 'system'] as const;

	function hidePasswords() {
		revealPassword = { current: false, next: false, confirm: false };
	}

	$effect(() => {
		if (accessView !== 'seguridad') hidePasswords();
	});

	onMount(() => {
		const controller = new AbortController();
		const storedTheme = document.documentElement.dataset.themePreference;
		theme = storedTheme === 'system' ? 'system' : storedTheme === 'dark' ? 'dark' : 'light';
		void load();
		void refreshAvatar(controller.signal);
		return () => {
			controller.abort();
			if (avatar) URL.revokeObjectURL(avatar);
		};
	});

	function selectTheme(next: 'light' | 'dark' | 'system') {
		theme = next;
		document.documentElement.dataset.themePreference = next;
		document.documentElement.dataset.theme = next === 'system'
			? (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')
			: next;
		try { localStorage.setItem('audiofonyx.theme', next); } catch { /* Still apply the theme. */ }
	}

	async function refreshAvatar(signal?: AbortSignal) {
		const next = await getAvatar(signal).catch(() => null);
		if (signal?.aborted) return;
		if (avatar) URL.revokeObjectURL(avatar);
		avatar = next ? URL.createObjectURL(next) : '';
	}

	async function editAvatar(file?: File) {
		if (avatarBusy) return;
		avatarError = '';
		if (file && (!['image/jpeg', 'image/png'].includes(file.type) || file.size > 2 * 1024 * 1024)) {
			avatarError = 'Elige una imagen JPG o PNG de hasta 2 MB.';
			return;
		}
		avatarBusy = true;
		try {
			if (file) await saveAvatar(file);
			else await removeAvatar();
			await refreshAvatar();
			window.dispatchEvent(new Event('audiofonyx-avatar-update'));
		} catch (cause) {
			avatarError = errorMessage(cause, 'No se pudo actualizar la foto.');
		} finally {
			avatarBusy = false;
		}
	}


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

	function openUserModal(target?: AuthUser) {
		if (!isAdmin || target?.id === user?.id) return;
		editingUser = target ?? null;
		newUsername = target?.username ?? '';
		newPassword = '';
		newRole = target?.role === 'admin' ? 'admin' : 'listener';
		userError = null;
		userModalOpen = true;
	}

	function closeUserModal() {
		if (creatingUser) return;
		userModalOpen = false;
		editingUser = null;
		userError = null;
	}

	async function saveUser() {
		const target = editingUser;
		if (!isAdmin || (target && target.id === user?.id)) return;
		userError = null;
		if (!newUsername.trim() || (!target && !newPassword)) {
			userError = target ? 'Escribe el nombre de usuario.' : 'Escribe usuario y contraseña para el nuevo usuario.';
			return;
		}
		creatingUser = true;
		try {
			if (target) {
				const saved = await updateUser(target.id, newUsername.trim(), newRole);
				users = users.map((listed) => listed.id === saved.id ? saved : listed);
			} else {
				await createUser(newUsername.trim(), newPassword, newRole);
				users = (await getUsers()).users;
			}
			newUsername = '';
			newPassword = '';
			newRole = 'listener';
			userModalOpen = false;
			editingUser = null;
			error = null;
			notice = target ? 'Usuario actualizado.' : 'Usuario creado.';
		} catch (cause) {
			userError = errorMessage(cause, target ? 'No se pudo actualizar el usuario.' : 'No se pudo crear el usuario.');
		} finally {
			creatingUser = false;
		}
	}

	async function removeUser(target: AuthUser) {
		if (!isAdmin || target.id === user?.id) return;
		if (
			!(await askConfirm({
				title: 'Eliminar usuario',
				message: `Se eliminará la cuenta de «${target.username}». Se cerrarán sus sesiones y se revocarán sus tokens. El audio de la biblioteca no se elimina.`,
				confirmLabel: 'Eliminar usuario',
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
			notice = 'Usuario eliminado.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo eliminar el usuario.');
		} finally {
			deletingUser = null;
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
			hidePasswords();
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
			notice = 'Añade la clave a tu aplicación de autenticación y confirma con el código que genere.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo iniciar la configuración de la verificación en dos pasos.');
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
			notice = 'Verificación en dos pasos activada.';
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
			error = 'Escribe tu contraseña para desactivar la verificación en dos pasos.';
			return;
		}
		totpBusy = true;
		try {
			await totpDisable(totpPassword);
			totpPassword = '';
			status = await getAuthStatus();
			notice = 'Verificación en dos pasos desactivada.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo desactivar 2FA.');
		} finally {
			totpBusy = false;
		}
	}

	function sessionReference(id: string): string {
		const reference = id.replace(/^ses_/, '').toUpperCase();
		for (let length = 6; length < reference.length; length += 2) {
			const suffix = reference.slice(-length);
			if (!sessions.some((session) => session.id !== id && session.id.toUpperCase().endsWith(suffix))) return suffix;
		}
		return reference;
	}

	async function closeSession(session: BrowserSession) {
		if (session.current || revokingOthers || closingSession) return;
		const date = formatDate(session.created_at, true);
		const reference = sessionReference(session.id);
		const confirmed = await askConfirm({
			title: 'Cerrar sesión',
			message: date
				? `Se cerrará la sesión ${reference}, iniciada el ${date}. Esta sesión permanecerá abierta.`
				: `Se cerrará la sesión ${reference}. Esta sesión permanecerá abierta.`,
			confirmLabel: 'Cerrar sesión',
			danger: true
		});
		if (!confirmed || revokingOthers || closingSession) return;
		closingSession = session.id;
		error = null;
		notice = null;
		try {
			await closeBrowserSession(session.id);
			sessions = sessions.filter((current) => current.id !== session.id);
			notice = 'Sesión cerrada.';
			await tick();
			sessionsHeading?.focus();
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo cerrar la sesión.');
		} finally {
			closingSession = null;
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
		return role === 'admin' ? 'Administrador' : 'Usuario';
	}

	function formatDate(value?: string, includeSeconds = false): string {
		if (!value) return '';
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleString('es', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit',
			second: includeSeconds ? '2-digit' : undefined
		});
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}
</script>

<svelte:head><title>Acceso · Audiofonyx</title></svelte:head>

<div class="access-view mx-auto max-w-[1320px]">
	<header class="access-heading">
		<h1>{accessView === 'usuarios' ? 'Usuarios' : accessView === 'cuenta' ? 'Mi perfil' : accessView === 'apariencia' ? 'Apariencia' : 'Acceso y usuarios'}</h1>
		{#if error}
			<p class="text-xs text-danger" role="alert">{error}</p>
		{:else if notice}
			<p class="text-xs text-accent" role="status">{notice}</p>
		{/if}
	</header>

	{#if !loading && status && user}
		{#if accessView === 'usuarios'}
			<nav class="access-nav" aria-label="Administración del servidor">
				<a href={resolve('/settings')}>Volver a Administración del servidor</a>
			</nav>
		{:else}
			<nav class="access-nav" aria-label="Secciones de perfil">
				{#each accessViews.filter((choice) => choice.id !== 'usuarios') as choice (choice.id)}
					<a href={`${resolve('/access')}?vista=${choice.id}`} aria-current={choice.id === accessView ? 'page' : undefined}>{choice.label}</a>
				{/each}
			</nav>
		{/if}
	{/if}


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
						class="rounded-[.58rem] bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong"
					>
						Hecho
					</button>
				{:else}
					<button
						type="button"
						onclick={closeTokenModal}
						disabled={creatingToken}
						class="rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
					>
						Cancelar
					</button>
					<button
						type="submit"
						form="new-token-form"
						disabled={creatingToken || !tokenLabel.trim()}
						class="inline-flex items-center gap-2 rounded-[.58rem] bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:opacity-40"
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
							class="inline-flex shrink-0 items-center gap-1 rounded-[.58rem] border border-line bg-surface px-2.5 py-1.5 text-xs text-muted transition hover:text-ink"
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
			title={editingUser ? `Editar a ${editingUser.username}` : 'Añadir usuario'}
			description={editingUser ? 'Puedes cambiar su nombre o su rol. La contraseña no cambia.' : 'Crea una cuenta local. Entrará con este usuario y contraseña.'}
			onclose={closeUserModal}
		>
			{#snippet footer()}
				<button
					type="button"
					onclick={closeUserModal}
					disabled={creatingUser}
					class="rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
				>
					Cancelar
				</button>
				<button
					type="submit"
					form="new-user-form"
					disabled={creatingUser}
					class="inline-flex items-center gap-2 rounded-[.58rem] bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:opacity-40"
				>
					{#if creatingUser}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<Plus size={13} />
					{/if}
					{editingUser ? 'Guardar cambios' : 'Crear usuario'}
				</button>
			{/snippet}
			<form
				id="new-user-form"
				class="space-y-4"
				onsubmit={(event) => {
					event.preventDefault();
					void saveUser();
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
				{#if !editingUser}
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
				{/if}
				<div>
					<label for="new-user-role" class="text-xs font-medium text-muted">Rol</label>
					<select
						id="new-user-role"
						bind:value={newRole}
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink focus:border-accent/40 focus:outline-none"
					>
						<option value="listener">Usuario · biblioteca y su perfil</option>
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

	{#if loading}
		<div class="mt-8 h-64 animate-pulse rounded-panel border border-line bg-surface"></div>
	{:else if status && user}
		<div class="mt-3">
			<div class="min-w-0 space-y-3">
				{#if accessView === 'cuenta'}
					<section id="cuenta" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
						<div class="flex flex-wrap items-center gap-3">
							<div class="profile-avatar">
								{#if avatar}<img src={avatar} alt="" />{:else}<UserRound size={32} aria-hidden="true" />{/if}
							</div>
							<div class="min-w-0">
								<h2 class="break-all font-display text-lg font-semibold text-ink">{user.username}</h2>
								<p class="text-xs text-muted">{roleLabel(user.role)}</p>
							</div>
						</div>
						<div class="mt-3 flex flex-wrap items-center gap-2">
							<input type="file" accept="image/jpeg,image/png" class="hidden" bind:this={avatarInput} onchange={(event) => {
								const file = event.currentTarget.files?.[0];
								event.currentTarget.value = '';
								if (file) void editAvatar(file);
							}} />
							<button type="button" class="profile-photo-button" disabled={avatarBusy} onclick={() => avatarInput?.click()}>{avatar ? 'Cambiar foto' : 'Añadir foto'}</button>
							{#if avatar}<button type="button" class="profile-photo-button" disabled={avatarBusy} onclick={() => void editAvatar()}>Quitar foto</button>{/if}
							<span class="text-xs text-muted">JPG o PNG, hasta 2 MB.</span>
						</div>
						{#if avatarError}<p class="mt-2 text-xs text-danger" role="alert">{avatarError}</p>{/if}
					</section>
				{/if}

				{#if accessView === 'apariencia'}
					<section id="apariencia" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
						<h2 class="font-display text-lg font-semibold text-ink">Tema</h2>
						<div class="library-workbar">
							<div class="native-library-tabs" role="group" aria-label="Tema de Audiofonyx">
								{#each themes as mode (mode)}
									<button type="button" aria-pressed={theme === mode} onclick={() => selectTheme(mode)}>{mode === 'light' ? 'Claro' : mode === 'dark' ? 'Oscuro' : 'Sistema'}</button>
								{/each}
							</div>
						</div>
					</section>
				{/if}

				{#if isAdmin && accessView === 'usuarios'}
					<section id="usuarios" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
						<div class="flex flex-wrap items-center justify-between gap-3">
							<button
								type="button"
								onclick={() => openUserModal()}
								class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line-strong px-3 py-1.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:text-accent"
							>
								<Plus size={13} /> Añadir usuario
							</button>
						</div>
						<p class="mt-1 text-sm text-muted">
							<strong class="font-medium text-ink">Administrador</strong>: acceso total.
							<strong class="font-medium text-ink">Usuario</strong>: biblioteca, adquisición,
							playlists, podcasts y su propio perfil, sin ajustes ni herramientas.
						</p>

						<ul class="mt-4 divide-y divide-line/70">
							{#each users as listed (listed.id)}
								<li class="flex flex-wrap items-center gap-x-3 gap-y-1 py-2.5">
									<div class="min-w-0 flex-[1_1_10rem]">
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
										<div class="ml-auto flex flex-wrap items-center gap-1.5">
											<button type="button" disabled={deletingUser !== null} onclick={() => openUserModal(listed)} aria-label={`Editar a ${listed.username}`} class="inline-flex items-center gap-1 rounded-[.58rem] border border-line px-2.5 py-1.5 text-xs text-accent hover:border-accent/40 disabled:opacity-40">
												<Pencil size={12} aria-hidden="true" /> Editar
											</button>
											<button type="button" disabled={deletingUser !== null} onclick={() => void removeUser(listed)} aria-label={`Eliminar a ${listed.username}`} class="inline-flex items-center gap-1 rounded-[.58rem] border border-line px-2.5 py-1.5 text-xs text-muted hover:border-danger/40 hover:text-danger disabled:opacity-40">
												<Trash2 size={12} aria-hidden="true" /> Eliminar
											</button>
										</div>
									{/if}
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if accessView === 'tokens'}
				<section id="tokens" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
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
							class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line-strong px-3 py-1.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:text-accent"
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
										class="inline-flex shrink-0 items-center gap-1 rounded-[.58rem] border border-line px-2.5 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
									>
										<X size={12} /> Revocar
									</button>
								</li>
							{/each}
						</ul>
					{/if}
				</section>
				{/if}

				{#if accessView === 'seguridad'}
				<section id="seguridad" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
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
						<div class="password-field">
						<label class="sr-only" for="current-password">Contraseña actual</label>
						<input
							id="current-password"
							bind:value={passwordCurrent}
							type={revealPassword.current ? 'text' : 'password'}
								autocapitalize="off"
								spellcheck="false"
							autocomplete="current-password"
							placeholder="Contraseña actual"
							class="h-10 w-full min-w-0 rounded-[.58rem] border border-line bg-canvas pl-4 pr-11 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
						/>
							<button type="button" class="password-toggle" aria-controls="current-password" aria-label={revealPassword.current ? 'Ocultar contraseña actual' : 'Mostrar contraseña actual'} onclick={() => (revealPassword.current = !revealPassword.current)}>
								{#if revealPassword.current}<EyeOff size={16} aria-hidden="true" />{:else}<Eye size={16} aria-hidden="true" />{/if}
							</button>
						</div>
						<div class="password-field">
						<label class="sr-only" for="new-password">Nueva contraseña</label>
						<input
							id="new-password"
							bind:value={passwordNew}
							type={revealPassword.next ? 'text' : 'password'}
								autocapitalize="off"
								spellcheck="false"
							autocomplete="new-password"
							placeholder="Nueva (mín. 8)"
							class="h-10 w-full min-w-0 rounded-[.58rem] border border-line bg-canvas pl-4 pr-11 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
						/>
							<button type="button" class="password-toggle" aria-controls="new-password" aria-label={revealPassword.next ? 'Ocultar nueva contraseña' : 'Mostrar nueva contraseña'} onclick={() => (revealPassword.next = !revealPassword.next)}>
								{#if revealPassword.next}<EyeOff size={16} aria-hidden="true" />{:else}<Eye size={16} aria-hidden="true" />{/if}
							</button>
						</div>
						<div class="password-field">
						<label class="sr-only" for="confirm-new-password">Repite la nueva contraseña</label>
						<input
							id="confirm-new-password"
							bind:value={passwordConfirm}
							type={revealPassword.confirm ? 'text' : 'password'}
								autocapitalize="off"
								spellcheck="false"
							autocomplete="new-password"
							placeholder="Repite la nueva"
							class="h-10 w-full min-w-0 rounded-[.58rem] border border-line bg-canvas pl-4 pr-11 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
						/>
							<button type="button" class="password-toggle" aria-controls="confirm-new-password" aria-label={revealPassword.confirm ? 'Ocultar confirmación de contraseña' : 'Mostrar confirmación de contraseña'} onclick={() => (revealPassword.confirm = !revealPassword.confirm)}>
								{#if revealPassword.confirm}<EyeOff size={16} aria-hidden="true" />{:else}<Eye size={16} aria-hidden="true" />{/if}
							</button>
						</div>
						<button
							type="submit"
							disabled={changingPassword}
							class="mt-1 inline-flex items-center justify-center gap-1.5 rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:text-ink disabled:opacity-40 sm:col-span-3 sm:w-fit"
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
							Verificación en dos pasos
						</h2>
					</div>
					<p class="mt-1 text-sm text-muted">
						Al iniciar sesión, además de tu contraseña, Audiofonyx te pedirá un código temporal de 6 dígitos de tu aplicación de autenticación.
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
								class="h-10 min-w-0 rounded-[.58rem] border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
							/>
							<button
								type="submit"
								disabled={totpBusy}
								class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
							>
								{#if totpBusy}
									<LoaderCircle class="animate-spin" size={13} />
								{/if}
								Desactivar
							</button>
						</form>
					{:else if totpSecret}
						<div class="mt-3 space-y-2">
							<p class="text-xs text-muted">Clave para añadir manualmente en la aplicación:</p>
							<code
								class="block rounded-lg border border-line bg-canvas px-3 py-2 font-mono text-xs break-all text-ink"
							>
								{totpSecret}
							</code>
							<p class="text-xs text-muted">Enlace de configuración para aplicaciones compatibles:</p>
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
									class="h-10 min-w-0 rounded-[.58rem] border border-line bg-canvas px-4 text-sm tracking-[0.3em] text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
								/>
								<button
									type="submit"
									disabled={totpBusy}
									class="inline-flex items-center gap-1.5 rounded-[.58rem] bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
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
							class="mt-3 inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-4 py-2 text-xs text-ink transition hover:border-accent/40 disabled:opacity-40"
						>
							{#if totpBusy}
								<LoaderCircle class="animate-spin" size={13} />
							{:else}
								<ShieldCheck size={13} />
							{/if}
							Activar verificación en dos pasos
						</button>
					{/if}
				</section>
				{/if}

				{#if accessView === 'sesiones'}
				<section id="sesiones" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div>
							<h2 bind:this={sessionsHeading} tabindex="-1" class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
								Sesiones activas
							</h2>
							<p class="mt-1 text-xs text-muted">
								{sessions.length}
								{sessions.length === 1 ? 'sesión de navegador' : 'sesiones de navegador'}. Los tokens se gestionan por separado.
							</p>
						</div>
						{#if sessions.some((session) => !session.current)}
							<button
								type="button"
								disabled={revokingOthers || closingSession !== null}
								onclick={() => void closeOtherSessions()}
								class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
							>
								{revokingOthers ? 'Cerrando…' : 'Cerrar otras sesiones'}
							</button>
						{/if}
					</div>
					{#if sessions.length > 0}
						<ul class="mt-3 space-y-1.5">
							{#each sessions as session (session.id)}
								<li
									class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-xl border border-line bg-canvas/40 px-3 py-2"
								>
									<div class="min-w-0 flex-[1_1_12rem]">
										<span class="block text-xs font-medium {session.current ? 'text-accent' : 'text-ink'}">
											{session.current ? 'Esta sesión' : 'Otra sesión'} <span class="font-mono font-normal text-faint">· {sessionReference(session.id)}</span>
										</span>
										<span class="block text-xs text-faint">
											Desde {formatDate(session.created_at, true)} · caduca {formatDate(session.expires_at)}
										</span>
									</div>
									{#if !session.current}
										<button type="button" class="ml-auto min-h-8 rounded-[.58rem] border border-line px-2.5 text-xs text-muted hover:border-danger/40 hover:text-danger disabled:opacity-40" aria-label={`Cerrar sesión ${sessionReference(session.id)}`} disabled={revokingOthers || closingSession !== null} onclick={() => void closeSession(session)}>
											{closingSession === session.id ? 'Cerrando…' : 'Cerrar sesión'}
										</button>
									{/if}
								</li>
							{/each}
						</ul>
					{/if}
				</section>
				{/if}

			</div>

		</div>
	{/if}
</div>

<style>
.access-heading,.access-nav{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:.45rem 1rem}
.access-heading{margin:0 0 .58rem}
.access-heading h1{font-family:var(--font-display);font-size:clamp(1.63rem,3vw,2.1rem);font-weight:650;line-height:1.04;letter-spacing:-.043em;color:var(--ink)}
.access-heading p{min-width:0;max-width:34rem;overflow-wrap:anywhere}
.access-nav{justify-content:flex-start;gap:.2rem .35rem;padding-bottom:.4rem;border-bottom:1px solid var(--line)}
.access-nav a{border-radius:.5rem;padding:.45rem .5rem;color:var(--native-copy);font-size:.77rem}
.access-nav a:hover,.access-nav a[aria-current=page]{background:var(--native-mint-low);color:var(--native-on-mint)}
.profile-avatar{width:62px;height:62px;display:grid;place-items:center;overflow:hidden;border-radius:50%;background:var(--native-mint-low);color:var(--native-on-mint)}
.profile-avatar img{width:100%;height:100%;object-fit:cover}
.profile-photo-button{min-height:35px;padding:.3rem .6rem;border:1px solid var(--line);border-radius:.5rem;font-size:.76rem}
.profile-photo-button:hover{background:var(--native-mint-low);color:var(--native-on-mint)}
.password-field{position:relative;min-width:0}
.password-toggle{position:absolute;inset-block:4px;inset-inline-end:4px;width:33px;display:grid;place-items:center;border-radius:.42rem;color:var(--muted)}
.password-toggle:hover,.password-toggle:focus-visible{color:var(--native-mint);background:var(--native-mint-low)}
.access-view section{scroll-margin-top:5rem;min-width:0}
.access-view :global(:is(button,a,select,input):focus-visible){outline:2px solid var(--native-mint);outline-offset:2px}
</style>
