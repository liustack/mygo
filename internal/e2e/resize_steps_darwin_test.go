//go:build darwin && !ios

package e2e

import (
	"fmt"
	"image"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/ui"
)

// TestContentWindowResizedStepByStep widens a window of native UI step by
// step, as an app does to grow it over a while, and checks that the screen
// shows the frame of each size: the squares keep their size. The frames
// were left to a tick of the display link that left them to AppKit in
// turn, so that the window showed its first frame, stretched ever wider,
// until it stopped.
func TestContentWindowResizedStepByStep(t *testing.T) {
	const steps, step = 100, 4 // two steps a frame at 60 Hz, so that every tick finds one
	from := squaresWidth(5)
	w := newWindow(t, mygo.WindowOptions{
		Title: "Resized step by step", Width: from, Height: squaresTall, UseContentSize: true,
		Content: ui.View(func() { squares(ui.NewSignal(5)) }),
	})
	awaitSquares(t, w, from)

	var wrong []string
	for i := 1; i <= steps; i++ {
		mygo.RunOnMain(func() { w.SetContentSize(from+i*step, squaresTall) })
		time.Sleep(6 * time.Millisecond)
		x, width, _ := firstSquare(screenPixels(t, w))
		if abs(x-squareMargin) > 3 || abs(width-squareSide) > 4 { // a frame late is 2 points
			wrong = append(wrong, fmt.Sprintf("step %d: x %d, %d wide", i, x, width))
		}
	}
	if len(wrong) > 0 {
		t.Errorf("the screen stretched the window's frame at %d of %d sizes, the first square %d wide at x %d: %v",
			len(wrong), steps, squareSide, squareMargin, wrong)
	}
}

// TestContentWindowLeavesFullScreen takes a window of native UI out of
// full screen and checks that it draws at the size it goes back to on its
// way there: AppKit moves a picture of the window at that size, which
// showed the frame of the whole screen squeezed into it, the frame of its
// size being drawn only once the window was there.
func TestContentWindowLeavesFullScreen(t *testing.T) {
	width := squaresWidth(5)
	var drawn, atLeave float64 // the width last drawn, and that as the window left; main thread only
	w := newWindow(t, mygo.WindowOptions{
		Title: "Leaves full screen", Width: width, Height: squaresTall, UseContentSize: true,
		Content: ui.View(func() {
			row := squares(ui.NewSignal(5))
			row.Draw(func(_ *ui.Painter, r ui.Rect) { drawn = float64(r.W) })
		}),
	})
	waitOnScreen(w)
	entered := watchFullScreen(t, w)
	var left atomic.Bool
	w.OnLeaveFullScreen(func() { atLeave = drawn; left.Store(true) })
	w.SetFullScreen(true)
	eventually(t, "the window in full screen", entered.Load)
	eventually(t, "the frame of the whole screen", func() (full bool) {
		mygo.RunOnMain(func() { full = drawn > float64(width) })
		return full
	})
	w.SetFullScreen(false)
	eventually(t, "the window out of full screen", left.Load)
	mygo.RunOnMain(func() {
		if atLeave != float64(width) {
			t.Errorf("as the window left full screen, its last frame was %v points wide, not the %d it went back to", atLeave, width)
		}
	})
}

// screenPixels is the window as the screen shows it.
func screenPixels(t *testing.T, w *mygo.Window) *image.RGBA {
	t.Helper()
	var img *image.RGBA
	var ok bool
	mygo.RunOnMain(func() { img, ok = darwin.TestWindowPixels(w.NativeHandle()) })
	if !ok {
		t.Skip("the window server gives no image of the window")
	}
	return img
}

// awaitSquares waits for the screen to show the window width points wide,
// its first square of its size.
func awaitSquares(t *testing.T, w *mygo.Window, width int) {
	t.Helper()
	waitOnScreen(w)
	time.Sleep(200 * time.Millisecond)
	eventually(t, "the window's first frame", func() bool {
		img := screenPixels(t, w)
		_, sw, _ := firstSquare(img)
		return abs(img.Bounds().Dx()-width) <= 1 && abs(sw-squareSide) <= 2
	})
}
