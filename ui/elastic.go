package ui

import (
	"math"
	"slices"
	"time"
)

// A touchpad on macOS takes what it scrolls past its ends, as
// NSScrollView does: under the fingers the content follows less and less
// far, and springs back as they lift; momentum that reaches an end goes
// past it by as much as it is fast, and springs back. Fingers coming down
// on content springing back hold it where it shows, and go on from there.
// Reduce Motion leaves it, as AppKit does: the content follows the hand.
//
// AppKit's functions of it are private, and WebKit calls them
// (ScrollingEffectsController.mm, ScrollAnimationRubberBand.mm): these
// are their formulas, and TestElasticAsAppKit compares them.
//
// A gesture, and the momentum after it, keep to the container they
// scrolled first along an axis, as AppKit's do, so that momentum ends at
// that container's end rather than go on in what is around it.
//
// Only macOS has it (elastic_darwin.go sets newElastic): other desktops'
// scroll views stop at their ends, and fingers on a screen have their own
// (touch.go).

const (
	// elasticBand is how far content goes past its end under the fingers,
	// as the coefficient of its rubber band: AppKit's
	// NSScrollingBehaviorHyperbolicCoefficientTrackpad. (Its
	// …CoefficientTouch is the 0.55 of fingers on a screen, bandTouch.)
	elasticBand = 0.075
	// elasticRate and elasticThrow are _NSElasticDeltaForTimeDelta's, by
	// which content springs back: (x + v·elasticThrow·t)·e^(-elasticRate·t)
	// after t seconds from x, going v. Chromium has the same as
	// kRubberbandStiffness 20 over kRubberbandPeriod 1.6, and
	// kRubberbandAmplitude.
	elasticRate  = 20 / 1.6
	elasticThrow = 0.31
	// elasticStill is how long after its last move a scroll stopped, in
	// seconds: WebKit's scrollVelocityZeroingTimeout.
	elasticStill = 0.1
	// elasticAxisDecay is how fast a gesture forgets which way it went, in
	// seconds, to turn from one axis to the other: WebKit's
	// gestureAxisDecayTimeConstant.
	elasticAxisDecay = 0.12
)

// elasticScroller is what a touchpad's gestures do past the ends of
// scroll containers (elastic), behind an interface for the apps of
// platforms without it not to link it.
type elasticScroller interface {
	// follow hears each scroll of a touchpad at p, by dx, dy, before what
	// it scrolls does.
	follow(p Point, dx, dy float32)
	// scroll scrolls what is around hit by a gesture's or its momentum's
	// dx, dy, and reports whether something took it and whether it moved
	// sideways, as engine.scroll, or done false for a scroll that is not
	// its own.
	scroll(hit nodeID, dx, dy float32) (took, sideways, done bool)
	// takes reports whether scroll is to have what goes dy down over the
	// text area id, before the handlers around it.
	takes(id nodeID, dy float32) bool
	// tick moves what springs back on to now, and reports whether
	// something still moves.
	tick(now time.Time) bool
}

// elasticArea is a widget scrolling its own content down, as a text area
// its text, that a touchpad takes past its ends as a scroll container's:
// it shows its content as far past them as the node's overY says.
type elasticArea interface {
	elasticExtent() (off, end float32)
}

// newElastic makes what a touchpad's gestures do past the ends of scroll
// containers, where the platform's own scroll views go past them: nil
// elsewhere.
var newElastic func(e *engine) elasticScroller

type elastic struct {
	e *engine
	// latch is the container the gesture scrolls along each axis, 0
	// across and 1 down, and sum how far it went along each lately.
	latch [2]nodeRef
	sum   [2]float32
	// v is how fast the last scroll went, in DIPs a second, and last when
	// it came, in seconds, 0 before a gesture's first.
	v    [2]float32
	last float64
	// momentum says the last scroll was momentum; spent that a bounce took
	// it, whose rest goes nowhere.
	momentum, spent bool
	pulls           []pull
}

type nodeRef struct {
	id  nodeID
	gen uint32
}

// pull is a container showing its content past its ends.
type pull struct {
	nodeRef
	// over is how far past its ends it shows, on each axis, and raw how
	// far the fingers went to pull it there. side is the end it is past.
	over, raw [2]float32
	side      [2]float32
	// held says the fingers hold it there, or coasting that momentum takes
	// it back into its content, last at coasted. Else it springs back from
	// the place from, going v, since start.
	held, coasting bool
	coasted        time.Time
	from, v        [2]float32
	start          [2]time.Time
}

