# Troubleshooting

| Symptom | Start here |
| --- | --- |
| The web interface does not open | Confirm the server is running and open its configured address. On the host, try `curl -fsS http://127.0.0.1:8080/healthz` if you kept the default port. For Linux system services, use `systemctl status audiofonyx` and `sudo journalctl -u audiofonyx -n 100 --no-pager`. With Compose, check `docker compose ps` and `docker compose logs audiofonyx`. |
| The first library scan finds nothing | Check that the selected folder is a server-side path, the process can read it, and music files are present. In Docker, use the path inside the mount, then rescan. |
| Playlists or favorites differ between users | That is expected. Confirm you are using the intended account and check its Collection. |
| The administration menu is missing | Check which account is signed in. Regular users do not have access to server administration. |
| Sign-in works locally but not through HTTPS | Confirm the certificate, public origin, immediate proxy IP, forwarded protocol and preserved Host. See [Security](security.md). |
| Sign-in is requested again after restore | That is expected: the restore invalidates browser sessions. |
| A request was approved but the track is absent | Check the download status and external tool availability. Approval is not completion. |

For a useful bug report, note the Audiofonyx version, native or container
installation, and the steps to reproduce it. Remove tokens, cookies, passwords,
private URLs and personal library data from logs. Report security issues through
the [security policy](../SECURITY.md).
