//go:build darwin

package sfsymbols

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drawn returns the pixels of a drawing of the symbol named name, at two
// pixels a point.
func drawn(t *testing.T, name string, d Drawing) *image.RGBA {
	t.Helper()
	img, ok, _ := render(name, 2, d)
	if !ok {
		t.Fatalf("%s drew nothing", name)
	}
	return img
}

// most returns the opaque color an image has most of, among those not in
// except.
func most(img *image.RGBA, except ...color.RGBA) color.RGBA {
	n := map[color.RGBA]int{}
	for i := 0; i < len(img.Pix); i += 4 {
		if c := (color.RGBA{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]}); c.A == 255 && !slices.Contains(except, c) {
			n[c]++
		}
	}
	best := color.RGBA{}
	for c := range n {
		if n[c] > n[best] {
			best = c
		}
	}
	return best
}

var red, white = color.RGBA{255, 56, 60, 255}, color.RGBA{255, 255, 255, 255}

// TestPalette checks that each layer of a symbol takes its color, exactly:
// a badge's sign is white on red, not a hole that shows what is under it.
func TestPalette(t *testing.T) {
	img := drawn(t, "exclamationmark.circle.fill", Drawing{Points: 40, Mode: Palette, Colors: []style.Color{style.RGB(255, 255, 255), style.RGB(255, 56, 60)}})
	if got := most(img); got != red {
		t.Errorf("the circle is %v, want %v", got, red)
	}
	if got := most(img, red); got != white {
		t.Errorf("the mark in it is %v, want %v", got, white)
	}
}

// TestHierarchical checks that a symbol's first layer has the whole color
// and the one behind it less of it.
func TestHierarchical(t *testing.T) {
	img := drawn(t, "exclamationmark.circle.fill", Drawing{Points: 40, Mode: Hierarchical, Colors: []style.Color{style.RGB(255, 56, 60)}})
	if got := most(img); got != red {
		t.Errorf("the mark is %v, want %v", got, red)
	}
	r := img.Rect
	if a := img.RGBAAt(r.Dx()/4, r.Dy()/2).A; a < 40 || a > 160 {
		t.Errorf("the circle behind it has alpha %d, want a part of 255", a)
	}
}

// TestMulticolor checks that a symbol that has colors of its own takes the
// system's, in either look, and that the layers of others take the color
// asked for.
func TestMulticolor(t *testing.T) {
	ink := style.RGB(52, 199, 89)
	d := Drawing{Points: 40, Mode: Multicolor, Colors: []style.Color{ink}}
	light := most(drawn(t, "exclamationmark.triangle.fill", d))
	if light.R < 200 || light.G < 150 || light.B > 80 {
		t.Errorf("a warning is %v, want the system's yellow", light)
	}
	d.Dark = true
	if dark := most(drawn(t, "exclamationmark.triangle.fill", d)); dark == light {
		t.Errorf("a warning is %v in the light and the dark", dark)
	}
	if got, want := most(drawn(t, "tray", d)), (color.RGBA{52, 199, 89, 255}); got != want {
		t.Errorf("a symbol with no colors of its own is %v, want %v", got, want)
	}
}

// TestModesMeasureAlike checks that the colors of a symbol do not change its
// size or its baseline.
func TestModesMeasureAlike(t *testing.T) {
	cols := []style.Color{style.RGB(255, 255, 255), style.RGB(255, 0, 0)}
	_, plain, _ := Draw("bell.badge", 2, Drawing{Points: 15})
	for _, m := range []Mode{Hierarchical, Palette, Multicolor} {
		if _, got, ok := Draw("bell.badge", 2, Drawing{Points: 15, Mode: m, Colors: cols}); !ok || got != plain {
			t.Errorf("mode %d: %+v, want %+v", m, got, plain)
		}
	}
}

