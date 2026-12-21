import type { Component } from 'svelte';
import type { RouteId } from '$app/types';
import HomeSoundMark from '#lib/components/HomeSoundMark.svelte';
import {
	HardDriveDownload,
	Compass,
	LibraryBig,
	ListMusic,
	Podcast,
	Search,
	Settings,
	Wrench
} from '@lucide/svelte';

// Navigation only points at static routes: dynamic routes need params and are
// reached from cards/links, not the sidebar.
export type NavHref = Exclude<
	RouteId,
	| '/library/albums/[id]'
	| '/library/artists/[id]'
	| '/catalog/albums/[id]'
	| '/catalog/artists/[id]'
>;

export interface NavItem {
	href: NavHref;
	label: string;
	/** Shorter visible label for the seven-column mobile bar. */
	shortLabel?: string;
	icon: Component;
	/** Match the pathname exactly (used for the root route). */
	exact?: boolean;
}

export const mainNavigation: NavItem[] = [
	{ href: '/', label: 'Inicio', icon: HomeSoundMark, exact: true },
	{ href: '/discover', label: 'Descubrir', icon: Compass },
	{ href: '/search', label: 'Buscar', icon: Search },
	{ href: '/library', label: 'Biblioteca', icon: LibraryBig },
	{ href: '/collection', label: 'Colección', icon: ListMusic },
	{ href: '/downloads', label: 'Descargas', icon: HardDriveDownload },
	{ href: '/podcasts', label: 'Podcasts', icon: Podcast }
];

export const secondaryNavigation: NavItem[] = [
	{ href: '/settings', label: 'Ajustes', icon: Settings },
	{ href: '/tools', label: 'Herramientas', icon: Wrench }
];

export function isActive(item: NavItem, pathname: string): boolean {
	if (item.exact) return pathname === item.href;
	return pathname === item.href || pathname.startsWith(`${item.href}/`);
}
