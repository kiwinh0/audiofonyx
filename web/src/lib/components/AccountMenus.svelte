<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { resolve } from '$app/paths';
	import {
		Bell,
		LogOut,
		Palette,
		Shield,
		Monitor,
		KeyRound,
		UserRound,
		Server
	} from '@lucide/svelte';
	import { administrationLinks } from '#lib/admin-navigation.js';
	import { getAvatar, logout, type AuthUser } from '#lib/api/client.js';
	import {
		displayNotificationCount,
		unreadNotificationLabel,
		useInboxSummary
	} from '#lib/notifications.js';
	import { announcePlayerSessionChange } from '#lib/player-session.js';
	import { player } from '#lib/player.svelte.js';

	const inbox = useInboxSummary();
	let { user }: { user?: AuthUser } = $props();
	let avatar = $state('');
	let menu = $state<'account' | 'admin' | null>(null);
	let accountButton = $state<HTMLButtonElement>();
	let adminButton = $state<HTMLButtonElement>();
	let container = $state<HTMLDivElement>();
	let busy = $state(false);
	let error = $state('');
	const personalLinks = [
		{ id: 'cuenta', label: 'account.profile' as const, icon: UserRound },
		{ id: 'seguridad', label: 'account.security' as const, icon: Shield },
		{ id: 'sesiones', label: 'account.sessions' as const, icon: Monitor },
		{ id: 'tokens', label: 'account.tokens' as const, icon: KeyRound },
		{ id: 'apariencia', label: 'account.appearance' as const, icon: Palette }
	];

	$effect(() => {
		if (!user) return;
		const controller = new AbortController();
		let avatarRevision = 0;
		let objectUrl = '';
		const refreshAvatar = async () => {
			const revision = ++avatarRevision;
			const image = await getAvatar(controller.signal).catch(() => null);
			if (controller.signal.aborted || revision !== avatarRevision) return;
			if (objectUrl) URL.revokeObjectURL(objectUrl);
			objectUrl = image ? URL.createObjectURL(image) : '';
			avatar = objectUrl;
		};
		const onAvatarUpdate = () => {
			void refreshAvatar();
		};
		void refreshAvatar();
		window.addEventListener('audiofonyx-avatar-update', onAvatarUpdate);
		return () => {
			controller.abort();
			window.removeEventListener('audiofonyx-avatar-update', onAvatarUpdate);
			if (objectUrl) URL.revokeObjectURL(objectUrl);
		};
	});

	function selectMenu(which: 'account' | 'admin') {
		error = '';
		menu = menu === which ? null : which;
	}
	function closeOutside(event: PointerEvent) {
		if (event.target instanceof Node && !container?.contains(event.target)) menu = null;
	}
	function closeWithEscape(event: KeyboardEvent) {
		if (event.key !== 'Escape' || !menu) return;
		const trigger = menu === 'admin' ? adminButton : accountButton;
		menu = null;
		trigger?.focus();
	}
	async function signOut() {
		busy = true;
		error = '';
		try {
			await logout();
			player.setAccount(null);
			announcePlayerSessionChange();
			window.location.assign(resolve('/login'));
		} catch {
			error = tr('account.signOutFailed');
		} finally {
			busy = false;
		}
	}
</script>

<svelte:window onpointerdown={closeOutside} onkeydown={closeWithEscape} />

