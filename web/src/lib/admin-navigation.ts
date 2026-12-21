import type { MessageKey } from './messages.js';
import { resolve } from '$app/paths';
import { Users, FolderOpen, Radio, HardDrive, Wrench, Info } from '@lucide/svelte';

export function administrationLinks() {
	return [
		{
			label: 'account.users' as MessageKey,
			href: `${resolve('/access')}?vista=usuarios`,
			icon: Users
		},
		{
			label: 'account.folders' as MessageKey,
			href: `${resolve('/settings')}?seccion=biblioteca#biblioteca`,
			icon: FolderOpen
		},
		{
			label: 'account.openSubsonic' as MessageKey,
			href: `${resolve('/settings')}?seccion=subsonic#subsonic`,
			icon: Radio
		},
		{ label: 'account.storage' as MessageKey, href: resolve('/maintenance'), icon: HardDrive },
		{ label: 'nav.tools' as MessageKey, href: resolve('/tools'), icon: Wrench },
		{
			label: 'account.serverInfo' as MessageKey,
			href: `${resolve('/settings')}?seccion=servidor#servidor`,
			icon: Info
		}
	];
}
