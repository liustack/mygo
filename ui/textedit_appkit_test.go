//go:build darwin && !ios

package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// What NSTextView does with the same steps on macOS 27, measured: the text
// after each, "|" where the caret is and "[…]" around the selection. The
// steps are keys ("alt+right"), and:
//
//	at 3, sel 3 7, sel 7 3 (backward)
//	click2 3.7   double clicks three quarters into the fourth character
//	drag2 3.2 9.7, shift 5
//	"abc         types it, a character at a time
//	ime 发布     composes and commits it
//	paste X, undo, redo, wait 3000
func TestTextAreaAsNSTextView(t *testing.T) {
	const two = "发布说明 release 1.4，还没写完\n第二段 two words"
	for _, c := range []struct {
		name, text string
		steps      [][2]string
	}{
		{"double click takes the word under the pointer, not the one nearest the caret", "把发布说明写好 can't", [][2]string{
			{"click2 1.2", "把[发布]说明写好 can't"}, {"click2 1.8", "把[发布]说明写好 can't"}, {"click2 2.8", "把[发布]说明写好 can't"},
			{"click2 0.8", "[把]发布说明写好 can't"}, {"click2 6.8", "把发布说明写[好] can't"}, {"click2 8.2", "把发布说明写好 [can't]"},
		}},
		{"a drag from a double click takes the words the pointer went over the middle of", "把发布说明写好，再跑", [][2]string{
			{"drag2 1.2 5.2", "把[发布说明]写好，再跑"}, {"drag2 1.2 5.8", "把[发布说明写]好，再跑"}, {"drag2 1.2 3.8", "把[发布说明]写好，再跑"},
			{"drag2 5.2 1.2", "把[发布说明写]好，再跑"}, {"drag2 5.2 3.2", "把发布[说明写]好，再跑"},
		}},
		{"a click with Shift moves the nearer end of the selection", "0123456789", [][2]string{
			{"sel 2 7", "01[23456]789"}, {"shift 3", "012[3456]789"},
			{"sel 2 7", "01[23456]789"}, {"shift 6", "01[2345]6789"},
			{"sel 2 7", "01[23456]789"}, {"shift 9", "01[2345678]9"}, {"shift 1", "0[12345678]9"},
		}},
		{"Option+arrows go by the system's words", two, [][2]string{
			{"at 0", "|" + two}, {"alt+right", "发布|说明 release 1.4，还没写完\n第二段 two words"},
			{"alt+right", "发布说明| release 1.4，还没写完\n第二段 two words"}, {"alt+right", "发布说明 release| 1.4，还没写完\n第二段 two words"},
			{"alt+right", "发布说明 release 1.4|，还没写完\n第二段 two words"}, {"alt+left", "发布说明 release |1.4，还没写完\n第二段 two words"},
			{"alt+backspace", "发布说明 |1.4，还没写完\n第二段 two words"}, {"ctrl+alt+backspace", "发布|1.4，还没写完\n第二段 two words"},
			{"ctrl+alt+f", "发布1.4|，还没写完\n第二段 two words"}, {"ctrl+alt+shift+b", "发布[1.4]，还没写完\n第二段 two words"},
		}},
		{"selecting past where the selection began keeps what was selected", two, [][2]string{
			{"at 7", "发布说明 re|lease 1.4，还没写完\n第二段 two words"},
			{"cmd+shift+right", "发布说明 re[lease 1.4，还没写完]\n第二段 two words"},
			{"cmd+shift+left", "[发布说明 release 1.4，还没写完]\n第二段 two words"},
			{"at 7", "发布说明 re|lease 1.4，还没写完\n第二段 two words"},
			{"cmd+shift+down", "发布说明 re[lease 1.4，还没写完\n第二段 two words]"}, {"cmd+shift+up", "[" + two + "]"},
			{"at 7", "发布说明 re|lease 1.4，还没写完\n第二段 two words"},
			{"ctrl+shift+e", "发布说明 re[lease 1.4，还没写完]\n第二段 two words"}, {"ctrl+shift+a", "[发布说明 release 1.4，还没写完]\n第二段 two words"},
			{"at 7", "发布说明 re|lease 1.4，还没写完\n第二段 two words"},
			{"alt+shift+left", "发布说明 [re]lease 1.4，还没写完\n第二段 two words"}, {"alt+shift+right", "发布说明 [release] 1.4，还没写完\n第二段 two words"},
			// A character at a time it turns around.
			{"at 7", "发布说明 re|lease 1.4，还没写完\n第二段 two words"}, {"shift+right", "发布说明 re[l]ease 1.4，还没写完\n第二段 two words"},
			{"shift+left", "发布说明 re|lease 1.4，还没写完\n第二段 two words"}, {"shift+left", "发布说明 r[e]lease 1.4，还没写完\n第二段 two words"},
		}},
		{"Up on the first line and Down on the last forget the column", "123456\n789012", [][2]string{
			{"at 3", "123|456\n789012"}, {"up", "|123456\n789012"}, {"down", "123456\n|789012"},
			{"at 10", "123456\n789|012"}, {"down", "123456\n789012|"}, {"up", "123456|\n789012"},
		}},
		{"Control+arrows go to the ends of the line", "abc def", [][2]string{
			{"at 3", "abc| def"}, {"ctrl+right", "abc def|"}, {"ctrl+left", "|abc def"}, {"ctrl+shift+right", "[abc def]"},
		}},
		{"Control+K cuts for Control+Y, several in a row together", "one two\nthree", [][2]string{
			{"at 4", "one |two\nthree"}, {"ctrl+k", "one |\nthree"}, {"ctrl+k", "one |three"}, {"ctrl+k", "one |"}, {"ctrl+y", "one two\nthree|"},
			{"at 4", "one |two\nthree"}, {"ctrl+k", "one |\nthree"}, {"left", "one| \nthree"}, {"ctrl+k", "one|\nthree"}, {"ctrl+y", "one |\nthree"},
		}},
		{"Control+K takes a selection, and Command+Backspace cuts for Control+Y too", "one two", [][2]string{
			{"sel 1 5", "o[ne t]wo"}, {"ctrl+k", "o|wo"}, {"ctrl+y", "one t|wo"}, {"cmd+backspace", "|wo"}, {"alt+delete", "|"}, {"ctrl+y", "one t|"},
		}},
		{"Control+T swaps the characters around the caret, at the end the last two", "abc", [][2]string{
			{"at 0", "|abc"}, {"ctrl+t", "|abc"}, {"at 1", "a|bc"}, {"ctrl+t", "ba|c"}, {"at 3", "bac|"}, {"ctrl+t", "bca|"}, {"undo", "bac|"},
		}},
		{"Control+O opens a line after the caret, Option+Enter one before it", "ab", [][2]string{
			{"at 1", "a|b"}, {"ctrl+o", "a|\nb"}, {"alt+enter", "a\n|\nb"},
		}},
		{"undo takes back all that was typed in one place, however long it took", "", [][2]string{
			{"\"one", "one|"}, {"wait 3000", "one|"}, {"\" two", "one two|"}, {"enter", "one two\n|"}, {"\"x", "one two\nx|"}, {"undo", "|"}, {"redo", "one two\nx|"},
		}},
		{"with what Backspace took back meanwhile", "", [][2]string{
			{"\"hello", "hello|"}, {"backspace", "hell|"}, {"backspace", "hel|"}, {"\"p", "help|"}, {"undo", "|"},
		}},
		{"with what an input method typed", "", [][2]string{
			{"ime 发布", "发布|"}, {"wait 3000", "发布|"}, {"ime 说明", "发布说明|"}, {"\"ok", "发布说明ok|"}, {"undo", "|"},
		}},
		{"with the selection the first of it replaced", "hello world", [][2]string{
			{"sel 0 5", "[hello] world"}, {"\"bye", "bye| world"}, {"undo", "[hello] world"},
			{"ime 发布", "发布| world"}, {"ime 说明", "发布说明| world"}, {"undo", "[hello] world"},
			{"backspace", "| world"}, {"\"bye", "bye| world"}, {"undo", "[hello] world"},
		}},
		{"a word deleted, a paste and a move of the caret are steps of their own", "", [][2]string{
			{"\"hello world", "hello world|"}, {"alt+backspace", "hello |"}, {"\"you", "hello you|"}, {"undo", "hello |"}, {"undo", "hello world|"}, {"undo", "|"},
			{"\"ab", "ab|"}, {"paste XY", "abXY|"}, {"\"c", "abXYc|"}, {"undo", "abXY|"}, {"undo", "ab|"}, {"undo", "|"},
			{"\"ab", "ab|"}, {"left", "a|b"}, {"\"x", "ax|b"}, {"undo", "a|b"}, {"undo", "|"},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newEditRun(c.text)
			defer r.tt.Close()
			for i, st := range c.steps {
				if err := r.step(st[0]); err != nil {
					t.Fatal(err)
				}
				if got := r.shown(); got != st[1] {
					t.Fatalf("step %d, %s: %q, want %q", i+1, st[0], got, st[1])
				}
			}
		})
	}
}

