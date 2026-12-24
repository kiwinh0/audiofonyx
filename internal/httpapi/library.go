package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/catalog"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/transcode"
)

type librarySettings struct {
	Directories []library.Directory `json:"directories"`
}

func (a *api) libraryStats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.library.Stats(r.Context())
	if err != nil {
		a.internalError(w, r, "library stats", err)
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (a *api) libraryArtists(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit := -1 // Preserve the unsliced response for older clients.
	if query.Has("limit") || query.Has("offset") {
		limit = parseLimit(query.Get("limit"), 100, 500)
	}
	artists, err := a.library.ArtistsPage(r.Context(), limit, parseOffset(query.Get("offset")))
	if err != nil {
		a.internalError(w, r, "library artists", err)
		return
	}
	response := map[string]any{"artists": artists}
	if limit >= 0 {
		response["paginated"] = true
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *api) libraryAlbums(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	albums, err := a.library.AlbumsFiltered(
		r.Context(),
		library.AlbumFilter{
			ArtistID: query.Get("artist_id"),
			Genre:    query.Get("genre"),
			Year:     query.Get("year"),
			Sort:     query.Get("sort"),
			Limit:    parseLimit(query.Get("limit"), 100, 500),
			Offset:   parseOffset(query.Get("offset")),
		},
	)
	if err != nil {
		a.internalError(w, r, "library albums", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"albums": albums})
}

func (a *api) libraryTracks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	tracks, err := a.library.TracksFiltered(r.Context(), library.TrackFilter{
		ArtistID: query.Get("artist_id"),
		AlbumID:  query.Get("album_id"),
		Genre:    query.Get("genre"),
		Year:     query.Get("year"),
		Sort:     query.Get("sort"),
		Limit:    parseLimit(query.Get("limit"), 200, 1000),
		Offset:   parseOffset(query.Get("offset")),
	})
	if err != nil {
		a.internalError(w, r, "library tracks", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
}

func (a *api) libraryFacets(w http.ResponseWriter, r *http.Request) {
	facets, err := a.library.Facets(r.Context())
	if err != nil {
		a.internalError(w, r, "library facets", err)
		return
	}
	writeJSON(w, http.StatusOK, facets)
}

func (a *api) libraryAlbum(w http.ResponseWriter, r *http.Request) {
	album, err := a.library.Album(r.Context(), r.PathValue("id"))
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "album not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "library album", err)
		return
	}
	writeJSON(w, http.StatusOK, album)
}

func (a *api) librarySearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	results, err := a.library.SearchFiltered(
		r.Context(),
		query.Get("q"),
		parseLimit(query.Get("limit"), 20, 100),
		library.SearchFilter{CollectionOwner: nativeCollectionOwner(r), Genre: query.Get("genre"), Year: query.Get("year"), Offset: parseOffset(query.Get("offset"))},
	)
	if err != nil {
		a.internalError(w, r, "library search", err)
		return
	}
	if query.Has("offset") || query.Has("limit") {
		writeJSON(w, http.StatusOK, struct {
			library.SearchResults
			Paginated bool `json:"paginated"`
		}{results, true})
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (a *api) libraryCatalog(w http.ResponseWriter, r *http.Request) {
	results, err := a.library.LibraryCatalog(r.Context())
	if err != nil {
		a.internalError(w, r, "library catalog", err)
		return
	}
	writeJSON(w, http.StatusOK, results)
}

// Direct media references remain valid for music and podcast tracks alike.
func (a *api) libraryTrack(w http.ResponseWriter, r *http.Request) {
	if _, ok := currentUser(r); !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "sign in to continue")
		return
	}
	track, err := a.library.Track(r.Context(), r.PathValue("id"))
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "track not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "get track", err)
		return
	}
	writeJSON(w, http.StatusOK, track)
}

func (a *api) libraryStreamCapabilities(w http.ResponseWriter, r *http.Request) {
	if _, ok := currentUser(r); !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "sign in to continue")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, http.StatusOK, a.mp3.Capabilities())
}

