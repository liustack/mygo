//go:build darwin && !ios

package darwin

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// A window nobody sees (WindowOptions.Unseen) is behind all the others,
// which AppKit takes for out of sight: its native UI draws all the same, to
// be pictured or measured, as its page does. Hidden, it draws nothing.
func TestUnseenWindowDraws(t *testing.T) {
	s := &surface{w: &window{opts: &platform.WindowOptions{Unseen: true}}}
	if s.Occluded() {
		t.Error("a window nobody sees holds its frames")
	}
	s.w.orderedOut = true
	if !s.Occluded() {
		t.Error("a window nobody sees, hidden, draws")
	}
}
