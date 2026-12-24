<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { showSetupWizard } from '#lib/setup-mode.js';
	import './layout.css';
	import './native-preview.css';
	import './ui.css';
	import './accent.css';
	import { onMount, type Snippet } from 'svelte';
	import { page } from '$app/state';
	import { Search } from '@lucide/svelte';
	import AccountMenus from '#lib/components/AccountMenus.svelte';
	import BrandMark from '#lib/components/BrandMark.svelte';
	import { resolve } from '$app/paths';
	import favicon from '#lib/assets/favicon.svg';
	import ConfirmHost from '#lib/components/ConfirmHost.svelte';
	import MobileNav from '#lib/components/MobileNav.svelte';
	import PlayerBar from '#lib/components/PlayerBar.svelte';
	import SideNav from '#lib/components/SideNav.svelte';
	import {
		getAuthStatus,
		getInbox,
		type AuthUser,
		type InboxNotification
	} from '#lib/api/client.js';
	import { provideInboxSummary } from '#lib/notifications.js';
	import { provideAcquisitionAccess } from '#lib/acquisition-access.js';
	import { PLAYER_SESSION_CHANGED, sessionEnded } from '#lib/player-session.js';
	import { player } from '#lib/player.svelte.js';

	let { children }: { children: Snippet } = $props();

	let searchInput: HTMLInputElement | undefined = $state();
	let hasPlayer = $derived(player.current !== null);
	let isLogin = $derived(page.url.pathname === '/login');
	let pathname = $derived(page.url.pathname);
	let accountUser = $state<AuthUser>();
	let retryAccount = () => {};
	/** The server could not say whether there is a session: neither the app nor the login. */
	let accountError = $state(false);
	// Nothing of the app is drawn before the server has confirmed the session.
	let showShell = $derived(!isLogin && !!accountUser);
	let adminOnlyRoute = $derived(
		pathname === '/tools' || pathname === '/maintenance' || pathname === '/wishlist'
	);

	provideAcquisitionAccess(() => accountUser?.role === 'admin');

	let inboxUnread = $state(0);
	let pendingRequests = $state(0);
	let latestUnread = $state<InboxNotification>();
	let updateVersion = $state('');
	let inboxLoad: AbortController | undefined;
	let lastInboxFetch = 0;

	function refreshInbox(force = false) {
		if (!accountUser || isLogin || document.visibilityState === 'hidden') return;
		if (!force && (inboxLoad || Date.now() - lastInboxFetch < 2000)) return;
		inboxLoad?.abort();
		const controller = new AbortController();
		inboxLoad = controller;
		lastInboxFetch = Date.now();
		const owner = accountUser.id;
		void getInbox({ limit: 6, signal: controller.signal })
			.then((summary) => {
				if (controller.signal.aborted || accountUser?.id !== owner) return;
				inboxUnread = summary.unread;
				pendingRequests = accountUser.role === 'admin' ? (summary.pending_requests ?? 0) : 0;
				latestUnread = summary.notifications.find((item) => !item.read);
				updateVersion = summary.update_version ?? '';
			})
			.catch(() => {
				if (controller.signal.aborted || accountUser?.id !== owner) return;
				// A stale queue count is misleading, particularly after a role change.
				inboxUnread = 0;
				pendingRequests = 0;
				latestUnread = undefined;
				updateVersion = '';
			})
			.finally(() => {
				if (inboxLoad === controller) inboxLoad = undefined;
			});
	}

	provideInboxSummary({
		get authenticated() {
			return !!accountUser;
		},
		get unread() {
			return inboxUnread;
		},
		get pending() {
			return accountUser?.role === 'admin' ? pendingRequests : 0;
		},
		get latestUnread() {
			return latestUnread;
		},
		get update() {
			return accountUser?.role === 'admin' ? updateVersion : '';
		},
		refresh: () => refreshInbox(true)
	});

	onMount(() => {
		let accountRequest: AbortController | undefined;
		const forgetAccount = (checkpoint = true) => {
			player.setAccount(null, checkpoint);
			player.serverInstanceId = null;
			accountUser = undefined;
			inboxLoad?.abort();
			inboxUnread = 0;
			pendingRequests = 0;
			latestUnread = undefined;
			updateVersion = '';
		};
		const openLogin = () => {
			const next = window.location.pathname + window.location.search;
			const query = next === resolve('/') ? '' : `?next=${encodeURIComponent(next)}`;
			window.location.replace(resolve('/login') + query);
		};
		function verifyAccount() {
			accountRequest?.abort();
			const controller = new AbortController();
			accountRequest = controller;
			void getAuthStatus(controller.signal)
				.then((status) => {
					if (controller.signal.aborted) return;
					if (showSetupWizard(status.setup_required) && !isLogin) {
						forgetAccount();
						window.location.replace(resolve('/login'));
						return;
					}
					if (isLogin) {
						forgetAccount();
						return;
					}
					if (!status.authenticated || !status.user) {
						forgetAccount();
						openLogin();
						return;
					}
					accountError = false;
					const changed = accountUser?.id !== status.user.id;
					const instance = status.instance_id || null;
					if (player.serverInstanceId && player.serverInstanceId !== instance)
						player.setAccount(null, false);
					player.serverInstanceId = instance;
					player.setAccount(status.user.id);
					accountUser = status.user;
					refreshInbox(changed);
				})
				.catch((cause) => {
					if (controller.signal.aborted) return;
					if (sessionEnded(cause)) {
						forgetAccount();
						if (!isLogin) openLogin();
					} else if (!accountUser) {
						accountError = true;
					}
				});
		}
		const timer = window.setInterval(() => refreshInbox(), 60_000);
		const onVisibility = () => {
			if (!document.hidden) verifyAccount();
		};
		const onPageShow = (event: PageTransitionEvent) => {
			if (!event.persisted) return;
			forgetAccount(false);
			verifyAccount();
		};
		const onStorage = (event: StorageEvent) => {
			if (event.key !== PLAYER_SESSION_CHANGED) return;
			// The tab that changed its session already saved its own state.
			forgetAccount(false);
			verifyAccount();
		};
		window.addEventListener('focus', verifyAccount);
		window.addEventListener('pageshow', onPageShow);
		window.addEventListener('storage', onStorage);
		document.addEventListener('visibilitychange', onVisibility);
		retryAccount = () => {
			accountError = false;
			verifyAccount();
		};
		verifyAccount();

		return () => {
			accountRequest?.abort();
			inboxLoad?.abort();
			window.clearInterval(timer);
			window.removeEventListener('focus', verifyAccount);
			window.removeEventListener('pageshow', onPageShow);
			window.removeEventListener('storage', onStorage);
			document.removeEventListener('visibilitychange', onVisibility);
		};
	});

	function handleKeydown(event: KeyboardEvent) {
		if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
			event.preventDefault();
			searchInput?.focus();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>Audiofonyx</title>
	<meta name="description" content={tr('nav.appDescription')} />
</svelte:head>

<div class="native-context relative min-h-screen overflow-x-clip">
	<div class="app-bg" aria-hidden="true"></div>

	<a
		href="#contenido"
		class="sr-only focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-[80] focus:rounded-full focus:bg-accent focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:text-accent-ink"
	>
		{tr('nav.skip')}
	</a>

	{#if showShell}
		<SideNav />
	{/if}

	<div class={['relative z-10 flex min-h-screen flex-col', showShell && 'lg:ps-[var(--rail-w)]']}>
		{#if showShell}
			<header class="topbar account-topbar">
				<div
					class="mx-auto flex h-12 w-full max-w-[1560px] items-center gap-3 px-4 sm:px-6 lg:h-16 lg:px-8 xl:px-10"
				>
					<div class="lg:hidden"><BrandMark /></div>
					<form
						action={resolve('/search')}
						method="get"
						role="search"
						class="relative ms-auto hidden w-full max-w-[24rem] min-w-0 lg:mx-auto lg:block"
					>
						<Search
							class="pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-faint"
							size={16}
							aria-hidden="true"
						/>
						<input
							bind:this={searchInput}
							type="search"
							name="q"
							placeholder={tr('nav.searchAll')}
							aria-label={tr('nav.searchLabel')}
							class="h-10 w-full rounded-full border border-line bg-surface/80 ps-10 pe-14 text-[13px] text-ink transition outline-none placeholder:text-faint hover:border-line-strong focus:border-accent sm:h-10.5"
						/>
						<kbd
							class="pointer-events-none absolute end-3 top-1/2 hidden -translate-y-1/2 rounded-md border border-line bg-surface px-1.5 py-0.5 font-mono text-[10px] text-faint sm:block"
						>
							⌘K
						</kbd>
					</form>

					<AccountMenus user={accountUser} />
				</div>
			</header>
		{/if}

		<main
			id="contenido"
			class={isLogin
				? 'relative z-10 flex-1'
				: [
						'relative z-10 mx-auto w-full max-w-[1560px] flex-1 px-4 pt-5 sm:px-6 sm:pt-6 lg:px-8 lg:pt-7 xl:px-10 xl:pt-8',
						hasPlayer ? 'pb-56 lg:pb-36' : 'pb-28 lg:pb-14'
					]}
		>
			{#if !isLogin && !accountUser}
				{#if accountError}
					<p class="text-sm text-danger" role="alert">{tr('auth.statusError')}</p>
					<button type="button" class="mt-3 text-sm text-accent" onclick={() => retryAccount()}>
						{tr('auth.retry')}
					</button>
				{:else}
					<p class="text-sm text-muted" role="status">{tr('auth.checking')}</p>
				{/if}
			{:else if adminOnlyRoute && accountUser?.role !== 'admin'}
				<h1 class="font-display text-xl text-ink">{tr('nav.admin')}</h1>
				<p class="mt-2 text-sm text-muted">{tr('nav.adminOnly')}</p>
				<a class="mt-3 inline-flex text-sm text-accent" href={resolve('/')}>{tr('nav.backHome')}</a>
			{:else}
				{#key pathname}
					<div class="page-enter">{@render children()}</div>
				{/key}
			{/if}
		</main>
	</div>

	{#if showShell}
		<div class="player-dock">
			<PlayerBar />
			<MobileNav />
		</div>
	{/if}
</div>

<ConfirmHost />

<style>
	:global(.native-context .topbar.account-topbar) {
		display: block;
	}
</style>
