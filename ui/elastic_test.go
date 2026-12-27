package ui

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// withElastic has touchpads take scroll containers past their ends, as on
// macOS, whatever the platform of the test.
func withElastic(t *testing.T) {
	old := newElastic
	newElastic = newElasticScroller
	t.Cleanup(func() { newElastic = old })
}

// touchpad plays a touchpad's gestures at a point of a Tester, an event a
// frame (16 ms), and reads where content shows after each.
type touchpad struct {
	tt    *Tester
	at    Point
	shows func() float32
}

func (p touchpad) began() float32 {
	return p.send(ScrollEvent{Precise: true, Phase: ScrollBegan})
}
func (p touchpad) moved(dx, dy float32) float32 {
	return p.send(ScrollEvent{DX: dx, DY: dy, Precise: true, Phase: ScrollMoved})
}
func (p touchpad) ended() float32 {
	return p.send(ScrollEvent{Precise: true, Phase: ScrollEnded})
}
func (p touchpad) momentum(dx, dy float32) float32 {
	return p.send(ScrollEvent{DX: dx, DY: dy, Precise: true, Momentum: true})
}
func (p touchpad) send(ev ScrollEvent) float32 {
	p.tt.SendScroll(p.at, ev)
	return p.shows()
}

// frames returns where the content shows in the next n frames.
func (p touchpad) frames(n int) []float32 {
	var at []float32
	for range n {
		p.tt.Frame()
		at = append(at, p.shows())
	}
	return at
}

// elasticPage is a scroll view 200 by 600 of content h high; shows is how far
// down its content is scrolled, as it shows: under 0 past its top.
func elasticPage(t *testing.T, h float32, opts ...func(Element)) (touchpad, *ScrollState) {
	t.Helper()
	withElastic(t)
	var content Element
	at := NewScrollState()
	tt := NewTester(func() {
		el := ScrollView().TrackScroll(at).Style(style.Width(style.Fill), style.Height(style.Fill))
		for _, fn := range opts {
			fn(el)
		}
		el.Children(func() { Box().Ref(&content).Style(style.Height(h), style.NoShrink(true)) })
	}, 200, 600)
	t.Cleanup(tt.Close)
	return touchpad{tt, Point{100, 300}, func() float32 { return -content.Bounds().Y }}, at
}

func within32(a, b, by float32) bool { return abs32(a-b) <= by }

// Past an end the content follows the fingers less and less far, along
// AppKit's band, stays where they hold it, and springs back as they lift
// to rest at the end, as AppKit's formula has it.
func TestElasticFollowsFingers(t *testing.T) {
	for _, tc := range []struct {
		name string
		way  float32
	}{{"top", -1}, {"bottom", 1}} {
		t.Run(tc.name, func(t *testing.T) {
			p, state := elasticPage(t, 3000)
			end := float32(0)
			if tc.way > 0 {
				end = 2400
				state.ScrollTo(0, end)
				p.tt.Frame()
			}
			past := func(y float32) float32 { return (y - end) * tc.way }
			p.began()
			was, step := float32(0), float32(math.MaxFloat32)
			for i := range 60 {
				y := past(p.moved(0, 40*tc.way))
				if want := band(40*float32(i+1), 600, elasticBand); !within32(y, want, 0.01) {
					t.Fatalf("after %d moves it shows %v past the end, want %v", i+1, y, want)
				}
				if y <= was || y-was >= step {
					t.Fatalf("move %d took it from %v to %v past the end, want on, less far than the %v of the last", i+1, was, y, step)
				}
				was, step = y, y-was
			}
			p.tt.Advance(time.Second)
			if y := past(p.shows()); !within32(y, was, 0.01) {
				t.Errorf("held for a second it went from %v to %v past the end", was, y)
			}
			if state.Y() != end {
				t.Errorf("its offset is %v, want the end, %v", state.Y(), end)
			}
			at := []float32{past(p.ended())}
			for _, y := range p.frames(60) {
				at = append(at, past(y))
			}
			for i, y := range at {
				if want := elasticAt(was, 0, float32(i+1)*0.016); !within32(y, want, 0.51) {
					t.Errorf("%d ms after the lift it shows %v past the end, want %v", (i+1)*16, y, want)
				}
				if i > 0 && y > at[i-1] {
					t.Errorf("springing back it went from %v to %v past the end", at[i-1], y)
				}
			}
			if at[len(at)-1] != 0 || p.tt.FingersMoving() || p.tt.FrameRequested() {
				t.Errorf("a second later it shows %v past the end, moving %v", at[len(at)-1], p.tt.FingersMoving())
			}
		})
	}
}

