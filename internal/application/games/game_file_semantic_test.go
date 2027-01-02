package games

import (
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestSemanticEqualHandlesNilContainersTimesAndUnexportedFields(t *testing.T) {
	t.Parallel()

	type nested struct {
		Items []string
		Attrs map[string]int
	}
	if !semanticEqual(nested{}, nested{Items: []string{}, Attrs: map[string]int{}}) {
		t.Fatal("nil and empty slice/map should be equal")
	}
	if semanticEqual(nested{Items: []string{"a"}}, nested{Items: []string{}}) {
		t.Fatal("non-empty and empty slices should not be equal")
	}

	utc := time.Date(2026, 5, 17, 12, 0, 0, 0, time.UTC)
	plusTwo := utc.In(time.FixedZone("UTC+2", 2*3600))
	if !semanticEqual(utc, plusTwo) {
		t.Fatal("times representing the same instant in different locations should be equal")
	}
	if semanticEqual(utc, utc.Add(time.Second)) {
		t.Fatal("different instants should not be equal")
	}

	type withUnexported struct {
		Exported string
		count    int
		note     string
		when     time.Time
		fn       func()
	}
	a := withUnexported{Exported: "x", count: 1, note: "n", when: utc}
	b := withUnexported{Exported: "x", count: 1, note: "n", when: utc}
	if !semanticEqual(a, b) {
		t.Fatal("identical structs with unexported fields should be equal")
	}
	b.count = 2
	if semanticEqual(a, b) {
		t.Fatal("structs differing in unexported field should not be equal")
	}
	a.fn = func() {}
	b.count = 1
	b.fn = func() {}
	if semanticEqual(a, b) {
		t.Fatal("structs with non-nil unexported funcs should not panic and should not compare equal")
	}
}

func TestPresetComparisonIgnoresIdentityAndDetectsParameterDifferences(t *testing.T) {
	t.Parallel()

	if !semanticEqual(nil, nil) {
		t.Fatal("nil == nil should be true")
	}
	if semanticEqual(nil, 1) || semanticEqual(1, nil) {
		t.Fatal("nil vs non-nil should be false")
	}

	tempA := 0.7
	topPA := 0.9
	optA := 3
	base := preset.Preset{
		ID:           "p1",
		Name:         "  Balanced ",
		Type:         preset.System,
		Role:         "Narrator",
		Instructions: "Keep pace.",
		AllowedModes: []world.NarratorMode{world.ModeNovel},
		IsDefault:    true,
		OptionCount:  &optA,
		Parameters: preset.GenerationParameters{
			Temperature: &tempA,
			TopP:        &topPA,
			Custom: map[string]any{
				"frequency_penalty": float64(0.25),
				"seed":              nil,
				"tags":              []any{"story", float64(2)},
			},
		},
	}

	tempSame := 0.7
	topPSame := 0.9
	optSame := 3
	matching := base.Clone()
	matching.ID = "p2"
	matching.Name = "Balanced"
	matching.IsDefault = false
	matching.OptionCount = &optSame
	matching.Parameters.Temperature = &tempSame
	matching.Parameters.TopP = &topPSame
	if !presetsEqual(base, matching) {
		t.Fatal("semantically identical presets should compare equal")
	}

	tempDiff := 0.8
	optDiff := 4
	diffs := []struct {
		name  string
		alter func(*preset.Preset)
	}{
		{"float64_ptr_value", func(p *preset.Preset) { p.Parameters.Temperature = &tempDiff }},
		{"float64_ptr_nil", func(p *preset.Preset) { p.Parameters.Temperature = nil }},
		{"int_ptr_value", func(p *preset.Preset) { p.OptionCount = &optDiff }},
		{"int_ptr_nil", func(p *preset.Preset) { p.OptionCount = nil }},
		{"map_float64_value", func(p *preset.Preset) { p.Parameters.Custom["frequency_penalty"] = float64(0.5) }},
		{"map_nil_vs_value", func(p *preset.Preset) { p.Parameters.Custom["seed"] = float64(1) }},
		{"map_extra_key", func(p *preset.Preset) { p.Parameters.Custom["extra"] = true }},
		{"speaker_markup", func(p *preset.Preset) { p.SpeakerMarkup = true }},
	}
	for _, tc := range diffs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			other := base.Clone()
			tc.alter(&other)
			if presetsEqual(base, other) {
				t.Fatalf("%s: expected presetsEqual false", tc.name)
			}
			if presetsEqual(other, base) {
				t.Fatalf("%s: expected presetsEqual false (reversed)", tc.name)
			}
		})
	}
}

func TestExportedGameFileUsesSanitizedDisplayNameOrGameFallback(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		game    story.Game
		wantOut string
	}{
		{
			name:    "prefers_display_name",
			game:    story.Game{ID: 7, Name: "internal_name", DisplayName: "  Chosen Title  "},
			wantOut: "chosen_title.zip",
		},
		{
			name:    "falls_back_to_name",
			game:    story.Game{ID: 7, Name: "fallback_name", DisplayName: "   "},
			wantOut: "fallback_name.zip",
		},
		{
			name:    "ascii_bounds",
			game:    story.Game{ID: 7, DisplayName: "a`z{0/9:"},
			wantOut: "az09.zip",
		},
		{
			name:    "dash_vs_underscore_before_space",
			game:    story.Game{ID: 7, DisplayName: "a- b_ c"},
			wantOut: "a-_b_c.zip",
		},
		{
			name:    "collapses_spaces_and_dots",
			game:    story.Game{ID: 7, DisplayName: " .a  b.c "},
			wantOut: "a_b_c.zip",
		},
		{
			name:    "empty_slug_uses_id",
			game:    story.Game{ID: 7, DisplayName: "!!!"},
			wantOut: "game-7.zip",
		},
		{
			name:    "exact_64_chars_preserved",
			game:    story.Game{ID: 7, DisplayName: strings.Repeat("a", 64)},
			wantOut: strings.Repeat("a", 64) + ".zip",
		},
		{
			name:    "over_64_chars_truncated_and_trimmed",
			game:    story.Game{ID: 7, DisplayName: strings.Repeat("a", 63) + "-bb"},
			wantOut: strings.Repeat("a", 63) + ".zip",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := exportGameFilename(tc.game); got != tc.wantOut {
				t.Fatalf("exportGameFilename(%+v) = %q, want %q", tc.game, got, tc.wantOut)
			}
		})
	}
}
