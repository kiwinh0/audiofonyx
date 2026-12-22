**Sign in from anywhere, and a simpler installer**

Audiofonyx can now be opened through any reverse proxy or tunnel, and the Linux
service installs and updates itself with one short command.

### Added

- The server page offers stable versions, and betas if you turn on **Beta channel**.
  It starts on for servers that already run a beta.
- The Linux service installs updates by itself, also when they change the database. It
  checks that the new version runs and copies the database first.
- Container images for AMD64 and ARM64, published with each version.

### Fixed

- Signing in through HTTPS failed unless the exact address of the proxy was set. Any
  proxy or tunnel works now, and the page shows the real reason if signing in fails.
- An empty or unreadable music folder no longer removes its tracks from the library.
- Cancelled downloads stay cancelled, and only new podcast episodes are downloaded
  automatically.
- Database backups are only published when they are complete.
- Password guesses are also limited from sessions that are already signed in.

### Changed

- The installer asks for the port, the channel and whether there is a proxy or a tunnel
  in front, and ends with the address of the server. There is no setup link with a code:
  the first person to open a new server creates its administrator, so do it before
  exposing it to the Internet.
- Every error the server sends is shown in English or Spanish.

### Upgrading

On Linux, run the installer once, even if you can update from the page. It keeps your
port, accounts and data, and later versions can then be installed from the page:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

If you use a proxy or a tunnel, answer yes when it asks, so each visitor is seen at
their own address.
