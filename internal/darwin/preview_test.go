//go:build darwin && !ios

package darwin

import (
	"fmt"
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/internal/platform"
)

var testPanelSaid []string

// The panel is told which file to show as it is handed to the window,
// before it draws anything: it remembers the place it had when it was
// last open, and would show the file there first.
func TestPreviewStartsAtTheFileAsked(t *testing.T) {
	load()
	if !linkPreview() {
		t.Skip("no Quick Look")
	}
	if objc.GetClass("MyGoTestPreviewPanel") == 0 {
		classDef("MyGoTestPreviewPanel", "NSObject", nil, []objc.MethodDef{
			method("setDataSource:", func(_ id, _ objc.SEL, _ id) { testPanelSaid = append(testPanelSaid, "source") }),
			method("setDelegate:", func(_ id, _ objc.SEL, _ id) { testPanelSaid = append(testPanelSaid, "delegate") }),
			method("setCurrentPreviewItemIndex:", func(_ id, _ objc.SEL, i uint) { testPanelSaid = append(testPanelSaid, fmt.Sprint("file ", i)) }),
		})
		classDef("MyGoTestPreviewWindow", "NSObject", nil, nil)
	}
	win := send(send(class("MyGoTestPreviewWindow"), "alloc"), "init")
	teachPreview(win)
	of, req := preview.of, preview.req
	defer func() { preview.of, preview.req = of, req }()
	preview.of, preview.req = &window{win: win}, platform.PreviewRequest{Files: []string{"a", "b", "c"}, Index: 2}
	testPanelSaid = nil
	send(win, "beginPreviewPanelControl:", uintptr(send(send(class("MyGoTestPreviewPanel"), "alloc"), "init")))
	if want := []string{"source", "delegate", "file 2"}; !slices.Equal(testPanelSaid, want) {
		t.Errorf("the panel was told %q, want %q", testPanelSaid, want)
	}
}
