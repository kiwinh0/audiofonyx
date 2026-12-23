<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { Inbox, Menu } from '@lucide/svelte';
	import { isActive, mainNavigation } from '#lib/navigation.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	import {
		displayNotificationCount,
		pendingRequestLabel,
		useInboxSummary
	} from '#lib/notifications.js';
	const access = useAcquisitionAccess();
	const inbox = useInboxSummary();
	let pathname = $derived(page.url.pathname);
	let sheetOpen = $state(false);
	const primary = ['/', '/library', '/search'].map((path) =>
		mainNavigation.find((item) => item.href === path)!
	);
	const moreItems = $derived([
		...mainNavigation.filter((item) => !primary.includes(item)),
		...(access.admin
			? [{ href: '/wishlist' as const, label: 'nav.requests' as const, icon: Inbox }]
			: [])
	]);
	// Going back or following a link elsewhere leaves the menu behind.
	$effect(() => {
		void pathname;
		sheetOpen = false;
	});
	function closeWithEscape(event: KeyboardEvent) {
		if (event.key === 'Escape') sheetOpen = false;
	}
	let moreActive = $derived(moreItems.some((item) => isActive(item, pathname)));
</script>

<svelte:window onkeydown={closeWithEscape} />

<nav class="mobile-nav lg:hidden" aria-label={tr('nav.main')}>
	<ul class="native-mobile-primary">
		{#each primary as item (item.href)}
			{@const active = isActive(item, pathname)}
			{@const Icon = item.icon}
			<li>
				<a href={resolve(item.href)} aria-current={active ? 'page' : undefined}>
					<i><Icon size={20} strokeWidth={active ? 2.2 : 1.8} /></i><span>{tr(item.label)}</span>
				</a>
			</li>
		{/each}
		<li>
			<button
				type="button"
				aria-expanded={sheetOpen}
				aria-current={moreActive ? 'page' : undefined}
				onclick={() => (sheetOpen = !sheetOpen)}
			>
				<i><Menu size={20} /></i><span>{tr('nav.more')}</span>
			</button>
		</li>
	</ul>
</nav>

<!-- Outside the bar: its backdrop filter would confine these fixed layers to the bar itself. -->
{#if sheetOpen}
	<button
		type="button"
		aria-label={tr('nav.closeMenu')}
		class="fixed inset-0 z-40 bg-ink/30 lg:hidden"
		onclick={() => (sheetOpen = false)}
	></button>
	<nav
		class="mobile-sheet fixed inset-x-0 bottom-0 z-50 rounded-t-3xl p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] lg:hidden"
		aria-label={tr('nav.more')}
	>
		<div class="mx-auto mb-2 h-1 w-10 rounded-full bg-line-strong" aria-hidden="true"></div>
		<ul class="grid grid-cols-2 gap-1">
			{#each moreItems as item (item.href)}
				{@const Icon = item.icon}
				<li>
					<a
						href={resolve(item.href)}
						aria-current={isActive(item, pathname) ? 'page' : undefined}
						onclick={() => (sheetOpen = false)}
						class="flex items-center gap-3 rounded-xl px-3 py-3 text-sm text-muted hover:bg-surface-raised hover:text-ink"
					>
						<Icon size={18} /><span>
							{tr(item.label)}
						</span>{#if item.href === '/wishlist' && access.admin && inbox.pending > 0}<span
								class="ms-auto text-xs font-semibold text-accent"
							>
								{displayNotificationCount(inbox.pending)}<span class="sr-only">
									{pendingRequestLabel(inbox.pending)}
								</span>
							</span>{/if}
					</a>
				</li>
			{/each}
		</ul>
	</nav>
{/if}
