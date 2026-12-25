//go:build darwin

package sfsymbols

import (
	"image"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestImage checks that a symbol the app names draws, at the
// size asked and with the color asked, and that one this macOS has not
// says so rather than drawing nothing.
func TestImage(t *testing.T) {
	for _, name := range []string{"xmark", "gearshape", "sidebar.leading", "terminal"} {
		src, ok := Image(name, 48, style.Hex("#ffffff"), Options{})
		if !ok {
			t.Fatalf("%s: the system draws no such symbol", name)
		}
		if w, h := src.(*ui.Bitmap).Size(); w != 48 || h != 48 {
			t.Fatalf("%s: %dx%d pixels, want 48x48", name, w, h)
		}
	}
	if _, ok := Image("no.symbol.of.that.name", 48, style.Hex("#ffffff"), Options{}); ok {
		t.Fatal("a name the system has not drew as a symbol")
	}
}

// TestCoverage checks that a symbol covers some of its box and not
// all of it, and that tint keeps the premultiplied alpha of the shape.
func TestCoverage(t *testing.T) {
	coverage, ok, _ := rasterize("xmark", 64, false, Regular)
	if !ok {
		t.Fatal("xmark drew nothing")
	}
	lit := 0
	for i := range 64 * 64 {
		if coverage.Pix[i*4+3] != 0 {
			lit++
		}
	}
	if lit == 0 || lit == 64*64 {
		t.Fatalf("%d of %d pixels lit", lit, 64*64)
	}
	col := style.RGBA(0xff, 0x40, 0x20, 0.5)
	tinted := tint(coverage, col)
	for i := range 64 * 64 {
		a, r := tinted.Pix[i*4+3], tinted.Pix[i*4+0]
		if r == 0 && a != 0 && coverage.Pix[i*4+3] != 0 {
			t.Fatal("a lit pixel lost its color")
		}
		if r > a {
			t.Fatalf("pixel %d: %d red over %d alpha, not premultiplied", i, r, a)
		}
	}
}

// TestFillsItsBox checks that a symbol's ink fills the box rather
// than the alignment margins of the image it comes in, and that it sits
// centered in it.
func TestFillsItsBox(t *testing.T) {
	for _, name := range []string{"xmark", "gearshape", "rectangle.split.2x1", "chevron.down", "square.and.arrow.up"} {
		coverage, ok, _ := rasterize(name, 48, false, Regular)
		if !ok {
			t.Fatalf("%s drew nothing", name)
		}
		b := inkOf(coverage)
		if big := max(b.Dx(), b.Dy()); big < 40 || big > 44 {
			t.Fatalf("%s: ink is %dx%d, want about 41x41 in a 48 box", name, b.Dx(), b.Dy())
		}
		cx, cy := (b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2
		// Margins on either side within a pixel: centered, not shifted by
		// the image's uneven alignment margins.
		if l, r, tp, bt := b.Min.X, 48-b.Max.X, b.Min.Y, 48-b.Max.Y; max(l-r, r-l) > 1 || max(tp-bt, bt-tp) > 1 {
			t.Fatalf("%s: margins %d left, %d right, %d top, %d bottom: want even", name, l, r, tp, bt)
		}
		if max(cx-24, 24-cx) > 1 || max(cy-24, 24-cy) > 1 {
			t.Fatalf("%s: ink centered at %d,%d, want 24,24", name, cx, cy)
		}
	}
}

// inkOf returns the box of the lit pixels of coverage.
func inkOf(coverage *image.RGBA) image.Rectangle {
	w, h := coverage.Rect.Dx(), coverage.Rect.Dy()
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := range h {
		for x := range w {
			if coverage.Pix[y*coverage.Stride+x*4+3] != 0 {
				minX, maxX = min(minX, x), max(maxX, x)
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

// TestNatural checks that a symbol drawn at its natural size is smaller
// than one that fills its box.
func TestNatural(t *testing.T) {
	filled, ok, _ := rasterize("xmark", 64, false, Regular)
	if !ok {
		t.Fatal("xmark drew nothing")
	}
	natural, ok, _ := rasterize("xmark", 64, true, Regular)
	if !ok {
		t.Fatal("xmark drew nothing at its natural size")
	}
	if f, n := inkOf(filled), inkOf(natural); n.Dx() >= f.Dx() {
		t.Fatalf("natural ink %d wide, filled %d: want smaller", n.Dx(), f.Dx())
	}
}

// TestNaturalBalances checks that at their natural size a cross stays
// smaller than a wide rectangle, as SF Symbols balance them, while both
// fill their boxes alike otherwise.
func TestNaturalBalances(t *testing.T) {
	width := func(name string, natural bool) int {
		c, ok, _ := rasterize(name, 100, natural, Regular)
		if !ok {
			t.Fatalf("%s drew nothing", name)
		}
		return inkOf(c).Dx()
	}
	if x, r := width("xmark", true), width("rectangle.on.rectangle", true); x >= r*4/5 {
		t.Errorf("natural xmark %d wide, rectangle.on.rectangle %d: want the cross well smaller", x, r)
	}
	if r := width("rectangle.on.rectangle", true); r > 92 || r < 80 {
		t.Errorf("natural rectangle.on.rectangle %d wide in 100: want it to nearly fill", r)
	}
}

// TestRasterizeAlone checks that rasterize loads what it needs, so that a
// test calling it runs alone.
func TestRasterizeAlone(t *testing.T) {
	if _, ok, absent := rasterize("no.symbol.of.that.name", 32, false, Regular); ok || !absent {
		t.Errorf("a missing name: ok %v, absent %v; want false, true", ok, absent)
	}
}

// TestWeightOrder checks that the weights' order is their heaviness.
func TestWeightOrder(t *testing.T) {
	ws := []Weight{UltraLight, Thin, Light, Regular, Medium, Semibold, Bold, Heavy, Black}
	for i := 1; i < len(ws); i++ {
		if ws[i] <= ws[i-1] || ws[i].fontWeight() <= ws[i-1].fontWeight() {
			t.Errorf("%d after %d is not heavier", ws[i], ws[i-1])
		}
	}
	var zero Weight
	if zero != Regular {
		t.Error("the zero Weight is not Regular")
	}
}

// TestAvailable checks that Available agrees with Image.
func TestAvailable(t *testing.T) {
	if !Available() {
		t.Skip("no AppKit here")
	}
	if _, ok := Image("gearshape", 8, style.Hex("#000000"), Options{}); !ok {
		t.Fatal("gearshape not drawn though symbols are available")
	}
}

// TestCacheBounded checks that a color animated over many frames keeps the
// caches at their limits, and draws the symbol's shape once.
func TestCacheBounded(t *testing.T) {
	first, ok := Image("gearshape", 24, style.RGB(0, 0, 0), Options{})
	if !ok {
		t.Fatal("gearshape drew nothing")
	}
	if again, _ := Image("gearshape", 24, style.RGB(0, 0, 0), Options{}); again != first {
		t.Error("the same symbol, size and color drew again")
	}
	for i := range tintLimit + 100 {
		Image("gearshape", 24, style.RGB(uint8(i), uint8(i>>8), 0), Options{})
	}
	mu.Lock()
	n, s := tinted.len(), shapes.len()
	_, drawn := shapes.get(shapeKey{name: "gearshape", px: 24})
	mu.Unlock()
	if n > tintLimit || s > shapeLimit {
		t.Fatalf("%d tinted and %d shapes cached, past the limits %d and %d", n, s, tintLimit, shapeLimit)
	}
	if !drawn {
		t.Error("gearshape's shape dropped while it was in use")
	}
}

// TestWeight checks that a heavier weight draws more ink.
func TestWeight(t *testing.T) {
	ink := func(w Weight) int {
		coverage, ok, _ := rasterize("circle", 64, true, w)
		if !ok {
			t.Fatalf("circle at %d drew nothing", w)
		}
		n := 0
		for i := range len(coverage.Pix) / 4 {
			n += int(coverage.Pix[i*4+3])
		}
		return n
	}
	if light, black := ink(UltraLight), ink(Black); black <= light {
		t.Errorf("black ink %d, ultralight %d: want more", black, light)
	}
}

// TestFillVariant checks that a filled variant draws, and that a name
// missing once answers from the cache.
func TestFillVariant(t *testing.T) {
	if _, ok := Image("trash.fill", 32, style.RGB(0, 0, 0), Options{}); !ok {
		t.Fatal("trash.fill drew nothing")
	}
	if _, ok := Image("gearshape.nope", 32, style.RGB(0, 0, 0), Options{}); ok {
		t.Fatal("a missing name drew")
	}
	mu.Lock()
	_, absent := missing.get("gearshape.nope")
	mu.Unlock()
	if !absent {
		t.Error("a missing name was not remembered")
	}
}

// TestSymbolDraws checks that a Symbol paints the system's symbol in its
// color.
func TestSymbolDraws(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(255, 255, 255))).Children(func() {
			Symbol("square.fill").Size(30).Color(style.RGB(0, 0, 255))
		})
	}, 40, 40)
	tt.Frame()
	img := tt.Image()
	blue := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+2] > 200 && img.Pix[i] < 60 {
			blue++
		}
	}
	if blue == 0 {
		t.Error("square.fill painted no blue")
	}
}

