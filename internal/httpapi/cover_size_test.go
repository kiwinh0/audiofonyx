package httpapi

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestCoverIsServedAtTheSizeAskedFor(t *testing.T) {
	opts, db := testOptions(t)
	a := &api{library: library.NewStore(db.DB), logger: opts.Logger}
	var source bytes.Buffer
	if err := jpeg.Encode(&source, image.NewYCbCr(image.Rect(0, 0, 1000, 1000), image.YCbCrSubsampleRatio420), nil); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"": 1000, "?size=300": 400, "?size=1200": 1000, "?size=large": 1000} {
		rec := httptest.NewRecorder()
		a.serveCover(rec, httptest.NewRequest(http.MethodGet, "/cover"+query, nil), source.Bytes(), "image/jpeg", nil)
		config, err := jpeg.DecodeConfig(rec.Body)
		if err != nil || rec.Code != http.StatusOK || config.Width != want {
			t.Errorf("%q: status %d, width %d, want %d (%v)", query, rec.Code, config.Width, want, err)
		}
	}
}
