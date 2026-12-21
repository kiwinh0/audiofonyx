<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { MoreHorizontal } from '@lucide/svelte';
	import { isActive, mainNavigation, secondaryNavigation } from '#lib/navigation.js';

	let pathname = $derived(page.url.pathname);
	let sheetOpen = $state(false);

	const primary = mainNavigation.slice(0, 5);
	const moreItems = [...mainNavigation.slice(5), ...secondaryNavigation];
	let moreActive = $derived(moreItems.some((item) => isActive(item, pathname)));
</script>

<nav class="mobile-nav lg:hidden" aria-label="Navegación principal">
	<ul class="grid grid-cols-6 px-2 pt-1.5">
		{#each primary as item (item.href)}
			{@const active = isActive(item, pathname)}
			{@const Icon = item.icon}
			<li>
				<a
					href={resolve(item.href)}
					aria-current={active ? 'page' : undefined}
					class={[
						'flex flex-col items-center gap-1 rounded-xl py-2 text-[10px] font-medium transition-colors',
						active ? 'text-accent' : 'text-faint hover:text-ink'
					]}
				>
					<Icon size={19} strokeWidth={active ? 2.2 : 1.7} />
					<span>{item.shortLabel ?? item.label}</span>
				</a>
			</li>
		{/each}
		<li>
			<button
				type="button"
				aria-expanded={sheetOpen}
				onclick={() => (sheetOpen = !sheetOpen)}
				class={[
					'flex w-full flex-col items-center gap-1 rounded-xl py-2 text-[10px] font-medium transition-colors',
					sheetOpen || moreActive ? 'text-accent' : 'text-faint hover:text-ink'
				]}
			>
				<MoreHorizontal size={19} strokeWidth={sheetOpen || moreActive ? 2.2 : 1.7} />
				<span>Más</span>
			</button>
		</li>
	</ul>

	{#if sheetOpen}
		<button
			type="button"
			aria-label="Cerrar menú"
			class="fixed inset-0 z-40 bg-ink/30 lg:hidden"
			onclick={() => (sheetOpen = false)}
		></button>
		<div class="mobile-sheet fixed inset-x-0 bottom-0 z-50 rounded-t-3xl p-3 lg:hidden">
			<div class="mx-auto mb-2 h-1 w-10 rounded-full bg-line-strong" aria-hidden="true"></div>
			<ul class="grid grid-cols-2 gap-1">
				{#each moreItems as item (item.href)}
					{@const active = isActive(item, pathname)}
					{@const Icon = item.icon}
					<li>
						<a
							href={resolve(item.href)}
							aria-current={active ? 'page' : undefined}
							onclick={() => (sheetOpen = false)}
							class={[
								'flex items-center gap-3 rounded-xl px-3 py-3 text-sm font-medium transition-colors',
								active
									? 'bg-accent/10 text-accent'
									: 'text-muted hover:bg-surface-raised hover:text-ink'
							]}
						>
							<Icon size={18} strokeWidth={active ? 2.1 : 1.7} />
							<span>{item.label}</span>
						</a>
					</li>
				{/each}
			</ul>
		</div>
	{/if}
</nav>
