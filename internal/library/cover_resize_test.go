package library

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"testing"
)

func encodedCover(t *testing.T, width, height int, at func(x, y int) color.Color, asPNG bool) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, at(x, y))
		}
	}
	var out bytes.Buffer
	var err error
	if asPNG {
		err = png.Encode(&out, picture)
	} else {
		err = jpeg.Encode(&out, picture, &jpeg.Options{Quality: 95})
	}
	if err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func near(got, want color.Color) bool {
	r, g, b, a := got.RGBA()
	wr, wg, wb, wa := want.RGBA()
	close := func(x, y uint32) bool { return max(x, y)-min(x, y) < 8<<8 }
	return close(r, wr) && close(g, wg) && close(b, wb) && close(a, wa)
}

func TestResizeCover(t *testing.T) {
	store := &Store{}
	red, blue := color.NRGBA{200, 20, 20, 255}, color.NRGBA{20, 20, 200, 255}
	halves := func(x, _ int) color.Color {
		if x < 501 {
			return red
		}
		return blue
	}
	source := encodedCover(t, 1003, 701, halves, false)

	for size, width := range map[int]int{1: 100, 100: 100, 101: 200, 300: 400, 800: 800} {
		data, contentType := store.ResizeCover(source, "image/jpeg", size)
		picture, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil || contentType != "image/jpeg" || len(data) >= len(source) {
			t.Fatalf("size %d: %d bytes, %q, %v", size, len(data), contentType, err)
		}
		bounds := picture.Bounds()
		if bounds.Dx() != width || max(bounds.Dy()*1003-width*701, width*701-bounds.Dy()*1003) > 1003 {
			t.Fatalf("size %d gave %v", size, bounds)
		}
		if !near(picture.At(2, 2), red) || !near(picture.At(bounds.Dx()-3, bounds.Dy()-3), blue) {
			t.Fatalf("size %d changed the colours: %v %v", size, picture.At(2, 2), picture.At(bounds.Dx()-3, bounds.Dy()-3))
		}
	}
	for _, size := range []int{-1, 0, 801, 1 << 40} {
		if data, _ := store.ResizeCover(source, "image/jpeg", size); !bytes.Equal(data, source) {
			t.Fatalf("size %d did not keep the original", size)
		}
	}
	small := encodedCover(t, 90, 90, halves, false)
	if data, _ := store.ResizeCover(small, "image/jpeg", 100); !bytes.Equal(data, small) {
		t.Fatal("a small cover was changed")
	}
	if data, contentType := store.ResizeCover([]byte("not a picture"), "image/webp", 100); string(data) != "not a picture" || contentType != "image/webp" {
		t.Fatalf("unknown format gave %q %q", data, contentType)
	}
}

func TestResizeCoverKeepsTransparencyAndAverages(t *testing.T) {
	store := &Store{}
	// One transparent half, and a fine black and white pattern in the other.
	source := encodedCover(t, 400, 400, func(x, y int) color.Color {
		if x < 200 {
			return color.NRGBA{}
		}
		if (x+y)%2 == 0 {
			return color.White
		}
		return color.Black
	}, true)
	data, contentType := store.ResizeCover(source, "image/png", 100)
	if contentType != "image/png" {
		t.Fatalf("got %q, %d of %d bytes", contentType, len(data), len(source))
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if !near(picture.At(10, 10), color.NRGBA{}) || !near(picture.At(90, 90), color.NRGBA{128, 128, 128, 255}) {
		t.Fatalf("got %v and %v", picture.At(10, 10), picture.At(90, 90))
	}
}

func TestResizedCoverIsKeptOnDisk(t *testing.T) {
	store := &Store{}
	dir := t.TempDir()
	store.EnableCoverCache(dir)
	source := encodedCover(t, 500, 500, func(x, y int) color.Color { return color.NRGBA{uint8(x), uint8(y), 90, 255} }, false)
	first, _ := store.ResizeCover(source, "image/jpeg", 200)
	store.ResizeCover(source, "image/jpeg", 150)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("%d files, %v; want one for both sizes", len(entries), err)
	}
	// The second time it comes from that file.
	if err := os.WriteFile(dir+"/"+entries[0].Name(), []byte("image/jpeg\nkept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if again, _ := store.ResizeCover(source, "image/jpeg", 200); string(again) != "kept" || len(first) == 0 {
		t.Fatalf("not read from the cache: %d bytes", len(again))
	}
}

func BenchmarkResizeCover(b *testing.B) {
	picture := image.NewYCbCr(image.Rect(0, 0, 1500, 1500), image.YCbCrSubsampleRatio420)
	for i := range picture.Y {
		picture.Y[i] = uint8(i * 7)
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, picture, nil); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		(&Store{}).ResizeCover(out.Bytes(), "image/jpeg", 400)
	}
}
