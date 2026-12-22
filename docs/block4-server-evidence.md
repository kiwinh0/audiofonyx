# Block 4 server verification

The macOS ARM64 review executable was built from exact source commit
`e232177d989e93fe03b5fd85ecdc287550f20459` with the production SPA embedded.
It reports `audit-block4-e232177`, records an unmodified source revision in
Go build metadata, and has SHA-256
`dafbe83a1007f84bf57de0652e5f55c9be2d4364249a9c85eed5f782b96c82c8`.
Subsequent documentation-only commits record evidence; they did not rebuild
the artifact or change its executable source.

- The full Go tests and vet passed. The Svelte check, lint, production build
  and all 119 web tests passed. Bash syntax validation and 45 offline Python
  tests passed, including the installer, release channels, migration maintenance,
  preflight, experimental supervisor, apply and snapshot checks. OpenSSL 3 was
  selected only for the test process and its sanitized child path on macOS.
- A disposable loopback instance of the exact review executable served the
  embedded SPA and completed synthetic administrator setup. Its migration
  ledger reached schema 32 and SQLite integrity checked out. The media API
  advertised original HTTP ranges and bounded seekable MP3 as separate options;
  managed updates were disabled by default.
- Uncached controlled HTTP tests checked guarded queue publication. They
  preserved the exact zero-based `current_index` for repeated tracks and
  rejected mismatched account or instance identities, unavailable tracks and
  stale revisions. Controlled Discover tests verified that available chart
  sections survive failures in other sections and that stale results are
  bounded. The native and Subsonic transcoding HTTP tests also passed.
- A separate [live catalog smoke test](live-catalog-qa.md) made exactly one
  public Deezer artist-profile lookup, which succeeded. That does not verify
  live charts or Android or Android Auto presentation.
- See the separate [Debian 13 systemd and browser evidence](native-schema-debian13-verification.md)
  for the synthetic migration environment. The macOS review smoke did not
  repeat that browser-to-restart flow. The managed migration path is experimental
  and off by default. These checks do not claim a production deployment or
  public release.
