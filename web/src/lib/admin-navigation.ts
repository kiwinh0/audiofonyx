import type { MessageKey } from './i18n.svelte.js';
import { resolve } from '$app/paths';
import {
	FolderOpen,
	HardDrive,
	Info,
	KeyRound,
	Monitor,
	Palette,
	Radio,
	Shield,
	UserRound,
	Users,
	Wrench
} from '@lucide/svelte';

/** The pages of the account, in the order of their tabs and of the menu. */
export function personalLinks() {
	const links = [
		{ id: 'cuenta', label: 'account.profile', icon: UserRound },
		{ id: 'seguridad', label: 'account.security', icon: Shield },
		{ id: 'sesiones', label: 'account.sessions', icon: Monitor },
		{ id: 'tokens', label: 'account.tokens', icon: KeyRound },
		{ id: 'apariencia', label: 'account.appearance', icon: Palette }
	] satisfies { id: string; label: MessageKey; icon: unknown }[];
	return links.map((link) => ({ ...link, href: resolve(`/access?vista=${link.id}`) }));
}

/** The pages of the server, in the order of their tabs and of the menu. */
export function administrationLinks() {
	return [
		{
			id: 'usuarios',
			label: 'account.users' as MessageKey,
			href: resolve('/access?vista=usuarios'),
			icon: Users
		},
		{
			id: 'biblioteca',
			label: 'settings.folders' as MessageKey,
			href: resolve('/settings?seccion=biblioteca'),
			icon: FolderOpen
		},
		{
			id: 'subsonic',
			label: 'account.openSubsonic' as MessageKey,
			href: resolve('/settings?seccion=subsonic'),
			icon: Radio
		},
		{
			id: 'copias',
			label: 'account.storage' as MessageKey,
			href: resolve('/maintenance'),
			icon: HardDrive
		},
		{
			id: 'herramientas',
			label: 'nav.tools' as MessageKey,
			href: resolve('/tools'),
			icon: Wrench
		},
		{
			id: 'servidor',
			label: 'account.serverInfo' as MessageKey,
			href: resolve('/settings?seccion=servidor'),
			icon: Info
		}
	];
}
