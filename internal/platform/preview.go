package platform

// PreviewRequest is the files a window previews.
type PreviewRequest struct {
	// Files are absolute paths of files that exist, Index the one shown
	// first.
	Files []string
	Index int
	// Source, if set, returns where a file shows in the content area, in
	// DIPs, and Closed, if set, runs as the preview closes. Both run on
	// the main thread.
	Source func(index int) (Rect, bool)
	Closed func()
}

// Previewer is implemented by the windows of backends whose system
// previews files: QLPreviewPanel on macOS. The core asserts it only in
// Window.PreviewFiles and ClosePreview, so apps that never preview do not
// link it. Others fail with ErrUnsupported.
type Previewer interface {
	// PreviewFiles shows the files, and calls done on the main thread
	// exactly once, when the preview shows or with why it could not.
	PreviewFiles(req PreviewRequest, done func(error))
	ClosePreview()
}
