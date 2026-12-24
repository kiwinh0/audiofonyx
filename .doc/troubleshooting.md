# Troubleshooting

| Symptom | Start here |
| --- | --- |
| The web interface does not open | Confirm the server is running and open its configured address. On the host, try `curl -fsS http://127.0.0.1:8080/healthz` if you kept the default port. For Linux system services, use `systemctl status audiofonyx` and `sudo journalctl -u audiofonyx -n 100 --no-pager`. With Compose, check `docker compose ps` and `docker compose logs audiofonyx`. |
| The first library scan finds nothing | Check that the selected folder is a server-side path, the process can read it, and music files are present. In Docker, use the path inside the mount, then rescan. |
| Playlists or favorites differ between users | That is expected. Confirm you are using the intended account and check its Collection. |
| The administration menu is missing | Check which account is signed in. Regular users do not have access to server administration. |
| Sign-in works locally but not through HTTPS | Beta 5 and earlier refuse a proxy or tunnel that is not configured by address: update. Then confirm the certificate, and that the proxy keeps `Host` or sends `X-Forwarded-Host`. See [Security](security.md). |
| Sign-in is requested again after restore | That is expected: the restore invalidates browser sessions. |
| The server runs out of memory or stops answering while downloading | Beta 19 and earlier leave some 85 MB in `/tmp` each time a search is cut short. Update; restarting the service empties what is there. |
| A request was approved but the track is absent | Check the download status and external tool availability. Approval is not completion. |

## Slow music downloads

Open **Downloads → Details** and review the timing entries in the activity
history. The entries show elapsed time and the source when it applies.
**Preparing audio transfer…** does not mean bytes are flowing; percentage
progress appears after the first positive transfer update.

Separate queue wait, candidate search and verification, the actual download
and preparation, and the final library import. A long total does not
necessarily mean a slow file transfer. If search dominates, record which
source was slow and whether fallback ran. If the transfer dominates, compare
another permitted download on the same host and network. Check tool
availability if preparation or probing fails.

One measured request on the previous search policy took 48.309 seconds.
YouTube Music search used 37.034 seconds (about 77%); fallback YouTube search
used 1.343 seconds; download and preparation used 9.014 seconds. Queue
wait and local import were negligible in that sample. This is one observed
request, not a throughput estimate or a measurement of the new policy.
External response times and media sizes vary; controlled fixtures test the
search decision and timeout, not real provider or host performance.

With the bounded automatic search, YouTube Music lists at most six lightweight
results and checks the full metadata for at most two under a shared 10-second
budget. A listing alone cannot qualify a result. If no verified match is
accepted, the existing fallback can still search. If evaluation timed out or
was incomplete and fallback found nothing, retry remains possible. A
conclusive no-match is not retried automatically. Manual preview search
is unchanged. The search budget does not cap total download time or replace
the [whole-attempt timeout](configuration.md).

For a useful bug report, note the Audiofonyx version, native or container
installation, and the steps to reproduce it. Remove tokens, cookies, passwords,
private URLs and personal library data from logs. Report security issues through
the [security policy](../SECURITY.md).
