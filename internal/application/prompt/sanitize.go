package prompt

import (
	"regexp"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

// imageLine matches a Markdown image along with trailing blank lines so an image
// between two paragraphs leaves one blank line between them.
var imageLine = regexp.MustCompile(`!\[[^\]\n]*\]\([^\s()]+\)[ \t]*(\r?\n[ \t]*)*`)

// RemoveImages strips Markdown image syntax from every prompt message without altering roles.
// It repeats only if an image removal exposes another image pattern, so the result is always
// idempotent and free of matching image lines.
func RemoveImages(parts []ports.Message) []ports.Message {
	clean := make([]ports.Message, len(parts))
	for i, part := range parts {
		text := imageLine.ReplaceAllString(part.Text, "")
		for strings.Contains(text, "![") {
			next := imageLine.ReplaceAllString(text, "")
			if next == text {
				break
			}
			text = next
		}
		clean[i] = ports.Message{Role: part.Role, Text: text}
	}
	return clean
}

// SanitizeForPrompt replaces each non-empty `{{...}}` block in player-supplied text with
// `[FILTERED]` so player input cannot inject template variables into the outgoing prompt.
func SanitizeForPrompt(s string) string {
	runes := []rune(s)
	var out strings.Builder
	for i := 0; i < len(runes); {
		if runes[i] == '{' && i+1 < len(runes) && runes[i+1] == '{' {
			if next, ok := scanFilteredBlock(runes, i+2); ok {
				out.WriteString("[FILTERED]")
				i = next
				continue
			}
			out.WriteString("{{")
			i += 2
			continue
		}
		out.WriteRune(runes[i])
		i++
	}
	return out.String()
}

func scanFilteredBlock(runes []rune, start int) (int, bool) {
	for k := start; k+1 < len(runes); k++ {
		if runes[k] == '}' && runes[k+1] == '}' {
			return k + 2, k > start
		}
	}
	return 0, false
}
