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
	SpeakerMarkup  bool                 `json:"speaker_markup,omitempty"`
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

const responseLengthPlaceholder = "{{response_length}}"

func (p Preset) UsesResponseLength() bool {
	if p.Type != System {
		return false
	}
	for _, text := range []string{p.Role, p.Instructions, p.WritingStyle, p.OutputFormat} {
		if strings.Contains(text, responseLengthPlaceholder) {
			return true
		}
	}
	return false
}

func BothModes() []world.NarratorMode {
	return []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
}

func NormalizeAllowedModes(modes []world.NarratorMode) ([]world.NarratorMode, error) {
	if len(modes) == 0 {
		return nil, errtext.Wrap(errtext.ErrInvalidInput, "Choose at least one mode")
	}
	out := make([]world.NarratorMode, 0, len(modes))
	for _, m := range modes {
		if !m.Valid() {
			return nil, errtext.Wrapf(errtext.ErrInvalidInput, "unknown narrator mode %q", m)
		}
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out, nil
}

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

func CheckNameAvailable(siblings []Preset, kind Type, candidate string, exceptID ident.PresetID) error {
	if !NameAvailable(siblings, kind, candidate, exceptID) {
		return errtext.Wrapf(errtext.ErrDuplicateName, "A %s preset named '%s' already exists", kind.WireName(), strings.TrimSpace(candidate))
	}
	return nil
}

func (p Preset) CheckSlot(slotType Type, mode world.NarratorMode) error {
	if p.Type != slotType {
		return errtext.Wrapf(errtext.ErrInvalidInput, "Preset '%s' is of type %s and cannot be used for %s", p.Name, p.Type.Label(), slotType.Label())
	}
	if mode != "" && !p.Allows(mode) {
		return errtext.Wrapf(errtext.ErrPresetModeNotAllowed, "Preset not allowed for %s mode: %s", mode, p.Name)
	}
	return nil
}

func (p Preset) CheckSavable(shipped bool) error {
	if shipped || p.IsDefault {
		return errtext.Wrap(errtext.ErrReadOnly, "Cannot edit default presets")
	}
	if p.ID == "" {
		return errtext.Wrap(errtext.ErrInvalidInput, "preset id is empty")
	}
	if err := p.Validate(); err != nil {
		return errtext.Wrap(errtext.ErrInvalidInput, err.Error())
	}
	return nil
}

func (p Preset) CheckTypeUnchanged(existing Type) error {
	if existing != p.Type {
		return errtext.Wrapf(errtext.ErrInvalidInput, "cannot change preset type of %q from %s to %s", p.ID, existing, p.Type)
	}
	return nil
}

func (p Preset) CheckUsedInMode(mode world.NarratorMode) error {
	if mode != "" && !p.Allows(mode) {
		return errtext.Wrapf(errtext.ErrInUse, "preset %q is in use for %s mode", p.ID, mode)
	}
	return nil
}

// A use that the stored preset already did not allow stays editable.
func (p Preset) CheckUsedInModeAfterEdit(previous Preset, mode world.NarratorMode) error {
	if !previous.Allows(mode) {
		return nil
	}
	return p.CheckUsedInMode(mode)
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
	if p.SpeakerMarkup && p.Type != System {
		return errtext.Errorf("Preset '%s' is not a System preset and cannot set speaker markup", p.ID)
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

func VarsFor(persona world.Persona, perspective world.Perspective, tense world.Tense) Vars {
	v := NewVars(persona.Name)
	v.PersonaDescription = persona.Description
	v.PersonaPersonality = persona.Personality
	v.PersonaBackground = persona.Scenario
	if perspective != "" {
		v.NarrativePerspective = string(perspective)
	}
	if tense != "" {
		v.NarrativeTense = string(tense)
	}
	return v
}

func (v Vars) Render(text string) string {
	return joinParts(v.renderParts(text, ""))
}

func (v Vars) renderParts(raw string, baseKind SectionKind) []Part {
	segs := splitWorldPlaceholder(raw, "{{story_frame}}", baseKind, SectionStoryFrame, v.storyFrameBlock())
	ws := v.writingStyleBlock()
	next := make([]Part, 0, len(segs))
	for _, seg := range segs {
		next = append(next, splitWorldPlaceholder(seg.Text, "{{writing_style}}", seg.Kind, SectionWorldWritingStyle, ws)...)
	}
	for i := range next {
		next[i].Text = v.renderBase(next[i].Text)
	}
	return next
}

func splitWorldPlaceholder(text, placeholder string, baseKind, matchKind SectionKind, block string) []Part {
	if block == "" {
		cleaned := replaceOptionalBlock(text, placeholder, "")
		if cleaned == "" {
			return nil
		}
		return []Part{{Kind: baseKind, Text: cleaned}}
	}
	if !strings.Contains(text, placeholder) {
		if text == "" {
			return nil
		}
		return []Part{{Kind: baseKind, Text: text}}
	}
	var segs []Part
	for len(text) > 0 {
		idx := strings.Index(text, placeholder)
		if idx < 0 {
			segs = append(segs, Part{Kind: baseKind, Text: text})
			break
		}
		if idx > 0 {
			segs = append(segs, Part{Kind: baseKind, Text: text[:idx]})
		}
		segs = append(segs, Part{Kind: matchKind, Text: block})
		text = text[idx+len(placeholder):]
	}
	return segs
}

func joinParts(parts []Part) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0].Text
	}
	size := 0
	for _, p := range parts {
		size += len(p.Text)
	}
	var b strings.Builder
	b.Grow(size)
	for _, p := range parts {
		b.WriteString(p.Text)
	}
	return b.String()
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
		responseLengthPlaceholder, v.ResponseLength,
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
	return joinParts(wrapXMLParts([]Part{{Text: content}}, tag, ""))
}

