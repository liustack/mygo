package text

import (
	"slices"
	"strings"
	"testing"
)

// The words are those a double click takes in NSTextView, and the arrows
// with Option stop at, as measured on macOS 27.
func TestSystemWords(t *testing.T) {
	at := func(s string) (out []string) {
		var b Boundaries
		r := []rune(s)
		b.Reset(r)
		for i := 0; i < len(r); {
			if r[i] == '\n' { // no word, as at the end of a line
				i++
				continue
			}
			a, z := b.WordAt(i)
			if a != i || z <= i {
				t.Fatalf("%q: the word at %d is %d to %d", s, i, a, z)
			}
			for k := a; k < z; k++ {
				if a2, z2 := b.WordAt(k); a2 != a || z2 != z {
					t.Fatalf("%q: the word at %d is %d to %d, at %d it is %d to %d", s, a, a, z, k, a2, z2)
				}
			}
			out, i = append(out, string(r[a:z])), z
		}
		return out
	}
	for _, c := range []struct {
		s    string
		want []string
	}{
		{"把发布说明写好，再跑", []string{"把", "发布", "说明", "写", "好", "，", "再", "跑"}},
		{"release 1.4 can't", []string{"release", " ", "1.4", " ", "can't"}},
		{"src/app_main.go", []string{"src", "/", "app_main.go"}},
		{"東京タワーに", []string{"東京", "タワー", "に"}},
		{"好👍🏽棒", []string{"好", "👍🏽", "棒"}},
		{"说明\n第二行", []string{"说明", "第二", "行"}},
	} {
		if got := at(c.s); !slices.Equal(got, c.want) {
			t.Errorf("%q: words %q, want %q", c.s, got, c.want)
		}
	}
}

func TestSystemWordMovement(t *testing.T) {
	const s = "资料员整理好 1.4，什么时候……"
	if got, want := wordStops(s, (*Boundaries).NextWord, 0), []int{3, 5, 6, 10, 13, 15, 17}; !slices.Equal(got, want) {
		t.Errorf("right: %v, want %v", got, want)
	}
	if got, want := wordStops(s, (*Boundaries).PrevWord, len([]rune(s))), []int{13, 11, 7, 5, 3, 0}; !slices.Equal(got, want) {
		t.Errorf("left: %v, want %v", got, want)
	}
}

// A long text is looked at a part at a time: its words are the same.
func TestSystemWordsOfLongText(t *testing.T) {
	const s = "小鲸鱼正在帮资料员整理今天上午的会议纪要，"
	n := len([]rune(s))
	var short, long Boundaries
	short.Reset([]rune(s))
	long.Reset([]rune(strings.Repeat(s, 100)))
	for i := range 100 * n {
		a, z := short.WordAt(i % n)
		if la, lz := long.WordAt(i); la != i-i%n+a || lz != i-i%n+z {
			t.Fatalf("the word at %d is %d to %d, want %d to %d", i, la, lz, i-i%n+a, i-i%n+z)
		}
	}
}

func BenchmarkSystemWord(b *testing.B) {
	r := []rune("小鲸鱼正在帮资料员整理今天上午的会议纪要，")
	for len(r) < 2000 {
		r = append(r, r...)
	}
	var bd Boundaries
	bd.Reset(r)
	for b.Loop() {
		bd.WordAt(1000)
	}
}
