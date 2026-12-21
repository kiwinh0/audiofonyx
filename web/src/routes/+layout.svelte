<script lang="ts">
	import { applyDocumentLanguage, tr } from '#lib/i18n.svelte.js';
	import { showSetupWizard } from '#lib/setup-mode.js';
	import './layout.css';
	import './native-preview.css';
	import './accent.css';
	import { onMount, type Snippet } from 'svelte';
	import { page } from '$app/state';
	import { Search } from '@lucide/svelte';
	import HomeFirstTour from '#lib/components/HomeFirstTour.svelte';
	import { homeTourKind } from '#lib/home-tour.js';
	import AccountMenus from '#lib/components/AccountMenus.svelte';
	import BrandMark from '#lib/components/BrandMark.svelte';
	import { resolve } from '$app/paths';
	import favicon from '#lib/assets/favicon.svg';
	import ConfirmHost from '#lib/components/ConfirmHost.svelte';
	import MobileNav from '#lib/components/MobileNav.svelte';
	import PlayerBar from '#lib/components/PlayerBar.svelte';
	import SideNav from '#lib/components/SideNav.svelte';
	import { getAuthStatus, getInbox, getLibraryStats, type AuthStatus, type AuthUser, type InboxNotification } from '#lib/api/client.js';
	import { provideInboxSummary } from '#lib/notifications.js';
	import { provideAcquisitionAccess } from '#lib/acquisition-access.js';
	import { player } from '#lib/player.svelte.js';

	let { children }: { children: Snippet } = $props();

	let searchInput: HTMLInputElement | undefined = $state();
	let hasPlayer = $derived(player.current !== null);
	let isLogin = $derived(page.url.pathname === '/login');
	let pathname = $derived(page.url.pathname);
	let accountUser = $state<AuthUser>();
	let tourAuth = $state<AuthStatus | null>(null);
	let tourTracks = $state<number | null | undefined>();
	const tourKind = $derived(homeTourKind(tourAuth));
	let accountLoaded = $state(false);
	let showShell = $derived(!isLogin && accountLoaded);
	let adminOnlyRoute = $derived(pathname === '/tools' || pathname === '/maintenance' || pathname === '/wishlist');

	provideAcquisitionAccess(() => accountUser?.role === "admin");

	let inboxUnread = $state(0);
	let pendingRequests = $state(0);
	let latestUnread = $state<InboxNotification>();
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
		void getInbox({ limit: 6, signal: controller.signal }).then((summary) => {
			if (controller.signal.aborted || accountUser?.id !== owner) return;
			inboxUnread = summary.unread;
			pendingRequests = accountUser.role === 'admin' ? (summary.pending_requests ?? 0) : 0;
			latestUnread = summary.notifications.find((item) => !item.read);
		}).catch(() => {
			if (controller.signal.aborted || accountUser?.id !== owner) return;
			// A stale queue count is misleading, particularly after a role change.
			inboxUnread = 0;
			pendingRequests = 0;
			latestUnread = undefined;
		}).finally(() => {
			if (inboxLoad === controller) inboxLoad = undefined;
		});
	}

	provideInboxSummary({
		get authenticated() { return !!accountUser; },
		get unread() { return inboxUnread; },
		get pending() { return accountUser?.role === 'admin' ? pendingRequests : 0; },
		get latestUnread() { return latestUnread; },
		refresh: () => refreshInbox(true)
	});

	onMount(() => {
		applyDocumentLanguage();
		const controller = new AbortController();
		const refresh = () => refreshInbox();
		const timer = window.setInterval(refresh, 60_000);
		window.addEventListener('focus', refresh);
		document.addEventListener('visibilitychange', refresh);
		void getAuthStatus(controller.signal).then((status) => {
			if (!controller.signal.aborted && showSetupWizard(status.setup_required) && !isLogin) {
				window.location.replace(resolve('/login'));
				return;
			}
			if (!controller.signal.aborted && status.authenticated) {
				accountUser = status.user;
				tourAuth = status;
				refreshInbox(true);
			}
		}).catch(() => {}).finally(() => {
			if (!controller.signal.aborted) accountLoaded = true;
		});

		return () => {
			controller.abort();
			inboxLoad?.abort();
			window.clearInterval(timer);
			window.removeEventListener('focus', refresh);
			document.removeEventListener('visibilitychange', refresh);
		};
	});

	$effect(() => {
		if (pathname !== resolve('/') || tourKind !== 'admin') return;
		const controller = new AbortController();
		void getLibraryStats(controller.signal).then((stats) => {
			if (!controller.signal.aborted) tourTracks = stats.tracks;
		}).catch(() => {
			if (!controller.signal.aborted) tourTracks = null;
		});
		return () => controller.abort();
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
		class="sr-only focus:not-sr-only focus:fixed focus:top-4 focus:left-4 focus:z-[80] focus:rounded-full focus:bg-accent focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:text-accent-ink"
	>
		{tr('nav.skip')}
	</a>

	{#if showShell}
		<SideNav />
	{/if}

	<div class={['relative z-10 flex min-h-screen flex-col', showShell && 'lg:pl-[var(--rail-w)]']}>
		{#if showShell}
			<header class="topbar account-topbar">
				<div
					class="mx-auto flex h-12 w-full lg:h-16 max-w-[1560px] items-center gap-3 px-4 sm:px-6 lg:px-8 xl:px-10"
				>

					<div class="lg:hidden"><BrandMark /></div>
					<form
						action={resolve('/search')}
						method="get"
						role="search"
						class="relative ml-auto hidden w-full max-w-[24rem] min-w-0 lg:mx-auto lg:block"
					>
						<Search
							class="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-faint"
							size={16}
							aria-hidden="true"
						/>
						<input
							bind:this={searchInput}
							type="search"
							name="q"
							placeholder={tr('nav.searchAll')}
							aria-label={tr('nav.searchLabel')}
							class="h-10 w-full rounded-full border border-line bg-surface/80 pr-14 pl-10 text-[13px] text-ink transition outline-none placeholder:text-faint hover:border-line-strong focus:border-accent sm:h-10.5"
						/>
						<kbd
							class="pointer-events-none absolute top-1/2 right-3 hidden -translate-y-1/2 rounded-md border border-line bg-surface px-1.5 py-0.5 font-mono text-[10px] text-faint sm:block"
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
			{#if !isLogin && !accountLoaded}
				<p class="text-sm text-muted" role="status">{tr('auth.checking')}</p>
			{:else if pathname === '/notifications' && !accountLoaded}
				<p class="text-sm text-muted" role="status">{tr('inbox.sessionChecking')}</p>
			{:else if pathname === '/notifications' && !accountUser}
				<h1 class="font-display text-xl text-ink">{tr('inbox.title')}</h1>
				<p class="mt-2 text-sm text-muted">{tr('inbox.signInPrompt')}</p>
				<a class="mt-3 inline-flex text-sm text-accent" href={resolve('/login')}>{tr('auth.signIn')}</a>
			{:else if adminOnlyRoute && accountUser?.role !== 'admin'}
				<h1 class="font-display text-xl text-ink">{tr('nav.admin')}</h1>
				<p class="mt-2 text-sm text-muted">{tr('nav.adminOnly')}</p>
				<a class="mt-3 inline-flex text-sm text-accent" href={resolve('/')}>{tr('nav.backHome')}</a>
			{:else}
				{#if tourKind && accountUser && !isLogin}
					{#key accountUser.id + ':' + tourKind}
						<HomeFirstTour kind={tourKind} accountId={accountUser.id} home={pathname === resolve('/')} autoStart={tourKind === 'listener' ? true : tourTracks === undefined ? null : tourTracks === 0} trackCount={tourTracks} />
					{/key}
				{/if}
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
:global(.native-context .topbar.account-topbar){display:block}
</style>
