//go:build darwin

package sfsymbols

import (
	"image"
	"math"
	"runtime"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	selSymbolImage = objc.RegisterName("imageWithSystemSymbolName:accessibilityDescription:")
	selSymbolConfg = objc.RegisterName("configurationWithPointSize:weight:scale:")
	selSymbolHier  = objc.RegisterName("configurationWithHierarchicalColor:")
	selSymbolPal   = objc.RegisterName("configurationWithPaletteColors:")
	selSymbolMulti = objc.RegisterName("configurationPreferringMulticolor")
	selSymbolAdd   = objc.RegisterName("configurationByApplyingConfiguration:")
	selColor       = objc.RegisterName("colorWithSRGBRed:green:blue:alpha:")
	selArray       = objc.RegisterName("arrayWithObjects:count:")
	selLook        = objc.RegisterName("appearanceNamed:")
	selLookNow     = objc.RegisterName("currentAppearance")
	selSetLook     = objc.RegisterName("setCurrentAppearance:")
	selSymbolApply = objc.RegisterName("imageWithSymbolConfiguration:")
	selSize        = objc.RegisterName("size")
	selAlignment   = objc.RegisterName("alignmentRect")
	selDrawInRect  = objc.RegisterName("drawInRect:")
	selContextWith = objc.RegisterName("graphicsContextWithCGContext:flipped:")
	selCurrent     = objc.RegisterName("currentContext")
	selSetCurrent  = objc.RegisterName("setCurrentContext:")
	selAlloc       = objc.RegisterName("alloc")
	selInitBytes   = objc.RegisterName("initWithBytes:length:encoding:")
	selRelease     = objc.RegisterName("release")
)

// cgRect is CGRect, which CGContextDrawImage takes by value.
type cgRect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}

// cg holds the CoreGraphics functions the rasterizer calls, once resolved.
var cg struct {
	once         sync.Once
	ok           bool
	space        func() uintptr
	releaseSpace func(space uintptr)
	bitmap       func(data unsafe.Pointer, width, height, bitsPerComponent, bytesPerRow, space uintptr, info uint32) uintptr
	releaseCtx   func(ctx uintptr)
	scale        func(ctx uintptr, x, y float64)

	// poolPush and poolPop are libobjc's autorelease pools.
	poolPush, poolPop uintptr
}

// nsSize is NSSize, which -[NSImage size] returns by value.
type nsSize struct {
	_    structs.HostLayout
	W, H float64
}

// cgPremultipliedLast and cgByteOrder32Big name the pixel format of the
// canvases: 8 bits of red, green, blue and alpha each, in that order.
const (
	cgPremultipliedLast = 1
	cgByteOrder32Big    = 4 << 12
)

const nsUTF8StringEncoding = 4

// maxPx is the most pixels square Image draws a symbol.
const maxPx = 512

// naturalSpan is how many times its point size the ink of
// rectangle.on.rectangle, of the widest symbols, spans (its image, with
// its margins, spans 1.47).
const naturalSpan = 1.25

func loadCG() bool {
	cg.once.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return
		}
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&cg.space, lib, "CGColorSpaceCreateDeviceRGB")
		purego.RegisterLibFunc(&cg.releaseSpace, lib, "CGColorSpaceRelease")
		purego.RegisterLibFunc(&cg.bitmap, lib, "CGBitmapContextCreate")
		purego.RegisterLibFunc(&cg.releaseCtx, lib, "CGContextRelease")
		purego.RegisterLibFunc(&cg.scale, lib, "CGContextScaleCTM")
		libobjc, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		if cg.poolPush, err = purego.Dlsym(libobjc, "objc_autoreleasePoolPush"); err != nil {
			return
		}
		if cg.poolPop, err = purego.Dlsym(libobjc, "objc_autoreleasePoolPop"); err != nil {
			return
		}
		cg.ok = true
	})
	return cg.ok
}

// Available reports whether this system draws SF Symbols at all: whether
// AppKit and CoreGraphics load here. A particular symbol may still be
// missing from an older macOS, and Image says so for it.
func Available() bool { return loadCG() }

// shapeKey names a symbol's shape: its name, its pixels square and its
// options, or, for one ImageAt draws, its font size and scale. tintKey adds
// the color it is drawn in.
type shapeKey struct {
	name          string
	px            int
	natural       bool
	points, scale float32
	weight        Weight
	size          Scale
}

type tintKey struct {
	shapeKey
	r, g, b, a uint8
}

// paintKey is what a symbol drawn in colors of its layers' own is cached by.
type paintKey struct {
	shapeKey
	mode         Mode
	n            int
	colors       [maxLayers][4]uint8
	dark, strong bool
}

