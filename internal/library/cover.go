package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/dhowden/tag"
)

// TrackCover returns the embedded artwork of a track. ErrNotFound means the
// track has no artwork (or does not exist).
func (s *Store) TrackCover(ctx context.Context, id string) ([]byte, string, error) {
	var path, contentHash string
	err := s.db.QueryRowContext(ctx,
		`SELECT file_path, content_hash FROM tracks WHERE id = ? AND missing_at IS NULL AND has_cover = 1`, id,
	).Scan(&path, &contentHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("find track cover: %w", err)
	}
	return s.cachedCover("track:"+id+":"+contentHash, path)
}

// AlbumCover returns the embedded artwork of the first track of an album that
// has one. The artwork is read on demand; no persistent cache exists yet.
func (s *Store) AlbumCover(ctx context.Context, id string) ([]byte, string, error) {
	var path, contentHash, trackID string
	err := s.db.QueryRowContext(ctx, `
		SELECT t.file_path, t.content_hash, t.id
		FROM music_tracks t
		WHERE t.album_id = ? AND t.missing_at IS NULL AND t.has_cover = 1
		ORDER BY t.disc_number, t.track_number, t.title COLLATE NOCASE
		LIMIT 1`, id).Scan(&path, &contentHash, &trackID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("find album cover: %w", err)
	}
	return s.cachedCover("album:"+id+":"+trackID+":"+contentHash, path)
}

func (s *Store) cachedCover(key, path string) ([]byte, string, error) {
	if s.covers != nil {
		if data, contentType, ok := s.covers.get(key); ok {
			return data, contentType, nil
		}
	}
	data, contentType, err := readEmbeddedCover(path)
	if err != nil {
		return nil, "", err
	}
	if s.covers != nil {
		s.covers.put(key, data, contentType)
	}
	return data, contentType, nil
}

// EmbeddedCover returns the image stored inside an audio file.
func EmbeddedCover(path string) ([]byte, string, error) {
	return readEmbeddedCover(path)
}

func readEmbeddedCover(path string) ([]byte, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("open audio file: %w", err)
	}
	defer file.Close()

	metadata, err := tag.ReadFrom(file)
	if err != nil {
		return nil, "", fmt.Errorf("read tags: %w", err)
	}
	picture := metadata.Picture()
	if picture == nil || len(picture.Data) == 0 {
		return nil, "", ErrNotFound
	}
	contentType := picture.MIMEType
	if contentType == "" {
		contentType = http.DetectContentType(picture.Data)
	}
	return picture.Data, contentType, nil
}
