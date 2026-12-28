package views

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// WordChange classifies one contiguous run in a word-level Draft diff.
type WordChange int

const (
	WordKept WordChange = iota
	WordCut
	WordAdded
)

// WordRun holds one diff run together with trailing whitespace rendered outside its markup tag.
type WordRun struct {
	Change     WordChange
	Words      string
	SpaceAfter string
}

type diffWord struct {
	word       string
	spaceAfter string
}

// mostWordPairs bounds the LCS table allocation (one cell per word pair).
const mostWordPairs = 4_000_000

// DraftChangesBetween returns inline word-level changes from before to after.
// Words compare without surrounding whitespace so reflowed line breaks mark no change.
func DraftChangesBetween(before, after string) []WordRun {
	bw := splitWords(before)
	aw := splitWords(after)
	var runs []WordRun
	for _, item := range diffWords(bw, aw) {
		runs = pushWordRun(runs, item.change, item.word)
	}
	spaceBetweenRuns(runs)
	return runs
}

type taggedWord struct {
	change WordChange
	word   diffWord
}

func splitWords(text string) []diffWord {
	var words []diffWord
	rest := strings.TrimLeftFunc(text, unicode.IsSpace)
	for len(rest) > 0 {
		wordEnd := findRune(rest, unicode.IsSpace)
		if wordEnd < 0 {
			wordEnd = len(rest)
		}
		word, afterWord := rest[:wordEnd], rest[wordEnd:]
		spaceEnd := findRune(afterWord, func(r rune) bool { return !unicode.IsSpace(r) })
		if spaceEnd < 0 {
			spaceEnd = len(afterWord)
		}
		spaceAfter, next := afterWord[:spaceEnd], afterWord[spaceEnd:]
		words = append(words, diffWord{word: word, spaceAfter: spaceAfter})
		rest = next
	}
	return words
}

func findRune(s string, match func(rune) bool) int {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if match(r) {
			return i
		}
		i += size
	}
	return -1
}

func diffWords(before, after []diffWord) []taggedWord {
	start := 0
	for start < len(before) && start < len(after) && before[start].word == after[start].word {
		start++
	}
	end := 0
	for end < len(before)-start && end < len(after)-start &&
		before[len(before)-1-end].word == after[len(after)-1-end].word {
		end++
	}
	mid := middleChanges(before[start:len(before)-end], after[start:len(after)-end])
	out := make([]taggedWord, 0, start+len(mid)+end)
	for _, w := range after[:start] {
		out = append(out, taggedWord{change: WordKept, word: w})
	}
	out = append(out, mid...)
	for _, w := range after[len(after)-end:] {
		out = append(out, taggedWord{change: WordKept, word: w})
	}
	return out
}

func middleChanges(cut, added []diffWord) []taggedWord {
	if len(added) > 0 && len(cut) > mostWordPairs/len(added) {
		out := make([]taggedWord, 0, len(cut)+len(added))
		for _, w := range cut {
			out = append(out, taggedWord{change: WordCut, word: w})
		}
		for _, w := range added {
			out = append(out, taggedWord{change: WordAdded, word: w})
		}
		return out
	}
	cols := len(added) + 1
	common := make([]uint32, (len(cut)+1)*cols)
	for i := len(cut) - 1; i >= 0; i-- {
		for j := len(added) - 1; j >= 0; j-- {
			if cut[i].word == added[j].word {
				common[i*cols+j] = common[(i+1)*cols+j+1] + 1
			} else {
				common[i*cols+j] = max(common[(i+1)*cols+j], common[i*cols+j+1])
			}
		}
	}
	out := make([]taggedWord, 0, len(cut)+len(added))
	i, j := 0, 0
	for i < len(cut) && j < len(added) {
		switch {
		case cut[i].word == added[j].word:
			out = append(out, taggedWord{change: WordKept, word: added[j]})
			i++
			j++
		case common[(i+1)*cols+j] >= common[i*cols+j+1]:
			out = append(out, taggedWord{change: WordCut, word: cut[i]})
			i++
		default:
			out = append(out, taggedWord{change: WordAdded, word: added[j]})
			j++
		}
	}
	for ; i < len(cut); i++ {
		out = append(out, taggedWord{change: WordCut, word: cut[i]})
	}
	for ; j < len(added); j++ {
		out = append(out, taggedWord{change: WordAdded, word: added[j]})
	}
	return out
}

func pushWordRun(runs []WordRun, change WordChange, word diffWord) []WordRun {
	if n := len(runs); n > 0 && runs[n-1].Change == change {
		runs[n-1].Words += runs[n-1].SpaceAfter + word.word
		runs[n-1].SpaceAfter = word.spaceAfter
		return runs
	}
	return append(runs, WordRun{Change: change, Words: word.word, SpaceAfter: word.spaceAfter})
}

// spaceBetweenRuns collapses any paragraph break after a cut run when another run follows it,
// and ensures adjacent runs stay separated by at least one space.
func spaceBetweenRuns(runs []WordRun) {
	for i := 0; i < len(runs)-1; i++ {
		if runs[i].Change == WordCut || runs[i].SpaceAfter == "" {
			runs[i].SpaceAfter = " "
		}
	}
}
