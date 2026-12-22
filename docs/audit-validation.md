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
