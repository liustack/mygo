package mygo

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/internal/platform"
)

// PreviewOptions is what Window.PreviewFiles shows.
type PreviewOptions struct {
	// Files are the files to show, by path; a relative path is resolved
	// against the working directory. Each must exist. The arrow keys go
	// from one to the next.
	Files []string
	// Index is the file shown first.
	Index int
	// Source returns where the file at an index shows in the window's
	// content, in DIPs from its top left, which the preview grows from
	// and shrinks back to, and false for one that does not show. It runs
	// on the main thread. Nil fades the preview in and out.
	Source func(index int) (Rectangle, bool)
	// OnClose runs on the main thread as the preview closes.
	OnClose func()
}

// PreviewFiles shows files as the system does without opening their app:
// in Quick Look on macOS, as the Finder does for the space bar, which
// closes it again, as Escape does. The app has one preview: files shown
// over others replace them. It returns once the preview shows, or with why
// it could not.
//
//	err := win.PreviewFiles(mygo.PreviewOptions{Files: []string{path}})
//	if errors.Is(err, errors.ErrUnsupported) {
//		// Other systems have none: open the file instead.
//	}
//
// It may be called from any goroutine.
func (w *Window) PreviewFiles(o PreviewOptions) error {
	if len(o.Files) == 0 {
		return errors.New("mygo: PreviewFiles needs files")
	}
	if o.Index < 0 || o.Index >= len(o.Files) {
		return errors.New("mygo: PreviewFiles has no file at its Index")
	}
	req := platform.PreviewRequest{Index: o.Index, Closed: o.OnClose}
	for _, f := range o.Files {
		abs, err := filepath.Abs(f)
		if err != nil {
			return err
		}
		if _, err := os.Stat(abs); err != nil {
			return err
		}
		req.Files = append(req.Files, abs)
	}
	if o.Source != nil {
		req.Source = func(i int) (platform.Rect, bool) {
			r, ok := o.Source(i)
			return platform.Rect(r), ok
		}
	}
	ch := make(chan error, 1)
	shown := false
	w.do(func(n platform.Window) {
		shown = true
		p, ok := n.(platform.Previewer)
		if !ok {
			deliver(ch, platform.ErrUnsupported)
			return
		}
		p.PreviewFiles(req, func(err error) { deliver(ch, err) })
	})
	if !shown {
		return errDestroyed
	}
	return await(ch)
}

// ClosePreview closes the preview PreviewFiles showed for the window.
func (w *Window) ClosePreview() {
	w.do(func(n platform.Window) {
		if p, ok := n.(platform.Previewer); ok {
			p.ClosePreview()
		}
	})
}
