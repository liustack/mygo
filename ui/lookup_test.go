//go:build darwin && !ios

package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

// A right click selects the word under it unless it is on the selection,
// as in NSTextView on macOS 27, and the menu starts by looking it up.
func TestRightClickSelectsTheWordAndLooksItUp(t *testing.T) {
	const s = "把发布说明写好，再跑 can't"
	for _, kind := range []string{"area", "alone", "container"} {
		v := NewSignal(s)
		tt := NewTester(func() {
			switch kind {
			case "area":
				TextArea(v).Label("area").Style(style.Width(400), style.Height(100), style.FontSize(20))
			case "alone":
				Text(s).Selectable().Style(style.FontSize(20))
			default:
				Column().Selectable().Children(func() { Text(s).Style(style.FontSize(20)) })
			}
		}, 400, 100)
		in := func(i int) Point {
			if kind == "area" {
				id := tt.find("area")
				ed := tt.e.ext[id].widget.(*textEdit)
				x, y, h := ed.caretXY(i)
				x2, _, _ := ed.caretXY(i + 1)
				r := tt.e.absRect(id)
				l, top, _, _ := tt.e.style(id).edges()
				return Point{r.X + l + x + (x2-x)*0.8, r.Y + top + y + h/2}
			}
			p, q := textAt(t, tt, s, i), textAt(t, tt, s, i+1)
			return Point{p.X + (q.X-p.X)*0.8, p.Y}
		}
		tt.RightClickAt(in(1))
		if got := copied(tt); got != "发布" {
			t.Errorf("%s: a right click on the right half of 发 selects %q, want 发布", kind, got)
		}
		if items := tt.Menu(); len(items) == 0 || items[0] != "Look Up “发布”" {
			t.Errorf("%s: the menu is %q, want Look Up “发布” first", kind, items)
		}
		if err := tt.ChooseMenuItem("Look Up “发布”"); err != nil {
			t.Fatal(err)
		}
		up := tt.h.lookedUp
		at := in(1)
		if up.text != "发布" || up.size != 20 || up.at.X > at.X-14 || up.at.X < at.X-18 || up.at.Y < at.Y || up.at.Y > at.Y+14 {
			t.Errorf("%s: looked up %+v, want 发布 from its baseline, left of and below %v", kind, up, at)
		}
		tt.ClickAt(in(1))
		tt.ClickCount(in(1), 2)
		tt.HoldModifiers(Shift)
		tt.ClickAt(in(5))
		tt.HoldModifiers(0)
		tt.RightClickAt(in(3))
		if got := copied(tt); got != "发布说明写" {
			t.Errorf("%s: a right click on the selection leaves %q, want it as it was", kind, got)
		}
		tt.RightClickAt(in(13))
		if got := copied(tt); got != "can't" {
			t.Errorf("%s: a right click past the selection selects %q, want can't", kind, got)
		}
		tt.CloseMenu()
		tt.ClickAt(in(0))
		tt.RightClickAt(Point{390, in(1).Y})
		tt.SetClipboard("")
		if err := tt.ChooseMenuItem("Copy"); err == nil {
			t.Errorf("%s: a right click right of the text selects %q, want nothing", kind, tt.Clipboard())
		}
	}
}

// Look Up is for text there is, none of a password.
func TestLookUpItemOnlyWithText(t *testing.T) {
	a, b := NewSignal(""), NewSignal("hello")
	tt := NewTester(func() {
		Column().Children(func() {
			TextInput(a).Label("empty")
			TextInput(b).Password(true).Label("password")
		})
	}, 300, 200)
	for _, l := range []string{"empty", "password"} {
		if err := tt.RightClick(l); err != nil {
			t.Fatal(err)
		}
		if items := tt.Menu(); len(items) == 0 || slices.Contains(items, "Look Up “hello”") || items[0] != "Cut" {
			t.Errorf("the menu of the %s input is %q, want Cut first", l, items)
		}
	}
}

func TestLookUpLabelIsCutAsAppKits(t *testing.T) {
	for s, want := range map[string]string{
		"one two three four five s":                    "one two three four five s",
		"one two three four five six seven eight nine": "one two three four five six…",
		"把发布说明写好然后再跑一遍测试看看有没有问题如果有就告诉我不要自己改掉它们": "把发布说明写好然后再跑一遍测试看看有没有问题如果有就告诉我…",
	} {
		if got := lookUpLabel(s); got != want {
			t.Errorf("%q is %q, want %q", s, got, want)
		}
	}
}
