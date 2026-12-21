**Four files for a native Linux release**

### Changed

- Linux releases now ship two architecture packages, one manifest and its
  signature. The installer uses the same signed manifest as the web updater.
- Each Linux executable carries its installer launcher, so there is no separate
  launcher file to download. A fresh install downloads only the package for its
  own architecture.
