package text

import (
	"sync"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The words of the system: Chinese and Japanese are written without spaces,
// and only a dictionary finds their words, which Core Foundation's tokenizer
// has. NSTextView takes its words from it, for a double click and for the
// arrows with Option, so "发布说明" is two words and "1.4", "can't" and
// "main.go" one each.

const cfTokenizerUnitWordBoundary = 4

var tokenizer struct {
	once                     sync.Once
	create, goTo, tokenRange uintptr
	stringCreate, release    uintptr
}

func loadTokenizer() {
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return
	}
	for _, s := range []struct {
		to   *uintptr
		name string
	}{
		{&tokenizer.stringCreate, "CFStringCreateWithCharacters"},
		{&tokenizer.release, "CFRelease"},
		{&tokenizer.goTo, "CFStringTokenizerGoToTokenAtIndex"},
		{&tokenizer.tokenRange, "CFStringTokenizerGetCurrentTokenRange"},
		{&tokenizer.create, "CFStringTokenizerCreate"},
	} {
		if *s.to, err = purego.Dlsym(cf, s.name); err != nil {
			tokenizer.create = 0
			return
		}
	}
}

// wordContext is how many runes around a place its words are found in, at
// least: enough for the system to tell the language, few enough to follow a
// drag over a long text.
const wordContext = 64

// around returns the part of runes to find the words around rune i in: it
// ends at spaces and at Chinese and Japanese punctuation, which no word goes
// over, unless there are none for long.
func around(runes []rune, i int) (from, to int) {
	apart := func(r rune) bool {
		return unicode.IsSpace(r) || r >= 0x3000 && r <= 0x3003 || r == '，' || r == '！' || r == '？' || r == '；' || r == '：'
	}
	for from = i; from > 0; from-- {
		if n := i - from; n >= wordContext && apart(runes[from-1]) || n >= 16*wordContext {
			break
		}
	}
	for to = min(i+1, len(runes)); to < len(runes); to++ {
		if n := to - i; n >= wordContext && apart(runes[to]) || n >= 16*wordContext {
			break
		}
	}
	return from, to
}

// systemWords asks the system for the words of runes: at returns the one
// that holds rune i, or the run of others there, and done lets go of what it
// took. It is nil where the system has none.
func systemWords(runes []rune) (at func(i int) (start, end int), done func()) {
	tokenizer.once.Do(loadTokenizer)
	if tokenizer.create == 0 || len(runes) == 0 {
		return nil, nil
	}
	var in func(i int) (int, int)
	var free func()
	from, to := 0, 0
	at = func(i int) (int, int) {
		if i < from || i >= to {
			if free != nil {
				free()
			}
			from, to = around(runes, i)
			if in, free = tokens(runes[from:to]); in == nil {
				to = from
				return i, i + 1
			}
		}
		a, b := in(i - from)
		return from + a, from + b
	}
	return at, func() {
		if free != nil {
			free()
		}
	}
}

// tokens is systemWords for a short text, all of it given to the tokenizer.
func tokens(runes []rune) (at func(i int) (start, end int), done func()) {
	units := utf16.Encode(runes)
	str, _, _ := purego.SyscallN(tokenizer.stringCreate, 0, uintptr(unsafe.Pointer(&units[0])), uintptr(len(units)))
	if str == 0 {
		return nil, nil
	}
	// With no locale it finds the language of the text by itself, as a text
	// view does.
	tok, _, _ := purego.SyscallN(tokenizer.create, 0, str, 0, uintptr(len(units)), cfTokenizerUnitWordBoundary, 0)
	if tok == 0 {
		purego.SyscallN(tokenizer.release, str)
		return nil, nil
	}
	// Where the runes are in UTF-16, when any takes two units.
	var offs []int
	if len(units) != len(runes) {
		offs = make([]int, len(runes)+1)
		n := 0
		for i, r := range runes {
			offs[i] = n
			n += max(utf16.RuneLen(r), 1)
		}
		offs[len(runes)] = n
	}
	unit := func(i int) int {
		if offs == nil {
			return i
		}
		return offs[i]
	}
	at = func(i int) (int, int) {
		found, _, _ := purego.SyscallN(tokenizer.goTo, tok, uintptr(unit(i)))
		if found == 0 {
			return i, i + 1
		}
		from, n, _ := purego.SyscallN(tokenizer.tokenRange, tok)
		a, b := i, i+1
		for a > 0 && unit(a) > int(from) {
			a--
		}
		for b < len(runes) && unit(b) < int(from)+int(n) {
			b++
		}
		return a, b
	}
	return at, func() {
		purego.SyscallN(tokenizer.release, tok)
		purego.SyscallN(tokenizer.release, str)
	}
}
