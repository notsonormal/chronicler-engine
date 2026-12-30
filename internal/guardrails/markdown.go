package guardrails

import (
	"regexp"
	"strings"
)

type mdKind int

const (
	mdProse mdKind = iota
	mdFenceOpen
	mdFenceBody
	mdFenceClose
)

type mdLine struct {
	n    int
	text string
	kind mdKind
	info string // of an opening fence
}

// The first group is what stands before the fence: the indent, and quote or list markers.
var fenceLine = regexp.MustCompile("^((?:\\s|>|[-*+]\\s|\\d+[.)]\\s)*)(```+|~~~+)\\s*(.*?)\\s*$")

// markdownLines splits a text as CommonMark reads its fences: a fence closes on a bare run of
// its own character that is at least as long as the opening one. unclosed is the line of a fence
// that no line closes, or 0.
func markdownLines(text string) (lines []mdLine, unclosed int) {
	open := ""
	for i, raw := range strings.Split(text, "\n") {
		line := mdLine{n: i + 1, text: strings.TrimSuffix(raw, "\r")}
		m := fenceLine.FindStringSubmatch(line.text)
		switch {
		case open == "" && m != nil && (m[2][0] != '`' || !strings.Contains(m[3], "`")):
			open, unclosed = m[2], line.n
			line.kind, line.info = mdFenceOpen, m[3]
		// A list marker starts an item, so it closes nothing.
		case open != "" && m != nil && strings.Trim(m[1], "> \t") == "" && m[3] == "" && strings.HasPrefix(m[2], open):
			open, unclosed = "", 0
			line.kind = mdFenceClose
		case open != "":
			line.kind = mdFenceBody
		}
		lines = append(lines, line)
	}
	return lines, unclosed
}

// splitCode takes the code spans out of a line of prose.
func splitCode(line string) (spans []string, rest string) {
	var kept strings.Builder
	for {
		at := strings.IndexByte(line, '`')
		if at < 0 {
			break
		}
		width := backticks(line[at:])
		kept.WriteString(line[:at])
		line = line[at+width:]
		end := closingRun(line, width)
		if end < 0 {
			continue
		}
		spans = append(spans, strings.TrimSpace(line[:end]))
		kept.WriteByte(' ')
		line = line[end+width:]
	}
	kept.WriteString(line)
	return spans, kept.String()
}

func backticks(s string) int { return len(s) - len(strings.TrimLeft(s, "`")) }

func closingRun(s string, width int) int {
	for from := 0; ; {
		at := strings.IndexByte(s[from:], '`')
		if at < 0 {
			return -1
		}
		at += from
		n := backticks(s[at:])
		if n == width {
			return at
		}
		from = at + n
	}
}
