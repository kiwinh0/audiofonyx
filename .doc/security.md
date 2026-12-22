# Security and backups

- **Finish first-run setup privately.** A new instance allows the first visitor
  who completes setup to create its administrator. Keep the listener private
  until that account exists.
- **Use HTTPS for remote access.** Put a reverse proxy or a tunnel in front, with its
  own certificate. Audiofonyx can be opened from any address, so there is no domain to
  configure. Answer yes to the proxy question of the installer, or set
  `AUDIOFONYX_TRUST_PROXY=true`, and failed sign-ins are counted for each visitor
  instead of for the proxy. If two are chained, set `AUDIOFONYX_TRUST_PROXY_HOPS=2`.
  Leave it off when visitors connect directly: they could then choose the address they
  are counted under. The proxy has to send `X-Forwarded-Proto` and add the visitor to
  `X-Forwarded-For`, as they usually do.
- **Keep access separate.** Give regular users their own accounts and reserve
  administration for operators. In the next release, create separate device
  credentials using the signed-in account page. Use media-only tokens for the
  Android app and generated device usernames/passwords for OpenSubsonic.
  Media tokens can read and mark notifications as read only for their own
  account; they cannot manage users, credentials or server settings.
  Revoking one device does not require changing your account password. Signing
  out of the browser or changing that password does not revoke separate device
  credentials; revoke the affected credentials individually. Keep the
  optional legacy OpenSubsonic account separate; see [Accounts and clients](accounts.md).
- **Keep credentials private.** Do not paste passwords or access tokens into
  server URLs, screenshots or reports. Treat the clipboard and any exported
  diagnostic data as sensitive. Do not copy a browser password into a media
  client. Review device credentials again after restoring an older snapshot,
  because it may contain credentials that were revoked later.
- **Back up the data and the music.** The administration database backup is an
  SQLite snapshot, not an archive of music folders or the entire data directory.
  Safeguard the installation's data directory and encryption key in a private
  backup. A scheduled database restore invalidates web sessions; sign in again
  after the server restarts.

See [Backups and restore](backups.md) for the operator workflow.

See the [security policy](../SECURITY.md) for private vulnerability reporting.