type SectionKind string

const (
	SectionRole              SectionKind = "role"
	SectionInstructions      SectionKind = "instructions"
	SectionWritingStyle      SectionKind = "writing_style"
	SectionOutputFormat      SectionKind = "output_format"
	SectionStoryFrame        SectionKind = "story_frame"
	SectionWorldWritingStyle SectionKind = "world_writing_style"
)

type Part struct {
	Kind SectionKind
	Text string
}

func wrapXMLParts(segs []Part, tag string, baseKind SectionKind) []Part {
	nonEmpty := make([]Part, 0, len(segs))
	for _, seg := range segs {
		if seg.Text != "" {
			nonEmpty = append(nonEmpty, seg)
		}
	}
	if n := len(nonEmpty); n > 0 {
		nonEmpty[n-1].Text = strings.TrimSuffix(nonEmpty[n-1].Text, "\n")
		if nonEmpty[n-1].Text == "" {
			nonEmpty = nonEmpty[:n-1]
		}
	}
	if len(nonEmpty) == 0 {
		return []Part{{Kind: baseKind, Text: "<" + tag + ">\n\n</" + tag + ">"}}
	}
	atLineStart := true
	for i := range nonEmpty {
		isLastSeg := i == len(nonEmpty)-1
		lines := strings.Split(nonEmpty[i].Text, "\n")
		var b strings.Builder
		b.Grow(len(nonEmpty[i].Text) + len(lines)*4)
		for j, line := range lines {
			hasNewlineAfter := j < len(lines)-1
			if hasNewlineAfter || isLastSeg {
				line = strings.TrimSuffix(line, "\r")
			}
			if line != "" {
				if atLineStart {
					b.WriteString("    ")
					atLineStart = false
				}
				b.WriteString(line)
			}
			if hasNewlineAfter {
				b.WriteByte('\n')
				atLineStart = true
			}
		}
		nonEmpty[i].Text = b.String()
	}
	if nonEmpty[0].Kind == baseKind {
		nonEmpty[0].Text = "<" + tag + ">\n" + nonEmpty[0].Text
	} else {
		nonEmpty = append([]Part{{Kind: baseKind, Text: "<" + tag + ">\n"}}, nonEmpty...)
	}
	if nonEmpty[len(nonEmpty)-1].Kind == baseKind {
		nonEmpty[len(nonEmpty)-1].Text += "\n</" + tag + ">"
	} else {
		nonEmpty = append(nonEmpty, Part{Kind: baseKind, Text: "\n</" + tag + ">"})
	}
	return nonEmpty
}

func renderWrappedField(raw, tag string, baseKind SectionKind, v Vars) []Part {
	if raw == "" {
		return nil
	}
	return wrapXMLParts(v.renderParts(raw, baseKind), tag, baseKind)
}

func (p Preset) SystemParts(v Vars) []Part {
	role := renderWrappedField(p.Role, "Role", SectionRole, v)
	instr := renderWrappedField(p.Instructions, "Instructions", SectionInstructions, v)
	if len(role) > 0 && len(instr) > 0 {
		role[len(role)-1].Text += "\n\n"
	}
	return append(role, instr...)
}

func (p Preset) PostHistoryParts(v Vars) []Part {
	ws := renderWrappedField(p.WritingStyle, "WritingStyle", SectionWritingStyle, v)
	of := renderWrappedField(p.OutputFormat, "OutputFormat", SectionOutputFormat, v)
	if len(ws) > 0 && len(of) > 0 {
		ws[len(ws)-1].Text += "\n\n"
	}
	return append(ws, of...)
}

func (p Preset) AssembledText(v *Vars) string {
	if v != nil {
		var parts []string
		if sys := p.SystemParts(*v); len(sys) > 0 {
			parts = append(parts, joinParts(sys))
		}
		if post := p.PostHistoryParts(*v); len(post) > 0 {
			parts = append(parts, joinParts(post))
		}
		return strings.Join(parts, "\n\n")
	}
	var parts []string
	for _, f := range []struct{ text, tag string }{
		{p.Role, "Role"},
		{p.Instructions, "Instructions"},
		{p.WritingStyle, "WritingStyle"},
		{p.OutputFormat, "OutputFormat"},
	} {
		if f.text != "" {
			parts = append(parts, wrapXML(f.text, f.tag))
		}
	}
	return strings.Join(parts, "\n\n")
}

func ReplaceUserPlaceholder(text, personaName string) string {
	if strings.TrimSpace(personaName) == "" {
		return text
	}
	return strings.ReplaceAll(text, "{{user}}", personaName)
}
