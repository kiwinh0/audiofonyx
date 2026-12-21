package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	musicBrainzBaseURL = "https://musicbrainz.org/ws/2"
	coverArtBaseURL    = "https://coverartarchive.org"
)

// MusicBrainz is the canonical identity source: artists, typed release groups,
// releases and recordings. It is read-only, requires a descriptive User-Agent
// and asks clients to keep to roughly one request per second.
type MusicBrainz struct {
	provider *providerHTTP
}

func NewMusicBrainz() *MusicBrainz {
	return NewMusicBrainzWithCache(nil)
}

func NewMusicBrainzWithCache(cache *ResponseCache) *MusicBrainz {
	return newMusicBrainzWithCache(musicBrainzBaseURL, &http.Client{Timeout: 25 * time.Second}, cache)
}

func newMusicBrainzWithCache(baseURL string, client *http.Client, cache *ResponseCache) *MusicBrainz {
	return &MusicBrainz{provider: newProviderHTTP("MusicBrainz", baseURL,
		"Audiofonyx/0.1 ( https://github.com/kiwinho/audiofonyx )", client, cache, 1050*time.Millisecond)}
}

type MBArtist struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Disambiguation string `json:"disambiguation,omitempty"`
	Type           string `json:"type,omitempty"`
	Country        string `json:"country,omitempty"`
	Begin          string `json:"begin,omitempty"`
	End            string `json:"end,omitempty"`
	Score          int    `json:"score,omitempty"`
}

type MBReleaseGroup struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	PrimaryType      string   `json:"primary_type"`
	SecondaryTypes   []string `json:"secondary_types,omitempty"`
	FirstReleaseDate string   `json:"first_release_date,omitempty"`
	Year             string   `json:"year,omitempty"`
	Disambiguation   string   `json:"disambiguation,omitempty"`
	ArtistCredit     string   `json:"artist_credit,omitempty"`
	CoverURL         string   `json:"cover_url,omitempty"`
}

type MBRecording struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	LengthMs         int64  `json:"length_ms,omitempty"`
	ArtistCredit     string `json:"artist_credit,omitempty"`
	FirstReleaseDate string `json:"first_release_date,omitempty"`
	Score            int    `json:"score,omitempty"`
}

type MBRelease struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Date         string `json:"date,omitempty"`
	Country      string `json:"country,omitempty"`
	Status       string `json:"status,omitempty"`
	Quality      string `json:"quality,omitempty"`
	ArtistCredit string `json:"artist_credit,omitempty"`
	TrackCount   int    `json:"track_count"`
	MediaFormat  string `json:"media_format,omitempty"`
	CoverURL     string `json:"cover_url,omitempty"`
}

type MBTrack struct {
	Position     int    `json:"position"`
	Number       string `json:"number,omitempty"`
	Title        string `json:"title"`
	RecordingID  string `json:"recording_id,omitempty"`
	LengthMs     int64  `json:"length_ms,omitempty"`
	ArtistCredit string `json:"artist_credit,omitempty"`
}

type MBReleaseGroupDetail struct {
	MBReleaseGroup
	Releases []MBRelease `json:"releases"`
}

type MBReleaseDetail struct {
	MBRelease
	Tracks []MBTrack `json:"tracks"`
	Genres []string  `json:"genres,omitempty"`
	Labels []string  `json:"labels,omitempty"`
}

type MBSearchResults struct {
	Query         string           `json:"query"`
	Artists       []MBArtist       `json:"artists"`
	ReleaseGroups []MBReleaseGroup `json:"release_groups"`
	Recordings    []MBRecording    `json:"recordings"`
}

type MBArtistDetail struct {
	MBArtist
	ReleaseGroups []MBReleaseGroup `json:"release_groups"`
}

type mbCredit struct {
	Name       string        `json:"name"`
	JoinPhrase string        `json:"joinphrase"`
	Artist     *mbArtistJSON `json:"artist"`
}

type mbArtistJSON struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Disambiguation string `json:"disambiguation"`
	Type           string `json:"type"`
	Country        string `json:"country"`
	Score          int    `json:"score"`
	LifeSpan       struct {
		Begin string `json:"begin"`
		End   string `json:"end"`
	} `json:"life-span"`
}

type mbReleaseGroupJSON struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	PrimaryType      string     `json:"primary-type"`
	SecondaryTypes   []string   `json:"secondary-types"`
	FirstReleaseDate string     `json:"first-release-date"`
	Disambiguation   string     `json:"disambiguation"`
	ArtistCredit     []mbCredit `json:"artist-credit"`
}

