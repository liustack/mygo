# thumbnail

What is in a file, as a small picture, for
[MyGo](https://github.com/egoist/mygo) apps on macOS: a photo, the first
page of a PDF or of a presentation, a frame of a video, made by Quick Look
as it makes them for the Finder.

```go
img, err := thumbnail.Make(ctx, thumbnail.Request{Path: path, Width: 320, Height: 320, Scale: 2})
if errors.Is(err, thumbnail.ErrNone) {
	// The system has no picture of its contents: show its icon and name.
}
```

See [the documentation](../../docs/plugins/thumbnail.md).