// maxLayers is the most layers a symbol has colors for.
const maxLayers = 3

// The caches hold the shapes AppKit drew and the bitmaps tinted from them,
// each up to a limit, past which the least recently used goes: an app
// that animates a symbol's color or size does not grow without end.
const (
	shapeLimit = 256
	tintLimit  = 512
	paintLimit = 256
)

var (
	mu     sync.Mutex
	shapes = newLRU[shapeKey, *image.RGBA](shapeLimit)
	// missing holds the names this macOS has no symbol for, so that a
	// Symbol trying a variant (Fill) does not ask AppKit every frame.
	missing = newLRU[string, struct{}](shapeLimit)
	tinted  = newLRU[tintKey, *ui.Bitmap](tintLimit)
	// painted holds the symbols whose layers have colors of their own, which
	// AppKit draws anew for each set of them.
	painted = newLRU[paintKey, *ui.Bitmap](paintLimit)
	// measured holds the sizes of symbols (Measure).
	measured = newLRU[shapeKey, Metrics](shapeLimit)
)

// Image returns the SF Symbol named name (as "gearshape"), drawn px pixels
// square in col, or false where the system has no such symbol: on another
// OS, or a macOS without it. px is limited to 8 through 512. The result is
// cached, and Image is safe to call from any goroutine.
func Image(name string, px int, col style.Color, o Options) (ui.ImageSource, bool) {
	if !loadCG() {
		return nil, false
	}
	px = min(max(px, 8), maxPx)
	return cached(shapeKey{name: name, px: px, natural: o.Natural, weight: o.Weight}, col, func() (*image.RGBA, bool, bool) {
		return rasterize(name, px, o.Natural, o.Weight)
	})
}

// boxed is Image with the symbol's layers colored as d says.
func boxed(name string, px int, natural bool, d Drawing) (ui.ImageSource, bool) {
	if d.Mode == Monochrome {
		return Image(name, px, d.first(), Options{Natural: natural, Weight: d.Weight})
	}
	if !loadCG() {
		return nil, false
	}
	px = min(max(px, 8), maxPx)
	return layered(shapeKey{name: name, px: px, natural: natural, weight: d.Weight}, d, func() (out *image.RGBA, ok, absent bool) {
		withPool(func() { out, ok, absent = draw(name, px, natural, d) })
		return out, ok, absent
	})
}

// ImageAt returns the SF Symbol named name as AppKit and SwiftUI draw it
// beside text of a font size of points, at scale pixels a point: every
// pixel of the image, whose size Measure gives, is the system's own. It is
// false where the system has no such symbol. The result is cached, and
// ImageAt is safe to call from any goroutine.
func ImageAt(name string, points, scale float32, col style.Color, weight Weight) (ui.ImageSource, bool) {
	src, _, ok := Draw(name, scale, Drawing{Points: points, Weight: weight, Colors: []style.Color{col}})
	return src, ok
}

// Measure returns the size AppKit and SwiftUI give the SF Symbol named name
// beside text of a font size of points, or false where the system has no
// such symbol.
func Measure(name string, points float32, weight Weight) (Metrics, bool) {
	return measure(name, Drawing{Points: points, Weight: weight})
}

// Draw returns the SF Symbol named name as AppKit and SwiftUI draw it beside
// text, in the size, the weight and the colors of d, at scale pixels a
// point, and the size it takes there. Every pixel is the system's own. It is
// false where the system has no such symbol. The result is cached, and Draw
// is safe to call from any goroutine.
func Draw(name string, scale float32, d Drawing) (ui.ImageSource, Metrics, bool) {
	if !loadCG() || d.Points <= 0 || scale <= 0 || d.Points*scale > maxPx {
		return nil, Metrics{}, false
	}
	m, ok := measure(name, d)
	if !ok {
		return nil, m, false
	}
	k := shapeKey{name: name, points: d.Points, scale: scale, weight: d.Weight, size: d.Scale}
	draw := func() (*image.RGBA, bool, bool) { return render(name, scale, d) }
	var src ui.ImageSource
	if d.Mode == Monochrome {
		src, ok = cached(k, d.first(), draw)
	} else {
		src, ok = layered(k, d, draw)
	}
	return src, m, ok
}

// render has AppKit draw a symbol at scale pixels a point.
func render(name string, scale float32, d Drawing) (out *image.RGBA, ok, absent bool) {
	if !loadCG() {
		return nil, false, false
	}
	withPool(func() {
		img, found := symbolImage(name, float64(d.Points), d)
		if !found {
			absent = true
			return
		}
		out, ok = painting(img, float64(scale), d)
	})
	return out, ok, absent
}

