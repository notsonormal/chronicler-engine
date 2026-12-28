// Package action parses player Action strings into free Actions or engine slash commands.
package action

import (
	"slices"
	"strings"
	"unicode"
)

// Kind identifies what kind of Action the player submitted.
// Its string values match the model actions in models/d1/JobBusy.tla.
type Kind string

const (
	// Typed is free text. It saves an Input with its Narration.
	Typed Kind = "typed"
	// Continue is an empty Action: it adds a Narration and no Input.
	Continue Kind = "cont"
	// Guide is a `/guide` Action.
	Guide Kind = "guide"
	// Impersonate is an `/impersonate` Action: the narrator writes the Input.
	Impersonate Kind = "imp"
	// Options is an `/options` Action: it replaces the offered set.
	Options Kind = "opts"
)

// Action is the parsed representation of a player submission.
type Action struct {
	Kind Kind
	Text string
}

// Commands are the slash commands of the engine, without the slash.
var Commands = map[string]Kind{"impersonate": Impersonate, "guide": Guide, "options": Options}

// Parse classifies a raw Action string into a free Action, a Continue, or an engine slash command.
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

// IsEngineCommand reports whether the Action is a built-in slash command rather than free text.
func (a Action) IsEngineCommand() bool {
	return slices.Contains([]Kind{Guide, Impersonate, Options}, a.Kind)
}
