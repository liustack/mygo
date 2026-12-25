// Package thumbnail shows what is in a file as a small picture: a photo, the
// first page of a PDF or of a presentation, a frame of a video. The system
// makes it, as it does for the Finder (Quick Look on macOS), so it knows
// every kind of file the user's own apps taught it.
//
// It never stands a file's icon in for its contents: a file the system has
// no picture of is ErrNone.
package thumbnail

import (
	"context"
	"errors"
	"image"
	"math"
	"path/filepath"
)

// ErrNone says the system makes no picture of what is in a file, as of an
// archive: show the file's icon and name instead.
var ErrNone = errors.New("thumbnail: the system has no picture of the file's contents")

// Request is the picture of a file to make.
type Request struct {
	// Path is the file; a relative path is resolved against the working
	// directory. A link is followed.
	Path string
	// Width and Height are the most the picture spans, in DIPs. It keeps the
	// shape of what is in the file, so that it fills one of them at most, and
	// is not enlarged.
	Width, Height float32
	// Scale is how many pixels a DIP has where the picture shows
	// (ui.Context's Scale), 1 when zero.
	Scale float32
}

// maxSide is the most pixels a side of a picture has: past it, it is no
// thumbnail.
const maxSide = 4096

// Make has the system make the picture of a file, and waits for it: call it
// from a goroutine of its own, not from the main thread, as a video or a
// presentation takes a while. Its image is of pixels, Width×Scale by
// Height×Scale at most. The error is ErrNone where the system has none,
// ctx's where ctx ends first, which has the system stop, the file system's
// where the file cannot be read, and errors.ErrUnsupported on systems other
// than macOS.
//
//	img, err := thumbnail.Make(ctx, thumbnail.Request{Path: path, Width: 320, Height: 320, Scale: 2})
//	if err == nil {
//		c.Post(func() { shown.Set(ui.NewBitmap(img)) })
//	}
func Make(ctx context.Context, r Request) (*image.RGBA, error) {
	if !(r.Width > 0 && r.Height > 0) || r.Scale < 0 {
		return nil, errors.New("thumbnail: a picture needs a width and a height")
	}
	if r.Scale == 0 {
		r.Scale = 1
	}
	if side := max(r.Width, r.Height) * r.Scale; side > maxSide || math.IsNaN(float64(side)) {
		return nil, errors.New("thumbnail: the picture asked for is too large")
	}
	path, err := filepath.Abs(r.Path)
	if err != nil {
		return nil, err
	}
	r.Path = path
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return generate(ctx, r)
}

// Measure returns how large what is in a file is, for keeping room of its
// shape before its picture is there: the pixels of a picture the way up it
// shows, or the points of the first page of a PDF. It reads the head of the
// file alone, so it is quick enough to call as a view is made. It is false
// for any other file, one that cannot be read, and on systems other than
// macOS: the shape of a video or a presentation is that of its picture.
func Measure(path string) (width, height float64, ok bool) {
	path, err := filepath.Abs(path)
	if err != nil {
		return 0, 0, false
	}
	return measure(path)
}
