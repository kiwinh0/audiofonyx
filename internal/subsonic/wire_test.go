package subsonic

import (
	"context"
	"encoding/hex"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/podcast"
)

type xmlEnvelope struct {
	XMLName      xml.Name
	Status       string `xml:"status,attr"`
	OpenSubsonic bool   `xml:"openSubsonic,attr"`
	Error        struct {
		Code int `xml:"code,attr"`
	} `xml:"error"`
	Album struct {
		ID    string `xml:"id,attr"`
		Songs []struct {
			Title string `xml:"title,attr"`
		} `xml:"song"`
	} `xml:"album"`
	Genres []struct {
		Name  string `xml:",chardata"`
		Count int    `xml:"songCount,attr"`
	} `xml:"genres>genre"`
	Episodes []struct {
		Title    string `xml:"title,attr"`
		StreamID string `xml:"streamId,attr"`
		Status   string `xml:"status,attr"`
	} `xml:"newestPodcasts>episode"`
	Lyrics []struct {
		Synced bool `xml:"synced,attr"`
		Lines  []struct {
			Start int64  `xml:"start,attr"`
			Value string `xml:",chardata"`
		} `xml:"line"`
	} `xml:"lyricsList>structuredLyrics"`
}

func decodeXML(t *testing.T, rec *httptest.ResponseRecorder, status string) xmlEnvelope {
	t.Helper()
	var response xmlEnvelope
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" ||
		!strings.HasPrefix(rec.Header().Get("Content-Type"), "application/xml") {
		t.Fatalf("bad XML response: %d %v %s", rec.Code, rec.Header(), rec.Body.String())
	}
	if err := xml.Unmarshal(rec.Body.Bytes(), &response); err != nil ||
		response.XMLName != (xml.Name{Space: subsonicNamespace, Local: "subsonic-response"}) ||
		response.Status != status || !response.OpenSubsonic {
		t.Fatalf("invalid XML envelope: %+v %v %s", response, err, rec.Body.String())
	}
	return response
}

func TestProtocolXMLDefaultAndExplicit(t *testing.T) {
	h, album, track := newTestHandler(t)
	query := authQuery()
	query.Del("f")
	call := func(endpoint string, status string) xmlEnvelope {
		t.Helper()
		return decodeXML(t, doRequest(t, h, http.MethodGet, "/rest/"+endpoint+"?"+query.Encode(), nil), status)
	}
	query.Set("id", album)
	response := call("getAlbum.view", "ok")
	if response.Album.ID != album || len(response.Album.Songs) != 2 || response.Album.Songs[0].Title != "Alpha" {
		t.Fatalf("unexpected album: %+v", response.Album)
	}
	query.Set("f", "xml")
	response = call("getGenres.view", "ok")
	if len(response.Genres) != 2 || response.Genres[0].Name == "" || response.Genres[0].Count != 1 {
		t.Fatalf("genre mixed content not decoded: %+v", response.Genres)
	}
	for _, endpoint := range []string{"ping", "getMusicFolders", "getArtists", "getIndexes", "getAlbumList", "getAlbumList2", "getPlaylists", "getStarred2", "getRandomSongs"} {
		query.Set("type", "alphabeticalByName")
		call(endpoint+".view", "ok")
	}
	query.Set("query", "alpha")
	for _, endpoint := range []string{"search", "search2", "search3"} {
		call(endpoint+".view", "ok")
	}
	query.Set("id", track)
	call("getSong.view", "ok")
	query.Set("f", "invalid")
	if e := call("ping", "failed").Error; e.Code != 0 {
		t.Fatalf("format error code %d", e.Code)
	}
	query.Set("f", "xml")
	query.Set("t", "wrong")
	if e := call("ping", "failed").Error; e.Code != 40 {
		t.Fatalf("auth error code %d", e.Code)
	}
}

