# Direct beta 1, beta 2 and default beta 4 to beta 5 on Debian 13 ARM64

The fixture ran Debian 13 with systemd on arm64. The exact candidate was
`v0.1.0-beta.5`, source `c551d91b40b3d4376c0fd2c922be0706226140bf`,
schema 33. The ARM64 archive SHA-256 was
`77f5c49a87bd3324d3bb1185a4bd974a77951b8c4ce5fef6877632aada947995`.
A disposable test signer authenticated the candidate archive through the
signed manifest. These are private rehearsal bytes, not a public release.

| Route source | Exact published source revision | Official arm64 archive SHA-256 | Starting schema |
| --- | --- | --- | --- |
| v0.1.0-beta.1 | `e494863dcd7d3504faabcae370a93f841c796fe6` | `1d4789fe4f9e411ec419f17f1a5ad187fb809faa9c4e7a337494caad0502cc82` | 26 |
| v0.1.0-beta.2 | `f16410b1abee886a8b6e7be605cc9292e4e66a8e` | `3fef407b039a1e6f1565a3a901593b78e64307c210cd0d47ca025a2d4493e178` | 26 |

| v0.1.0-beta.4 | `062f98a00d5a9d1ad07c8b2931b030fe32f931db` | `30bc8602109d8e44f586469c8dc3537745b807cfd6df396966ac848c40b5c8bb` | 33 |

## Fixture and commands

Each baseline had a fresh private installation and a distinct loopback
systemd unit. The original signed archive was verified against the pinned
publisher key and passed to that tag's `scripts/native-install.py`:

```text
python3 -B native-install.py --prefix <private-prefix> install --port <port> \
  --bundle audiofonyx-linux-arm64.tar.gz --manifest <signed-manifest> \
  --signature <signature> --trusted-key <historical-public-key> \
  --expect-version <source-tag>
python3 <private-prefix>/launcher.pyz --prefix <private-prefix> \
  serve --port <port> --enable-managed-apply
```

Beta 1 used its historical signed SHA256SUMS. Betas 2 and 4 used their pinned signed
JSON manifest with `--signed-release-manifest`. After authenticating and
installing each earlier release, only the private fixture prefix was
configured to trust the temporary candidate public key. No official
private key, deployed trust configuration, public service, or personal
account was involved.

Each fixture created a synthetic administrator, browser session, bearer
token, and indexed audio track on its own starting version. After each
restart it checked the exact full commit and schema, authenticated with
the original browser cookie and then with the original bearer alone,
compared a 128-byte audio range against the fixture file (HTTP 206), and
ran SQLite integrity checking.

### default-refusal

On both v0.1.0-beta.1 and v0.1.0-beta.2 the authentic candidate was staged in
`data/updates/v0.1.0-beta.5`. While the service was stopped, each shipped
same-schema helper rejected it for a different migration set; the database
SHA-256 was byte-identical across the refusal. Then an atomic, native-format
`apply-pending.json` queued the same signed candidate for that original
systemd launcher. Its journal recorded the same refusal and the exact older
release restarted on schema 26 with the same account, token and audio.

### offline-maintenance

Both v0.1.0-beta.1 and v0.1.0-beta.2 installed the candidate **directly**,
without an intermediate version. With the documented persistent systemd
barrier in place, the unit refused to start. The candidate's own
`scripts/native-migration-maintenance.py activate --expect-current
<source-tag> --expect-version v0.1.0-beta.5 --bundle <archive> --manifest
<manifest> --signature <signature>` rejected an altered signature without
changing the database. Using the valid signature, it retained a backup
whose SHA-256 matched the rollback record and whose SQLite integrity and
schema 26 were verified independently.

The migrated server started at the exact beta 5 commit with schema 33 and
passed a second explicit restart through the previous launcher. Rollback
without explicit data-loss acceptance was rejected. With acceptance it
restored the exact historical binary, schema 26, cookie, bearer, and audio.
Explicit finalization archived the journal and retained the previous binary
and pre-migration snapshot. Both disposable units and all fixture data
were removed.

### same-schema (default beta 4 launcher)

The genuine v0.1.0-beta.4 arm64 install used its default same-schema
launcher, with no protocol-2 opt-in. The baseline administrator created a
media-scoped bearer with password confirmation. The native format placed
the temporary signed candidate into the staged update directory and queued
it locally. The original beta 4 launcher verified and applied beta 5 with
no migration; both its first boot and a separate explicit systemd restart
returned the full candidate commit and schema 33. At both boots, the
pre-update cookie, bearer-only exact HTTP 206 audio bytes and database
integrity checks passed.

The update journal finalized. Its recovery directory retained an executable
and release identity that matched the SHA-256 values captured before the
update. The retained database snapshot passed SQLite integrity; its schema
remained 33, with the original indexed track and administrator present. The
disposable fixture was then removed.

No UI or public download service was used for staging. The direct upgrades
exercised the offline transaction tools and systemd guards, not the new
root-owned interactive wrapper, Docker, real Proxmox/LXC, AMD64 runtime,
or the separate beta 3/4 opt-in supervisor routes.
