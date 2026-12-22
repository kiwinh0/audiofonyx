# Listening history API

`GET /api/v1/library/history` is account-scoped and returns `history`, newest
first. The default is 50 entries. Clients may send a nonnegative `offset` and
a `limit` up to 500. Requests containing either pagination parameter receive
`paginated: true`. The order is descending event time, then descending event ID.
Offset pages are not a snapshot: a new listen can move older entries down, so
clients may deduplicate by event ID and refresh the first page.

## Recording qualified listens

A server that accepts qualified events advertises `"qualified_events": true` in
its authenticated history response. After detecting that capability, first-party
clients send `POST /api/v1/library/history`:

```json
{
  "account_id": "authenticated-server-user-id",
  "instance_id": "23ae7a02-6931-4de6-a027-cbe30c29f227",
  "track_id": "tr_example",
  "event_id": "bd8cee2a-9fa5-41e9-8aa8-6935e4d7b3a5",
  "played_ms": 30000,
  "occurred_at": "2026-07-14T12:00:00Z"
}
```

Generate a fresh UUID v4 for each real listening occurrence, not for each
retry. Count wall-clock milliseconds of actual playback, not buffer time,
seeks, media position or a request to start playback. Submit after 30 seconds,
or half the track's known duration (rounded up to a millisecond), whichever is
shorter. Use 30 seconds if duration is unknown. The server validates the
threshold against the indexed duration; it does not independently measure the
client's playback. Record the timestamp when the threshold is met.

Persist offline events under their original signed-in instance and account. A
retry must send the original payload, not a new UUID, timestamp, or counter.
The server requires the account ID to match the authenticated user. When
available, send the server's authenticated instance ID too. The optional
field rejects replay against a different installation with 403
`listen_instance_mismatch`. A new
event returns 201 and a known identical event returns 200, both with
`{"recorded":true}`. Changing the content of a previously accepted event ID
returns 409 `listen_event_conflict`. Below-threshold reports return 422
`listen_threshold_not_met`. New events older than 90 days or more than 5
minutes in the future are rejected with 400 `invalid_listen_event`; successful
retries remain idempotent after this window. A mismatched account returns 403
`listen_account_mismatch`. Replaying an accepted event does not recreate
history entries a user cleared. Replay receipts retain the account ID, event ID
and a digest of the normalized payload, not separate track, timestamp or timing
fields. Receipts persist for the lifetime of the account to acknowledge exact
retries and reject conflicting ones. An offline event never received before
clearing history can still arrive later.

Legacy `POST /api/v1/library/tracks/{id}/played` remains available for older
clients and records a playback start without an idempotency key. Do not replay
qualified offline events through that endpoint. Existing history is not
rewritten or deduplicated.

OpenSubsonic `submission=false` is only a now-playing notification and does
not append history. Explicit submissions (or omission of the parameter, as
specified by the protocol) made with an account device credential share the
native account's history. The legacy shared OpenSubsonic credential remains
isolated. The protocol does not provide a qualified event ID or elapsed
playback timer, so those submissions retain their original semantics.

## Server identity and endpoint aliases

Authenticated `GET /api/v1/auth/status` includes `instance_id` as a
lowercase UUID. An anonymous request, a setup-required response, or an older
server does not provide it. It identifies the SQLite state lineage: it survives
restarts and backup restoration, and deliberate clones of one database share
its ID. A new database receives a different ID.

Clients may compare the authenticated instance and user IDs to help a person
review two addresses for the same installation. Do not automatically merge
accounts or data and do not send stored credentials to a different origin.

## Explicit cross-device resume

Authenticated `GET /api/v1/playback/devices` returns `copy_supported: true`
and up to 32 account-owned, resumable device summaries, newest first. A summary
includes `device_id`, `current_id`, `now_playing_id`, `position_ms`, `revision`,
`updated_at`, `track_count`, `current_title` and `current_artist`. Only
snapshots with an indexed, present current track are listed. The complete
queue is not part of this listing.

After the user selects a source and confirms replacing the destination, submit
`POST /api/v1/playback/devices/copy` with `account_id`, `source_device_id`,
`source_revision`, `destination_device_id` and `destination_revision`. Use a
destination revision of zero for a new snapshot. The server checks both
revisions in one transaction; a stale selection returns 409
`playback_conflict` without copying anything. A queue containing any track no longer indexed as
present also returns that conflict. The source is not modified or
stopped. A successful response contains the destination's complete playback
state; its now-playing indicator is cleared. Clients restore that snapshot
paused, without resuming automatically.

Queue snapshots also expose `current_index`: a nullable zero-based position
in `track_ids`. An explicit index in a queue write must identify the same
entry as `current_id`. When older clients omit the field, only a unique
occurrence can be inferred. A handoff with an ambiguous source is rejected
instead of choosing the first occurrence. Clients can optionally provide
`instance_id` on a copy to reject an unexpected installation before writing.