func newElasticScroller(e *engine) elasticScroller { return &elastic{e: e} }

// elasticAt is where content at x past its end, going v DIPs a second,
// springs back to in t seconds, as _NSElasticDeltaForTimeDelta.
func elasticAt(x, v, t float32) float32 {
	return (x + v*elasticThrow*t) * float32(math.Exp(-elasticRate*float64(t)))
}

func (s *elastic) follow(p Point, dx, dy float32) {
	e, ev := s.e, &s.e.wheel
	now := e.wheelTime / 1000
	if now == 0 {
		now = float64(e.clock().UnixNano()) / 1e9
	}
	switch ev.Phase {
	case ScrollBegan:
		// A gesture whose end went elsewhere holds nothing any more.
		s.letGo([2]float32{})
		*s = elastic{e: e, pulls: s.pulls}
		s.catch(p)
		s.rest(s.over(p))
	case ScrollEnded, ScrollCanceled:
		v := s.v
		if ev.Phase == ScrollCanceled || now-s.last >= elasticStill {
			v = [2]float32{}
		}
		s.letGo(v)
		s.rest(0)
		return
	case ScrollNoPhase:
		if !ev.Momentum {
			return // a wheel's
		}
		if dx == 0 && dy == 0 {
			// The momentum's end.
			s.letGo([2]float32{})
			return
		}
	}
	dt := now - s.last
	lifted := ev.Momentum && !s.momentum
	s.momentum = ev.Momentum
	switch {
	case s.last == 0 || dt >= elasticStill:
		s.v = [2]float32{}
	case lifted, dt <= 0:
		// The first momentum comes right after the last move, much
		// farther than its time says (Chromium's ObserveScrollUpdate).
	default:
		s.v = [2]float32{dx / float32(dt), dy / float32(dt)}
	}
	if s.last != 0 && dt > 0 {
		k := float32(math.Exp(-dt / elasticAxisDecay))
		s.sum[0], s.sum[1] = s.sum[0]*k, s.sum[1]*k
	}
	s.sum[0] += abs32(dx)
	s.sum[1] += abs32(dy)
	s.last = now
}

// catch has the fingers coming down at p hold what springs back there
// where it shows, from where they go on.
func (s *elastic) catch(p Point) {
	e := s.e
	for id := e.aroundDisabled(e.deepHit(p)); id != 0; id = e.n(id).parent {
		u := s.pullOf(id)
		if u == nil {
			continue
		}
		u.held = true
		for axis := range u.over {
			u.raw[axis] = 0
			if u.over[axis] != 0 {
				s.latch[axis] = u.nodeRef
				u.side[axis] = sign32(u.over[axis])
				u.raw[axis] = bandPull(u.over[axis], s.dim(id, axis), elasticBand)
			}
		}
		return
	}
}

// over returns the innermost container around p with somewhere to scroll.
func (s *elastic) over(p Point) nodeID {
	e := s.e
	for id := e.aroundDisabled(e.deepHit(p)); id != 0; id = e.n(id).parent {
		if e.n(id).kind == kindGroup {
			continue
		}
		for axis := range 2 {
			if !s.along(id, axis) {
				continue
			}
			if _, end := s.extent(id, axis); end > 0.5 {
				return id
			}
		}
	}
	return 0
}

// rest shows the bars of id while the fingers are on the touchpad, 0 as
// they left it, as AppKit's overlay scrollers.
func (s *elastic) rest(id nodeID) {
	e := s.e
	was := e.barRest
	if was == id {
		return
	}
	e.barRest = id
	for _, id := range [...]nodeID{was, id} {
		if id != 0 && int(id) < len(e.nodes) && e.n(id).flags&flagRemoved == 0 {
			e.mark(id, dirtyPaint)
			e.barLeft(id)
		}
	}
}

// letGo has what the gesture holds spring back from where it shows, going
// v.
func (s *elastic) letGo(v [2]float32) {
	for i := range s.pulls {
		u := &s.pulls[i]
		if !u.held && !u.coasting {
			continue
		}
		u.held, u.coasting = false, false
		for axis := range u.over {
			u.from[axis], u.v[axis] = u.over[axis], 0
			if u.over[axis] != 0 {
				u.side[axis], u.v[axis] = sign32(u.over[axis]), v[axis]
			}
			u.start[axis] = s.e.clock()
		}
		s.move()
	}
}

// move asks for the frames that move what springs back.
func (s *elastic) move() {
	s.e.fingersMove = true
	s.e.wake()
}

