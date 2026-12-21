<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import BrandMark from '#lib/components/BrandMark.svelte';
	import { isActive, mainNavigation, secondaryNavigation } from '#lib/navigation.js';
	import type { ServerStatus } from '#lib/types.js';

	let {
		serverStatus = 'checking',
		version = ''
	}: { serverStatus?: ServerStatus; version?: string } = $props();

	let pathname = $derived(page.url.pathname);
	const groups = [
		{ label: 'Escuchar', items: mainNavigation.slice(0, 5) },
		{ label: 'Gestionar', items: mainNavigation.slice(5) }
	];

	let statusLabel = $derived(
		serverStatus === 'online'
			? 'En línea'
			: serverStatus === 'offline'
				? 'Sin conexión'
				: 'Comprobando…'
	);
	let dotClass = $derived(
		serverStatus === 'online'
			? 'bg-success'
			: serverStatus === 'offline'
				? 'bg-danger'
				: 'animate-pulse bg-warning'
	);
</script>

<aside class="side-nav px-4 py-6" aria-label="Navegación lateral">
	<div class="px-2">
		<BrandMark />
	</div>

	<nav
		class="mt-8 flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto"
		aria-label="Navegación principal"
	>
		{#each groups as group (group.label)}
			<div>
				<p class="nav-group-label">{group.label}</p>
				<ul class="mt-2 space-y-0.5">
					{#each group.items as item (item.href)}
						{@const active = isActive(item, pathname)}
						{@const Icon = item.icon}
						<li>
							<a
								href={resolve(item.href)}
								aria-current={active ? 'page' : undefined}
								class={['nav-item', active ? 'nav-item--active' : '']}
							>
								<Icon size={18} strokeWidth={active ? 2 : 1.7} class="shrink-0" />
								<span>{item.label}</span>
							</a>
						</li>
					{/each}
				</ul>
			</div>
		{/each}
	</nav>

	<div class="mt-4 border-t border-line pt-4">
		<p class="nav-group-label mb-2">Sistema</p>
		<ul class="space-y-0.5">
			{#each secondaryNavigation as item (item.href)}
				{@const active = isActive(item, pathname)}
				{@const Icon = item.icon}
				<li>
					<a
						href={resolve(item.href)}
						aria-current={active ? 'page' : undefined}
						class={['nav-item', active ? 'nav-item--active' : '']}
					>
						<Icon size={17} strokeWidth={active ? 2 : 1.7} class="shrink-0" />
						<span>{item.label}</span>
					</a>
				</li>
			{/each}
		</ul>

		<div class="mt-3 rounded-2xl border border-line bg-surface p-3.5">
			<div class="flex items-center justify-between gap-2">
				<span class="font-mono text-[0.6rem] tracking-[0.12em] text-faint uppercase">Servidor</span>
				<span class="inline-flex items-center gap-1.5 text-xs text-muted">
					<span class={['size-1.5 rounded-full', dotClass]}></span>
					{statusLabel}
				</span>
			</div>
			<p class="mt-2 font-display text-lg font-semibold tracking-[-0.02em] text-ink">
				Local{version ? ` · ${version}` : ''}
			</p>
		</div>
	</div>
</aside>