func measure(name string, d Drawing) (Metrics, bool) {
	if !loadCG() || d.Points <= 0 {
		return Metrics{}, false
	}
	k := shapeKey{name: name, points: d.Points, weight: d.Weight, size: d.Scale}
	mu.Lock()
	m, ok := measured.get(k)
	_, absent := missing.get(name)
	mu.Unlock()
	if ok || absent {
		return m, ok
	}
	withPool(func() {
		var img objc.ID
		if img, ok = symbolImage(name, float64(d.Points), Drawing{Weight: d.Weight, Scale: d.Scale}); !ok {
			return
		}
		size := objc.Send[nsSize](img, selSize)
		// The alignment rectangle stands on the baseline and reaches the top
		// of the capitals.
		base := objc.Send[cgRect](img, selAlignment).Y
		m = Metrics{Width: float32(size.W), Height: float32(size.H), Baseline: float32(size.H - base)}
	})
	mu.Lock()
	defer mu.Unlock()
	if ok {
		measured.put(k, m)
	} else {
		missing.put(name, struct{}{})
	}
	return m, ok
}

// first is the color of a symbol's first layer.
func (d Drawing) first() style.Color {
	if len(d.Colors) == 0 {
		return style.RGB(0, 0, 0)
	}
	return d.Colors[0]
}

// layered returns the symbol of sk with the layers' colors of d, which draw
// has AppKit draw the first time.
func layered(sk shapeKey, d Drawing, draw func() (out *image.RGBA, ok, absent bool)) (ui.ImageSource, bool) {
	k := paintKey{shapeKey: sk, mode: d.Mode, dark: d.Dark, strong: d.HighContrast}
	for i, c := range d.Colors[:min(len(d.Colors), maxLayers)] {
		k.colors[i], k.n = [4]uint8{c.R, c.G, c.B, c.A}, i+1
	}
	mu.Lock()
	b, ok := painted.get(k)
	_, absent := missing.get(sk.name)
	mu.Unlock()
	if ok || absent {
		return b, ok
	}
	img, ok, absent := draw()
	if ok {
		b = ui.NewBitmap(img)
	}
	mu.Lock()
	defer mu.Unlock()
	if absent {
		missing.put(sk.name, struct{}{})
	}
	if !ok {
		return nil, false
	}
	painted.put(k, b)
	return b, true
}

// cached returns the shape of sk in col, which draw rasterizes the first
// time.
func cached(sk shapeKey, col style.Color, draw func() (out *image.RGBA, ok, absent bool)) (ui.ImageSource, bool) {
	tk := tintKey{shapeKey: sk, r: col.R, g: col.G, b: col.B, a: col.A}
	mu.Lock()
	b, ok := tinted.get(tk)
	coverage, drawn := shapes.get(sk)
	_, absent := missing.get(sk.name)
	mu.Unlock()
	if ok {
		return b, true
	}
	if absent {
		return nil, false
	}
	if !drawn {
		var absent bool
		if coverage, drawn, absent = draw(); !drawn {
			// Only a name AppKit has no symbol for is remembered: another
			// failure may not happen at another size or weight.
			if absent {
				mu.Lock()
				missing.put(sk.name, struct{}{})
				mu.Unlock()
			}
			return nil, false
		}
	}
	b = ui.NewBitmap(tint(coverage, col))
	mu.Lock()
	shapes.put(sk, coverage)
	tinted.put(tk, b)
	mu.Unlock()
	return b, true
}

// canvas makes a bitmap context over pix, w by h pixels, and returns it
// with the function that releases it.
func canvas(pix []byte, w, h int) (uintptr, func()) {
	space := cg.space()
	ctx := cg.bitmap(unsafe.Pointer(&pix[0]), uintptr(w), uintptr(h), 8, uintptr(w*4), space, cgPremultipliedLast|cgByteOrder32Big)
	cg.releaseSpace(space)
	if ctx == 0 {
		return 0, func() {}
	}
	return ctx, func() {
		cg.releaseCtx(ctx)
		runtime.KeepAlive(pix)
	}
}

// rasterize draws the symbol's outline into a px×px canvas, centered and
// inset a little. With natural, every symbol takes one scale, as AppKit
// draws them at one point size: a cross stays smaller than a wide
// rectangle, rather than each filling the box.
func rasterize(name string, px int, natural bool, weight Weight) (out *image.RGBA, ok, absent bool) {
	if !loadCG() {
		return nil, false, false
	}
	withPool(func() { out, ok, absent = draw(name, px, natural, Drawing{Weight: weight}) })
	return out, ok, absent
}

