// Package sfsymbols draws Apple's SF Symbols, as the running macOS has
// them, for native UI.
//
//	sfsymbols.Symbol("gearshape")
//	sfsymbols.Symbol("trash").Size(20).Color(s.Palette.Accent).Weight(sfsymbols.Semibold).Fill()
//	sfsymbols.Symbol("checkmark.seal.fill").Points(13).Palette(white, green)
//
// Symbol shows one as SwiftUI's Image(systemName:) does; Image gives the
// bitmap, for drawing with a ui.Painter.
//
// The symbols are read from the system: AppKit draws each with its own
// design and weight, and the plugin copies the pixels. Nothing of Apple's
// artwork is in the app or its build. Where the system has no symbol of a
// name, and on every other OS, Image says so and Symbol draws its
// Fallback instead.
package sfsymbols

import "github.com/egoist/mygo/style"

// Options of a symbol's drawing.
type Options struct {
	// Natural draws the symbol at the size it has beside others of the
	// same point size, rather than filling its box: a cross stays smaller
	// than a wide rectangle, as SF Symbols balance them.
	Natural bool
	// Weight is the weight of the symbol's strokes, Regular by default.
	Weight Weight
}

// Drawing is how Draw draws a symbol: as AppKit and SwiftUI do beside text
// of a font size of Points.
type Drawing struct {
	Points float32
	// Weight is the weight of the strokes, that of the text beside it.
	Weight Weight
	// Scale is how large the symbol is beside text of its size.
	Scale Scale
	// Mode is how its layers take Colors.
	Mode Mode
	// Colors are the colors of the layers: see Mode. With none, black.
	// Those of a theme must be resolved (ui.Theme.Resolve).
	Colors []style.Color
	// Dark and HighContrast say which look Multicolor's own colors are for.
	Dark, HighContrast bool
}

// Mode is how a symbol's layers are colored: SwiftUI's
// SymbolRenderingMode.
type Mode int

const (
	// Monochrome draws the symbol in the first of the colors. What is
	// inside a filled shape, as a badge's check mark, is a hole, through
	// which shows what the symbol is on.
	Monochrome Mode = iota
	// Hierarchical draws the symbol's first layer in the first of the
	// colors and those behind it in less of the same.
	Hierarchical
	// Palette gives each layer a color of its own, the first layer the
	// first. With fewer colors than layers, those left take the last. A
	// symbol of one layer takes the first.
	Palette
	// Multicolor draws the symbol in the colors of its own the system gives
	// it, as a warning's yellow, and its layers that have none, or all of a
	// symbol that has none, in the first of the colors.
	Multicolor
)

// Scale is how large a symbol is beside text of its font size, its strokes
// as heavy: SwiftUI's imageScale. Every scale is centered on the text's
// capitals.
type Scale int

// The scales of SF Symbols, from the smallest to the largest; the zero Scale
// is MediumScale. Of a folder at 13 points, they are 11.5, 14.5 and 18.5
// points wide.
const (
	SmallScale Scale = iota - 1
	MediumScale
	LargeScale
)

// Metrics are the size of a symbol beside text of a font size, in DIPs, as
// AppKit and SwiftUI lay it out, margins and all.
type Metrics struct {
	Width, Height float32
	// Baseline is how far below the symbol's top the text's baseline is.
	Baseline float32
}

// Weight is the weight of a symbol's strokes, as a font's.
type Weight int

// The weights of SF Symbols, from the lightest to the heaviest, in that
// order; the zero Weight is Regular.
const (
	UltraLight Weight = iota - 3
	Thin
	Light
	Regular
	Medium
	Semibold
	Bold
	Heavy
	Black
)

// fontWeight returns w as AppKit's NSFontWeight.
func (w Weight) fontWeight() float64 {
	switch w {
	case UltraLight:
		return -0.8
	case Thin:
		return -0.6
	case Light:
		return -0.4
	case Medium:
		return 0.23
	case Semibold:
		return 0.3
	case Bold:
		return 0.4
	case Heavy:
		return 0.56
	case Black:
		return 0.62
	}
	return 0
}
