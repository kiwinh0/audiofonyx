# Published native release lineage QA

This isolated Debian 13 ARM64 systemd run exercised the **published** native
assets, not locally built or relabeled candidates. The publisher public key
verified each three-release manifest and the ARM64 bundle matched its pinned
digest. Beta 1's original local install path also verified its historical
signed SHA256SUMS file.

| Release | Running commit | Database schema | Published ARM64 archive SHA-256 |
| --- | --- | --- | --- |
| v0.1.0-beta.1 | `e494863dcd7d3504faabcae370a93f841c796fe6` | 26 | `1d4789fe4f9e411ec419f17f1a5ad187fb809faa9c4e7a337494caad0502cc82` |
| v0.1.0-beta.2 | `f16410b1abee886a8b6e7be605cc9292e4e66a8e` | 26 | `3fef407b039a1e6f1565a3a901593b78e64307c210cd0d47ca025a2d4493e178` |
| v0.1.0-beta.3 | `0a86946f3062f1bf35e5fe345beb7cbcf482cbef` | 32 | `058bc76fc5ee16b4a3728bcb8463a4101d11f581c5c6222b87c122c9024a2610` |

1. The original beta 1 installer created a private per-user prefix. A
   disposable systemd unit ran that installer-generated, journal-aware
   launcher. The fixture established an administrator, a browser session,
   a bearer token, and a synthetic indexed audio file.
2. The actual beta 2 bundle was placed into the managed launcher's native
   staged-update format and queued locally. The unmodified original launcher
   applied it and preserved schema 26. This covered the launcher apply path,
   not authenticated web discovery, downloading, or queuing.
3. The actual beta 3 bundle was queued the same way. The same-schema
   launcher refused the unequal migration set and restarted beta 2;
   no database migration occurred. This is expected, not a way to upgrade
   across schemas.
4. The documented offline maintenance tools at `0a86946` used a persistent
   systemd barrier. A start attempt was blocked while it was installed.
   Damaging the candidate signature caused refusal with the database hash
   unchanged. The valid beta 3 package cloned and migrated schema 26 to 32,
   then started through the original systemd launcher at the exact commit.
5. Rollback without explicit data-loss acceptance was refused. Explicit
   rollback restored beta 2, its original schema 26 and data. Finalization
   archived the rollback journal and retained the previous executable and
   pre-migration database.

At each successful start, including beta 2 after refusal and after rollback,
the **same pre-upgrade cookie** still authenticated, bearer-only access
returned identical audio range bytes (HTTP 206), and SQLite integrity
checking passed. The fixture and its unit were removed.

This does not test a user installation, Proxmox/LXC directly, an AMD64 systemd
migration, Docker, the experimental web schema supervisor, or a beta 1 layout
that has no initialized managed launcher. Separate historical disk exhaustion
coverage is recorded in [the beta 3 rehearsal](beta3-release-rehearsal.md).
