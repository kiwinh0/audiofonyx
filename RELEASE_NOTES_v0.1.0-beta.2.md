## Audiofonyx 0.1.0 Beta 2

### Native Linux installation

- The quick installer now configures a dedicated systemd service on Debian
  (including Proxmox LXC) and Ubuntu, with automatic startup and a clear,
  color-coded installation summary.
- Create the first administrator through the web setup wizard using the
  private setup link printed by the installer. Existing installations retain
  their database and accounts.
- The installer prepares FFmpeg and ffprobe using the system package manager
  when missing, and installs and activates the recommended verified yt-dlp
  and QuickJS-ng releases. Existing healthy managed versions and pins stay
  selected.
- Signed updates and repair preserve a previous executable and SQLite
  snapshot. Uninstall retains your data and recovery state.

### Interface

- Removed the first-use tours for administrators and listeners and the
  separate Home first-library guide. The normal navigation and initial
  account setup remain available.

### Upgrading

Rerun the official Linux installation command and select Beta to update the
system service and provision any missing tools. The managed beta update
transaction requires identical database migrations. Back up your data before
upgrading. Docker images are published separately.
