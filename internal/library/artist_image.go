package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// noPictureRetry is how long an artist without a photo is not asked about again.
const noPictureRetry = 7 * 24 * time.Hour

const maxArtistImageBytes = 10 << 20

// ErrNoPicture is what an ArtistPictureSource returns when it has no photo of
// the artist and asking again soon would be useless.
var ErrNoPicture = errors.New("library: no artist picture")

// ArtistPictureSource finds a photo of an artist outside the library.
type ArtistPictureSource func(ctx context.Context, name string) ([]byte, string, error)

// ArtistImage returns the photo of an artist: an artist.jpg of their own folder,
// else the one found before, else what source finds. It never uses a record
// cover. ErrNotFound means there is no photo.
func (s *Store) ArtistImage(ctx context.Context, id string, source ArtistPictureSource) ([]byte, string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT name FROM artists WHERE id = ?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("find artist: %w", err)
	}
	data, contentType, err := s.folderArtistImage(ctx, id, name)
	if !errors.Is(err, ErrNotFound) {
		return data, contentType, err
	}
	key := "artist:" + strings.ToLower(name)
	if s.covers != nil {
		if data, contentType, ok := s.covers.get(key); ok {
			return data, contentType, nil
		}
		if s.covers.missedSince(key, time.Now().Add(-noPictureRetry)) {
			return nil, "", ErrNotFound
		}
	}
	if source == nil {
		return nil, "", ErrNotFound
	}
	data, contentType, err = source(ctx, name)
	if err != nil {
		if errors.Is(err, ErrNoPicture) && s.covers != nil {
			s.covers.miss(key)
		}
		// Being offline only means there is no photo to show for now.
		return nil, "", ErrNotFound
	}
	if s.covers != nil {
		s.covers.put(key, data, contentType)
	}
	return data, contentType, nil
}

// folderArtistImage looks for artist.jpg (or png, webp) in a folder named like
// the artist, holding one of their tracks directly or one level up. The name
// check keeps one file at the root of a library from standing for everybody.
func (s *Store) folderArtistImage(ctx context.Context, id, name string) ([]byte, string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT file_path FROM music_tracks WHERE artist_id = ? AND missing_at IS NULL LIMIT 50`, id)
	if err != nil {
		return nil, "", fmt.Errorf("list artist files: %w", err)
	}
	defer rows.Close()
	var dirs []string
	seen := map[string]bool{}
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, "", fmt.Errorf("list artist files: %w", err)
		}
		dir := filepath.Dir(path)
		for _, candidate := range []string{dir, filepath.Dir(dir)} {
			if !seen[candidate] && strings.EqualFold(filepath.Base(candidate), name) {
				seen[candidate] = true
				dirs = append(dirs, candidate)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("list artist files: %w", err)
	}
	for _, dir := range dirs {
		for _, file := range []string{"artist.jpg", "artist.jpeg", "artist.png", "artist.webp"} {
			if data, contentType, ok := readImageFile(filepath.Join(dir, file)); ok {
				return data, contentType, nil
			}
		}
	}
	return nil, "", ErrNotFound
}

// readImageFile reads a regular image file of a sensible size; links are not followed.
func readImageFile(path string) ([]byte, string, bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxArtistImageBytes {
		return nil, "", false
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "", false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxArtistImageBytes))
	if err != nil {
		return nil, "", false
	}
	contentType := http.DetectContentType(data)
	return data, contentType, strings.HasPrefix(contentType, "image/")
}

func (c *coverCache) miss(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(c.dir, 0o750); err != nil {
		return
	}
	// Failing to remember only means asking again.
	_ = os.WriteFile(c.path(key)+".none", nil, 0o640)
	now := time.Now()
	_ = os.Chtimes(c.path(key)+".none", now, now)
}

func (c *coverCache) missedSince(key string, limit time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	info, err := os.Stat(c.path(key) + ".none")
	return err == nil && info.ModTime().After(limit)
}
