# Security and backups

- **Finish first-run setup privately.** A new instance allows the first visitor
  who completes setup to create its administrator. Keep the listener private
  until that account exists.
- **Use HTTPS for remote access.** When a reverse proxy terminates TLS, configure
  both `AUDIOFONYX_PUBLIC_ORIGIN` (for example `https://music.example.net`, no
  trailing slash) and `AUDIOFONYX_TRUSTED_PROXY_IP` (the exact IP address of the
  immediate proxy as seen by Audiofonyx). Preserve the public Host and have the
  proxy set `X-Forwarded-Proto: https` itself. Do not expose the upstream port to
  clients directly. A local proxy test is not validation of your deployment.
- **Keep access separate.** Give regular users their own accounts and reserve
  administration for operators. Configure OpenSubsonic separately if needed.
- **Back up the data and the music.** The administration database backup is an
  SQLite snapshot, not an archive of music folders or the entire data directory.
  Safeguard the installation's data directory and encryption key in a private
  backup. A scheduled database restore invalidates web sessions; sign in again
  after the server restarts.

See [Backups and restore](backups.md) for the operator workflow.

See the [security policy](../SECURITY.md) for private vulnerability reporting.
