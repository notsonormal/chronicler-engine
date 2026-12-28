package views

import (
	"context"
	"strings"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// PromptPresetBadge is a Mode default badge on a preset card.
type PromptPresetBadge struct {
	Label   string
	Tooltip string
}

// PromptPresetModeButton is a button that assigns a preset as a Narrator Mode default.
type PromptPresetModeButton struct {
	Label     string
	ModeQuery string
}

// PromptPresetCard is one card inside a Prompt Presets section.
type PromptPresetCard struct {
	ID                 ident.PresetID
	Name               string
	IsDefault          bool
	Preview            string
	ModeDefaultBadges  []PromptPresetBadge
	ModeDefaultButtons []PromptPresetModeButton
	UsedByGame         bool
}

// PromptPresetSection is one category section of the Prompt Presets panel.
type PromptPresetSection struct {
	Type        string
	Heading     string
	Description string
	AddLabel    string
	Cards       []PromptPresetCard
}

// PromptPresetsPanel is the read model of the `prompt-presets` screen part.
type PromptPresetsPanel struct {
	Sections []PromptPresetSection
}

// PromptPresetAddForm is the read model of the Add Preset dialog fragment.
type PromptPresetAddForm struct {
	PresetType            string
	Title                 string
	HasWritingStyle       bool
	HasResponseLength     bool
	ResponseLengthOptions []ChoiceOption
}

// PromptPresetEditForm is the read model of the Edit Preset dialog fragment.
type PromptPresetEditForm struct {
	ID                        ident.PresetID
	Name                      string
	PresetType                string
	Role                      string
	Instructions              string
	WritingStyle              string
	OutputFormat              string
	HasResponseLength         bool
	ResponseLengthOptions     []ChoiceOption
	NovelChecked              bool
	InteractiveFictionChecked bool
	NovelLabel                string
	InteractiveFictionLabel   string
}

// PromptPresetViewForm is the read model of the read-only View Preset dialog fragment.
type PromptPresetViewForm struct {
	Name                string
	Role                string
	Instructions        string
	WritingStyle        string
	OutputFormat        string
	HasResponseLength   bool
	ResponseLengthLabel string
}

type presetSectionSpec struct {
	kind        preset.Type
	title       string
	heading     string
	description string
	addLabel    string
}

var presetSections = []presetSectionSpec{
	{
		kind:        preset.System,
		title:       "System Prompt",
		heading:     "System Prompts",
		description: "These prompts are sent as the system message to the narration LLM.",
		addLabel:    "Add System Prompt Preset",
	},
	{
		kind:        preset.Quantifier,
		title:       "Quantifier Prompt",
		heading:     "Quantifier Prompts",
		description: "These prompts guide the quantifier LLM that determines which Characters are present and player movement.",
		addLabel:    "Add Quantifier Prompt Preset",
	},
	{
		kind:        preset.ObjectiveCheck,
		title:       "Objective Check Prompt",
		heading:     "Objective Check Prompts",
		description: "These prompts guide the Objective check call that reads the narrator's story to decide whether each askable Objective has happened.",
		addLabel:    "Add Objective Check Prompt Preset",
	},
	{
		kind:        preset.Impersonate,
		title:       "Impersonate Prompt",
		heading:     "Impersonate Prompts",
		description: "These prompts replace the narrator voice when the AI writes as the player's persona via /impersonate. Use the user and persona (persona_description, persona_personality, persona_background) macros to inject persona data.",
		addLabel:    "Add Impersonate Prompt Preset",
	},
	{
		kind:        preset.Options,
		title:       "Options Prompt",
		heading:     "Options Prompts",
		description: "These prompts guide the options LLM that generates the Options to pick from. Making one a Mode default sets the starting preset for new Games and Mode switches; a Game that chose its own Options preset keeps it.",
		addLabel:    "Add Options Prompt Preset",
	},
}

// PromptPresets builds the five-section read model of the `prompt-presets` screen part.
func (r *Reader) PromptPresets(ctx context.Context, activeGame *ident.GameID) (PromptPresetsPanel, error) {
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return PromptPresetsPanel{}, err
	}
	var activePresets *settings.ModePresetBundle
	if activeGame != nil {
		g, err := r.store.Game(ctx, *activeGame)
		if err != nil {
			return PromptPresetsPanel{}, err
		}
		b := g.Settings.Presets
		activePresets = &b
	}
	all, err := r.store.Presets(ctx)
	if err != nil {
		return PromptPresetsPanel{}, err
	}
	byType := make(map[preset.Type][]preset.Preset, len(presetSections))
	for _, p := range all {
		byType[p.Type] = append(byType[p.Type], p)
	}
	sections := make([]PromptPresetSection, 0, len(presetSections))
	for _, spec := range presetSections {
		list := byType[spec.kind]
		cards := make([]PromptPresetCard, 0, len(list))
		for _, p := range list {
			badges, buttons := modeDefaultActions(p, cfg)
			usedByGame := activePresets != nil && activePresets.Preset(p.Type) == p.ID
			cards = append(cards, PromptPresetCard{
				ID:                 p.ID,
				Name:               p.Name,
				IsDefault:          p.IsDefault,
				Preview:            truncatedPreview(previewText(p)),
				ModeDefaultBadges:  badges,
				ModeDefaultButtons: buttons,
				UsedByGame:         usedByGame,
			})
		}
		sections = append(sections, PromptPresetSection{
			Type:        spec.kind.WireName(),
			Heading:     spec.heading,
			Description: spec.description,
			AddLabel:    spec.addLabel,
			Cards:       cards,
		})
	}
	return PromptPresetsPanel{Sections: sections}, nil
}