// editRun takes the steps of a test in a text area.
type editRun struct {
	tt   *Tester
	text *Signal[string]
	area *TextAreaElement
}

func newEditRun(text string) *editRun {
	r := &editRun{text: NewSignal(text)}
	r.tt = NewTester(func() {
		r.area = TextArea(r.text).Lines(1, 9)
		r.area.Style(style.Width(500))
	}, 520, 300)
	r.area.Focus()
	r.tt.Frame()
	return r
}

func (r *editRun) sel(a, b int) {
	r.area.SetTextSelection(a, b)
	r.tt.Frame()
}

// point is where a place between two characters shows: 3.2 is a fifth into
// the fourth.
func (r *editRun) point(at float64) Point {
	i := int(at)
	r.sel(i, i)
	a, _ := r.tt.TextCaret()
	r.sel(i+1, i+1)
	b, _ := r.tt.TextCaret()
	x := a.X + max(b.X-a.X, 0)*float32(at-float64(i))
	return Point{x, a.Y + a.H/2}
}

func (r *editRun) shown() string {
	s := []rune(r.text.Peek())
	a, b := r.area.TextSelection()
	if a == b {
		return string(s[:a]) + "|" + string(s[a:])
	}
	return string(s[:a]) + "[" + string(s[a:b]) + "]" + string(s[b:])
}

