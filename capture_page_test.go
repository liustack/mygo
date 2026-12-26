//go:build !js

package mygo

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/egoist/mygo/internal/wait"
)

func TestCapturePage(t *testing.T) {
	for _, main := range []bool{false, true} {
		name := "goroutine"
		if main {
			name = "main"
		}
		t.Run(name, func(t *testing.T) {
			w, fw := testWindow(t, WindowOptions{})
			capture := func() {
				png, err := w.CapturePage()
				if string(png) != "png" || err != nil {
					t.Errorf("CapturePage = %q, %v", png, err)
				}
			}
			if main {
				onMain(capture)
			} else {
				capture()
			}
			want := errors.New("capture failed")
			onMain(func() {
				fw.CaptureCallback = func(reply func([]byte, error)) { reply(nil, want) }
			})
			if png, err := w.CapturePage(); png != nil || !errors.Is(err, want) {
				t.Errorf("CapturePage failure = %q, %v", png, err)
			}
			w.Destroy()
			if png, err := w.CapturePage(); png != nil || !errors.Is(err, errDestroyed) {
				t.Errorf("CapturePage of a destroyed window = %q, %v", png, err)
			}
		})
	}
}

// A native capture may never answer after its window closes. A late reply
// must also fit when the main thread is still handling the closing event.
func TestCapturePageWindowCloses(t *testing.T) {
	for _, main := range []bool{false, true} {
		for _, late := range []string{"never", "same-event", "after-return"} {
			name := "goroutine/" + late
			if main {
				name = "main/" + late
			}
			t.Run(name, func(t *testing.T) {
				w, fw := testWindow(t, WindowOptions{})
				asked := make(chan func([]byte, error), 1)
				onMain(func() {
					fw.CaptureCallback = func(reply func([]byte, error)) { asked <- reply }
				})
				type result struct {
					png []byte
					err error
				}
				done := make(chan result, 1)
				capture := func() {
					png, err := w.CapturePage()
					done <- result{png, err}
				}
				if main {
					go onMain(capture)
				} else {
					go capture()
				}
				reply := wait.For(t, "the native capture request", asked)
				closed := make(chan struct{})
				postMain(func() {
					w.Destroy()
					if late == "same-event" {
						reply([]byte("late png"), nil)
					}
					close(closed)
				})
				wait.For(t, "the closing event to finish", closed)
				r := wait.For(t, "CapturePage to return after closing", done)
				if r.png != nil || !errors.Is(r.err, errDestroyed) {
					t.Errorf("CapturePage after closing = %q, %v", r.png, r.err)
				}
				if late == "after-return" {
					replied := make(chan struct{})
					postMain(func() {
						reply([]byte("late png"), nil)
						close(replied)
					})
					wait.For(t, "the late native reply to finish", replied)
				}
			})
		}
	}
}

// Where the backend takes a screenshot only as it is, it is made as wide as
// asked for, and into a JPEG, on white where the page is clear.
func TestCapturePageAs(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{})
	red := image.NewNRGBA(image.Rect(0, 0, 400, 200))
	for x := range 200 {
		for y := range 200 {
			red.Set(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	var page bytes.Buffer
	if err := png.Encode(&page, red); err != nil {
		t.Fatal(err)
	}
	onMain(func() { fw.CaptureCallback = func(reply func([]byte, error)) { reply(page.Bytes(), nil) } })

	for _, c := range []struct {
		o    CaptureOptions
		as   string
		size image.Point
	}{
		{CaptureOptions{}, "png", image.Pt(400, 200)},
		{CaptureOptions{Width: 100}, "png", image.Pt(100, 50)},
		{CaptureOptions{Quality: 90}, "jpeg", image.Pt(400, 200)},
		{CaptureOptions{Width: 100, Quality: 900}, "jpeg", image.Pt(100, 50)},
	} {
		data, err := w.CapturePageAs(c.o)
		if err != nil {
			t.Fatal(err)
		}
		img, as, err := image.Decode(bytes.NewReader(data))
		if err != nil || as != c.as || img.Bounds().Size() != c.size {
			t.Errorf("%+v gave a %s of %v (%v), want a %s of %v", c.o, as, img, err, c.as, c.size)
			continue
		}
		r, _, _, _ := img.At(c.size.X/4, c.size.Y/2).RGBA()
		_, g, _, a := img.At(c.size.X*3/4, c.size.Y/2).RGBA()
		if r>>8 < 240 || as == "jpeg" && g>>8 < 240 || as == "png" && a != 0 {
			t.Errorf("%+v: red %d, and right of it green %d and alpha %d", c.o, r>>8, g>>8, a>>8)
		}
	}
	want := errors.New("capture failed")
	onMain(func() { fw.CaptureCallback = func(reply func([]byte, error)) { reply(nil, want) } })
	if data, err := w.CapturePageAs(CaptureOptions{Width: 10}); data != nil || !errors.Is(err, want) {
		t.Errorf("a failed one is %q, %v", data, err)
	}
}
