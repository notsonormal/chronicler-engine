// Package options parses answers from the Options Agent and resolves its option count.
package options

import (
	"regexp"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
)

// DefaultCount is the number of Options requested when a preset sets no OptionCount.
const DefaultCount = 3

const optionsFormat = "options as `<Suggestion>` tags, a numbered list or `Suggestion N:` lines"

// Compiled separately because models sometimes omit inner or trailing closing tags.
var (
	reSuggestionOpen   = regexp.MustCompile(`(?i)<Suggestion>`)
	reSuggestionClose  = regexp.MustCompile(`(?i)</Suggestion>`)
	reNumberedLine     = regexp.MustCompile(`(?m)^\s*\d+[.)]\s+(.+?)\s*$`)
	reSuggestionPrefix = regexp.MustCompile(`(?im)suggestion\s+\d+\s*:\s*(.+?)\s*$`)
)

// Count returns the preset's OptionCount, or DefaultCount when unset.
func Count(p preset.Preset) int {
	if p.OptionCount != nil {
		return *p.OptionCount
	}
	return DefaultCount
}

func parseSuggestionTags(response string, take int) []string {
	opens := reSuggestionOpen.FindAllStringIndex(response, -1)
	if len(opens) == 0 {
		return nil
	}
	if len(opens) == 1 && !reSuggestionClose.MatchString(response[opens[0][1]:]) {
		return nil
	}
	var items []string
	for i, open := range opens {
		end := len(response)
		if i+1 < len(opens) {
			end = opens[i+1][0]
		}
		body := response[open[1]:end]
		if closeIdx := reSuggestionClose.FindStringIndex(body); closeIdx != nil {
			body = body[:closeIdx[0]]
		}
		trimmed := strings.TrimSpace(body)
		if trimmed == "" {
			continue
		}
		items = append(items, trimmed)
		if len(items) == take {
			break
		}
	}
	return items
}

// Parse extracts up to count (at least 1) option strings using the first matching shape so
// one answer never mixes formats.
func Parse(response string, count int) []string {
	take := max(count, 1)
	if tagged := parseSuggestionTags(response, take); len(tagged) > 0 {
		return tagged
	}
	for _, re := range []*regexp.Regexp{reNumberedLine, reSuggestionPrefix} {
		matches := re.FindAllStringSubmatch(response, -1)
		var items []string
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			trimmed := strings.TrimSpace(m[1])
			if trimmed == "" {
				continue
			}
			items = append(items, trimmed)
			if len(items) == take {
				break
			}
		}
		if len(items) > 0 {
			return items
		}
	}
	return nil
}

// Read refuses answers cut at the output limit before parsing, and refuses answers with no
// recognizable option shape, so callers retry and record failed attempts cleanly.
func Read(answer string, stoppedAtLimit bool, rawResponse string, count int) ([]string, error) {
	if stoppedAtLimit {
		return nil, &ports.ModelError{Kind: ports.ErrTooLong, RawResponse: rawResponse}
	}
	items := Parse(answer, count)
	if len(items) == 0 {
		return nil, &ports.ModelError{
			Kind:           ports.ErrParse,
			ExpectedFormat: optionsFormat,
			RawResponse:    rawResponse,
			Detail:         "the answer has none of these shapes",
		}
	}
	return items, nil
}
