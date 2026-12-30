package calls

import "strings"

func JSONObjectIn(text string) (string, bool) {
	return between(text, '{', '}')
}

func JSONArrayIn(text string) (string, bool) {
	return between(text, '[', ']')
}

func between(text string, opening, closing byte) (string, bool) {
	start := strings.IndexByte(text, opening)
	end := strings.LastIndexByte(text, closing)
	if start < 0 || end < start {
		return "", false
	}
	return text[start : end+1], true
}

func JSONFence(text string) (string, bool) {
	_, rest, ok := strings.Cut(text, "```json")
	if !ok {
		return "", false
	}
	fenced, _, ok := strings.Cut(rest, "```")
	return strings.TrimSpace(fenced), ok
}
