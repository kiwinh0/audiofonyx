package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
)

func TestEventStreamEndsWhenTheServerStops(t *testing.T) {
	opts, db := testOptions(t)
	opts.Acquisitions = acquisition.NewManager(acquisition.ManagerConfig{Store: acquisition.NewStore(db.DB)})
	stopping := make(chan struct{})
	opts.Stopping = stopping
	server := httptest.NewServer(New(opts))
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(server.URL + "/api/v1/acquisition/events")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
	close(stopping)
	if _, err := io.ReadAll(response.Body); err != nil {
		t.Fatalf("the stream did not end: %v", err)
	}
}
