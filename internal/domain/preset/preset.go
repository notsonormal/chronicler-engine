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

var AllTypes = []Type{System, Quantifier, ObjectiveCheck, Impersonate, Options}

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

func (t Type) Label() string {
	if t == ObjectiveCheck {
		return "Objective check"
	}
	return string(t)
}

func ParseType(raw string) (Type, error) {
	for _, t := range AllTypes {
		if t.WireName() == raw {
			return t, nil
		}
	}
	return "", errtext.New("Invalid preset type")
}

type ResponseLength string

const (
	LengthFlexible ResponseLength = "flexible"
	LengthShort    ResponseLength = "short"
	LengthModerate ResponseLength = "moderate"
	LengthLong     ResponseLength = "long"
)

var AllResponseLengths = []ResponseLength{LengthFlexible, LengthShort, LengthModerate, LengthLong}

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

var engineKeys = []string{"model", "messages", "stream", "max_tokens"}

var typedKeys = []string{"temperature", "top_p"}

type GenerationParameters struct {
	Temperature *float64       `json:"temperature,omitempty"`
	TopP        *float64       `json:"top_p,omitempty"`
	Custom      map[string]any `json:"custom,omitempty"`
}

func (g GenerationParameters) IsZero() bool {
	return g.Temperature == nil && g.TopP == nil && len(g.Custom) == 0
}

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

// Missing AllowedModes becomes an empty slice, as when a store reads p back.
func (p Preset) Clone() Preset {
	p.AllowedModes = append([]world.NarratorMode{}, p.AllowedModes...)
	p.Parameters = p.Parameters.Clone()
	if p.OptionCount != nil {
		count := *p.OptionCount
		p.OptionCount = &count
	}
	return p
}

func (p Preset) Allows(mode world.NarratorMode) bool { return slices.Contains(p.AllowedModes, mode) }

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

func NewVars(user string) Vars {
	return Vars{
		User:                 user,
		NarrativePerspective: "third",
		NarrativeTense:       "past",
		OptionCount:          "3",
		ResponseLength:       flexibleLength,
	}
}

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

func (p Preset) SystemText(v Vars) string {
	var parts []string
	if p.Role != "" {
		parts = append(parts, wrapXML(v.Render(p.Role), "Role"))
	}
	if p.Instructions != "" {
		parts = append(parts, wrapXML(v.Render(p.Instructions), "Instructions"))
	}
	return strings.Join(parts, "\n\n")
}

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

func (p Preset) AssembledText(v *Vars) string {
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
	if p.OutputFormat != "" {
		parts = append(parts, wrapXML(render(p.OutputFormat), "OutputFormat"))
	}
	return strings.Join(parts, "\n\n")
}

func ReplaceUserPlaceholder(text, personaName string) string {
	if strings.TrimSpace(personaName) == "" {
		return text
	}
	return strings.ReplaceAll(text, "{{user}}", personaName)
}
