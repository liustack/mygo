package ui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
)

// Tab brings a control to where the bars over a scroll container's ends do
// not cover it, going down and back up, in a plain container and in a List.
func TestScrollPadding(t *testing.T) {
	pad := func() (float32, float32) { return 50, 40 }
	item := func(i int) { Button(fmt.Sprint("b", i)).Style(style.Height(30), style.NoShrink(true)) }
	views := map[string]func(){
		"scroll view": func() {
			ScrollView().Style(style.Height(200)).ScrollPadding(pad).Children(func() {
				for i := range 30 {
					item(i)
				}
			})
		},
		"list": func() {
			var rows []int
			for i := range 30 {
				rows = append(rows, i)
			}
			l := List(NewSignalFunc(rows, nil), func(i int) int { return i }, func(i int, _ ListRow) { item(i) })
			l.Style(style.Height(200), style.Padding(50, 0, 40, 0)).ScrollPadding(pad)
		},
	}
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			tt := NewTester(func() { Column().Children(view) }, 300, 300)
			defer tt.Close()
			tt.Frame()
			check := func(mods Modifiers) {
				t.Helper()
				tt.Key(mods, KeyTab)
				tt.Frame()
				for _, a := range tt.AccessAll() {
					if a.Focused && a.Role == RoleButton && (a.Bounds.Y < 50 || a.Bounds.Y+a.Bounds.H > 160) {
						t.Errorf("%s shows at %v to %v, under a bar", a.Name, a.Bounds.Y, a.Bounds.Y+a.Bounds.H)
					}
				}
			}
			for i := range 20 {
				if name == "scroll view" && i == 0 {
					tt.Key(0, KeyTab) // the first is at the top, where nothing scrolls above it
					tt.Key(0, KeyTab)
					tt.Key(0, KeyTab)
					continue
				}
				check(0)
			}
			for range 12 {
				check(Shift)
			}
		})
	}
}