type mbReleaseJSON struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Date           string     `json:"date"`
	Country        string     `json:"country"`
	Status         string     `json:"status"`
	Quality        string     `json:"quality"`
	Disambiguation string     `json:"disambiguation"`
	ArtistCredit   []mbCredit `json:"artist-credit"`
	ReleaseGroup   *struct {
		ID string `json:"id"`
	} `json:"release-group"`
	Media []struct {
		Format     string        `json:"format"`
		TrackCount int           `json:"track-count"`
		Tracks     []mbTrackJSON `json:"tracks"`
	} `json:"media"`
	LabelInfo []struct {
		Label         *struct{ Name string } `json:"label"`
		CatalogNumber string                 `json:"catalog-number"`
	} `json:"label-info"`
	Genres []struct {
		Name string `json:"name"`
	} `json:"genres"`
}

type mbTrackJSON struct {
	Position  int    `json:"position"`
	Number    string `json:"number"`
	Title     string `json:"title"`
	Length    int64  `json:"length"`
	Recording *struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Length int64  `json:"length"`
	} `json:"recording"`
	ArtistCredit []mbCredit `json:"artist-credit"`
}

type mbRecordingJSON struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Length           int64      `json:"length"`
	Score            int        `json:"score"`
	FirstReleaseDate string     `json:"first-release-date"`
	ArtistCredit     []mbCredit `json:"artist-credit"`
}

func creditName(credits []mbCredit) string {
	var builder strings.Builder
	for _, credit := range credits {
		name := strings.TrimSpace(credit.Name)
		if name == "" && credit.Artist != nil {
			name = strings.TrimSpace(credit.Artist.Name)
		}
		builder.WriteString(name)
		if phrase := strings.TrimSpace(credit.JoinPhrase); phrase != "" {
			builder.WriteString(phrase)
		}
	}
	return strings.TrimSpace(builder.String())
}

func mapMBArtist(raw mbArtistJSON) MBArtist {
	return MBArtist{
		ID: raw.ID, Name: raw.Name, Disambiguation: raw.Disambiguation,
		Type: raw.Type, Country: raw.Country, Begin: raw.LifeSpan.Begin,
		End: raw.LifeSpan.End, Score: raw.Score,
	}
}

func mapMBReleaseGroup(raw mbReleaseGroupJSON) MBReleaseGroup {
	group := MBReleaseGroup{
		ID: raw.ID, Title: raw.Title, PrimaryType: raw.PrimaryType,
		SecondaryTypes: raw.SecondaryTypes, FirstReleaseDate: raw.FirstReleaseDate,
		Disambiguation: raw.Disambiguation, ArtistCredit: creditName(raw.ArtistCredit),
	}
	if len(raw.FirstReleaseDate) >= 4 {
		group.Year = raw.FirstReleaseDate[:4]
	}
	if raw.ID != "" {
		group.CoverURL = coverArtBaseURL + "/release-group/" + raw.ID + "/front-500"
	}
	return group
}

func mapMBRecording(raw mbRecordingJSON) MBRecording {
	return MBRecording{
		ID: raw.ID, Title: raw.Title, LengthMs: raw.Length,
		ArtistCredit:     creditName(raw.ArtistCredit),
		FirstReleaseDate: raw.FirstReleaseDate, Score: raw.Score,
	}
}

func mapMBRelease(raw mbReleaseJSON) MBRelease {
	release := MBRelease{
		ID: raw.ID, Title: raw.Title, Date: raw.Date, Country: raw.Country,
		Status: raw.Status, Quality: raw.Quality,
		ArtistCredit: creditName(raw.ArtistCredit),
	}
	if len(raw.Media) > 0 {
		release.MediaFormat = raw.Media[0].Format
		for _, medium := range raw.Media {
			release.TrackCount += medium.TrackCount
		}
	}
	if raw.ReleaseGroup != nil && raw.ReleaseGroup.ID != "" {
		release.CoverURL = coverArtBaseURL + "/release-group/" + raw.ReleaseGroup.ID + "/front-500"
	}
	return release
}

func (c *MusicBrainz) getJSON(ctx context.Context, path string, out any) error {
	body, err := c.getBody(ctx, path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode MusicBrainz response: %w", err)
	}
	return nil
}

func (c *MusicBrainz) getBody(ctx context.Context, path string) ([]byte, error) {
	ttl := 6 * time.Hour
	if strings.Contains(path, "query=") {
		ttl = 30 * time.Minute
	}
	return c.provider.get(ctx, path, ttl, nil)
}

