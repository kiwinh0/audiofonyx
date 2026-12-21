<script lang="ts">
	import './layout.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { Moon, Search, Settings, Sun } from '@lucide/svelte';
	import { resolve } from '$app/paths';
	import favicon from '#lib/assets/favicon.svg';
	import BrandMark from '#lib/components/BrandMark.svelte';
	import ConfirmHost from '#lib/components/ConfirmHost.svelte';
	import MobileNav from '#lib/components/MobileNav.svelte';
	import PlayerBar from '#lib/components/PlayerBar.svelte';
	import SideNav from '#lib/components/SideNav.svelte';
	import { getHealth, getSystemInfo } from '#lib/api/client.js';
	import { player } from '#lib/player.svelte.js';
	import type { ServerStatus } from '#lib/types.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	let theme = $state<'dark' | 'light'>('light');
	let serverStatus = $state<ServerStatus>('checking');
	let version = $state('');
	let searchInput: HTMLInputElement | undefined = $state();
	let hasPlayer = $derived(player.current !== null);
	let isLogin = $derived(page.url.pathname === '/login');
	let pathname = $derived(page.url.pathname);

	let section = $derived.by(() => {
		if (pathname === '/') return { title: 'Inicio' };
		if (pathname === '/discover') return { title: 'Descubrir' };
		if (pathname === '/search') return { title: 'Buscar' };
		if (pathname === '/library') return { title: 'Biblioteca' };
		if (pathname.startsWith('/library/albums/')) return { title: 'Álbum' };
		if (pathname.startsWith('/library/artists/')) return { title: 'Artista' };
		if (pathname.startsWith('/catalog/albums/')) return { title: 'Lanzamiento' };
		if (pathname.startsWith('/catalog/artists/')) return { title: 'Artista' };
		if (pathname === '/collection') return { title: 'Colección' };
		if (pathname === '/downloads') return { title: 'Descargas' };
		if (pathname === '/podcasts') return { title: 'Podcasts' };
		if (pathname === '/settings') return { title: 'Ajustes' };
		if (pathname === '/tools') return { title: 'Herramientas' };
		if (pathname === '/maintenance') return { title: 'Mantenimiento' };
		if (pathname === '/access') return { title: 'Acceso' };
		if (pathname === '/wishlist') return { title: 'Pedir una pista' };
		return { title: 'Audiofonyx' };
	});

	let statusColor = $derived(
		serverStatus === 'online'
			? 'bg-success'
			: serverStatus === 'offline'
				? 'bg-danger'
				: 'animate-pulse bg-warning'
	);

	onMount(() => {
		const current = document.documentElement.dataset.theme;
		if (current === 'light' || current === 'dark') {
			theme = current;
		}

		const controller = new AbortController();
		getHealth(controller.signal)
			.then(() => {
				serverStatus = 'online';
			})
			.catch(() => {
				if (!controller.signal.aborted) serverStatus = 'offline';
			});
		getSystemInfo(controller.signal)
			.then((info) => {
				version = info.version;
			})
			.catch(() => {});

		return () => controller.abort();
	});

	function toggleTheme() {
		theme = theme === 'dark' ? 'light' : 'dark';
		document.documentElement.dataset.theme = theme;
		try {
			localStorage.setItem('audiofonyx.theme', theme);
		} catch {
			// Storage can be unavailable in private contexts; the theme still applies.
		}
	}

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

<div class="relative min-h-screen overflow-x-clip">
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
			<header class="topbar">
				<div
					class="mx-auto flex h-16 w-full max-w-[1560px] items-center gap-3 px-4 sm:px-6 lg:px-8 xl:px-10"
				>
					<div class="shrink-0 lg:hidden">
						<BrandMark compact />
					</div>
					<div class="hidden min-w-0 lg:block">
						<p class="truncate font-display text-lg font-semibold tracking-[-0.02em] text-ink">
							{section.title}
						</p>
					</div>

					<form
						action={resolve('/search')}
						method="get"
						role="search"
						class="relative ml-auto w-full max-w-[24rem] min-w-0 lg:mx-auto"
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
							placeholder="Buscar música, artistas…"
							aria-label="Buscar en la biblioteca, YouTube Music y más"
							class="h-10 w-full rounded-full border border-line bg-surface/80 pr-14 pl-10 text-[13px] text-ink transition outline-none placeholder:text-faint hover:border-line-strong focus:border-accent sm:h-10.5"
						/>
						<kbd
							class="pointer-events-none absolute top-1/2 right-3 hidden -translate-y-1/2 rounded-md border border-line bg-surface px-1.5 py-0.5 font-mono text-[10px] text-faint sm:block"
						>
							⌘K
						</kbd>
					</form>

					<span
						class="hidden shrink-0 items-center gap-2 text-xs text-muted xl:inline-flex"
						title="Estado del servidor"
					>
						<span class={['size-1.5 rounded-full', statusColor]}></span>
						{version ? `v${version}` : 'local'}
					</span>

					<a href={resolve('/settings')} aria-label="Ajustes" class="chrome-button">
						<Settings size={16} />
					</a>
					<button
						type="button"
						onclick={toggleTheme}
						aria-label={theme === 'dark' ? 'Cambiar a tema claro' : 'Cambiar a tema oscuro'}
						class="chrome-button"
					>
						{#if theme === 'dark'}
							<Sun size={16} />
						{:else}
							<Moon size={16} />
						{/if}
					</button>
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
			{#key pathname}
				<div class="page-enter">{@render children()}</div>
			{/key}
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