// flick scrolls p by momentum of v DIPs a second, slowing down as a
// touchpad's, until n events came, and returns where the content showed
// after each.
func (p touchpad) flick(v float32, n int) []float32 {
	d := v * 0.016
	p.began()
	for range 3 {
		p.moved(0, d)
	}
	p.ended()
	var at []float32
	for range n {
		at = append(at, p.momentum(0, d))
		d *= 0.98
	}
	return append(at, p.momentum(0, 0))
}

// Momentum that reaches an end goes past it, as far as it is fast, and
// springs back, while what is left of it goes nowhere: neither into the
// content nor into what is around it.
func TestElasticMomentumHitsEnd(t *testing.T) {
	var ratio float32
	for _, v := range []float32{500, 1000, 2000, 4000} {
		p, state := elasticPage(t, 3000)
		state.ScrollTo(0, v*0.3)
		p.tt.Frame()
		at := p.flick(-v, 60)
		far := float32(0)
		for i, y := range at {
			far = max(far, -y)
			if i > 0 && at[i-1] < 0 && y > 0 {
				t.Errorf("at %v/s it sprang back from %v into the content, %v", v, at[i-1], y)
			}
		}
		// The farthest of v·throw·t·e^(-rate·t) is at t = 1/rate.
		want := v * elasticThrow / elasticRate / math.E
		if far < want*0.6 || far > want {
			t.Errorf("at %v/s it went %v past the end, want at most %v", v, far, want)
		}
		if r := far / v; ratio == 0 {
			ratio = r
		} else if !within32(r/ratio, 1, 0.12) {
			t.Errorf("at %v/s it went %v past the end for each DIP a second, %v at 500/s", v, r, ratio)
		}
		if y := p.shows(); y != 0 || state.Y() != 0 || p.tt.FingersMoving() {
			t.Errorf("at %v/s it rests at %v, offset %v, moving %v", v, y, state.Y(), p.tt.FingersMoving())
		}
	}
}

// Fingers coming down on content springing back hold it where it shows, go
// on from there without a jump, and let it go again, even lifted without
// moving.
func TestElasticCaught(t *testing.T) {
	p, _ := elasticPage(t, 3000)
	p.began()
	for range 30 {
		p.moved(0, -40)
	}
	p.ended()
	back := p.frames(4)
	was := back[3]
	if was >= -5 {
		t.Fatalf("springing back it shows at %v already", was)
	}
	if y := p.began(); y != was {
		t.Fatalf("fingers coming down moved it from %v to %v", was, y)
	}
	for i, y := range p.frames(20) {
		if y != was {
			t.Fatalf("held, it moved from %v to %v in frame %d", was, y, i)
		}
	}
	if y := p.moved(0, -20); y >= was || y < was-20*elasticBand {
		t.Errorf("pulled on by 20 it went from %v to %v, want at most %v on", was, y, 20*elasticBand)
	}
	p.send(ScrollEvent{Precise: true, Phase: ScrollCanceled})
	if y := p.frames(60)[59]; y != 0 {
		t.Errorf("lifted without scrolling, it stays at %v", y)
	}
}

// The fingers turning back take the content back along the band, and on
// into it from its end, with no jump.
func TestElasticTurnsBack(t *testing.T) {
	p, state := elasticPage(t, 3000)
	p.began()
	for range 10 {
		p.moved(0, -40)
	}
	was := p.shows()
	for range 9 {
		y := p.moved(0, 40)
		if y <= was || y > 0 || y-was > 40*elasticBand {
			t.Fatalf("turning back by 40 it went from %v to %v", was, y)
		}
		was = y
	}
	p.moved(0, 40)
	if y := p.moved(0, 40); !within32(y, 40, 0.1) || state.Y() != y {
		t.Errorf("past the band it shows at %v, offset %v, want 40", y, state.Y())
	}
}

