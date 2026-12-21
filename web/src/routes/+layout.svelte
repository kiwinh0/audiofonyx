<script lang="ts">
	import './layout.css';
	import './native-preview.css';
	import { onMount } from 'svelte';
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
	import { getAuthStatus, getHealth, getSystemInfo, type AuthUser } from '#lib/api/client.js';
	import { provideAcquisitionAccess } from '#lib/acquisition-access.js';
	import { player } from '#lib/player.svelte.js';
	import type { ServerStatus } from '#lib/types.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	let serverStatus = $state<ServerStatus>('checking');
	let version = $state('');
	let searchInput: HTMLInputElement | undefined = $state();
	let hasPlayer = $derived(player.current !== null);
	let isLogin = $derived(page.url.pathname === '/login');
	let pathname = $derived(page.url.pathname);
	let accountUser = $state<AuthUser>();
	let accountLoaded = $state(false);
	let adminOnlyRoute = $derived(pathname === '/tools' || pathname === '/maintenance' || pathname === '/wishlist');

	provideAcquisitionAccess(() => accountUser?.role === "admin");

	onMount(() => {
		const controller = new AbortController();
		getHealth(controller.signal)
			.then(() => {
				serverStatus = 'online';
			})
			.catch(() => {
				if (!controller.signal.aborted) serverStatus = 'offline';
			});
		void getSystemInfo(controller.signal).then((info) => { version = info.version; }).catch(() => {});
		void getAuthStatus(controller.signal).then((status) => {
			if (!controller.signal.aborted && status.authenticated) accountUser = status.user;
		}).catch(() => {}).finally(() => {
			if (!controller.signal.aborted) accountLoaded = true;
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
	<meta name="description" content="Audiofonyx: tu música autoalojada, ligera y bajo tu control." />
</svelte:head>

<div class="native-context relative min-h-screen overflow-x-clip">
	<div class="app-bg" aria-hidden="true"></div>

	<a
		href="#contenido"
		class="sr-only focus:not-sr-only focus:fixed focus:top-4 focus:left-4 focus:z-[80] focus:rounded-full focus:bg-accent focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:text-accent-ink"
	>
		Saltar al contenido
	</a>

	{#if !isLogin}
		<SideNav {serverStatus} {version} />
	{/if}

	<div class="relative z-10 flex min-h-screen flex-col lg:pl-[var(--rail-w)]">
		{#if !isLogin}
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
							placeholder="Buscar en todo Audiofonyx…"
							aria-label="Búsqueda global en la biblioteca y el catálogo"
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
			{#if adminOnlyRoute && !accountLoaded}
				<p class="text-xs text-muted" role="status">Comprobando permisos…</p>
			{:else if adminOnlyRoute && accountUser?.role !== 'admin'}
				<h1 class="font-display text-xl text-ink">Administración del servidor</h1>
				<p class="mt-2 text-sm text-muted">Solo los administradores pueden acceder a esta sección.</p>
				<a class="mt-3 inline-flex text-sm text-accent" href={resolve('/')}>Volver al inicio</a>
			{:else}
				{#key pathname}
					<div class="page-enter">{@render children()}</div>
				{/key}
			{/if}
		</main>
	</div>

	{#if !isLogin}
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