func clampMBLimit(limit int) int {
	if limit <= 0 {
		return 25
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func (c *MusicBrainz) Search(ctx context.Context, query string, limit int) (MBSearchResults, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return MBSearchResults{}, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}
	limit = clampMBLimit(limit)
	params := url.Values{"query": {query}, "limit": {strconv.Itoa(limit)}, "fmt": {"json"}}
	var artists struct {
		Artists []mbArtistJSON `json:"artists"`
	}
	if err := c.getJSON(ctx, "/artist?"+params.Encode(), &artists); err != nil {
		return MBSearchResults{}, err
	}
	var groups struct {
		ReleaseGroups []mbReleaseGroupJSON `json:"release-groups"`
	}
	if err := c.getJSON(ctx, "/release-group?"+params.Encode(), &groups); err != nil {
		return MBSearchResults{}, err
	}
	var recordings struct {
		Recordings []mbRecordingJSON `json:"recordings"`
	}
	if err := c.getJSON(ctx, "/recording?"+params.Encode(), &recordings); err != nil {
		return MBSearchResults{}, err
	}
	result := MBSearchResults{Query: query, Artists: []MBArtist{}, ReleaseGroups: []MBReleaseGroup{}, Recordings: []MBRecording{}}
	for _, raw := range artists.Artists {
		result.Artists = append(result.Artists, mapMBArtist(raw))
	}
	for _, raw := range groups.ReleaseGroups {
		result.ReleaseGroups = append(result.ReleaseGroups, mapMBReleaseGroup(raw))
	}
	for _, raw := range recordings.Recordings {
		result.Recordings = append(result.Recordings, mapMBRecording(raw))
	}
	rankMBSearchResults(query, &result)
	return result, nil
}

func (c *MusicBrainz) Artist(ctx context.Context, mbid string) (MBArtist, error) {
	var raw mbArtistJSON
	if err := c.getJSON(ctx, "/artist/"+url.PathEscape(mbid)+"?fmt=json", &raw); err != nil {
		return MBArtist{}, err
	}
	return mapMBArtist(raw), nil
}

func (c *MusicBrainz) ReleaseGroup(ctx context.Context, rgid string) (MBReleaseGroup, error) {
	var raw mbReleaseGroupJSON
	if err := c.getJSON(ctx, "/release-group/"+url.PathEscape(rgid)+"?fmt=json", &raw); err != nil {
		return MBReleaseGroup{}, err
	}
	return mapMBReleaseGroup(raw), nil
}

func (c *MusicBrainz) ArtistReleaseGroups(ctx context.Context, mbid string) ([]MBReleaseGroup, error) {
	groups := []MBReleaseGroup{}
	for offset := 0; ; offset += 100 {
		var page struct {
			ReleaseGroups []mbReleaseGroupJSON `json:"release-groups"`
			Count         int                  `json:"release-group-count"`
		}
		params := url.Values{
			"artist": {mbid}, "limit": {"100"}, "offset": {strconv.Itoa(offset)},
			"fmt": {"json"}, "inc": {"artist-credits"},
		}
		if err := c.getJSON(ctx, "/release-group?"+params.Encode(), &page); err != nil {
			return nil, err
		}
		for _, raw := range page.ReleaseGroups {
			groups = append(groups, mapMBReleaseGroup(raw))
		}
		if len(page.ReleaseGroups) == 0 || len(groups) >= page.Count {
			break
		}
	}
	return groups, nil
}

func (c *MusicBrainz) ReleaseGroupReleases(ctx context.Context, rgid string) ([]MBRelease, error) {
	var page struct {
		Releases []mbReleaseJSON `json:"releases"`
	}
	params := url.Values{"release-group": {rgid}, "limit": {"100"}, "fmt": {"json"}}
	if err := c.getJSON(ctx, "/release?"+params.Encode(), &page); err != nil {
		return nil, err
	}
	releases := make([]MBRelease, 0, len(page.Releases))
	for _, raw := range page.Releases {
		releases = append(releases, mapMBRelease(raw))
	}
	return releases, nil
}

func (c *MusicBrainz) Release(ctx context.Context, mbid string) (MBReleaseDetail, error) {
	var raw mbReleaseJSON
	params := url.Values{"fmt": {"json"}, "inc": {"recordings+artist-credits+labels+genres"}}
	if err := c.getJSON(ctx, "/release/"+url.PathEscape(mbid)+"?"+params.Encode(), &raw); err != nil {
		return MBReleaseDetail{}, err
	}
	detail := MBReleaseDetail{MBRelease: mapMBRelease(raw), Tracks: []MBTrack{}, Genres: []string{}, Labels: []string{}}
	for _, medium := range raw.Media {
		for _, track := range medium.Tracks {
			mapped := MBTrack{
				Position: track.Position, Number: track.Number, Title: track.Title,
				LengthMs: track.Length, ArtistCredit: creditName(track.ArtistCredit),
			}
			if track.Recording != nil {
				mapped.RecordingID = track.Recording.ID
				if mapped.LengthMs == 0 {
					mapped.LengthMs = track.Recording.Length
				}
			}
			detail.Tracks = append(detail.Tracks, mapped)
		}
	}
	for _, genre := range raw.Genres {
		detail.Genres = append(detail.Genres, genre.Name)
	}
	for _, info := range raw.LabelInfo {
		if info.Label != nil && strings.TrimSpace(info.Label.Name) != "" {
			detail.Labels = append(detail.Labels, strings.TrimSpace(info.Label.Name))
		}
	}
	return detail, nil
}