// TestNames checks that the system's catalog lists thousands of symbols,
// these among them, and that they draw.
func TestNames(t *testing.T) {
	list := Names()
	if len(list) < 1000 {
		t.Fatalf("%d names, want thousands", len(list))
	}
	has := map[string]bool{}
	for _, n := range list {
		has[n] = true
	}
	for _, n := range []string{"gearshape", "xmark", "trash.fill", "rectangle.on.rectangle"} {
		if !has[n] {
			t.Errorf("%s not listed", n)
		}
	}
	for _, n := range list[:50] {
		if _, ok := Image(n, 16, style.RGB(0, 0, 0), Options{}); !ok {
			t.Errorf("listed %s does not draw", n)
		}
	}
	var available []string
	withPool(func() { available = readAvailable() })
	if len(available) < len(list) {
		t.Errorf("the availability list has %d names, fewer than the order's %d", len(available), len(list))
	}
}

// TestDrawnOnce checks that a symbol's pixels are AppKit's own drawing of it,
// not a picture of it scaled: the arms of a plus, whole pixels wide, keep
// edges as hard as AppKit's.
func TestDrawnOnce(t *testing.T) {
	for _, natural := range []bool{true, false} {
		for _, px := range []int{24, 30, 34, 40} {
			got, ok, _ := rasterize("plus", px, natural, Regular)
			if !ok {
				t.Fatal("plus drew nothing")
			}
			// Across an arm, ink ramps up over a pixel and down over
			// another at most: scaled ink takes more.
			b := inkOf(got)
			y, soft := b.Min.Y+b.Dy()/4, 0
			for x := b.Min.X; x < b.Max.X; x++ {
				if a := got.RGBAAt(x, y).A; a > 0 && a < 255 {
					soft++
				}
			}
			if soft > 2 {
				t.Errorf("natural %v, %d pixels: the plus's stem has %d soft pixels across, want 2 at most", natural, px, soft)
			}
		}
	}
}