// TestScales checks that a symbol's three scales are AppKit's, each at its
// own size on the same baseline of the text, and that the middle one is
// what Measure gives.
func TestScales(t *testing.T) {
	var last Metrics
	for _, c := range []struct {
		scale  Scale
		appKit int
	}{{SmallScale, 1}, {MediumScale, 2}, {LargeScale, 3}} {
		_, got, ok := Draw("folder", 2, Drawing{Points: 13, Scale: c.scale})
		if !ok {
			t.Fatal("folder drew nothing")
		}
		var w, h float32
		withPool(func() {
			img := objc.Send[objc.ID](objc.ID(objc.GetClass("NSImage")), selSymbolImage, nsString("folder"), objc.ID(0))
			cfg := objc.Send[objc.ID](objc.ID(objc.GetClass("NSImageSymbolConfiguration")), objc.RegisterName("configurationWithPointSize:weight:scale:"), 13.0, 0.0, c.appKit)
			s := objc.Send[nsSize](objc.Send[objc.ID](img, selSymbolApply, cfg), selSize)
			w, h = float32(s.W), float32(s.H)
		})
		if got.Width != w || got.Height != h {
			t.Errorf("scale %d is %vx%v, AppKit's %vx%v", c.scale, got.Width, got.Height, w, h)
		}
		if got.Width <= last.Width {
			t.Errorf("scale %d is %v wide, no wider than the one before", c.scale, got.Width)
		}
		last = got
	}
	if m, _ := Measure("folder", 13, Regular); m.Width >= last.Width {
		t.Errorf("Measure gives %v, want the middle scale's", m)
	}
}

// TestColorsCached checks that a colored symbol is drawn once for each set
// of colors, and that the cache keeps its limit.
func TestColorsCached(t *testing.T) {
	of := func(r uint8) ui.ImageSource {
		src, _, ok := Draw("checkmark.seal.fill", 2, Drawing{Points: 11, Mode: Palette, Colors: []style.Color{style.RGB(255, 255, 255), style.RGB(r, 0, 0)}})
		if !ok {
			t.Fatal("checkmark.seal.fill drew nothing")
		}
		return src
	}
	first := of(1)
	if of(1) != first {
		t.Error("the same symbol and colors drew again")
	}
	if of(2) == first {
		t.Error("other colors gave the first ones")
	}
	for i := range paintLimit + 20 {
		of(uint8(i))
	}
	mu.Lock()
	n := painted.len()
	mu.Unlock()
	if n > paintLimit {
		t.Errorf("%d drawings cached, past the limit %d", n, paintLimit)
	}
}

// TestSymbolColors checks that a Symbol's layers show the colors given, those
// of the theme as it is, and at a large scale take the room they need.
func TestSymbolColors(t *testing.T) {
	theme := ui.NewSignal(ui.LightTheme())
	sign := style.LightDark(style.RGB(255, 56, 60), style.RGB(0, 0, 255))
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { c.SetTheme(theme.Get()) })
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Start), style.Background(style.RGB(0, 255, 0))).Children(func() {
			Symbol("exclamationmark.circle.fill").Points(20).Scale(LargeScale).Palette(style.RGB(255, 255, 255), sign)
		})
	}, 60, 60)
	tt.SetScale(2)
	tt.Frame()
	_, m, _ := Draw("exclamationmark.circle.fill", 2, Drawing{Points: 20, Scale: LargeScale})
	r, ok := tt.Find("exclamationmark.circle.fill")
	if !ok || r.W != m.Width || r.H != m.Height {
		t.Fatalf("the symbol takes %v, want %vx%v", r, m.Width, m.Height)
	}
	green := color.RGBA{0, 255, 0, 255}
	if got := most(tt.Image(), green); got != red {
		t.Errorf("in the light, the circle is %v, want %v", got, red)
	}
	if got := most(tt.Image(), green, red); got != white {
		t.Errorf("the mark in it is %v, want white", got)
	}
	theme.Set(ui.DarkTheme())
	tt.Frame()
	if got, want := most(tt.Image(), green), (color.RGBA{0, 0, 255, 255}); got != want {
		t.Errorf("in the dark, the circle is %v, want %v", got, want)
	}
}

// TestSymbolBoxColors checks that a symbol fit in a box by Size has its
// layers' colors too.
func TestSymbolBoxColors(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(0, 255, 0))).Children(func() {
			Symbol("exclamationmark.circle.fill").Size(30).Palette(style.RGB(255, 255, 255), style.RGB(255, 56, 60))
		})
	}, 40, 40)
	tt.SetScale(2)
	tt.Frame()
	if got := most(tt.Image(), color.RGBA{0, 255, 0, 255}); got != red {
		t.Errorf("the circle is %v, want %v", got, red)
	}
}
