//go:build darwin && !ios

package thumbnail

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var (
	red  = color.RGBA{R: 220, G: 40, B: 40, A: 255}
	blue = color.RGBA{R: 51, G: 115, B: 210, A: 255} // as the system shows the frames of blue.mp4
)

// flat is a picture of one color.
func flat(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func pngOf(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, flat(w, h, c)); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// onItsSide is a JPEG whose EXIF says to turn it a quarter.
func onItsSide(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, flat(w, h, red), nil); err != nil {
		t.Fatal(err)
	}
	exif := []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00")
	n := len(exif) + 2
	seg := append([]byte{0xff, 0xe1, byte(n >> 8), byte(n)}, exif...)
	return append(append(bytes.Clone(b.Bytes()[:2]), seg...), b.Bytes()[2:]...)
}

// pdfOf is a PDF of an empty first page and a wider second one.
func pdfOf(more string) []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 400] " + more + " >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 900 100] >>",
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	var at []int
	for i, o := range objects {
		at = append(at, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	table := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, p := range at {
		fmt.Fprintf(&b, "%010d 00000 n \n", p)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, table)
	return b.Bytes()
}

func write(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func near(a, b color.RGBA) bool {
	off := func(x, y uint8) bool { return max(x, y)-min(x, y) > 12 }
	return !off(a.R, b.R) && !off(a.G, b.G) && !off(a.B, b.B) && a.A == 255
}

func TestMakeShowsWhatIsInTheFile(t *testing.T) {
	movie, err := os.ReadFile("testdata/blue.mp4")
	if err != nil {
		t.Fatal(err)
	}
	white := color.RGBA{255, 255, 255, 255}
	for _, c := range []struct {
		name string
		data []byte
		w, h int // of the picture, at 100×100 and a scale of 2
		ink  color.RGBA
	}{
		{"wide.png", pngOf(t, 800, 400, red), 200, 100, red},
		{"名字 带空格.png", pngOf(t, 400, 800, red), 100, 200, red},
		{"side.jpg", onItsSide(t, 800, 400), 100, 200, red},
		{"page.pdf", pdfOf(""), 150, 200, white},
		{"clip.mp4", movie, 113, 200, blue},
	} {
		img, err := Make(t.Context(), Request{Path: write(t, c.name, c.data), Width: 100, Height: 100, Scale: 2})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if b := img.Bounds(); max(b.Dx()-c.w, c.w-b.Dx()) > 1 || max(b.Dy()-c.h, c.h-b.Dy()) > 1 {
			t.Errorf("%s: a picture of %v, want %d×%d", c.name, b.Size(), c.w, c.h)
		}
		if got := img.RGBAAt(img.Bounds().Dx()/2, img.Bounds().Dy()/2); !near(got, c.ink) {
			t.Errorf("%s: %v in the middle, want %v", c.name, got, c.ink)
		}
	}
}

// A small picture stays as large as it is.
func TestMakeDoesNotEnlarge(t *testing.T) {
	img, err := Make(t.Context(), Request{Path: write(t, "a.png", pngOf(t, 24, 16, red)), Width: 200, Height: 200, Scale: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Size(); got != image.Pt(24, 16) {
		t.Errorf("24×16 pixels came as %v", got)
	}
}

// The system's icon for a kind of file is never passed off as its contents.
func TestMakeHasNoPictureOfWhatCannotBeShown(t *testing.T) {
	for name, data := range map[string][]byte{
		"a.zip":     []byte("PK\x05\x06" + strings.Repeat("\x00", 18)),
		"a.bin":     bytes.Repeat([]byte{1, 2, 3}, 500),
		"a.unheard": []byte("?"),
		"none":      []byte("?"),
		"bad.png":   []byte("not a picture"),
		"bad.pdf":   []byte("not a page"),
		"bad.mp4":   []byte("not a film"),
		"bad.pptx":  []byte("not slides"),
		"bad.key":   []byte("not slides"),
	} {
		if img, err := Make(t.Context(), Request{Path: write(t, name, data), Width: 100, Height: 100, Scale: 2}); !errors.Is(err, ErrNone) {
			t.Errorf("%s: %v, %v", name, img != nil, err)
		}
	}
	if _, err := Make(t.Context(), Request{Path: filepath.Join(t.TempDir(), "gone.png"), Width: 100, Height: 100}); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file that is not there: %v", err)
	}
}

func TestMakeFollowsALink(t *testing.T) {
	path := write(t, "real.png", pngOf(t, 40, 40, red))
	link := filepath.Join(t.TempDir(), "link.png")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if img, err := Make(t.Context(), Request{Path: link, Width: 100, Height: 100}); err != nil || !near(img.RGBAAt(20, 20), red) {
		t.Errorf("a link's picture: %v", err)
	}
}

// Written again under the same name, a file shows what is in it now.
func TestMakeShowsTheFileAsItIsNow(t *testing.T) {
	path := write(t, "a.png", pngOf(t, 80, 80, red))
	for _, ink := range []color.RGBA{red, blue, red} {
		if err := os.WriteFile(path, pngOf(t, 80, 80, ink), 0o600); err != nil {
			t.Fatal(err)
		}
		img, err := Make(t.Context(), Request{Path: path, Width: 40, Height: 40})
		if err != nil {
			t.Fatal(err)
		}
		if got := img.RGBAAt(20, 20); !near(got, ink) {
			t.Errorf("%v shows, the file holds %v", got, ink)
		}
	}
}

func TestMakeStopsWithItsContext(t *testing.T) {
	path := write(t, "a.pdf", pdfOf(""))
	for range 20 {
		ctx, cancel := context.WithCancel(t.Context())
		go cancel()
		if _, err := Make(ctx, Request{Path: path, Width: 300, Height: 300}); err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	}
}

func TestMeasure(t *testing.T) {
	for _, c := range []struct {
		name string
		data []byte
		w, h float64
		ok   bool
	}{
		{"a.png", pngOf(t, 80, 40, red), 80, 40, true},
		{"side.jpg", onItsSide(t, 80, 40), 40, 80, true},
		{"page.pdf", pdfOf(""), 300, 400, true},
		{"turned.PDF", pdfOf("/Rotate 90"), 400, 300, true},
		{"cut.pdf", pdfOf("/CropBox [0 0 100 50]"), 100, 50, true},
		{"bad.png", []byte("?"), 0, 0, false},
		{"bad.pdf", []byte("?"), 0, 0, false},
		{"a.txt", []byte("words"), 0, 0, false},
	} {
		if w, h, ok := Measure(write(t, c.name, c.data)); w != c.w || h != c.h || ok != c.ok {
			t.Errorf("%s: %v×%v, %v", c.name, w, h, ok)
		}
	}
	if _, _, ok := Measure(filepath.Join(t.TempDir(), "gone.png")); ok {
		t.Error("measured a file that is not there")
	}
}
