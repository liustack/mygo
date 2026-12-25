package sfsymbols

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SymbolElement is the element Symbol makes: a ui.Element, with the
// symbol's own modifiers. Each returns the element, so they chain as
// SwiftUI's do, and the ui.Element's own methods (Label, Tooltip, ...)
// are there too.
type SymbolElement struct {
	ui.Element
	s *symbol
}

// symbol is what a SymbolElement draws, read when it paints.
type symbol struct {
	name     string
	color    style.Color
	weight   Weight
	scale    Scale
	mode     Mode
	layers   []style.Color // Palette's
	fill     bool
	natural  bool
	fallback *ui.SVG
	size     float32 // as Size sets it, or 0 for the theme's font size
	points   float32 // as Points sets it, or 0
	// The theme's font, for the baseline, and its size.
	font     string
	fontSize float32
}

// Symbol shows the SF Symbol named name, as SwiftUI's
// Image(systemName:): at the theme's font size and in its text color,
// drawn sharp at the display's scale, and named for assistive technology.
//
//	sfsymbols.Symbol("gearshape")
//	sfsymbols.Symbol("trash").Size(20).Color(s.Palette.Accent).Weight(sfsymbols.Semibold).Fill()
//	sfsymbols.Symbol("sparkles").Fallback(sparkles) // an SVG where the system has none
//
// Where the system has no symbol of that name, on another OS or a macOS
// without it, it draws its Fallback, or nothing, at the same size.
//
// In a row aligned by baselines (s.Align(s.Baseline)) it sits on the
// text's baseline as SwiftUI's symbols do, its middle halfway up the
// capital letters of the theme's font at its size.
func Symbol(name string) SymbolElement {
	c := ui.Current()
	s := &symbol{name: name, color: style.Palette.Text}
	e := SymbolElement{Element: ui.Box().Role(ui.RoleImage).Label(name), s: s}
	e.Draw(s.paint)
	e.Children(func() {
		// Makes nothing: in a Dynamic, Context.Theme is that of a Themed
		// around the symbol as it changes too.
		ui.Dynamic(func() {
			t := c.Theme()
			size := t.FontSize
			if size <= 0 {
				size = 13
			}
			if t.Font == s.font && size == s.fontSize {
				return // its colors changed, which paint reads
			}
			s.font, s.fontSize = t.Font, size
			if s.size > 0 {
				size = s.size
			}
			e.fit(size)
		})
	})
	return e
}

// box is the style of a symbol size DIPs square.
func box(size float32) style.Attr {
	return style.Of(style.Width(size), style.Height(size), style.NoShrink(true))
}

// Size sets the symbol's box, size DIPs square. Call it before Style,
// whose sizes it would replace.
func (e SymbolElement) Size(size float32) SymbolElement {
	if e.s != nil {
		e.s.size, e.s.points = size, 0
		e.fit(size)
	}
	return e
}

// Points draws the symbol as AppKit and SwiftUI do beside text of a font
// size of size, pixel for pixel, in a box as large as theirs, which is as
// wide as the symbol is: an app's icons take the size, the weight and the
// place of the system's own.
//
//	sfsymbols.Symbol("sidebar.left").Points(17) // as in a toolbar
//
// Size and Natural instead fit the symbol in a square. Call it before
// Style, whose sizes it would replace.
func (e SymbolElement) Points(size float32) SymbolElement {
	if e.s != nil {
		e.s.points = size
		e.fit(size)
	}
	return e
}

// fit makes the symbol's box size DIPs square. Its ink is centered in it:
// the box's middle goes halfway up the capitals, as SwiftUI places a
// symbol in text.
func (e SymbolElement) fit(size float32) {
	if e.s.points > 0 {
		if _, m, ok := e.s.variant(); ok {
			e.BaseStyle(style.Of(style.Width(m.Width), style.Height(m.Height), style.NoShrink(true)))
			e.Baseline(m.Baseline)
			return
		}
		size = e.s.points
	}
	e.BaseStyle(box(size))
	capHeight := ui.Font{Family: e.s.font, Size: size}.Metrics().CapHeight
	e.Baseline((size + capHeight) / 2)
}

// variant returns the name of the symbol drawn at its points, filled where
// it has a filled variant and Fill asks for it, and its size.
func (s *symbol) variant() (string, Metrics, bool) {
	d := Drawing{Points: s.points, Weight: s.weight, Scale: s.scale}
	if s.fill {
		if m, ok := measure(s.name+".fill", d); ok {
			return s.name + ".fill", m, true
		}
	}
	m, ok := measure(s.name, d)
	return s.name, m, ok
}

