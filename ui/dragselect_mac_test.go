package ui

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// A drag that selects scrolls as AppKit's text views do, measured on macOS
// 27: by its distance from the view and 6 more each tenth of a second, and
// not at all within the view, however near its edge.
func TestSelectingScrollsAsAppKits(t *testing.T) {
	if !platform.MacKeys {
		t.Skip("as macOS only")
	}
	long := strings.TrimSuffix(strings.Repeat("line\n", 2000), "\n")
	for _, area := range []bool{true, false} {
		tt := NewTester(func() {
			if area {
				TextArea(NewSignal(long)).Label("view").Style(style.Height(200), style.Width(200))
				return
			}
			ScrollView().Label("view").Style(style.Height(200), style.Width(200)).Children(func() {
				Text(long).Selectable()
			})
		}, 300, 400)
		id := tt.find("view")
		scrolled := func() float32 {
			if ed, ok := tt.e.ext[id].widgetOf().(*textEdit); ok {
				return ed.scrollY
			}
			return tt.e.x(id).scroll.scrollY
		}
		r := tt.e.absRect(id)
		t.Run(fmt.Sprintf("area %v", area), func(t *testing.T) {
			tt.PressButton(Point{r.X + 10, r.Y + 20}, 0, 1)
			tt.MoveTo(Point{r.X + 10, r.Y + r.H - 4})
			tt.Advance(200 * time.Millisecond)
			if y := scrolled(); y != 0 {
				t.Fatalf("inside, 4 from its bottom, it scrolled to %v", y)
			}
			for _, d := range []float32{5, 20, 150} {
				tt.MoveTo(Point{r.X + 10, r.Y + r.H + d})
				from := scrolled()
				tt.Advance(time.Second)
				got, want := float64(scrolled()-from), float64(10*(d+6))
				if math.Abs(got-want) > want*0.05 {
					t.Errorf("%v past the bottom, it goes %.0f in a second, want %.0f", d, got, want)
				}
			}
			tt.ReleaseButton(Point{r.X + 10, r.Y + r.H + 20}, 0)
		})
	}
}
