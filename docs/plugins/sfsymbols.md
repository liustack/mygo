# SF Symbols

The sfsymbols plugin draws Apple's SF Symbols for native UI on macOS. The
symbols are read from the running system: AppKit draws each with its own
design and weight, and the plugin copies the pixels into an image. Nothing
of Apple's artwork is in your app or its build. It is all Go: no
JavaScript package, and nothing to `mygo.Use`.

Show one as SwiftUI's `Image(systemName:)` does:

```go
import (
	"github.com/egoist/mygo/plugins/sfsymbols"
	s "github.com/egoist/mygo/style"
)

sfsymbols.Symbol("gearshape")
sfsymbols.Symbol("trash").Size(20).Color(s.Palette.Accent).Weight(sfsymbols.Semibold).Fill()
sfsymbols.Symbol("sparkles").Fallback(sparklesSVG) // where the system has none
```

## Symbol

`Symbol(name)` makes an element that shows the symbol at the theme's
font size, in its text color, drawn at the display's scale so it stays
sharp, and named `name` for assistive technology. Its modifiers chain, as
SwiftUI's:

| sfsymbols | SwiftUI |
|---|---|
| `.Size(24)` | `.font(.system(size: 24))` |
| `.Color(col)` | `.foregroundStyle(col)` |
| `.Weight(sfsymbols.Bold)` | `.fontWeight(.bold)` |
| `.Fill()` | `.symbolVariant(.fill)`: `trash.fill` for `trash`, the symbol itself where it has no filled variant |
| `.Points(17)` | the symbol as AppKit draws it at that font size, pixel for pixel, in a box as wide as the symbol |
| `.Scale(sfsymbols.LargeScale)` | `.imageScale(.large)`, of a symbol sized by `Points` |
| `.Hierarchical()` | `.symbolRenderingMode(.hierarchical)`: the layers behind in less of `Color` |
| `.Palette(white, red)` | `.foregroundStyle(.white, .red)`: each layer in a color of its own |
| `.Multicolor()` | `.symbolRenderingMode(.multicolor)`: the system's own colors, and `Color` for the layers that have none |
| `.Natural()` | the size a symbol has beside others of one point size, rather than filling its box |
| `.Fallback(svg)` | an SVG, in the symbol's color, where the system has no such symbol |

A `SymbolElement` is a `ui.Element` too: `Style`, `Tooltip`, `Label` and
the rest work on it (call `.Size` before `.Style`, as `.Size` sets the
element's base style). Where the system has no symbol of the name (on
another OS, or an older macOS) it draws its fallback, or nothing, at the
same size.

In a row aligned by baselines (`s.Align(s.Baseline)`) a symbol sits on
the text's baseline as SwiftUI's do: its middle goes halfway up the
capital letters of the theme's font at its size.

What it doesn't do, unlike SwiftUI: follow the text color of the element
it is in. It takes the theme's, or `Color`.

### Layers of color

Beside text, size a symbol by `Points`, the font size, and give it the
text's weight: its box is then as wide as the symbol, and every pixel is
AppKit's. `Scale` makes it smaller or larger there with strokes as heavy:
a sidebar's icons are `LargeScale`, those in a row of text the middle one.

A symbol of one color shows what it is on through its holes, so that the
mark in a filled badge is white on a white page and dark on a dark one.
`Palette` keeps the mark white:

```go
sfsymbols.Symbol("checkmark.circle.fill").Points(13).Palette(white, green)
```

The colors may be of `s.Palette`, `s.LightDark` or `s.HighContrast`: the
symbol follows the theme. `Multicolor` takes the system's colors for the
look of the theme.

## Names

`Names()` returns the names of every SF Symbol the running macOS has, in
the order the SF Symbols app shows them (thousands, localized variants
such as `.ar` and `.ja` among them), for a symbol picker or a search. It
reads the system's own catalog, so nothing of Apple's is in your app. The
catalog is not public API: a macOS that moves it gives nil, while
`Symbol` and `Image` still draw the symbols they name. Every other OS
gives nil.

## Image

For drawing with a `ui.Painter`, `Image(name, px, col, opts)` returns the symbol named `name` (as
`"gearshape"`), drawn `px` pixels square in the color `col`, as a
`ui.ImageSource`. It returns false where the system has no such symbol: on
another OS, or on a macOS that lacks it. `Available` reports whether the
system draws SF Symbols at all.

- `Draw(name, scale, drawing)` returns a symbol beside text instead, in the
  size, the weight, the scale and the layers' colors of a `Drawing`, at
  `scale` pixels a point, and the size it takes.
- `opts` holds `Natural` and `Weight`, as Symbol's modifiers.
- `px` is limited to 8 through 512; a Symbol larger than that in pixels
  is scaled up from 512. Draw at two or three times the size in
  DIPs, so that the symbol stays sharp on any display.
- By default the symbol's ink fills its box, centered with a small inset.
  `Options{Natural: true}` draws every symbol at one scale instead, the
  size it has beside others of the same point size: a cross stays smaller
  than a wide rectangle, as SF Symbols balance them.
- Results are cached by name, size, color and options, and the names the
  system has no symbol for too, the least recently used dropped past a
  limit, so an animated color or size doesn't grow
  memory without end. `Image` is safe to call from any goroutine.

Every other OS has no SF Symbols: `Image` returns false there, so keep an
icon of your own to fall back on, and use `ui.Image` or `Painter.Image`
(with `ui.Contain`) for what it returns.

Apps that don't import the plugin don't pay for it.

See `examples/sf-symbols`, which shows every symbol with a search:
`go run ./examples/sf-symbols`.
