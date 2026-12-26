//go:build darwin && !ios

package darwin

import (
	"testing"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/internal/platform"
)

// An app watching its window's events hands the surface a scroll or a pinch
// it found over a native view: the content hears it as its own. Other
// events, and windows without a surface, are not taken.
func TestForwardEvent(t *testing.T) {
	load()
	defer func(f func() bool) { swipeFromScrolls = f }(swipeFromScrolls)
	swipeFromScrolls = func() bool { return false }
	var createScroll func(uintptr, uint32, uint32, int32) uintptr
	purego.RegisterLibFunc(&createScroll, libCG, "CGEventCreateScrollWheelEvent")
	var createKey func(uintptr, uint16, bool) uintptr
	purego.RegisterLibFunc(&createKey, libCG, "CGEventCreateKeyboardEvent")
	var setInt func(uintptr, uint32, int64)
	purego.RegisterLibFunc(&setInt, libCG, "CGEventSetIntegerValueField")
	var setType func(uintptr, uint32)
	purego.RegisterLibFunc(&setType, libCG, "CGEventSetType")
	var setFloat func(uintptr, uint32, float64)
	purego.RegisterLibFunc(&setFloat, libCG, "CGEventSetDoubleValueField")
	var release func(uintptr)
	purego.RegisterLibFunc(&release, libCG, "CFRelease")
	withPool(func() {
		view := msgInitRect(send(class("NSView"), "alloc"), sel("initWithFrame:"), NSRect{Size: NSSize{Width: 400, Height: 300}})
		defer send(view, "release")
		event := func(cg uintptr) uintptr {
			defer release(cg)
			return uintptr(send(class("NSEvent"), "eventWithCGEvent:", cg))
		}
		scroll := createScroll(0, 0, 1, 0) // kCGScrollEventUnitPixel
		setInt(scroll, 97, -30)            // kCGScrollWheelEventPointDeltaAxis2
		setInt(scroll, 99, 2)              // kCGScrollPhaseChanged
		pinch := createScroll(0, 0, 1, 0)
		setType(pinch, 29)             // kCGSEventGesture
		setInt(pinch, 110, 8)          // gesture type: kIOHIDEventTypeZoom
		setFloat(pinch, 113, 0.25)     // how much it grew
		key := createKey(0, 123, true) // the left arrow
		scrolled, pinched, pressed := event(scroll), event(pinch), event(key)

		h := &swipeHandler{}
		w := &window{h: h}
		if w.ForwardEvent(scrolled) {
			t.Error("a window without a surface took a scroll")
		}
		w.surface = &surface{w: w, view: view}
		if !w.ForwardEvent(scrolled) || !w.ForwardEvent(pinched) {
			t.Fatal("the surface did not take a scroll and a pinch")
		}
		if w.ForwardEvent(pressed) {
			t.Error("the surface took a key this way")
		}
		if len(h.events) != 2 || h.events[0].Kind != platform.PointerScroll || h.events[0].DX != 30 || h.events[1].Kind != platform.PointerZoom || h.events[1].Scale != 1.25 {
			t.Errorf("the content heard %+v, want a scroll 30 sideways and a pinch growing a quarter", h.events)
		}
	})
}
