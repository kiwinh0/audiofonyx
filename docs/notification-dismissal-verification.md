# Notification dismissal verification

Source `e37d766` was built with its embedded web UI and run on loopback with
a disposable SQLite database and synthetic administrator. The browser opened
the Notifications page with two unread items and one previously read item.

- Deleting one unread notification removed it and reduced the badge from
  two to one.
- Cancelling the clear-read confirmation left both remaining items visible.
  Confirming it removed the read item and retained the unread item.
- Reloading kept the same retained item. At 320 × 680 px the controls wrapped
  and no visible clipping was observed.

The Go HTTP fixture additionally checked that dismissals persist across
handler recreation, are bounded by the submitted clear-read cursor, and do
not remove shared events for another administrator or affect underlying
pending requests. Scoped media tokens can dismiss only their own personal
notifications, not the administrative audience. Full Go tests and vet,
Svelte checks, lint, and 119 web tests passed on this candidate.

Migration 0033 adds account-specific dismissals and keeps original events and
read receipts. This fresh fixture did not exercise a signed version upgrade or
a real installation. The local browser fixture was stopped after verification.
