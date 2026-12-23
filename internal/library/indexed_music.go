package library

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sort"
)

type IndexedMusicFolder struct {
	Name      string `json:"name"`
	Tracks    int64  `json:"tracks"`
	SizeBytes int64  `json:"sizeBytes"`
}

type IndexedPodcastSummary struct {
	Shows      int64 `json:"shows"`
	Episodes   int64 `json:"episodes"`
	Downloaded int64 `json:"downloaded"`
	SizeBytes  int64 `json:"sizeBytes"`
}

type IndexedMusicSummary struct {
	Podcasts         IndexedPodcastSummary `json:"podcasts"`
	Tracks           int64                 `json:"tracks"`
	Albums           int                   `json:"albums"`
	Artists          int                   `json:"artists"`
	SizeBytes        int64                 `json:"sizeBytes"`
	Folders          []IndexedMusicFolder  `json:"folders"`
	UnassignedTracks int64                 `json:"unassignedTracks"`
	UnassignedBytes  int64                 `json:"unassignedBytes"`
}

type indexedRoot struct {
	path       string
	musicIndex int // -1 marks a podcast root.
}

// IndexedMusic queries metadata only. Assignment is lexical and never reads the files.
func (s *Store) IndexedMusic(ctx context.Context, dirs []Directory) (IndexedMusicSummary, error) {
	summary := IndexedMusicSummary{Folders: []IndexedMusicFolder{}}
	rootPaths := map[string]DirectoryKind{}
	for _, d := range dirs {
		if d.Path == "" || !d.Kind.Valid() {
			continue
		}
		path, err := filepath.Abs(d.Path)
		if err != nil {
			return IndexedMusicSummary{}, fmt.Errorf("resolve indexed root: %w", err)
		}
		if _, ok := rootPaths[path]; !ok {
			rootPaths[path] = d.Kind
		}
	}
	paths := make([]string, 0, len(rootPaths))
	for p := range rootPaths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	roots := make([]indexedRoot, 0, len(paths))
	// Reserve normal folder labels before generating suffixes.
	reserved := map[string]bool{}
	baseLabel := func(path string) string {
		b := filepath.Base(path)
		if b == string(filepath.Separator) || b == "." {
			return "Raíz"
		}
		return b
	}
	for _, p := range paths {
		if rootPaths[p] == DirectoryMusic {
			reserved[baseLabel(p)] = true
		}
	}
	uses := map[string]int{}
	used := map[string]bool{}
	for _, p := range paths {
		idx := -1
		if rootPaths[p] == DirectoryMusic {
			base := baseLabel(p)
			name := base
			uses[base]++
			if uses[base] > 1 {
				for n := uses[base]; ; n++ {
					name = fmt.Sprintf("%s (%d)", base, n)
					if !reserved[name] && !used[name] {
						uses[base] = n
						break
					}
				}
			}
			used[name] = true
			idx = len(summary.Folders)
			summary.Folders = append(summary.Folders, IndexedMusicFolder{Name: name})
		}
		roots = append(roots, indexedRoot{path: p, musicIndex: idx})
	}
	sort.SliceStable(roots, func(i, j int) bool { return len(roots[i].path) > len(roots[j].path) })

	// Track sources use the track_id prefix of their primary key, so episodes
	// remain excluded even if their configured folder is later removed.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return IndexedMusicSummary{}, fmt.Errorf("open library summary snapshot: %w", err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `
  SELECT t.file_path,t.file_size,t.album_id,t.artist_id,al.artist_id
  FROM music_tracks t JOIN albums al ON al.id=t.album_id WHERE t.missing_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM track_sources s WHERE s.track_id=t.id AND s.provider='podcast')
  AND t.id NOT IN (SELECT track_id FROM podcast_episodes WHERE track_id IS NOT NULL)`)
	if err != nil {
		return IndexedMusicSummary{}, fmt.Errorf("read indexed music: %w", err)
	}
	defer rows.Close()
	albums := map[string]struct{}{}
	artists := map[string]struct{}{}
	for rows.Next() {
		var path, album, artist, albumArtist string
		var size int64
		if err := rows.Scan(&path, &size, &album, &artist, &albumArtist); err != nil {
			return IndexedMusicSummary{}, fmt.Errorf("scan indexed music: %w", err)
		}
		if size < 0 {
			size = 0
		}
		index := -1
		if filepath.IsAbs(path) {
			for i, root := range roots {
				rel, err := filepath.Rel(root.path, path)
				if err == nil && rel != "." && filepath.IsLocal(rel) {
					index = i
					break
				}
			}
		}
		if index >= 0 && roots[index].musicIndex < 0 {
			continue
		}
		summary.Tracks++
		summary.SizeBytes += size
		albums[album] = struct{}{}
		artists[artist] = struct{}{}
		artists[albumArtist] = struct{}{}
		if index < 0 {
			summary.UnassignedTracks++
			summary.UnassignedBytes += size
		} else {
			item := &summary.Folders[roots[index].musicIndex]
			item.Tracks++
			item.SizeBytes += size
		}
	}
	if err := rows.Err(); err != nil {
		return IndexedMusicSummary{}, fmt.Errorf("iterate indexed music: %w", err)
	}
	summary.Albums = len(albums)
	summary.Artists = len(artists)
	if err := rows.Close(); err != nil {
		return IndexedMusicSummary{}, fmt.Errorf("close music rows: %w", err)
	}
	const podcastQuery = `
 WITH downloaded AS (
  SELECT count(*) AS episode_count, max(t.file_size,0) AS size_bytes
  FROM podcast_episodes e JOIN tracks t ON t.id=e.track_id
  WHERE e.state='ready' AND t.missing_at IS NULL
  GROUP BY t.id
 )
 SELECT (SELECT count(*) FROM podcasts),
        (SELECT count(*) FROM podcast_episodes),
        coalesce(sum(episode_count),0),
        coalesce(sum(size_bytes),0)
 FROM downloaded
 `
	if err := tx.QueryRowContext(ctx, podcastQuery).Scan(&summary.Podcasts.Shows, &summary.Podcasts.Episodes, &summary.Podcasts.Downloaded, &summary.Podcasts.SizeBytes); err != nil {
		return IndexedMusicSummary{}, fmt.Errorf("read indexed podcast summary: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return IndexedMusicSummary{}, fmt.Errorf("close library summary snapshot: %w", err)
	}
	return summary, nil
}
