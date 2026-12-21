# Releases and updates

The intended distribution source is
[Audiofonyx GitHub Releases](https://github.com/kiwinh0/audiofonyx/releases).
Commits on `main` are source history, not installable updates. Do not treat
a tag, a GitHub-generated source archive or an unsigned download as a release
bundle.

- **Native Linux:** the current [offline installer](../docs/native-install.md)
  validates a local bundle using a trusted public signing key. It is not a
  web updater and refuses a different release over an existing installation.
- **Docker Compose:** update from the host, not from the Audiofonyx web interface.
  Before changing a deployment, retain the previous image and a verified backup.
  The example Compose file builds from source rather than pulling a published image.

Before enabling a native web updater, publish authenticated release metadata
binding the version, channel and architecture to the artifacts. Verify it against
a key the installation already trusts. Preserve the existing binary and a
database backup, verify the new server starts, and document rollback. HTTPS
protects transport; it does not replace release signatures.
