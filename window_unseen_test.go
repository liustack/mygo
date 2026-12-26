//go:build !js

package mygo

import "testing"

// A window nobody sees is clear before it is in place, which is behind the
// others and never in front of them, and nothing makes it show. The app is
// not told that it has a window the user could look at.
func TestUnseenWindow(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{Unseen: true})
	o := fw.Opts
	if !o.Unseen || o.Opacity != 0 || o.Focusable || o.HasShadow || !o.Frameless || !o.NoBackgroundThrottling {
		t.Errorf("it was made with %+v", o)
	}
	if !w.IgnoresMouseEvents() {
		t.Error("it takes the mouse")
	}
	var told []bool
	t.Cleanup(App.OnActivate(func(visible bool) { told = append(told, visible) }))
	onMain(func() { appHandler{}.Activated(true) })

	w.Show()
	w.ShowInactive()
	w.SetOpacity(1)
	if w.IsFocused() || w.Opacity() != 0 {
		t.Errorf("focused %v, opacity %v after it was asked to show", w.IsFocused(), w.Opacity())
	}

	seen, _ := testWindow(t, WindowOptions{})
	seen.Show()
	onMain(func() { appHandler{}.Activated(true) })
	if len(told) != 2 || told[0] || !told[1] {
		t.Errorf("the app was told of windows to look at: %v, want none and then one", told)
	}
}