{#if user}
	<div class="account-menus" bind:this={container}>
		{#if user.role === 'admin'}
			<button
				bind:this={adminButton}
				type="button"
				class="account-trigger"
				aria-label={inbox.update
					? `${tr('nav.admin')} · ${tr('updates.noticeTitle')}`
					: tr('nav.admin')}
				aria-expanded={menu === 'admin'}
				aria-controls={menu === 'admin' ? 'topbar-admin-options' : undefined}
				onclick={() => selectMenu('admin')}
			>
				<Server size={18} aria-hidden="true" />
				{#if inbox.update}<span class="update-dot"></span>{/if}
			</button>
			{#if menu === 'admin'}
				<nav
					id="topbar-admin-options"
					class="account-popover admin-popover"
					aria-label={tr('nav.admin')}
				>
					<p class="popover-title">{tr('nav.admin')}</p>
					{#each administrationLinks() as item (item.href)}
						{@const Icon = item.icon}
						<a href={item.href} onclick={() => (menu = null)}>
							<Icon size={16} aria-hidden="true" />{tr(item.label)}
							{#if inbox.update && item.label === 'account.serverInfo'}<bdi
									class="ms-auto ps-3 text-xs text-accent"
								>
									{inbox.update}
								</bdi>{/if}
						</a>
					{/each}
				</nav>
			{/if}
		{/if}
		<button
			bind:this={accountButton}
			type="button"
			class="account-trigger profile-button"
			aria-label={tr('account.menu')}
			aria-expanded={menu === 'account'}
			aria-controls={menu === 'account' ? 'topbar-profile-options' : undefined}
			onclick={() => selectMenu('account')}
		>
			{#if avatar}<img src={avatar} alt="" />{:else}<UserRound size={18} aria-hidden="true" />{/if}
		</button>
		{#if menu === 'account'}
			<nav id="topbar-profile-options" class="account-popover" aria-label={tr('account.menu')}>
				<p dir="auto" class="popover-title">{user.username}</p>
				{#each personalLinks as item (item.id)}
					{@const Icon = item.icon}
					<a href={resolve(`/access?vista=${item.id}`)} onclick={() => (menu = null)}>
						<Icon size={16} aria-hidden="true" />{tr(item.label)}
					</a>
				{/each}
				<a href={resolve('/notifications')} onclick={() => (menu = null)}>
					<Bell size={16} aria-hidden="true" />{tr('inbox.title')}
					{#if inbox.unread > 0}<span class="ms-auto text-xs text-accent">
							{displayNotificationCount(inbox.unread)}<span class="sr-only">
								{unreadNotificationLabel(inbox.unread)}
							</span>
						</span>{/if}
				</a>
				<button
					type="button"
					class="popover-signout"
					disabled={busy}
					onclick={() => void signOut()}
				>
					<LogOut size={16} aria-hidden="true" />{tr('account.signOut')}
				</button>
				{#if error}<p class="popover-error" role="alert">{error}</p>{/if}
			</nav>
		{/if}
	</div>
{/if}

<style>
	.account-menus {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.45rem;
		flex-shrink: 0;
		margin-inline-start: auto;
	}
	.account-trigger {
		position: relative;
		display: inline-grid;
		place-items: center;
		flex: 0 0 40px;
		width: 40px;
		height: 40px;
		padding: 0;
		border: 1px solid var(--line);
		border-radius: 50%;
		background: var(--surface);
		color: var(--native-copy);
		line-height: 1;
	}
	.account-trigger:hover,
	.account-trigger[aria-expanded='true'] {
		border-color: var(--native-mint);
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.account-trigger :global(svg) {
		display: block;
		width: 18px;
		height: 18px;
	}
	.update-dot {
		position: absolute;
		top: -1px;
		inset-inline-end: -1px;
		width: 11px;
		height: 11px;
		border: 2px solid var(--native-body);
		border-radius: 50%;
		background: var(--danger);
	}
	/* A slow ripple out of the dot. It stops for people who ask for less motion. */
	.update-dot::after {
		position: absolute;
		inset: 0;
		border-radius: 50%;
		background: var(--danger);
		content: '';
		animation: update-ripple 2.6s ease-out infinite;
	}
	@keyframes update-ripple {
		0% {
			opacity: 0.55;
			transform: scale(1);
		}
		70%,
		100% {
			opacity: 0;
			transform: scale(2.6);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.update-dot::after {
			display: none;
		}
	}
	.profile-button img {
		width: 100%;
		height: 100%;
		min-width: 0;
		min-height: 0;
		border-radius: 50%;
		object-fit: cover;
	}
	.account-popover {
		position: absolute;
		top: calc(100% + 0.52rem);
		inset-inline-end: 0;
		min-width: 12rem;
		width: max-content;
		max-width: calc(100vw - 2rem);
		padding: 0.35rem;
		border: 1px solid var(--native-outline);
		border-radius: 0.68rem;
		background: var(--native-body);
		color: var(--native-copy);
		box-shadow: 0 12px 30px #0003;
		z-index: 65;
	}
	.account-popover a,
	.account-popover button {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		width: 100%;
		min-height: 37px;
		padding: 0.38rem 0.55rem;
		border-radius: 0.42rem;
		text-align: start;
		font-size: 0.81rem;
	}
	.account-popover a:hover,
	.account-popover button:hover {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.account-menus :is(a, button):focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	.popover-title {
		padding: 0.32rem 0.55rem;
		font-size: 0.73rem;
		font-weight: 650;
		overflow-wrap: anywhere;
	}
	.popover-signout {
		border-top: 1px solid var(--line);
		margin-top: 0.25rem;
	}
	.popover-error {
		padding: 0.3rem 0.55rem;
		color: var(--danger);
		font-size: 0.73rem;
	}
</style>
