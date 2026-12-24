<script lang="ts">
	import { avatarAccept, isAvatarFile } from '#lib/avatar-file.js';
	import { copyIssuedToken } from '#lib/copy-issued-token.js';
	import AccentPicker from '#lib/components/AccentPicker.svelte';
	import PasskeysPanel from '#lib/components/PasskeysPanel.svelte';
	import { passkeysAvailable } from '#lib/passkeys.js';
	import SetupLanguageMenu from '#lib/components/SetupLanguageMenu.svelte';
	import SettingsFrame from '#lib/components/SettingsFrame.svelte';
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { onMount, tick } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { page } from '$app/state';
	import { personalLinks } from '#lib/admin-navigation.js';
	import {
		Copy,
		Eye,
		EyeOff,
		KeyRound,
		Languages,
		LoaderCircle,
		Lock,
		Monitor,
		Palette,
		Pencil,
		Plus,
		ShieldCheck,
		SunMoon,
		Trash2,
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
		getPlaylists,
		getPodcasts,
		getStarred,
		getUsers,
		listMusicRequests,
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
	let passwordModalOpen = $state(false);
	let passwordError = $state<string | null>(null);
	let revokingOthers = $state(false);
	let closingSession = $state<string | null>(null);
	let sessionList = $state<HTMLUListElement>();
	let totpSecret = $state('');
	let totpUri = $state('');
	let totpCode = $state('');
	let totpPassword = $state('');
	let totpBusy = $state(false);
	let totpModalOpen = $state(false);
	let totpError = $state<string | null>(null);
	type Figure = 'favorites' | 'playlists' | 'podcasts' | 'requests';
	/** What the listener has, one request each: a failed one leaves its dash. */
	let figures = $state<Partial<Record<Figure, number>>>({});

	let user = $derived(status?.user);
	let isAdmin = $derived(user?.role === 'admin');

	const accountViews = personalLinks().map((link) => link.id);
	let accessView = $derived.by(() => {
		const requested = page.url.searchParams.get('vista') ?? '';
		if (requested === 'usuarios' && isAdmin) return 'usuarios';
		return accountViews.find((view) => view === requested) ?? 'cuenta';
	});

	let avatar = $state('');
	let avatarError = $state('');
	let avatarBusy = $state(false);
	let avatarInput = $state<HTMLInputElement>();
	let theme = $state<'light' | 'dark' | 'system'>('dark');

	function openPasswordModal() {
		passwordError = null;
		notice = null;
		passwordModalOpen = true;
	}

	function closePasswordModal() {
		if (changingPassword) return;
		passwordModalOpen = false;
		passwordError = null;
		passwordCurrent = '';
		passwordNew = '';
		passwordConfirm = '';
		revealPassword = { current: false, next: false, confirm: false };
	}

	function openTotpModal() {
		totpError = null;
		notice = null;
		totpModalOpen = true;
		if (!user?.totp_enabled) void setupTotp();
	}

	function closeTotpModal() {
		if (totpBusy) return;
		totpModalOpen = false;
		totpError = null;
		totpSecret = '';
		totpUri = '';
		totpCode = '';
		totpPassword = '';
	}

	$effect(() => {
		if (accessView !== 'cuenta' || !user?.id) return;
		const controller = new AbortController();
		const count = (figure: Figure, request: Promise<number>) =>
			request
				.then((value) => {
					if (!controller.signal.aborted) figures[figure] = value;
				})
				.catch(() => {});
		void count(
			'favorites',
			getStarred(controller.signal).then(({ tracks }) => tracks.length)
		);
		void count(
			'playlists',
			getPlaylists(controller.signal).then(({ playlists }) => playlists.length)
		);
		void count(
			'podcasts',
			getPodcasts(controller.signal).then(({ podcasts }) => podcasts.length)
		);
		void count(
			'requests',
			listMusicRequests(controller.signal).then(({ requests }) => requests.length)
		);
		return () => controller.abort();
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
		passwordError = null;
		notice = null;
		if (!passwordCurrent || !passwordNew) {
			passwordError = tr('password.missing');
			return;
		}
		if (passwordNew !== passwordConfirm) {
			passwordError = tr('password.mismatch');
			return;
		}
		changingPassword = true;
		try {
			await changePassword(passwordCurrent, passwordNew);
			changingPassword = false;
			closePasswordModal();
			notice = tr('password.updated');
			void getBrowserSessions()
				.then((result) => (sessions = result.sessions))
				.catch(() => {});
		} catch (cause) {
			passwordError = errorMessage(cause, tr('password.updateError'));
		} finally {
			changingPassword = false;
		}
	}

	async function setupTotp() {
		totpError = null;
		notice = null;
		totpBusy = true;
		try {
			const result = await totpSetup();
			totpSecret = result.secret;
			totpUri = result.otpauth_uri;
			totpCode = '';
		} catch (cause) {
			totpError = errorMessage(cause, tr('twoFactor.setupError'));
		} finally {
			totpBusy = false;
		}
	}

	async function confirmTotp() {
		totpError = null;
		notice = null;
		if (!totpCode.trim()) {
			totpError = tr('twoFactor.codeRequired');
			return;
		}
		totpBusy = true;
		try {
			await totpConfirm(totpCode.trim());
			status = await getAuthStatus();
			totpBusy = false;
			closeTotpModal();
			notice = tr('twoFactor.enabled');
		} catch (cause) {
			totpError = errorMessage(cause, tr('twoFactor.codeError'));
		} finally {
			totpBusy = false;
		}
	}

	async function disableTotp() {
		totpError = null;
		notice = null;
		if (!totpPassword) {
			totpError = tr('twoFactor.passwordRequired');
			return;
		}
		totpBusy = true;
		try {
			await totpDisable(totpPassword);
			status = await getAuthStatus();
			totpBusy = false;
			closeTotpModal();
			notice = tr('twoFactor.disabled');
		} catch (cause) {
			totpError = errorMessage(cause, tr('twoFactor.disableError'));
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
			sessionList?.focus();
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

	const joined = (...parts: string[]) => parts.filter(Boolean).join(' · ');

	/** The texts of these details start with their own separator. */
	const bare = (text: string) => text.replace(/^\s*·\s*/, '');

	function formatDay(value: string): string {
		return new Date(value).toLocaleDateString(locale.language, { dateStyle: 'long' });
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

{#snippet userAction()}
	<button type="button" class="ui-button ui-button--main" onclick={() => openUserModal()}>
		<Plus size={15} aria-hidden="true" />{tr('account.addUser')}
	</button>
{/snippet}

<SettingsFrame
	area={accessView === 'usuarios' ? 'admin' : 'account'}
	current={accessView}
	{error}
	{notice}
	onretry={status ? undefined : () => void load()}
	action={accessView === 'usuarios' ? userAction : undefined}
>
	{#if loading}
		<div class="ui-sheet h-64 motion-safe:animate-pulse" aria-hidden="true"></div>
	{:else if status && user}
		{#if accessView === 'cuenta'}
			<section class="ui-sheet me">
				<span class="ui-row__icon photo">
					{#if avatar}<img src={avatar} alt="" />{:else}{user.username.charAt(0)}{/if}
				</span>
				<div class="ui-text">
					<b dir="auto" title={user.username}>{user.username}</b>
					<small>
						{joined(
							roleLabel(user.role),
							tr('account.since', { date: formatDay(user.created_at) })
						)}
					</small>
				</div>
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
				{#if avatar}
					<button
						type="button"
						class="ui-button"
						disabled={avatarBusy}
						onclick={() => void editAvatar()}
					>
						{tr('avatar.remove')}
					</button>
				{/if}
				<button
					type="button"
					class="ui-button ui-button--main"
					disabled={avatarBusy}
					title={tr('avatar.help')}
					onclick={() => avatarInput?.click()}
				>
					{avatar ? tr('avatar.change') : tr('avatar.add')}
				</button>
			</section>
			{#if avatarError}<div class="ui-alert" role="alert"><p>{avatarError}</p></div>{/if}
			<section class="ui-sheet">
				<dl class="ui-figures">
					{#each [['favorites', 'home.favorites'], ['playlists', 'collection.inventory'], ['podcasts', 'nav.podcasts'], ['requests', 'nav.requests']] as const as [figure, label] (figure)}
						<div>
							<dt>{tr(label)}</dt>
							<dd>
								{figures[figure] === undefined
									? '—'
									: figures[figure].toLocaleString(locale.language)}
							</dd>
						</div>
					{/each}
				</dl>
			</section>
		{:else if accessView === 'seguridad'}
			<section class="ui-sheet">
				<ul>
					<li class="ui-row">
						<span class="ui-row__icon"><Lock size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b>{tr('auth.password')}</b>
							<small>{tr('password.rowHelp')}</small>
						</span>
						<button
							type="button"
							class="ui-button ui-button--small"
							aria-label={tr('password.title')}
							onclick={openPasswordModal}
						>
							{tr('action.change')}
						</button>
					</li>
					<li class="ui-row">
						<span class="ui-row__icon"><ShieldCheck size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b>{tr('twoFactor.title')}</b>
							<small title={tr('twoFactor.description')}>{tr('twoFactor.rowHelp')}</small>
						</span>
						<span class="ui-row__actions">
							<span class={['ui-state', user.totp_enabled && 'ui-state--ok']}>
								{tr(user.totp_enabled ? 'twoFactor.on' : 'twoFactor.off')}
							</span>
							<button
								type="button"
								class="ui-button ui-button--small"
								aria-label={`${tr(user.totp_enabled ? 'action.disable' : 'action.enable')}: ${tr('twoFactor.title')}`}
								onclick={openTotpModal}
							>
								{tr(user.totp_enabled ? 'action.disable' : 'action.enable')}
							</button>
						</span>
					</li>
				</ul>
				<h2 class="ui-group">{tr('passkeys.title')}</h2>
				<ul>
					{#if passkeysAvailable(status.passkey_origin)}
						<PasskeysPanel totpEnabled={user.totp_enabled} />
					{:else}
						<li class="empty">{tr('passkeys.error.origin')}</li>
					{/if}
				</ul>
			</section>
		{:else if accessView === 'sesiones'}
			<section class="ui-sheet">
				<ul bind:this={sessionList} tabindex="-1" aria-label={tr('session.title')}>
					{#each sessions as session (session.id)}
						<li class="ui-row">
							<span class="ui-row__icon"><Monitor size={18} aria-hidden="true" /></span>
							<span class="ui-text">
								<b>
									{session.current ? tr('session.this') : tr('session.other')}
									<span class="reference">{sessionReference(session.id)}</span>
								</b>
								<small>
									{tr('session.dates', {
										start: formatDate(session.created_at),
										end: formatDate(session.expires_at)
									})}
								</small>
							</span>
							{#if session.current}
								<span class="ui-state ui-state--ok">{tr('session.now')}</span>
							{:else}
								<button
									type="button"
									class="ui-icon-button ui-icon-button--danger"
									aria-label={tr('session.closeOne', { id: sessionReference(session.id) })}
									title={tr('account.signOut')}
									disabled={revokingOthers || closingSession !== null}
									onclick={() => void closeSession(session)}
								>
									{#if closingSession === session.id}
										<LoaderCircle class="motion-safe:animate-spin" size={16} aria-hidden="true" />
									{:else}
										<X size={16} aria-hidden="true" />
									{/if}
								</button>
							{/if}
						</li>
					{/each}
				</ul>
			</section>
			{#if sessions.some((session) => !session.current)}
				<div class="ui-end">
					<button
						type="button"
						class="ui-button ui-button--danger"
						disabled={revokingOthers || closingSession !== null}
						onclick={() => void closeOtherSessions()}
					>
						{revokingOthers ? tr('session.closing') : tr('session.closeOthers')}
					</button>
				</div>
			{/if}
		{:else if accessView === 'tokens'}
			<section class="ui-sheet" aria-busy={credentialsLoading}>
				<h2 class="ui-group">{tr('tokens.title')}</h2>
				<ul>
					{#each tokens as token (token.id)}
						{@const name = token.label || tr('tokens.untitled')}
						<li class="ui-row">
							<span class="ui-row__icon"><KeyRound size={18} aria-hidden="true" /></span>
							<span class="ui-text">
								<b dir="auto" title={name}>{name}</b>
								<small>
									{joined(
										bare(
											token.last_used_at
												? tr('tokens.lastUsed', { date: formatDate(token.last_used_at) })
												: tr('tokens.unused')
										),
										token.expires_at
											? tr('credentials.expiresOn', { date: formatDate(token.expires_at) })
											: tr('credentials.noExpiry'),
										tr(
											token.scope === 'media' ? 'credentials.mediaScope' : 'credentials.legacyScope'
										)
									)}
								</small>
							</span>
							{@render revoke(token.id, name, 'media')}
						</li>
					{:else}
						{@render credentialsState(mediaTokenListError, tr('tokens.empty'))}
					{/each}
				</ul>
				<h2 class="ui-group">{tr('credentials.title')}</h2>
				<ul>
					{#each subsonicCredentials as credential (credential.id)}
						<li class="ui-row">
							<span class="ui-row__icon"><KeyRound size={18} aria-hidden="true" /></span>
							<span class="ui-text">
								<b dir="auto" title={credential.label}>{credential.label}</b>
								<small>{joined(credential.username, formatDate(credential.created_at))}</small>
							</span>
							{@render revoke(credential.id, credential.label, 'subsonic')}
						</li>
					{:else}
						{@render credentialsState(subsonicError, tr('credentials.empty'))}
					{/each}
				</ul>
			</section>
			<div class="ui-end flex-wrap gap-2">
				<button
					type="button"
					class="ui-button"
					disabled={credentialsLoading || Boolean(subsonicError)}
					onclick={() => openTokenModal('subsonic')}
				>
					{tr('credentials.create')}
				</button>
				<button
					type="button"
					class="ui-button ui-button--main"
					disabled={credentialsLoading || Boolean(mediaTokenListError)}
					onclick={() => openTokenModal('media')}
				>
					<Plus size={15} aria-hidden="true" />{tr('tokens.create')}
				</button>
			</div>
		{:else if accessView === 'apariencia'}
			<section class="ui-sheet">
				<ul>
					<li class="ui-row">
						<span class="ui-row__icon"><SunMoon size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b>{tr('account.theme')}</b>
							<small>{tr('account.themeHelp')}</small>
						</span>
						<div class="ui-tabs" role="group" aria-label={tr('account.themeLabel')}>
							{#each [['light', 'account.light'], ['dark', 'account.dark'], ['system', 'account.system']] as const as [mode, label] (mode)}
								<button
									type="button"
									aria-pressed={theme === mode}
									onclick={() => selectTheme(mode)}
								>
									{tr(label)}
								</button>
							{/each}
						</div>
					</li>
					<li class="ui-row">
						<span class="ui-row__icon"><Palette size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b>{tr('accent.title')}</b>
							<small>{tr('accent.description')}</small>
						</span>
						<AccentPicker />
					</li>
					<li class="ui-row">
						<span class="ui-row__icon"><Languages size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b>{tr('locale.title')}</b>
							<small>{tr('locale.localPreference')}</small>
						</span>
						<SetupLanguageMenu />
					</li>
				</ul>
			</section>
		{:else if accessView === 'usuarios'}
			<section class="ui-sheet">
				<ul>
					{#each users as listed (listed.id)}
						<li class="ui-row">
							<span class="ui-row__icon" aria-hidden="true">{listed.username.charAt(0)}</span>
							<span class="ui-text">
								<b dir="auto" title={listed.username}>
									{listed.username}{listed.id === user.id ? ` · ${tr('account.self')}` : ''}
								</b>
								<small>
									{joined(
										roleLabel(listed.role),
										tr('account.since', { date: formatDay(listed.created_at) })
									)}
								</small>
							</span>
							{#if listed.id !== user.id}
								<span class="ui-row__actions">
									<button
										type="button"
										class="ui-icon-button"
										disabled={deletingUser !== null}
										aria-label={tr('account.editUser', { name: listed.username })}
										title={tr('action.edit')}
										onclick={() => openUserModal(listed)}
									>
										<Pencil size={16} aria-hidden="true" />
									</button>
									<button
										type="button"
										class="ui-icon-button ui-icon-button--danger"
										disabled={deletingUser !== null}
										aria-label={tr('account.deleteUser', { name: listed.username })}
										title={tr('action.remove')}
										onclick={() => void removeUser(listed)}
									>
										<Trash2 size={16} aria-hidden="true" />
									</button>
								</span>
							{/if}
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	{/if}
</SettingsFrame>

{#snippet revoke(id: string, name: string, kind: 'media' | 'subsonic')}
	<button
		type="button"
		class="ui-icon-button ui-icon-button--danger"
		disabled={deletingToken !== null}
		aria-label={`${tr('action.revoke')}: ${name}`}
		title={tr('action.revoke')}
		onclick={() => void revokeToken(id, kind)}
	>
		<Trash2 size={16} aria-hidden="true" />
	</button>
{/snippet}

{#snippet credentialsState(problem: string | null, empty: string)}
	<li class="empty" role={problem ? 'alert' : undefined}>
		{credentialsLoading ? tr('settings.loading') : (problem ?? empty)}
		{#if problem}
			<button
				type="button"
				class="ui-button ui-button--small"
				onclick={() => void loadCredentialLists()}
			>
				{tr('credentials.retry')}
			</button>
		{/if}
	</li>
{/snippet}

{#snippet secret(
	id: string,
	name: string,
	field: 'current' | 'next' | 'confirm',
	show: string,
	hide: string
)}
	<div class="ui-field secret">
		<label for={id}>{name}</label>
		{#if field === 'current'}
			<input
				{id}
				bind:value={passwordCurrent}
				type={revealPassword.current ? 'text' : 'password'}
				autocapitalize="off"
				spellcheck="false"
				autocomplete="current-password"
			/>
		{:else if field === 'next'}
			<input
				{id}
				bind:value={passwordNew}
				type={revealPassword.next ? 'text' : 'password'}
				autocapitalize="off"
				spellcheck="false"
				autocomplete="new-password"
			/>
		{:else}
			<input
				{id}
				bind:value={passwordConfirm}
				type={revealPassword.confirm ? 'text' : 'password'}
				autocapitalize="off"
				spellcheck="false"
				autocomplete="new-password"
			/>
		{/if}
		<button
			type="button"
			class="ui-icon-button"
			aria-controls={id}
			aria-label={revealPassword[field] ? hide : show}
			onclick={() => (revealPassword[field] = !revealPassword[field])}
		>
			{#if revealPassword[field]}
				<EyeOff size={16} aria-hidden="true" />
			{:else}
				<Eye size={16} aria-hidden="true" />
			{/if}
		</button>
	</div>
{/snippet}

{#if passwordModalOpen}
	<Modal
		size="sm"
		title={tr('password.title')}
		description={tr('password.rowHelp')}
		onclose={closePasswordModal}
	>
		{#snippet footer()}
			<button
				type="button"
				class="ui-button"
				disabled={changingPassword}
				onclick={closePasswordModal}
			>
				{tr('action.cancel')}
			</button>
			<button
				type="submit"
				form="password-form"
				class="ui-button ui-button--main"
				disabled={changingPassword}
			>
				{#if changingPassword}
					<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
				{/if}
				{tr('action.change')}
			</button>
		{/snippet}
		<form
			id="password-form"
			class="space-y-3"
			onsubmit={(event) => {
				event.preventDefault();
				void updatePassword();
			}}
		>
			{@render secret(
				'current-password',
				tr('password.current'),
				'current',
				tr('password.showCurrent'),
				tr('password.hideCurrent')
			)}
			{@render secret(
				'new-password',
				`${tr('password.next')} (${tr('account.newPassMin')})`,
				'next',
				tr('password.showNext'),
				tr('password.hideNext')
			)}
			{@render secret(
				'confirm-new-password',
				tr('password.confirm'),
				'confirm',
				tr('password.showConfirm'),
				tr('password.hideConfirm')
			)}
			{#if passwordError}
				<p class="text-sm text-danger" role="alert">{passwordError}</p>
			{/if}
		</form>
	</Modal>
{/if}

{#if totpModalOpen && user}
	{@const enabled = user.totp_enabled}
	<Modal
		size="sm"
		title={tr('twoFactor.title')}
		description={tr(enabled ? 'twoFactor.description' : 'twoFactor.addKey')}
		onclose={closeTotpModal}
	>
		{#snippet footer()}
			<button type="button" class="ui-button" disabled={totpBusy} onclick={closeTotpModal}>
				{tr('action.cancel')}
			</button>
			<button
				type="submit"
				form="totp-form"
				class={['ui-button', enabled ? 'ui-button--danger' : 'ui-button--main']}
				disabled={totpBusy || (!enabled && !totpSecret)}
			>
				{#if totpBusy}
					<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
				{/if}
				{tr(enabled ? 'action.disable' : 'action.enable')}
			</button>
		{/snippet}
		<form
			id="totp-form"
			class="space-y-3"
			onsubmit={(event) => {
				event.preventDefault();
				void (enabled ? disableTotp() : confirmTotp());
			}}
		>
			{#if enabled}
				<label class="ui-field">
					{tr('twoFactor.disablePassword')}
					<input bind:value={totpPassword} type="password" autocomplete="current-password" />
				</label>
			{:else if totpSecret}
				<div class="ui-field">
					{tr('twoFactor.key')}
					<code>{totpSecret}</code>
				</div>
				<div class="ui-field">
					{tr('twoFactor.compatible')}
					<code>{totpUri}</code>
				</div>
				<label class="ui-field">
					{tr('auth.code')}
					<input
						bind:value={totpCode}
						inputmode="numeric"
						autocomplete="one-time-code"
						maxlength={6}
						data-autofocus
					/>
				</label>
			{/if}
			{#if totpError}<p class="text-sm text-danger" role="alert">{totpError}</p>{/if}
		</form>
	</Modal>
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
				<button type="button" onclick={closeTokenModal} class="ui-button ui-button--main">
					{tr('action.done')}
				</button>
			{:else}
				<button type="button" onclick={closeTokenModal} disabled={creatingToken} class="ui-button">
					{tr('action.cancel')}
				</button>
				<button
					type="submit"
					form="new-token-form"
					disabled={creatingToken ||
						!tokenLabel.trim() ||
						!credentialPassword ||
						(credentialNeedsTOTP && !credentialTOTP.trim())}
					class="ui-button ui-button--main"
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
			<div>
				<p class="text-sm font-medium text-ink">
					{tr(credentialKind === 'subsonic' ? 'credentials.copyNow' : 'tokens.copyNow')}
				</p>
				<p class="mt-1 text-xs leading-relaxed text-muted">
					{tr(credentialKind === 'subsonic' ? 'credentials.lost' : 'tokens.lost')}
				</p>
				{#if credentialKind === 'media'}
					<p class="mt-1 text-xs leading-relaxed text-muted">
						{tr('tokens.httpClients')}
						<code class="text-ink">Authorization: Bearer &lt;token&gt;</code>
					</p>
				{/if}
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
							class="ui-button ui-button--small"
						>
							{copiedUsername ? tr('action.copied') : tr('credentials.copyUsername')}
						</button>
					</div>
				{/if}
				<div class="mt-3 flex items-center gap-2">
					<textarea
						bind:this={issuedTokenField}
						value={issuedToken}
						aria-label={tr(credentialKind === 'subsonic' ? 'auth.password' : 'tokens.issuedValue')}
						readonly
						rows="2"
						spellcheck="false"
						class="min-w-0 flex-1 resize-none rounded-xl border border-line bg-surface px-3 py-2 font-mono text-xs break-all text-ink"
					></textarea>
					<button
						type="button"
						onclick={() => void copyToken()}
						aria-disabled={copyingToken}
						class="ui-button ui-button--small"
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
				<div class="ui-field">
					<label for="token-label">
						{tr(credentialKind === 'subsonic' ? 'credentials.deviceName' : 'tokens.label')}
					</label>
					<input
						id="token-label"
						bind:value={tokenLabel}
						placeholder={tr(
							credentialKind === 'subsonic' ? 'credentials.deviceExample' : 'tokens.example'
						)}
						autocomplete="off"
					/>
					<small>
						{tr(credentialKind === 'subsonic' ? 'credentials.deviceNameHelp' : 'tokens.labelHelp')}
					</small>
				</div>
				<label class="ui-field">
					{tr('password.current')}
					<input
						type="password"
						bind:value={credentialPassword}
						required
						autocomplete="current-password"
					/>
				</label>
				{#if credentialNeedsTOTP}
					<label class="ui-field">
						{tr('credentials.totp')}
						<input
							type="text"
							bind:value={credentialTOTP}
							required
							autocomplete="one-time-code"
							inputmode="numeric"
							pattern="[0-9]{6}"
							maxlength="6"
						/>
					</label>
				{/if}
				{#if credentialKind === 'media'}
					<label class="ui-field">
						{tr('credentials.expiryDays')}
						<input
							type="number"
							bind:value={tokenExpiry}
							min="1"
							max="365"
							step="1"
							placeholder="90"
						/>
						<small>{tr('credentials.expiryHelp')}</small>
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
			<button type="button" onclick={closeUserModal} disabled={creatingUser} class="ui-button">
				{tr('action.cancel')}
			</button>
			<button
				type="submit"
				form="new-user-form"
				disabled={creatingUser}
				class="ui-button ui-button--main"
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
			<div class="ui-field">
				<label for="new-user-name">
					{tr('auth.username')}
				</label>
				<input
					id="new-user-name"
					bind:value={newUsername}
					placeholder={tr('account.username')}
					autocomplete="off"
				/>
			</div>
			{#if !editingUser}
				<div class="ui-field">
					<label for="new-user-password">
						{tr('auth.password')}
					</label>
					<input
						id="new-user-password"
						bind:value={newPassword}
						type="password"
						placeholder={tr('account.newPassMin')}
						autocomplete="new-password"
					/>
				</div>
			{/if}
			<div class="ui-field">
				<label for="new-user-role">
					{tr('account.role')}
				</label>
				<select id="new-user-role" bind:value={newRole}>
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

<style>
	.me {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 1.25rem;
	}
	.photo {
		width: 5.75rem;
		height: 5.75rem;
		margin-inline-end: 0.5rem;
		border-radius: 1.125rem;
		font-size: 2rem;
	}
	.photo img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.me b {
		font-size: 1.375rem;
		letter-spacing: -0.03em;
	}
	.reference {
		color: var(--faint);
		font-family: var(--font-mono, monospace);
		font-size: 0.75rem;
		font-weight: 400;
	}
	.empty {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
		padding: 0.5rem 1.125rem 1rem;
		color: var(--muted);
		font-size: 0.8125rem;
	}
	.secret {
		position: relative;
	}
	.secret input {
		padding-inline-end: 2.75rem;
	}
	.secret button {
		position: absolute;
		inset-block-end: 0.25rem;
		inset-inline-end: 0.25rem;
	}
	code {
		display: block;
		margin-top: 0.3rem;
		padding: 0.5rem 0.75rem;
		border: 1px solid var(--line);
		border-radius: 0.625rem;
		background: var(--canvas);
		color: var(--ink);
		font-size: 0.75rem;
		overflow-wrap: anywhere;
	}
	@container (max-width: 600px) {
		.me {
			flex-wrap: wrap;
			padding: 1rem;
		}
		.photo {
			width: 4.25rem;
			height: 4.25rem;
			margin: 0;
		}
		.me .ui-text {
			flex-basis: 10rem;
		}
		.me .ui-button {
			flex: 1;
		}
	}
</style>
