**New versions are announced on their own**

The server looks for a new version every hour and tells the administrators. The update card
and its window have a new design.

### Added

- A red dot on the administration button, and a notice in Notifications and in the side
  menu, when there is a new version. Only administrators see them.
- The update card shows what a version brings by kind of change, when the last check was
  made, and a link to all the versions.

### Changed

- The update card changes colour with its state: up to date, new version, or not checked.
- The update window shows the progress of each step, with new animations.
- Changing the beta channel looks for a version at once.

### Fixed

- The installed version is shown in one place on the server page, not two.

### Upgrading

From beta 6 or later, update from the server page. This time you still have to check for
it by hand: servers announce new versions from this one on. This version does not change
the database, and the server copies it first anyway.

If your server still runs beta 5 or earlier, run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
