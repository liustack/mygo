//go:build !js

package mygo

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
)

// resourceScripts returns which of the page's user scripts are the resources
// script.
func resourceScripts(fw *fake.Window) []int {
	var at []int
	for i, s := range fw.UserScripts() {
		if strings.HasPrefix(s.Source, "(function(__MYGO_RESOURCES__)") && s.AllFrames {
			at = append(at, i)
		}
	}
	return at
}

// What a page asked for and did not get reaches Go while a listener asks for
// it, and only then.
func TestPageResourceFailed(t *testing.T) {
	w, fw := readyWindow(t, WindowOptions{Hidden: true, Page: PageOptions{PreloadScript: "/* preload */"}})
	if at := resourceScripts(fw); at != nil {
		t.Fatalf("a page nobody listens to has the resources script at %v", at)
	}
	page(fw, `{"t":"resource","u":"https://x.test/early.png","k":"image"}`)

	var got []ResourceFailure
	heard := func() []ResourceFailure {
		return onMainValue(func() []ResourceFailure { return slices.Clone(got) })
	}
	off := w.Page().OnResourceFailed(func(f ResourceFailure) { got = append(got, f) })
	scripts := fw.UserScripts()
	if at := resourceScripts(fw); !slices.Equal(at, []int{len(scripts) - 2}) {
		t.Fatalf("with a listener, the resources script is at %v of %d, want before the preload script", at, len(scripts))
	}
	if !slices.Contains(fw.Scripts(), scripts[len(scripts)-2].Source) {
		t.Error("the page showing did not run the resources script")
	}

	page(fw, `{"t":"resource","u":"https://x.test/a.js","k":"script","b":true,"s":"app://localhost/index.html","n":3}`)
	page(fw, `{"t":"resource","u":"app://localhost/a.png","k":"image"}`)
	onMain(func() { fw.H.Message(`{"t":"resource","u":"https://forged.test","k":"image"}`) }) // no secret
	page(fw, `{"t":"resource","u":`)                                                          // broken
	want := []ResourceFailure{
		{URL: "https://x.test/a.js", Kind: ResourceScript, Blocked: true, Source: "app://localhost/index.html", Line: 3},
		{URL: "app://localhost/a.png", Kind: ResourceImage},
	}
	if !slices.Equal(heard(), want) {
		t.Errorf("heard %+v, want %+v", heard(), want)
	}

	off()
	if at := resourceScripts(fw); at != nil {
		t.Errorf("after the listener went, the resources script is at %v", at)
	}
	page(fw, `{"t":"resource","u":"https://x.test/late.png","k":"image"}`)
	if n := len(heard()); n != len(want) {
		t.Errorf("a listener that went heard %d more", n-len(want))
	}
}

// What an untrusted page is not let do is told as what it did not get, and so
// is what the app's own handlers refuse.
func TestResourceFailedRefused(t *testing.T) {
	_, v, fv := untrustedWebView(t)
	var got []ResourceFailure
	defer v.Page().OnResourceFailed(func(f ResourceFailure) { got = append(got, f) })()
	try := func(what string) {
		onMain(func() {
			got = nil
			fv.H.WillNavigate(platform.Navigation{URL: "https://x.test/go", IsMainFrame: true})
			fv.H.NewWindow(platform.NewWindowRequest{URL: "https://x.test/open"})
			fv.H.DownloadStarted("https://x.test/file.zip", "file.zip")
		})
		want := []ResourceFailure{
			{URL: "https://x.test/go", Kind: ResourceNavigation, Blocked: true},
			{URL: "https://x.test/open", Kind: ResourceWindow, Blocked: true},
			{URL: "https://x.test/file.zip", Kind: ResourceDownload, Blocked: true},
		}
		if heard := onMainValue(func() []ResourceFailure { return slices.Clone(got) }); !slices.Equal(heard, want) {
			t.Errorf("%s: heard %+v, want %+v", what, heard, want)
		}
	}
	try("the defaults of an untrusted page")
	defer v.Page().OnWillNavigate(func(e *NavigateEvent) { e.PreventDefault() })()
	defer v.Page().OnWillDownload(func(e *DownloadEvent) { e.PreventDefault() })()
	v.Page().SetWindowOpenHandler(func(WindowOpenRequest) *WindowOptions { return nil })
	try("the app's handlers")
}
