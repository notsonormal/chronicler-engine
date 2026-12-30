// Package action parses player Action strings into free Actions or engine slash commands.
package action

import (
	"slices"
	"strings"
	"unicode"
)

// Its string values match the model actions in models/d1/JobBusy.tla.
type Kind string

const (
	// Typed is free text. It saves an Input with its Narration.
	Typed Kind = "typed"
	// Continue is an empty Action: it adds a Narration and no Input.
	Continue Kind = "cont"
	Guide    Kind = "guide"
	// Impersonate: the narrator writes the Input.
	Impersonate Kind = "imp"
	// Options replaces the offered set.
	Options Kind = "opts"
)

type Action struct {
	Kind Kind
	Text string
}

var Commands = map[string]Kind{"impersonate": Impersonate, "guide": Guide, "options": Options}

// Unrecognized slash commands parse as Typed with the original input.
func Parse(input string) Action {
	trimmed := strings.TrimLeftFunc(input, unicode.IsSpace)
	if trimmed == "" {
		return Action{Kind: Continue}
	}
	afterSlash, ok := strings.CutPrefix(trimmed, "/")
	if !ok {
		return Action{Kind: Typed, Text: input}
	}
	cmd, arg := afterSlash, ""
	if idx := strings.IndexFunc(afterSlash, unicode.IsSpace); idx >= 0 {
		cmd = afterSlash[:idx]
		arg = strings.TrimSpace(afterSlash[idx:])
	}
	if kind, ok := Commands[strings.ToLower(cmd)]; ok {
		return Action{Kind: kind, Text: arg}
	}
	return Action{Kind: Typed, Text: input}
}

func (a Action) IsEngineCommand() bool {
	return slices.Contains([]Kind{Guide, Impersonate, Options}, a.Kind)
}