func (s *elastic) scroll(hit nodeID, dx, dy float32) (took, sideways, done bool) {
	e, ev := s.e, &s.e.wheel
	if ev.Phase == ScrollNoPhase && !ev.Momentum || dx == 0 && dy == 0 {
		return false, false, false
	}
	if ev.Momentum && s.spent {
		return true, false, true
	}
	// Down unless it goes more across, as WebKit and Chromium favor it.
	axis := 1
	if s.sum[0] > s.sum[1] {
		axis = 0
	}
	id := s.latch[axis].id
	if id != 0 && (!e.alive(id, s.latch[axis].gen) || e.disabledIn(id, 0)) {
		s.latch[axis], id = nodeRef{}, 0
	}
	if id == 0 {
		if ev.Momentum {
			return false, false, false
		}
		if id = s.find(hit, axis, [2]float32{dx, dy}[axis]); id == 0 {
			return false, false, false
		}
	}
	// Shift turned the scroll sideways already (engine.scroll): the lists
	// take it as it is.
	mods := e.mods
	e.mods &^= Shift
	took, sideways = s.pan(id, [2]float32{dx, dy}, axis)
	e.mods = mods
	e.rehover()
	return took, sideways, true
}

// takes reports whether a gesture going dy down is the text area id's to
// scroll, before the handlers around it: one it scrolls already, or that
// it has room for.
func (s *elastic) takes(id nodeID, dy float32) bool {
	if _, ok := s.e.ext[id].widget.(elasticArea); !ok || !s.along(id, 1) || s.e.wheel.Phase == ScrollNoPhase && !s.e.wheel.Momentum {
		return false
	}
	return s.latch[1].id == id || dy != 0 && s.room(id, 1, dy) > 0
}

// find returns the container around hit that a gesture going d along axis
// scrolls: the innermost that can scroll that way, or where none can, the
// innermost it takes past its end, and 0 for none, or for what scrolls
// itself.
func (s *elastic) find(hit nodeID, axis int, d float32) nodeID {
	e := s.e
	if d == 0 {
		return 0
	}
	past := nodeID(0)
	for id := hit; id != 0; id = e.n(id).parent {
		if xe := e.ext[id]; xe == nil || e.n(id).kind == kindGroup {
			continue
		} else if virtualList(xe) != nil {
			if _, ok := xe.scroll.virt.(wheeler); !ok || xe.scroll.appScroll {
				return 0
			}
		}
		if !s.along(id, axis) {
			continue
		}
		if s.room(id, axis, d) > 0 {
			return id
		}
		if past == 0 && s.stretches(id, axis) {
			past = id
		}
	}
	if axis == 0 && e.wheelSwipe {
		// Nothing scrolls that way: it is the swipe between pages.
		return 0
	}
	return past
}

// pan scrolls id by d, which goes along axis, and what its content does
// not take past its end.
func (s *elastic) pan(id nodeID, d [2]float32, axis int) (took, sideways bool) {
	e := s.e
	e.tipsScrolled(id)
	var moved [2]bool
	for a, left := range d {
		if left == 0 || !s.along(id, a) {
			continue
		}
		u := s.pullOf(id)
		if u != nil && a != axis && u.over[axis] != 0 {
			continue // held past an end, it goes that way alone
		}
		if u != nil && u.over[a] != 0 {
			if a != axis {
				continue
			}
			left = s.pullOn(u, a, left)
			moved[a] = true
		}
		if went := s.content(id, a, left); went != 0 {
			moved[a] = true
			left -= went
			if e.snap != nil {
				e.snap.scrolled(id)
			}
		}
		if abs32(left) < 1e-3 || a != axis || !s.stretches(id, a) || a == 0 && e.wheelSwipe && !moved[0] && s.latch[0].id == 0 {
			continue
		}
		moved[a] = true
		s.past(id, a, left)
	}
	if moved[axis] {
		s.latch[axis] = nodeRef{id, e.n(id).gen}
	}
	return moved[0] || moved[1] || s.latch[axis].id == id, moved[0]
}

