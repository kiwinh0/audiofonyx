// Package httpapi owns the HTTP surface of Audiofonyx: routing, middleware,
// JSON responses and the handlers exposed under /api/v1.
package httpapi

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/buildinfo"
	"github.com/kiwinho/audiofonyx/internal/catalog"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/lyrics"
	"github.com/kiwinho/audiofonyx/internal/maintenance"
	"github.com/kiwinho/audiofonyx/internal/passkeys"
	"github.com/kiwinho/audiofonyx/internal/playback"
	"github.com/kiwinho/audiofonyx/internal/podcast"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
	"github.com/kiwinho/audiofonyx/internal/toolchain"
	"github.com/kiwinho/audiofonyx/internal/transcode"
	"github.com/kiwinho/audiofonyx/internal/updater"
)

// APIVersion is the version of the server-owned HTTP API.
const APIVersion = "v1"

// Options configures the HTTP handler.
type Options struct {
	// Logger receives access and error logs. A discarded logger is used if nil.
	Logger *slog.Logger
	// DB is the SQLite handle used by health checks.
	DB *sql.DB
	// Web is the handler for the embedded SPA. It is mounted at /.
	Web http.Handler
	// Info is the build metadata reported by /api/v1/system/info.
	Info buildinfo.Info
	// InstanceID is exposed only in authenticated auth status responses.
	InstanceID string
	// DataDir is the filesystem location scoped to the storage metrics.
	DataDir string
	// StartedAt measures this server process, not the operating system.
	StartedAt time.Time
	// Library is the catalogue query store.
	Library *library.Store
	// MP3 provides bounded opt-in audio transcoding. Nil serves originals only.
	MP3 *transcode.MP3
	// Lyrics looks up song lyrics for library tracks.
	Lyrics *lyrics.Client
	// Playback is the in-memory now-playing/queue state.
	Playback *playback.Store
	// Directories persists the library folders.
	Directories *library.DirectoryStore
	// Scans runs and reports library scans.
	Scans *library.ScanManager
	// Subsonic is the OpenSubsonic compatibility handler mounted at /rest/.
	Subsonic http.Handler
	// SubsonicCredentials stores the single OpenSubsonic account.
	SubsonicCredentials *subsonic.CredentialStore
	// Acquisitions is the acquisition queue manager.
	Acquisitions *acquisition.Manager
	// Catalog is the external catalogue used for exploration and artist pages.
	Catalog *catalog.Client
	// MusicBrainz is the canonical identity source for artists and releases.
	MusicBrainz *catalog.MusicBrainz
	// Toolchain manages versioned yt-dlp and JavaScript runtime binaries.
	Toolchain *toolchain.Manager
	// Podcasts manages RSS subscriptions and episode downloads.
	Podcasts *podcast.Manager
	// PodcastSearch queries the podcast directory used to discover feeds.
	PodcastSearch *podcast.Searcher
	// Maintenance owns backups and storage reports.
	Maintenance *maintenance.Manager
	Updater     *updater.Service
	// Auth owns first-party users, sessions and API tokens.
	Auth                *auth.Store
	SetupCode           string
	OnFirstAdminCreated func()
	ProxyHops           int
	// Stopping is closed when the server begins to shut down, so event streams
	// that would otherwise never finish end at once. Nil means never.
	Stopping <-chan struct{}
}

type api struct {
	browserOrigins      http.CrossOriginProtection
	proxyHops           int
	logger              *slog.Logger
	db                  *sql.DB
	info                buildinfo.Info
	instanceID          string
	library             *library.Store
	mp3                 *transcode.MP3
	lyrics              *lyrics.Client
	playback            *playback.Store
	directories         *library.DirectoryStore
	scans               *library.ScanManager
	subsonic            http.Handler
	credentials         *subsonic.CredentialStore
	acquisitions        *acquisition.Manager
	catalog             *catalog.Client
	musicbrainz         *catalog.MusicBrainz
	toolchain           *toolchain.Manager
	podcasts            *podcast.Manager
	podcastSearcher     *podcast.Searcher
	maintenance         *maintenance.Manager
	updater             *updater.Service
	auth                *auth.Store
	loginLimit          *loginLimiter
	subsonicLimit       *loginLimiter
	firstAdmin          *firstAdminSetup
	setupCode           string
	onFirstAdminCreated func()
	ceremonies          passkeys.Ceremonies
	metrics             *metricsSampler
	stopping            <-chan struct{}
}

