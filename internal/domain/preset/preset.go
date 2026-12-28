// Package preset holds the prompt presets and the template variables that fill them.
package preset

import (
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type Type string

const (
	System         Type = "System"
	Quantifier     Type = "Quantifier"
	ObjectiveCheck Type = "ObjectiveCheck"
	Impersonate    Type = "Impersonate"
	Options        Type = "Options"
)

// AllTypes lists the prompt preset categories in panel order.
var AllTypes = []Type{System, Quantifier, ObjectiveCheck, Impersonate, Options}

// WireName returns the lowercase wire identifier used by forms and error messages.
func (t Type) WireName() string {
	switch t {
	case System:
		return "system"
	case Quantifier:
		return "quantifier"
	case ObjectiveCheck:
		return "objective_check"
	case Impersonate:
		return "impersonate"
	case Options:
		return "options"
	default:
		return strings.ToLower(string(t))
	}
}

// Label is the name of the type on the screen.
func (t Type) Label() string {
	if t == ObjectiveCheck {
		return "Objective check"
	}
	return string(t)
}

// ParseType reads the wire name of a prompt preset type.
func ParseType(raw string) (Type, error) {
	for _, t := range AllTypes {
		if t.WireName() == raw {
			return t, nil
		}
	}
	return "", errtext.New("Invalid preset type")
}

// ResponseLength is a System preset's narration length rule.
type ResponseLength string

const (
	LengthFlexible ResponseLength = "flexible"
	LengthShort    ResponseLength = "short"
	LengthModerate ResponseLength = "moderate"
	LengthLong     ResponseLength = "long"
)

// AllResponseLengths lists the System preset length choices in form order.
var AllResponseLengths = []ResponseLength{LengthFlexible, LengthShort, LengthModerate, LengthLong}

// Label returns the human-readable option label for a ResponseLength.
func (r ResponseLength) Label() string {
	switch r {
	case LengthShort:
		return "Short (under 150 words)"
	case LengthModerate:
		return "Moderate (150–300 words)"
	case LengthLong:
		return "Long (above 300 words)"
	case LengthFlexible:
		return "Flexible"
	default:
		return "Flexible"
	}
}

// ParseResponseLength parses an optional response length. Empty returns "".
func ParseResponseLength(raw string) (ResponseLength, error) {
	switch raw {
	case "":
		return "", nil
	case string(LengthFlexible):
		return LengthFlexible, nil
	case string(LengthShort):
		return LengthShort, nil
	case string(LengthModerate):
		return LengthModerate, nil
	case string(LengthLong):
		return LengthLong, nil
	default:
		return "", errtext.New("Invalid response length")
	}
}

// engineKeys are written into every model request body by the engine.
var engineKeys = []string{"model", "messages", "stream", "max_tokens"}

// typedKeys have dedicated fields on GenerationParameters so Custom cannot duplicate them.
var typedKeys = []string{"temperature", "top_p"}

// GenerationParameters holds optional per-preset model samplers and extra request keys.
type GenerationParameters struct {
	Temperature *float64       `json:"temperature,omitempty"`
	TopP        *float64       `json:"top_p,omitempty"`
	Custom      map[string]any `json:"custom,omitempty"`
}

// IsZero reports whether no sampler or custom parameter is set.
func (g GenerationParameters) IsZero() bool {
	return g.Temperature == nil && g.TopP == nil && len(g.Custom) == 0
}

// RefusedCustomKey returns the first engine-owned or typed sampler key found in Custom.
func (g GenerationParameters) RefusedCustomKey() string {
	for _, key := range engineKeys {
		if _, ok := g.Custom[key]; ok {
			return key
		}
	}
	for _, key := range typedKeys {
		if _, ok := g.Custom[key]; ok {
			return key
		}
	}
	return ""
}

// Clone returns a deep copy of GenerationParameters, normalizing an empty Custom map to nil.
func (g GenerationParameters) Clone() GenerationParameters {
	var out GenerationParameters
	if g.Temperature != nil {
		v := *g.Temperature
		out.Temperature = &v
	}
	if g.TopP != nil {
		v := *g.TopP
		out.TopP = &v
	}
	if len(g.Custom) > 0 {
		out.Custom = make(map[string]any, len(g.Custom))
		for k, v := range g.Custom {
			out.Custom[k] = cloneJSONValue(v)
		}
	}
	return out
}

func cloneJSONValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		cp := make(map[string]any, len(x))
		for k, item := range x {
			cp[k] = cloneJSONValue(item)
		}
		return cp
	case []any:
		cp := make([]any, len(x))
		for i, item := range x {
			cp[i] = cloneJSONValue(item)
		}
		return cp
	default:
		return v
	}
}

type Preset struct {
	ID             ident.PresetID       `json:"id"`
	Name           string               `json:"name"`
	Type           Type                 `json:"preset_type"`
	Role           string               `json:"role"`
	Instructions   string               `json:"instructions"`
	WritingStyle   string               `json:"writing_style"`
	OutputFormat   string               `json:"output_format"`
	AllowedModes   []world.NarratorMode `json:"allowed_modes"`
	IsDefault      bool                 `json:"is_default"`
	Parameters     GenerationParameters `json:"parameters,omitempty"`
	OptionCount    *int                 `json:"option_count,omitempty"`
	ResponseLength ResponseLength       `json:"response_length,omitempty"`
}

