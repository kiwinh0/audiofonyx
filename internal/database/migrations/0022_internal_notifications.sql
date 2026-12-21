-- Persist notifications in the same commit as the transitions they describe.
-- A NULL recipient addresses accounts that currently have the administrator role.
-- Resource IDs are historical references, not foreign keys to the clearable queue.
CREATE TABLE internal_notifications (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    recipient_id TEXT REFERENCES users(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN (
        'request_pending','request_approved','request_rejected','request_available','request_failed','download_failed'
    )),
    title        TEXT NOT NULL,
    reference_id TEXT NOT NULL,
    track_id     TEXT,
    created_at   TEXT NOT NULL
) STRICT;
CREATE INDEX internal_notifications_recipient_idx ON internal_notifications (recipient_id,id DESC);
CREATE INDEX music_requests_wanted_idx ON music_requests(wanted_id) WHERE wanted_id IS NOT NULL;

CREATE TABLE internal_notification_reads (
    user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notification_id INTEGER NOT NULL REFERENCES internal_notifications(id) ON DELETE CASCADE,
    read_at         TEXT NOT NULL,
    PRIMARY KEY (user_id,notification_id)
) STRICT;

CREATE TRIGGER notify_music_request_pending AFTER INSERT ON music_requests
WHEN NEW.status='pending'
BEGIN
    INSERT INTO internal_notifications(kind,title,reference_id,created_at)
    VALUES('request_pending',NEW.title,NEW.id,NEW.created_at);
END;

CREATE TRIGGER notify_music_request_decision AFTER UPDATE OF status ON music_requests
WHEN OLD.status='pending' AND NEW.status IN ('approved','rejected')
BEGIN
    INSERT INTO internal_notifications(recipient_id,kind,title,reference_id,created_at)
    VALUES(NEW.requester_id,'request_'||NEW.status,NEW.title,NEW.id,NEW.reviewed_at);
END;

CREATE TRIGGER notify_music_request_available AFTER UPDATE OF state ON wanted_tracks
WHEN OLD.state <> 'ready' AND NEW.state='ready' AND NEW.track_id IS NOT NULL
BEGIN
    INSERT INTO internal_notifications(recipient_id,kind,title,reference_id,track_id,created_at)
    SELECT r.requester_id,'request_available',r.title,r.id,t.id,NEW.updated_at
    FROM music_requests r JOIN tracks t ON t.id=NEW.track_id AND t.missing_at IS NULL
    WHERE r.wanted_id=NEW.id AND r.status='approved';
END;

CREATE TRIGGER notify_download_failed AFTER UPDATE OF state ON wanted_tracks
WHEN OLD.state <> 'failed' AND NEW.state='failed' AND NEW.next_attempt_at IS NULL
BEGIN
    INSERT INTO internal_notifications(kind,title,reference_id,created_at)
    VALUES('download_failed',NEW.title,NEW.id,NEW.updated_at);
    INSERT INTO internal_notifications(recipient_id,kind,title,reference_id,created_at)
    SELECT requester_id,'request_failed',title,id,NEW.updated_at
    FROM music_requests WHERE wanted_id=NEW.id AND status='approved';
END;
