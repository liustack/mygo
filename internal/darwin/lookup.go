//go:build darwin && !ios

package darwin

// LookUp shows the system's definition of s by the text it is in, as the Look
// Up of NSTextView's menu does (platform.LookUpSurface).
func (s *surface) LookUp(text string, x, y, size float64) {
	attrs := send(class("NSMutableDictionary"), "dictionary")
	if font := msgFloatID(class("NSFont"), sel("systemFontOfSize:"), size); font != 0 {
		send(attrs, "setObject:forKey:", uintptr(font), uintptr(nsString("NSFont")))
	}
	send(attrs, "setObject:forKey:", uintptr(send(class("NSColor"), "labelColor")), uintptr(nsString("NSColor")))
	str := autorelease(send(send(class("NSAttributedString"), "alloc"), "initWithString:attributes:",
		uintptr(nsString(text)), uintptr(attrs)))
	msgInitIDPoint(s.view, sel("showDefinitionForAttributedString:atPoint:"), str, NSPoint{X: x, Y: y})
}