// Clone returns a copy of p that shares nothing with it. Missing AllowedModes become an empty list,
// as they are when a store reads them back.
func (p Preset) Clone() Preset {
	p.AllowedModes = append([]world.NarratorMode{}, p.AllowedModes...)
	p.Parameters = p.Parameters.Clone()
	if p.OptionCount != nil {
		count := *p.OptionCount
		p.OptionCount = &count
	}
	return p
}

// Allows is true when the preset may serve a Game in the Narrator Mode.
func (p Preset) Allows(mode world.NarratorMode) bool { return slices.Contains(p.AllowedModes, mode) }

// NameAvailable reports whether candidate is unique among siblings of kind after trimming and
// folding case, ignoring exceptID when non-empty.
func NameAvailable(siblings []Preset, kind Type, candidate string, exceptID ident.PresetID) bool {
	normalized := strings.ToLower(strings.TrimSpace(candidate))
	for _, s := range siblings {
		if s.Type != kind || (exceptID != "" && s.ID == exceptID) {
			continue
		}
		if strings.ToLower(strings.TrimSpace(s.Name)) == normalized {
			return false
		}
	}
	return true
}

// Validate checks preset type, allowed modes, response length, and option count invariants.
func (p Preset) Validate() error {
	switch p.Type {
	case System, Quantifier, ObjectiveCheck, Impersonate, Options:
	default:
		return errtext.New("Invalid preset type")
	}
	if len(p.AllowedModes) == 0 {
		return fmt.Errorf("preset needs at least one allowed mode")
	}
	for _, m := range p.AllowedModes {
		if !m.Valid() {
			return fmt.Errorf("unknown narrator mode %q", m)
		}
	}
	if key := p.Parameters.RefusedCustomKey(); key != "" {
		return errtext.Errorf("Preset '%s' cannot set `%s` in its custom parameters: the engine or a field of the preset sets it", p.ID, key)
	}
	switch p.ResponseLength {
	case "", LengthFlexible, LengthShort, LengthModerate, LengthLong:
	default:
		return errtext.New("Invalid response length")
	}
	if p.ResponseLength != "" && p.Type != System {
		return errtext.Errorf("Preset '%s' is not a System preset and cannot set a response length", p.ID)
	}
	if p.OptionCount != nil {
		if *p.OptionCount <= 0 {
			return errtext.Errorf("Preset '%s' cannot offer 0 Options", p.ID)
		}
		if p.Type != Options {
			return errtext.Errorf("Preset '%s' is not an Options preset and cannot set an Options count", p.ID)
		}
	}
	return nil
}

const StoryFrameLeadIn = "Follow this World's story frame:"

const flexibleLength = "flexible, based on the current scene:\n" +
	"  - In an active conversation with another character, default to one dialogue line; optionally, " +
	"you may add a tag, thought, or brief voiced narration, then stop to allow back-and-forth dialogue " +
	"(10-50 words). Go longer (beyond 50 words) only if musing over a revelation, delivering an " +
	"uninterrupted monologue, the conversation concludes/is interrupted, or something happens beyond " +
	"the exchange.\n" +
	"  - When another player has high agency, keep it concise (below 150 words) and leave room for their input.\n" +
	"  - To progress (transitions, establishing shots, developments) or introduce an introspective moment " +
	"(memories, internal musings, planning), build content (above 150 words)."

// Vars are the `{{name}}` variables of a preset or of World text.
type Vars struct {
	User                 string
	PersonaDescription   string
	PersonaPersonality   string
	PersonaBackground    string
	NarrativePerspective string
	NarrativeTense       string
	OptionCount          string
	ResponseLength       string
	StoryFrame           string
	WritingStyle         string
}

// NewVars gives the defaults of the engine: third person, past tense, three options.
func NewVars(user string) Vars {
	return Vars{
		User:                 user,
		NarrativePerspective: "third",
		NarrativeTense:       "past",
		OptionCount:          "3",
		ResponseLength:       flexibleLength,
	}
}

// Render expands the World blocks first and renders their text like preset text, then fills the
// base variables. Empty World texts disappear with their placeholders and the blank line that
// follows a standalone placeholder line.
func (v Vars) Render(text string) string {
	withStoryFrame := replaceOptionalBlock(text, "{{story_frame}}", v.storyFrameBlock())
	withWorldBlocks := replaceOptionalBlock(withStoryFrame, "{{writing_style}}", v.writingStyleBlock())
	return v.renderBase(withWorldBlocks)
}

func (v Vars) renderBase(text string) string {
	return strings.NewReplacer(
		"{{user}}", v.User,
		"{{persona_description}}", v.PersonaDescription,
		"{{persona_personality}}", v.PersonaPersonality,
		"{{persona_background}}", v.PersonaBackground,
		"{{narrative_perspective}}", v.NarrativePerspective,
		"{{narrative_tense}}", v.NarrativeTense,
		"{{option_count}}", v.OptionCount,
		"{{response_length}}", v.ResponseLength,
	).Replace(text)
}

