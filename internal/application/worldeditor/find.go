package worldeditor

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// findAround is how many characters of a text Find shows on each side of a match.
const findAround = 40

// Match finds query in text without regard to case, points and accents. It gives the match and the
// text around it as they are written, with "…" where the text goes on.
func Match(text, query string) (before, match, after string, found bool) {
	wanted, _ := fold(query)
	if len(wanted) == 0 {
		return "", "", "", false
	}
	folded, starts := fold(text)
	at := indexRunes(folded, wanted)
	if at < 0 {
		return "", "", "", false
	}
	start, last := starts[at], starts[at+len(wanted)-1]
	_, size := utf8.DecodeRuneInString(text[last:])
	end := last + size
	// An accent that is written after its letter belongs to the match.
	for end < len(text) {
		r, n := utf8.DecodeRuneInString(text[end:])
		if !unicode.Is(unicode.Mn, r) {
			break
		}
		end += n
	}
	head, tail := []rune(text[:start]), []rune(text[end:])
	before = string(head)
	if len(head) > findAround {
		before = "…" + string(head[len(head)-findAround:])
	}
	after = string(tail)
	if len(tail) > findAround {
		after = string(tail[:findAround]) + "…"
	}
	return before, text[start:end], after, true
}

// fold gives the letters of text in lower case without accents and points, and for each one the byte
// at which its character starts in text.
func fold(text string) (folded []rune, starts []int) {
	for at, r := range text {
		for _, part := range norm.NFD.String(string(r)) {
			if part == '.' || unicode.Is(unicode.Mn, part) {
				continue
			}
			folded, starts = append(folded, unicode.ToLower(part)), append(starts, at)
		}
	}
	return folded, starts
}

func indexRunes(text, wanted []rune) int {
	for i := 0; i+len(wanted) <= len(text); i++ {
		if slices.Equal(text[i:i+len(wanted)], wanted) {
			return i
		}
	}
	return -1
}

// oneLine is text with each run of white space as one space.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }
