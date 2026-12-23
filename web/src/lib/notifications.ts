import { formatLocalDate, locale, tr } from '#lib/i18n.svelte.js';
import { getContext, setContext } from 'svelte';
import type { InboxNotification } from '#lib/api/client.js';

const inboxKey = Symbol('inbox');

export interface InboxSummary {
	authenticated: boolean;
	unread: number;
	pending: number;
	latestUnread?: InboxNotification;
	/** A newer version of the server, or empty. Only administrators are told. */
	update: string;
	refresh: () => void;
}

export function provideInboxSummary(summary: InboxSummary) {
	setContext(inboxKey, summary);
}

export function useInboxSummary(): InboxSummary {
	return (
		getContext<InboxSummary>(inboxKey) ?? {
			authenticated: false,
			unread: 0,
			pending: 0,
			update: '',
			refresh() {}
		}
	);
}

export function notificationLabel(kind: string, href?: string) {
	switch (kind) {
		case 'request_pending':
			return tr('inbox.new');
		case 'request_approved':
			return tr('inbox.approved');
		case 'request_rejected':
			return tr('inbox.rejected');
		case 'request_available':
			return href ? tr('inbox.nowAvailable') : tr('inbox.wasAvailable');
		case 'request_failed':
			return tr('inbox.requestFailed');
		case 'download_failed':
			return tr('inbox.downloadFailed');
		default:
			return tr('inbox.generic');
	}
}

export function notificationExplanation(kind: string, href?: string) {
	switch (kind) {
		case 'request_pending':
			return tr('inbox.newDetail');
		case 'request_approved':
			return tr('inbox.approvedDetail');
		case 'request_rejected':
			return tr('inbox.rejectedDetail');
		case 'request_available':
			return href ? tr('inbox.availableDetail') : tr('inbox.unavailableDetail');
		case 'request_failed':
			return tr('inbox.failedDetail');
		case 'download_failed':
			return tr('inbox.failedDownloadDetail');
		default:
			return '';
	}
}

export function notificationAction(href: string | undefined, admin: boolean) {
	if (href === '/wishlist' && admin) return { href, label: tr('inbox.openRequests') };
	if (href === '/downloads')
		return { href, label: admin ? tr('inbox.openDownloads') : tr('inbox.openMine') };
	if (href && /^\/library\/albums\/[A-Za-z0-9_-]+$/.test(href))
		return { href, label: tr('inbox.openAlbum') };
	return undefined;
}

export function displayNotificationCount(value: number) {
	return new Intl.NumberFormat(locale.language).format(value);
}

export function notificationTime(value: string) {
	const date = new Date(value);
	return Number.isFinite(date.getTime())
		? formatLocalDate(date, { dateStyle: 'medium', timeStyle: 'short' })
		: '';
}

export function musicRequestTitle(title: string | undefined, id?: string) {
	const label = title?.trim();
	if (label) return label;
	const reference = /^wt_([0-9a-f]{16})$/i.exec(id ?? '')?.[1].toUpperCase();
	return reference ? tr('inbox.linkReference', { reference }) : tr('inbox.link');
}

export function pendingRequestLabel(count: number) {
	return tr(count === 1 ? 'inbox.pendingOne' : 'inbox.pendingOther');
}

export function unreadNotificationLabel(count: number) {
	return tr(count === 1 ? 'inbox.unreadOne' : 'inbox.unreadOther');
}
