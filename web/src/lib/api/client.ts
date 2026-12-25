// The single typed entry point to the Go API. Keep HTTP details here, not in
// components, so swapping transport or adding generated types stays local.

import { locale } from '#lib/i18n.svelte.js';
import { localizeApiError } from './messages-errors.js';

export interface HealthResponse {
	status: string;
}

export interface SystemMetricBytes {
	scope: 'system' | 'data-filesystem';
	usedBytes: number | null;
	freeBytes: number | null;
	totalBytes: number | null;
}

export interface SystemMetrics {
	sampledAt?: string | null;
	platform?: string;
	uptimeSeconds?: number | null;
	cpu: { scope: 'system'; percent: number | null };
	memory: SystemMetricBytes;
	disk: SystemMetricBytes;
}

export function getSystemMetrics(signal?: AbortSignal): Promise<SystemMetrics> {
	return request<SystemMetrics>('/api/v1/settings/system-metrics', { signal });
}

export interface SystemInfo {
	name: string;
	version: string;
	commit: string;
	build_date: string;
	go_version: string;
	api_version: string;
}

export interface MusicLibrarySummary {
	tracks: number;
	albums: number;
	artists: number;
	sizeBytes: number;
	folders: Array<{ name: string; tracks: number; sizeBytes: number }>;
	unassignedTracks: number;
	unassignedBytes: number;
	podcasts: { shows: number; episodes: number; downloaded: number; sizeBytes: number };
}

export function getMusicLibrarySummary(signal?: AbortSignal): Promise<MusicLibrarySummary> {
	return request<MusicLibrarySummary>('/api/v1/settings/library-summary', { signal });
}

export interface LibraryStats {
	tracks: number;
	albums: number;
	artists: number;
}

export interface Artist {
	id: string;
	name: string;
	album_count: number;
	track_count: number;
}

export interface Album {
	id: string;
	title: string;
	artist_id: string;
	artist: string;
	year: string;
	track_count: number;
	has_cover: boolean;
	is_compilation: boolean;
}

export interface Track {
	id: string;
	media_kind?: 'music' | 'podcast';
	podcast_id?: string;
	episode_id?: string;
	podcast_title?: string;
	title: string;
	artist_id: string;
	artist: string;
	album_id: string;
	album: string;
	track_number: number;
	disc_number: number;
	year: string;
	genre: string;
	duration_ms: number;
	codec: string;
	bitrate: number;
	sample_rate: number;
	channels: number;
	has_cover: boolean;
}

export interface TrackLyrics {
	plain_lyrics: string;
	synced_lyrics?: string;
	source?: string;
	custom?: boolean;
}

export interface LyricsCandidate {
	id: number;
	track_name: string;
	artist_name: string;
	album_name: string;
	duration: number;
	plain_lyrics: string;
	synced_lyrics: string;
}

export interface AlbumDetail extends Album {
	tracks: Track[];
}

export interface SearchResults {
	query: string;
	artists: Artist[];
	albums: Album[];
	tracks: Track[];
	playlists: Playlist[];
	musicbrainz_recording_ids?: string[];
}

export interface CatalogArtist {
	id: number;
	name: string;
	picture_small?: string;
	picture_medium?: string;
	picture_big?: string;
	album_count: number;
	fans: number;
}

export interface CatalogAlbum {
	id: number;
	title: string;
	cover_small?: string;
	cover_medium?: string;
	cover_big?: string;
	artist_id: number;
	artist: string;
	release_date?: string;
	year?: string;
	record_type: string;
	track_count: number;
}

export interface CatalogTrack {
	id: number;
	title: string;
	artist_id: number;
	artist: string;
	album_id: number;
	album: string;
	cover_medium?: string;
	duration_ms: number;
	rank?: number;
	preview_url?: string;
	explicit: boolean;
}

export interface CatalogSearchResults {
	partial?: Array<'artists' | 'albums' | 'tracks'>;
	stale?: Array<'artists' | 'albums' | 'tracks'>;
	query: string;
	artists: CatalogArtist[];
	albums: CatalogAlbum[];
	tracks: CatalogTrack[];
}

export interface CatalogDiscovery {
	top_tracks: CatalogTrack[];
	top_albums: CatalogAlbum[];
	top_artists: CatalogArtist[];
	library_membership?: { tracks: number[]; albums: number[]; artists: number[] };
}

export interface CatalogArtistDetail extends CatalogArtist {
	albums: CatalogAlbum[];
	top_tracks: CatalogTrack[];
}

export interface CatalogAlbumDetail extends CatalogAlbum {
	tracks: CatalogTrack[];
	label?: string;
	duration_ms: number;
	fans: number;
	genres?: string[];
}

export interface MBArtist {
	id: string;
	name: string;
	disambiguation?: string;
	type?: string;
	country?: string;
	begin?: string;
	end?: string;
	score?: number;
}

export interface MBReleaseGroup {
	id: string;
	title: string;
	primary_type: string;
	secondary_types?: string[];
	first_release_date?: string;
	year?: string;
	disambiguation?: string;
	artist_credit?: string;
	cover_url?: string;
}

export interface MBRecording {
	id: string;
	title: string;
	length_ms?: number;
	artist_credit?: string;
	first_release_date?: string;
	score?: number;
}

export interface MBRelease {
	id: string;
	title: string;
	date?: string;
	country?: string;
	status?: string;
	quality?: string;
	artist_credit?: string;
	track_count: number;
	media_format?: string;
	cover_url?: string;
}

export interface MBTrack {
	position: number;
	number?: string;
	title: string;
	recording_id?: string;
	length_ms?: number;
	artist_credit?: string;
}

export interface MBReleaseGroupDetail extends MBReleaseGroup {
	releases: MBRelease[];
}

export interface MBReleaseDetail extends MBRelease {
	tracks: MBTrack[];
	genres?: string[];
	labels?: string[];
}

export interface MBSearchResults {
	query: string;
	artists: MBArtist[];
	release_groups: MBReleaseGroup[];
	recordings: MBRecording[];
}

export interface MBArtistDetail extends MBArtist {
	release_groups: MBReleaseGroup[];
}

export type DirectoryKind = 'music' | 'podcasts';

export interface LibraryDirectory {
	path: string;
	kind: DirectoryKind;
	automatic?: boolean;
}

export interface LibrarySettings {
	directories: LibraryDirectory[];
}

export type ScanState = 'idle' | 'running' | 'done' | 'failed';