func (v Vars) storyFrameBlock() string {
	trimmed := strings.TrimSpace(v.StoryFrame)
	if trimmed == "" {
		return ""
	}
	return StoryFrameLeadIn + "\n<StoryFrame>\n" + v.renderBase(trimmed) + "\n</StoryFrame>"
}

func (v Vars) writingStyleBlock() string {
	trimmed := strings.TrimSpace(v.WritingStyle)
	if trimmed == "" {
		return ""
	}
	return "<WorldWritingStyle>\n" + v.renderBase(trimmed) + "\n</WorldWritingStyle>"
}

func replaceOptionalBlock(text, placeholder, block string) string {
	if !strings.Contains(text, placeholder) {
		return text
	}
	if block != "" {
		return strings.ReplaceAll(text, placeholder, block)
	}
	out := make([]string, 0, strings.Count(text, "\n")+1)
	skipFollowingBlank := false
	removedTrailingLine := false
	for line := range strings.Lines(text) {
		ended := strings.HasSuffix(line, "\n")
		if ended {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
		}
		if strings.TrimSpace(line) == placeholder {
			skipFollowingBlank = true
			removedTrailingLine = true
			continue
		}
		if skipFollowingBlank && line == "" {
			skipFollowingBlank = false
			continue
		}
		skipFollowingBlank = false
		removedTrailingLine = false
		out = append(out, strings.ReplaceAll(line, placeholder, ""))
	}
	if removedTrailingLine {
		for len(out) > 0 && out[len(out)-1] == "" {
			out = out[:len(out)-1]
		}
	}
	return strings.Join(out, "\n")
}

// ResponseLengthText is the text that `{{response_length}}` stands for. An unknown name,
// and no name, is the flexible length.
func ResponseLengthText(name ResponseLength) string {
	switch name {
	case LengthShort:
		return "Keep your response length under 150 words."
	case LengthModerate:
		return "Keep your response length between 150–300 words."
	case LengthLong:
		return "Keep your response length above 300 words."
	case LengthFlexible:
		return flexibleLength
	}
	return flexibleLength
}

// Field texts, each wrapped in its tag the way the prompt shows it.
func wrapXML(content, tag string) string {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		lines[i] = line
		if line != "" {
			lines[i] = "    " + line
		}
	}
	return "<" + tag + ">\n" + strings.Join(lines, "\n") + "\n</" + tag + ">"
}

// SystemText is the part of the preset that leads the prompt: role, instructions and the
// World's global rules.
func (p Preset) SystemText(globalRules []string, v Vars) string {
	var parts []string
	if p.Role != "" {
		parts = append(parts, wrapXML(v.Render(p.Role), "Role"))
	}
	if p.Instructions != "" {
		parts = append(parts, wrapXML(v.Render(p.Instructions), "Instructions"))
	}
	if len(globalRules) > 0 {
		rules := make([]string, len(globalRules))
		for i, rule := range globalRules {
			rules[i] = "- " + v.Render(rule)
		}
		parts = append(parts, wrapXML(strings.Join(rules, "\n"), "GlobalRules"))
	}
	return strings.Join(parts, "\n\n")
}

// PostHistoryText is the part of the preset that closes the prompt: writing style and
// output format.
func (p Preset) PostHistoryText(v Vars) string {
	var parts []string
	if p.WritingStyle != "" {
		parts = append(parts, wrapXML(v.Render(p.WritingStyle), "WritingStyle"))
	}
	if p.OutputFormat != "" {
		parts = append(parts, wrapXML(v.Render(p.OutputFormat), "OutputFormat"))
	}
	return strings.Join(parts, "\n\n")
}

// AssembledText is every field of the preset in one text: the form that a Quantifier or
// an Options preset takes as the system prompt of its call.
func (p Preset) AssembledText(globalRules []string, v *Vars) string {
	render := func(s string) string { return s }
	if v != nil {
		render = v.Render
	}
	var parts []string
	for _, f := range []struct{ text, tag string }{{p.Role, "Role"}, {p.Instructions, "Instructions"}, {p.WritingStyle, "WritingStyle"}} {
		if f.text != "" {
			parts = append(parts, wrapXML(render(f.text), f.tag))
		}
	}
	if len(globalRules) > 0 {
		rules := make([]string, len(globalRules))
		for i, rule := range globalRules {
			rules[i] = "- " + render(rule)
		}
		parts = append(parts, wrapXML(strings.Join(rules, "\n"), "GlobalRules"))
	}
	if p.OutputFormat != "" {
		parts = append(parts, wrapXML(render(p.OutputFormat), "OutputFormat"))
	}
	return strings.Join(parts, "\n\n")
}

// ReplaceUserPlaceholder fills `{{user}}` in an Action with the name of the Persona. A
// Persona with no name leaves the text as it is.
func ReplaceUserPlaceholder(text, personaName string) string {
	if strings.TrimSpace(personaName) == "" {
		return text
	}
	return strings.ReplaceAll(text, "{{user}}", personaName)
}