// TestPoints checks that a symbol at a font size is the image AppKit makes
// of it: its size, its baseline and every pixel.
func TestPoints(t *testing.T) {
	for _, name := range []string{"plus", "sidebar.left", "magnifyingglass", "folder"} {
		for _, size := range []float32{12, 13, 15, 17} {
			m, ok := Measure(name, size, Regular)
			if !ok {
				t.Fatalf("%s: no such symbol", name)
			}
			w, h, base := appKitSize(t, name, size)
			if m.Width != w || m.Height != h || m.Baseline != h-base {
				t.Errorf("%s at %v: %+v, want %vx%v with its baseline %v up", name, size, m, w, h, base)
			}
			src, ok := ImageAt(name, size, 2, style.Hex("#000000"), Regular)
			if !ok {
				t.Fatalf("%s drew nothing", name)
			}
			if gw, gh := src.(*ui.Bitmap).Size(); float32(gw) != 2*w || float32(gh) != 2*h {
				t.Errorf("%s at %v: %dx%d pixels, want %vx%v", name, size, gw, gh, 2*w, 2*h)
			}
		}
	}
}

// TestSymbolPoints checks that a symbol sized in points takes the box AppKit
// gives its image, whatever order its modifiers come in, and shows the
// pixels AppKit draws.
func TestSymbolPoints(t *testing.T) {
	black, white := style.RGB(0, 0, 0), style.RGB(255, 255, 255)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Start), style.Background(white)).Children(func() {
			Symbol("sidebar.left").Points(17).Weight(Semibold).Color(black)
		})
	}, 60, 40)
	tt.SetScale(2)
	tt.Frame()
	r, ok := tt.Find("sidebar.left")
	m, _ := Measure("sidebar.left", 17, Semibold)
	if !ok || r.W != m.Width || r.H != m.Height {
		t.Fatalf("the symbol takes %v, want %vx%v", r, m.Width, m.Height)
	}
	var want *image.RGBA
	withPool(func() {
		img, _ := symbolImage("sidebar.left", 17, Drawing{Weight: Semibold})
		want, _ = picture(img, 2)
	})
	shot := tt.Image()
	for y := range want.Rect.Dy() {
		for x := range want.Rect.Dx() {
			got, a := int(shot.RGBAAt(int(r.X*2)+x, int(r.Y*2)+y).R), int(want.RGBAAt(x, y).A)
			if d := got - (255 - a); d > 1 || d < -1 {
				t.Fatalf("pixel %d,%d is %d, want %d", x, y, got, 255-a)
			}
		}
	}
}

// appKitSize asks AppKit for the size of a symbol's image, and how far its
// baseline is from its bottom.
func appKitSize(t *testing.T, name string, size float32) (w, h, base float32) {
	t.Helper()
	withPool(func() {
		img, ok := symbolImage(name, float64(size), Drawing{})
		if !ok {
			t.Fatalf("%s: no such symbol", name)
		}
		s := objc.Send[nsSize](img, selSize)
		a := objc.Send[cgRect](img, objc.RegisterName("alignmentRect"))
		w, h, base = float32(s.W), float32(s.H), float32(a.Y)
	})
	return w, h, base
}
