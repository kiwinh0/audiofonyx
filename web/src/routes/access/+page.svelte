<script lang="ts">
	import { avatarAccept, isAvatarFile } from '#lib/avatar-file.js';
	import { copyIssuedToken } from '#lib/copy-issued-token.js';
	import AccentPicker from '#lib/components/AccentPicker.svelte';
	import PasskeysPanel from '#lib/components/PasskeysPanel.svelte';
	import { passkeysAvailable } from '#lib/passkeys.js';
	import LanguagePicker from '#lib/components/LanguagePicker.svelte';
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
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
		ApiError,
		changePassword,
		closeBrowserSession,
		createAPIToken,
		createSubsonicCredential,
		createUser,
		deleteAPIToken,
		deleteSubsonicCredential,
		deleteUser,
		getAPITokens,
		getSubsonicCredentials,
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
		type SubsonicCredential,
		type AuthStatus,
		type AuthUser,
		type BrowserSession
	} from '#lib/api/client.js';

	import Modal from '#lib/components/Modal.svelte';

	let status = $state<AuthStatus | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let tokens = $state<APIToken[]>([]);
	let sessions = $state<BrowserSession[]>([]);
	let users = $state<AuthUser[]>([]);
	let tokenLabel = $state('');
	let credentialKind = $state<'media' | 'subsonic'>('media');
	let credentialPassword = $state('');
	let credentialTOTP = $state('');
	let credentialNeedsTOTP = $state(false);
	let credentialsLoading = $state(false);
	let mediaTokenListError = $state<string | null>(null);
	let credentialRevision = 0;
	let tokenExpiry = $state<number | undefined>();
	let subsonicCredentials = $state<SubsonicCredential[]>([]);
	let subsonicError = $state<string | null>(null);
	let issuedUsername = $state('');
	let issuedUsernameField = $state<HTMLTextAreaElement>();
	let copiedUsername = $state(false);
	let tokenModalOpen = $state(false);
	let tokenError = $state<string | null>(null);
	let userModalOpen = $state(false);
	let editingUser = $state<AuthUser | null>(null);
	let userError = $state<string | null>(null);
	let issuedToken = $state('');
	let issuedTokenField = $state<HTMLTextAreaElement>();
	let copyingToken = $state(false);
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
		{ id: 'cuenta', label: 'account.profile' },
		{ id: 'seguridad', label: 'account.security' },
		{ id: 'sesiones', label: 'account.sessions' },
		{ id: 'tokens', label: 'account.tokens' },
		{ id: 'apariencia', label: 'account.appearance' },
		{ id: 'usuarios', label: 'account.users' }
	] as const;
	let accessView = $derived.by(() => {
		const requested = page.url.searchParams.get('vista');
		if (requested === 'usuarios' && !isAdmin) return 'seguridad';
		return accessViews.find((choice) => choice.id === requested)?.id ?? 'seguridad';
	});

	let accessTitle = $derived(
		accessViews.find((choice) => choice.id === accessView)?.label ?? 'account.profile'
	);

	let avatar = $state('');
	let avatarError = $state('');
	let avatarBusy = $state(false);
	let avatarInput = $state<HTMLInputElement>();
	let theme = $state<'light' | 'dark' | 'system'>('dark');
	const themes = ['light', 'dark', 'system'] as const;

	function hidePasswords() {
		revealPassword = { current: false, next: false, confirm: false };
	}

	$effect(() => {
		if (accessView !== 'seguridad') hidePasswords();
	});

	$effect(() => {
		const accountID = user?.id;
		if (accessView !== 'tokens' || !accountID) return;
		const controller = new AbortController();
		void loadCredentialLists(controller.signal);
		return () => {
			controller.abort();
			credentialRevision += 1;
			tokenModalOpen = false;
			creatingToken = false;
			copyingToken = false;
			deletingToken = null;
			clearCredentialForm();
			tokens = [];
			subsonicCredentials = [];
		};
	});

	onMount(() => {
		const controller = new AbortController();
		const storedTheme = document.documentElement.dataset.themePreference;
		theme = storedTheme === 'system' ? 'system' : storedTheme === 'light' ? 'light' : 'dark';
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
		document.documentElement.dataset.theme =
			next === 'system'
				? window.matchMedia('(prefers-color-scheme: dark)').matches
					? 'dark'
					: 'light'
				: next;
		try {
			localStorage.setItem('audiofonyx.theme', next);
		} catch {
			/* Still apply the theme. */
		}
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
		if (file && !isAvatarFile(file)) {
			avatarError = tr('avatar.invalid');
			return;
		}
		avatarBusy = true;
		try {
			if (file) await saveAvatar(file);
			else await removeAvatar();
			await refreshAvatar();
			window.dispatchEvent(new Event('audiofonyx-avatar-update'));
		} catch (cause) {
			avatarError = errorMessage(cause, tr('avatar.error'));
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
			sessions = (await getBrowserSessions()).sessions;
			if (next.user?.role === 'admin') users = (await getUsers()).users;
		} catch (cause) {
			error = errorMessage(cause, tr('auth.statusError'));
		} finally {
			loading = false;
		}
	}

	async function loadCredentialLists(signal?: AbortSignal) {
		const revision = credentialRevision;
		credentialsLoading = true;
		mediaTokenListError = null;
		subsonicError = null;
		const [native, openSubsonic] = await Promise.allSettled([
			getAPITokens(signal),
			getSubsonicCredentials(signal)
		]);
		if (signal?.aborted || revision !== credentialRevision) return;
		credentialsLoading = false;
		if (native.status === 'fulfilled') tokens = native.value.tokens;
		else mediaTokenListError = errorMessage(native.reason, tr('credentials.loadError'));
		if (openSubsonic.status === 'fulfilled') subsonicCredentials = openSubsonic.value.credentials;
		else subsonicError = errorMessage(openSubsonic.reason, tr('credentials.loadError'));
	}

	async function createToken() {
		if (
			creatingToken ||
			!tokenModalOpen ||
			!tokenLabel.trim() ||
			!credentialPassword ||
			(credentialNeedsTOTP && !credentialTOTP.trim())
		)
			return;
		const revision = credentialRevision;
		const accountID = user?.id;
		creatingToken = true;
		tokenError = null;
		const input = {
			label: tokenLabel.trim(),
			password: credentialPassword,
			totp_code: credentialTOTP.trim() || undefined
		};
		credentialPassword = '';
		credentialTOTP = '';
		try {
			if (credentialKind === 'subsonic') {
				const result = await createSubsonicCredential(input);
				if (revision !== credentialRevision || !tokenModalOpen || user?.id !== accountID) return;
				issuedUsername = result.credential.username;
				issuedToken = result.password;
				subsonicCredentials = [result.credential, ...subsonicCredentials];
			} else {
				const result = await createAPIToken({ ...input, expires_in_days: tokenExpiry });
				if (revision !== credentialRevision || !tokenModalOpen || user?.id !== accountID) return;
				issuedToken = result.token;
				tokens = [result.token_info, ...tokens];
			}
			tokenLabel = '';
		} catch (cause) {
			if (revision !== credentialRevision || !tokenModalOpen || user?.id !== accountID) return;
			if (cause instanceof ApiError && cause.code === 'totp_required') credentialNeedsTOTP = true;
			tokenError = errorMessage(cause, tr('tokens.createError'));
		} finally {
			if (revision === credentialRevision) creatingToken = false;
		}
	}

	async function copyToken(value: 'secret' | 'username' = 'secret') {
		const field = value === 'username' ? issuedUsernameField : issuedTokenField;
		if (!field || copyingToken) return;
		const revision = credentialRevision;
		copyingToken = true;
		tokenError = null;
		try {
			const result = await copyIssuedToken(field);
			if (!field.isConnected || revision !== credentialRevision) return;
			if (value === 'username') copiedUsername = result === 'copied';
			else copied = result === 'copied';
			if (result !== 'copied')
				tokenError = tr(
					result === 'selected' ? 'credentials.copySelected' : 'credentials.copyError'
				);
		} finally {
			if (revision === credentialRevision) copyingToken = false;
		}
	}

	async function revokeToken(id: string, kind: 'media' | 'subsonic' = 'media') {
		const revision = credentialRevision;
		if (
			deletingToken ||
			!(await askConfirm({
				title: tr(kind === 'subsonic' ? 'credentials.revokeTitle' : 'tokens.revokeTitle'),
				message: tr(kind === 'subsonic' ? 'credentials.revokePrompt' : 'tokens.revokePrompt'),
				confirmLabel: tr('action.revoke'),
				danger: true
			}))
		)
			return;
		if (revision !== credentialRevision || deletingToken) return;
		deletingToken = id;
		error = null;
		try {
			if (kind === 'subsonic') {
				await deleteSubsonicCredential(id);
				if (revision !== credentialRevision) return;
				subsonicCredentials = subsonicCredentials.filter((credential) => credential.id !== id);
			} else {
				await deleteAPIToken(id);
				if (revision !== credentialRevision) return;
				tokens = tokens.filter((token) => token.id !== id);
			}
			notice = tr(kind === 'subsonic' ? 'credentials.revoked' : 'tokens.revoked');
		} catch (cause) {
			if (revision === credentialRevision) error = errorMessage(cause, tr('tokens.revokeError'));
		} finally {
			if (revision === credentialRevision) deletingToken = null;
		}
	}

	function clearCredentialForm() {
		tokenLabel = '';
		credentialPassword = '';
		credentialTOTP = '';
		tokenExpiry = undefined;
		issuedToken = '';
		issuedUsername = '';
		tokenError = null;
		copied = false;
		copiedUsername = false;
	}

	function openTokenModal(kind: 'media' | 'subsonic' = 'media') {
		if (credentialsLoading || tokenModalOpen || !user?.id) return;
		clearCredentialForm();
		credentialNeedsTOTP = user.totp_enabled;
		credentialKind = kind;
		tokenModalOpen = true;
	}

	function closeTokenModal() {
		if (creatingToken) return;
		tokenModalOpen = false;
		clearCredentialForm();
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
			userError = target ? tr('account.usernameNeeded') : tr('account.credentialsNeeded');
			return;
		}
		creatingUser = true;
		try {
			if (target) {
				const saved = await updateUser(target.id, newUsername.trim(), newRole);
				users = users.map((listed) => (listed.id === saved.id ? saved : listed));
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
			notice = target ? tr('account.updatedUser') : tr('account.createdUser');
		} catch (cause) {
			userError = errorMessage(
				cause,
				target ? tr('account.updateUserError') : tr('account.createUserError')
			);
		} finally {
			creatingUser = false;
		}
	}

	async function removeUser(target: AuthUser) {
		if (!isAdmin || target.id === user?.id) return;
		if (
			!(await askConfirm({
				title: tr('account.deleteUserTitle'),
				message: tr('account.deletePrompt', { user: target.username }),
				confirmLabel: tr('account.deleteUserTitle'),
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
			notice = tr('account.removedUser');
		} catch (cause) {
			error = errorMessage(cause, tr('account.deleteUserError'));
		} finally {
			deletingUser = null;
		}
	}

	async function updatePassword() {
		error = null;
		notice = null;
		if (!passwordCurrent || !passwordNew) {
			error = tr('password.missing');
			return;
		}
		if (passwordNew !== passwordConfirm) {
			error = tr('password.mismatch');
			return;
		}
		changingPassword = true;
		try {
			await changePassword(passwordCurrent, passwordNew);
			passwordCurrent = '';
			passwordNew = '';
			passwordConfirm = '';
			hidePasswords();
			notice = tr('password.updated');
		} catch (cause) {
			error = errorMessage(cause, tr('password.updateError'));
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
			notice = tr('twoFactor.addKey');
		} catch (cause) {
			error = errorMessage(cause, tr('twoFactor.setupError'));
		} finally {
			totpBusy = false;
		}
	}

	async function confirmTotp() {
		error = null;
		notice = null;
		if (!totpCode.trim()) {
			error = tr('twoFactor.codeRequired');
			return;
		}
		totpBusy = true;
		try {
			await totpConfirm(totpCode.trim());
			totpSecret = '';
			totpUri = '';
			totpCode = '';
			status = await getAuthStatus();
			notice = tr('twoFactor.enabled');
		} catch (cause) {
			error = errorMessage(cause, tr('twoFactor.codeError'));
		} finally {
			totpBusy = false;
		}
	}

	async function disableTotp() {
		error = null;
		notice = null;
		if (!totpPassword) {
			error = tr('twoFactor.passwordRequired');
			return;
		}
		totpBusy = true;
		try {
			await totpDisable(totpPassword);
			totpPassword = '';
			status = await getAuthStatus();
			notice = tr('twoFactor.disabled');
		} catch (cause) {
			error = errorMessage(cause, tr('twoFactor.disableError'));
		} finally {
			totpBusy = false;
		}
	}

	function sessionReference(id: string): string {
		const reference = id.replace(/^ses_/, '').toUpperCase();
		for (let length = 6; length < reference.length; length += 2) {
			const suffix = reference.slice(-length);
			if (
				!sessions.some((session) => session.id !== id && session.id.toUpperCase().endsWith(suffix))
			)
				return suffix;
		}
		return reference;
	}

	async function closeSession(session: BrowserSession) {
		if (session.current || revokingOthers || closingSession) return;
		const date = formatDate(session.created_at, true);
		const reference = sessionReference(session.id);
		const confirmed = await askConfirm({
			title: tr('account.signOut'),
			message: date
				? tr('session.closePromptDate', { id: reference, date })
				: tr('session.closePrompt', { id: reference }),
			confirmLabel: tr('account.signOut'),
			danger: true
		});
		if (!confirmed || revokingOthers || closingSession) return;
		closingSession = session.id;
		error = null;
		notice = null;
		try {
			await closeBrowserSession(session.id);
			sessions = sessions.filter((current) => current.id !== session.id);
			notice = tr('session.closed');
			await tick();
			sessionsHeading?.focus();
		} catch (cause) {
			error = errorMessage(cause, tr('account.signOutFailed'));
		} finally {
			closingSession = null;
		}
	}

	async function closeOtherSessions() {
		if (
			!(await askConfirm({
				title: tr('session.closeOthers'),
				message: tr('session.confirmOthers'),
				confirmLabel: tr('session.closeAll')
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
					? tr('session.noneToClose')
					: pluralMessage(result.revoked, 'session.closedOne', 'session.closedOther');
		} catch (cause) {
			error = errorMessage(cause, tr('session.closeOthersError'));
		} finally {
			revokingOthers = false;
		}
	}

	function roleLabel(role: string): string {
		return role === 'admin' ? tr('account.adminRole') : tr('account.userRole');
	}

	function formatDate(value?: string, includeSeconds = false): string {
		if (!value) return '';
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleString(locale.language, {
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

<svelte:head><title>{tr(accessTitle)} · Audiofonyx</title></svelte:head>

<div class="access-view mx-auto max-w-[1320px]">
	<header class="access-heading">
		<h1>{tr(accessTitle)}</h1>
		{#if error}
			<p class="text-xs text-danger" role="alert">{error}</p>
		{:else if notice}
			<p class="text-xs text-accent" role="status">{notice}</p>
		{/if}
	</header>

	{#if !loading && status && user}
		{#if accessView === 'usuarios'}
			<nav class="access-nav" aria-label={tr('nav.admin')}>
				<a href={resolve('/settings')}>{tr('account.adminBack')}</a>
			</nav>
		{:else}
			<nav class="access-nav" aria-label={tr('account.profileSections')}>
				{#each accessViews.filter((choice) => choice.id !== 'usuarios') as choice (choice.id)}
					<a
						href={resolve(`/access?vista=${choice.id}`)}
						aria-current={choice.id === accessView ? 'page' : undefined}
					>
						{tr(choice.label)}
					</a>
				{/each}
			</nav>
		{/if}
	{/if}

	{#if tokenModalOpen}
		<Modal
			title={tr(
				credentialKind === 'subsonic'
					? issuedToken
						? 'credentials.created'
						: 'credentials.create'
					: issuedToken
						? 'tokens.created'
						: 'tokens.createTitle'
			)}
			description={tr(
				issuedToken
					? 'credentials.copyOnce'
					: credentialKind === 'subsonic'
						? 'credentials.help'
						: 'credentials.mediaHelp'
			)}
			onclose={closeTokenModal}
		>
			{#snippet footer()}
				{#if issuedToken}
					<button
						type="button"
						onclick={closeTokenModal}
						class="rounded-[.58rem] bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong"
					>
						{tr('action.done')}
					</button>
				{:else}
					<button
						type="button"
						onclick={closeTokenModal}
						disabled={creatingToken}
						class="rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
					>
						{tr('action.cancel')}
					</button>
					<button
						type="submit"
						form="new-token-form"
						disabled={creatingToken ||
							!tokenLabel.trim() ||
							!credentialPassword ||
							(credentialNeedsTOTP && !credentialTOTP.trim())}
						class="inline-flex items-center gap-2 rounded-[.58rem] bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:opacity-40"
					>
						{#if creatingToken}
							<LoaderCircle class="animate-spin" size={13} />
						{:else}
							<Plus size={13} />
						{/if}
						{tr(credentialKind === 'subsonic' ? 'credentials.create' : 'tokens.create')}
					</button>
				{/if}
			{/snippet}

			{#if issuedToken}
				<div class="rounded-2xl border border-accent/30 bg-accent/5 p-4">
					<p class="text-sm font-medium text-ink">
						{tr(credentialKind === 'subsonic' ? 'credentials.copyNow' : 'tokens.copyNow')}
					</p>
					<p class="mt-1 text-xs leading-relaxed text-muted">
						{tr(credentialKind === 'subsonic' ? 'credentials.lost' : 'tokens.lost')}
					</p>
					{#if issuedUsername}
						<div class="mt-3 flex items-center gap-2">
							<textarea
								bind:this={issuedUsernameField}
								value={issuedUsername}
								aria-label={tr('auth.username')}
								readonly
								rows="1"
								spellcheck="false"
								class="min-w-0 flex-1 resize-none rounded-xl border border-line bg-surface px-3 py-2 font-mono text-xs text-ink"
							></textarea>
							<button
								type="button"
								aria-label={tr('credentials.copyUsername')}
								onclick={() => void copyToken('username')}
								aria-disabled={copyingToken}
								class="min-h-9 shrink-0 rounded-lg border border-line bg-surface px-2.5 text-xs text-muted hover:text-ink"
							>
								{copiedUsername ? tr('action.copied') : tr('credentials.copyUsername')}
							</button>
						</div>
					{/if}
					<div class="mt-3 flex items-center gap-2">
						<textarea
							bind:this={issuedTokenField}
							value={issuedToken}
							aria-label={tr(
								credentialKind === 'subsonic' ? 'auth.password' : 'tokens.issuedValue'
							)}
							readonly
							rows="2"
							spellcheck="false"
							class="min-w-0 flex-1 resize-none rounded-xl border border-line bg-surface px-3 py-2 font-mono text-xs break-all text-ink"
						></textarea>
						<button
							type="button"
							onclick={() => void copyToken()}
							aria-disabled={copyingToken}
							class="inline-flex shrink-0 items-center gap-1 rounded-[.58rem] border border-line bg-surface px-2.5 py-1.5 text-xs text-muted transition hover:text-ink"
						>
							<Copy size={12} />
							{copied
								? tr('action.copied')
								: tr(credentialKind === 'subsonic' ? 'credentials.copyPassword' : 'action.copy')}
						</button>
					</div>
					{#if copied}
						<p class="mt-2 text-xs text-success" role="status">
							{tr(credentialKind === 'subsonic' ? 'credentials.passwordCopied' : 'tokens.copied')}
						</p>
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
						<label for="token-label" class="text-xs font-medium text-muted">
							{tr(credentialKind === 'subsonic' ? 'credentials.deviceName' : 'tokens.label')}
						</label>
						<input
							id="token-label"
							bind:value={tokenLabel}
							placeholder={tr(
								credentialKind === 'subsonic' ? 'credentials.deviceExample' : 'tokens.example'
							)}
							autocomplete="off"
							class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/40 focus:outline-none"
						/>
						<p class="mt-1.5 text-xs text-faint">
							{tr(
								credentialKind === 'subsonic' ? 'credentials.deviceNameHelp' : 'tokens.labelHelp'
							)}
						</p>
					</div>
					<label class="block text-xs font-medium text-muted">
						{tr('password.current')}
						<input
							type="password"
							bind:value={credentialPassword}
							required
							autocomplete="current-password"
							class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink focus-visible:outline-2 focus-visible:outline-accent"
						/>
					</label>
					{#if credentialNeedsTOTP}
						<label class="block text-xs font-medium text-muted">
							{tr('credentials.totp')}
							<input
								type="text"
								bind:value={credentialTOTP}
								required
								autocomplete="one-time-code"
								inputmode="numeric"
								pattern="[0-9]{6}"
								maxlength="6"
								class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink focus-visible:outline-2 focus-visible:outline-accent"
							/>
						</label>
					{/if}
					{#if credentialKind === 'media'}
						<label class="block text-xs font-medium text-muted">
							{tr('credentials.expiryDays')}
							<input
								type="number"
								bind:value={tokenExpiry}
								min="1"
								max="365"
								step="1"
								placeholder="90"
								class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink focus-visible:outline-2 focus-visible:outline-accent"
							/>
							<span class="mt-1.5 block text-xs text-faint">{tr('credentials.expiryHelp')}</span>
						</label>
					{/if}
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
			title={editingUser
				? tr('account.editUser', { name: editingUser.username })
				: tr('account.addUser')}
			description={editingUser ? tr('account.editUserHelp') : tr('account.createUserHelp')}
			onclose={closeUserModal}
		>
			{#snippet footer()}
				<button
					type="button"
					onclick={closeUserModal}
					disabled={creatingUser}
					class="rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
				>
					{tr('action.cancel')}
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
					{editingUser ? tr('action.save') : tr('account.createUser')}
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
					<label for="new-user-name" class="text-xs font-medium text-muted">
						{tr('auth.username')}
					</label>
					<input
						id="new-user-name"
						bind:value={newUsername}
						placeholder={tr('account.username')}
						autocomplete="off"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/40 focus:outline-none"
					/>
				</div>
				{#if !editingUser}
					<div>
						<label for="new-user-password" class="text-xs font-medium text-muted">
							{tr('auth.password')}
						</label>
						<input
							id="new-user-password"
							bind:value={newPassword}
							type="password"
							placeholder={tr('account.newPassMin')}
							autocomplete="new-password"
							class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink placeholder:text-faint focus:border-accent/40 focus:outline-none"
						/>
					</div>
				{/if}
				<div>
					<label for="new-user-role" class="text-xs font-medium text-muted">
						{tr('account.role')}
					</label>
					<select
						id="new-user-role"
						bind:value={newRole}
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink focus:border-accent/40 focus:outline-none"
					>
						<option value="listener">{tr('account.userScope')}</option>
						<option value="admin">{tr('account.adminScope')}</option>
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
								{#if avatar}<img src={avatar} alt="" />{:else}<UserRound
										size={32}
										aria-hidden="true"
									/>{/if}
							</div>
							<div class="min-w-0">
								<h2 dir="auto" class="font-display text-lg font-semibold break-all text-ink">
									{user.username}
								</h2>
								<p class="text-xs text-muted">{roleLabel(user.role)}</p>
							</div>
						</div>
						<div class="mt-3 flex flex-wrap items-center gap-2">
							<input
								type="file"
								accept={avatarAccept}
								class="hidden"
								bind:this={avatarInput}
								onchange={(event) => {
									const file = event.currentTarget.files?.[0];
									event.currentTarget.value = '';
									if (file) void editAvatar(file);
								}}
							/>
							<button
								type="button"
								class="profile-photo-button"
								disabled={avatarBusy}
								onclick={() => avatarInput?.click()}
							>
								{avatar ? tr('avatar.change') : tr('avatar.add')}
							</button>
							{#if avatar}<button
									type="button"
									class="profile-photo-button"
									disabled={avatarBusy}
									onclick={() => void editAvatar()}
								>
									{tr('avatar.remove')}
								</button>{/if}
							<span class="text-xs text-muted">{tr('avatar.help')}</span>
						</div>
						{#if avatarError}<p class="mt-2 text-xs text-danger" role="alert">{avatarError}</p>{/if}
					</section>
				{/if}

				{#if accessView === 'apariencia'}
					<LanguagePicker />
					<section id="apariencia" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
						<h2 class="font-display text-lg font-semibold text-ink">{tr('account.theme')}</h2>
						<div class="library-workbar">
							<div class="native-library-tabs" role="group" aria-label={tr('account.themeLabel')}>
								{#each themes as mode (mode)}
									<button
										type="button"
										aria-pressed={theme === mode}
										onclick={() => selectTheme(mode)}
									>
										{mode === 'light'
											? tr('account.light')
											: mode === 'dark'
												? tr('account.dark')
												: tr('account.system')}
									</button>
								{/each}
							</div>
						</div>
					</section>
					<AccentPicker
						labels={{
							title: tr('accent.title'),
							description: tr('accent.description'),
							reset: tr('accent.reset'),
							colors: {
								green: tr('accent.green'),
								blue: tr('accent.blue'),
								violet: tr('accent.violet'),
								amber: tr('accent.amber')
							}
						}}
					/>
				{/if}

				{#if isAdmin && accessView === 'usuarios'}
					<section id="usuarios" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
						<div class="flex flex-wrap items-center justify-between gap-3">
							<button
								type="button"
								onclick={() => openUserModal()}
								class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line-strong px-3 py-1.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:text-accent"
							>
								<Plus size={13} />
								{tr('account.addUser')}
							</button>
						</div>
						<p class="mt-1 text-sm text-muted">
							<strong class="font-medium text-ink">{tr('account.adminRole')}</strong>{tr(
								'account.adminCapabilities'
							)}
							<strong class="font-medium text-ink">{tr('account.userRole')}</strong>{tr(
								'account.userCapabilities'
							)}
						</p>

						<ul class="mt-4 divide-y divide-line/70">
							{#each users as listed (listed.id)}
								<li class="flex flex-wrap items-center gap-x-3 gap-y-1 py-2.5">
									<div class="min-w-0 flex-[1_1_10rem]">
										<p class="truncate text-sm text-ink">
											{listed.username}
											{#if listed.id === user.id}
												<span class="text-xs text-faint"> · {tr('account.self')}</span>
											{/if}
										</p>
										<p class="mt-0.5 text-xs text-faint">
											{roleLabel(listed.role)} · {formatDate(listed.created_at)}
										</p>
									</div>
									{#if listed.id !== user.id}
										<div class="ms-auto flex flex-wrap items-center gap-1.5">
											<button
												type="button"
												disabled={deletingUser !== null}
												onclick={() => openUserModal(listed)}
												aria-label={tr('account.editUser', { name: listed.username })}
												class="inline-flex items-center gap-1 rounded-[.58rem] border border-line px-2.5 py-1.5 text-xs text-accent hover:border-accent/40 disabled:opacity-40"
											>
												<Pencil size={12} aria-hidden="true" />
												{tr('action.edit')}
											</button>
											<button
												type="button"
												disabled={deletingUser !== null}
												onclick={() => void removeUser(listed)}
												aria-label={tr('account.deleteUser', { name: listed.username })}
												class="inline-flex items-center gap-1 rounded-[.58rem] border border-line px-2.5 py-1.5 text-xs text-muted hover:border-danger/40 hover:text-danger disabled:opacity-40"
											>
												<Trash2 size={12} aria-hidden="true" />
												{tr('action.remove')}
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
									{tr('tokens.title')}
								</h2>
							</div>
							<button
								type="button"
								onclick={() => openTokenModal('media')}
								disabled={credentialsLoading || Boolean(mediaTokenListError)}
								class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line-strong px-3 py-1.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:text-accent"
							>
								<Plus size={13} />
								{tr('tokens.create')}
							</button>
						</div>
						<p class="mt-1 text-sm text-muted">
							{tr('tokens.httpClients')}
							<code class="text-ink/80"> Authorization: Bearer &lt;token&gt; </code>{tr(
								'tokens.hashHelp'
							)}
						</p>
						{#if credentialsLoading}
							<p class="mt-4 text-sm text-muted" role="status">{tr('settings.checking')}</p>
						{:else if mediaTokenListError}
							<p class="mt-3 text-sm text-danger" role="alert">{mediaTokenListError}</p>
							<button
								type="button"
								class="mt-2 min-h-9 rounded-lg border border-line px-3 text-xs text-ink hover:border-accent"
								onclick={() => void loadCredentialLists()}
							>
								{tr('credentials.retry')}
							</button>
						{:else if tokens.length === 0}
							<p class="mt-4 text-sm text-muted">{tr('tokens.empty')}</p>
						{:else}
							<ul class="mt-4 divide-y divide-line/70">
								{#each tokens as token (token.id)}
									<li class="flex items-center gap-3 py-2.5">
										<div class="min-w-0 flex-1">
											<p class="truncate text-sm text-ink">
												{token.label || tr('tokens.untitled')}
											</p>
											<p class="mt-0.5 text-xs text-muted">
												{tr(
													token.scope === 'media'
														? 'credentials.mediaScope'
														: 'credentials.legacyScope'
												)}
												· {token.expires_at
													? tr('credentials.expiresOn', { date: formatDate(token.expires_at) })
													: tr('credentials.noExpiry')}
											</p>
											<p class="mt-0.5 text-xs text-faint">
												{formatDate(token.created_at)}
												{token.last_used_at
													? tr('tokens.lastUsed', { date: formatDate(token.last_used_at) })
													: tr('tokens.unused')}
											</p>
										</div>
										<button
											type="button"
											disabled={deletingToken === token.id}
											onclick={() => void revokeToken(token.id)}
											class="inline-flex shrink-0 items-center gap-1 rounded-[.58rem] border border-line px-2.5 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
										>
											<X size={12} />
											{tr('action.revoke')}
										</button>
									</li>
								{/each}
							</ul>
						{/if}
					</section>
					<section
						id="subsonic-credentials"
						class="mt-3 rounded-panel border border-line bg-surface p-3 sm:p-4"
					>
						<div class="flex flex-wrap items-center justify-between gap-3">
							<h2 class="flex items-center gap-2 font-display text-xl font-medium text-ink">
								<KeyRound size={16} class="text-accent" aria-hidden="true" />
								{tr('credentials.title')}
							</h2>
							<button
								type="button"
								onclick={() => openTokenModal('subsonic')}
								disabled={credentialsLoading || Boolean(subsonicError)}
								class="inline-flex min-h-9 items-center gap-1.5 rounded-lg border border-line-strong px-3 text-xs font-medium text-ink hover:border-accent/40 hover:text-accent disabled:opacity-40"
							>
								<Plus size={13} aria-hidden="true" />{tr('credentials.create')}
							</button>
						</div>
						<p class="mt-1 text-sm text-muted">{tr('credentials.help')}</p>
						{#if credentialsLoading}
							<p class="mt-4 text-sm text-muted" role="status">{tr('settings.checking')}</p>
						{:else if subsonicError}
							<p class="mt-3 text-sm text-danger" role="alert">{subsonicError}</p>
							<button
								type="button"
								onclick={() => void loadCredentialLists()}
								class="mt-2 min-h-9 rounded-lg border border-line px-3 text-xs text-ink hover:border-accent"
							>
								{tr('credentials.retry')}
							</button>
						{:else if subsonicCredentials.length === 0}
							<p class="mt-4 text-sm text-muted">{tr('credentials.empty')}</p>
						{:else}
							<ul class="mt-4 divide-y divide-line/70">
								{#each subsonicCredentials as credential (credential.id)}
									<li class="flex items-center gap-3 py-2.5">
										<div class="min-w-0 flex-1">
											<p dir="auto" class="truncate text-sm text-ink">{credential.label}</p>
											<p class="mt-0.5 text-xs break-all text-muted">
												{credential.username} · {formatDate(credential.created_at)}
											</p>
										</div>
										<button
											type="button"
											disabled={deletingToken !== null}
											onclick={() => void revokeToken(credential.id, 'subsonic')}
											class="inline-flex min-h-9 shrink-0 items-center gap-1 rounded-lg border border-line px-2.5 text-xs text-muted hover:border-danger/40 hover:text-danger disabled:opacity-40"
										>
											<X size={12} aria-hidden="true" />{tr('action.revoke')}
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
							{tr('password.title')}
						</h2>
						<form
							class="mt-3 grid gap-2 sm:grid-cols-3"
							onsubmit={(event) => {
								event.preventDefault();
								void updatePassword();
							}}
						>
							<div class="password-field">
								<label class="sr-only" for="current-password">{tr('password.current')}</label>
								<input
									id="current-password"
									bind:value={passwordCurrent}
									type={revealPassword.current ? 'text' : 'password'}
									autocapitalize="off"
									spellcheck="false"
									autocomplete="current-password"
									placeholder={tr('password.current')}
									class="h-10 w-full min-w-0 rounded-[.58rem] border border-line bg-canvas ps-4 pe-11 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
								/>
								<button
									type="button"
									class="password-toggle"
									aria-controls="current-password"
									aria-label={revealPassword.current
										? tr('password.hideCurrent')
										: tr('password.showCurrent')}
									onclick={() => (revealPassword.current = !revealPassword.current)}
								>
									{#if revealPassword.current}<EyeOff size={16} aria-hidden="true" />{:else}<Eye
											size={16}
											aria-hidden="true"
										/>{/if}
								</button>
							</div>
							<div class="password-field">
								<label class="sr-only" for="new-password">{tr('password.next')}</label>
								<input
									id="new-password"
									bind:value={passwordNew}
									type={revealPassword.next ? 'text' : 'password'}
									autocapitalize="off"
									spellcheck="false"
									autocomplete="new-password"
									placeholder={tr('password.nextShort')}
									class="h-10 w-full min-w-0 rounded-[.58rem] border border-line bg-canvas ps-4 pe-11 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
								/>
								<button
									type="button"
									class="password-toggle"
									aria-controls="new-password"
									aria-label={revealPassword.next
										? tr('password.hideNext')
										: tr('password.showNext')}
									onclick={() => (revealPassword.next = !revealPassword.next)}
								>
									{#if revealPassword.next}<EyeOff size={16} aria-hidden="true" />{:else}<Eye
											size={16}
											aria-hidden="true"
										/>{/if}
								</button>
							</div>
							<div class="password-field">
								<label class="sr-only" for="confirm-new-password">{tr('password.confirm')}</label>
								<input
									id="confirm-new-password"
									bind:value={passwordConfirm}
									type={revealPassword.confirm ? 'text' : 'password'}
									autocapitalize="off"
									spellcheck="false"
									autocomplete="new-password"
									placeholder={tr('password.confirmShort')}
									class="h-10 w-full min-w-0 rounded-[.58rem] border border-line bg-canvas ps-4 pe-11 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
								/>
								<button
									type="button"
									class="password-toggle"
									aria-controls="confirm-new-password"
									aria-label={revealPassword.confirm
										? tr('password.hideConfirm')
										: tr('password.showConfirm')}
									onclick={() => (revealPassword.confirm = !revealPassword.confirm)}
								>
									{#if revealPassword.confirm}<EyeOff size={16} aria-hidden="true" />{:else}<Eye
											size={16}
											aria-hidden="true"
										/>{/if}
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
								{tr('password.update')}
							</button>
						</form>
						<div class="my-5 border-t border-line"></div>
						<div class="flex items-center gap-2">
							<ShieldCheck size={16} class="text-accent" />
							<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
								{tr('twoFactor.title')}
							</h2>
						</div>
						<p class="mt-1 text-sm text-muted">
							{tr('twoFactor.description')}
						</p>
						{#if user?.totp_enabled}
							<p class="mt-2 text-xs font-medium text-mint">
								{tr('twoFactor.enabledFor', { name: user.username })}
							</p>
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
									placeholder={tr('twoFactor.disablePassword')}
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
									{tr('action.disable')}
								</button>
							</form>
						{:else if totpSecret}
							<div class="mt-3 space-y-2">
								<p class="text-xs text-muted">{tr('twoFactor.key')}</p>
								<code
									class="block rounded-lg border border-line bg-canvas px-3 py-2 font-mono text-xs break-all text-ink"
								>
									{totpSecret}
								</code>
								<p class="text-xs text-muted">{tr('twoFactor.compatible')}</p>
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
										placeholder={tr('auth.code')}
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
										{tr('action.confirm')}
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
								{tr('twoFactor.enable')}
							</button>
						{/if}
					</section>
					{#if user && passkeysAvailable(status?.passkey_origin)}
						<PasskeysPanel totpEnabled={user.totp_enabled} />
					{:else if user && status}
						<section class="rounded-panel border border-line bg-surface p-3 sm:p-4">
							<h2 class="font-display text-xl font-medium text-ink">{tr('passkeys.title')}</h2>
							<p class="mt-1 text-sm text-muted">{tr('passkeys.error.origin')}</p>
						</section>
					{/if}
				{/if}

				{#if accessView === 'sesiones'}
					<section id="sesiones" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
						<div class="flex flex-wrap items-center justify-between gap-3">
							<div>
								<h2
									bind:this={sessionsHeading}
									tabindex="-1"
									class="font-display text-xl font-medium tracking-[-0.02em] text-ink"
								>
									{tr('session.title')}
								</h2>
								<p class="mt-1 text-xs text-muted">
									{pluralMessage(sessions.length, 'session.countOne', 'session.countOther')}
									{tr('session.tokensSeparate')}
								</p>
							</div>
							{#if sessions.some((session) => !session.current)}
								<button
									type="button"
									disabled={revokingOthers || closingSession !== null}
									onclick={() => void closeOtherSessions()}
									class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
								>
									{revokingOthers ? tr('session.closing') : tr('session.closeOthers')}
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
											<span
												class="block text-xs font-medium {session.current
													? 'text-accent'
													: 'text-ink'}"
											>
												{session.current ? tr('session.this') : tr('session.other')}
												<span class="font-mono font-normal text-faint">
													· {sessionReference(session.id)}
												</span>
											</span>
											<span class="block text-xs text-faint">
												{tr('session.dates', {
													start: formatDate(session.created_at, true),
													end: formatDate(session.expires_at)
												})}
											</span>
										</div>
										{#if !session.current}
											<button
												type="button"
												class="ms-auto min-h-8 rounded-[.58rem] border border-line px-2.5 text-xs text-muted hover:border-danger/40 hover:text-danger disabled:opacity-40"
												aria-label={tr('session.closeOne', { id: sessionReference(session.id) })}
												disabled={revokingOthers || closingSession !== null}
												onclick={() => void closeSession(session)}
											>
												{closingSession === session.id
													? tr('session.closing')
													: tr('account.signOut')}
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
	.access-heading,
	.access-nav {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
	}
	.access-heading {
		margin: 0 0 0.58rem;
	}
	.access-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.access-heading p {
		min-width: 0;
		max-width: 34rem;
		overflow-wrap: anywhere;
	}
	.access-nav {
		justify-content: flex-start;
		gap: 0.2rem 0.35rem;
		padding-bottom: 0.4rem;
		border-bottom: 1px solid var(--line);
	}
	.access-nav a {
		border-radius: 0.5rem;
		padding: 0.45rem 0.5rem;
		color: var(--native-copy);
		font-size: 0.77rem;
	}
	.access-nav a:hover,
	.access-nav a[aria-current='page'] {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.profile-avatar {
		width: 62px;
		height: 62px;
		display: grid;
		place-items: center;
		overflow: hidden;
		border-radius: 50%;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.profile-avatar img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.profile-photo-button {
		min-height: 35px;
		padding: 0.3rem 0.6rem;
		border: 1px solid var(--line);
		border-radius: 0.5rem;
		font-size: 0.76rem;
	}
	.profile-photo-button:hover {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.password-field {
		position: relative;
		min-width: 0;
	}
	.password-toggle {
		position: absolute;
		inset-block: 4px;
		inset-inline-end: 4px;
		width: 33px;
		display: grid;
		place-items: center;
		border-radius: 0.42rem;
		color: var(--muted);
	}
	.password-toggle:hover,
	.password-toggle:focus-visible {
		color: var(--native-mint);
		background: var(--native-mint-low);
	}
	.access-view section {
		scroll-margin-top: 5rem;
		min-width: 0;
	}
	.access-view :global(:is(button, a, select, input):focus-visible) {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
</style>
