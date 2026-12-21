## Audiofonyx 0.1.0 Beta 2

This prerelease simplifies native Linux downloads. It ships one archive for
AMD64, one for ARM64, a shared release manifest, and its detached signature.
The installer and updater still verify the signed manifest and the exact
archive before installing it.

### Install on Linux

Use the Linux quick start in the README and select **Beta**. Use an ordinary
user account, choose the port, and follow the start command shown by the
installer. The installer does not create a system service.

### Update an existing installation

Managed native Debian beta installations can use the administrator's web
updater for a compatible same-schema upgrade. Back up the server data before
upgrading. Docker and Docker Compose deployments continue to be updated from
the host; the native release does not change any container tags.
