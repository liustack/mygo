//go:build darwin && !ios

package ui

import "testing"

// Text shown and not edited is selected as in NSTextView, as measured on
// macOS 27: in a Selectable container, and in a text that selects alone.
func TestSelectingShownTextAsNSTextView(t *testing.T) {
	const s = "把发布说明写好，再跑 can't"
	for _, alone := range []bool{false, true} {
		tt := NewTester(func() {
			if alone {
				Text(s).Selectable()
				return
			}
			Column().Selectable().Children(func() { Text(s) })
		}, 400, 100)
		between := func(a, b int, share float32) Point {
			p, q := textAt(t, tt, s, a), textAt(t, tt, s, b)
			return Point{p.X + (q.X-p.X)*share, p.Y}
		}
		want := func(what, text string) {
			t.Helper()
			if got := copied(tt); got != text {
				t.Errorf("alone %v, %s: %q, want %q", alone, what, got, text)
			}
		}
		tt.ClickCount(between(1, 2, 0.8), 2)
		want("a double click on the right half of 发", "发布")
		tt.ClickCount(between(4, 5, 0.8), 2)
		want("a double click on the right half of 明", "说明")
		tt.PressButton(between(1, 2, 0.2), 0, 2)
		tt.MoveTo(between(5, 6, 0.2))
		want("dragged on to the left half of 写", "发布说明")
		tt.MoveTo(between(5, 6, 0.8))
		want("dragged on to the right half of 写", "发布说明写")
		tt.ReleaseButton(between(5, 6, 0.8), 0)
		shift := func(p Point) {
			tt.HoldModifiers(Shift)
			tt.ClickAt(p)
			tt.HoldModifiers(0)
		}
		shift(between(2, 3, 0.1))
		want("Shift and a click inside, near the start", "布说明写")
		shift(between(5, 6, 0.1))
		want("Shift and a click inside, near the end", "布说明")
		shift(between(8, 9, 0.1))
		want("Shift and a click after it", "布说明写好，")
		shift(between(0, 1, 0.1))
		want("Shift and a click before it", "把发布说明写好，")
	}
}

func TestSelectableContainerKeysAsNSTextView(t *testing.T) {
	const s = "把发布说明写好，再跑 can't"
	tt := NewTester(func() { Column().Selectable().Children(func() { Text(s) }) }, 400, 100)
	tt.ClickAt(textAt(t, tt, s, 3))
	for _, c := range []struct {
		mods Modifiers
		key  Key
		want string
	}{
		{Alt | Shift, KeyRight, "说明"}, {Alt | Shift, KeyRight, "说明写"}, {Alt | Shift, KeyLeft, "说明"},
		{Cmd | Shift, KeyRight, "说明写好，再跑 can't"}, {Cmd | Shift, KeyLeft, s},
	} {
		tt.Key(c.mods, c.key)
		if got := copied(tt); got != c.want {
			t.Fatalf("%v+%v: %q, want %q", c.mods, c.key, got, c.want)
		}
	}
}
