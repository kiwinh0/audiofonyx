# 0002 — SvelteKit SPA embedded in the binary

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

The admin interface needs live job progress, tables, filters, a tool manager and a comfortable visual language. It must ship inside the Go binary with no Node runtime in production. We want a quiet, modern interface rather than a generic admin template.

## Decision

The interface is **Svelte 5 (runes) + TypeScript (strict) + SvelteKit 3** using `@sveltejs/adapter-static` in SPA mode (`ssr = false`, fallback `index.html`). **Tailwind CSS 4** provides utilities over our own CSS custom-property design tokens. Icons are from `@lucide/svelte`; fonts are self-hosted variable fonts (`@fontsource-variable/inter`, `@fontsource-variable/manrope`).

The Vite build output is copied to `internal/webui/dist/` by `make web-build` and embedded with `go:embed all:dist`. In development Vite proxies `/api` to `127.0.0.1:8080`. There is no server-side rendering; all data comes from the Go API.

SvelteKit 3 uses **`#lib/...`** subpath imports declared in `package.json`; `$lib` was removed. TypeScript modules imported through `#lib` use an explicit `.js` suffix.

## Consequences

- Positive: rich interactive UI with a small runtime; no Node process in production; one deployable binary; ordinary accessible HTML/ARIA primitives available.
- Negative: another language/toolchain in the build; generated `internal/webui/dist` must not be committed (only `.gitkeep` is tracked); first build requires npm ci.
- UI direction is documented separately in `docs/design.md`; accessibility, reduced-motion and contrast are part of the definition of done.

## Alternatives considered

- **Go templates + HTMX**: simplest operationally and enough for basic tables; rejected because we want an app-like, highly polished interface and richer interactions.
- **TypeScript + DOM without a framework**: viable for a few pages, but we would end up writing a worse framework.
- **React/Vue**: capable but not chosen; more JS runtime/ceremony for no benefit here.
- **SvelteKit with SSR**: would require Node in production. Rejected.