// Momentum thrown back into the content from past its end goes there at
// its own speed, rather than along the band or to a spring's rest.
func TestElasticThrownBack(t *testing.T) {
	p, _ := elasticPage(t, 3000)
	p.began()
	for range 30 {
		p.moved(0, -40)
	}
	p.moved(0, 30)
	p.moved(0, 30)
	was := p.ended()
	if was >= 0 {
		t.Fatalf("it shows at %v as the fingers lift", was)
	}
	for i := range 10 {
		y := p.momentum(0, 30)
		if !within32(y-was, 30, 0.6) {
			t.Errorf("momentum event %d of 30 took it from %v to %v", i, was, y)
		}
		was = y
	}
	p.momentum(0, 0)
	if y := p.frames(60)[59]; y != was {
		t.Errorf("it rests at %v, not where the momentum left it, %v", y, was)
	}
	// Momentum that ends short of the content lets the spring have it.
	p, _ = elasticPage(t, 3000)
	p.began()
	for range 30 {
		p.moved(0, -40)
	}
	p.ended()
	p.momentum(0, 2)
	if y := p.frames(60)[59]; y != 0 {
		t.Errorf("after momentum whose end never came it rests at %v", y)
	}
}

// Content that fits its view stays, but with AlwaysBounce, in a scroll
// view and in a list.
func TestElasticContentThatFits(t *testing.T) {
	for _, always := range []bool{false, true} {
		p, _ := elasticPage(t, 100, func(el Element) {
			if always {
				el.AlwaysBounce()
			}
		})
		p.began()
		y := p.moved(0, -100)
		if always && !within32(y, -band(100, 600, elasticBand), 0.01) || !always && y != 0 {
			t.Errorf("AlwaysBounce %v: content that fits shows at %v", always, y)
		}

		tt := NewTester(func() {
			l := List([]int{1, 2}, func(i int) int { return i }, func(i int, _ ListRow) { Textf("row %d", i) })
			l.Style(style.Width(style.Fill), style.Height(style.Fill))
			if always {
				l.AlwaysBounce()
			}
		}, 200, 600)
		defer tt.Close()
		first := func() float32 { r, _ := tt.Find("row 1"); return r.Y }
		at := first()
		pad := touchpad{tt, Point{100, 300}, first}
		pad.began()
		if y := pad.moved(0, -100); (y > at) != always {
			t.Errorf("AlwaysBounce %v: a list that fits went from %v to %v", always, at, y)
		}
	}
}