func (a *api) libraryTrackStream(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	bitrate, err := transcode.Request(query.Get("format"), query.Get("max_bitrate"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_stream_profile", "unsupported streaming format or bitrate")
		return
	}

	seekable := query.Get("seekable") == "1"
	if query.Has("seekable") && (!seekable || len(query["seekable"]) != 1 || bitrate == 0 || query.Has("start_ms")) {
		writeError(w, http.StatusBadRequest, "invalid_stream_profile", "seekable=1 requires MP3 without start_ms")
		return
	}
	startMS, err := transcode.StartOffset(query["start_ms"], 1)
	if err != nil || query.Has("start_ms") && bitrate == 0 {
		writeError(w, http.StatusBadRequest, "invalid_stream_position", "start_ms requires a converted stream and a nonnegative integer")
		return
	}
	path, title, durationMS, err := a.library.TrackStreamFile(r.Context(), r.PathValue("id"))
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "track not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "library track file", err)
		return
	}

	if startMS > 0 && (durationMS <= 0 || startMS >= durationMS) {
		writeError(w, http.StatusUnprocessableEntity, "stream_position_out_of_bounds", "position is outside the indexed track duration")
		return
	}

	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusNotFound, "not_found", "track file is not available")
		return
	}
	if err != nil {
		a.internalError(w, r, "open track file", err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		a.internalError(w, r, "stat track file", err)
		return
	}

	if bitrate > 0 {
		var err error
		if seekable {
			err = a.mp3.ServeSeekable(w, r, file, bitrate, durationMS)
		} else {
			err = a.mp3.ServeFrom(w, r, file, bitrate, startMS)
		}
		switch err {
		case transcode.ErrSeekableLimit:
			writeError(w, http.StatusUnprocessableEntity, "seekable_track_limit", "track is too large for seekable conversion; use original streaming")
		case nil:
		case transcode.ErrBusy:
			w.Header().Set("Retry-After", "5")
			writeError(w, http.StatusServiceUnavailable, "transcoding_busy", "all transcoding slots are busy")
		case transcode.ErrUnavailable:
			writeError(w, http.StatusServiceUnavailable, "transcoding_unavailable", "MP3 transcoding is unavailable")
		default:
			writeError(w, http.StatusUnprocessableEntity, "transcoding_failed", "the audio file could not be transcoded")
		}
		return
	}

	w.Header().Set("Content-Type", audioContentType(path))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	if disposition := mime.FormatMediaType("inline", map[string]string{"filename": title}); disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), file)
}

func (a *api) libraryTrackCover(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	data, contentType, err := a.library.TrackCover(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		if track, trackErr := a.library.Track(r.Context(), id); trackErr == nil && track.AlbumID != "" {
			a.serveAlbumCover(w, r, track.AlbumID)
			return
		}
	}
	a.serveCover(w, r, data, contentType, err)
}

type lyricsResponse struct {
	Plain  string `json:"plain_lyrics"`
	Synced string `json:"synced_lyrics"`
	Source string `json:"source"`
	Custom bool   `json:"custom,omitempty"`
}

func (a *api) libraryTrackLyrics(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	track, err := a.library.Track(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "track not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "look up track for lyrics", err)
		return
	}
	override, hasOverride, err := a.library.LyricsOverride(r.Context(), id)
	if err != nil {
		a.internalError(w, r, "read lyrics override", err)
		return
	}
	if hasOverride {
		writeJSON(w, http.StatusOK, lyricsResponse{
			Plain: override.Plain, Synced: override.Synced, Source: override.Source, Custom: true,
		})
		return
	}
	if a.lyrics == nil {
		writeError(w, http.StatusServiceUnavailable, "lyrics_unavailable", "Las letras no están disponibles.")
		return
	}
	result, err := a.lyrics.Fetch(r.Context(), track.Title, track.Artist, track.Album, track.DurationMs)
	if err != nil {
		writeError(w, http.StatusBadGateway, "lyrics_unavailable", "No se pudieron obtener las letras.")
		return
	}
	writeJSON(w, http.StatusOK, lyricsResponse{Plain: result.Plain, Synced: result.Synced, Source: result.Source})
}

