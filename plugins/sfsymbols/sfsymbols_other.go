//go:build !darwin

package sfsymbols

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Image returns the SF Symbol named name, drawn px pixels square in col,
// or false where the system has no such symbol: on another OS, or a macOS
// without it. Here it never has one.
func Image(name string, px int, col style.Color, o Options) (ui.ImageSource, bool) {
	return nil, false
}

// ImageAt returns the SF Symbol named name as AppKit draws it beside text
// of a font size of points, or false where the system has no such symbol.
// Here it never has one.
func ImageAt(name string, points, scale float32, col style.Color, weight Weight) (ui.ImageSource, bool) {
	return nil, false
}

// Draw returns the SF Symbol named name as d says, and its size, or false
// where the system has no such symbol. Here it never has one.
func Draw(name string, scale float32, d Drawing) (ui.ImageSource, Metrics, bool) {
	return nil, Metrics{}, false
}

// Measure returns the size AppKit gives the SF Symbol named name beside
// text of a font size of points, or false where the system has no such
// symbol. Here it never has one.
func Measure(name string, points float32, weight Weight) (Metrics, bool) {
	return Metrics{}, false
}

func measure(name string, d Drawing) (Metrics, bool) { return Metrics{}, false }

func boxed(name string, px int, natural bool, d Drawing) (ui.ImageSource, bool) { return nil, false }

// Available reports whether this system draws SF Symbols at all. It does
// not.
func Available() bool { return false }

// Names returns the names of the SF Symbols this system has. It has none.
func Names() []string { return nil }