// A list goes past both ends, at the top by the fingers and at the bottom
// by momentum, though it knows its rows' heights only as they show.
func TestElasticList(t *testing.T) {
	withElastic(t)
	rows := make([]int, 40)
	for i := range rows {
		rows[i] = i
	}
	tt := NewTester(func() {
		List(rows, func(i int) int { return i }, func(i int, _ ListRow) {
			Box().Style(style.Height(30 + float32(i%3)*20)).Children(func() { Textf("row %d", i) })
		}).EstimatedRowHeight(30).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 200, 600)
	defer tt.Close()
	find := func(s string) func() float32 { return func() float32 { r, _ := tt.Find(s); return r.Y } }
	p := touchpad{tt, Point{100, 300}, find("row 0")}
	at := p.shows()
	p.began()
	for i := range 20 {
		if y, want := p.moved(0, -40), at+band(40*float32(i+1), 600, elasticBand); !within32(y, want, 0.51) {
			t.Fatalf("pulled down by %d the first row shows at %v, want %v", 40*(i+1), y, want)
		}
	}
	p.ended()
	if y := p.frames(60)[59]; y != at {
		t.Errorf("let go, the first row rests at %v, want %v", y, at)
	}

	p.shows = func() float32 {
		r, ok := tt.Find("row 39")
		if !ok {
			return math.MaxFloat32
		}
		return r.Y
	}
	ys := p.flick(3000, 80)
	rest := ys[len(ys)-1]
	far := float32(math.MaxFloat32)
	for _, y := range ys {
		far = min(far, y)
	}
	if past := rest - far; past < 8 || past > 3000*elasticThrow/elasticRate/math.E {
		t.Errorf("momentum took the last row %v past where it rests, %v", past, rest)
	}
	if y := p.frames(30)[29]; y != rest {
		t.Errorf("the last row went on from %v to %v", rest, y)
	}
}

// What scrolls sideways goes past its ends sideways: a row, and a list's
// rows with the header that goes with them, as a table's.
func TestElasticSideways(t *testing.T) {
	withElastic(t)
	var content, head Element
	tt := NewTester(func() {
		Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Row().Style(style.Overflow(style.ScrollX), style.Height(100), style.NoShrink(true)).Children(func() {
				Box().Ref(&content).Style(style.Width(1000), style.NoShrink(true))
			})
			head = Row().Style(style.Overflow(style.Clip), style.Height(20), style.NoShrink(true))
			head.Children(func() { Text("head").Style(style.Width(1000), style.NoShrink(true)) })
			List([]int{1, 2}, func(i int) int { return i }, func(i int, _ ListRow) { Textf("row %d", i) }).
				RowWidth(1000).ScrollWith(head).Style(style.Height(100), style.NoShrink(true))
			Table([]int{7}, func(i int) int { return i }, []TableColumn{{Title: "One", Width: 400}, {Title: "Two", Width: 400}},
				func(i, col int) { Textf("cell %d", col) }).Style(style.Height(100), style.NoShrink(true))
		})
	}, 300, 400)
	defer tt.Close()
	x := func(s string) func() float32 {
		return func() float32 { r, _ := tt.Find(s); return r.X }
	}
	for _, tc := range []struct {
		name  string
		y     float32
		shows []func() float32
	}{
		{"row", 50, []func() float32{func() float32 { return content.Bounds().X }}},
		{"list", 150, []func() float32{x("row 1"), x("head")}},
		{"table", 270, []func() float32{x("cell 0"), x("One")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var was []float32
			for _, fn := range tc.shows {
				was = append(was, fn())
			}
			p := touchpad{tt, Point{150, tc.y}, tc.shows[0]}
			p.began()
			for range 10 {
				p.moved(-40, 1)
			}
			want := band(400, 300, elasticBand)
			for i, fn := range tc.shows {
				if by := fn() - was[i]; !within32(by, want, 0.51) {
					t.Errorf("pulled right by 400, part %d moved %v, want %v", i, by, want)
				}
			}
			p.ended()
			p.frames(60)
			for i, fn := range tc.shows {
				if fn() != was[i] {
					t.Errorf("let go, part %d rests at %v, want %v", i, fn(), was[i])
				}
			}
		})
	}
}

// A gesture keeps to the container it scrolls: momentum reaching its end
// bounces there, and the views around it stay. One beginning at its end
// scrolls what is around it, as before.
func TestElasticNested(t *testing.T) {
	withElastic(t)
	outer, inner := NewScrollState(), NewScrollState()
	var content Element
	tt := NewTester(func() {
		ScrollView().TrackScroll(outer).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ScrollView().TrackScroll(inner).Style(style.Height(300), style.NoShrink(true)).Children(func() {
				Box().Ref(&content).Style(style.Height(900), style.NoShrink(true))
			})
			Box().Style(style.Height(2000), style.NoShrink(true))
		})
	}, 200, 400)
	defer tt.Close()
	p := touchpad{tt, Point{100, 100}, func() float32 { return -content.Bounds().Y }}
	far := float32(0)
	for _, y := range p.flick(3000, 80) {
		far = max(far, y)
	}
	if inner.Y() != 600 || outer.Y() != 0 || far <= 605 {
		t.Errorf("momentum took the inner view to %v, showing %v at most, and the outer one to %v; want 600, past it, 0", inner.Y(), far, outer.Y())
	}
	p.began()
	p.moved(0, 40)
	p.moved(0, 40)
	p.ended()
	if outer.Y() != 80 {
		t.Errorf("a gesture beginning at the inner view's end took the outer one to %v, want 80", outer.Y())
	}
}

