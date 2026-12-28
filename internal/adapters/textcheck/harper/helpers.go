// Package harper implements ports.TextChecker by supervising a persistent harper-ls
// stdio process with isolated temporary dictionaries.
package harper

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

//go:embed rules.json
var rulesJSON []byte

// ErrHelperNotFound reports that the harper-ls executable could not be located.
var ErrHelperNotFound = errors.New("harper-ls helper not found")

var (
	rulesOnce sync.Once
	baseRules map[string]bool
	rulesErr  error
)

func loadBaseRules() (map[string]bool, error) {
	rulesOnce.Do(func() {
		rulesErr = json.Unmarshal(rulesJSON, &baseRules)
	})
	return baseRules, rulesErr
}

func lintersForMode(mode settings.TextCheckMode) (map[string]any, error) {
	switch mode {
	case settings.TextCheckSpell, settings.TextCheckGrammar, settings.TextCheckSpellGrammar:
	case settings.TextCheckDisabled:
		return nil, fmt.Errorf("unsupported text check mode: %q", mode)
	default:
		return nil, fmt.Errorf("unsupported text check mode: %q", mode)
	}
	rules, err := loadBaseRules()
	if err != nil {
		return nil, fmt.Errorf("decode embedded harper rules: %w", err)
	}
	out := make(map[string]any, len(rules)+2)
	for name, enabled := range rules {
		switch mode {
		case settings.TextCheckDisabled:
			return nil, fmt.Errorf("unsupported text check mode: %q", mode)
		case settings.TextCheckSpell:
			enabled = name == "SpellCheck"
		case settings.TextCheckGrammar:
			if name == "SpellCheck" || name == "AvoidCurses" {
				enabled = false
			}
		case settings.TextCheckSpellGrammar:
			if name == "AvoidCurses" {
				enabled = false
			}
		}
		out[name] = enabled
	}
	out["AvoidCurses"] = false
	if mode == settings.TextCheckSpell {
		out["SpellCheck"] = true
	}
	if mode == settings.TextCheckGrammar {
		out["SpellCheck"] = false
	}
	return out, nil
}

