//go:build darwin && !ios

package e2e

import (
	"fmt"
	"image"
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
