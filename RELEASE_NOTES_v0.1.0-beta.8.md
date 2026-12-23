**Updates in one window that shows every step**

The server page now tells you whether there is a new version, and installs it from
start to finish without leaving the page.

### Added

- A window shows what a new version brings, sorted into added, changed and fixed,
  before you install it.
- Each step of the update is shown as it happens: signature, download, check, copy of
  the database with the installation, and restart.
- With Docker, the window gives you the command that updates the container, ready to
  copy.

### Changed

- **Check for updates** answers in the same place: you are up to date, a version is
  ready, or why it could not be checked.
- One button does the whole update. The page loads again by itself when the new version
  answers.
- If an update fails, the window says why, tells you that your version is still running
  and lets you try again.

### Upgrading

From beta 6 or 7, update from the server page. You will still see the old page this
time; the new window appears from the next version on. This version does not change the
database, and the server copies it first anyway.

If your server still runs beta 5 or earlier, run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
