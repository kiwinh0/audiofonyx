/** Where to go after signing in: only an address of this same site, never one given by a crafted link. */
export function nextAddress(next: string | null, origin: string): string {
	if (!next?.startsWith('/')) return '/';
	try {
		const url = new URL(next, origin);
		// The whole address is returned because a path such as //host would be read as another site.
		if (url.origin === origin && !url.pathname.startsWith('/login')) return url.href;
	} catch {
		// An address that cannot be read is ignored.
	}
	return '/';
}