func (a *api) libraryTrackLyricsSearch(w http.ResponseWriter, r *http.Request) {
	if a.lyrics == nil {
		writeError(w, http.StatusServiceUnavailable, "lyrics_unavailable", "Las letras no están disponibles.")
		return
	}
	track, err := a.library.Track(r.Context(), r.PathValue("id"))
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "track not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "look up track for lyrics search", err)
		return
	}
	candidates, err := a.lyrics.Search(r.Context(), track.Title, track.Artist)
	if err == nil && len(candidates) == 0 {
		if base := stripTitleParens(track.Title); base != track.Title {
			candidates, err = a.lyrics.Search(r.Context(), base, track.Artist)
		}
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "lyrics_unavailable", "No se pudieron buscar letras.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"candidates": candidates})
}

func stripTitleParens(title string) string {
	if index := strings.Index(title, " ("); index > 0 {
		return strings.TrimSpace(title[:index])
	}
	return title
}

type lyricsSaveRequest struct {
	PlainLyrics  string `json:"plain_lyrics"`
	SyncedLyrics string `json:"synced_lyrics"`
	Source       string `json:"source"`
}

func (a *api) libraryTrackLyricsSave(w http.ResponseWriter, r *http.Request) {
	var request lyricsSaveRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if strings.TrimSpace(request.PlainLyrics) == "" && strings.TrimSpace(request.SyncedLyrics) == "" {
		writeError(w, http.StatusBadRequest, "invalid_input", "La letra no puede estar vacía.")
		return
	}
	err := a.library.SaveLyricsOverride(r.Context(), r.PathValue("id"), library.StoredLyrics{
		Plain: request.PlainLyrics, Synced: request.SyncedLyrics, Source: request.Source,
	})
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "track not found")
		return
	}
	if errors.Is(err, library.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_input", "La letra no puede estar vacía.")
		return
	}
	if err != nil {
		a.internalError(w, r, "save lyrics override", err)
		return
	}
	override, _, err := a.library.LyricsOverride(r.Context(), r.PathValue("id"))
	if err != nil {
		a.internalError(w, r, "read saved lyrics", err)
		return
	}
	writeJSON(w, http.StatusOK, lyricsResponse{
		Plain: override.Plain, Synced: override.Synced, Source: override.Source, Custom: true,
	})
}

func (a *api) libraryTrackLyricsDelete(w http.ResponseWriter, r *http.Request) {
	if err := a.library.DeleteLyricsOverride(r.Context(), r.PathValue("id")); err != nil {
		a.internalError(w, r, "delete lyrics override", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (a *api) libraryTrackUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var input library.TrackMetadataInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := a.library.UpdateTrackMetadata(r.Context(), id, input); errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "track not found")
		return
	} else if err != nil {
		a.internalError(w, r, "update track metadata", err)
		return
	}
	track, err := a.library.Track(r.Context(), id)
	if err != nil {
		a.internalError(w, r, "read track after update", err)
		return
	}
	writeJSON(w, http.StatusOK, track)
}

func (a *api) libraryTrackRescan(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	newID, err := a.scans.RescanTrack(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "track not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "rescan track", err)
		return
	}
	track, err := a.library.Track(r.Context(), newID)
	if err != nil {
		a.internalError(w, r, "read track after rescan", err)
		return
	}
	writeJSON(w, http.StatusOK, track)
}

func (a *api) libraryTrackDelete(w http.ResponseWriter, r *http.Request) {
	a.removeFromLibrary(w, r, library.RemovalTrack, a.library.RemoveTrack)
}

func (a *api) libraryAlbumDelete(w http.ResponseWriter, r *http.Request) {
	a.removeFromLibrary(w, r, library.RemovalAlbum, a.library.RemoveAlbum)
}

func (a *api) libraryArtistDelete(w http.ResponseWriter, r *http.Request) {
	a.removeFromLibrary(w, r, library.RemovalArtist, a.library.RemoveArtist)
}

