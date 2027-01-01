package world

import "strings"

const partKeyMaxLen = 48

// newPartKey makes the key of a new part of a World from its name and a tag. part is the word
// that stands for a name with no usable letters.
func newPartKey(name, part, tag string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r == '\'' || r == '’':
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if gap && b.Len() > 0 {
				b.WriteByte('_')
			}
			gap = false
			b.WriteRune(r)
		default:
			gap = true
		}
		if b.Len() >= partKeyMaxLen {
			break
		}
	}
	words := b.String()
	if words == "" || words[0] < 'a' {
		words = strings.TrimSuffix(part+"_"+words, "_")
	}
	return words + "_" + tag
}
