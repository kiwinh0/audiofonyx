import { startLanguage } from '#lib/i18n.svelte.js';

// The admin interface is an embedded SPA served by the Go binary. There is no
// Node runtime in production and no server-side rendering.
export const ssr = false;
export const prerender = false;

// The texts are ready before the first paint, so no page flashes in English.
export const load = startLanguage;