// BuildPromptPresetAddForm builds the Add Preset dialog read model for kind.
func BuildPromptPresetAddForm(kind preset.Type) PromptPresetAddForm {
	title := presetTitle(kind)
	return PromptPresetAddForm{
		PresetType:            kind.WireName(),
		Title:                 title,
		HasWritingStyle:       kind != preset.Quantifier,
		HasResponseLength:     kind == preset.System,
		ResponseLengthOptions: responseLengthOptions(preset.LengthFlexible),
	}
}

// BuildPromptPresetEditForm builds the Edit Preset dialog read model for p.
func BuildPromptPresetEditForm(p preset.Preset) PromptPresetEditForm {
	selected := p.ResponseLength
	if selected == "" {
		selected = preset.LengthFlexible
	}
	return PromptPresetEditForm{
		ID:                        p.ID,
		Name:                      p.Name,
		PresetType:                p.Type.WireName(),
		Role:                      p.Role,
		Instructions:              p.Instructions,
		WritingStyle:              p.WritingStyle,
		OutputFormat:              p.OutputFormat,
		HasResponseLength:         p.Type == preset.System,
		ResponseLengthOptions:     responseLengthOptions(selected),
		NovelChecked:              p.Allows(world.ModeNovel),
		InteractiveFictionChecked: p.Allows(world.ModeInteractiveFiction),
		NovelLabel:                story.NarratorModeLabel(world.ModeNovel),
		InteractiveFictionLabel:   story.NarratorModeLabel(world.ModeInteractiveFiction),
	}
}

// BuildPromptPresetViewForm builds the read-only View Preset dialog read model for p.
func BuildPromptPresetViewForm(p preset.Preset) PromptPresetViewForm {
	selected := p.ResponseLength
	if selected == "" {
		selected = preset.LengthFlexible
	}
	var lengthLabel string
	if p.Type == preset.System {
		lengthLabel = selected.Label()
	}
	return PromptPresetViewForm{
		Name:                p.Name,
		Role:                p.Role,
		Instructions:        p.Instructions,
		WritingStyle:        p.WritingStyle,
		OutputFormat:        p.OutputFormat,
		HasResponseLength:   p.Type == preset.System,
		ResponseLengthLabel: lengthLabel,
	}
}

func presetTitle(kind preset.Type) string {
	for _, spec := range presetSections {
		if spec.kind == kind {
			return spec.title
		}
	}
	return "System Prompt"
}

func responseLengthOptions(selected preset.ResponseLength) []ChoiceOption {
	return choices(preset.AllResponseLengths, selected, preset.ResponseLength.Label, nil)
}

func modeDefaultActions(p preset.Preset, cfg settings.Settings) ([]PromptPresetBadge, []PromptPresetModeButton) {
	var badges []PromptPresetBadge
	var buttons []PromptPresetModeButton
	for _, mode := range story.NarratorModes {
		label := story.NarratorModeLabel(mode)
		bundle, _ := cfg.PresetsOf(mode)
		if bundle.Preset(p.Type) == p.ID {
			badges = append(badges, PromptPresetBadge{
				Label:   label + " default",
				Tooltip: "New " + label + " Games, and Games switched to " + label + ", start with this preset.",
			})
		} else if p.Allows(mode) {
			buttons = append(buttons, PromptPresetModeButton{
				Label:     "Make " + label + " default",
				ModeQuery: "?mode=" + string(mode),
			})
		}
	}
	return badges, buttons
}

func previewText(p preset.Preset) string {
	for _, field := range []string{p.Role, p.Instructions, p.WritingStyle, p.OutputFormat} {
		if field != "" {
			return field
		}
	}
	return ""
}

// truncatedPreview trims trailing punctuation before the ellipsis so the cut does not look complete.
func truncatedPreview(text string) string {
	const maxPreviewChars = 120
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	runes := []rune(text)
	if len(runes) <= maxPreviewChars {
		return text
	}
	head := string(runes[:maxPreviewChars])
	words := head
	if idx := strings.LastIndexByte(head, ' '); idx >= 0 {
		words = head[:idx]
	}
	words = strings.TrimRightFunc(words, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(".,;:!?", r)
	})
	return words + "…"
}
