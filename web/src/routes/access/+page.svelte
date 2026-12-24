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
	import { resolve } from '$app/paths';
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
		Radio,
		ShieldCheck,
		Smartphone,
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
		trackCoverUrl,
		updateUser,
		type APIToken,
		type SubsonicCredential,
		type AuthStatus,
		type AuthUser,
		type BrowserSession,
		type Track
	} from '#lib/api/client.js';

	import HeroCard from '#lib/components/HeroCard.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import PersonAvatar from '#lib/components/PersonAvatar.svelte';
	import { personHue } from '#lib/person-hue.js';
	import TrackCard from '#lib/components/TrackCard.svelte';
	import { player } from '#lib/player.svelte.js';
	import { percentLeft } from '#lib/relative-time.js';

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
	/** The songs liked last, newest first. */
	let favorites = $state.raw<Track[]>([]);
	let passkeyCount = $state(0);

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
			getStarred(controller.signal).then(({ tracks }) => {
				if (!controller.signal.aborted) favorites = tracks;
				return tracks.length;
			})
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

	/** One cover for each album behind the profile, repeated until the wall is full. */
	const wall = $derived.by(() => {
		const covers = favorites
			.filter((track) => track.has_cover)
			.filter((track, i, all) => all.findIndex((t) => t.album_id === track.album_id) === i);
		return covers.length > 0
			? Array.from({ length: 18 }, (_, i) => trackCoverUrl(covers[i % covers.length].id, 400))
			: [];
	});
	const figureLinks = [
		{ id: 'favorites', label: 'home.favorites', href: resolve('/collection?vista=favoritos') },
		{ id: 'playlists', label: 'collection.inventory', href: resolve('/collection') },
		{ id: 'podcasts', label: 'nav.podcasts', href: resolve('/podcasts') },
		{ id: 'requests', label: 'nav.requests', href: resolve('/wishlist') }
	] as const;
	const protection = $derived.by(() => {
		if (user?.totp_enabled) return passkeyCount > 0 ? 'withAll' : 'withTwoFactor';
		return passkeyCount > 0 ? 'withPasskeys' : 'passwordOnly';
	});
	const layers = $derived(1 + (user?.totp_enabled ? 1 : 0) + (passkeyCount > 0 ? 1 : 0));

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

