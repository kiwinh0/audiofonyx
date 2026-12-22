# Block 2: independent HTTP verification

Tested server source `54c44d2` (schema 31) from a separate checkout on macOS
ARM64. Built the native Go server and verified its commit via System Info.
The real HTTP process listened only on loopback with a disposable SQLite
database, two synthetic FLAC tracks, and separate administrator and listener
accounts using freshly issued media tokens. The fixture and running process
were removed after the tests. No deployed instance or user data was used.

| Area | Observed result |
| --- | --- |
| Original audio | Anonymous request rejected; authenticated full download was byte-for-byte identical to source. Range response was 206 with exact bytes and Content-Range. |
| MP3 profile | FFmpeg advertised the capability. Request produced 96 kbps MP3; FFprobe identified the codec and bitrate, and FFmpeg decoded the complete response. HEAD gave profile headers. Range was not applied to the converted representation. Streaming added no history entry. |
| Qualified history | The 30-second limit and short-track half-duration limit rejected submissions one millisecond short. Rows reported 48-hour-old events. Eight concurrent identical submissions created one row, and another account using the same UUID got its own row. Conflicting payload, mismatched account and mismatched instance were rejected. |
| Replay after clear | Clearing one account did not affect the other. Exact retries after clear and after restarting the server did not create new history. |
| Explicit handoff | Discovery listed only the caller's snapshots. Foreign-account copies and either stale revision were rejected without replacing the destination. A valid copy preserved the duplicated queue items and current position, cleared now-playing, and left the source unchanged. The result survived a restart. |

## Follow-up finding

A source can still appear in device discovery after its current track vanishes.
After removing one fixture file and scanning, its stream returned 404 but a
copy with still-current revisions returned 200 and replaced a destination that
had playable content. Consider omitting unavailable current tracks from
discovery and checking indexed availability inside the copy transaction before
replacing the destination. The client should also handle the file disappearing
after a successful copy. This check did not change product code.

## Limits

These were real HTTP and audio checks, not tests of browser controls, Android
offline collection or Android Auto. Linux/systemd and container packaging,
HTTPS proxy behavior, browser features, third-party player compatibility and
conversion saturation or disconnects were not exercised in this pass.