func TestOriginalDownloadRangeAndAuthentication(t *testing.T) {
	h, _, track := newTestHandler(t)
	query := authQuery()
	query.Del("f")
	query.Set("id", track)
	target := "/rest/download.view?" + query.Encode()
	rec := doRequest(t, h, http.MethodGet, target, map[string]string{"Range": "bytes=4-"})
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "audio" ||
		rec.Header().Get("Content-Range") != "bytes 4-8/9" ||
		!strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment;") {
		t.Fatalf("original download %d %v %q", rec.Code, rec.Header(), rec.Body.String())
	}
	query.Set("t", hex.EncodeToString([]byte("invalid")))
	if e := decodeXML(t, doRequest(t, h, http.MethodGet, "/rest/download.view?"+query.Encode(), nil), "failed").Error; e.Code != 40 {
		t.Fatalf("unauthenticated download error %d", e.Code)
	}
}

func TestReadOnlyRSSAndLyrics(t *testing.T) {
	h, _, track, db := newTestHandlerWithDB(t)
	ctx := context.Background()
	store := podcast.NewStore(db.DB)
	feed, err := podcast.ParseFeed([]byte(`<rss version="2.0"><channel><title>Fixture &amp; Show</title>
<item><title>Ready &amp; Newest</title><guid>new</guid><pubDate>Tue, 22 Dec 2026 10:00:00 GMT</pubDate><enclosure url="https://media.example.test/ready.mp3" type="audio/mpeg"/></item>
<item><title>Not downloaded</title><guid>old</guid><pubDate>Mon, 21 Dec 2026 10:00:00 GMT</pubDate><enclosure url="https://media.example.test/old.mp3" type="audio/mpeg"/></item></channel></rss>`))
	if err != nil {
		t.Fatal(err)
	}
	sub, err := store.CreateSubscription(ctx, "https://example.test/fixture.rss", feed)
	if err != nil || len(sub.Episodes) != 2 {
		t.Fatalf("fixture RSS: %+v %v", sub, err)
	}
	file, _, err := h.library.TrackFile(ctx, track)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.MarkEpisodeReady(ctx, sub.Episodes[0].ID, track, file); err != nil {
		t.Fatal(err)
	}
	h.SetReadOnlyMedia(store, nil)
	query := authQuery()
	query.Set("id", sub.ID)
	query.Set("includeEpisodes", "false")
	rec := doRequest(t, h, http.MethodGet, "/rest/getPodcasts.view?"+query.Encode(), nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `Fixture \u0026 Show`) ||
		strings.Contains(rec.Body.String(), "\"episode\"") {
		t.Fatalf("unexpected channel response: %s", rec.Body.String())
	}
	query.Set("f", "xml")
	query.Set("count", "2")
	result := decodeXML(t, doRequest(t, h, http.MethodGet, "/rest/getNewestPodcasts.view?"+query.Encode(), nil), "ok")
	if len(result.Episodes) != 2 || result.Episodes[0].Title != "Ready & Newest" ||
		result.Episodes[0].StreamID != track || result.Episodes[0].Status != "completed" ||
		result.Episodes[1].Status != "new" || result.Episodes[1].StreamID != "" {
		t.Fatalf("wrong podcast stream/status: %+v", result.Episodes)
	}
	rec = doRequest(t, h, http.MethodGet, "/rest/getOpenSubsonicExtensions.view?f=json", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"songLyrics","versions":[1]`) || strings.Contains(rec.Body.String(), "transcodeOffset") {
		t.Fatalf("wrong public extension payload: %s", rec.Body.String())
	}
	if err := h.library.SaveLyricsOverride(ctx, track, library.StoredLyrics{Synced: "[offset:50]\n[00:02.03]Alpha & beta\n[00:00.010][00:01.00]Start"}); err != nil {
		t.Fatal(err)
	}
	query.Set("id", track)
	result = decodeXML(t, doRequest(t, h, http.MethodGet, "/rest/getLyricsBySongId.view?"+query.Encode(), nil), "ok")
	if len(result.Lyrics) != 1 || !result.Lyrics[0].Synced || len(result.Lyrics[0].Lines) != 3 ||
		result.Lyrics[0].Lines[2].Start != 2080 || result.Lyrics[0].Lines[2].Value != "Alpha & beta" {
		t.Fatalf("wrong lyrics payload: %+v", result.Lyrics)
	}
}
