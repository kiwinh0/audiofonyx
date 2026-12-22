-- Dismissals hide an event for one account without modifying the shared event.
CREATE TABLE internal_notification_dismissals (
    user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notification_id INTEGER NOT NULL REFERENCES internal_notifications(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, notification_id)
) STRICT;

CREATE INDEX internal_notification_dismissals_notification_idx
    ON internal_notification_dismissals(notification_id);
