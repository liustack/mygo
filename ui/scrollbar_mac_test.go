package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// macBars makes a list of 1000 DIPs in a view of 200×200 whose bars look as
// AppKit's, and returns it and where its bar is.
func macBars(t *testing.T, o TesterOptions) (*Tester, nodeID, func() scrollGeometry) {
	t.Helper()
	th := *LightTheme()
	th.ScrollbarStyle = MacScrollbar(false)
	tt := NewTesterWith(func() {
		Current().SetThemes(&th, &th)
		ScrollView().Label("list").Style(style.Width(200), style.Height(200)).Children(func() {
			Box().Style(style.Height(1000), style.Shrink(0))
		})
	}, 200, 200, o)
	id := tt.find("list")
	return tt, id, func() scrollGeometry { return tt.e.barGeometry(id, tt.e.absRect(id)) }
}

// The sizes are NSScroller's on macOS 27: a thumb of 6 DIPs, 3 from the
// edges, 11 wide once the pointer came over it for an eighth of a second, on
// a track that comes with it, and so until it goes.
func TestMacScrollbarWidens(t *testing.T) {
	tt, id, bar := macBars(t, TesterOptions{Preferences: Preferences{OverlayScrollbars: true}})
	near := func(what string, got, want Rect) {
		t.Helper()
		if abs32(got.X-want.X) > 0.1 || abs32(got.Y-want.Y) > 0.1 || abs32(got.W-want.W) > 0.1 || abs32(got.H-want.H) > 0.1 {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	tt.Scroll(Point{50, 50}, 0, 10)
	thin := 194 * float32(200) / 1000
	near("the thumb as the list scrolls", bar().v, Rect{191, 3 + (194-thin)*10/800, 6, thin})
	tt.MoveTo(Point{194, 20})
	tt.Advance(46 * time.Millisecond)
	if w := bar().v.W; w <= 6.5 || w >= 10.5 {
		t.Errorf("the thumb is %v wide halfway, want between 6 and 11", w)
	}
	tt.Advance(100 * time.Millisecond)
	near("the thumb under the pointer", bar().v, Rect{186, 3 + (194-thin)*10/800, 11, thin})
	if got := pixelAt(tt.Image(), 200, 191, 150); got.R > 250 || got.R < 235 {
		t.Errorf("no track under the thumb: %v", got)
	}
	tt.Advance(5 * time.Second)
	if tt.e.barFlashAlpha(id) == 0 && !tt.e.barsShown(id, tt.e.ext[id]) {
		t.Error("the bar went with the pointer over it")
	}
	if tt.FrameRequested() {
		t.Error("a bar at rest asks for frames")
	}
	tt.MoveTo(Point{50, 50})
	tt.Advance(400 * time.Millisecond)
	near("the thumb after the pointer left", bar().v, Rect{186, 3 + (194-thin)*10/800, 11, thin})
	tt.Advance(time.Second)
	near("the thumb of a bar gone", bar().v, Rect{191, 3 + (194-thin)*10/800, 6, thin})
	if tt.FrameRequested() {
		t.Error("a bar gone asks for frames")
	}
}

// With "Show scroll bars: Always" they are as wide as under the pointer, and
// have their track.
func TestMacScrollbarAlwaysShown(t *testing.T) {
	tt, _, bar := macBars(t, TesterOptions{Preferences: Preferences{AlwaysShowScrollbars: true}})
	if got := bar().v; got.X != 186 || got.W != 11 {
		t.Errorf("the thumb is at %v, want at 186, 11 wide", got)
	}
	if got := pixelAt(tt.Image(), 200, 191, 150); got.R > 250 || got.R < 235 {
		t.Errorf("no track under the thumb: %v", got)
	}
}

// A press on the track goes a page as NSScroller does: all of the view but
// 10 DIPs, over a moment. With "Click in the scroll bar to: Jump to the spot
// that's clicked", or Option, the thumb comes to the pointer, and goes on
// with it.
func TestMacScrollbarTrackPress(t *testing.T) {
	if !platform.MacKeys {
		t.Skip("AppKit's")
	}
	tt, id, bar := macBars(t, TesterOptions{Preferences: Preferences{AlwaysShowScrollbars: true}})
	at := func() float32 { return tt.e.ext[id].scroll.scrollY }
	tt.Press(Point{190, 150}, 0)
	if y := at(); y <= 0 || y >= 190 {
		t.Errorf("a frame after the press the list is at %v, want on its way", y)
	}
	tt.Advance(300 * time.Millisecond)
	if y := at(); y != 190 {
		t.Errorf("a press on the track went to %v, want 190", y)
	}
	tt.Release(Point{190, 150})
	jump := func(what string, mods Modifiers) {
		t.Helper()
		tt.e.scrollBy(id, 0, -1000)
		tt.Frame()
		tt.HoldModifiers(mods)
		tt.PressButton(Point{190, 150}, 0, 1)
		if v := bar().v; abs32(v.Y+v.H/2-150) > 1 {
			t.Errorf("%s: the thumb is at %v, want its middle at 150", what, v)
		}
		was := at()
		tt.MoveTo(Point{190, 160})
		if at() <= was {
			t.Errorf("%s: the thumb does not go on with the pointer", what)
		}
		tt.ReleaseButton(Point{190, 160}, 0)
		tt.HoldModifiers(0)
	}
	jump("with Option", Alt)
	tt.SetPreferences(Preferences{AlwaysShowScrollbars: true, ScrollbarJumps: true})
	jump("with the setting", 0)
}

// A text area's bar is as the lists' beside it.
func TestMacScrollbarTextArea(t *testing.T) {
	th := *LightTheme()
	th.ScrollbarStyle = MacScrollbar(false)
	v := NewSignal(strings.Repeat("line\n", 60))
	tt := NewTesterWith(func() {
		Current().SetThemes(&th, &th)
		TextArea(v).Label("area").Style(style.Width(200), style.Height(200), style.Padding(0), style.BorderWidth(0))
	}, 200, 200, TesterOptions{Preferences: Preferences{OverlayScrollbars: true}})
	id := tt.find("area")
	bar := func() scrollGeometry {
		return tt.e.ext[id].widget.(ownBars).ownBarGeometry(tt.e.absRect(id))
	}
	tt.Scroll(Point{50, 50}, 0, 10)
	if v := bar().v; v.X != 191 || v.W != 6 || v.Y < 3 {
		t.Errorf("the thumb is at %v, want at 191, 6 wide", v)
	}
	tt.Scroll(Point{50, 50}, 0, 1e5)
	tt.Advance(100 * time.Millisecond)
	if v := bar().v; abs32(v.Y+v.H-197) > 0.1 {
		t.Errorf("at the end the thumb ends at %v, want 197", v.Y+v.H)
	}
	tt.MoveTo(Point{194, 20})
	tt.Advance(200 * time.Millisecond)
	if v := bar().v; v.X != 186 || v.W != 11 {
		t.Errorf("under the pointer the thumb is at %v, want at 186, 11 wide", v)
	}
	if got := pixelAt(tt.Image(), 200, 191, 50); got.R > 250 || got.R < 235 {
		t.Errorf("no track under the thumb: %v", got)
	}
}
