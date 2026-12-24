package mygo

import "github.com/egoist/mygo/internal/platform"

// NewMenuIconSymbol makes an icon for menu items of the system's symbol
// named name, as "gearshape": an SF Symbol, which macOS draws at the size
// and weight of the menu's text, as the icons it gives its own items. A
// name the system has no symbol for shows none, as every name does on
// other systems.
func NewMenuIconSymbol(name string) *MenuIcon {
	linkMenuIcons()
	return &MenuIcon{&platform.MenuIcon{Symbol: name, Template: true}}
}
