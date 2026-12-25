package native

import "testing"

type ownView uintptr

func (v ownView) NativeView() uintptr { return uintptr(v) }

// Detach has every window showing the view let go of it, once, and does
// nothing for a view closed.
func TestDetach(t *testing.T) {
	let := map[string]int{}
	gone[1] = []func(){func() { let["a"]++ }, func() { let["b"]++ }}
	gone[2] = []func(){func() { let["another's"]++ }}
	t.Cleanup(func() { delete(gone, 2) })
	Detach(ownView(0))
	if len(let) != 0 {
		t.Errorf("a view closed let go of %v", let)
	}
	Detach(ownView(1))
	Detach(ownView(1))
	if let["a"] != 1 || let["b"] != 1 || len(let) != 2 {
		t.Errorf("let go %v, want the view's two windows, once", let)
	}
}