// New returns the complete HTTP handler, including middleware.
func New(opts Options) http.Handler {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	}
	if opts.Info.Name == "" {
		opts.Info = buildinfo.Current()
	}

	a := &api{
		logger:              opts.Logger,
		db:                  opts.DB,
		info:                opts.Info,
		instanceID:          opts.InstanceID,
		library:             opts.Library,
		mp3:                 opts.MP3,
		lyrics:              opts.Lyrics,
		playback:            opts.Playback,
		directories:         opts.Directories,
		scans:               opts.Scans,
		subsonic:            opts.Subsonic,
		credentials:         opts.SubsonicCredentials,
		acquisitions:        opts.Acquisitions,
		catalog:             opts.Catalog,
		musicbrainz:         opts.MusicBrainz,
		toolchain:           opts.Toolchain,
		podcasts:            opts.Podcasts,
		podcastSearcher:     opts.PodcastSearch,
		maintenance:         opts.Maintenance,
		updater:             opts.Updater,
		auth:                opts.Auth,
		loginLimit:          newLoginLimiter(5),
		subsonicLimit:       newLoginLimiter(20),
		stopping:            opts.Stopping,
		firstAdmin:          newFirstAdminSetup(),
		setupCode:           opts.SetupCode,
		onFirstAdminCreated: opts.OnFirstAdminCreated,
		metrics:             &metricsSampler{dataDir: opts.DataDir, startedAt: opts.StartedAt},
	}

	a.proxyHops = opts.ProxyHops
	mux := http.NewServeMux()
	a.registerPasskeyRoutes(mux)
	mux.HandleFunc("/api/v1/health", getOnly(a.health))
	mux.HandleFunc("/api/v1/system/info", getOnly(a.systemInfo))
	mux.HandleFunc("/api/v1/settings/updates", getOnly(a.updateStatus))
	mux.HandleFunc("/api/v1/settings/updates/betas", only(http.MethodPut)(a.setUpdateBetas))
	mux.HandleFunc("/api/v1/settings/updates/check", only(http.MethodPost)(a.checkUpdate))
	mux.HandleFunc("/api/v1/settings/updates/stage", only(http.MethodPost)(a.stageUpdate))
	mux.HandleFunc("/api/v1/settings/updates/apply", only(http.MethodPost)(a.requestUpdateApply))
	mux.HandleFunc("/api/v1/settings/system-metrics", getOnly(a.systemMetrics))
	mux.HandleFunc("/api/v1/settings/library-summary", getOnly(a.librarySummary))
	mux.HandleFunc("/api/v1/library/stats", getOnly(a.libraryStats))
	mux.HandleFunc("/api/v1/library/artists", getOnly(a.libraryArtists))
	mux.HandleFunc("/api/v1/library/artists/{id}", only(http.MethodDelete)(a.libraryArtistDelete))
	mux.HandleFunc("/api/v1/library/artists/{id}/image", getOnly(a.libraryArtistImage))
	mux.HandleFunc("/api/v1/library/albums", getOnly(a.libraryAlbums))
	mux.HandleFunc("/api/v1/library/albums/{id}", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.libraryAlbum,
			http.MethodHead:   a.libraryAlbum,
			http.MethodDelete: a.libraryAlbumDelete,
		},
		http.MethodGet, http.MethodHead, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/library/albums/{id}/cover", getOnly(a.libraryAlbumCover))
	mux.HandleFunc("/api/v1/library/tracks", getOnly(a.libraryTracks))
	mux.HandleFunc("/api/v1/library/tracks/{id}", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.libraryTrack,
			http.MethodHead:   a.libraryTrack,
			http.MethodDelete: a.libraryTrackDelete,
			http.MethodPatch:  a.libraryTrackUpdate,
		},
		http.MethodGet, http.MethodHead, http.MethodDelete, http.MethodPatch,
	))
	mux.HandleFunc("/api/v1/library/tracks/{id}/rescan", only(http.MethodPost)(a.libraryTrackRescan))
	mux.HandleFunc("/api/v1/library/facets", getOnly(a.libraryFacets))
	mux.HandleFunc("/api/v1/library/stream-capabilities", getOnly(a.libraryStreamCapabilities))
	mux.HandleFunc("/api/v1/library/tracks/{id}/stream", getOnly(a.libraryTrackStream))
	mux.HandleFunc("/api/v1/library/tracks/{id}/cover", getOnly(a.libraryTrackCover))
	mux.HandleFunc("/api/v1/library/tracks/{id}/lyrics", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.libraryTrackLyrics,
			http.MethodHead:   a.libraryTrackLyrics,
			http.MethodPost:   a.libraryTrackLyricsSave,
			http.MethodDelete: a.libraryTrackLyricsDelete,
		},
		http.MethodGet, http.MethodHead, http.MethodPost, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/library/tracks/{id}/lyrics/search", getOnly(a.libraryTrackLyricsSearch))
	mux.HandleFunc("/api/v1/playback/now-playing", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet: a.playbackState, http.MethodHead: a.playbackState, http.MethodPost: a.playbackNowPlaying,
		}, http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/playback/queue", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet: a.playbackState, http.MethodHead: a.playbackState, http.MethodPost: a.playbackQueue,
		}, http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/playback/devices", getOnly(a.playbackDevices))
	mux.HandleFunc("/api/v1/playback/devices/copy", only(http.MethodPost)(a.playbackCopyDevice))
	mux.HandleFunc("/api/v1/library/search", getOnly(a.librarySearch))
	mux.HandleFunc("/api/v1/library/catalog", getOnly(a.libraryCatalog))
	mux.HandleFunc("/api/v1/library/scan", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.libraryScanStatus,
			http.MethodHead: a.libraryScanStatus,
			http.MethodPost: a.libraryScanStart,
		},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/settings/library", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.librarySettingsGet,
			http.MethodHead: a.librarySettingsGet,
			http.MethodPut:  a.librarySettingsPut,
		},
		http.MethodGet, http.MethodHead, http.MethodPut,
	))
	mux.HandleFunc("/api/v1/settings/subsonic", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.subsonicSettingsGet,
			http.MethodHead: a.subsonicSettingsGet,
			http.MethodPut:  a.subsonicSettingsPut,
		},
		http.MethodGet, http.MethodHead, http.MethodPut,
	))
	if opts.Subsonic != nil {
		if gated, ok := opts.Subsonic.(interface{ SetSignInGate(subsonic.SignInGate) }); ok {
			gated.SetSignInGate(a.subsonicSignIn)
		}
		mux.Handle("/rest/", opts.Subsonic)
	}
	mux.HandleFunc("/api/v1/acquisition/requests", dispatch(
		map[string]http.HandlerFunc{http.MethodGet: a.musicRequests, http.MethodHead: a.musicRequests, http.MethodPost: a.musicRequests},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/acquisition/requests/{id}", only(http.MethodPut)(a.musicRequestReview))
	mux.HandleFunc("/api/v1/acquisition/wanted", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.acquisitionList,
			http.MethodHead:   a.acquisitionList,
			http.MethodPost:   a.acquisitionCreate,
			http.MethodDelete: a.acquisitionClearHistory,
		},
		http.MethodGet, http.MethodHead, http.MethodPost, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/acquisition/wanted/{id}", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.acquisitionDetail,
			http.MethodHead:   a.acquisitionDetail,
			http.MethodDelete: a.acquisitionDelete,
		},
		http.MethodGet, http.MethodHead, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/acquisition/wanted/{id}/cancel", only(http.MethodPost)(a.acquisitionCancel))
	mux.HandleFunc("/api/v1/acquisition/wanted/{id}/retry", only(http.MethodPost)(a.acquisitionRetry))
	mux.HandleFunc("/api/v1/acquisition/queue", only(http.MethodPut)(a.acquisitionQueue))
	mux.HandleFunc("/api/v1/acquisition/events", getOnly(a.acquisitionEvents))
	mux.HandleFunc("/api/v1/search/remote", getOnly(a.searchRemote))
	mux.HandleFunc("/api/v1/catalog/search", getOnly(a.catalogSearch))
	mux.HandleFunc("/api/v1/catalog/artists/{id}", getOnly(a.catalogArtist))
	mux.HandleFunc("/api/v1/catalog/albums/{id}", getOnly(a.catalogAlbum))
	mux.HandleFunc("/api/v1/catalog/discovery", getOnly(a.catalogDiscovery))
	mux.HandleFunc("/api/v1/catalog/musicbrainz/search", getOnly(a.musicBrainzSearch))
	mux.HandleFunc("/api/v1/catalog/musicbrainz/artists/{mbid}", getOnly(a.musicBrainzArtist))
	mux.HandleFunc("/api/v1/catalog/musicbrainz/release-groups/{mbid}", getOnly(a.musicBrainzReleaseGroup))
	mux.HandleFunc("/api/v1/catalog/musicbrainz/releases/{mbid}", getOnly(a.musicBrainzRelease))
	mux.HandleFunc("/api/v1/tools", getOnly(a.toolsStatus))
	mux.HandleFunc("/api/v1/tools/check", only(http.MethodPost)(a.toolsCheckUpdates))
	mux.HandleFunc("/api/v1/tools/auto-update", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet: a.toolsAutoUpdateStatus,
			http.MethodPut: a.toolsAutoUpdateSet,
		},
		http.MethodGet, http.MethodPut,
	))
	mux.HandleFunc("/api/v1/tools/doctor", getOnly(a.toolsDoctor))
	mux.HandleFunc("/api/v1/tools/{name}/install", only(http.MethodPost)(a.toolsInstall))
	mux.HandleFunc("/api/v1/tools/{name}/activate", only(http.MethodPost)(a.toolsActivate))
	mux.HandleFunc("/api/v1/tools/{name}/pin", only(http.MethodPost)(a.toolsPin))
	mux.HandleFunc("/api/v1/tools/{name}/unpin", only(http.MethodPost)(a.toolsUnpin))
	mux.HandleFunc("/api/v1/tools/{name}/rollback", only(http.MethodPost)(a.toolsRollback))
	mux.HandleFunc("/api/v1/podcasts", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.podcastList,
			http.MethodHead: a.podcastList,
			http.MethodPost: a.podcastCreate,
		},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/podcasts/search", getOnly(a.podcastSearch))
	mux.HandleFunc("/api/v1/podcasts/progress", getOnly(a.podcastProgressList))
	mux.HandleFunc("/api/v1/podcasts/{id}", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.podcastDetail,
			http.MethodHead:   a.podcastDetail,
			http.MethodDelete: a.podcastDelete,
		},
		http.MethodGet, http.MethodHead, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/podcasts/{id}/refresh", only(http.MethodPost)(a.podcastRefresh))
	mux.HandleFunc("/api/v1/podcasts/{id}/auto-download", only(http.MethodPut)(a.podcastSetAutoDownload))
	mux.HandleFunc("/api/v1/podcasts/episodes/{id}/progress", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet: a.podcastProgressGet, http.MethodHead: a.podcastProgressGet, http.MethodPut: a.podcastProgressPut,
		}, http.MethodGet, http.MethodHead, http.MethodPut,
	))
	mux.HandleFunc("/api/v1/podcasts/episodes/{id}/download", only(http.MethodPost)(a.podcastDownloadEpisode))
	mux.HandleFunc("/api/v1/playlists", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.playlistList,
			http.MethodHead: a.playlistList,
			http.MethodPost: a.playlistCreate,
		},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/playlists/{id}", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.playlistDetail,
			http.MethodHead:   a.playlistDetail,
			http.MethodPut:    a.playlistUpdate,
			http.MethodDelete: a.playlistDelete,
		},
		http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/playlists/{id}/tracks", dispatch(
		map[string]http.HandlerFunc{
			http.MethodPost: a.playlistAddTracks,
			http.MethodPut:  a.playlistReplaceTracks,
		},
		http.MethodPost, http.MethodPut,
	))
	mux.HandleFunc("/api/v1/playlists/{id}/entries/{entryID}", only(http.MethodDelete)(a.playlistRemoveEntry))
	mux.HandleFunc("/api/v1/playlists/{id}/export", getOnly(a.playlistExport))
	mux.HandleFunc("/api/v1/library/starred", getOnly(a.libraryStarred))
	mux.HandleFunc("/api/v1/library/starred/{kind}/{id}", dispatch(
		map[string]http.HandlerFunc{
			http.MethodPut:    a.librarySetStarred,
			http.MethodDelete: a.librarySetStarred,
		},
		http.MethodPut, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/library/history", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:    a.libraryHistory,
			http.MethodHead:   a.libraryHistory,
			http.MethodDelete: a.libraryClearHistory,
			http.MethodPost:   a.libraryRecordQualifiedListen,
		},
		http.MethodGet, http.MethodHead, http.MethodDelete, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/library/tracks/{id}/played", only(http.MethodPost)(a.libraryRecordListen))
	mux.HandleFunc("/api/v1/maintenance/storage", getOnly(a.maintenanceStorage))
	mux.HandleFunc("/api/v1/maintenance/backups", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.maintenanceBackups,
			http.MethodHead: a.maintenanceBackups,
			http.MethodPost: a.maintenanceCreateBackup,
		},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/maintenance/backups/{name}", only(http.MethodDelete)(a.maintenanceDeleteBackup))
	mux.HandleFunc("/api/v1/maintenance/backups/{name}/download", getOnly(a.maintenanceDownloadBackup))
	mux.HandleFunc("/api/v1/maintenance/backups/{name}/verify", getOnly(a.maintenanceVerifyBackup))
	mux.HandleFunc("/api/v1/maintenance/backups/{name}/restore", only(http.MethodPost)(a.maintenanceScheduleRestore))
	mux.HandleFunc("/api/v1/maintenance/restore-pending", only(http.MethodDelete)(a.maintenanceCancelRestore))
	mux.HandleFunc("/api/v1/maintenance/covers/clear", only(http.MethodPost)(a.maintenanceClearCoverCache))
	mux.HandleFunc("/api/v1/maintenance/covers/repair", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.maintenanceCoverRepair,
			http.MethodHead: a.maintenanceCoverRepair,
			http.MethodPost: a.maintenanceStartCoverRepair,
		},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/maintenance/optimize", only(http.MethodPost)(a.maintenanceOptimize))
	mux.HandleFunc("/api/v1/maintenance/backup-schedule", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.maintenanceBackupScheduleGet,
			http.MethodHead: a.maintenanceBackupScheduleGet,
			http.MethodPut:  a.maintenanceBackupSchedulePut,
		},
		http.MethodGet, http.MethodHead, http.MethodPut,
	))
	mux.HandleFunc("/api/v1/auth/status", getOnly(a.authStatus))
	mux.HandleFunc("/api/v1/auth/avatar", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet: a.userAvatar, http.MethodHead: a.userAvatar,
			http.MethodPut: a.userAvatar, http.MethodDelete: a.userAvatar,
		},
		http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete,
	))
	mux.HandleFunc("/api/v1/auth/setup", only(http.MethodPost)(a.authSetup))
	mux.HandleFunc("/api/v1/auth/login", only(http.MethodPost)(a.authLogin))
	mux.HandleFunc("/api/v1/auth/logout", only(http.MethodPost)(a.authLogout))
	mux.HandleFunc("/api/v1/auth/password", only(http.MethodPost)(a.authChangePassword))
	mux.HandleFunc("/api/v1/auth/totp/setup", only(http.MethodPost)(a.authTOTPSetup))
	mux.HandleFunc("/api/v1/auth/totp/confirm", only(http.MethodPost)(a.authTOTPConfirm))
	mux.HandleFunc("/api/v1/auth/totp/disable", only(http.MethodPost)(a.authTOTPDisable))
	mux.HandleFunc("/api/v1/auth/subsonic-credentials", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet: a.subsonicDeviceList, http.MethodHead: a.subsonicDeviceList, http.MethodPost: a.subsonicDeviceCreate,
		}, http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/auth/subsonic-credentials/{id}", only(http.MethodDelete)(a.subsonicDeviceDelete))
	mux.HandleFunc("/api/v1/auth/tokens", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.authTokenList,
			http.MethodHead: a.authTokenList,
			http.MethodPost: a.authTokenCreate,
		},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/auth/tokens/{id}", only(http.MethodDelete)(a.authTokenDelete))
	mux.HandleFunc("/api/v1/auth/notifications", getOnly(a.internalNotifications))
	mux.HandleFunc("/api/v1/auth/notifications/read", only(http.MethodPost)(a.readInternalNotifications))
	mux.HandleFunc("/api/v1/auth/notifications/dismiss", only(http.MethodPost)(a.dismissInternalNotifications))
	mux.HandleFunc("/api/v1/auth/sessions", getOnly(a.authSessionList))
	mux.HandleFunc("/api/v1/auth/sessions/{id}", only(http.MethodDelete)(a.authSessionRevokeOne))
	mux.HandleFunc("/api/v1/auth/sessions/revoke-others", only(http.MethodPost)(a.authSessionsRevokeOthers))
	mux.HandleFunc("/api/v1/users", dispatch(
		map[string]http.HandlerFunc{
			http.MethodGet:  a.userList,
			http.MethodHead: a.userList,
			http.MethodPost: a.userCreate,
		},
		http.MethodGet, http.MethodHead, http.MethodPost,
	))
	mux.HandleFunc("/api/v1/users/{id}", dispatch(
		map[string]http.HandlerFunc{http.MethodPut: a.userUpdate, http.MethodDelete: a.userDelete},
		http.MethodPut, http.MethodDelete,
	))
	mux.HandleFunc("/healthz", getOnly(a.health))
	mux.HandleFunc("/api/", a.apiNotFound)
	mux.HandleFunc("/api", a.apiNotFound)

	if opts.Web != nil {
		mux.Handle("/", opts.Web)
	} else {
		mux.HandleFunc("/", a.notFound)
	}

	authenticated := a.withAuth(mux)
	return securityHeaders(withRequestID(withAccessLog(opts.Logger, withRecovery(opts.Logger, authenticated))))
}

