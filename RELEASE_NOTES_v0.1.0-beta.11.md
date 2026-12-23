**A tidier server page**

A small version. Servers on beta 10 announce it on their own, within an hour or so.

### Changed

- The container images for AMD64 and ARM64 are each built on a machine of that kind. What
  they contain is the same.

### Fixed

- The music and podcast cards of the server page have the same height on wide screens.

### Upgrading

From beta 6 or later, update from the server page. This version does not change the
database, and the server copies it first anyway.

If your server still runs beta 5 or earlier, run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