// removeFromLibrary removes a track, album or artist. With delete_files the
// files go first and only tracks whose file is really gone leave the library;
// otherwise the next scan would bring the rest back under new IDs. Without it
// the files stay and their paths are excluded from future scans.
func (a *api) removeFromLibrary(
	w http.ResponseWriter, r *http.Request, kind library.RemovalKind,
	remove func(context.Context, string) ([]string, error),
) {
	id := r.PathValue("id")
	deleteFiles := r.URL.Query().Get("delete_files") == "1" || r.URL.Query().Get("delete_files") == "true"
	deleted := 0
	if deleteFiles {
		files, err := a.library.RemovalFiles(r.Context(), kind, id)
		if err != nil {
			a.internalError(w, r, "list files to delete", err)
			return
		}
		gone := make([]string, 0, len(files))
		for _, file := range files {
			err := os.Remove(file.Path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				a.logger.Warn("could not delete library file", "path", file.Path, "error", err)
				continue
			}
			if err == nil {
				deleted++
			}
			gone = append(gone, file.TrackID)
		}
		if len(gone) < len(files) {
			for _, trackID := range gone {
				if _, err := a.library.RemoveTrack(r.Context(), trackID); err != nil && !errors.Is(err, library.ErrNotFound) {
					a.internalError(w, r, "remove deleted track", err)
					return
				}
			}
			writeError(w, http.StatusConflict, "file_delete_failed",
				fmt.Sprintf("%d of %d files could not be deleted and stay in the library", len(files)-len(gone), len(files)))
			return
		}
	}
	paths, err := remove(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", string(kind)+" not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "remove "+string(kind), err)
		return
	}
	if !deleteFiles {
		if err := a.library.ExcludePaths(r.Context(), paths); err != nil {
			a.internalError(w, r, "exclude removed paths", err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": len(paths), "files_deleted": deleted})
}

// libraryArtistImage serves the photo of an artist, looked up in the catalogue
// the first time when the music folder has none.
func (a *api) libraryArtistImage(w http.ResponseWriter, r *http.Request) {
	var source library.ArtistPictureSource
	if a.catalog != nil {
		source = func(ctx context.Context, name string) ([]byte, string, error) {
			ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			data, contentType, err := a.catalog.ArtistPicture(ctx, name)
			if errors.Is(err, catalog.ErrNoPicture) {
				err = library.ErrNoPicture
			}
			return data, contentType, err
		}
	}
	data, contentType, err := a.library.ArtistImage(r.Context(), r.PathValue("id"), source)
	a.serveCover(w, r, data, contentType, err)
}

func (a *api) libraryAlbumCover(w http.ResponseWriter, r *http.Request) {
	a.serveAlbumCover(w, r, r.PathValue("id"))
}

func (a *api) serveAlbumCover(w http.ResponseWriter, r *http.Request, id string) {
	data, contentType, err := a.library.AlbumCover(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		a.externalAlbumCover(w, r, id)
		return
	}
	a.serveCover(w, r, data, contentType, err)
}

// externalAlbumCover redirects to a Deezer cover for library albums that have
// no embedded artwork. It is best-effort: on any failure the client falls back
// to its placeholder, so an offline library still works.
func (a *api) externalAlbumCover(w http.ResponseWriter, r *http.Request, id string) {
	if a.catalog == nil {
		writeError(w, http.StatusNotFound, "not_found", "cover not found")
		return
	}
	album, err := a.library.Album(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "cover not found")
		return
	}
	results, err := a.catalog.Search(r.Context(), album.Title+" "+album.Artist, 5)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "cover not found")
		return
	}
	for _, item := range results.Albums {
		if !strings.EqualFold(strings.TrimSpace(item.Title), strings.TrimSpace(album.Title)) ||
			!strings.EqualFold(strings.TrimSpace(item.Artist), strings.TrimSpace(album.Artist)) {
			continue
		}
		cover := item.CoverBig
		if cover == "" {
			cover = item.CoverMedium
		}
		if cover == "" {
			continue
		}
		parsed, err := url.Parse(cover)
		if err != nil || !strings.HasSuffix(parsed.Hostname(), "dzcdn.net") {
			continue
		}
		w.Header().Set("Cache-Control", "private, max-age=86400")
		http.Redirect(w, r, cover, http.StatusFound)
		return
	}
	writeError(w, http.StatusNotFound, "not_found", "cover not found")
}

