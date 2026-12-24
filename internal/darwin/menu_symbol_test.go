//go:build darwin && !ios

package darwin

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// A symbol shows as a template image of the system's, and a name it has
// no symbol for shows none.
func TestMenuSymbolIcon(t *testing.T) {
	load()
	registerMenuTarget()
	LinkMenuIcons()
	defer func() { menuImage = nil }()
	withPool(func() {
		b := &Backend{}
		owner := newOwner()
		defer dropOwner(owner)
		menu := b.buildMenu(&platform.Menu{Items: []*platform.MenuItem{
			{ID: 1, Label: "Settings", Visible: true, Enabled: true, Icon: &platform.MenuIcon{Symbol: "gearshape", Template: true}},
			{ID: 2, Label: "None", Visible: true, Enabled: true, Icon: &platform.MenuIcon{Symbol: "no.such.symbol", Template: true}},
		}}, "", owner)
		img := send(send(menu, "itemAtIndex:", 0), "image")
		if img == 0 || !sendBool(img, "isTemplate") {
			t.Error("the symbol is no template image")
		}
		if send(send(menu, "itemAtIndex:", 1), "image") != 0 {
			t.Error("an unknown symbol has an image")
		}
	})
}
