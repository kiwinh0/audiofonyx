# Schema migration reauthentication evidence

The server at `26ad795` passed a native Debian 13 ARM64 HTTP regression
using only synthetic account data and a test-signed staged package. A bearer,
cross-origin request, missing recovery acknowledgement, absent or invalid
TOTP, and incorrect password could not queue a migration. A valid browser
session, password, TOTP and acknowledgement queued protocol 2.

An independent browser pass used the same backend and the migration UI from
`bf9552e`. The migration dialog and its API call match `26ad795`; unrelated
playback changes are not covered by this browser pass. The fixture supplied
staged-release status from local test artifacts rather than requesting a
public release. Login with TOTP succeeded. Blank and invalid codes were
rejected by the migration dialog; it cleared credentials and acknowledgement
and disabled resubmitting until the acknowledgement was checked again.
Correct credentials and acknowledgement displayed the exact version as queued,
not installed. Inspection confirmed a marker containing only schema 2 and
the expected synthetic version. There was no running supervisor consuming
that marker, so this pass does not claim installation or migration.
