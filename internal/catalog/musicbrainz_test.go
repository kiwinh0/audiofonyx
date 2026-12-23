package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newMusicBrainzServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/artist", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("query") != "laufey" {
			t.Errorf("artist query = %q", r.URL.Query().Get("query"))
		}
		_, _ = w.Write([]byte(`{"artists":[{"id":"artist-1","name":"Laufey","type":"Person","country":"IS","score":100,"life-span":{"begin":"1999-04-23"}}]}`))
	})
	mux.HandleFunc("/release-group", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("query") == "laufey" {
			_, _ = w.Write([]byte(`{"release-groups":[{"id":"rg-1","title":"Bewitched","primary-type":"Album","secondary-types":[],"first-release-date":"2023-09-08","artist-credit":[{"name":"Laufey","joinphrase":""}]}]}`))
			return
		}
		if r.URL.Query().Get("artist") == "artist-1" {
			switch r.URL.Query().Get("offset") {
			case "", "0":
				_, _ = w.Write([]byte(`{"release-group-count":3,"release-groups":[{"id":"rg-1","title":"Bewitched","primary-type":"Album","secondary-types":[],"first-release-date":"2023-09-08","artist-credit":[{"name":"Laufey","joinphrase":""}]},{"id":"rg-2","title":"From The Start","primary-type":"Single","secondary-types":["Compilation"],"first-release-date":"2023-05-10","artist-credit":[{"name":"Laufey","joinphrase":""}]}]}`))
			case "100":
				_, _ = w.Write([]byte(`{"release-group-count":3,"release-groups":[{"id":"rg-3","title":"Everything I Know About Love","primary-type":"EP","secondary-types":[],"first-release-date":"2022-08-26","artist-credit":[{"name":"Laufey","joinphrase":""}]}]}`))
			default:
				t.Errorf("unexpected offset %q", r.URL.Query().Get("offset"))
				http.Error(w, "bad offset", http.StatusBadRequest)
			}
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/recording", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"recordings":[{"id":"rec-1","title":"From The Start","length":214000,"score":100,"artist-credit":[{"name":"Laufey","joinphrase":""}]}]}`))
	})
	mux.HandleFunc("/artist/artist-1", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"artist-1","name":"Laufey","type":"Person","country":"IS","life-span":{"begin":"1999-04-23"}}`))
	})
	mux.HandleFunc("/release", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"releases":[{"id":"rel-1","title":"Bewitched","date":"2023-09-08","country":"US","status":"Official","quality":"normal","media":[{"format":"CD","track-count":2}],"release-group":{"id":"rg-1"}}]}`))
	})
	mux.HandleFunc("/release/rel-1", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"rel-1","title":"Bewitched","date":"2023-09-08","country":"US","status":"Official","quality":"normal","artist-credit":[{"name":"Laufey","joinphrase":""}],"release-group":{"id":"rg-1"},"media":[{"format":"CD","track-count":2,"tracks":[{"position":1,"number":"1","title":"From The Start","length":214000,"recording":{"id":"rec-1","title":"From The Start","length":214000},"artist-credit":[{"name":"Laufey","joinphrase":""}]},{"position":2,"number":"2","title":"Promise","length":215000,"recording":{"id":"rec-2","title":"Promise","length":215000},"artist-credit":[{"name":"Laufey","joinphrase":""}]}]}],"genres":[{"name":"Pop"}],"label-info":[{"label":{"name":"Laufey"}}]}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func TestMusicBrainzSearchAndDetails(t *testing.T) {
	t.Parallel()
	server := newMusicBrainzServer(t)
	client := newMusicBrainzWithCache(server.URL, server.Client(), nil)
	client.provider.interval = 0
	results, err := client.Search(context.Background(), "laufey", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Artists) != 1 || results.Artists[0].ID != "artist-1" || results.Artists[0].Begin != "1999-04-23" {
		t.Fatalf("artists = %+v", results.Artists)
	}
	if len(results.ReleaseGroups) != 1 || results.ReleaseGroups[0].Year != "2023" || results.ReleaseGroups[0].CoverURL == "" {
		t.Fatalf("release groups = %+v", results.ReleaseGroups)
	}
	if len(results.Recordings) != 1 || results.Recordings[0].LengthMs != 214000 {
		t.Fatalf("recordings = %+v", results.Recordings)
	}

	artist, err := client.Artist(context.Background(), "artist-1")
	if err != nil || artist.Name != "Laufey" || artist.Type != "Person" {
		t.Fatalf("artist = %+v, err = %v", artist, err)
	}
	groups, err := client.ArtistReleaseGroups(context.Background(), "artist-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 3 {
		t.Fatalf("release groups = %+v", groups)
	}
	if groups[0].PrimaryType != "Album" || len(groups[1].SecondaryTypes) != 1 || groups[1].SecondaryTypes[0] != "Compilation" {
		t.Fatalf("group types = %+v", groups)
	}
	if groups[2].PrimaryType != "EP" {
		t.Fatalf("third group = %+v", groups[2])
	}

	releases, err := client.ReleaseGroupReleases(context.Background(), "rg-1")
	if err != nil || len(releases) != 1 || releases[0].TrackCount != 2 {
		t.Fatalf("releases = %+v, err = %v", releases, err)
	}
	release, err := client.Release(context.Background(), "rel-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(release.Tracks) != 2 || release.Tracks[1].Title != "Promise" || release.Tracks[1].RecordingID != "rec-2" {
		t.Fatalf("release tracks = %+v", release.Tracks)
	}
	if len(release.Genres) != 1 || release.Genres[0] != "Pop" || len(release.Labels) != 1 || release.Labels[0] != "Laufey" {
		t.Fatalf("release meta = %+v", release)
	}
}

func TestMusicBrainzBlankQuery(t *testing.T) {
	t.Parallel()
	server := newMusicBrainzServer(t)
	client := newMusicBrainzWithCache(server.URL, server.Client(), nil)
	client.provider.interval = 0
	if _, err := client.Search(context.Background(), "  ", 5); err == nil || !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("blank query error = %v", err)
	}
}

func TestCreditNameKeepsJoinPhrases(t *testing.T) {
	credits := []mbCredit{{Name: "Queen", JoinPhrase: " & "}, {Name: "David Bowie", JoinPhrase: " feat. "}, {Name: "Someone"}}
	if got := creditName(credits); got != "Queen & David Bowie feat. Someone" {
		t.Fatalf("credit = %q", got)
	}
}