// A mouse's wheel, and a device telling no phases, stop at the ends. So
// does a swipe between pages, which nothing takes sideways.
func TestElasticOnlyTouchpads(t *testing.T) {
	p, _ := elasticPage(t, 3000)
	for _, ev := range []ScrollEvent{{DY: -80}, {DY: -80, Precise: true}} {
		p.send(ev)
		for _, y := range p.frames(10) {
			if y != 0 {
				t.Fatalf("%+v took it past its end, to %v", ev, y)
			}
		}
	}
	var content Element
	tt := NewTester(func() {
		Row().Style(style.Overflow(style.ScrollX), style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Box().Ref(&content).Style(style.Width(1000), style.NoShrink(true))
		})
	}, 300, 200)
	defer tt.Close()
	swipe := func(phase platform.ScrollPhase, dx float64) bool {
		took := tt.e.event(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 100, Y: 100, DX: dx, Precise: true, Phase: phase, Swipe: true})
		tt.Frame()
		return took
	}
	swipe(platform.ScrollBegan, 0)
	if swipe(platform.ScrollMoved, -40) || content.Bounds().X != 0 {
		t.Errorf("a swipe back at the start was taken, the content at %v", content.Bounds().X)
	}
	swipe(platform.ScrollEnded, 0)
	swipe(platform.ScrollBegan, 0)
	if !swipe(platform.ScrollMoved, 40) || !swipe(platform.ScrollMoved, -80) || content.Bounds().X <= 0 {
		t.Errorf("a scroll that turned back to the start was not taken past it, the content at %v", content.Bounds().X)
	}
}

// Reduce Motion leaves the bounce, as NSScrollView does.
func TestElasticReduceMotion(t *testing.T) {
	p, _ := elasticPage(t, 3000)
	p.tt.SetPreferences(Preferences{ReduceMotion: true})
	p.began()
	for range 10 {
		p.moved(0, -40)
	}
	p.frames(10)
	was := p.shows()
	if y := p.ended(); y >= 0 || y <= was {
		t.Errorf("let go at %v, it shows at %v a frame later, want on its way back", was, y)
	}
}

// Content growing under fingers that hold it past its end goes on as
// content, and following the end keeps to it.
func TestElasticContentGrows(t *testing.T) {
	for _, follow := range []bool{false, true} {
		withElastic(t)
		h := NewSignal[float32](1000)
		var content Element
		at := NewScrollState()
		tt := NewTester(func() {
			el := ScrollView().TrackScroll(at).Style(style.Width(style.Fill), style.Height(style.Fill))
			if follow {
				el.FollowEnd()
			}
			el.Children(func() { Box().Ref(&content).Style(style.Height(h), style.NoShrink(true)) })
		}, 200, 600)
		defer tt.Close()
		at.ScrollTo(0, 400)
		tt.Frame()
		p := touchpad{tt, Point{100, 300}, func() float32 { return -content.Bounds().Y }}
		p.began()
		for range 10 {
			p.moved(0, 40)
		}
		was := p.shows()
		h.Set(1300)
		tt.Frame()
		y := p.shows()
		if follow {
			if !within32(y-was, 300, 0.01) {
				t.Errorf("following its end, content held at %v shows at %v as it grew by 300", was, y)
			}
			continue
		}
		if y != was {
			t.Errorf("content held at %v moved to %v as it grew", was, y)
		}
		if y := p.moved(0, 10); !within32(y, was+10, 0.01) {
			t.Errorf("content that grew went from %v to %v for a move of 10", was, y)
		}
	}
}

// The thumb of the scroll bar shortens at its end by the part of the view
// that shows nothing of the content.
func TestElasticScrollbar(t *testing.T) {
	p, _ := elasticPage(t, 1200)
	_, id := p.tt.e.hitUnder(p.at)
	for p.tt.e.ext[id] == nil || p.tt.e.ext[id].scroll.contentH <= 600 {
		id = p.tt.e.n(id).parent
	}
	thumb := func() Rect { return p.tt.e.barGeometry(id, p.tt.e.absRect(id)).v }
	at := thumb()
	p.began()
	for range 30 {
		p.moved(0, -40)
	}
	over := -p.shows()
	if r := thumb(); r.Y != at.Y || !within32(r.H, at.H*(1-over/600), 0.01) {
		t.Errorf("%v past the top the thumb is %v, want %v as much shorter", over, r, at)
	}
	p.ended()
	p.frames(60)
	if r := thumb(); r != at {
		t.Errorf("back at the top the thumb is %v, want %v", r, at)
	}
}

