package editor

import (
	"testing"

	"github.com/egoist/mygo/style"
)

func TestDiffTints(t *testing.T) {
	ct := &Theme{Background: style.Hex("#ffffff"), Added: style.Hex("#1c7350"), Deleted: style.Hex("#bf2c2c")}
	usual := ct.diff(false)
	if usual.addedLine == usual.addedGutter {
		t.Fatal("the viewer's own gutter should differ from the line")
	}
	ct.LineTint, ct.WordTint = 0.06, 0.5
	for _, dark := range []bool{false, true} {
		got := ct.diff(dark)
		if got.addedLine != got.addedGutter || got.deletedLine != got.deletedGutter {
			t.Errorf("dark %v: gutters %v, %v, want their lines' %v, %v", dark, got.addedGutter, got.deletedGutter, got.addedLine, got.deletedLine)
		}
		if got.addedLine != mixLab(ct.Background, ct.Added, 0.06) || got.deletedWord != ct.Deleted.Alpha(0.5) {
			t.Errorf("dark %v: line %v, word %v", dark, got.addedLine, got.deletedWord)
		}
	}
	if usual.addedLine.G >= mixLab(ct.Background, ct.Added, 0.06).G {
		t.Error("a smaller tint should be nearer the background")
	}
}
