package acquisition

import (
	"bytes"
	"context"
	"image"
	_ "image/gif" // Embedded pictures come in any of these.
	"image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"path/filepath"

	"github.com/kiwinho/audiofonyx/internal/library"
)

// CoverFinder returns the sleeve of a song from the catalogues. hint is the
// address a catalogue gave when the song was asked for, and may be empty.
type CoverFinder func(ctx context.Context, artist, album, title, hint string) ([]byte, error)

const maxCoverPixels = 40 << 20

// coverShape reports the size of a picture that can be decoded here.
func coverShape(data []byte) (width, height int, ok bool) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width*config.Height > maxCoverPixels {
		return 0, 0, false
	}
	return config.Width, config.Height, true
}

// isSquare allows the pixel or two that scanned sleeves are often off by.
func isSquare(width, height int) bool {
	difference := width - height
	return max(difference, -difference)*50 <= max(width, height)
}

// cropSquare keeps the middle of a picture: the sleeve, in the video pictures
// that show it between two side bands.
func cropSquare(data []byte) ([]byte, bool) {
	if _, _, ok := coverShape(data); !ok {
		return nil, false
	}
	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	bounds := source.Bounds()
	side := min(bounds.Dx(), bounds.Dy())
	corner := image.Pt(bounds.Min.X+(bounds.Dx()-side)/2, bounds.Min.Y+(bounds.Dy()-side)/2)
	cropped := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := range side {
		for x := range side {
			cropped.Set(x, y, source.At(corner.X+x, corner.Y+y))
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, cropped, &jpeg.Options{Quality: 92}); err != nil {
		return nil, false
	}
	return out.Bytes(), true
}

// isOwnCrop reports a picture that cropSquare made, which is still a capture of
// a video: Go writes its JPEG without the header that every other tool adds.
func isOwnCrop(data []byte) bool {
	return bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF, 0xDB})
}

// betterCover returns the picture that should replace current, or nil to leave
// the file as it is. A square picture is replaced only by the one of the
// catalogue entry the song was asked for from.
func (m *Manager) betterCover(ctx context.Context, artist, album, title, hint string, current []byte) []byte {
	width, height, ok := coverShape(current)
	stretched := ok && !isSquare(width, height)
	if hint == "" && !stretched && !isOwnCrop(current) {
		return nil
	}
	if m.covers != nil {
		if album == library.UnknownAlbum {
			album = ""
		}
		if artist == library.UnknownArtist {
			artist = ""
		}
		data, err := m.covers(ctx, artist, album, title, hint)
		if _, _, ok := coverShape(data); err == nil && ok {
			return data
		}
	}
	if !stretched {
		return nil
	}
	cropped, _ := cropSquare(current)
	return cropped
}

// writeCover stores a picture in dir and returns its path.
func writeCover(dir string, data []byte) (string, error) {
	name := "cover.jpg"
	if http.DetectContentType(data) == "image/png" {
		name = "cover.png"
	}
	path := filepath.Join(dir, name)
	return path, os.WriteFile(path, data, 0o600)
}