// getOnly serves GET and HEAD and answers other methods with a JSON 405. The
// API's error envelope is kept consistent instead of falling back to the
// plain-text response net/http's method patterns produce.
func getOnly(next http.HandlerFunc) http.HandlerFunc {
	return only(http.MethodGet, http.MethodHead)(next)
}

// only wraps a handler with an explicit method allow-list and our JSON 405
// envelope. http.ServeMux method patterns are not used because the API would
// otherwise fall through to the plain-text response or the SPA fallback.
func only(allowed ...string) func(http.HandlerFunc) http.HandlerFunc {
	allow := strings.Join(allowed, ", ")
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			for _, method := range allowed {
				if r.Method == method {
					next(w, r)
					return
				}
			}
			w.Header().Set("Allow", allow)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		}
	}
}

func dispatch(handlers map[string]http.HandlerFunc, allowed ...string) http.HandlerFunc {
	allow := strings.Join(allowed, ", ")
	return func(w http.ResponseWriter, r *http.Request) {
		handler, ok := handlers[r.Method]
		if !ok {
			w.Header().Set("Allow", allow)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		handler(w, r)
	}
}

type healthResponse struct {
	Status string `json:"status"`
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	if a.db == nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", "database is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.db.PingContext(ctx); err != nil {
		a.logger.Error("health check failed", "error", err)
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", "database is unavailable")
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

type systemInfoResponse struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Commit     string `json:"commit"`
	BuildDate  string `json:"build_date"`
	GoVersion  string `json:"go_version"`
	APIVersion string `json:"api_version"`
}

func (a *api) systemInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, systemInfoResponse{
		Name:       a.info.Name,
		Version:    a.info.Version,
		Commit:     a.info.Commit,
		BuildDate:  a.info.BuildDate,
		GoVersion:  a.info.GoVersion,
		APIVersion: APIVersion,
	})
}

func (a *api) apiNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "API endpoint not found")
}

func (a *api) notFound(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}
