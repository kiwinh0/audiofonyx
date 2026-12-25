package acquisition

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/kiwinho/audiofonyx/internal/library"
)

const variousArtists = "Various Artists"

// recordSong is a song of a title that more than one album has.
type recordSong struct {
	path, albumID, titleKey, artist string
	// asked is whose record the catalogue said it was, when it was downloaded.
	asked string
}

func (s *Store) repeatedTitles(ctx context.Context) ([]recordSong, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.file_path, al.id, al.title_key, ar.name, COALESCE(MAX(w.album_artist), '')
		FROM music_tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = al.artist_id
		LEFT JOIN wanted_tracks w ON w.track_id = t.id
		WHERE t.missing_at IS NULL AND t.has_cover = 1 AND t.metadata_locked = 0 AND al.title <> ?
			AND al.title_key IN (SELECT title_key FROM albums GROUP BY title_key HAVING COUNT(*) > 1)
		GROUP BY t.id
		ORDER BY t.file_path`, library.UnknownAlbum)
	if err != nil {
		return nil, fmt.Errorf("list repeated albums: %w", err)
	}
	defer rows.Close()
	var out []recordSong
	for rows.Next() {
		var song recordSong
		if err := rows.Scan(&song.path, &song.albumID, &song.titleKey, &song.artist, &song.asked); err != nil {
			return nil, fmt.Errorf("list repeated albums: %w", err)
		}
		out = append(out, song)
	}
	return out, rows.Err()
}

// joinRecords puts back in one album the records that were filed under the
// artist of each song. Two albums are the same record when they share the title
// and the very same sleeve; the title alone is not enough.
func (m *Manager) joinRecords(ctx context.Context) {
	songs, err := m.store.repeatedTitles(ctx)
	if err != nil {
		m.logger.Warn("join repeated albums", "error", err)
		return
	}
	type record struct {
		title  string
		sleeve [sha256.Size]byte
	}
	records := map[record][]recordSong{}
	for _, song := range songs {
		if ctx.Err() != nil {
			return
		}
		picture, _, err := library.EmbeddedCover(song.path)
		if err != nil || len(picture) == 0 {
			continue
		}
		key := record{song.titleKey, sha256.Sum256(picture)}
		records[key] = append(records[key], song)
	}
	for _, group := range records {
		albums := map[string]bool{}
		for _, song := range group {
			albums[song.albumID] = true
		}
		if len(albums) < 2 {
			continue
		}
		owner := recordArtist(group)
		for _, song := range group {
			if ctx.Err() != nil {
				return
			}
			if song.artist == owner || rewriteFormat(song.path) == "" {
				continue
			}
			err := m.rewriteTags(ctx, song.path, TagMetadata{AlbumArtist: owner})
			if err != nil {
				m.logger.Warn("join repeated album", "path", song.path, "error", err)
			}
			m.repairMu.Lock()
			if err != nil {
				m.repair.Failed++
			} else {
				m.repair.Joined++
			}
			m.repairMu.Unlock()
		}
	}
}

// recordArtist decides whose record it is: what the catalogue said, else the
// artist with most songs. When nobody has two, three or more artists make a
// compilation, and of two the shorter name is the one without guests.
func recordArtist(songs []recordSong) string {
	asked, artists := map[string]int{}, map[string]int{}
	for _, song := range songs {
		if song.asked != "" {
			asked[song.asked]++
		}
		artists[song.artist]++
	}
	if len(asked) > 0 {
		artists = asked
	}
	best := ""
	for name, count := range artists {
		if best == "" || count > artists[best] || count == artists[best] &&
			(len(name) < len(best) || len(name) == len(best) && name < best) {
			best = name
		}
	}
	if len(asked) == 0 && len(artists) > 2 && artists[best] == 1 {
		return variousArtists
	}
	return best
}
