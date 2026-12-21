<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { Menu } from '@lucide/svelte';
	import { isActive, mainNavigation } from '#lib/navigation.js';
	let pathname = $derived(page.url.pathname);
	let sheetOpen = $state(false);
	const primary = ['/', '/library', '/search'].map((path) => mainNavigation.find((item) => item.href === path)!);
	const moreItems = mainNavigation.filter((item) => !primary.includes(item));
	let moreActive = $derived(moreItems.some((item) => isActive(item, pathname)));
</script>
<nav class="mobile-nav lg:hidden" aria-label="Navegación principal">
	<ul class="native-mobile-primary">
		{#each primary as item (item.href)}
			{@const active = isActive(item, pathname)}
			{@const Icon = item.icon}
			<li><a href={resolve(item.href)} aria-current={active ? 'page' : undefined}><i><Icon size={20} strokeWidth={active ? 2.2 : 1.8} /></i><span>{item.label}</span></a></li>
		{/each}
		<li><button type="button" aria-expanded={sheetOpen} aria-current={moreActive ? 'page' : undefined} onclick={() => (sheetOpen = !sheetOpen)}><i><Menu size={20} /></i><span>Más</span></button></li>
	</ul>
	{#if sheetOpen}
		<button type="button" aria-label="Cerrar menú" class="fixed inset-0 z-40 bg-ink/30 lg:hidden" onclick={() => (sheetOpen = false)}></button>
		<div class="mobile-sheet fixed inset-x-0 bottom-0 z-50 rounded-t-3xl p-3 lg:hidden">
			<div class="mx-auto mb-2 h-1 w-10 rounded-full bg-line-strong" aria-hidden="true"></div>
			<ul class="grid grid-cols-2 gap-1">
				{#each moreItems as item (item.href)}
					{@const Icon = item.icon}
					<li><a href={resolve(item.href)} aria-current={isActive(item, pathname) ? 'page' : undefined} onclick={() => (sheetOpen = false)} class="flex items-center gap-3 rounded-xl px-3 py-3 text-sm text-muted hover:bg-surface-raised hover:text-ink"><Icon size={18}/><span>{item.label}</span></a></li>
				{/each}
			</ul>
		</div>
	{/if}
</nav>