export interface ScanStatus {
	state: ScanState;
	started_at?: string;
	finished_at?: string;
	found: number;
	added: number;
	updated: number;
	unchanged: number;
	missing: number;
	failed: number;
	/** Configured folders that had tracks and are now empty, usually an unmounted drive. */
	empty_folders?: string[];
	error?: string;
}

export interface SubsonicSettings {
	username: string;
	password_set: boolean;
}

interface ErrorEnvelope {
	error?: {
		code?: string;
		message?: string;
	};
}

export class ApiError extends Error {
	readonly status: number;
	readonly code: string;
	readonly diagnosticMessage: string | undefined;

	constructor(status: number, code: string, message?: string) {
		super(localizeApiError(locale.language, status, code, message));
		this.diagnosticMessage = message;
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
	}
}

interface RequestOptions {
	showReauthenticationError?: boolean;
	method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
	body?: unknown;
	signal?: AbortSignal;
	cache?: RequestCache;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
	const headers: Record<string, string> = { Accept: 'application/json' };
	const init: RequestInit = {
		signal: options.signal,
		cache: options.cache,
		method: options.method ?? 'GET',
		headers
	};
	if (options.body !== undefined) {
		headers['Content-Type'] = 'application/json';
		init.body = JSON.stringify(options.body);
	}

	const response = await fetch(path, init);

	if (!response.ok) {
		let code = 'http_error';
		let message: string | undefined;
		try {
			const body = (await response.json()) as ErrorEnvelope;
			if (body.error?.code) code = body.error.code;
			if (body.error?.message) message = body.error.message;
		} catch {
			// The error body was not JSON; keep the generic message.
		}
		if (
			response.status === 401 &&
			!(
				options.showReauthenticationError &&
				(code === 'invalid_credentials' || code === 'totp_required')
			) &&
			typeof window !== 'undefined' &&
			window.location.pathname !== '/login'
		) {
			const next = window.location.pathname + window.location.search;
			window.location.assign(`/login?next=${encodeURIComponent(next)}`);
		}
		throw new ApiError(response.status, code, message);
	}

	return (await response.json()) as T;
}

export interface InboxNotification {
	id: number;
	kind: string;
	title: string;
	reference_id?: string;
	href?: string;
	created_at: string;
	read: boolean;
}

export interface InboxPage {
	notifications: InboxNotification[];
	can_clear_read?: boolean;
	unread: number;
	pending_requests?: number;
	/** A newer version of the server, for administrators. */
	update_version?: string;
	next_cursor?: number;
}

export function getInbox(options: { limit?: number; before?: number; signal?: AbortSignal } = {}) {
	const params = new URLSearchParams();
	if (options.limit !== undefined) params.set('limit', String(options.limit));
	if (options.before !== undefined) params.set('before', String(options.before));
	const query = params.toString();
	return request<InboxPage>(`/api/v1/auth/notifications${query ? `?${query}` : ''}`, {
		signal: options.signal
	});
}

export function markInboxRead(
	target: { id: number } | { through_id: number },
	signal?: AbortSignal
) {
	return request<{ ok: boolean }>('/api/v1/auth/notifications/read', {
		method: 'POST',
		body: target,
		signal
	});
}

export function dismissInboxNotifications(
	target: { id: number } | { through_read_id: number },
	signal?: AbortSignal
) {
	return request<{ ok: boolean }>('/api/v1/auth/notifications/dismiss', {
		method: 'POST',
		body: target,
		signal
	});
}

export function getHealth(signal?: AbortSignal): Promise<HealthResponse> {
	return request<HealthResponse>('/api/v1/health', { signal });
}

export function getSystemInfo(signal?: AbortSignal): Promise<SystemInfo> {
	return request<SystemInfo>('/api/v1/system/info', { signal, cache: 'no-store' });
}

export function getLibraryStats(signal?: AbortSignal): Promise<LibraryStats> {
	return request<LibraryStats>('/api/v1/library/stats', { signal });
}

export function getArtists(signal?: AbortSignal): Promise<{ artists: Artist[] }> {
	return request<{ artists: Artist[] }>('/api/v1/library/artists', { signal });
}

export interface RemovalResult {
	removed: number;
	files_deleted: number;
}

function removalPath(
	kind: 'tracks' | 'albums' | 'artists',
	id: string,
	deleteFiles: boolean
): string {
	const suffix = deleteFiles ? '?delete_files=1' : '';
	return `/api/v1/library/${kind}/${encodeURIComponent(id)}${suffix}`;
}

export function removeTrackFromLibrary(id: string, deleteFiles = false): Promise<RemovalResult> {
	return request<RemovalResult>(removalPath('tracks', id, deleteFiles), { method: 'DELETE' });
}

export interface TrackMetadataInput {
	title: string;
	artist: string;
	album: string;
	year: string;
	genre: string;
	track_number: number;
	disc_number: number;
}

export function rescanTrack(id: string): Promise<Track> {
	return request<Track>(`/api/v1/library/tracks/${encodeURIComponent(id)}/rescan`, {
		method: 'POST'
	});
}

export function updateTrackMetadata(id: string, input: TrackMetadataInput): Promise<Track> {
	return request<Track>(`/api/v1/library/tracks/${encodeURIComponent(id)}`, {
		method: 'PATCH',
		body: input
	});
}

export function removeAlbumFromLibrary(id: string, deleteFiles = false): Promise<RemovalResult> {
	return request<RemovalResult>(removalPath('albums', id, deleteFiles), { method: 'DELETE' });
}

export function removeArtistFromLibrary(id: string, deleteFiles = false): Promise<RemovalResult> {
	return request<RemovalResult>(removalPath('artists', id, deleteFiles), { method: 'DELETE' });
}

export function getAlbums(
	options: {
		artistId?: string;
		genre?: string;
		year?: string;
		sort?: string;
		limit?: number;
		offset?: number;
		signal?: AbortSignal;
	} = {}
): Promise<{ albums: Album[] }> {
	const params = new URLSearchParams();
	if (options.artistId) params.set('artist_id', options.artistId);
	if (options.genre) params.set('genre', options.genre);
	if (options.year) params.set('year', options.year);
	if (options.sort) params.set('sort', options.sort);
	if (options.limit) params.set('limit', String(options.limit));
	if (options.offset) params.set('offset', String(options.offset));
	const query = params.toString();
	return request<{ albums: Album[] }>(`/api/v1/library/albums${query ? `?${query}` : ''}`, {
		signal: options.signal
	});
}

export interface TrackQuery {
	artistId?: string;
	albumId?: string;
	genre?: string;
	year?: string;
	sort?: string;
	limit?: number;
	offset?: number;
	signal?: AbortSignal;
}

