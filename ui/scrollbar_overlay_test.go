package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// On a desktop whose bars are overlays (Preferences.OverlayScrollbars), as
// macOS's with a touchpad, bars of no Show of their own show only as their
// view scrolls. One that asks for them on hover has them, and turning the
// desktop to bars that always show, and back, follows at once.
func TestOverlayScrollbars(t *testing.T) {
	thumb := style.RGB(200, 10, 20)
	look := ScrollbarStyle{TrackWidth: 20, ThumbWidth: 8, Square: true, Flush: true, MinLength: 40, Thumb: thumb}
	tt, sc := scrollerTester(look, nil)
	shown := func() bool { return pixelAt(tt.Image(), 140, 90, 30) == asRGBA(thumb) }

	tt.SetPreferences(Preferences{OverlayScrollbars: true})
	tt.MoveTo(Point{50, 50})
	if shown() {
		t.Error("the bar shows as the pointer rests over the container")
	}
	tt.Scroll(Point{50, 50}, 0, 10)
	if !shown() {
		t.Error("the bar does not show as the container scrolls")
	}
	passBars(tt, barFlashHold)
	if shown() {
		t.Error("the bar stays after the container scrolled, with the pointer over it")
	}
	if tt.FrameRequested() {
		t.Error("a bar gone asks for frames")
	}

	tt.SetPreferences(Preferences{AlwaysShowScrollbars: true})
	if !shown() {
		t.Error("a desktop that always shows bars does not")
	}
	tt.SetPreferences(Preferences{OverlayScrollbars: true})
	if shown() {
		t.Error("the bar stays as the desktop turned to overlays")
	}

	look.Show = ScrollbarsOnHover
	sc.ScrollbarStyle(look)
	tt.Frame()
	if !shown() {
		t.Error("a bar shown on hover does not show under the pointer")
	}
}

// Fingers resting on a touchpad show an overlay bar while they rest, and it
// goes a moment after they lift, as AppKit's.
func TestOverlayScrollbarsFingersRest(t *testing.T) {
	withElastic(t)
	thumb := style.RGB(200, 10, 20)
	tt, _ := scrollerTester(ScrollbarStyle{TrackWidth: 20, ThumbWidth: 8, Square: true, Flush: true, MinLength: 40, Thumb: thumb}, nil)
	shown := func() bool { return pixelAt(tt.Image(), 140, 90, 30) == asRGBA(thumb) }
	tt.SetPreferences(Preferences{OverlayScrollbars: true})
	at := Point{50, 50}
	tt.SendScroll(at, ScrollEvent{Precise: true, Phase: ScrollBegan})
	if !shown() {
		t.Error("the bar does not show as fingers come down")
	}
	passBars(tt, 10*barFlashHold)
	if !shown() {
		t.Error("the bar went as the fingers rest")
	}
	tt.SendScroll(at, ScrollEvent{Precise: true, Phase: ScrollCanceled})
	if !shown() {
		t.Error("the bar went at once as the fingers lifted")
	}
	passBars(tt, barFlashHold)
	if shown() {
		t.Error("the bar stays after the fingers lifted")
	}
}

// A text area's overlay bar shows as its text scrolls, takes no press while
// it does not show, and stays under the pointer.
func TestOverlayScrollbarsTextArea(t *testing.T) {
	text := NewSignal("")
	var long string
	for range 60 {
		long += "line\n"
	}
	text.Set(long)
	var area Element
	tt := NewTester(func() {
		area = TextArea(text).Style(style.Width(200), style.Height(100))
	}, 200, 100)
	defer tt.Close()
	ed := tt.e.ext[area.id].widget.(*textEdit)
	r := tt.e.absRect(area.id)
	shown := func() bool {
		tt.Image()
		return ed.ownBarAlpha() > 0
	}
	if !shown() {
		t.Error("the bar of a desktop without overlays does not show")
	}
	tt.SetPreferences(Preferences{OverlayScrollbars: true})
	mid := Point{r.X + r.W/2, r.Y + r.H/2}
	tt.MoveTo(mid)
	if shown() {
		t.Error("the bar shows as the pointer rests over the text")
	}
	bar := Point{r.X + r.W - areaBarInset - areaBarWidth/2, r.Y + r.H*0.7}
	tt.Press(bar, 0)
	tt.Release(bar)
	if ed.scrollY != 0 {
		t.Errorf("a press on a bar that does not show scrolled to %v", ed.scrollY)
	}
	tt.Scroll(mid, 0, 30)
	if !shown() {
		t.Error("the bar does not show as the text scrolls")
	}
	tt.MoveTo(bar)
	passBars(tt, 10*barFlashHold)
	if !shown() {
		t.Error("the bar went from under the pointer")
	}
	tt.MoveTo(mid)
	passBars(tt, barFlashHold)
	if shown() || tt.FrameRequested() {
		t.Error("the bar stays after the pointer left it")
	}
}
