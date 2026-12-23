**Downloads sorted by how they ended**

The downloads page now has a list for each status, so a download that failed is easy to
find and try again.

### Added

- Four lists in Downloads: in progress, finished, failed and cancelled, each with its
  count.
- Each list is cleared on its own. The music in your library is not deleted.

### Fixed

- Many finished downloads no longer hide older ones that failed or were cancelled. Each
  list shows its newest 200.

### Upgrading

From beta 6 or later, update from the server page. From beta 8, the new window shows each
step, and the page loads again by itself. This version does not change the database, and
the server copies it first anyway.

If your server still runs beta 5 or earlier, run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