// DictionaryWords splits ignored phrases into Harper user-dictionary entries,
// adding possessive forms because Harper checks possessives as separate words.
func DictionaryWords(ignored []string) []string {
	var out []string
	for _, entry := range ignored {
		var cur []rune
		flush := func() {
			if len(cur) == 0 {
				return
			}
			w := strings.TrimFunc(string(cur), isApostrophe)
			cur = cur[:0]
			if w == "" {
				return
			}
			base := strings.TrimSuffix(w, "'s")
			if base == w {
				base = strings.TrimSuffix(w, "\u2019s")
			}
			if base == "" {
				return
			}
			out = append(out, base, base+"'s")
		}
		for _, r := range entry {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || isApostrophe(r) {
				cur = append(cur, r)
			} else {
				flush()
			}
		}
		flush()
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func isApostrophe(r rune) bool {
	return r == '\'' || r == '\u2019'
}

func lintKindToIssueKind(k string) ports.IssueKind {
	switch k {
	case "Spelling":
		return ports.IssueSpell
	case "Capitalization":
		return ports.IssueCapitalization
	case "Formatting":
		return ports.IssueFormatting
	case "Repetition", "Readability", "Style", "Redundancy":
		return ports.IssueStyle
	case "Enhancement", "WordChoice", "Word Choice", "Grammar", "Agreement",
		"WordOrder", "Usage", "Malapropism", "Eggcorn", "Nonstandard",
		"Regionalism", "BoundaryError", "Typo":
		return ports.IssueGrammar
	default:
		return ports.IssueOther
	}
}

// lspPosToByte converts a zero-based LSP UTF-16 line/character position into a byte offset in text.
func lspPosToByte(text string, line, utf16Col int) int {
	if line < 0 {
		return 0
	}
	curLine := 0
	u16 := 0
	for byteOff, r := range text {
		if curLine == line && u16 >= utf16Col {
			return byteOff
		}
		if r == '\n' {
			if curLine == line {
				return byteOff
			}
			curLine++
			u16 = 0
			continue
		}
		w := 1
		if r > 0xFFFF {
			w = 2
		}
		if curLine == line && u16+w > utf16Col {
			return byteOff
		}
		u16 += w
	}
	return len(text)
}

type lspSuggestion struct {
	ReplaceWith []rune
	InsertAfter []rune
	Remove      bool
	Present     bool
}

func (s *lspSuggestion) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if v, ok := raw["ReplaceWith"]; ok {
		r, err := decodeRunes(v)
		if err != nil {
			return err
		}
		s.ReplaceWith = r
		s.Present = true
		return nil
	}
	if v, ok := raw["InsertAfter"]; ok {
		r, err := decodeRunes(v)
		if err != nil {
			return err
		}
		s.InsertAfter = r
		s.Present = true
		return nil
	}
	if _, ok := raw["Remove"]; ok {
		s.Remove = true
		s.Present = true
	}
	return nil
}

func decodeRunes(raw json.RawMessage) ([]rune, error) {
	var arr []string
	if err := json.Unmarshal(raw, &arr); err == nil {
		out := []rune{}
		for _, s := range arr {
			out = append(out, []rune(s)...)
		}
		return out, nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return []rune(str), nil
	}
	var nums []rune
	if err := json.Unmarshal(raw, &nums); err == nil {
		return nums, nil
	}
	return nil, fmt.Errorf("invalid rune list: %s", string(raw))
}

func applyFirstSuggestions(text string, issues []ports.TextIssue, sugs []lspSuggestion) string {
	type replacement struct {
		start int
		end   int
		sug   lspSuggestion
	}
	repls := make([]replacement, 0, len(issues))
	for i, iss := range issues {
		if i >= len(sugs) || !sugs[i].Present {
			continue
		}
		if iss.SpanStart < 0 || iss.SpanStart > iss.SpanEnd || iss.SpanEnd > len(text) {
			continue
		}
		repls = append(repls, replacement{start: iss.SpanStart, end: iss.SpanEnd, sug: sugs[i]})
	}
	if len(repls) == 0 {
		return text
	}
	sort.Slice(repls, func(i, j int) bool {
		if repls[i].start != repls[j].start {
			return repls[i].start > repls[j].start
		}
		return repls[i].end > repls[j].end
	})
	chars := []rune(text)
	minStart := len(text) + 1
	for _, r := range repls {
		if r.end > minStart {
			continue
		}
		start := len([]rune(text[:r.start]))
		end := len([]rune(text[:r.end]))
		if start > end || end > len(chars) {
			continue
		}
		switch {
		case r.sug.Remove:
			chars = slices.Replace(chars, start, end)
		case r.sug.InsertAfter != nil:
			chars = slices.Insert(chars, end, r.sug.InsertAfter...)
		default:
			chars = slices.Replace(chars, start, end, r.sug.ReplaceWith...)
		}
		minStart = r.start
	}
	return string(chars)
}

func binaryName() string {
	if runtime.GOOS == "windows" {
		return "harper-ls.exe"
	}
	return "harper-ls"
}

func resolveBinary(explicit string, exePath func() (string, error), lookPath func(string) (string, error)) (string, error) {
	if explicit != "" {
		if isRegularFile(explicit) {
			return explicit, nil
		}
		return "", fmt.Errorf("%w: %s", ErrHelperNotFound, explicit)
	}
	name := binaryName()
	if exePath != nil {
		if exe, err := exePath(); err == nil && exe != "" {
			candidate := filepath.Join(filepath.Dir(exe), name)
			if isRegularFile(candidate) {
				return candidate, nil
			}
		}
	}
	if lookPath != nil {
		if found, err := lookPath(name); err == nil && found != "" {
			return found, nil
		}
	}
	return "", fmt.Errorf("%w: place %s beside the executable or on PATH", ErrHelperNotFound, name)
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func fileURI(path string) string {
	slashed := filepath.ToSlash(path)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return (&url.URL{Scheme: "file", Path: slashed}).String()
}
