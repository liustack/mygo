package mygo

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/draw"

	"github.com/egoist/mygo/internal/platform"
)

// CaptureOptions say how CapturePageAs gives a screenshot. The zero value
// is CapturePage's: a PNG of every pixel.
type CaptureOptions struct {
	// Width is how many pixels wide it is, its height going with it, and 0
	// as many as the page has: twice its points on a Retina display.
	Width int
	// Quality makes it a JPEG, from 1, the smallest, to 100.
	Quality int
}

// CapturePageAs is CapturePage with the width and the format of the
// screenshot, for one that is to be small:
//
//	thumb, err := win.CapturePageAs(mygo.CaptureOptions{Width: 640, Quality: 80})
func (w *Window) CapturePageAs(o CaptureOptions) ([]byte, error) {
	po := platform.CaptureOptions{Width: max(o.Width, 0), Quality: min(max(o.Quality, 0), 100)}
	if po == (platform.CaptureOptions{}) {
		return w.CapturePage()
	}
	var c platform.PageCapturer
	if !w.content {
		c = get(w, func(n platform.Window) platform.PageCapturer {
			if v, ok := n.(*webViewNative); ok {
				c, _ := v.web.(platform.PageCapturer)
				return c
			}
			c, _ := n.(platform.PageCapturer)
			return c
		})
	}
	if c != nil {
		return w.snapshot(func(_ platform.Window, cb func([]byte, error)) { c.CapturePageAs(po, cb) })
	}
	png, err := w.CapturePage()
	if err != nil {
		return nil, err
	}
	return reencode(png, po)
}

// reencode makes a screenshot that is a PNG into what was asked for.
func reencode(data []byte, o platform.CaptureOptions) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("mygo: read the screenshot: %w", err)
	}
	from := img.Bounds()
	to := image.Rect(0, 0, from.Dx(), from.Dy())
	if o.Width > 0 && from.Dx() > 0 {
		to = image.Rect(0, 0, o.Width, max(1, (from.Dy()*o.Width+from.Dx()/2)/from.Dx()))
	}
	out := image.NewRGBA(to)
	if o.Quality > 0 { // which has no alpha
		draw.Draw(out, to, image.White, image.Point{}, draw.Src)
	}
	draw.CatmullRom.Scale(out, to, img, from, draw.Over, nil)
	var b bytes.Buffer
	if o.Quality > 0 {
		err = jpeg.Encode(&b, out, &jpeg.Options{Quality: o.Quality})
	} else {
		err = png.Encode(&b, out)
	}
	return b.Bytes(), err
}