// withPool runs fn in an autorelease pool, for AppKit's temporary objects.
// A pool belongs to its thread: the goroutine stays on one until it pops.
func withPool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p, _, _ := purego.SyscallN(cg.poolPush)
	defer purego.SyscallN(cg.poolPop, p)
	fn()
}

// symbolImage returns AppKit's image of a symbol at a font size, in the
// weight, the scale and the colors of d, inside a pool, or false if it has no
// symbol of the name.
func symbolImage(name string, points float64, d Drawing) (objc.ID, bool) {
	str := nsString(name)
	defer objc.Send[objc.ID](str, selRelease)
	img := objc.Send[objc.ID](objc.ID(objc.GetClass("NSImage")), selSymbolImage, str, objc.ID(0))
	if img == 0 {
		return 0, false
	}
	class := objc.ID(objc.GetClass("NSImageSymbolConfiguration"))
	cfg := objc.Send[objc.ID](class, selSymbolConfg, points, d.Weight.fontWeight(), int(d.Scale)+2) // NSImageSymbolScaleMedium is 2
	switch d.Mode {
	case Hierarchical:
		cfg = objc.Send[objc.ID](cfg, selSymbolAdd, objc.Send[objc.ID](class, selSymbolHier, nsColor(d.first())))
	case Palette:
		cols := []objc.ID{nsColor(d.first())}
		for _, c := range d.Colors[min(1, len(d.Colors)):min(len(d.Colors), maxLayers)] {
			cols = append(cols, nsColor(c))
		}
		list := objc.Send[objc.ID](objc.ID(objc.GetClass("NSArray")), selArray, unsafe.Pointer(&cols[0]), uint(len(cols)))
		runtime.KeepAlive(cols)
		cfg = objc.Send[objc.ID](cfg, selSymbolAdd, objc.Send[objc.ID](class, selSymbolPal, list))
	case Multicolor:
		cfg = objc.Send[objc.ID](cfg, selSymbolAdd, objc.Send[objc.ID](class, selSymbolMulti))
	}
	if sized := objc.Send[objc.ID](img, selSymbolApply, cfg); sized != 0 {
		img = sized
	}
	return img, true
}

// nsColor returns c as an NSColor, inside a pool.
func nsColor(c style.Color) objc.ID {
	part := func(v uint8) float64 { return float64(v) / 255 }
	return objc.Send[objc.ID](objc.ID(objc.GetClass("NSColor")), selColor, part(c.R), part(c.G), part(c.B), part(c.A))
}

// painting is picture in the look and the colors of d.
func painting(img objc.ID, scale float64, d Drawing) (*image.RGBA, bool) {
	if d.Mode != Multicolor {
		return picture(img, scale)
	}
	// The colors of a symbol's own are the current appearance's. It is the
	// thread's, which withPool keeps this goroutine on.
	name := "NSAppearanceNameAqua"
	switch {
	case d.Dark && d.HighContrast:
		name = "NSAppearanceNameAccessibilityDarkAqua"
	case d.Dark:
		name = "NSAppearanceNameDarkAqua"
	case d.HighContrast:
		name = "NSAppearanceNameAccessibilityAqua"
	}
	str := nsString(name)
	defer objc.Send[objc.ID](str, selRelease)
	class := objc.ID(objc.GetClass("NSAppearance"))
	before := objc.Send[objc.ID](class, selLookNow)
	objc.Send[objc.ID](class, selSetLook, objc.Send[objc.ID](class, selLook, str))
	out, ok := picture(img, scale)
	objc.Send[objc.ID](class, selSetLook, before)
	if ok {
		inkBlack(out, d.first())
	}
	return out, ok
}

// inkBlack colors what is black in img: AppKit leaves black, for the view
// to color, the layers that have no color of their own.
func inkBlack(img *image.RGBA, col style.Color) {
	for i := 0; i < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4]
		if p[3] == 0 || p[0]|p[1]|p[2] != 0 {
			continue
		}
		a := uint16(p[3]) * uint16(col.A) / 255
		p[0], p[1], p[2], p[3] = uint8(uint16(col.R)*a/255), uint8(uint16(col.G)*a/255), uint8(uint16(col.B)*a/255), uint8(a)
	}
}

