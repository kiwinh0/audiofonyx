# Listening history API

`GET /api/v1/library/history` is account-scoped and returns `history`, newest
first. The default is 50 entries. Clients may send a nonnegative `offset` and
a `limit` up to 500. Requests containing either pagination parameter receive
`paginated: true`. The order is descending event time, then descending event ID.
Offset pages are not a snapshot: a new listen can move older entries down, so
clients may deduplicate by event ID and refresh the first page.

The app and web listening-history calls report a playback start today. A
history row is not proof that a track or episode finished. OpenSubsonic
`submission=false` is only a now-playing notification and does not append history;
explicit submissions made with an account device credential share the native
account's history. The legacy shared OpenSubsonic credential remains isolated.

Before adding offline replay or treating entries as qualified listens, agree
on one client policy. The proposed first-party policy is to submit after 30
seconds of actual audible playback or half the known duration, whichever is
shorter. Seeking and buffering do not count as listening. This threshold and
offline idempotence are not implemented by the pagination change.
