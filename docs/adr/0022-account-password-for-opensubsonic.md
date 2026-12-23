# 0022 — Accept the account password from OpenSubsonic clients that send it

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

OpenSubsonic clients could only sign in with a compatibility credential. People type their
account name and password, get «wrong password» and give up. Account passwords are stored as
PBKDF2 hashes, so token sign-in (`t` = MD5 of password and salt) cannot be checked against them,
but the older form that sends the password itself (`p`) can. Some clients, Amperfy among them,
fall back to it on their own.

## Decision

`/rest` also accepts an account's name and password in `p` (plain or `enc:` hex). Accounts with
two-factor sign-in are refused and keep using compatibility credentials. Token sign-in and the
existing credentials are unchanged. The wrong-password limit applies as before. A matching
password is remembered in memory as a keyed digest tied to the stored hash, because deriving the
key on every request would stall a client loading covers.

## Consequences

- Positive: a client that sends the password works with the same name and password as the web.
- Negative / trade-offs: that password travels in the query string of every request. HTTPS hides
  it on the network, but a proxy that logs URLs would record it, and it cannot be revoked without
  changing the account password. Our own access log records only the path.
- Follow-up: clients that only do token sign-in still need a compatibility credential.

## Alternatives considered

- Keep compatibility credentials only: safer, but the sign-in failure is hard to understand.
- Store account passwords encrypted so token sign-in works: a leaked key would expose every
  password.
