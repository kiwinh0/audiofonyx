# Listening audit: verification evidence

These checks apply to the local server source at `477052e` and the schema 30 development candidate. They are not a published release or a claim about the existing beta.

| Area | Verified result |
| --- | --- |
| Automated | 109 web tests, web checks, full Go package tests and Go vet passed. |
| Database transition | A real disposable schema 26 database was backed up, migrated to schema 30 and restored in isolation. This did not cut over an installed Linux systemd service. |
| Player | In a browser, the compact/expanded transitions retained a single audio element and playback advanced from about 3 to 7 seconds. A paused track at about 11 seconds did not animate its library row. |
| Mobile and profile | Browser checks at 320 and 390 CSS pixels; the flagged language menu accepted a pointer selection above the compact player and Escape worked from the keyboard. |
| Credentials | The OpenSubsonic creation flow was checked in a browser with incorrect and correct reauthentication. The media-token endpoint was verified through the API; the last browser click for media-token creation was blocked in the test session and is not recorded as passed. |
| App interoperability | The Android app used a disposable schema 30 server for the private-network connection and renewed consent, podcast isolation and offline cache checks. These are not physical Android Auto, iPhone or CarPlay results. |

## Still open

Test the Linux systemd migration and service cutover from the installed beta
with backups, and verify recovery on that deployment before publishing.
The current managed web update is same-schema only; a different migration
digest requires the reviewed transition in the [roadmap](audit-roadmap.md).
Transcoding, shared playback handoff and history thresholds during offline
playback remain outside this evidence. No automatic server URL alias migration
has been verified.

## Final narrow-player browser check

At 320 × 680 CSS pixels in Spanish, the prior expanded-player dialog overflowed
horizontally by 15 pixels and clipped the duration. On the exact corrected
candidate `9c8502c`, both the page and the dialog had a client width and
scroll width of 320 pixels. No button or input extended past the dialog.
The duration and favorite control were visible, and the queue label wrapped.
The queue and lyrics views also fit within 320 pixels.

With the synthetic library track playing, the same browser audio element
advanced from 0.41 to 4.03 to 7.92 seconds across the expanded views. After
folding and pausing, a single audio element remained paused at 8.225 seconds
and the library row showed no animated equalizer. On the unchanged prior
390-pixel layout, the Spanish profile language menu displayed its flags above
the compact player, the podcast remained separate from the music library, and
its forward-30-seconds control moved playback from about 4 to 34 seconds.

The checks used a disposable local browser fixture with synthetic media and
accounts, not a production server or physical phone.
