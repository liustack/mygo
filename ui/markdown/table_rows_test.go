package markdown

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A table of rows alone starts at the edge of the text, with a small
// header, and is narrower by the room of the first column's start.
func TestTableRowsOnly(t *testing.T) {
	const src = "| Name | Size |\n| --- | --- |\n| one | 1 KB |\n"
	at := func(th *Theme) (head, cell, table ui.Rect) {
		th.FontSize = 20
		tt := ui.NewTester(func() { View(src, &Options{Theme: th}).Style(style.Width(400)) }, 400, 200)
		defer tt.Close()
		tt.Frame()
		head, _ = tt.Find("Name")
		cell, _ = tt.Find("one")
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTable {
				table = a.Bounds
			}
		}
		return
	}
	_, boxedCell, boxed := at(&Theme{TableCellPadding: [2]float32{1, 0.5}})
	head, cell, table := at(&Theme{TableCellPadding: [2]float32{1, 0.5}, TableRowsOnly: true, TableHeaderSize: 0.75})
	if boxedCell.X <= boxed.X || cell.X != table.X {
		t.Errorf("the first column starts at %v in a table at %v, with lines around it at %v in %v", cell.X, table.X, boxedCell.X, boxed.X)
	}
	if head.H >= cell.H {
		t.Errorf("a header of 0.75 em is %v high, its cells' text %v", head.H, cell.H)
	}
	if table.W >= boxed.W {
		t.Errorf("a table of rows alone is %v wide, with its lines %v", table.W, boxed.W)
	}
}

// Code before full-width punctuation gets no margin where it is tight,
// and as much as ever before an ideograph.
func TestInlineCodeTight(t *testing.T) {
	room := func(tight bool, r rune, after bool) float32 {
		sb := &spanBuilder{th: &Theme{FontSize: 20, InlineCodePadding: 0.1, InlineCodeMargin: 0.5, InlineCodeTight: tight}}
		return sb.codeRoom(r, 20, after)
	}
	for _, c := range []struct {
		r            rune
		after        bool
		loose, tight float32
	}{{'，', true, 10, 0}, {'。', true, 10, 0}, {'字', true, 10, 10}, {'字', false, 10, 10}, {'（', false, 10, 10}} {
		if l, g := room(false, c.r, c.after), room(true, c.r, c.after); l != c.loose || g != c.tight {
			t.Errorf("%q: %v and %v tight, want %v and %v", c.r, l, g, c.loose, c.tight)
		}
	}
}
