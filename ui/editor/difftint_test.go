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

// Without bars, the words changed keep their side's color rather than the
// gray of an occurrence.
func TestDiffWordsWithoutBars(t *testing.T) {
	d := &DiffState{Old: NewBuffer("a = 1\n"), New: NewBuffer("a = 2\n"), Layout: DiffSplit, Indicators: DiffClassic}
	tt := newTester(func() { DiffView(d).Style(fillStyle) }, 600, 300)
	tt.Frame()
	tt.Frame()
	for i, s := range []*diffSide{{d: d, old: true}, {d: d}} {
		ed := &d.eds[i]
		want := ed.theme.diff(false).addedWord
		if s.old {
			want = ed.theme.diff(false).deletedWord
		}
		if got := s.lineStyle(0).word(ed.theme, ed); got != want {
			t.Errorf("side %d: words are %v, want %v", i, got, want)
		}
	}
}