export function getTracks(options: TrackQuery = {}): Promise<{ tracks: Track[] }> {
	const params = new URLSearchParams();
	if (options.artistId) params.set('artist_id', options.artistId);
	if (options.albumId) params.set('album_id', options.albumId);
	if (options.genre) params.set('genre', options.genre);
	if (options.year) params.set('year', options.year);
	if (options.sort) params.set('sort', options.sort);
	if (options.limit) params.set('limit', String(options.limit));
	if (options.offset) params.set('offset', String(options.offset));
	const query = params.toString();
	return request<{ tracks: Track[] }>(`/api/v1/library/tracks${query ? `?${query}` : ''}`, {
		signal: options.signal
	});
}

export function getTrack(id: string, signal?: AbortSignal): Promise<Track> {
	return request<Track>(`/api/v1/library/tracks/${encodeURIComponent(id)}`, { signal });
}

export interface LibraryFacets {
	genres: string[];
	years: string[];
}

export function getLibraryFacets(signal?: AbortSignal): Promise<LibraryFacets> {
	return request<LibraryFacets>('/api/v1/library/facets', { signal });
}

export function getAlbum(id: string, signal?: AbortSignal): Promise<AlbumDetail> {
	return request<AlbumDetail>(`/api/v1/library/albums/${encodeURIComponent(id)}`, { signal });
}

export function searchLibrary(
	query: string,
	options: { limit?: number; genre?: string; year?: string; signal?: AbortSignal } = {}
): Promise<SearchResults> {
	const params = new URLSearchParams({ q: query });
	if (options.limit) params.set('limit', String(options.limit));
	if (options.genre) params.set('genre', options.genre);
	if (options.year) params.set('year', options.year);
	return request<SearchResults>(`/api/v1/library/search?${params.toString()}`, {
		signal: options.signal
	});
}

export function getTrackLyrics(id: string, signal?: AbortSignal): Promise<TrackLyrics> {
	return request<TrackLyrics>(`/api/v1/library/tracks/${encodeURIComponent(id)}/lyrics`, {
		signal
	});
}

export function searchTrackLyrics(
	id: string,
	signal?: AbortSignal
): Promise<{ candidates: LyricsCandidate[] }> {
	return request<{ candidates: LyricsCandidate[] }>(
		`/api/v1/library/tracks/${encodeURIComponent(id)}/lyrics/search`,
		{ signal }
	);
}

export function saveTrackLyrics(
	id: string,
	lyrics: { plain_lyrics: string; synced_lyrics?: string; source?: string }
): Promise<TrackLyrics> {
	return request<TrackLyrics>(`/api/v1/library/tracks/${encodeURIComponent(id)}/lyrics`, {
		method: 'POST',
		body: lyrics
	});
}

