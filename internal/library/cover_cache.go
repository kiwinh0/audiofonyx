package library

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type coverCache struct {
	mu  sync.Mutex
	dir string
}

func newCoverCache(dir string) *coverCache {
	return &coverCache{dir: dir}
}

// EnableCoverCache turns on the on-disk cover cache. Without it covers keep
// being read from the audio file on every request (useful for tests and
// embedded/read-only, non-persistent use).
func (s *Store) EnableCoverCache(dir string) {
	if dir == "" {
		return
	}
	s.covers = newCoverCache(dir)
}

func (c *coverCache) path(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(c.dir, hex.EncodeToString(sum[:])+".cover")
}

func (c *coverCache) get(key string) ([]byte, string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	payload, err := os.ReadFile(c.path(key))
	if err != nil {
		return nil, "", false
	}
	contentType, data, ok := bytes.Cut(payload, []byte("\n"))
	if !ok || len(contentType) == 0 {
		return nil, "", false
	}
	return data, string(contentType), true
}

func (c *coverCache) put(key string, data []byte, contentType string) {
	if len(data) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(c.dir, 0o750); err != nil {
		return
	}
	file, err := os.CreateTemp(c.dir, ".cover-*")
	if err != nil {
		return
	}
	tempPath := file.Name()
	ok := false
	defer func() {
		_ = file.Close()
		if !ok {
			_ = os.Remove(tempPath)
		}
	}()
	if _, err := file.Write(append([]byte(contentType+"\n"), data...)); err != nil {
		return
	}
	if err := file.Chmod(0o640); err != nil {
		return
	}
	if err := file.Close(); err != nil {
		return
	}
	if err := os.Rename(tempPath, c.path(key)); err != nil {
		return
	}
	ok = true
}

func (c *coverCache) String() string {
	return fmt.Sprintf("coverCache(%s)", c.dir)
}
