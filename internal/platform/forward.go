package platform

// EventForwarder is a Window that hands an event of its platform's to its
// surface, as though it happened over the surface: an app that watches the
// events of its windows (a local event monitor on macOS) finds those over a
// native view it embeds, which the content would not hear otherwise.
type EventForwarder interface {
	// ForwardEvent hands ev, a native event, to the surface and reports
	// whether it is one the surface takes this way: a scroll or a pinch
	// (NSEvent*, macOS). It returns false for a window without a surface.
	ForwardEvent(ev uintptr) bool
}
