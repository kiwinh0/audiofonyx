package acquisition

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func (m *Manager) planImport(ctx context.Context, job Wanted, chosen Candidate, taggedPath string) (importCheckpoint, error) {
	dirs, err := m.directories.Get(ctx)
	if err != nil {
		return importCheckpoint{}, fmt.Errorf("leer carpetas de biblioteca: %w", err)
	}
	roots := library.PathsForKind(dirs, library.DirectoryMusic)
	if len(roots) == 0 {
		return importCheckpoint{}, permanent(errors.New("no hay carpetas de música configuradas"))
	}
	artist := firstNonEmpty(job.Artist, chosen.Artist, library.UnknownArtist)
	album := firstNonEmpty(job.Album, chosen.Album, library.UnknownAlbum)
	title := firstNonEmpty(job.Title, chosen.Title, "Sin título")
	dir := filepath.Join(roots[0], sanitizeSegment(firstNonEmpty(job.AlbumArtist, artist), maxFolderName), sanitizeSegment(album, maxFolderName))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return importCheckpoint{}, fmt.Errorf("crear carpeta de destino: %w", err)
	}
	destination, err := uniqueDestination(dir, sanitizeSegment(title, maxFileName), strings.ToLower(filepath.Ext(taggedPath)))
	if err != nil {
		return importCheckpoint{}, err
	}
	digest, err := importDigest(ctx, taggedPath, true)
	if err != nil {
		return importCheckpoint{}, fmt.Errorf("verificar archivo preparado: %w", err)
	}
	return importCheckpoint{destination: destination, stagedName: filepath.Base(taggedPath), digest: digest,
		provider: chosen.Provider, providerID: chosen.ProviderID, sourceURL: chosen.URL}, nil
}

func (m *Manager) resumeImport(ctx context.Context, job Wanted, cp importCheckpoint) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	dir := filepath.Dir(cp.destination)
	dirs, err := m.directories.Get(ctx)
	if err != nil {
		return "", err
	}
	allowed := false
	for _, root := range library.PathsForKind(dirs, library.DirectoryMusic) {
		rel, err := filepath.Rel(root, cp.destination)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", permanent(errors.New("la carpeta de importación ya no está configurada"))
	}
	signature, err := importDigest(ctx, cp.destination, false)
	if errors.Is(err, os.ErrNotExist) {
		if !filepath.IsLocal(cp.stagedName) || filepath.Base(cp.stagedName) != cp.stagedName {
			return "", permanent(errors.New("el archivo preparado no es válido"))
		}
		staged := filepath.Join(m.dataDir, "staging", job.ID, cp.stagedName)
		signature, err = importDigest(ctx, staged, false)
		if errors.Is(err, os.ErrNotExist) {
			return "", permanent(errors.New("falta el archivo de importación preparado"))
		}
		if err != nil {
			return "", fmt.Errorf("verificar importación preparada: %w", err)
		}
		if signature != cp.digest {
			return "", permanent(errors.New("el archivo de importación preparado ha cambiado"))
		}
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return "", err
		}
		if err := publishImport(ctx, staged, cp.destination, job.ID); err != nil && !errors.Is(err, os.ErrExist) {
			return "", fmt.Errorf("copiar a la biblioteca: %w", err)
		}
		signature, err = importDigest(ctx, cp.destination, false)
	}
	if err != nil {
		return "", fmt.Errorf("verificar el archivo en la biblioteca: %w", err)
	}
	if signature != cp.digest {
		return "", permanent(errors.New("ya existe otro archivo en el destino de importación"))
	}
	// A crash can leave a completed temporary copy, but it never becomes a second track.
	_ = os.Remove(importPart(cp.destination, job.ID))
	scanner := m.scanner
	if tools := toolsForAttempt(ctx); tools != nil {
		if err := tools.checked(tools.FFProbe); err != nil {
			return "", err
		}
		scanner = scanner.WithProber(FFmpeg{FFProbePath: tools.FFProbe})
	}
	trackID, err := scanner.IndexFile(ctx, cp.destination)
	if err != nil {
		return "", fmt.Errorf("indexar: %w", err)
	}
	if err := m.tracks.AddTrackSource(ctx, trackID, cp.provider, cp.providerID, cp.sourceURL); err != nil {
		return "", fmt.Errorf("guardar fuente de la pista: %w", err)
	}
	if job.MusicBrainzRecordingID != "" {
		if err := m.tracks.AddTrackSource(ctx, trackID, "musicbrainz", job.MusicBrainzRecordingID, ""); err != nil {
			return "", fmt.Errorf("guardar identidad de MusicBrainz: %w", err)
		}
	}
	return trackID, nil
}

type importReader struct {
	ctx context.Context
	in  io.Reader
}

func (r importReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.in.Read(data)
}

func importDigest(ctx context.Context, path string, sync bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("no es un archivo regular")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	if sync {
		if err := file.Sync(); err != nil {
			return "", err
		}
	}
	h := sha256.New()
	if _, err := io.Copy(h, importReader{ctx, file}); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func importPart(destination, id string) string {
	return filepath.Join(filepath.Dir(destination), ".audiofonyx-"+id+".part")
}

func publishImport(ctx context.Context, source, destination, id string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	part := importPart(destination, id)
	if err := os.Remove(part); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	out, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer os.Remove(part)
	_, err = io.Copy(out, importReader{ctx, in})
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		err = out.Sync()
	}
	err = errors.Join(err, out.Close())
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return publishNoReplace(part, destination)
}
