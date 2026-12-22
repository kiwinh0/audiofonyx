## Audiofonyx 0.1.0 Beta 5

This beta makes automatic music searches more predictable and shows where
a download is spending its time.

### Changed

- Automatic YouTube Music searches now bound metadata verification so a slow
  candidate cannot hold up an attempt indefinitely. The queue still handles
  one download at a time, and results still need to pass the match checks.
- Download history distinguishes a timed-out search from a partially
  verified one. The active download shows preparation before transfer
  progress is available. See [acquisition timings](docs/acquisition-timings.md)
  for what each phase measures.
- A downloader is stopped if its progress stream can no longer be read,
  rather than being left running without usable progress.

### Fixed

- The native maintenance guard directory stays traversable under the
  installer's private file settings, so the existing service account can
  carry out the reviewed maintenance checks.

### Upgrading

Beta 5 uses the same database schema as Beta 4. A compatible managed
Beta 4 installation can use its existing same-schema update path; enabling
the experimental schema supervisor is not required for this update.
Betas 1, 2 and 3 cannot apply this schema change through their default
web launchers. Use the reviewed [native maintenance procedure](docs/native-schema-maintenance.md)
on eligible installations. Beta 3's separate schema route requires an
already opted-in, eligible supervisor and explicit administrator confirmation.
Docker and Docker Compose updates remain manual from the host.

Use only published, officially signed packages. The search changes reduce
how long slow verification can hold an attempt in controlled tests; they
are not a promise of faster downloads on every server or network.
