# Thumbnails

The thumbnail plugin makes a small picture of what is in a file: a photo,
the first page of a PDF or of a presentation, a frame of a video. Quick
Look makes it, as it does for the Finder, so it knows the files of the apps
the user has. It is all Go: no JavaScript package, and nothing to
`mygo.Use`. It works on macOS; elsewhere `Make` fails with
`errors.ErrUnsupported`.

```go
import "github.com/egoist/mygo/plugins/thumbnail"

go func() {
	img, err := thumbnail.Make(ctx, thumbnail.Request{
		Path: path, Width: 320, Height: 320, Scale: 2, // DIPs, and pixels a DIP
	})
	if err != nil {
		return // keep the file's icon and name
	}
	c.Post(func() { shown.Set(ui.NewBitmap(img)) })
}()
```

`Make` waits for the system: call it from a goroutine, not from the main
thread. The picture keeps the shape of what is in the file, within the size
asked for, and is not enlarged. Ending the context has the system stop.

## A picture of the contents, or none

For a file the system cannot show, as an archive or a damaged picture,
`Make` returns `thumbnail.ErrNone`. It never returns the file's icon
instead, so a picture is always of what is in the file.

It is of the file as it is now, and nothing is cached here: an app that
shows many keeps those it needs, by the path, the size and the time the
file was last changed.

## Keeping room for it

`Measure` returns how large what is in a file is, from the head of the file
alone, quick enough to call as a view is made:

```go
w, h, ok := thumbnail.Measure(path) // pixels, or the points of a page
```

It knows pictures, the way up they show, and PDFs. The shape of a video or
of a presentation is that of the picture `Make` returns.