export function resetTrackLyrics(id: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/library/tracks/${encodeURIComponent(id)}/lyrics`, {
		method: 'DELETE'
	});
}

export function setNowPlaying(trackId: string): Promise<{ ok: boolean }> {
	return request<{ ok: boolean }>('/api/v1/playback/now-playing', {
		method: 'POST',
		body: { track_id: trackId }
	});
}

export function setPlaybackQueue(trackIds: string[], currentId: string): Promise<{ ok: boolean }> {
	return request<{ ok: boolean }>('/api/v1/playback/queue', {
		method: 'POST',
		body: { track_ids: trackIds, current_id: currentId }
	});
}

export interface PersonalPlaybackState {
	device_id: string;
	track_ids: string[];
	current_id: string;
	current_index?: number | null;
	now_playing_id: string;
	position_ms: number;
	revision: number;
}

export interface PlaybackDeviceSummary extends Omit<PersonalPlaybackState, 'track_ids'> {
	updated_at: string;
	track_count: number;
	current_title?: string;
	current_artist?: string;
}

export function listPlaybackDevices(signal?: AbortSignal) {
	return request<{ devices: PlaybackDeviceSummary[]; copy_supported: boolean }>(
		'/api/v1/playback/devices',
		{ signal }
	);
}

export function copyPlaybackDevice(
	body: {
		account_id: string;
		source_device_id: string;
		source_revision: number;
		destination_device_id: string;
		destination_revision: number;
	},
	signal?: AbortSignal
) {
	return request<PersonalPlaybackState>('/api/v1/playback/devices/copy', {
		method: 'POST',
		body,
		signal
	});
}

export interface EpisodePlaybackProgress {
	episode_id: string;
	position_ms: number;
	completed: boolean;
	revision: number;
}

export function readPlaybackState(
	deviceId: string,
	signal?: AbortSignal
): Promise<PersonalPlaybackState> {
	return request<PersonalPlaybackState>(
		`/api/v1/playback/queue?device_id=${encodeURIComponent(deviceId)}`,
		{ signal }
	);
}

export function writePlaybackState(
	body: {
		device_id: string;
		track_ids: string[];
		current_id: string;
		current_index?: number | null;
		position_ms: number;
		revision: number;
	},
	signal?: AbortSignal
): Promise<PersonalPlaybackState> {
	return request<PersonalPlaybackState>('/api/v1/playback/queue', { method: 'POST', body, signal });
}

export function writeNowPlaying(
	body: {
		device_id: string;
		track_id: string;
		position_ms: number;
		revision: number;
	},
	signal?: AbortSignal
): Promise<PersonalPlaybackState> {
	return request<PersonalPlaybackState>('/api/v1/playback/now-playing', {
		method: 'POST',
		body,
		signal
	});
}

export function getPodcastProgress(): Promise<{ progress: EpisodePlaybackProgress[] }> {
	return request<{ progress: EpisodePlaybackProgress[] }>('/api/v1/podcasts/progress');
}

export function readEpisodeProgress(
	id: string,
	signal?: AbortSignal
): Promise<EpisodePlaybackProgress> {
	return request<EpisodePlaybackProgress>(
		`/api/v1/podcasts/episodes/${encodeURIComponent(id)}/progress`,
		{ signal }
	);
}

export function writeEpisodeProgress(
	id: string,
	body: {
		position_ms: number;
		completed: boolean;
		revision: number;
	},
	signal?: AbortSignal
): Promise<EpisodePlaybackProgress> {
	return request<EpisodePlaybackProgress>(
		`/api/v1/podcasts/episodes/${encodeURIComponent(id)}/progress`,
		{
			method: 'PUT',
			body,
			signal
		}
	);
}

export interface RemoteSearchResponse {
	source: string;
	query: string;
	candidates: Candidate[];
}

export function searchRemote(
	query: string,
	source: string,
	signal?: AbortSignal
): Promise<RemoteSearchResponse> {
	const params = new URLSearchParams({ q: query, source });
	return request<RemoteSearchResponse>(`/api/v1/search/remote?${params.toString()}`, { signal });
}

export function searchCatalog(
	query: string,
	limit = 12,
	signal?: AbortSignal
): Promise<CatalogSearchResults> {
	const params = new URLSearchParams({ q: query, limit: String(limit) });
	return request<CatalogSearchResults>(`/api/v1/catalog/search?${params.toString()}`, { signal });
}

export function getCatalogDiscovery(limit = 24, signal?: AbortSignal): Promise<CatalogDiscovery> {
	const params = new URLSearchParams({ limit: String(limit) });
	return request<CatalogDiscovery>(`/api/v1/catalog/discovery?${params.toString()}`, { signal });
}

export function getCatalogArtistProfile(id: string, signal?: AbortSignal): Promise<CatalogArtist> {
	return request<CatalogArtist>(`/api/v1/catalog/artists/${encodeURIComponent(id)}?profile=1`, {
		signal
	});
}

export function getCatalogArtist(id: string, signal?: AbortSignal): Promise<CatalogArtistDetail> {
	return request<CatalogArtistDetail>(`/api/v1/catalog/artists/${encodeURIComponent(id)}`, {
		signal
	});
}

export function getCatalogAlbum(id: string, signal?: AbortSignal): Promise<CatalogAlbumDetail> {
	return request<CatalogAlbumDetail>(`/api/v1/catalog/albums/${encodeURIComponent(id)}`, {
		signal
	});
}

export function searchMusicBrainz(
	query: string,
	limit = 25,
	signal?: AbortSignal
): Promise<MBSearchResults> {
	const params = new URLSearchParams({ q: query, limit: String(limit) });
	return request<MBSearchResults>(`/api/v1/catalog/musicbrainz/search?${params.toString()}`, {
		signal
	});
}

export function getMusicBrainzArtistProfile(id: string, signal?: AbortSignal): Promise<MBArtist> {
	return request<MBArtist>(
		`/api/v1/catalog/musicbrainz/artists/${encodeURIComponent(id)}?profile=1`,
		{
			signal
		}
	);
}

export function getMusicBrainzArtist(id: string, signal?: AbortSignal): Promise<MBArtistDetail> {
	return request<MBArtistDetail>(`/api/v1/catalog/musicbrainz/artists/${encodeURIComponent(id)}`, {
		signal
	});
}

export function getMusicBrainzReleaseGroup(
	id: string,
	signal?: AbortSignal
): Promise<MBReleaseGroupDetail> {
	return request<MBReleaseGroupDetail>(
		`/api/v1/catalog/musicbrainz/release-groups/${encodeURIComponent(id)}`,
		{ signal }
	);
}

export function getMusicBrainzRelease(id: string, signal?: AbortSignal): Promise<MBReleaseDetail> {
	return request<MBReleaseDetail>(
		`/api/v1/catalog/musicbrainz/releases/${encodeURIComponent(id)}`,
		{ signal }
	);
}

export function getLibrarySettings(signal?: AbortSignal): Promise<LibrarySettings> {
	return request<LibrarySettings>('/api/v1/settings/library', { signal });
}

export function updateLibrarySettings(
	directories: LibraryDirectory[],
	signal?: AbortSignal
): Promise<LibrarySettings> {
	return request<LibrarySettings>('/api/v1/settings/library', {
		method: 'PUT',
		body: { directories },
		signal
	});
}

export function getScanStatus(signal?: AbortSignal): Promise<ScanStatus> {
	return request<ScanStatus>('/api/v1/library/scan', { signal });
}

export function startScan(): Promise<ScanStatus> {
	return request<ScanStatus>('/api/v1/library/scan', { method: 'POST' });
}

export function streamUrl(trackId: string): string {
	return `/api/v1/library/tracks/${encodeURIComponent(trackId)}/stream`;
}

/** Pixels of the longer side; the server answers with the next size it keeps. */
export type CoverSize = 100 | 200 | 400 | 800;

// v=2 leaves behind the copies that browsers were once told to keep for a day.
export function trackCoverUrl(trackId: string, size: CoverSize): string {
	return `/api/v1/library/tracks/${encodeURIComponent(trackId)}/cover?v=2&size=${size}`;
}

/** The photo of a library artist; the server answers 404 when there is none. */
export function artistImageUrl(artistId: string, size: CoverSize): string {
	return `/api/v1/library/artists/${encodeURIComponent(artistId)}/image?size=${size}`;
}

export function albumCoverUrl(albumId: string, size: CoverSize): string {
	return `/api/v1/library/albums/${encodeURIComponent(albumId)}/cover?v=2&size=${size}`;
}

export function getSubsonicSettings(signal?: AbortSignal): Promise<SubsonicSettings> {
	return request<SubsonicSettings>('/api/v1/settings/subsonic', { signal });
}

export function updateSubsonicSettings(
	username: string,
	password: string,
	signal?: AbortSignal
): Promise<SubsonicSettings> {
	return request<SubsonicSettings>('/api/v1/settings/subsonic', {
		method: 'PUT',
		body: { username, password },
		signal
	});
}

export type WantedState =
	| 'queued'
	| 'resolving'
	| 'searching'
	| 'downloading'
	| 'verifying'
	| 'tagging'
	| 'importing'
	| 'ready'
	| 'failed'
	| 'cancelled';

export interface Wanted {
	id: string;
	source_url?: string;
	title: string;
	artist: string;
	album?: string;
	album_artist?: string;
	duration_ms: number;
	import_pending?: boolean;
	source?: string;
	cover_url?: string;
	year?: string;
	/** Of the file, once it is in the library. */
	codec?: string;
	bitrate?: number;
	size_bytes?: number;
	/** Only while it is on its way; the speed is in bytes per second. */
	downloaded_bytes?: number;
	total_bytes?: number;
	speed?: number;
	state: WantedState;
	progress: number;
	error?: string;
	track_id?: string;
	attempts: number;
	next_attempt_at?: number;
	tool_versions?: string;
	created_at: string;
	updated_at: string;
}

export interface Candidate {
	id?: number;
	provider: string;
	provider_id?: string;
	url: string;
	title: string;
	artist: string;
	album?: string;
	uploader?: string;
	duration_ms: number;
	score: number;
	accepted: boolean;
	reasons: string[];
	created_at?: string;
}

export interface AcquisitionEvent {
	timing?: {
		phase: string;
		provider?: string;
		attempt: number;
		duration_ms: number;
		outcome?: string;
	};
	id: number;
	state: string;
	message: string;
	created_at: string;
}

export interface WantedDetail extends Wanted {
	candidates: Candidate[];
	events: AcquisitionEvent[];
}

export interface WantedInput {
	source_url?: string;
	title?: string;
	artist?: string;
	album?: string;
	/** Whose record it is, when not the artist of the song. */
	album_artist?: string;
	duration_ms?: number;
	musicbrainz_recording_id?: string;
	musicbrainz_release_id?: string;
	musicbrainz_release_group_id?: string;
	musicbrainz_artist_id?: string;
	cover_url?: string;
	year?: string;
}

export function createWanted(input: WantedInput, signal?: AbortSignal): Promise<Wanted> {
	return request<Wanted>('/api/v1/acquisition/wanted', {
		method: 'POST',
		body: input,
		signal
	});
}

export interface MusicRequest extends WantedInput {
	id: string;
	requester_id: string;
	requester_username: string;
	status: 'pending' | 'approved' | 'rejected';
	created_at: string;
	reviewed_at?: string;
	wanted_id?: string;
	/** Where the download of an approved request stands. */
	wanted_state?: string;
	progress?: number;
	track_id?: string;
}
export function listMusicRequests(signal?: AbortSignal) {
	return request<{ requests: MusicRequest[] }>('/api/v1/acquisition/requests', { signal });
}
export function submitMusicRequest(input: WantedInput) {
	return request<MusicRequest>('/api/v1/acquisition/requests', { method: 'POST', body: input });
}
export function reviewMusicRequest(id: string, decision: 'approve' | 'reject') {
	return request<MusicRequest>('/api/v1/acquisition/requests/' + encodeURIComponent(id), {
		method: 'PUT',
		body: { decision }
	});
}
export function listWanted(
	options: { limit?: number; eachStatus?: boolean; signal?: AbortSignal } = {}
): Promise<{ wanted: Wanted[]; paused?: boolean }> {
	const params = new URLSearchParams();
	if (options.limit) params.set('limit', String(options.limit));
	if (options.eachStatus) params.set('each', 'status');
	const query = params.toString();
	return request<{ wanted: Wanted[] }>(`/api/v1/acquisition/wanted${query ? `?${query}` : ''}`, {
		signal: options.signal
	});
}

// A small compatibility projection for catalogue badges, not a download record.
export async function listAcquisitionBadges(
	admin: boolean,
	signal?: AbortSignal
): Promise<{ wanted: Wanted[] }> {
	if (admin) return listWanted({ limit: 200, signal });
	const { requests } = await listMusicRequests(signal);
	return {
		wanted: (requests ?? [])
			.filter((item) => item.status !== 'rejected')
			.map(
				(item) =>
					({
						id: item.id,
						title: item.title ?? '',
						artist: item.artist ?? '',
						album: item.album ?? '',
						state: 'queued'
					}) as Wanted
			)
	};
}
export function getWantedDetail(id: string, signal?: AbortSignal): Promise<WantedDetail> {
	return request<WantedDetail>(`/api/v1/acquisition/wanted/${encodeURIComponent(id)}`, {
		signal
	});
}

export function cancelWanted(id: string): Promise<Wanted> {
	return request<Wanted>(`/api/v1/acquisition/wanted/${encodeURIComponent(id)}/cancel`, {
		method: 'POST'
	});
}

export function retryWanted(id: string): Promise<Wanted> {
	return request<Wanted>(`/api/v1/acquisition/wanted/${encodeURIComponent(id)}/retry`, {
		method: 'POST'
	});
}

export function deleteWanted(id: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/acquisition/wanted/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
}

export function clearWantedHistory(
	state: 'ready' | 'failed' | 'cancelled'
): Promise<{ removed: number }> {
	return request<{ removed: number }>(`/api/v1/acquisition/wanted?state=${state}`, {
		method: 'DELETE'
	});
}

export function setQueuePaused(paused: boolean): Promise<{ paused: boolean }> {
	return request<{ paused: boolean }>('/api/v1/acquisition/queue', {
		method: 'PUT',
		body: { paused }
	});
}

export const acquisitionEventsUrl = '/api/v1/acquisition/events';

export interface InstalledToolVersion {
	version: string;
	asset: string;
	source_url: string;
	sha256: string;
	size: number;
	installed_at: string;
	active: boolean;
	pinned: boolean;
}

export interface ToolInfo {
	name: string;
	display_name: string;
	description: string;
	managed: boolean;
	active_version?: string;
	active_source: 'managed' | 'system' | 'missing';
	pinned_version?: string;
	previous_version?: string;
	recommended_version?: string;
	latest_version?: string;
	latest_checked_at?: string;
	system_path?: string;
	installed: InstalledToolVersion[];
	binary_name?: string;
	repository?: string;
}

export interface ToolStatus {
	tools: ToolInfo[];
}

export interface ToolDiagnostic {
	tool: string;
	ok: boolean;
	version?: string;
	path?: string;
	source: 'managed' | 'system' | 'missing';
	error?: string;
}

export interface ToolDoctorReport {
	checked_at: string;
	ok: boolean;
	tools: ToolDiagnostic[];
}

export function getTools(signal?: AbortSignal): Promise<ToolStatus> {
	return request<ToolStatus>('/api/v1/tools', { signal });
}

export function getToolsDoctor(signal?: AbortSignal): Promise<ToolDoctorReport> {
	return request<ToolDoctorReport>('/api/v1/tools/doctor', { signal });
}

export function checkToolUpdates(): Promise<ToolStatus> {
	return request<ToolStatus>('/api/v1/tools/check', { method: 'POST' });
}

export function getToolAutoUpdate(signal?: AbortSignal): Promise<{ enabled: boolean }> {
	return request<{ enabled: boolean }>('/api/v1/tools/auto-update', { signal });
}

export function setToolAutoUpdate(enabled: boolean): Promise<{ enabled: boolean }> {
	return request<{ enabled: boolean }>('/api/v1/tools/auto-update', {
		method: 'PUT',
		body: { enabled }
	});
}

export function installTool(name: string, version: string, activate = true): Promise<ToolStatus> {
	return request<ToolStatus>(`/api/v1/tools/${encodeURIComponent(name)}/install`, {
		method: 'POST',
		body: { version, activate }
	});
}

export function activateTool(name: string, version: string): Promise<ToolStatus> {
	return request<ToolStatus>(`/api/v1/tools/${encodeURIComponent(name)}/activate`, {
		method: 'POST',
		body: { version }
	});
}

export function pinTool(name: string, version: string): Promise<ToolStatus> {
	return request<ToolStatus>(`/api/v1/tools/${encodeURIComponent(name)}/pin`, {
		method: 'POST',
		body: { version }
	});
}

export function unpinTool(name: string): Promise<ToolStatus> {
	return request<ToolStatus>(`/api/v1/tools/${encodeURIComponent(name)}/unpin`, { method: 'POST' });
}

export function rollbackTool(name: string): Promise<ToolStatus> {
	return request<ToolStatus>(`/api/v1/tools/${encodeURIComponent(name)}/rollback`, {
		method: 'POST'
	});
}

export type PodcastEpisodeState =
	'new' | 'queued' | 'downloading' | 'importing' | 'ready' | 'failed';

export interface Podcast {
	id: string;
	feed_url: string;
	title: string;
	author: string;
	description: string;
	site_url: string;
	image_url: string;
	last_checked_at?: string;
	last_error?: string;
	auto_download: boolean;
	episode_count: number;
	ready_count: number;
	created_at: string;
	updated_at: string;
}

export interface PodcastEpisode {
	id: string;
	podcast_id: string;
	guid: string;
	title: string;
	description: string;
	enclosure_url: string;
	mime_type: string;
	duration_ms: number;
	published_at?: string;
	state: PodcastEpisodeState;
	progress: number;
	error?: string;
	attempts: number;
	track_id?: string;
	created_at: string;
	updated_at: string;
}

export interface PodcastDetail extends Podcast {
	episodes: PodcastEpisode[];
}

export interface HomePodcastEpisode {
	id: string;
	podcast_id: string;
	title: string;
	track_id: string;
	duration_ms: number;
	published_at?: string;
	podcast_title?: string;
	image_url?: string;
	position_ms?: number;
}

export function getHomePodcasts(signal?: AbortSignal): Promise<{
	podcasts: Podcast[];
	ready_episodes: Record<string, HomePodcastEpisode>;
	/** The latest downloaded ones this listener has not started. */
	new_episodes: HomePodcastEpisode[];
	/** The unfinished one heard last. */
	started_episode?: HomePodcastEpisode;
}> {
	return request('/api/v1/podcasts?inicio=1', { signal });
}

export interface PodcastSearchResult {
	id: number;
	title: string;
	author: string;
	feed_url: string;
	artwork_url?: string;
	genre?: string;
	episode_count?: number;
}

export function searchPodcasts(
	q: string,
	signal?: AbortSignal
): Promise<{ results: PodcastSearchResult[] }> {
	return request<{ results: PodcastSearchResult[] }>(
		`/api/v1/podcasts/search?q=${encodeURIComponent(q)}`,
		{ signal }
	);
}

export function getPodcasts(signal?: AbortSignal): Promise<{ podcasts: Podcast[] }> {
	return request<{ podcasts: Podcast[] }>('/api/v1/podcasts', { signal });
}

export function createPodcast(feedUrl: string): Promise<PodcastDetail> {
	return request<PodcastDetail>('/api/v1/podcasts', {
		method: 'POST',
		body: { feed_url: feedUrl }
	});
}

export function getPodcast(id: string, signal?: AbortSignal): Promise<PodcastDetail> {
	return request<PodcastDetail>(`/api/v1/podcasts/${encodeURIComponent(id)}`, { signal });
}

export function refreshPodcast(id: string): Promise<PodcastDetail> {
	return request<PodcastDetail>(`/api/v1/podcasts/${encodeURIComponent(id)}/refresh`, {
		method: 'POST'
	});
}

export function setPodcastAutoDownload(id: string, enabled: boolean): Promise<PodcastDetail> {
	return request<PodcastDetail>(`/api/v1/podcasts/${encodeURIComponent(id)}/auto-download`, {
		method: 'PUT',
		body: { enabled }
	});
}

export function deletePodcast(id: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/podcasts/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
}

export function downloadPodcastEpisode(id: string): Promise<PodcastEpisode> {
	return request<PodcastEpisode>(`/api/v1/podcasts/episodes/${encodeURIComponent(id)}/download`, {
		method: 'POST'
	});
}

export interface Playlist {
	/** Up to four tracks of different albums whose covers stand for the list. */
	cover_track_ids?: string[];
	id: string;
	name: string;
	description: string;
	track_count: number;
	duration_ms: number;
	created_at: string;
	updated_at: string;
}

export interface PlaylistEntry {
	entry_id: number;
	track: Track;
}

export interface PlaylistDetail extends Playlist {
	entries: PlaylistEntry[];
}

export interface Starred {
	tracks: Track[];
	albums: Album[];
	artists: Artist[];
}

export interface HistoryEntry {
	id: number;
	track: Track;
	played_at: string;
}

export type StarKind = 'track' | 'album' | 'artist';

export function getPlaylists(signal?: AbortSignal): Promise<{ playlists: Playlist[] }> {
	return request<{ playlists: Playlist[] }>('/api/v1/playlists', { signal });
}

export function createPlaylist(
	name: string,
	description = '',
	trackIds: string[] = []
): Promise<PlaylistDetail> {
	return request<PlaylistDetail>('/api/v1/playlists', {
		method: 'POST',
		body: { name, description, track_ids: trackIds }
	});
}

export function getPlaylist(id: string, signal?: AbortSignal): Promise<PlaylistDetail> {
	return request<PlaylistDetail>(`/api/v1/playlists/${encodeURIComponent(id)}`, { signal });
}

export function updatePlaylist(
	id: string,
	name: string,
	description = ''
): Promise<PlaylistDetail> {
	return request<PlaylistDetail>(`/api/v1/playlists/${encodeURIComponent(id)}`, {
		method: 'PUT',
		body: { name, description }
	});
}

export function deletePlaylist(id: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/playlists/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
}

export function addPlaylistTracks(id: string, trackIds: string[]): Promise<PlaylistDetail> {
	return request<PlaylistDetail>(`/api/v1/playlists/${encodeURIComponent(id)}/tracks`, {
		method: 'POST',
		body: { track_ids: trackIds }
	});
}

export function removePlaylistEntry(id: string, entryId: number): Promise<PlaylistDetail> {
	return request<PlaylistDetail>(`/api/v1/playlists/${encodeURIComponent(id)}/entries/${entryId}`, {
		method: 'DELETE'
	});
}

export function replacePlaylistTracks(id: string, trackIds: string[]): Promise<PlaylistDetail> {
	return request<PlaylistDetail>(`/api/v1/playlists/${encodeURIComponent(id)}/tracks`, {
		method: 'PUT',
		body: { track_ids: trackIds }
	});
}

export function getStarred(signal?: AbortSignal): Promise<Starred> {
	return request<Starred>('/api/v1/library/starred', { signal });
}

export function setStarred(
	kind: StarKind,
	id: string,
	starred: boolean
): Promise<{ starred: boolean }> {
	return request<{ starred: boolean }>(
		`/api/v1/library/starred/${encodeURIComponent(kind)}/${encodeURIComponent(id)}`,
		{ method: starred ? 'PUT' : 'DELETE' }
	);
}

export function getHistory(
	limit = 50,
	signal?: AbortSignal
): Promise<{ history: HistoryEntry[]; qualified_events?: boolean }> {
	return request<{ history: HistoryEntry[]; qualified_events?: boolean }>(
		`/api/v1/library/history?limit=${limit}`,
		{ signal }
	);
}

export function recordListen(trackId: string): Promise<{ recorded: boolean }> {
	return request<{ recorded: boolean }>(
		`/api/v1/library/tracks/${encodeURIComponent(trackId)}/played`,
		{ method: 'POST' }
	);
}

export interface QualifiedListen {
	account_id: string;
	instance_id: string;
	track_id: string;
	event_id: string;
	played_ms: number;
	occurred_at: string;
}

export function recordQualifiedListen(
	event: QualifiedListen,
	signal?: AbortSignal
): Promise<{ recorded: boolean }> {
	return request<{ recorded: boolean }>('/api/v1/library/history', {
		method: 'POST',
		body: event,
		signal
	});
}

export function clearHistory(): Promise<{ cleared: number }> {
	return request<{ cleared: number }>('/api/v1/library/history', { method: 'DELETE' });
}

export interface Backup {
	name: string;
	size_bytes: number;
	modified_at: string;
	sha256: string;
}

export interface StorageReport {
	generated_at: string;
	library_tracks: number;
	library_albums: number;
	library_artists: number;
	missing_tracks: number;
	library_bytes: number;
	database_bytes: number;
	wal_bytes: number;
	shm_bytes: number;
	tools_bytes: number;
	backups_bytes: number;
	staging_bytes: number;
	covers_bytes: number;
	pending_restore?: string;
	backup_count: number;
	free_bytes: number;
	folders?: { path: string; bytes: number }[];
	backups: Backup[];
}

export function getStorageReport(signal?: AbortSignal): Promise<StorageReport> {
	return request<StorageReport>('/api/v1/maintenance/storage', { signal });
}

export function getBackupSchedule(signal?: AbortSignal): Promise<{ interval_hours: number }> {
	return request<{ interval_hours: number }>('/api/v1/maintenance/backup-schedule', { signal });
}

export function setBackupSchedule(intervalHours: number): Promise<{ interval_hours: number }> {
	return request<{ interval_hours: number }>('/api/v1/maintenance/backup-schedule', {
		method: 'PUT',
		body: { interval_hours: intervalHours }
	});
}

export interface BackupVerification {
	name: string;
	integrity_ok: boolean;
	detail?: string;
	schema_version: number;
	sha256: string;
}

export function verifyBackup(name: string): Promise<BackupVerification> {
	return request<BackupVerification>(
		`/api/v1/maintenance/backups/${encodeURIComponent(name)}/verify`
	);
}

export function scheduleRestore(name: string): Promise<{ scheduled: boolean; backup: string }> {
	return request<{ scheduled: boolean; backup: string }>(
		`/api/v1/maintenance/backups/${encodeURIComponent(name)}/restore`,
		{ method: 'POST', body: { confirm: true } }
	);
}

export function cancelPendingRestore(): Promise<{ cancelled: boolean }> {
	return request<{ cancelled: boolean }>('/api/v1/maintenance/restore-pending', {
		method: 'DELETE'
	});
}

export function clearCoverCache(): Promise<{ removed_bytes: number }> {
	return request<{ removed_bytes: number }>('/api/v1/maintenance/covers/clear', {
		method: 'POST'
	});
}

export interface CoverRepair {
	running: boolean;
	total: number;
	done: number;
	repaired: number;
	failed: number;
	/** Songs that went back to the album of their record. */
	joined: number;
}

export function getCoverRepair(): Promise<CoverRepair> {
	return request<CoverRepair>('/api/v1/maintenance/covers/repair');
}

export function startCoverRepair(): Promise<CoverRepair> {
	return request<CoverRepair>('/api/v1/maintenance/covers/repair', { method: 'POST' });
}

export function createBackup(): Promise<Backup> {
	return request<Backup>('/api/v1/maintenance/backups', { method: 'POST' });
}

export function deleteBackup(name: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/maintenance/backups/${encodeURIComponent(name)}`, {
		method: 'DELETE'
	});
}

