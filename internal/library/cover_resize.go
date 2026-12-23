package library

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/draw"
	_ "image/gif" // Covers can be GIF files.
	"image/jpeg"
	"image/png"
	"math"
	"strconv"
)

// The widths that ResizeCover produces. A request gets the next one up, so that
// clients asking for any size cannot fill the disk with copies.
var coverSizes = []int{100, 200, 400, 800}

// Larger covers are served as they are: decoding them would take too much memory.
const maxCoverPixels = 25_000_000

// coverWork limits how many covers are resized at once.
var coverWork = make(chan struct{}, 2)

// ResizeCover returns the cover with its longer side reduced to about size
// pixels, for lists and slow connections. It returns the cover unchanged when it
// is already small, when size is zero or above the largest one, or when its
// format is not supported.
func (s *Store) ResizeCover(data []byte, contentType string, size int) ([]byte, string) {
	target := 0
	for _, candidate := range coverSizes {
		if size > 0 && size <= candidate {
			target = candidate
			break
		}
	}
	if target == 0 {
		return data, contentType
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || max(config.Width, config.Height) <= target || config.Width*config.Height > maxCoverPixels {
		return data, contentType
	}
	// Named after the picture itself, which all the tracks of an album share.
	sum := sha256.Sum256(data)
	key := "resized:" + strconv.Itoa(target) + ":" + hex.EncodeToString(sum[:])
	if s.covers != nil {
		if resized, resizedType, ok := s.covers.get(key); ok {
			return resized, resizedType
		}
	}
	coverWork <- struct{}{}
	defer func() { <-coverWork }()
	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data, contentType
	}
	small := shrink(source, target)
	var out bytes.Buffer
	resizedType := "image/jpeg"
	if small.Opaque() {
		err = jpeg.Encode(&out, small, &jpeg.Options{Quality: 85})
	} else {
		resizedType = "image/png"
		err = png.Encode(&out, small)
	}
	if err != nil {
		return data, contentType
	}
	resized := out.Bytes()
	if len(resized) >= len(data) {
		resized, resizedType = data, contentType
	}
	if s.covers != nil {
		s.covers.put(key, resized, resizedType)
	}
	return resized, resizedType
}

// shrink reduces an image so that its longer side is target pixels. Each new
// pixel is the average of the area it covers. It reads one row at a time, so a
// large cover needs no second full copy in memory.
func shrink(source image.Image, target int) *image.RGBA {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	scale := float64(target) / float64(max(width, height))
	outWidth := max(1, int(math.Round(float64(width)*scale)))
	outHeight := max(1, int(math.Round(float64(height)*scale)))
	columns, rows := spread(width, outWidth), spread(height, outHeight)

	row := image.NewRGBA(image.Rect(0, 0, width, 1))
	sums := make([]float32, outWidth*outHeight*4)
	narrow := make([]float32, outWidth*4)
	for y := range height {
		draw.Draw(row, row.Bounds(), source, image.Pt(bounds.Min.X, bounds.Min.Y+y), draw.Src)
		clear(narrow)
		for x, share := range columns {
			for c := range 4 {
				value := float32(row.Pix[x*4+c])
				narrow[share.first*4+c] += value * share.weight
				if share.rest > 0 {
					narrow[(share.first+1)*4+c] += value * share.rest
				}
			}
		}
		share := rows[y]
		line := sums[share.first*outWidth*4:]
		for i, value := range narrow {
			line[i] += value * share.weight
			if share.rest > 0 {
				line[outWidth*4+i] += value * share.rest
			}
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, outWidth, outHeight))
	for i, value := range sums {
		out.Pix[i] = uint8(min(255, value+0.5))
	}
	return out
}

// share is how much of one source pixel goes to a new pixel and to the next.
type share struct {
	first        int
	weight, rest float32
}

func spread(from, to int) []share {
	shares := make([]share, from)
	for i := range shares {
		// In units of 1/from of a new pixel, to stay exact.
		start, end := i*to, (i+1)*to
		first := start / from
		edge := min(end, (first+1)*from)
		shares[i] = share{first: first, weight: float32(edge-start) / float32(from), rest: float32(end-edge) / float32(from)}
	}
	return shares
}