// picture has AppKit draw all of img at scale pixels a point. The image
// holds outlines, which AppKit draws for the pixels of the context: nothing
// scales a bitmap.
func picture(img objc.ID, scale float64) (*image.RGBA, bool) {
	size := objc.Send[nsSize](img, selSize)
	w, h := int(math.Ceil(size.W*scale)), int(math.Ceil(size.H*scale))
	if w <= 0 || h <= 0 {
		return nil, false
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	ctx, done := canvas(out.Pix, w, h)
	if ctx == 0 {
		return nil, false
	}
	cg.scale(ctx, scale, scale)
	class := objc.ID(objc.GetClass("NSGraphicsContext"))
	before := objc.Send[objc.ID](class, selCurrent)
	objc.Send[objc.ID](class, selSetCurrent, objc.Send[objc.ID](class, selContextWith, ctx, false))
	objc.Send[objc.ID](img, selDrawInRect, cgRect{W: size.W, H: size.H})
	objc.Send[objc.ID](class, selSetCurrent, before)
	done()
	return out, true
}

// ink returns the box of the lit pixels of img.
func ink(img *image.RGBA) image.Rectangle {
	b := image.Rectangle{Min: img.Rect.Max, Max: img.Rect.Min}
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			if img.Pix[y*img.Stride+x*4+3] != 0 {
				b.Min.X, b.Max.X = min(b.Min.X, x), max(b.Max.X, x+1)
				b.Min.Y, b.Max.Y = min(b.Min.Y, y), max(b.Max.Y, y+1)
			}
		}
	}
	return b
}

// drawScale is how many pixels a point of the symbols rasterize draws takes,
// those of a Retina screen, which AppKit fits a symbol's outline to.
const drawScale = 2

// draw is rasterize inside the pool. absent says AppKit has no symbol of
// the name; other failures leave it false.
func draw(name string, px int, natural bool, d Drawing) (out *image.RGBA, ok, absent bool) {
	const inset = 0.85
	// The font size to draw at, for the ink to take its share of the box:
	// every symbol at one size with natural, where rectangle.on.rectangle,
	// of the widest, spans naturalSpan times the font size, and it, so
	// every other, fits.
	points := 0.92 * float64(px) / (naturalSpan * drawScale)
	sized := func(points float64) (*image.RGBA, image.Rectangle, bool) {
		img, found := symbolImage(name, points, d)
		if !found {
			absent = true
			return nil, image.Rectangle{}, false
		}
		drawn, ok := painting(img, drawScale, d)
		if !ok {
			return nil, image.Rectangle{}, false
		}
		b := ink(drawn)
		return drawn, b, !b.Empty()
	}
	img, b, ok := sized(points)
	if !ok {
		return nil, false, absent
	}
	limit := inset * float64(px)
	if span := float64(max(b.Dx(), b.Dy())); !natural || span > limit {
		// AppKit fits the outline to pixels, so that its span does not quite
		// follow the font size: measured large, it does.
		_, lb, ok := sized(maxPx / drawScale)
		if !ok {
			return nil, false, absent
		}
		points = limit * (maxPx / drawScale) / float64(max(lb.Dx(), lb.Dy()))
		if img, b, ok = sized(points); !ok {
			return nil, false, absent
		}
	}

	// Its ink in the middle of the box, on whole pixels.
	out = image.NewRGBA(image.Rect(0, 0, px, px))
	at := image.Pt((px-b.Dx())/2, (px-b.Dy())/2)
	for y := range b.Dy() {
		for x := range b.Dx() {
			p := image.Pt(at.X+x, at.Y+y)
			if !p.In(out.Rect) {
				continue
			}
			from := img.Pix[(b.Min.Y+y)*img.Stride+(b.Min.X+x)*4:]
			i := out.PixOffset(p.X, p.Y)
			copy(out.Pix[i:i+4], from[:4])
		}
	}
	return out, true, false
}

// tint colors coverage, whose alpha holds the shape, in col.
func tint(coverage *image.RGBA, col style.Color) *image.RGBA {
	out := image.NewRGBA(coverage.Rect)
	for i := range len(coverage.Pix) / 4 {
		a := uint16(coverage.Pix[i*4+3]) * uint16(col.A) / 255
		out.Pix[i*4+0] = uint8(uint16(col.R) * a / 255)
		out.Pix[i*4+1] = uint8(uint16(col.G) * a / 255)
		out.Pix[i*4+2] = uint8(uint16(col.B) * a / 255)
		out.Pix[i*4+3] = uint8(a)
	}
	return out
}

// nsString makes an owned NSString for s, which the caller releases. It
// copies the bytes, which stay alive until the message returns.
func nsString(s string) objc.ID {
	b := append([]byte(s), 0)
	str := objc.Send[objc.ID](objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), selAlloc), selInitBytes,
		unsafe.Pointer(&b[0]), uintptr(len(s)), uintptr(nsUTF8StringEncoding))
	runtime.KeepAlive(b)
	return str
}
