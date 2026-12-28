//go:build darwin && !ios

package darwin

import (
	"errors"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo/internal/platform"
)

// preview is what Quick Look's panel shows, and the window it shows it
// for: the app has one panel, and the last window to ask owns it. It is
// used on the main thread.
var preview struct {
	linked bool
	source id
	of     *window
	req    platform.PreviewRequest
	urls   id
	taught map[objc.Class]bool
}

// PreviewFiles shows files in the shared QLPreviewPanel. The panel asks
// the responders of the key window who controls it, from the first
// responder to the window, which says it does (teachPreview).
func (w *window) PreviewFiles(req platform.PreviewRequest, done func(error)) {
	if w.closed || w.win == 0 {
		done(errDestroyed)
		return
	}
	if !linkPreview() {
		done(errors.New("mygo: Quick Look is not available"))
		return
	}
	teachPreview(w.win)
	withPool(func() {
		if preview.of != nil && preview.of != w {
			previewClosed(preview.of)
		}
		var objs []id
		for _, f := range req.Files {
			objs = append(objs, fileURL(f))
		}
		release(preview.urls)
		preview.urls = send(nsArray(objs...), "retain")
		preview.of, preview.req = w, req
		panel := send(class("QLPreviewPanel"), "sharedPreviewPanel")
		if sendBool(panel, "isVisible") {
			send(panel, "updateController")
			send(panel, "reloadData")
		} else {
			send(w.win, "makeKeyWindow")
			send(panel, "makeKeyAndOrderFront:", 0)
		}
		send(panel, "setCurrentPreviewItemIndex:", uintptr(req.Index))
	})
	done(nil)
}

// ClosePreview closes the panel if it shows files of the window.
func (w *window) ClosePreview() {
	if preview.of != w {
		return
	}
	withPool(func() { send(send(class("QLPreviewPanel"), "sharedPreviewPanel"), "orderOut:", 0) })
}

func previewClosed(w *window) {
	if preview.of != w {
		return
	}
	closed := preview.req.Closed
	preview.of, preview.req = nil, platform.PreviewRequest{}
	if closed != nil {
		closed()
	}
}

// linkPreview loads Quick Look and makes the panel's data source, the
// first time an app previews files.
func linkPreview() bool {
	if preview.linked {
		return true
	}
	if _, err := purego.Dlopen("/System/Library/Frameworks/Quartz.framework/Frameworks/QuickLookUI.framework/QuickLookUI", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		return false
	}
	classDef("MyGoPreviewSource", "NSObject", []string{"QLPreviewPanelDataSource", "QLPreviewPanelDelegate"}, []objc.MethodDef{
		method("numberOfPreviewItemsInPreviewPanel:", func(_ id, _ objc.SEL, _ id) uint {
			return uint(len(preview.req.Files))
		}),
		method("previewPanel:previewItemAtIndex:", func(_ id, _ objc.SEL, _ id, i uint) id {
			if preview.urls == 0 || i >= uint(len(preview.req.Files)) {
				return 0
			}
			return send(preview.urls, "objectAtIndex:", uintptr(i))
		}),
		// Where the panel grows from and shrinks back to: the element
		// the file was chosen in. Zero fades it in place.
		method("previewPanel:sourceFrameOnScreenForPreviewItem:", func(_ id, _ objc.SEL, panel, _ id) cgRect {
			w := preview.of
			if w == nil || w.closed || w.view == 0 || preview.req.Source == nil {
				return cgRect{}
			}
			r, ok := preview.req.Source(int(send(panel, "currentPreviewItemIndex")))
			if !ok {
				return cgRect{}
			}
			h := msgRect(w.view, sel("bounds")).Size.Height
			at := NSRect{Origin: NSPoint{float64(r.X), h - float64(r.Y) - float64(r.Height)}, Size: NSSize{float64(r.Width), float64(r.Height)}}
			in := msgConvertRectView(w.view, sel("convertRect:toView:"), at, 0)
			screen := msgRectToRect(w.win, sel("convertRectToScreen:"), in)
			return cgRect{X: screen.Origin.X, Y: screen.Origin.Y, W: screen.Size.Width, H: screen.Size.Height}
		}),
	})
	preview.source = alloc("MyGoPreviewSource")
	preview.taught = map[objc.Class]bool{}
	preview.linked = true
	return true
}

// teachPreview has the windows of win's class take control of the panel.
// Apps that preview nothing keep their window class as it is.
func teachPreview(win id) {
	c := objc.Class(send(win, "class"))
	if preview.taught[c] {
		return
	}
	preview.taught[c] = true
	owns := func(self id) bool { return preview.of != nil && preview.of.win == self }
	c.AddMethod(sel("acceptsPreviewPanelControl:"), objc.NewIMP(func(self id, _ objc.SEL, _ id) bool { return owns(self) }), "B@:@")
	c.AddMethod(sel("beginPreviewPanelControl:"), objc.NewIMP(func(_ id, _ objc.SEL, panel id) {
		send(panel, "setDataSource:", uintptr(preview.source))
		send(panel, "setDelegate:", uintptr(preview.source))
		// It remembers where it was when it was last open, and shows
		// the file there until it is told another.
		send(panel, "setCurrentPreviewItemIndex:", uintptr(preview.req.Index))
	}), "v@:@")
	c.AddMethod(sel("endPreviewPanelControl:"), objc.NewIMP(func(self id, _ objc.SEL, panel id) {
		send(panel, "setDataSource:", 0)
		send(panel, "setDelegate:", 0)
		if owns(self) {
			previewClosed(preview.of)
		}
	}), "v@:@")
}
