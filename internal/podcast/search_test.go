package podcast

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearcherParsesITunesResults(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("media") != "podcast" || r.URL.Query().Get("term") != "radioshow" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"results":[
			{"collectionId":1,"collectionName":"Radio Show","artistName":"Author","feedUrl":"https://example.com/feed.xml","artworkUrl600":"https://example.com/art.jpg","primaryGenreName":"Music","trackCount":42},
			{"collectionId":2,"collectionName":"No Feed","artistName":"Nobody","feedUrl":""}
		]}`))
	}))
	t.Cleanup(server.Close)
	searcher := NewSearcher(server.Client())
	searcher.baseURL = server.URL
	results, err := searcher.Search(context.Background(), "radioshow", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %+v", results)
	}
	got := results[0]
	if got.Title != "Radio Show" || got.Author != "Author" || got.FeedURL == "" || got.EpisodeCount != 42 {
		t.Fatalf("result = %+v", got)
	}
}
