//go:build !darwin

package text

// systemWords is nil: the words are those the runes tell on their own
// (WordBoundary).
func systemWords([]rune) (at func(i int) (start, end int), done func()) { return nil, nil }