// A text area goes past its ends as a scroll container does, leaves what
// is around it alone while it does, and passes on a gesture that starts at
// its end the way there.
func TestElasticTextArea(t *testing.T) {
	withElastic(t)
	var area *TextAreaElement
	outer := NewScrollState()
	value := NewSignal(strings.Repeat("line\n", 60))
	tt := NewTester(func() {
		ScrollView().TrackScroll(outer).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Box().Style(style.Height(300), style.NoShrink(true))
			area = TextArea(value).Lines(5, 5)
			area.Style(style.Width(style.Fill), style.NoShrink(true))
			Box().Style(style.Height(900), style.NoShrink(true))
		})
	}, 200, 600)
	defer tt.Close()
	area.ScrollTo(0, 0)
	tt.Frame()
	ed := tt.e.ext[area.node()].widget.(*textEdit)
	r := area.Bounds()
	p := touchpad{tt, Point{r.X + 20, r.Y + 30}, func() float32 { return ed.shownY() }}

	outer.ScrollTo(0, 100)
	tt.Frame()
	p.at.Y -= 100
	p.began()
	if y := p.moved(0, 40); y != 40 || outer.Y() != 100 {
		t.Fatalf("scrolled by 40 the text shows at %v, what is around it at %v, want 40 and 100", y, outer.Y())
	}
	y := p.moved(0, -140)
	if want := band(-100, r.H, elasticBand); !within32(y, want, 0.5) || ed.scrollY != 0 || outer.Y() != 100 {
		t.Errorf("pulled 100 past its top the text shows at %v, scrolled to %v, what is around it at %v, want %v, 0 and 100", y, ed.scrollY, outer.Y(), want)
	}
	if y := p.ended(); y >= 0 {
		t.Errorf("let go it shows at %v at once, want it on its way back", y)
	}
	p.frames(60)
	if y := p.shows(); y != 0 || tt.FrameRequested() {
		t.Errorf("a second later it shows at %v, want at rest at its top", y)
	}

	p.began()
	p.moved(0, -40)
	if ed.shownY() != 0 || outer.Y() != 60 {
		t.Errorf("a gesture from its top up shows the text at %v, what is around it at %v, want 0 and 60", ed.shownY(), outer.Y())
	}
	p.ended()
}

// A text area whose text fits leaves a touchpad's scrolls to what is
// around it.
func TestElasticTextAreaThatFits(t *testing.T) {
	withElastic(t)
	outer := NewScrollState()
	tt := NewTester(func() {
		ScrollView().TrackScroll(outer).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			TextArea(NewSignal("one line")).Lines(5, 5).Style(style.Width(style.Fill), style.NoShrink(true))
			Box().Style(style.Height(900), style.NoShrink(true))
		})
	}, 200, 600)
	defer tt.Close()
	p := touchpad{tt, Point{30, 30}, outer.Y}
	p.began()
	if y := p.moved(0, 40); y != 40 {
		t.Errorf("what is around it scrolled to %v, want 40", y)
	}
	p.ended()
}

// The system slows a fling down and says how far it goes with each event;
// the content goes exactly that far, with the event, and stops with the last
// one: no speed of our own is put on top.
func TestMomentumGoesAsFarAsTheSystemSays(t *testing.T) {
	p, at := elasticPage(t, 9000)
	p.began()
	want := float32(0)
	for range 8 {
		want += 12
		p.moved(0, 12)
	}
	p.ended()
	for d := float32(12); d > 0.2; d *= 0.95 {
		want += d
		if y := p.momentum(0, d); !within32(y, want, 0.51) || !within32(at.Y(), want, 0.01) {
			t.Fatalf("after an event of %v it is at %v and shows at %v, want %v", d, at.Y(), y, want)
		}
	}
	p.momentum(0, 0)
	p.frames(30)
	if !within32(at.Y(), want, 0.01) {
		t.Errorf("it rests at %v, want where the last event left it, %v", at.Y(), want)
	}
}
