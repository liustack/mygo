package mygo

import "sync"

// ResourceKind is what a page wanted a resource for (ResourceFailure).
type ResourceKind string

const (
	ResourceImage   ResourceKind = "image"
	ResourceScript  ResourceKind = "script"
	ResourceStyle   ResourceKind = "style"
	ResourceFont    ResourceKind = "font"
	ResourceMedia   ResourceKind = "media"
	ResourceConnect ResourceKind = "connect" // fetch, XMLHttpRequest, WebSocket, EventSource, sendBeacon
	ResourceFrame   ResourceKind = "frame"
	ResourceObject  ResourceKind = "object"
	ResourceWorker  ResourceKind = "worker"
	ResourceForm    ResourceKind = "form"
	// ResourceWebRTC is a connection an untrusted page tried to make, which
	// has no WebRTC (PageOptions.Untrusted): the URL is one of its ICE
	// servers', "" when it named none.
	ResourceWebRTC ResourceKind = "webrtc"
	// ResourceNavigation, ResourceWindow and ResourceDownload are what the
	// app, or an untrusted page's defaults, did not let the page do: go to
	// another URL, open a window, download.
	ResourceNavigation ResourceKind = "navigation"
	ResourceWindow     ResourceKind = "window"
	ResourceDownload   ResourceKind = "download"
	ResourceOther      ResourceKind = "other"
)

// ResourceFailure is passed to Page.OnResourceFailed listeners.
type ResourceFailure struct {
	// URL is what the page asked for, its scheme alone where the engine tells
	// no more of what a Content Security Policy blocked. One of more than
	// 1,024 characters is cut.
	URL  string
	Kind ResourceKind
	// Blocked says that it was kept from the page, by its Content Security
	// Policy or by the app, and not that it failed to load.
	Blocked bool
	// Source and Line are where the code that asked for it is, "" and 0 where
	// the engine does not tell.
	Source string
	Line   int
}

// OnResourceFailed is called with what the page asked for and did not get:
// what its Content Security Policy blocked, the images, scripts, style
// sheets, media and frames that failed to load, and the navigations, windows
// and downloads that the app did not let it have, by OnWillNavigate,
// SetWindowOpenHandler and OnWillDownload, or PageOptions.Untrusted without
// them. It is for telling the author of a page what is wrong with it:
//
//	page.OnResourceFailed(func(f mygo.ResourceFailure) {
//		log.Printf("%s %s, blocked: %v", f.Kind, f.URL, f.Blocked)
//	})
//
// Listeners are called on the main thread, and one resource may be told of
// twice: as blocked and as failed. As for OnConsoleMessage, a page pays for
// it only while its window has a listener, which a script of MyGo's in the
// page tells: listen before the page loads.
//
// It hears the page's document and its iframes of the same origin, as a
// srcdoc. It does not hear what failed in a worker, what a style sheet asked
// for and did not find, nor what content rules blocked that no element or
// policy tells of.
func (p *Page) OnResourceFailed(fn func(f ResourceFailure)) (off func()) {
	linkResources()
	w := p.w
	remove := w.onResourceFailed.add(fn, false)
	onMain(w.hookResources)
	return func() {
		remove()
		onMain(w.hookResources)
	}
}

var (
	resourcesOnce sync.Once
	// resourcesScript and resourceMessage are the console's consoleScript and
	// consoleMessage, for the page's resources.
	resourcesScript func(w *Window) string
	resourceMessage func(w *Window, msg string)
)

// hookResources puts the resources script in the window's pages while the
// page has OnResourceFailed listeners. The page showing as the last one goes
// keeps its hook, whose messages are dropped. Main thread only.
func (w *Window) hookResources() {
	on := w.onResourceFailed.len() > 0
	if on == w.resourcesHooked || w.native == nil || w.content {
		return
	}
	w.resourcesHooked = on
	w.userScripts = w.pageScripts()
	w.native.SetUserScripts(w.userScripts)
	if on {
		w.native.Eval(resourcesScript(w))
	}
}

// refused tells the listeners what the page was not let do. Main thread only.
func (w *Window) refused(kind ResourceKind, url string) {
	if w.onResourceFailed.len() > 0 {
		fire1(&w.onResourceFailed, ResourceFailure{URL: url, Kind: kind, Blocked: true})
	}
}