export function backupDownloadUrl(name: string): string {
	return `/api/v1/maintenance/backups/${encodeURIComponent(name)}/download`;
}

export function optimizeDatabase(): Promise<{ ok: boolean }> {
	return request<{ ok: boolean }>('/api/v1/maintenance/optimize', { method: 'POST' });
}

export interface AuthUser {
	id: string;
	username: string;
	role: 'admin' | 'listener';
	totp_enabled: boolean;
	created_at: string;
}

export interface AuthStatus {
	setup_required: boolean;
	setup_code_required?: boolean;
	authenticated: boolean;
	instance_id?: string;
	passkey_origin?: string;
	user?: AuthUser;
}

export interface APIToken {
	scope?: 'media' | 'legacy';
	expires_at?: string;
	id: string;
	label: string;
	created_at: string;
	last_used_at?: string;
}

export interface BrowserSession {
	id: string;
	created_at: string;
	expires_at: string;
	current: boolean;
}

export interface IssuedAPIToken {
	token: string;
	token_info: APIToken;
}

export function getAuthStatus(signal?: AbortSignal): Promise<AuthStatus> {
	return request<AuthStatus>('/api/v1/auth/status', { signal });
}

const avatarEndpoint = '/api/v1/auth/avatar';

async function responseError(response: Response): Promise<ApiError> {
	const payload = (await response.json().catch(() => null)) as ErrorEnvelope | null;
	return new ApiError(
		response.status,
		payload?.error?.code ?? 'http_error',
		payload?.error?.message ?? ''
	);
}

