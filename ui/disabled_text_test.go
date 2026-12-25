package ui

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
)

// A theme's DisabledText colors the text of what is disabled, whatever color
// it has enabled, as AppKit's disabledControlTextColor: under the dimming,
// which its box still has. Styles of its own for being disabled, and an
// element kept undimmed, go before it.
func TestDisabledText(t *testing.T) {
	const block = "\u2588\u2588" // two full blocks, of one color inside
	red, green, blue := style.RGB(255, 0, 0), style.RGB(0, 255, 0), style.RGB(0, 0, 255)
	var c *Context
	off := NewSignal(false)
	button := func(label string, attrs ...style.Attr) Element {
		return ButtonBase().Label(label).Disabled(off).Style(style.Height(40), style.Width(100), style.Shrink(0)).Children(func() {
			Text(block).Style(append([]style.Attr{style.FontSize(20), style.TextColor(blue)}, attrs...)...)
		})
	}
	tt := NewTester(func() {
		c = Current()
		Column().Children(func() {
			button("plain")
			button("own", style.Disabled(style.TextColor(green)))
			button("kept").DimDisabled(false)
			ButtonBase().Label("inherits").Disabled(off).Style(style.Height(40), style.Width(100), style.Shrink(0), style.TextColor(blue)).Children(func() {
				Text(block).Style(style.FontSize(20))
			})
		})
	}, 100, 200)
	ink := func(label string) color.RGBA {
		r := tt.e.absRect(tt.find(label))
		return pixelAt(tt.Image(), 100, r.X+r.W/2, r.Y+r.H/2)
	}
	half := func(c color.RGBA) color.RGBA { // over the white page
		mix := func(v uint8) uint8 { return uint8((int(v) + 256) / 2) }
		return color.RGBA{mix(c.R), mix(c.G), mix(c.B), 255}
	}
	near := func(what, label string, want color.RGBA) {
		t.Helper()
		got := ink(label)
		for _, d := range []int{int(got.R) - int(want.R), int(got.G) - int(want.G), int(got.B) - int(want.B)} {
			if d < -20 || d > 20 { // see-through text is drawn a little bolder
				t.Errorf("%s: %s paints %v, want %v", what, label, got, want)
				return
			}
		}
	}
	th := *LightTheme()
	th.Background = style.RGB(255, 255, 255)
	set := func() { u := th; handle(func() { c.SetTheme(&u) }); tt.Frame() }
	flip := func(v bool) { handle(func() { off.Set(v) }); tt.Frame() }
	all := []string{"plain", "own", "kept", "inherits"}

	th.DisabledText = red
	set()
	for _, l := range all {
		near("enabled", l, asRGBA(blue))
	}
	flip(true)
	near("disabled", "plain", half(asRGBA(red)))
	near("disabled", "inherits", half(asRGBA(red)))
	near("disabled", "own", half(asRGBA(green)))
	near("disabled", "kept", asRGBA(blue))
	// The theme changes what shows disabled.
	th.DisabledText = green
	set()
	near("in another theme", "plain", half(asRGBA(green)))
	th.DisabledText = style.Color{}
	set()
	near("without one", "plain", half(asRGBA(blue)))
	th.DisabledText = red
	set()
	flip(false)
	for _, l := range all {
		near("enabled again", l, asRGBA(blue))
	}
}
