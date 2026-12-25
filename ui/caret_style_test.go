package ui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// AppKit's caret, in the theme: rounded, two DIPs wide and in the accent,
// it fades out and in as it blinks, in few steps and at AppKit's times.
func TestMacCaret(t *testing.T) {
	th := *LightTheme()
	th.Background, th.Accent = style.Hex("#ffffff"), style.Hex("#0000ff")
	th.Caret = MacCaret()
	tt := NewTester(func() {
		Current().SetTheme(&th)
		TextInput(NewSignal("")).Label("input").AutoFocus().
			Style(style.Width(200), style.Height(40), style.BorderWidth(0), style.Background(style.Hex("#ffffff"))).FocusRing(false)
	}, 220, 60)
	tt.Frame()

	// How much blue the frame has, a row at a time.
	level := func() (most float64, wide, tall int) {
		img := tt.Image()
		b := img.Bounds()
		cols := map[int]bool{}
		for y := b.Min.Y; y < b.Max.Y; y++ {
			hit := false
			for x := b.Min.X; x < b.Max.X; x++ {
				if c := img.RGBAAt(x, y); c.B > 200 && c.R < 250 {
					most = max(most, float64(255-int(c.R))/255)
					cols[x], hit = true, true
				}
			}
			if hit {
				tall++
			}
		}
		return most, len(cols), tall
	}
	if most, wide, tall := level(); most < 0.99 || wide != 2 || tall < 12 {
		t.Fatalf("the caret shows %.2f, %d by %d, want all of it, 2 wide", most, wide, tall)
	}
	// Every level it goes through, and when it came to it.
	var levels []float64
	var times []time.Duration
	start := tt.Now()
	for tt.Now().Sub(start) < 1800*time.Millisecond {
		tt.Frame()
		if got, _, _ := level(); len(levels) == 0 || got != levels[len(levels)-1] {
			levels, times = append(levels, got), append(times, tt.Now().Sub(start))
		}
	}
	want := []float64{1, 0.72, 0.46, 0.23, 0, 0.23, 0.46, 0.72, 1, 0.72, 0.46, 0.23, 0}
	if len(levels) != len(want) {
		t.Fatalf("it goes through %.2f, want %.2f", levels, want)
	}
	for i := range want {
		if math.Abs(levels[i]-want[i]) > 0.02 {
			t.Fatalf("it goes through %.2f, want %.2f", levels, want)
		}
	}
	near := func(what string, got, want time.Duration) {
		// A frame's time for each turn, which comes with the next one.
		if (got - want).Abs() > 4*refresh {
			t.Errorf("%s takes %v, want %v", what, got, want)
		}
	}
	near("fading out", times[4]-times[1], 100*time.Millisecond)
	near("hiding", times[5]-times[4], 250*time.Millisecond)
	near("a blink", times[9]-times[1], time.Second)
}

// What an app says of an input's caret goes before the theme's.
func TestCaretStyleOfTheInput(t *testing.T) {
	th := *LightTheme()
	th.Caret = MacCaret()
	tt := NewTester(func() {
		Current().SetTheme(&th)
		TextInput(NewSignal("")).Label("input").AutoFocus().Style(style.CaretWidth(5))
	}, 220, 60)
	tt.Frame()
	id := tt.find("input")
	ts := tt.e.textStyleOf(id)
	if w := tt.e.caretWidth(id, &ts); w != 5 {
		t.Errorf("the caret is %v wide, want the input's 5", w)
	}
}

// The selection of a text area reaches the end of its box on the lines it
// goes on past, broken by the width or by a newline, and ends with the text
// on its last, once the theme says so.
func TestSelectionFillsLines(t *testing.T) {
	for _, fills := range []bool{false, true} {
		th := *LightTheme()
		th.SelectionFillsLines = fills
		th.Selection = style.Hex("#00ff00")
		var area *TextAreaElement
		tt := NewTester(func() {
			Current().SetTheme(&th)
			area = TextArea(NewSignal("one two three four five six\nab\ncd"))
			area.Label("area").AutoFocus().FocusRing(false).Style(style.MinWidth(0), style.Width(100), style.Height(120), style.Padding(0), style.BorderWidth(0), style.Radius(0))
		}, 120, 120)
		tt.Frame()
		tt.e.handle(func() { area.SetTextSelection(0, 32) })
		tt.Frame()

		// How far right the selection goes on each of its lines.
		img := tt.Image()
		var ends []int
		lines := tt.e.ext[tt.find("area")].widget.(*textEdit)
		for k := range lines.paras {
			pl := lines.layoutOf(k)
			for i := range pl.Lines {
				y, far := int(lines.paraTop(k)+pl.Lines[i].Y+1), 0
				for x := range 120 {
					if c := img.RGBAAt(x, y); c.G > 200 && c.R < 100 {
						far = x + 1
					}
				}
				ends = append(ends, far)
			}
		}
		if len(ends) < 4 {
			t.Fatalf("the text takes %d lines, want it to wrap", len(ends))
		}
		last := len(ends) - 1
		for i, end := range ends[:last] {
			if full := end == 100; full != fills {
				t.Errorf("fills %v: line %d is selected to %d of 100", fills, i, end)
			}
		}
		if ends[last] == 0 || ends[last] > 40 {
			t.Errorf("fills %v: the last line is selected to %d, want to its text's end", fills, ends[last])
		}
	}
}

// The caret at the end of a full line stands in the area's padding, as in
// AppKit's text views: a wide one takes no room from the lines, which wrap as
// a Text as wide does. Without padding they leave it the room it needs.
func TestWideCaretLeavesLinesTheirWidth(t *testing.T) {
	const words = "one two three four five six"
	var text Element
	tt := NewTester(func() {
		Column().Style(style.Align(style.Start)).Children(func() { text = Text(words) })
	}, 600, 60)
	tt.Frame()
	full := text.Bounds().W

	lines := func(padding style.Attr, more float32, dir Direction) int {
		th := *LightTheme()
		th.Caret = MacCaret()
		var area *TextAreaElement
		var line Element
		tt := NewTester(func() {
			Current().SetTheme(&th)
			Column().Direction(dir).Style(style.Align(style.Start)).Children(func() {
				line = Text(words)
				area = TextArea(NewSignal(words)).Lines(1, 5)
				area.Style(style.Width(full+more), style.MinWidth(0), style.MinHeight(0), padding, style.BorderWidth(0))
			})
		}, 600, 200)
		tt.Frame()
		return int(area.Bounds().H/line.Bounds().H + 0.5)
	}
	for _, c := range []struct {
		name string
		pad  style.Attr
		more float32
		dir  Direction
		want int
	}{
		{"in its padding", style.Padding(0, 8), 16, LeftToRight, 1},
		{"in its padding, right to left", style.Padding(0, 8), 16, RightToLeft, 1},
		{"with one point of it", style.Padding(0, 1, 0, 0), 1 + 1, LeftToRight, 1},
		{"with one point of it and none to spare", style.Padding(0, 1, 0, 0), 1, LeftToRight, 2},
		{"padded where it is not", style.Padding(0, 0, 0, 8), 8, LeftToRight, 2},
		{"without padding", style.Padding(0), 0, LeftToRight, 2},
	} {
		if got := lines(c.pad, c.more, c.dir); got != c.want {
			t.Errorf("%s, the words take %d lines, want %d", c.name, got, c.want)
		}
	}
}
