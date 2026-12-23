import type { MessageKey } from './i18n.svelte.js';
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
	label: MessageKey;
	/** Shorter visible label for the seven-column mobile bar. */
	shortLabel?: string;
	icon: Component;
	/** Match the pathname exactly (used for the root route). */
	exact?: boolean;
}

export const mainNavigation: NavItem[] = [
	{ href: '/', label: 'nav.home', icon: HomeSoundMark, exact: true },
	{ href: '/discover', label: 'nav.discover', icon: Compass },
	{ href: '/search', label: 'nav.search', icon: Search },
	{ href: '/library', label: 'nav.library', icon: LibraryBig },
	{ href: '/collection', label: 'nav.collection', icon: ListMusic },
	{ href: '/downloads', label: 'nav.downloads', icon: HardDriveDownload },
	{ href: '/podcasts', label: 'nav.podcasts', icon: Podcast }
];

export const secondaryNavigation: NavItem[] = [
	{ href: '/settings', label: 'nav.settings', icon: Settings },
	{ href: '/tools', label: 'nav.tools', icon: Wrench }
];

export function isActive(item: NavItem, pathname: string): boolean {
	if (item.exact) return pathname === item.href;
	return pathname === item.href || pathname.startsWith(`${item.href}/`);
}