// past takes id's content past its end along axis for the d left of a
// scroll there: as far as the fingers pull it, or as the momentum throws
// it, which is spent.
func (s *elastic) past(id nodeID, axis int, d float32) {
	e := s.e
	u := s.pullOf(id)
	if u == nil {
		s.pulls = append(s.pulls, pull{nodeRef: nodeRef{id, e.n(id).gen}})
		u = &s.pulls[len(s.pulls)-1]
	}
	u.side[axis] = sign32(d)
	if !e.wheel.Momentum {
		u.held = true
		u.raw[axis] = d
		u.over[axis] = band(d, s.dim(id, axis), elasticBand)
		s.show(u)
		return
	}
	s.spent = true
	u.from[axis], u.v[axis], u.start[axis] = 0, s.v[axis], e.clock()
	if v := s.v[axis]; v*d > 0 {
		// It passed the end on its way here, before the scroll came.
		u.start[axis] = u.start[axis].Add(-time.Duration(min(d/v, elasticStill) * float32(time.Second)))
	} else {
		u.from[axis], u.v[axis] = band(d, s.dim(id, axis), elasticBand), 0
	}
	s.move()
}

// pullOn scrolls u, past its end along axis, by d, and returns what goes on
// into its content: the fingers along the band, and momentum back over it
// at its own speed, as AppKit has it. Momentum going farther past the end
// is spent: the spring has its speed.
func (s *elastic) pullOn(u *pull, axis int, d float32) (left float32) {
	side, dim := u.side[axis], s.dim(u.id, axis)
	if s.e.wheel.Momentum {
		if d*side > 0 {
			s.spent = true
			return 0
		}
		left = u.over[axis] + d
		u.coasting, u.coasted = true, s.e.clock()
		u.over[axis] = 0
		if left*side > 0 {
			u.over[axis], left = left, 0
		}
		s.show(u)
		s.move()
		return left
	}
	if room := s.room(u.id, axis, side); room > 0 {
		// The content grew there, or went on: it shows as content what
		// showed as past its end.
		u.over[axis] -= s.content(u.id, axis, side*min(room, abs32(u.over[axis])))
		if u.over[axis]*side <= 1e-3 {
			u.over[axis], u.raw[axis] = 0, 0
			s.show(u)
			return d
		}
		u.raw[axis] = bandPull(u.over[axis], dim, elasticBand)
	}
	left = u.raw[axis] + d
	u.raw[axis], u.over[axis] = 0, 0
	if left*side > 0 {
		u.raw[axis], u.over[axis], left = left, band(left, dim, elasticBand), 0
	}
	s.show(u)
	return left
}

// tick springs back what nothing holds.
func (s *elastic) tick(now time.Time) bool {
	kept := s.pulls[:0]
	moving := false
	for i := range s.pulls {
		u := s.pulls[i]
		if !s.e.alive(u.id, u.gen) {
			continue
		}
		if u.held {
			if u.over != ([2]float32{}) {
				kept = append(kept, u)
			}
			continue
		}
		if u.coasting {
			// The momentum's end is told, unless it went elsewhere.
			if s.e.clock().Sub(u.coasted) < time.Duration(elasticStill*float32(time.Second)) {
				if u.over != ([2]float32{}) {
					kept, moving = append(kept, u), true
				}
				continue
			}
			u.coasting, u.from, u.v, u.start = false, u.over, [2]float32{}, [2]time.Time{now, now}
		}
		going := false
		for axis, x := range u.from {
			if x == 0 && u.v[axis] == 0 {
				continue
			}
			t := float32(max(now.Sub(u.start[axis]), 0).Seconds())
			u.over[axis] = elasticAt(x, u.v[axis], t)
			// How fast it goes, for whether what is left of its way shows:
			// passing by its end is not resting there.
			v := elasticAt(u.v[axis]*elasticThrow, 0, t) - elasticRate*u.over[axis]
			if abs32(u.over[axis])+abs32(v)/(elasticRate*math.E) < 0.5/max(s.e.scale, 1) {
				u.over[axis], u.from[axis], u.v[axis] = 0, 0, 0
				continue
			}
			going = true
		}
		s.show(&u)
		if going {
			kept, moving = append(kept, u), true
		}
	}
	clear(s.pulls[len(kept):])
	s.pulls = kept
	return moving
}

// show moves what u holds to where it shows past its ends, and what goes
// sideways with a list's rows with them.
func (s *elastic) show(u *pull) {
	e := s.e
	xe := e.x(u.id)
	if xe.scroll.overX == u.over[0] && xe.scroll.overY == u.over[1] {
		return
	}
	if w, ok := xe.scroll.virt.(sideFollowed); ok && xe.scroll.overX != u.over[0] {
		w.sideWith(func(id nodeID) {
			e.x(id).scrollOf().overX = u.over[0]
			e.mark(id, dirtyPaint|dirtyAccess)
		})
	}
	sc := xe.scrollOf()
	sc.overX, sc.overY = u.over[0], u.over[1]
	e.moved++
	e.flashBars(u.id)
	e.mark(u.id, dirtyPaint|dirtyAccess)
}