{#snippet protect()}
	<button type="button" class="ui-button ui-button--main" onclick={openTotpModal}>
		{tr('twoFactor.enable')}
	</button>
{/snippet}

{#snippet profileMark()}
	<PersonAvatar name={user?.username ?? ''} src={avatar} size={132} />
{/snippet}

{#snippet covers()}
	<div class="wall">
		{#each wall as cover, i (i)}<img src={cover} alt="" />{/each}
	</div>
{/snippet}

{#snippet photoActions()}
	<button
		type="button"
		class="ui-button ui-button--main"
		disabled={avatarBusy}
		title={tr('avatar.help')}
		onclick={() => avatarInput?.click()}
	>
		{avatar ? tr('avatar.change') : tr('avatar.add')}
	</button>
	{#if avatar}
		<button type="button" class="ui-button" disabled={avatarBusy} onclick={() => void editAvatar()}>
			{tr('avatar.remove')}
		</button>
	{/if}
{/snippet}

<SettingsFrame
	area={accessView === 'usuarios' ? 'admin' : 'account'}
	current={accessView}
	{error}
	{notice}
	onretry={status ? undefined : () => void load()}
>
	{#if loading}
		<div class="ui-sheet h-64 motion-safe:animate-pulse" aria-hidden="true"></div>
	{:else if status && user}
		{#if accessView === 'cuenta'}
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
			{#if avatarError}<div class="ui-alert" role="alert"><p>{avatarError}</p></div>{/if}
			<div class="profile">
				<HeroCard title={user.username} mark={profileMark} backdrop={covers} actions={photoActions}>
					<p>
						{joined(
							roleLabel(user.role),
							tr('account.since', { date: formatDay(user.created_at) })
						)}
					</p>
				</HeroCard>
				<ul class="figures">
					{#each figureLinks as { id, label, href } (id)}
						<li>
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved above -->
							<a {href}>
								<b>
									{figures[id] === undefined ? '—' : figures[id].toLocaleString(locale.language)}
								</b>
								{tr(label)}
							</a>
						</li>
					{/each}
				</ul>
			</div>
			{#if favorites.length > 0}
				<section aria-labelledby="last-favorites">
					<div class="ui-section-head">
						<h2 id="last-favorites">{tr('account.lastFavorites')}</h2>
						<a class="ui-link" href={resolve('/collection?vista=favoritos')}>
							{tr('shared.seeAll')}
						</a>
					</div>
					<div class="songs">
						{#each favorites.slice(0, 7) as track, i (track.id)}
							<TrackCard {track} onplay={() => player.play(favorites, i)} />
						{/each}
					</div>
				</section>
			{/if}
		{:else if accessView === 'seguridad'}
			<HeroCard
				tone={user.totp_enabled ? 'ok' : 'warn'}
				icon={ShieldCheck}
				title={tr(user.totp_enabled ? 'security.good' : 'security.weak')}
				said={tr(`security.${protection}`)}
				actions={user.totp_enabled ? undefined : protect}
			>
				<div class="layers" aria-hidden="true">
					{#each { length: 3 }, i (i)}<i class={{ on: i < layers }}></i>{/each}
				</div>
			</HeroCard>
			<div class="ui-grid ui-grid--three">
				<section class="ui-panel" aria-labelledby="password-heading">
					<div class="ui-panel__top">
						<span class="ui-tile"><Lock size={21} aria-hidden="true" /></span>
						<span class="ui-tag ui-tag--ok">{tr('twoFactor.on')}</span>
					</div>
					<h3 id="password-heading">{tr('auth.password')}</h3>
					<p>{tr('password.rowHelp')}</p>
					<div class="ui-panel__foot">
						<button
							type="button"
							class="ui-button ui-button--small"
							aria-label={tr('password.title')}
							onclick={openPasswordModal}
						>
							{tr('action.change')}
						</button>
					</div>
				</section>
				<section class="ui-panel" aria-labelledby="two-factor-heading">
					<div class="ui-panel__top">
						<span class="ui-tile"><Smartphone size={21} aria-hidden="true" /></span>
						<span class={['ui-tag', user.totp_enabled && 'ui-tag--ok']}>
							{tr(user.totp_enabled ? 'twoFactor.on' : 'twoFactor.off')}
						</span>
					</div>
					<h3 id="two-factor-heading">{tr('twoFactor.title')}</h3>
					<p title={tr('twoFactor.description')}>{tr('twoFactor.rowHelp')}</p>
					<div class="ui-panel__foot">
						<button
							type="button"
							class={[
								'ui-button ui-button--small',
								user.totp_enabled ? 'ui-button--danger' : 'ui-button--main'
							]}
							aria-label={`${tr(user.totp_enabled ? 'action.disable' : 'action.enable')}: ${tr('twoFactor.title')}`}
							onclick={openTotpModal}
						>
							{tr(user.totp_enabled ? 'action.disable' : 'action.enable')}
						</button>
					</div>
				</section>
				<PasskeysPanel
					totpEnabled={user.totp_enabled}
					available={passkeysAvailable(status.passkey_origin)}
					bind:count={passkeyCount}
				/>
			</div>
		{:else if accessView === 'sesiones'}
			<ul class="ui-grid" bind:this={sessionList} tabindex="-1" aria-label={tr('session.title')}>
				{#each sessions as session (session.id)}
					<li class={['ui-panel', session.current && 'ui-panel--now']}>
						<div class="ui-panel__top">
							<span class="ui-tile"><Monitor size={21} aria-hidden="true" /></span>
							{#if session.current}
								<span class="ui-tag ui-tag--ok">{tr('session.now')}</span>
							{:else}
								<span class="reference">{sessionReference(session.id)}</span>
							{/if}
						</div>
						<h3>{tr(session.current ? 'session.this' : 'session.other')}</h3>
						<p class="sentence">
							{tr('account.since', { date: formatDate(session.created_at) })}
						</p>
						{@render life(session.created_at, session.expires_at)}
						{#if !session.current}
							<div class="ui-panel__foot">
								<button
									type="button"
									class="ui-button ui-button--small"
									aria-label={tr('session.closeOne', { id: sessionReference(session.id) })}
									disabled={revokingOthers || closingSession !== null}
									onclick={() => void closeSession(session)}
								>
									{#if closingSession === session.id}
										<LoaderCircle class="motion-safe:animate-spin" size={14} aria-hidden="true" />
									{:else}
										<X size={14} aria-hidden="true" />
									{/if}
									{tr('account.signOut')}
								</button>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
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
			<section aria-labelledby="tokens-heading" aria-busy={credentialsLoading}>
				<div class="ui-section-head">
					<h2 id="tokens-heading">{tr('tokens.title')}</h2>
					<span class="ui-help">{tr('tokens.help')}</span>
				</div>
				{@render credentialsProblem(mediaTokenListError)}
				<ul class="ui-grid">
					{#each tokens as token (token.id)}
						{@const name = token.label || tr('tokens.untitled')}
						<li class="ui-panel">
							<div class="ui-panel__top">
								<span class="ui-tile"><KeyRound size={21} aria-hidden="true" /></span>
								{@render revoke(token.id, name, 'media')}
							</div>
							<h3 dir="auto">{name}</h3>
							<p class="sentence">
								{joined(
									bare(
										token.last_used_at
											? tr('tokens.lastUsed', { date: formatDate(token.last_used_at) })
											: tr('tokens.unused')
									),
									tr(token.scope === 'media' ? 'credentials.mediaScope' : 'credentials.legacyScope')
								)}
							</p>
							{@render life(token.created_at, token.expires_at)}
						</li>
					{/each}
					<li class="contents">
						<button
							type="button"
							class="ui-add"
							disabled={credentialsLoading || Boolean(mediaTokenListError)}
							onclick={() => openTokenModal('media')}
						>
							<span class="ui-tile"><Plus size={20} aria-hidden="true" /></span>
							{tr('tokens.create')}
						</button>
					</li>
				</ul>
			</section>
			<section aria-labelledby="credentials-heading" aria-busy={credentialsLoading}>
				<div class="ui-section-head">
					<h2 id="credentials-heading">{tr('credentials.title')}</h2>
					<span class="ui-help">{tr('credentials.listHelp')}</span>
				</div>
				{@render credentialsProblem(subsonicError)}
				<ul class="ui-grid">
					{#each subsonicCredentials as credential (credential.id)}
						<li class="ui-panel">
							<div class="ui-panel__top">
								<span class="ui-tile"><Radio size={21} aria-hidden="true" /></span>
								{@render revoke(credential.id, credential.label, 'subsonic')}
							</div>
							<h3 dir="auto">{credential.label}</h3>
							<p>{joined(credential.username, formatDate(credential.created_at))}</p>
						</li>
					{/each}
					<li class="contents">
						<button
							type="button"
							class="ui-add"
							disabled={credentialsLoading || Boolean(subsonicError)}
							onclick={() => openTokenModal('subsonic')}
						>
							<span class="ui-tile"><Radio size={20} aria-hidden="true" /></span>
							{tr('credentials.create')}
						</button>
					</li>
				</ul>
			</section>
		{:else if accessView === 'apariencia'}
			<section aria-labelledby="theme-heading">
				<div class="ui-section-head">
					<h2 id="theme-heading">{tr('account.theme')}</h2>
					<span class="ui-help">{tr('account.themeHelp')}</span>
				</div>
				<div class="ui-grid ui-grid--three" role="group" aria-label={tr('account.themeLabel')}>
					{#each [['light', 'account.light'], ['dark', 'account.dark'], ['system', 'account.system']] as const as [mode, label] (mode)}
						<button
							type="button"
							class="ui-panel theme"
							aria-pressed={theme === mode}
							onclick={() => selectTheme(mode)}
						>
							<span class="screens" aria-hidden="true">
								{@render screen(mode === 'dark' ? 'dark' : 'light')}
								{#if mode === 'system'}{@render screen('dark')}{/if}
							</span>
							<span class="ui-panel__title">
								{tr(label)}
								{#if theme === mode}<small class="sentence">{tr('tools.inUse')}</small>{/if}
							</span>
						</button>
					{/each}
				</div>
			</section>
			<div class="ui-grid ui-grid--wide">
				<section class="ui-panel" aria-labelledby="accent-heading">
					<h2 id="accent-heading" class="ui-panel__title">
						<Palette size={17} aria-hidden="true" />{tr('accent.title')}
					</h2>
					<p>{tr('accent.description')}</p>
					<AccentPicker />
				</section>
				<section class="ui-panel" aria-labelledby="language-heading">
					<h2 id="language-heading" class="ui-panel__title">
						<Languages size={17} aria-hidden="true" />{tr('locale.title')}
					</h2>
					<p>{tr('locale.localPreference')}</p>
					<div class="language"><SetupLanguageMenu align="start" /></div>
				</section>
			</div>
		{:else if accessView === 'usuarios'}
			<ul class="ui-grid ui-grid--people">
				{#each users as listed (listed.id)}
					{@const self = listed.id === user.id}
					<li class="ui-panel person" style:--hue={personHue(listed.username)}>
						<PersonAvatar name={listed.username} src={self ? avatar : ''} />
						<b dir="auto" title={listed.username}>
							{listed.username}{self ? ` · ${tr('account.self')}` : ''}
						</b>
						<span>{roleLabel(listed.role)}</span>
						<span class="sentence">
							{tr('account.since', { date: formatDay(listed.created_at) })}
						</span>
						<div class="ui-panel__foot">
							{#if self}
								<a class="ui-button ui-button--small" href={resolve('/access?vista=cuenta')}>
									{tr('account.profile')}
								</a>
							{:else}
								<button
									type="button"
									class="ui-button ui-button--small"
									disabled={deletingUser !== null}
									aria-label={tr('account.editUser', { name: listed.username })}
									onclick={() => openUserModal(listed)}
								>
									<Pencil size={14} aria-hidden="true" />{tr('action.edit')}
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
							{/if}
						</div>
					</li>
				{/each}
				<li class="contents">
					<button type="button" class="ui-add" onclick={() => openUserModal()}>
						<span class="ui-tile"><Plus size={20} aria-hidden="true" /></span>
						{tr('account.addUser')}
					</button>
				</li>
			</ul>
		{/if}
	{/if}
</SettingsFrame>

{#snippet life(start: string, end?: string)}
	{@const left = end ? percentLeft(start, end) : 100}
	<div class="life">
		{end ? tr('credentials.expiresOn', { date: formatDate(end) }) : tr('credentials.noExpiry')}
		<span class={['ui-meter', left < 30 && 'ending']}><i style:width={`${left}%`}></i></span>
	</div>
{/snippet}

{#snippet screen(mode: 'light' | 'dark')}
	<span class="screen" data-screen={mode}>
		<i class="side"></i>
		<span>
			<i class="name"></i>
			{#each [165, 215, 28] as hue (hue)}<i class="cover" style:--hue={hue}></i>{/each}
			<i class="track"></i>
		</span>
	</span>
{/snippet}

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

{#snippet credentialsProblem(problem: string | null)}
	{#if problem}
		<div class="ui-alert mb-3" role="alert">
			<p>{problem}</p>
			<button
				type="button"
				class="ui-button ui-button--small"
				onclick={() => void loadCredentialLists()}
			>
				{tr('credentials.retry')}
			</button>
		</div>
	{/if}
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
	.contents {
		display: contents;
	}
	/* The profile card and its figures are one piece. */
	.profile {
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: 1.125rem;
		background: var(--surface);
	}
	.profile > :global(.hero) {
		border: 0;
		border-radius: 0;
	}
	.wall {
		display: grid;
		grid-template-columns: repeat(9, 1fr);
		opacity: 0.42;
	}
	.wall img {
		width: 100%;
		aspect-ratio: 1;
		object-fit: cover;
	}
	.figures {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		border-top: 1px solid var(--line);
	}
	.figures li + li {
		border-inline-start: 1px solid var(--line);
	}
	.figures a {
		display: block;
		padding: 1rem 2.125rem;
		color: var(--muted);
		font-size: 0.78rem;
	}
	.figures a:hover {
		background: var(--surface-raised);
	}
	.figures a:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: -2px;
	}
	.figures b {
		display: block;
		color: var(--ink);
		font-size: 1.625rem;
		font-weight: 660;
		font-variant-numeric: tabular-nums;
		letter-spacing: -0.04em;
		line-height: 1.15;
	}
	.songs {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: 0.875rem;
	}
	.layers {
		display: flex;
		gap: 0.375rem;
		max-width: 20.625rem;
		margin-top: 1rem;
	}
	.layers i {
		flex: 1;
		height: 0.5rem;
		border-radius: 0.3125rem;
		background: var(--line-strong);
	}
	.layers .on {
		background: var(--tone);
	}
	/* These texts also go inside a sentence, where they start in lower case. */
	.sentence::first-letter {
		text-transform: uppercase;
	}
	.life {
		display: grid;
		gap: 0.45rem;
		margin-top: 0.875rem;
		color: var(--muted);
		font-size: 0.78rem;
	}
	.ending {
		--meter: var(--warning);
	}
	.person {
		align-items: center;
		padding: 1.625rem 1rem 0.875rem;
		overflow: hidden;
		color: var(--muted);
		font-size: 0.8125rem;
		text-align: center;
	}
	.person::before {
		position: absolute;
		inset: 0 0 auto;
		height: 4.5rem;
		background: linear-gradient(
			120deg,
			hsl(var(--hue) 42% 40%),
			hsl(calc(var(--hue) + 50) 45% 26%)
		);
		opacity: 0.55;
		content: '';
	}
	.person > :global(.avatar) {
		box-shadow: 0 0 0 4px var(--surface);
	}
	.person > b {
		max-width: 100%;
		margin-top: 0.75rem;
		overflow: hidden;
		color: var(--ink);
		font-size: 1.0625rem;
		font-weight: 620;
		letter-spacing: -0.02em;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.person .ui-panel__foot {
		justify-content: center;
		padding-top: 0.875rem;
	}
	.theme {
		gap: 0.75rem;
		padding: 0.75rem;
		text-align: start;
	}
	.theme:hover {
		border-color: var(--line-strong);
	}
	.theme[aria-pressed='true'] {
		border-color: var(--native-mint);
		box-shadow: 0 0 0 1px var(--native-mint);
	}
	.theme:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 3px;
	}
	.theme small {
		display: block;
		color: var(--native-mint);
		font-weight: 600;
	}
	.screens {
		position: relative;
		display: block;
		height: 9.375rem;
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: 0.625rem;
	}
	/* A small drawing of the app in each theme, whatever the one in use. */
	.screen {
		--rail: hsl(160 12% 92%);
		--page: hsl(180 10% 98%);
		--ghost: hsl(197 6% 45%);
		position: absolute;
		inset: 0;
		display: grid;
		grid-template-columns: 26% 1fr;
	}
	[data-screen='dark'] {
		--rail: hsl(197 21% 13%);
		--page: hsl(206 22% 9%);
		--ghost: hsl(197 8% 58%);
	}
	.screen + .screen {
		clip-path: polygon(100% 0, 100% 100%, 0 100%);
	}
	.screen i {
		display: block;
	}
	.side {
		padding: 0.75rem 0.625rem;
		background: var(--rail);
	}
	.side::before {
		display: block;
		height: 3.25rem;
		border-radius: 3px;
		background: repeating-linear-gradient(var(--ghost) 0 5px, transparent 5px 14px);
		opacity: 0.6;
		content: '';
	}
	.screen > span {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		align-content: start;
		gap: 0.5rem;
		padding: 0.75rem;
		background: var(--page);
	}
	.name,
	.track {
		grid-column: 1 / -1;
		height: 9px;
		border-radius: 6px;
	}
	.name {
		width: 44%;
		background: var(--ghost);
		opacity: 0.75;
	}
	.track {
		height: 8px;
		background: linear-gradient(90deg, var(--accent) 55%, var(--rail) 55%);
	}
	.cover {
		height: 3.75rem;
		border-radius: 6px;
		background: linear-gradient(
			135deg,
			hsl(var(--hue) 44% 56%),
			hsl(calc(var(--hue) + 45) 48% 34%)
		);
	}
	.language {
		margin-top: 0.875rem;
	}
	.reference {
		color: var(--faint);
		font-family: var(--font-mono, monospace);
		font-size: 0.75rem;
		font-weight: 400;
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
	@container (max-width: 1000px) {
		.songs {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.songs > :global(:nth-child(n + 5)) {
			display: none;
		}
		.figures a {
			padding: 0.875rem 1.25rem;
		}
	}
	@container (max-width: 760px) {
		.wall {
			grid-template-columns: repeat(5, 1fr);
		}
		.layers {
			margin-inline: auto;
		}
	}
	@container (max-width: 600px) {
		.songs {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.figures {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.figures li + li {
			border: 0;
		}
	}
</style>
