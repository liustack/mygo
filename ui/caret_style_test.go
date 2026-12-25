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
