package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/search/artist", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "laufey" {
			t.Errorf("artist query = %q", r.URL.Query().Get("q"))
		}
		_, _ = w.Write([]byte(`{"data":[{"id":10,"name":"Laufey","picture_medium":"artist.jpg","nb_album":4,"nb_fan":1234}]}`))
	})
	mux.HandleFunc("/search/album", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":20,"title":"Bewitched","cover_medium":"cover.jpg","artist":{"id":10,"name":"Laufey"},"release_date":"2023-09-08","record_type":"album","nb_tracks":14}]}`))
	})
	mux.HandleFunc("/search/track", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":30,"title":"From The Start","duration":214,"rank":5000,"preview":"preview.mp3","explicit_lyrics":false,"artist":{"id":10,"name":"Laufey"},"album":{"id":20,"title":"Bewitched","cover_medium":"cover.jpg"}}]}`))
	})
	mux.HandleFunc("/artist/10", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":10,"name":"Laufey","picture_big":"artist-big.jpg","nb_album":3,"nb_fan":1234}`))
	})
	mux.HandleFunc("/artist/10/albums", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("index") {
		case "", "0":
			_, _ = w.Write([]byte(`{"total":3,"data":[{"id":20,"title":"Bewitched","artist":{"id":10,"name":"Laufey"},"record_type":"album","release_date":"2023-09-08"},{"id":21,"title":"From The Start","artist":{"id":10,"name":"Laufey"},"record_type":"single","release_date":"2023-05-10"}]}`))
		case "2":
			_, _ = w.Write([]byte(`{"total":3,"data":[{"id":22,"title":"Everything I Know About Love","artist":{"id":10,"name":"Laufey"},"record_type":"ep","release_date":"2022-08-26"}]}`))
		default:
			t.Errorf("unexpected albums index %q", r.URL.Query().Get("index"))
			http.Error(w, "bad index", http.StatusBadRequest)
		}
	})
	mux.HandleFunc("/artist/10/top", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":30,"title":"From The Start","duration":214,"artist":{"id":10,"name":"Laufey"},"album":{"id":20,"title":"Bewitched","cover_medium":"cover.jpg"}}]}`))
	})
	mux.HandleFunc("/album/20", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":20,"title":"Bewitched","cover_big":"cover-big.jpg","artist":{"id":10,"name":"Laufey"},"release_date":"2023-09-08","record_type":"album","nb_tracks":2,"label":"Laufey","duration":428,"fans":42,"genres":{"data":[{"name":"Pop"}]},"tracks":{"data":[{"id":30,"title":"From The Start","duration":214,"artist":{"id":10,"name":"Laufey"},"album":{"id":20,"title":"Bewitched","cover_medium":"cover.jpg"}},{"id":31,"title":"Promise","duration":214,"artist":{"id":10,"name":"Laufey"},"album":{"id":20,"title":"Bewitched"}}]}}`))
	})
	mux.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func TestSearchAndArtistDiscography(t *testing.T) {
	t.Parallel()
	server := newFixtureServer(t)
	client := NewClient(server.URL, server.Client())
	results, err := client.Search(context.Background(), " laufey ", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Artists) != 1 || results.Artists[0].Name != "Laufey" || results.Artists[0].Fans != 1234 {
		t.Fatalf("artists = %+v", results.Artists)
	}
	if len(results.Albums) != 1 || results.Albums[0].RecordType != "album" || results.Albums[0].Year != "2023" {
		t.Fatalf("albums = %+v", results.Albums)
	}
	if len(results.Tracks) != 1 || results.Tracks[0].DurationMs != 214000 || results.Tracks[0].PreviewURL != "preview.mp3" {
		t.Fatalf("tracks = %+v", results.Tracks)
	}

	artist, err := client.Artist(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if artist.Name != "Laufey" || artist.Fans != 1234 || len(artist.Albums) != 3 || len(artist.TopTracks) != 1 {
		t.Fatalf("artist detail = %+v", artist)
	}
	types := make(map[string]int)
	for _, album := range artist.Albums {
		types[album.RecordType]++
	}
	if types["album"] != 1 || types["single"] != 1 || types["ep"] != 1 {
		t.Fatalf("release types = %+v", types)
	}
}

func TestAlbumDetailAndErrors(t *testing.T) {
	t.Parallel()
	server := newFixtureServer(t)
	client := NewClient(server.URL, server.Client())
	album, err := client.Album(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if album.Title != "Bewitched" || album.TrackCount != 2 || album.DurationMs != 428000 || len(album.Tracks) != 2 {
		t.Fatalf("album detail = %+v", album)
	}
	if album.Tracks[1].AlbumID != 20 || album.Tracks[1].Album != "Bewitched" {
		t.Fatalf("album fallback = %+v", album.Tracks[1])
	}
	if len(album.Genres) != 1 || album.Genres[0] != "Pop" {
		t.Fatalf("album genres = %+v", album.Genres)
	}
	if _, err := client.Search(context.Background(), "   ", 5); err == nil || !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("blank query error = %v", err)
	}
	bad := NewClient(server.URL+"/error", server.Client())
	if _, err := bad.Search(context.Background(), "laufey", 5); err == nil {
		t.Fatal("expected upstream error")
	}
}

func TestCharts(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/chart/0/tracks":
			_, _ = w.Write([]byte(`{"data":[{"id":1,"title":"Top Song","duration":200,"rank":10,"preview":"preview.mp3","artist":{"id":10,"name":"Top Artist"},"album":{"id":20,"title":"Top Album","cover_medium":"cover.jpg"}}]}`))
		case "/chart/0/albums":
			_, _ = w.Write([]byte(`{"data":[{"id":20,"title":"Top Album","cover_medium":"cover.jpg","record_type":"album","artist":{"id":10,"name":"Top Artist"}}]}`))
		case "/chart/0/artists":
			_, _ = w.Write([]byte(`{"data":[{"id":10,"name":"Top Artist","picture_medium":"artist.jpg"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := NewClient(server.URL, server.Client())
	discovery, err := client.Charts(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.TopTracks) != 1 || discovery.TopTracks[0].Title != "Top Song" || discovery.TopTracks[0].Artist != "Top Artist" {
		t.Fatalf("top tracks = %+v", discovery.TopTracks)
	}
	if len(discovery.TopAlbums) != 1 || discovery.TopAlbums[0].Title != "Top Album" {
		t.Fatalf("top albums = %+v", discovery.TopAlbums)
	}
	if len(discovery.TopArtists) != 1 || discovery.TopArtists[0].Name != "Top Artist" {
		t.Fatalf("top artists = %+v", discovery.TopArtists)
	}
}