// sideFollowed is a virtual container whose rows scroll sideways with
// other elements, as a table's with its header.
type sideFollowed interface {
	sideWith(fn func(id nodeID))
}

// pullOf returns what id shows past its ends, nil for nothing.
func (s *elastic) pullOf(id nodeID) *pull {
	i := slices.IndexFunc(s.pulls, func(u pull) bool { return u.id == id && s.e.alive(id, u.gen) })
	if i < 0 {
		return nil
	}
	return &s.pulls[i]
}

// dim is how long the view of id is along axis, which its rubber band
// stretches over.
func (s *elastic) dim(id nodeID, axis int) float32 {
	if n := s.e.n(id); axis == 1 {
		return n.h
	} else {
		return n.w
	}
}

// along reports whether id is made to scroll along axis.
func (s *elastic) along(id nodeID, axis int) bool {
	e := s.e
	xe := e.ext[id]
	if xe == nil {
		return false
	}
	if virtualList(xe) != nil {
		if axis == 1 {
			return true
		}
		sb, ok := xe.scroll.virt.(sideBar)
		if !ok {
			return false
		}
		_, content, view := sb.barX()
		return content > view
	}
	if _, ok := xe.widget.(elasticArea); ok {
		if axis == 0 {
			return false
		}
		_, end := s.extent(id, axis)
		return end > 0.5
	}
	x, y := e.style(id).scrolls()
	return axis == 0 && x || axis == 1 && y
}

// extent returns how far id is scrolled along axis, and how far it goes.
func (s *elastic) extent(id nodeID, axis int) (off, end float32) {
	n, xe := s.e.n(id), s.e.ext[id]
	if vl := virtualList(xe); vl != nil {
		at, content, view := vl.bar()
		if axis == 0 {
			at, content, view = xe.scroll.virt.(sideBar).barX()
		}
		return float32(at), float32(content - view)
	}
	if a, ok := xe.widget.(elasticArea); ok {
		return a.elasticExtent()
	}
	if axis == 0 {
		return xe.scroll.scrollX, xe.scroll.contentW - n.w
	}
	return xe.scroll.scrollY, xe.scroll.contentH - n.h
}

// room is how far id can scroll along axis the way d goes.
func (s *elastic) room(id nodeID, axis int, d float32) float32 {
	off, end := s.extent(id, axis)
	left := end - off
	if d < 0 {
		left = off
	}
	if w, ok := s.e.ext[id].scroll.virt.(wheeler); ok && axis == 1 {
		// A list knows its ends by the rows it shows, not by the heights
		// of the others, which it estimates.
		if _, y := w.notch(0, d); y == 0 {
			return 0
		}
		return max(left, 1)
	}
	return max(left, 0)
}

// stretches reports whether id goes past its ends along axis: where its
// content overflows, or with AlwaysBounce.
func (s *elastic) stretches(id nodeID, axis int) bool {
	xe := s.e.ext[id]
	if _, end := s.extent(id, axis); end > 0.5 {
		return true
	}
	return xe.more.touch != nil && xe.more.touch.alwaysBounce && (axis == 1 || virtualList(xe) == nil)
}

// content scrolls id's content by d along axis, and returns how far it
// went.
func (s *elastic) content(id nodeID, axis int, d float32) float32 {
	if d == 0 {
		return 0
	}
	e, xe := s.e, s.e.x(id)
	if a, ok := xe.widget.(elasticArea); ok {
		was, _ := a.elasticExtent()
		fn := xe.scroll.onScroll
		e.handle(func() { fn(0, d) })
		at, _ := a.elasticExtent()
		return at - was
	}
	x0, y0 := e.wheelAt(id)
	if virtualList(xe) != nil {
		fn := xe.scroll.onScroll
		e.handle(func() {
			if axis == 0 {
				fn(d, 0)
			} else {
				fn(0, d)
			}
		})
	} else if axis == 0 {
		e.scrollBy(id, d, 0)
	} else {
		e.scrollBy(id, 0, d)
	}
	x, y := e.wheelAt(id)
	if axis == 0 {
		return x - x0
	}
	return y - y0
}

func sign32(x float32) float32 {
	if x < 0 {
		return -1
	}
	return 1
}
