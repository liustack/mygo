//go:build darwin && !ios

package darwin

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/internal/platform"
)

// embedHost is a host of views without a window on the screen: its window
// is an object that keeps a first responder, and the surface's view counts
// the mouse's events it gets.
type embedHost struct {
	h    *webViewScrollHandler
	s    *surface
	took []string
	prev *Backend
}

var theEmbedHost *embedHost

func newEmbedHost(t *testing.T) *embedHost {
	t.Helper()
	load()
	if objc.GetClass("MyGoClipView") == 0 {
		registerClipViewClass()
	}
	if objc.GetClass("MyGoTestSurfaceView") == 0 {
		var ms []objc.MethodDef
		for _, name := range []string{"mouseDown:", "mouseUp:"} {
			ms = append(ms, method(name, func(self id, _ objc.SEL, ev id) { theEmbedHost.took = append(theEmbedHost.took, name) }))
		}
		classDef("MyGoTestSurfaceView", "NSView", nil, ms)
		classDef("MyGoTestWindow", "NSObject", nil, []objc.MethodDef{
			method("firstResponder", func(self id, _ objc.SEL) id { return testFirst }),
			method("makeFirstResponder:", func(self id, _ objc.SEL, r id) bool { testFirst = r; return true }),
		})
	}
	testFirst = 0
	e := &embedHost{h: &webViewScrollHandler{}, prev: theBackend}
	theBackend = New()
	w := &window{b: theBackend, h: e.h, win: send(send(class("MyGoTestWindow"), "alloc"), "init"), view: testView("NSView")}
	e.s = &surface{w: w, view: testView("MyGoTestSurfaceView")}
	w.surface = e.s
	send(w.view, "addSubview:", uintptr(e.s.view))
	theEmbedHost = e
	t.Cleanup(func() {
		w.closeWebViews()
		release(e.s.view)
		release(w.view)
		release(w.win)
		theBackend = e.prev
	})
	return e
}

var testFirst id

func testView(name string) id {
	return msgInitRect(send(class(name), "alloc"), sel("initWithFrame:"), NSRect{Size: NSSize{Width: 400, Height: 300}})
}

func (e *embedHost) embed(t *testing.T, view id) *window {
	t.Helper()
	v, err := e.s.EmbedView(uintptr(view))
	if err != nil {
		t.Fatal(err)
	}
	e.s.PlaceWebViews([]platform.WebViewPlacement{{WebView: v, Frame: platform.RectF{W: 400, H: 300}, Clip: platform.RectF{W: 400, H: 300}, Opacity: 1}})
	return v.(*window)
}

// The keys an embedded view of the app's leaves unhandled reach the
// content, wherever in the view they were pressed: Escape as the key and as
// the command AppKit makes of it, but not Tab, which moves among the views.
func TestEmbeddedViewGivesKeysBack(t *testing.T) {
	e := newEmbedHost(t)
	withPool(func() {
		outer, inner := testView("NSView"), testView("NSView")
		send(outer, "addSubview:", uintptr(inner))
		v := e.embed(t, outer)
		press := func(chars string, code uint16) {
			ev := msgKeyEvent(class("NSEvent"), sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"),
				10 /* NSEventTypeKeyDown */, NSPoint{}, 0, 0, 0, 0, nsString(chars), nsString(chars), false, code)
			send(inner, "keyDown:", uintptr(ev))
		}
		press("\x1b", 53)
		press(" ", 49)
		press("\uf702", 123)
		press("\uf703", 124)
		send(inner, "doCommandBySelector:", uintptr(sel("cancelOperation:")))
		var got []platform.Key
		for _, ev := range e.h.events {
			if ev.Kind != platform.WebViewKey || ev.WebView != platform.WebView(v) {
				t.Fatalf("the content got %+v, want a key of the view", ev)
			}
			got = append(got, ev.Key)
		}
		if want := []platform.Key{platform.KeyEscape, platform.KeySpace, platform.KeyLeft, platform.KeyRight, platform.KeyEscape}; !slices.Equal(got, want) {
			t.Errorf("the content got the keys %v, want %v", got, want)
		}
		e.h.events = nil
		v.Close()
		press("\x1b", 53)
		if len(e.h.events) != 0 {
			t.Errorf("a view closed gave the content %+v", e.h.events)
		}
		release(inner)
		release(outer)
	})
}

// A press an embedded view leaves unhandled is the surface's, with its
// release.
func TestEmbeddedViewGivesPressesBack(t *testing.T) {
	e := newEmbedHost(t)
	withPool(func() {
		view := testView("NSView")
		e.embed(t, view)
		for _, typ := range []uint{1, 2} { // NSEventTypeLeftMouseDown, LeftMouseUp
			ev := msgMouseEvent(class("NSEvent"), sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
				typ, NSPoint{10, 10}, 0, 0, 0, 0, 0, 1, 1)
			send(view, []string{1: "mouseDown:", 2: "mouseUp:"}[typ], uintptr(ev))
		}
		if want := []string{"mouseDown:", "mouseUp:"}; !slices.Equal(e.took, want) {
			t.Errorf("the surface took %v, want %v", e.took, want)
		}
		release(view)
	})
}

// The content takes the keyboard back from an embedded view: asked to, as
// the view is no longer shown, and as it closes. It leaves it alone while
// it has it already.
func TestEmbeddedViewLetsGoOfTheKeyboard(t *testing.T) {
	e := newEmbedHost(t)
	outer, inner := testView("NSView"), testView("NSView")
	withPool(func() {
		send(outer, "addSubview:", uintptr(inner))
		v := e.embed(t, outer)
		for name, let := range map[string]func(){
			"TakeKeyboard": e.s.TakeKeyboard,
			"hidden":       func() { e.s.PlaceWebViews(nil) },
		} {
			testFirst = inner
			let()
			if testFirst != e.s.view {
				t.Errorf("%s: the view keeps the keyboard", name)
			}
			e.s.PlaceWebViews([]platform.WebViewPlacement{{WebView: v, Frame: platform.RectF{W: 400, H: 300}, Clip: platform.RectF{W: 400, H: 300}, Opacity: 1}})
		}
		testFirst = e.s.w.win
		e.s.TakeKeyboard()
		if testFirst != e.s.view {
			t.Error("TakeKeyboard left the keyboard to the window")
		}
		testFirst = e.s.w.view
		e.s.TakeKeyboard()
		if testFirst != e.s.w.view {
			t.Error("TakeKeyboard took the keyboard from what is not embedded")
		}
		testFirst = inner
		v.Close()
		if testFirst != e.s.view {
			t.Error("closed, the view keeps the keyboard")
		}
		if n := len(theBackend.byEmbedded) + len(e.s.w.webViews); n != 0 {
			t.Errorf("%d entries are left of a view closed", n)
		}
	})
	if n := sendInt(outer, "retainCount"); n != 1 {
		t.Errorf("the view closed is retained %d times, want the test's own", n)
	}
	release(inner)
	release(outer)
}