func (a *api) serveCover(w http.ResponseWriter, r *http.Request, data []byte, contentType string, err error) {
	if errors.Is(err, library.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "cover not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "read cover", err)
		return
	}
	if size, err := strconv.Atoi(r.URL.Query().Get("size")); err == nil {
		data, contentType = a.library.ResizeCover(data, contentType, size)
	}
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	// The picture of a file can change while its address does not, so the browser
	// asks each time and gets an empty answer when it already has it.
	sum := sha256.Sum256(data)
	w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, "cover", time.Time{}, bytes.NewReader(data))
}

func (a *api) librarySettingsGet(w http.ResponseWriter, r *http.Request) {
	dirs, err := a.directories.Get(r.Context())
	if err != nil {
		a.internalError(w, r, "read library directories", err)
		return
	}
	writeJSON(w, http.StatusOK, librarySettings{Directories: dirs})
}

func (a *api) librarySettingsPut(w http.ResponseWriter, r *http.Request) {
	var input librarySettings
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	dirs, err := a.directories.Set(r.Context(), input.Directories)
	if err != nil {
		reason, message := directoryValidationMessage(err)
		a.logger.Warn("library directory settings rejected", "reason", reason)
		writeError(w, http.StatusBadRequest, "invalid_directories", message)
		return
	}
	writeJSON(w, http.StatusOK, librarySettings{Directories: dirs})
}

func directoryValidationMessage(err error) (reason, message string) {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "not_found", "No encontramos esa carpeta en el servidor. Comprueba la ruta e inténtalo de nuevo."
	case errors.Is(err, library.ErrNotDirectory):
		return "not_directory", "La ruta corresponde a un archivo. Selecciona una carpeta del servidor."
	case errors.Is(err, os.ErrPermission):
		return "permission_denied", "Audiofonyx no puede acceder a esa carpeta. Revisa los permisos del servicio o elige otra carpeta."
	default:
		return "unable_to_save", "No se pudieron guardar las carpetas. Revisa la ruta y el tipo de contenido."
	}
}

func (a *api) libraryScanStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.scans.Status())
}

func (a *api) libraryScanStart(w http.ResponseWriter, _ *http.Request) {
	status, err := a.scans.Start()
	if errors.Is(err, library.ErrScanInProgress) {
		writeError(w, http.StatusConflict, "scan_in_progress", "a library scan is already running")
		return
	}
	if err != nil {
		a.logger.Error("start library scan", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not start library scan")
		return
	}
	writeJSON(w, http.StatusAccepted, status)
}

func (a *api) internalError(w http.ResponseWriter, r *http.Request, operation string, err error) {
	level := slog.LevelError
	if r.Context().Err() != nil && errors.Is(err, context.Canceled) {
		level = slog.LevelDebug // The client went away; nothing is wrong here.
	}
	a.logger.Log(context.WithoutCancel(r.Context()), level, operation, "error", err, "path", r.URL.Path, "request_id", requestIDFrom(r))
	writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
}

func parseLimit(raw string, fallback, maximum int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	if maximum > 0 && value > maximum {
		return maximum
	}
	return value
}

func parseOffset(raw string) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0
	}
	return value
}

func audioContentType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		return "audio/mpeg"
	case ".flac":
		return "audio/flac"
	case ".m4a", ".mp4":
		return "audio/mp4"
	case ".aac":
		return "audio/aac"
	case ".ogg", ".oga", ".opus":
		return "audio/ogg"
	case ".wav":
		return "audio/wav"
	default:
		return "application/octet-stream"
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return errors.New("invalid JSON body")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("JSON body must contain a single object")
	}
	return nil
}