export async function getAvatar(signal?: AbortSignal): Promise<Blob | null> {
	const response = await fetch(avatarEndpoint, { signal, cache: 'no-store' });
	if (response.status === 404) return null;
	if (!response.ok) throw await responseError(response);
	return response.blob();
}

export async function saveAvatar(file: File, signal?: AbortSignal): Promise<void> {
	const response = await fetch(avatarEndpoint, {
		method: 'PUT',
		headers: { 'Content-Type': file.type },
		body: file,
		signal
	});
	if (!response.ok) throw await responseError(response);
}

export async function removeAvatar(signal?: AbortSignal): Promise<void> {
	const response = await fetch(avatarEndpoint, { method: 'DELETE', signal });
	if (!response.ok) throw await responseError(response);
}

export function setupAdmin(
	username: string,
	password: string,
	setupCode?: string
): Promise<{ user: AuthUser }> {
	return request<{ user: AuthUser }>('/api/v1/auth/setup', {
		method: 'POST',
		body: { username, password, ...(setupCode ? { setup_code: setupCode } : {}) }
	});
}

export function login(
	username: string,
	password: string,
	totpCode?: string
): Promise<{ user: AuthUser }> {
	return request<{ user: AuthUser }>('/api/v1/auth/login', {
		method: 'POST',
		body: { username, password, totp_code: totpCode }
	});
}

