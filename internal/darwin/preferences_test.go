//go:build darwin && !ios

package darwin

import "testing"

// TestPreferredScrollerStyle checks that AppKit's NSScroller.preferredScrollerStyle
// resolves cleanly to NSScrollerStyleLegacy (0) or NSScrollerStyleOverlay (1).
func TestPreferredScrollerStyle(t *testing.T) {
	load()
	var style int
	withPool(func() {
		style = sendInt(class("NSScroller"), "preferredScrollerStyle")
	})
	if style != 0 && style != 1 {
		t.Fatalf("NSScroller.preferredScrollerStyle = %d, want 0 (Legacy) or 1 (Overlay)", style)
	}
}

// The scroller style decides which of the two the bars do.
func TestScrollbarPreferences(t *testing.T) {
	load()
	withPool(func() {
		legacy := sendInt(class("NSScroller"), "preferredScrollerStyle") == 0
		if p := (theme{&Backend{}}).Preferences(); p.AlwaysShowScrollbars != legacy || p.OverlayScrollbars == legacy {
			t.Errorf("legacy scrollers %v: bars always show %v, overlay %v", legacy, p.AlwaysShowScrollbars, p.OverlayScrollbars)
		}
	})
}
