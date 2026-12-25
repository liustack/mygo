package ui

import (
	"time"

	"github.com/egoist/mygo/style"
)

// blinkInterval is how long a text input's caret shows, and then hides,
// as it blinks: AppKit's.
const blinkInterval = 530 * time.Millisecond

// blinkFor is how long the caret blinks after a key typed, a move of the
// caret or the focus coming: then it stays shown, and the window sleeps.
const blinkFor = 30 * time.Second

// CaretStyle is how the carets of text inputs look and blink in a theme
// (Theme.Caret). The zero style is a bar of one DIP in the theme's Text,
// with square ends, which shows and hides at once. MacCaret is AppKit's.
type CaretStyle struct {
	// Color colors the caret: the zero color is Text. s.CaretColor goes
	// before it.
	Color style.Color
	// Width is how wide it is: 0 is 1. s.CaretWidth goes before it.
	Width float32
	// Radius rounds its ends.
	Radius float32
	// Show is how long it shows, and Hide how long it hides, as it blinks:
	// 0 is 0.53 seconds. Between the two it fades for Fade, in four steps,
	// so that a caret that fades has the window paint eight frames a second
	// and not sixty.
	Show, Hide, Fade time.Duration
}

// MacCaret is the caret of AppKit's text fields and text views: a rounded bar
// of two DIPs in the accent color, which fades as it blinks once a second, as
// measured on macOS 27.
//
//	t.Caret = ui.MacCaret()
func MacCaret() CaretStyle {
	return CaretStyle{Color: style.Palette.Accent, Width: 2, Radius: 1, Show: 550 * time.Millisecond, Hide: 250 * time.Millisecond, Fade: 100 * time.Millisecond}
}

// caretSteps are how opaque a fading caret is at each step from hidden to
// shown: AppKit's, which it goes through in either direction.
var caretSteps = [...]float32{0, 0.23, 0.46, 0.72, 1}

const caretFull = uint8(len(caretSteps) - 1)

// caretBlink is the blinking of the caret of the text input with the
// focus: step says how much of it shows (caretSteps), coming that it
// fades in, and cancel stops the timer of its next turn. It
// blinks on the window's clock (Context.After's, as a Tester advances
// it), and only while the window has the keyboard: a window in the
// background, or hidden, asks for no frames to blink it.
type caretBlink struct {
	id     nodeID
	step   uint8
	coming bool
	cancel func()
	since  time.Time // when it started blinking, for blinkFor
	due    time.Time // when its next turn is, which the one after counts from
}

// restartBlink shows the caret of id, the input with the focus, for a
// whole blink from now, as after a key typed or a move of the caret.
func (e *engine) restartBlink(id nodeID) {
	b := &e.blink
	if id != e.focused {
		return
	}
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	if b.id != id || b.step != caretFull {
		b.id, b.step = id, caretFull
		e.mark(id, dirtyPaint)
	}
	b.since = e.clock()
	if !e.unfocused {
		b.due = b.since
		e.blinkAfter(e.caretFor(id).show())
	}
}

// blinkAfter has the next turn come d after the last was due: a frame it was
// late by makes a blink no longer. One missed altogether, as the Mac sleeps,
// is not caught up with.
func (e *engine) blinkAfter(d time.Duration) {
	b, now := &e.blink, e.clock()
	if b.due = b.due.Add(d); b.due.Before(now) {
		b.due = now
	}
	b.cancel = e.schedule(b.due.Sub(now), e.blinkTurn)
}

// stopBlink stops blinking the caret of id, which shows none now.
func (e *engine) stopBlink(id nodeID) {
	b := &e.blink
	if b.id != id {
		return
	}
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	b.id, b.step = 0, 0
	e.mark(id, dirtyPaint)
}

// blinkTurn shows or hides the caret, and waits for the next turn, while
// its input has the focus in a window that has the keyboard.
func (e *engine) blinkTurn() {
	b := &e.blink
	b.cancel = nil
	if b.id == 0 || b.id != e.focused || e.unfocused || e.n(b.id).flags&flagRemoved != 0 {
		b.id, b.step = 0, 0
		return
	}
	if e.clock().Sub(b.since) >= blinkFor {
		// It has blinked long enough: it stays shown, asking for no
		// frames until a key or a move starts it again.
		if b.step != caretFull {
			b.step = caretFull
			e.mark(b.id, dirtyPaint)
		}
		return
	}
	switch b.step {
	case caretFull:
		b.coming = false
	case 0:
		b.coming = true
	}
	c := e.caretFor(b.id)
	switch {
	case c.Fade <= 0 && b.coming:
		b.step = caretFull
	case c.Fade <= 0:
		b.step = 0
	case b.coming:
		b.step++
	default:
		b.step--
	}
	e.mark(b.id, dirtyPaint)
	next := c.Fade / time.Duration(caretFull-1)
	switch b.step {
	case caretFull:
		next = c.show()
	case 0:
		next = c.hide()
	}
	e.blinkAfter(next)
}

func (c CaretStyle) show() time.Duration {
	if c.Show > 0 {
		return c.Show
	}
	return blinkInterval
}

func (c CaretStyle) hide() time.Duration {
	if c.Hide > 0 {
		return c.Hide
	}
	return blinkInterval
}

// caretFor is how the caret of the input id looks in its theme.
func (e *engine) caretFor(id nodeID) CaretStyle { return e.themeOf(id).Caret }

// caretWidth is the width of the caret of the input id, whose text style
// is ts: s.CaretWidth, none, hidden, when it is negative, or the theme's.
func (e *engine) caretWidth(id nodeID, ts *textStyle) float32 {
	switch {
	case ts.caretW > 0:
		return ts.caretW
	case ts.caretW < 0:
		return 0
	}
	if w := e.caretFor(id).Width; w > 0 {
		return w
	}
	return 1
}

// paintCaret paints the caret of the input id in r, as much of it as shows
// now: r's width is on whole device pixels already.
func (e *engine) paintCaret(p *Painter, id nodeID, ts *textStyle, r Rect) {
	c := e.caretFor(id)
	color := style.Palette.Text
	if ts.caret.IsSet() {
		color = ts.caret
	} else if c.Color.IsSet() {
		color = c.Color
	}
	if b := &e.blink; b.id == id && b.step != caretFull {
		color = color.Alpha(caretSteps[b.step])
	}
	p.Fill(r, color, min(c.Radius, r.W/2))
}

// caretShown reports whether the caret of the input id shows now.
func (e *engine) caretShown(id nodeID) bool {
	return e.focused == id && !e.unfocused && (e.blink.id != id || e.blink.step > 0)
}

// watchActive has the engine follow whether the window has the keyboard
// (unfocused), as text inputs and selectable texts hide their carets and
// selections without it: their constructors call it, so that apps
// without them link none of it.
func (e *engine) watchActive() {
	if e.activeFn == nil {
		e.activeFn = e.setKeyboard
	}
}

// setActive follows the window taking the keyboard, or losing it
// (unfocused is set).
func (e *engine) setKeyboard(on bool) {
	if e.focused == 0 {
		return
	}
	e.mark(e.focused, dirtyPaint)
	if sc := e.ext[e.focused].scoped(); sc != nil {
		// The texts of a Selectable container paint its selection.
		sc.focus(on)
	} else if sc := e.scopeOfText(e.focused); sc != nil {
		sc.focus(on)
	}
	if on {
		// The caret of the input that blinked before, if it still has
		// the focus: an element with none, as a button or a read-only
		// input, wakes no frames to blink.
		if e.blink.id == e.focused {
			e.restartBlink(e.focused)
		}
	} else if b := &e.blink; b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
}