export function logout(): Promise<{ ok: boolean }> {
	return request<{ ok: boolean }>('/api/v1/auth/logout', { method: 'POST' });
}

export function totpSetup(): Promise<{ secret: string; otpauth_uri: string }> {
	return request<{ secret: string; otpauth_uri: string }>('/api/v1/auth/totp/setup', {
		method: 'POST'
	});
}

export function totpConfirm(code: string): Promise<{ enabled: boolean }> {
	return request<{ enabled: boolean }>('/api/v1/auth/totp/confirm', {
		method: 'POST',
		body: { code }
	});
}

export function totpDisable(password: string): Promise<{ enabled: boolean }> {
	return request<{ enabled: boolean }>('/api/v1/auth/totp/disable', {
		method: 'POST',
		// A wrong password must show an error, not send the user to the sign-in page.
		showReauthenticationError: true,
		body: { password }
	});
}

export function changePassword(
	currentPassword: string,
	newPassword: string
): Promise<{ ok: boolean }> {
	return request<{ ok: boolean }>('/api/v1/auth/password', {
		method: 'POST',
		body: { current_password: currentPassword, new_password: newPassword }
	});
}

export function getBrowserSessions(signal?: AbortSignal): Promise<{ sessions: BrowserSession[] }> {
	return request<{ sessions: BrowserSession[] }>('/api/v1/auth/sessions', { signal });
}

