//go:build !js

package mygo

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

func TestPreviewFiles(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{Width: 400, Height: 300})
	dir := t.TempDir()
	t.Chdir(dir)
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(name, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	closed := 0
	err := w.PreviewFiles(PreviewOptions{Files: []string{"a.txt", "b.txt"}, Index: 1, OnClose: func() { closed++ },
		Source: func(i int) (Rectangle, bool) { return Rectangle{X: 10 * i, Y: 2, Width: 3, Height: 4}, i == 1 }})
	if err != nil {
		t.Fatal(err)
	}
	got := fw.Preview
	if got == nil || got.Index != 1 || !slices.Equal(got.Files, []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")}) {
		t.Fatalf("preview = %+v", got)
	}
	if r, ok := got.Source(1); !ok || r != (platform.Rect{X: 10, Y: 2, Width: 3, Height: 4}) {
		t.Errorf("source = %+v, %v", r, ok)
	}
	if _, ok := got.Source(0); ok {
		t.Error("a file that does not show has a source")
	}
	w.ClosePreview()
	onMain(func() {})
	if closed != 1 {
		t.Errorf("OnClose ran %d times", closed)
	}

	if err := w.PreviewFiles(PreviewOptions{Files: []string{"gone.txt"}}); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v", err)
	}
	if err := w.PreviewFiles(PreviewOptions{}); err == nil {
		t.Error("no files: no error")
	}
	if err := w.PreviewFiles(PreviewOptions{Files: []string{"a.txt"}, Index: 1}); err == nil {
		t.Error("an index past the files: no error")
	}
}
