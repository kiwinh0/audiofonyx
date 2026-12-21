# 0010 — First-party users, sessions and API tokens

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

The first-party API started open because it bound loopback and had no accounts. That is insufficient once the server is reached over a LAN or reverse proxy; the OpenSubsonic credential is a separate protocol account and does not protect the `/api` surface. The product needs a small, local, understandable access model without adding an external identity provider.

## Decision

- Add `users`, `sessions` and `api_tokens` tables (migration 0007). Users have `admin` or `listener` roles. Passwords are PBKDF2-HMAC-SHA256 with a 16-byte salt and 210,000 iterations (stdlib `crypto/pbkdf2`).
- Sessions are random 256-bit tokens whose SHA-256 hash is stored; the browser gets a 30-day `HttpOnly`, `SameSite=Lax` cookie (`audiofonyx_session`, `Secure` on TLS or `X-Forwarded-Proto: https`). Bearer API tokens are prefixed `afx_`, shown once and stored as SHA-256 hashes.
- **Open mode until the first admin exists.** `POST /api/v1/auth/setup` is available only while no user exists and creates the first admin. Once any user exists, `/api` requires a session cookie or Bearer token except health, system info and `auth/status|setup|login|logout`; `/rest` keeps its own credential and auth. The UI redirects to `/login` on 401.
- Permissions are deliberately coarse: listeners can use library, acquisition, podcasts, collection and their own tokens; non-GET settings, tools, maintenance and all user-management calls require admin. `/login` handles setup/login and hides app chrome; `/access` handles session, token and user management plus remote-access guidance.
- The API remains loopback-bound by default. TLS termination/proxy and the "do not expose before setup" warning are documented.

## Consequences

- Positive: no external service, small dependency surface (stdlib), easy browser session, revocable CLI/integration tokens, real multi-user accounts, open-mode preserves local development without migration pain.
- Negative: no password reset/change flow, email, OAuth, rate limiting, refresh-token rotation or fine-grained permissions; sessions persist up to 30 days and are not listed; the setup endpoint is open until claimed; `/health` and `/system/info` remain public; OpenSubsonic still has only one separate account.

## Alternatives considered

- Rely only on the loopback binding: no safe reverse-proxy or LAN use. Rejected.
- HTTP Basic auth on every API call: awkward for the SPA and leaks credentials more readily. Rejected.
- Reuse the OpenSubsonic account for the first-party API: couples two protocols and breaks token semantics. Rejected.
- External OIDC provider: too heavy for the self-hosted single-binary goal at this stage.