export function closeBrowserSession(id: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/auth/sessions/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
}

export function revokeOtherSessions(): Promise<{ revoked: number }> {
	return request<{ revoked: number }>('/api/v1/auth/sessions/revoke-others', { method: 'POST' });
}

export function getAPITokens(signal?: AbortSignal): Promise<{ tokens: APIToken[] }> {
	return request<{ tokens: APIToken[] }>('/api/v1/auth/tokens', { signal });
}

interface CredentialReauthentication {
	label: string;
	password: string;
	totp_code?: string;
}

export interface SubsonicCredential {
	id: string;
	username: string;
	label: string;
	created_at: string;
}

export function createAPIToken(
	input: CredentialReauthentication & { expires_in_days?: number }
): Promise<IssuedAPIToken> {
	return request<IssuedAPIToken>('/api/v1/auth/tokens', {
		method: 'POST',
		showReauthenticationError: true,
		cache: 'no-store',
		body: { ...input, scope: 'media' }
	});
}

export function getSubsonicCredentials(
	signal?: AbortSignal
): Promise<{ credentials: SubsonicCredential[] }> {
	return request<{ credentials: SubsonicCredential[] }>('/api/v1/auth/subsonic-credentials', {
		cache: 'no-store',
		signal
	});
}

export function createSubsonicCredential(
	input: CredentialReauthentication
): Promise<{ credential: SubsonicCredential; password: string }> {
	return request<{ credential: SubsonicCredential; password: string }>(
		'/api/v1/auth/subsonic-credentials',
		{
			method: 'POST',
			showReauthenticationError: true,
			cache: 'no-store',
			body: input
		}
	);
}

export function deleteSubsonicCredential(id: string): Promise<unknown> {
	return request(`/api/v1/auth/subsonic-credentials/${encodeURIComponent(id)}`, {
		method: 'DELETE',
		cache: 'no-store'
	});
}

export function deleteAPIToken(id: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/auth/tokens/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
}

export function getUsers(signal?: AbortSignal): Promise<{ users: AuthUser[] }> {
	return request<{ users: AuthUser[] }>('/api/v1/users', { signal });
}

export function createUser(
	username: string,
	password: string,
	role: 'admin' | 'listener'
): Promise<AuthUser> {
	return request<AuthUser>('/api/v1/users', {
		method: 'POST',
		body: { username, password, role }
	});
}

export function updateUser(
	id: string,
	username: string,
	role: 'admin' | 'listener'
): Promise<AuthUser> {
	return request<AuthUser>(`/api/v1/users/${encodeURIComponent(id)}`, {
		method: 'PUT',
		body: { username, role }
	});
}

export function deleteUser(id: string): Promise<{ deleted: boolean }> {
	return request<{ deleted: boolean }>(`/api/v1/users/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
}

export interface UpdateStatus {
	configured: boolean;
	/** The server can replace its own program and restart. */
	can_install?: boolean;
	/** The server runs from its own files, not from a container image. */
	can_stage: boolean;
	queued_version?: string;
	/** What an update underway is doing. */
	step?: string;
	current: string;
	version?: string;
	notes?: string;
	release_url?: string;
	/** Offer betas as well as stable versions. */
	betas: boolean;
	/** When the last check that got an answer ended. */
	checked_at?: string;
	/** The system installer has to run once before this version can be applied. */
	launcher_outdated?: boolean;
}

export function setUpdateBetas(enabled: boolean, signal?: AbortSignal): Promise<UpdateStatus> {
	return request<UpdateStatus>('/api/v1/settings/updates/betas', {
		method: 'PUT',
		body: { enabled },
		signal
	});
}

export function getUpdateStatus(signal?: AbortSignal): Promise<UpdateStatus> {
	return request<UpdateStatus>('/api/v1/settings/updates', { signal });
}

export function runReleaseUpdate(stage: boolean, signal?: AbortSignal): Promise<UpdateStatus> {
	return request<UpdateStatus>(`/api/v1/settings/updates/${stage ? 'stage' : 'check'}`, {
		method: 'POST',
		body: {},
		signal
	});
}

export function installRelease(version: string, signal?: AbortSignal): Promise<UpdateStatus> {
	return request<UpdateStatus>('/api/v1/settings/updates/apply', {
		method: 'POST',
		body: { version },
		signal
	});
}
