package views

import (
	"context"
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Every palette colour clears 4.5:1 WCAG AA contrast on #1f1f1f and #191919.
var speakerFallbackPalette = []string{
	"#ff9ecb",
	"#8ee6a8",
	"#7fd9ff",
	"#c9a7ff",
	"#ffd17a",
	"#ff8e8e",
	"#7ae8d5",
	"#b8e986",
}

// SpeakerPart is one rendered part of a speaker-markup Message: either a
// narration block or a run of consecutive lines for one speaker.
type SpeakerPart struct {
	IsNarration bool
	Narration   string
	SpeakerKey  string
	SpeakerName string
	ImageURL    string
	Color       string
	Lines       []story.SpeakerLine
}

type speakerMarkupContext struct {
	gamePreset  *preset.Preset
	worldPreset *preset.Preset
	roster      story.SpeakerRoster
	colors      map[string]string
}

func (c speakerMarkupContext) activeForAny() bool {
	return (c.gamePreset != nil && c.gamePreset.SpeakerMarkup) ||
		(c.worldPreset != nil && c.worldPreset.SpeakerMarkup)
}

func loadOptionalPreset(ctx context.Context, store ports.Store, id ident.PresetID) (*preset.Preset, error) {
	if id == "" {
		return nil, nil
	}
	p, err := store.Preset(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Reader) resolveSpeakerPresets(ctx context.Context, game story.Game, w world.World) (*preset.Preset, *preset.Preset, error) {
	gamePreset, err := loadOptionalPreset(ctx, r.store, game.Settings.Presets.System)
	if err != nil {
		return nil, nil, err
	}
	if w.SystemPreset == game.Settings.Presets.System {
		return gamePreset, gamePreset, nil
	}
	worldPreset, err := loadOptionalPreset(ctx, r.store, w.SystemPreset)
	if err != nil {
		return nil, nil, err
	}
	return gamePreset, worldPreset, nil
}

func newSpeakerMarkupContext(
	gamePreset, worldPreset *preset.Preset,
	chars []world.Character,
	persona *world.Persona,
) speakerMarkupContext {
	ctx := speakerMarkupContext{
		gamePreset:  gamePreset,
		worldPreset: worldPreset,
	}
	if !ctx.activeForAny() {
		return ctx
	}
	ctx.roster = story.NewSpeakerRoster(chars, persona)
	ctx.colors = buildSpeakerColors(ctx.roster.Speakers())
	return ctx
}

// buildSpeakerColors assigns each speaker's card colour when readable on #1f1f1f,
// otherwise falling back to a deterministic palette colour in roster order.
func buildSpeakerColors(speakers []story.Speaker) map[string]string {
	colors := make(map[string]string, len(speakers))
	slot := 0
	for _, sp := range speakers {
		if _, exists := colors[sp.Key]; exists {
			continue
		}
		fallback := speakerFallbackPalette[slot%len(speakerFallbackPalette)]
		slot++
		if norm, err := world.ParseCardColour(sp.Colour); err == nil && norm != "" && world.HasReadableDarkContrast(norm) {
			colors[sp.Key] = norm
		} else {
			colors[sp.Key] = fallback
		}
	}
	return colors
}

func (c speakerMarkupContext) parseMessage(kind story.MessageKind, text string) []SpeakerPart {
	if !story.UseSpeakerMarkup(kind, c.gamePreset, c.worldPreset) {
		return nil
	}
	raw := story.ParseSpeakerLines(text, c.roster)
	if len(raw) == 0 {
		return nil
	}
	out := make([]SpeakerPart, 0, len(raw))
	for _, part := range raw {
		if part.IsNarration {
			out = append(out, SpeakerPart{
				IsNarration: true,
				Narration:   part.Narration,
			})
			continue
		}
		out = append(out, SpeakerPart{
			SpeakerKey:  part.Speaker.Key,
			SpeakerName: part.Speaker.Name,
			ImageURL:    PreviewURLFor(part.Speaker.Image),
			Color:       c.colors[part.Speaker.Key],
			Lines:       part.Lines,
		})
	}
	return out
}
