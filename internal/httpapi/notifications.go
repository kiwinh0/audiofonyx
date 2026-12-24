package httpapi

import (
	"database/sql"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

type internalNotification struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	ReferenceID string `json:"reference_id"`
	Href        string `json:"href,omitempty"`
	CreatedAt   string `json:"created_at"`
	Read        bool   `json:"read"`
	filePath    string
	albumID     string
}

type notificationsPage struct {
	Notifications   []internalNotification `json:"notifications"`
	CanClearRead    bool                   `json:"can_clear_read"`
	Unread          int                    `json:"unread"`
	PendingRequests *int                   `json:"pending_requests,omitempty"`
	NextCursor      int64                  `json:"next_cursor,omitempty"`
	// UpdateVersion is a newer version of the server, for administrators.
	UpdateVersion string `json:"update_version,omitempty"`
}

// Authorize administrator visibility from the account in the same SQLite snapshot,
// not from an audience or account identifier supplied by the caller.
const visibleNotifications = `(n.recipient_id=? OR
	(n.recipient_id IS NULL AND EXISTS (SELECT 1 FROM users WHERE id=? AND role='admin')))
	AND NOT EXISTS (SELECT 1 FROM internal_notification_dismissals
		WHERE notification_id=n.id AND user_id=?)`

// Scoped credentials get the personal feed, not the administrative audience.
func notificationAdminAudience(r *http.Request, user string) string {
	scope, _ := r.Context().Value(authScopeContextKey{}).(string)
	if scope == auth.TokenScopeMedia {
		return ""
	}
	return user
}