// drawing is how the symbol draws in theme t.
func (s *symbol) drawing(t *ui.Theme) Drawing {
	d := Drawing{Points: s.points, Weight: s.weight, Scale: s.scale, Mode: s.mode, Dark: t.Dark, HighContrast: t.HighContrast}
	if s.mode != Palette {
		d.Colors = []style.Color{t.Resolve(s.color)}
		return d
	}
	for _, c := range s.layers {
		d.Colors = append(d.Colors, t.Resolve(c))
	}
	return d
}

// refit fits the box of a symbol sized in points anew, as its size follows
// what it draws.
func (e SymbolElement) refit() {
	if e.s.points > 0 {
		e.fit(e.s.points)
	}
	e.Repaint()
}

// Color draws the symbol in col rather than the theme's text color, as
// SwiftUI's foregroundStyle: a color of style.Palette follows the theme.
func (e SymbolElement) Color(col style.Color) SymbolElement {
	if e.s != nil {
		e.s.color = col
		e.Repaint()
	}
	return e
}

// Scale draws a symbol sized by Points smaller or larger beside its text, its
// strokes as heavy, as SwiftUI's imageScale: a sidebar's icons are
// LargeScale.
func (e SymbolElement) Scale(sc Scale) SymbolElement {
	if e.s != nil {
		e.s.scale = sc
		e.refit()
	}
	return e
}

// Hierarchical draws the symbol's first layer in its color and those behind
// it in less of the same, as SwiftUI's symbolRenderingMode(.hierarchical).
func (e SymbolElement) Hierarchical() SymbolElement { return e.as(Hierarchical) }

// Multicolor draws the symbol in the system's own colors for it, and the
// layers that have none in its Color, as SwiftUI's
// symbolRenderingMode(.multicolor).
func (e SymbolElement) Multicolor() SymbolElement { return e.as(Multicolor) }

// Palette draws the symbol's layers each in a color of its own, the first
// layer in the first, as SwiftUI's foregroundStyle of several styles. Colors
// of style.Palette and of style.LightDark follow the theme.
//
//	sfsymbols.Symbol("checkmark.circle.fill").Palette(white, green) // a white mark on green
func (e SymbolElement) Palette(layers ...style.Color) SymbolElement {
	if e.s != nil {
		e.s.layers = layers
	}
	return e.as(Palette)
}

func (e SymbolElement) as(m Mode) SymbolElement {
	if e.s != nil {
		e.s.mode = m
		e.Repaint()
	}
	return e
}

// Weight draws the symbol's strokes at w, as SwiftUI's fontWeight.
func (e SymbolElement) Weight(w Weight) SymbolElement {
	if e.s != nil {
		e.s.weight = w
		e.refit()
	}
	return e
}

// Fill draws the symbol's filled variant where it has one ("trash.fill"
// for "trash"), and the symbol itself where it has none, as SwiftUI's
// symbolVariant(.fill).
func (e SymbolElement) Fill() SymbolElement {
	if e.s != nil {
		e.s.fill = true
		e.refit()
	}
	return e
}

// Natural draws the symbol at the size it has beside others of the same
// point size, rather than filling its box: see Options.Natural.
func (e SymbolElement) Natural() SymbolElement {
	if e.s != nil {
		e.s.natural = true
		e.Repaint()
	}
	return e
}

// Fallback draws svg, in the symbol's color, where the system has no such
// symbol.
func (e SymbolElement) Fallback(svg *ui.SVG) SymbolElement {
	if e.s != nil {
		e.s.fallback = svg
		e.Repaint()
	}
	return e
}

func (s *symbol) paint(p *ui.Painter, r ui.Rect) {
	// The bitmap is in the colors as the theme shows them: a change of the
	// theme paints it again, in the new one's.
	d := s.drawing(p.Theme())
	if s.points > 0 {
		if name, m, ok := s.variant(); ok {
			if src, _, ok := Draw(name, max(p.Scale(), 1), d); ok {
				p.Image(src, ui.Rect{X: r.X + (r.W-m.Width)/2, Y: r.Y + (r.H-m.Height)/2, W: m.Width, H: m.Height}, ui.Contain)
				return
			}
		}
	}
	side := min(r.W, r.H)
	if side <= 0 {
		return
	}
	box := ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + (r.H-side)/2, W: side, H: side}
	scale := p.Scale()
	if scale <= 0 {
		scale = 1
	}
	px := int(math.Ceil(float64(side * scale)))
	if s.fill {
		if src, ok := boxed(s.name+".fill", px, s.natural, d); ok {
			p.Image(src, box, ui.Contain)
			return
		}
	}
	if src, ok := boxed(s.name, px, s.natural, d); ok {
		p.Image(src, box, ui.Contain)
		return
	}
	if s.fallback != nil {
		p.Icon(s.fallback, box, s.color)
	}
}
