# Audiofonyx web

The admin interface for Audiofonyx: Svelte 5 (runes) + TypeScript + SvelteKit 3 in static SPA mode, styled with Tailwind CSS 4 over our own tokens.

```bash
npm ci
npm run dev       # Vite proxies /api to http://127.0.0.1:8080
npm run check
npm run lint
npm run test
npm run build     # writes web/build; make web-build copies it into the Go embed dir
```

See the root [README](../README.md) and [development guide](../docs/development.md). Use `#lib/...` imports (SvelteKit 3 removed `$lib`) and `resolve()` from `$app/paths` for internal links. UI copy lives in `src/lib/locales/`, one file per language; code and docs are English.
