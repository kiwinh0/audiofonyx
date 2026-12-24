<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { Bell, Inbox } from '@lucide/svelte';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import BrandMark from '#lib/components/BrandMark.svelte';
	import NoticeCard from '#lib/components/NoticeCard.svelte';
	import UpdateNotice from '#lib/components/UpdateNotice.svelte';
	import { isActive, mainNavigation } from '#lib/navigation.js';
	import {
		displayNotificationCount,
		unreadNotificationLabel,
		pendingRequestLabel,
		notificationLabel,
		useInboxSummary
	} from '#lib/notifications.js';
	const inbox = useInboxSummary();

	let pathname = $derived(page.url.pathname);
	const access = useAcquisitionAccess();
	let groups = $derived([
		{
			label: 'nav.music' as const,
			items: [mainNavigation[0], mainNavigation[3], mainNavigation[4], mainNavigation[1]]
		},
		{
			label: 'nav.activity' as const,
			items: [
				...mainNavigation.slice(5),
				...(access.admin
					? [{ href: '/wishlist' as const, label: 'nav.requests' as const, icon: Inbox }]
					: [])
			]
		}
	]);
</script>

<aside class="side-nav px-4 py-6" aria-label={tr('nav.side')}>
	<div class="px-2">
		<BrandMark />
	</div>

	<nav class="mt-8 flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto" aria-label={tr('nav.main')}>
		{#each groups as group (group.label)}
			<div>
				<p class="nav-group-label">{tr(group.label)}</p>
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
								<span>{tr(item.label)}</span>
								{#if item.href === '/wishlist' && access.admin && inbox.pending > 0}
									<span
										class="ms-auto rounded-full bg-accent/15 px-1.5 py-0.5 text-xs font-semibold text-accent tabular-nums"
									>
										{displayNotificationCount(inbox.pending)}<span class="sr-only">
											{pendingRequestLabel(inbox.pending)}
										</span>
									</span>
								{/if}
							</a>
						</li>
					{/each}
				</ul>
			</div>
		{/each}
	</nav>

	{#if inbox.authenticated && (inbox.unread > 0 || inbox.update)}
		<div class="mt-4 grid gap-2 border-t border-line pt-4">
			<UpdateNotice />
			{#if inbox.unread > 0}
				<NoticeCard href="/notifications" icon={Bell} title={tr('inbox.title')}>
					{displayNotificationCount(inbox.unread)}
					{unreadNotificationLabel(inbox.unread)}
					{#if inbox.latestUnread}<span class="mt-0.5 block truncate">
							{notificationLabel(inbox.latestUnread.kind, inbox.latestUnread.href)}
						</span>{/if}
				</NoticeCard>
			{/if}
		</div>
	{/if}
</aside>
