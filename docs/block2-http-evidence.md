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

## Follow-up: unavailable tracks in a handoff

The initial build advertised a source after its current file disappeared; a
copy with still-current revisions returned 200 and replaced a destination
that had playable content, although the copied stream returned 404.

On the follow-up candidate, discovery returned the current track title and
artist and stopped listing the source after the current track was removed and
the library rescanned. The copy returned 409 without changing the destination
for both a missing current track and a missing noncurrent queue item.
Previously passing HTTP checks also passed on this candidate. This is an
indexed-availability check, not a guarantee against a file disappearing after
a successful copy.

## Integrated browser verification

On the exact macOS build from `410612b`, a synthetic administrator opened
Home, reviewed a saved queue, and explicitly copied it from another device.
The two identical queue entries stayed in order. The page held one audio
element and left it paused at 1.234 seconds. After starting playback,
History was empty at 5.4 seconds. At about 37 seconds, playback was paused
and History showed exactly one entry for the track. After signing out and
using a different synthetic account, neither the saved queue nor the
history entry appeared. The browser tab and the loopback fixture were
closed afterward. No production instance or data was used.

## Limits

The browser pass did not exercise offline replay, Android offline collection
or Android Auto. Linux/systemd and container packaging, HTTPS proxy
behavior, third-party player compatibility, and conversion saturation or
disconnects were not exercised in this pass.