func (a *api) internalNotifications(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para ver tus notificaciones")
		return
	}
	adminAudience := notificationAdminAudience(r, user.ID)
	query := r.URL.Query()
	limit := parseLimit(query.Get("limit"), 20, 100)
	var before int64
	if raw := query.Get("before"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 1 {
			writeError(w, http.StatusBadRequest, "invalid_cursor", "el cursor no es válido")
			return
		}
		before = id
	}
	ctx := r.Context()
	// Before the snapshot, which must not stay open while the network answers.
	if a.updater != nil && user.Role == auth.RoleAdmin {
		a.updater.RefreshIfStale(updateMaxAge, updateWait)
	}
	tx, err := a.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		a.internalError(w, r, "open notification read snapshot", err)
		return
	}
	defer tx.Rollback()
	page := notificationsPage{Notifications: []internalNotification{}}
	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM internal_notifications n
		WHERE `+visibleNotifications+` AND NOT EXISTS (
			SELECT 1 FROM internal_notification_reads WHERE user_id=? AND notification_id=n.id
		)`, user.ID, adminAudience, user.ID, user.ID).Scan(&page.Unread); err != nil {
		a.internalError(w, r, "count unread notifications", err)
		return
	}
	if err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM internal_notifications n
		  JOIN internal_notification_reads rd ON rd.notification_id=n.id AND rd.user_id=?
		  WHERE `+visibleNotifications+`)`, user.ID, user.ID, adminAudience, user.ID).Scan(&page.CanClearRead); err != nil {
		a.internalError(w, r, "check clearable notifications", err)
		return
	}
	var admin bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id=? AND role='admin')`, adminAudience).Scan(&admin); err != nil {
		a.internalError(w, r, "read notification audience", err)
		return
	}
	if admin {
		var pending int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM music_requests WHERE status='pending'`).Scan(&pending); err != nil {
			a.internalError(w, r, "count pending music requests", err)
			return
		}
		page.PendingRequests = &pending
		if a.updater != nil {
			page.UpdateVersion = a.updater.Available()
		}
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT n.id,n.kind,n.title,n.reference_id,n.created_at,(rd.notification_id IS NOT NULL),
		       COALESCE(t.file_path,''),COALESCE(t.album_id,''),
		       EXISTS (SELECT 1 FROM wanted_tracks w WHERE n.kind='download_failed' AND w.id=n.reference_id AND w.state='failed')
		FROM internal_notifications n
		LEFT JOIN internal_notification_reads rd ON rd.notification_id=n.id AND rd.user_id=?
		LEFT JOIN tracks t ON t.id=n.track_id AND t.missing_at IS NULL
		WHERE `+visibleNotifications+` AND (?=0 OR n.id<?)
		ORDER BY n.id DESC LIMIT ?`, user.ID, user.ID, adminAudience, user.ID, before, before, limit+1)
	if err != nil {
		a.internalError(w, r, "list notifications", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var item internalNotification
		var failedJobPresent bool
		if err = rows.Scan(&item.ID, &item.Kind, &item.Title, &item.ReferenceID, &item.CreatedAt, &item.Read, &item.filePath, &item.albumID, &failedJobPresent); err != nil {
			a.internalError(w, r, "read notification", err)
			return
		}
		switch item.Kind {
		case "request_pending":
			item.Href = "/wishlist"
		case "request_approved", "request_rejected", "request_failed":
			item.Href = "/downloads"
		case "download_failed":
			if failedJobPresent {
				item.Href = "/downloads"
			}
		}
		page.Notifications = append(page.Notifications, item)
	}
	if err = rows.Err(); err != nil {
		a.internalError(w, r, "iterate notifications", err)
		return
	}
	if err = rows.Close(); err != nil {
		a.internalError(w, r, "close notifications cursor", err)
		return
	}
	if err = tx.Commit(); err != nil {
		a.internalError(w, r, "close notification read snapshot", err)
		return
	}
	if len(page.Notifications) > limit {
		page.Notifications = page.Notifications[:limit]
		page.NextCursor = page.Notifications[limit-1].ID
	}
	// MarkReady imported a track successfully, but a user can later remove the
	// media before the next scan. Keep the historical event and hide stale links.
	for i := range page.Notifications {
		item := &page.Notifications[i]
		if item.Kind != "request_available" || item.filePath == "" || item.albumID == "" {
			continue
		}
		if info, err := os.Lstat(item.filePath); err == nil && info.Mode().IsRegular() {
			item.Href = "/library/albums/" + url.PathEscape(item.albumID)
		}
	}
	writeJSON(w, http.StatusOK, page)
}

func (a *api) readInternalNotifications(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para gestionar tus notificaciones")
		return
	}
	var input struct {
		ID        *int64 `json:"id"`
		ThroughID *int64 `json:"through_id"`
	}
	if err := decodeJSON(w, r, &input); err != nil || (input.ID == nil) == (input.ThroughID == nil) ||
		(input.ID != nil && *input.ID < 1) || (input.ThroughID != nil && *input.ThroughID < 1) {
		writeError(w, http.StatusBadRequest, "invalid_input", "indica una notificación o el límite de lectura")
		return
	}
	bound := "n.id <= ?"
	var id int64
	if input.ID != nil {
		bound = "n.id = ?"
		id = *input.ID
	} else {
		id = *input.ThroughID
	}
	// Generic idempotent success avoids revealing inaccessible notification IDs.
	_, err := a.db.ExecContext(r.Context(), `
		INSERT INTO internal_notification_reads(user_id,notification_id,read_at)
		SELECT ?,n.id,strftime('%Y-%m-%dT%H:%M:%fZ','now')
		FROM internal_notifications n WHERE `+visibleNotifications+` AND `+bound+`
		ON CONFLICT(user_id,notification_id) DO NOTHING`, user.ID, user.ID, notificationAdminAudience(r, user.ID), user.ID, id)
	if err != nil {
		a.internalError(w, r, "mark notifications read", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *api) dismissInternalNotifications(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para gestionar tus notificaciones")
		return
	}
	var input struct {
		ID            *int64 `json:"id"`
		ThroughReadID *int64 `json:"through_read_id"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128)
	if err := decodeJSON(w, r, &input); err != nil || (input.ID == nil) == (input.ThroughReadID == nil) ||
		(input.ID != nil && *input.ID < 1) || (input.ThroughReadID != nil && *input.ThroughReadID < 1) {
		writeError(w, http.StatusBadRequest, "invalid_input", "indica una notificación o el límite de borrado")
		return
	}
	bound := "n.id = ?"
	var args = []any{user.ID, user.ID, notificationAdminAudience(r, user.ID), user.ID}
	if input.ID != nil {
		args = append(args, *input.ID)
	} else {
		bound = `n.id <= ? AND EXISTS (
			SELECT 1 FROM internal_notification_reads WHERE user_id=? AND notification_id=n.id)`
		args = append(args, *input.ThroughReadID, user.ID)
	}
	// The receipt and visibility are checked in the same statement as dismissal.
	// Missing or foreign IDs are indistinguishable from an idempotent retry.
	_, err := a.db.ExecContext(r.Context(), `
		INSERT INTO internal_notification_dismissals(user_id,notification_id)
		SELECT ?,n.id FROM internal_notifications n WHERE `+visibleNotifications+` AND `+bound+`
		ON CONFLICT(user_id,notification_id) DO NOTHING`, args...)
	if err != nil {
		a.internalError(w, r, "dismiss notifications", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