func (r *editRun) step(s string) error {
	if text, ok := strings.CutPrefix(s, "\""); ok {
		for _, c := range text {
			r.tt.Type(string(c))
		}
		return nil
	}
	verb, rest, _ := strings.Cut(s, " ")
	var x, y float64
	n, _ := fmt.Sscan(rest, &x, &y)
	switch {
	case verb == "at" && n == 1:
		r.sel(int(x), int(x))
	case verb == "sel" && n == 2:
		r.sel(int(x), int(y))
	case verb == "click2" && n == 1:
		r.tt.ClickCount(r.point(x), 2)
	case verb == "drag2" && n == 2:
		a, b := r.point(x), r.point(y)
		r.tt.PressButton(a, 0, 2)
		r.tt.MoveTo(b)
		r.tt.ReleaseButton(b, 0)
	case verb == "shift" && n == 1:
		a, b := r.area.TextSelection()
		p := r.point(x)
		r.sel(a, b)
		r.tt.HoldModifiers(Shift)
		r.tt.ClickAt(p)
		r.tt.HoldModifiers(0)
	case verb == "ime":
		r.tt.Compose("pin", 3)
		r.tt.Type(rest)
	case verb == "paste":
		r.tt.SetClipboard(rest)
		r.tt.Command("paste")
	case verb == "wait" && n == 1:
		r.tt.Advance(time.Duration(x) * time.Millisecond)
	case verb == "undo", verb == "redo":
		r.tt.Command(verb)
	default:
		parts := strings.Split(verb, "+")
		var mods Modifiers
		for _, p := range parts[:len(parts)-1] {
			mods |= map[string]Modifiers{"cmd": Super, "alt": Alt, "shift": Shift, "ctrl": Ctrl}[p]
		}
		last := parts[len(parts)-1]
		key, ok := map[string]Key{"left": KeyLeft, "right": KeyRight, "up": KeyUp, "down": KeyDown, "home": KeyHome, "end": KeyEnd,
			"enter": KeyEnter, "backspace": KeyBackspace, "delete": KeyDelete}[last]
		if !ok {
			if len(last) != 1 {
				return fmt.Errorf("no step %q", s)
			}
			key = KeyA + Key(last[0]-'a')
		}
		r.tt.Key(mods, key)
	}
	return nil
}
