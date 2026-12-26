//go:build darwin && !ios

package darwin

// The types of NSEvent the surface takes from ForwardEvent.
const (
	nsEventTypeScrollWheel = 22
	nsEventTypeMagnify     = 30
)

// ForwardEvent hands a scroll or a pinch to the window's surface as though
// it happened over it, wherever the pointer is: over a native view the
// window embeds, which AppKit sends it to.
func (w *window) ForwardEvent(ev uintptr) bool {
	s := w.surface
	if s == nil || ev == 0 {
		return false
	}
	switch sendInt(id(ev), "type") {
	case nsEventTypeScrollWheel:
		scrollWheel(s, id(ev))
	case nsEventTypeMagnify:
		magnify(s, id(ev))
	default:
		return false
	}
	return true
}
