import { resolve } from '$app/paths';
import { Users, FolderOpen, Radio, HardDrive, Wrench, Info } from '@lucide/svelte';

export function administrationLinks() {
	return [
		{ label: 'Usuarios', href: `${resolve('/access')}?vista=usuarios`, icon: Users },
		{ label: 'Carpetas de la biblioteca', href: `${resolve('/settings')}?seccion=biblioteca#biblioteca`, icon: FolderOpen },
		{ label: 'OpenSubsonic', href: `${resolve('/settings')}?seccion=subsonic#subsonic`, icon: Radio },
		{ label: 'Copias y almacenamiento', href: resolve('/maintenance'), icon: HardDrive },
		{ label: 'Herramientas', href: resolve('/tools'), icon: Wrench },
		{ label: 'Información del servidor', href: `${resolve('/settings')}?seccion=servidor#servidor`, icon: Info }
	];
}
