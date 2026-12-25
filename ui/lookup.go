package ui

import (
	"strings"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/text"
)

// lookUpHost is a host whose system shows what a text means, by the text:
// its dictionary's entry, a page, a place (macOS's Look Up).
type lookUpHost interface {
	// looksUp reports whether it does, and lookUp shows it of s, whose
	// first baseline starts at p in the window, its font size DIPs high.
	looksUp() bool
	lookUp(s string, p Point, size float32)
}

func (h *windowHost) looksUp() bool {
	_, ok := h.conn.Surface.(platform.LookUpSurface)
	return ok
}

func (h *windowHost) lookUp(s string, p Point, size float32) {
	if l, ok := h.conn.Surface.(platform.LookUpSurface); ok {
		l.LookUp(s, float64(p.X), float64(p.Y), float64(size))
	}
}

// lookUpper is a commander whose selection the menu looks up.
type lookUpper interface {
	// lookUpText returns the text selected, the element its start shows in,
	// and where its first baseline starts in the boxes of the layout.
	lookUpText() (string, nodeID, Point)
}

// lookUpItem adds the item that looks up what is selected, as the menu of
// NSTextView starts with, where the system does and there is anything.
func (m *Menu) lookUpItem(cm commander) {
	l, ok := cm.(lookUpper)
	h, ok2 := m.e.host.(lookUpHost)
	if !ok || !ok2 || !h.looksUp() {
		return
	}
	s, _, _ := l.lookUpText()
	if s = strings.Join(strings.Fields(s), " "); s == "" {
		return
	}
	m.Item(l10n.LookUp(lookUpLabel(s))).OnClick(func() {
		s, id, p := l.lookUpText()
		if strings.TrimSpace(s) == "" {
			return
		}
		at := m.e.windowRect(m.e.posedRect(id, Rect{p.X, p.Y, 0, 0}))
		h.lookUp(s, Point{at.X, at.Y}, m.e.textStyleOf(id).ts.Size)
	})
	m.Separator()
}

// lookUpLabel returns s as short as the item names it, as AppKit's.
func lookUpLabel(s string) string {
	r := []rune(s)
	if len(r) <= 30 {
		return s
	}
	at := 29
	for k := at; k > at-12; k-- {
		if r[k] == ' ' {
			at = k // not inside a word, where spaces part them
			break
		}
	}
	return strings.TrimSpace(string(r[:at])) + "\u2026"
}

// standsAt returns where rune i of l stands on its line's baseline.
func standsAt(l *text.Layout, i int) Point {
	x, y, h := l.Caret(i)
	for k := range l.Lines {
		if ln := &l.Lines[k]; y+h/2 >= ln.Y && y+h/2 < ln.Y+ln.Height {
			return Point{x, ln.Baseline}
		}
	}
	return Point{x, y + h}
}
