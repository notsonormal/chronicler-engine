package preset_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestRenderFillsEveryVariableAndLeavesUnknownOnes(t *testing.T) {
	t.Parallel()
	v := preset.NewVars("Leon")
	v.PersonaDescription = "tall"
	v.NarrativePerspective = "second"
	got := v.Render("{{user}} is {{persona_description}}; {{narrative_perspective}}/{{narrative_tense}}/{{option_count}} {{other}}")
	if got != "Leon is tall; second/past/3 {{other}}" {
		t.Fatal(got)
	}
	if !strings.HasPrefix(preset.NewVars("x").Render("{{response_length}}"), "flexible, based on the current scene:\n  - In an active conversation") {
		t.Fatal("default response length")
	}
}

func TestParseTypeAndResponseLength(t *testing.T) {
	t.Parallel()
	for _, want := range preset.AllTypes {
		got, err := preset.ParseType(want.WireName())
		if err != nil || got != want {
			t.Fatalf("ParseType(%q) = (%q, %v), want %q", want.WireName(), got, err, want)
		}
	}
	if _, err := preset.ParseType("bogus"); err == nil {
		t.Fatal("expected error for bogus preset type")
	}
	for _, raw := range []string{"", "flexible", "short", "moderate", "long"} {
		got, err := preset.ParseResponseLength(raw)
		if err != nil || string(got) != raw {
			t.Fatalf("ParseResponseLength(%q) = (%q, %v)", raw, got, err)
		}
	}
	if _, err := preset.ParseResponseLength("huge"); err == nil {
		t.Fatal("expected error for huge response length")
	}
	wantLabels := map[preset.ResponseLength]string{
		preset.LengthFlexible: "Flexible",
		preset.LengthShort:    "Short (under 150 words)",
		preset.LengthModerate: "Moderate (150–300 words)",
		preset.LengthLong:     "Long (above 300 words)",
	}
	for _, length := range preset.AllResponseLengths {
		if got := length.Label(); got != wantLabels[length] {
			t.Fatalf("%q.Label() = %q, want %q", length, got, wantLabels[length])
		}
	}
}

func TestGenerationParameters(t *testing.T) {
	t.Parallel()
	var zero preset.GenerationParameters
	if !zero.IsZero() || zero.RefusedCustomKey() != "" {
		t.Fatalf("zero GenerationParameters = %+v", zero)
	}
	temp := 0.3
	topP := 0.9
	orig := preset.GenerationParameters{
		Temperature: &temp,
		TopP:        &topP,
		Custom: map[string]any{
			"top_k": float64(40),
			"stop":  []any{"END"},
		},
	}
	if orig.IsZero() {
		t.Fatal("populated GenerationParameters reported IsZero")
	}
	cloned := orig.Clone()
	*cloned.Temperature = 1.5
	cloned.Custom["top_k"] = float64(1)
	clonedStop, ok := cloned.Custom["stop"].([]any)
	if !ok {
		t.Fatalf("cloned stop type = %T, want []any", cloned.Custom["stop"])
	}
	clonedStop[0] = "MUT"
	origStop, ok := orig.Custom["stop"].([]any)
	if !ok {
		t.Fatalf("orig stop type = %T, want []any", orig.Custom["stop"])
	}
	if *orig.Temperature != 0.3 || orig.Custom["top_k"] != float64(40) || origStop[0] != "END" {
		t.Fatalf("Clone aliased original: %+v", orig)
	}
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	for _, key := range []string{"model", "messages", "stream", "max_tokens", "temperature", "top_p"} {
		p := preset.Preset{
			ID: "p1", Type: preset.System, AllowedModes: both,
			Parameters: preset.GenerationParameters{Custom: map[string]any{key: "x"}},
		}
		err := p.Validate()
		if err == nil || !strings.Contains(err.Error(), "`"+key+"`") {
			t.Fatalf("Validate custom key %q err = %v", key, err)
		}
	}
}

func TestNameAvailableAndValidate(t *testing.T) {
	t.Parallel()
	siblings := []preset.Preset{
		{ID: "a", Name: "Alpha", Type: preset.System},
		{ID: "b", Name: "Beta", Type: preset.Quantifier},
	}
	if preset.NameAvailable(siblings, preset.System, "  alpha  ", "") {
		t.Fatal("expected collision on trimmed case-insensitive name in same type")
	}
	if !preset.NameAvailable(siblings, preset.System, "  alpha  ", "a") {
		t.Fatal("expected self-rename to be allowed")
	}
	if !preset.NameAvailable(siblings, preset.Quantifier, "Alpha", "") {
		t.Fatal("expected same name in different type to be allowed")
	}

	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	zero := 0
	two := 2
	cases := []struct {
		name    string
		p       preset.Preset
		wantErr string
	}{
		{"valid system", preset.Preset{ID: "s", Type: preset.System, AllowedModes: both, ResponseLength: preset.LengthShort, SpeakerMarkup: true}, ""},
		{"valid options", preset.Preset{ID: "o", Type: preset.Options, AllowedModes: both, OptionCount: &two}, ""},
		{"bad type", preset.Preset{ID: "x", Type: "bogus", AllowedModes: both}, "Invalid preset type"},
		{"empty modes", preset.Preset{ID: "x", Type: preset.System}, "allowed mode"},
		{"bad mode", preset.Preset{ID: "x", Type: preset.System, AllowedModes: []world.NarratorMode{"bad"}}, "unknown narrator mode"},
		{"bad length", preset.Preset{ID: "x", Type: preset.System, AllowedModes: both, ResponseLength: "tiny"}, "Invalid response length"},
		{"non-system length", preset.Preset{ID: "q", Type: preset.Quantifier, AllowedModes: both, ResponseLength: preset.LengthShort}, "not a System preset"},
		{"non-system speaker markup", preset.Preset{ID: "q", Type: preset.Quantifier, AllowedModes: both, SpeakerMarkup: true}, "not a System preset"},
		{"zero options", preset.Preset{ID: "o", Type: preset.Options, AllowedModes: both, OptionCount: &zero}, "cannot offer 0 Options"},
		{"non-options count", preset.Preset{ID: "s", Type: preset.System, AllowedModes: both, OptionCount: &two}, "not an Options preset"},
	}
	for _, tc := range cases {
		err := tc.p.Validate()
		if tc.wantErr == "" && err != nil {
			t.Errorf("%s: unexpected error %v", tc.name, err)
		}
		if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
			t.Errorf("%s: err = %v, want substring %q", tc.name, err, tc.wantErr)
		}
	}
}

func TestAPresetCloneSharesNothing(t *testing.T) {
	t.Parallel()
	count, temperature, stop := 3, 0.5, []any{"x"}
	p := preset.Preset{
		AllowedModes: []world.NarratorMode{world.ModeNovel}, OptionCount: &count, SpeakerMarkup: true,
		Parameters: preset.GenerationParameters{Temperature: &temperature, Custom: map[string]any{"stop": stop}},
	}
	clone := p.Clone()
	if !reflect.DeepEqual(p, clone) {
		t.Fatalf("clone = %+v, want %+v", clone, p)
	}
	p.AllowedModes[0], count, temperature = world.ModeInteractiveFiction, 9, 1.5
	stop[0] = "y"
	if clone.AllowedModes[0] != world.ModeNovel || *clone.OptionCount != 3 || *clone.Parameters.Temperature != 0.5 ||
		!reflect.DeepEqual(clone.Parameters.Custom["stop"], []any{"x"}) {
		t.Fatalf("a change of the original changed the clone: %+v", clone)
	}
}

func TestStoryFrameAndWritingStyleRenderAndEmptyLeavesNoTrace(t *testing.T) {
	t.Parallel()
	vars := preset.NewVars("Julian")
	vars.StoryFrame = "  Keep pressure on {{user}}.  "
	vars.WritingStyle = "Sparse voice for {{user}}."
	got := vars.Render("{{story_frame}}\n\n{{writing_style}}")
	want := preset.StoryFrameLeadIn + "\n<StoryFrame>\nKeep pressure on Julian.\n</StoryFrame>\n\n" +
		"<WorldWritingStyle>\nSparse voice for Julian.\n</WorldWritingStyle>"
	if got != want {
		t.Fatalf("Render = %q, want %q", got, want)
	}

	blank := preset.NewVars("Julian")
	blank.StoryFrame, blank.WritingStyle = "   \n\t ", "  "
	if got := blank.Render("before\n\n{{story_frame}}\n\n{{writing_style}}\n\nafter"); got != "before\n\nafter" {
		t.Fatalf("blank standalone placeholders left %q", got)
	}
	if got := blank.Render("a{{story_frame}}b{{writing_style}}c"); got != "abc" {
		t.Fatalf("blank inline placeholders left %q", got)
	}
	if got := blank.Render("text\n{{story_frame}}\n\n"); got != "text" {
		t.Fatalf("trailing blank placeholder left %q", got)
	}
	if got := blank.Render("text\n{{story_frame}}\n\n\n"); got != "text\n" {
		t.Fatalf("trailing placeholder with two blank lines left %q", got)
	}
	if got := blank.Render("a\r\n{{story_frame}}\r\n\r\nb"); got != "a\nb" {
		t.Fatalf("CRLF standalone placeholder left %q", got)
	}
}

func TestSystemAndPostHistoryPartsMatchAssembledText(t *testing.T) {
	t.Parallel()
	joinParts := func(parts []preset.Part) string {
		var b strings.Builder
		for _, p := range parts {
			b.WriteString(p.Text)
		}
		return b.String()
	}

	varsWithWorld := preset.NewVars("Julian")
	varsWithWorld.StoryFrame = "Low fantasy.\nNo easy escapes."
	varsWithWorld.WritingStyle = "Crisp, spare prose."

	varsEmpty := preset.NewVars("Julian")

	varsMultiline := preset.NewVars("Julian")
	varsMultiline.StoryFrame = "Low fantasy.\n\nNo easy escapes."
	varsMultiline.WritingStyle = "Crisp, spare prose."

	varsNestedWithStyle := preset.NewVars("Julian")
	varsNestedWithStyle.StoryFrame = "Frame top for {{user}}.\n\n{{writing_style}}\n\nFrame bottom."
	varsNestedWithStyle.WritingStyle = "Crisp, spare prose for {{user}}."

	varsNestedEmptyStyle := preset.NewVars("Julian")
	varsNestedEmptyStyle.StoryFrame = "Frame top for {{user}}.\n\n{{writing_style}}\n\nFrame bottom."

	cases := []struct {
		name string
		p    preset.Preset
		vars preset.Vars
	}{
		{
			name: "embedded_story_frame_and_world_writing_style",
			p: preset.Preset{
				Role:         "Role for {{user}}.",
				Instructions: "Rule A.\n\n{{story_frame}}\n\nRule B.",
				WritingStyle: "Style A.\n\n{{writing_style}}",
				OutputFormat: "Prose only.",
			},
			vars: varsWithWorld,
		},
		{
			name: "empty_world_blocks",
			p: preset.Preset{
				Role:         "Role.",
				Instructions: "Rule A.\n\n{{story_frame}}\n\nRule B.",
				WritingStyle: "Style A.\n\n{{writing_style}}",
				OutputFormat: "Prose only.",
			},
			vars: varsEmpty,
		},
		{
			name: "standalone_placeholders_only",
			p: preset.Preset{
				Role:         "{{story_frame}}",
				Instructions: "{{story_frame}}\n",
				WritingStyle: "{{writing_style}}",
				OutputFormat: "Prefix {{writing_style}}",
			},
			vars: varsWithWorld,
		},
		{
			name: "standalone_placeholders_empty",
			p: preset.Preset{
				Role:         "{{story_frame}}",
				Instructions: "line\r\n{{story_frame}}",
				WritingStyle: "{{writing_style}}",
				OutputFormat: "{{persona_description}}",
			},
			vars: varsEmpty,
		},
		{
			name: "multiple_reordered_inline_and_multiline_blank",
			p: preset.Preset{
				Role:         "Intro {{writing_style}} tail",
				Instructions: "Before {{writing_style}} mid {{story_frame}} after {{story_frame}}",
				WritingStyle: "{{story_frame}} then {{writing_style}} end",
				OutputFormat: "Final {{story_frame}}.",
			},
			vars: varsMultiline,
		},
		{
			name: "writing_style_inside_story_frame_populated",
			p: preset.Preset{
				Role:         "Role for {{user}}.",
				Instructions: "Rule A.\n\n{{story_frame}}\n\nRule B.",
				WritingStyle: "Preset style.",
				OutputFormat: "Prose only.",
			},
			vars: varsNestedWithStyle,
		},
		{
			name: "writing_style_inside_story_frame_empty",
			p: preset.Preset{
				Role:         "Role for {{user}}.",
				Instructions: "Rule A.\n\n{{story_frame}}\n\nRule B.",
				WritingStyle: "Preset style.",
				OutputFormat: "Prose only.",
			},
			vars: varsNestedEmptyStyle,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sys := tc.p.SystemParts(tc.vars)
			post := tc.p.PostHistoryParts(tc.vars)
			got := joinParts(sys) + "\n\n" + joinParts(post)
			want := tc.p.AssembledText(&tc.vars)
			if got != want {
				t.Fatalf("joined parts differ from AssembledText:\ngot:\n%q\nwant:\n%q", got, want)
			}
		})
	}

	nestedPreset := preset.Preset{
		Instructions: "{{story_frame}}",
	}
	for _, tc := range []struct {
		name string
		vars preset.Vars
		want string
	}{
		{
			name: "nested_non_empty",
			vars: varsNestedWithStyle,
			want: preset.StoryFrameLeadIn + "\n<StoryFrame>\nFrame top for Julian.\n\n<WorldWritingStyle>\nCrisp, spare prose for Julian.\n</WorldWritingStyle>\n\nFrame bottom.\n</StoryFrame>",
		},
		{
			name: "nested_empty",
			vars: varsNestedEmptyStyle,
			want: preset.StoryFrameLeadIn + "\n<StoryFrame>\nFrame top for Julian.\n\nFrame bottom.\n</StoryFrame>",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if rendered := tc.vars.Render("{{story_frame}}"); rendered != tc.want {
				t.Fatalf("Vars.Render = %q, want %q", rendered, tc.want)
			}
			parts := nestedPreset.SystemParts(tc.vars)
			got := joinParts(parts)
			wantWrapped := (preset.Preset{Instructions: tc.want}).AssembledText(nil)
			if got != wantWrapped {
				t.Fatalf("SystemParts = %q, want %q", got, wantWrapped)
			}
			if gotAssembled := nestedPreset.AssembledText(&tc.vars); gotAssembled != wantWrapped {
				t.Fatalf("AssembledText = %q, want %q", gotAssembled, wantWrapped)
			}
		})
	}

	p := cases[0].p
	sys := p.SystemParts(varsWithWorld)
	if len(sys) != 4 || sys[0].Kind != preset.SectionRole || sys[1].Kind != preset.SectionInstructions ||
		sys[2].Kind != preset.SectionStoryFrame || sys[3].Kind != preset.SectionInstructions {
		t.Fatalf("unexpected system parts: %+v", sys)
	}
	post := p.PostHistoryParts(varsWithWorld)
	if len(post) != 4 || post[0].Kind != preset.SectionWritingStyle || post[1].Kind != preset.SectionWorldWritingStyle ||
		post[2].Kind != preset.SectionWritingStyle || post[3].Kind != preset.SectionOutputFormat {
		t.Fatalf("unexpected post-history parts: %+v", post)
	}
	nestedSys := nestedPreset.SystemParts(varsNestedWithStyle)
	if len(nestedSys) != 5 || nestedSys[0].Kind != preset.SectionInstructions ||
		nestedSys[1].Kind != preset.SectionStoryFrame ||
		nestedSys[2].Kind != preset.SectionWorldWritingStyle ||
		nestedSys[3].Kind != preset.SectionStoryFrame ||
		nestedSys[4].Kind != preset.SectionInstructions {
		t.Fatalf("unexpected nested system parts: %+v", nestedSys)
	}
}

func TestUsesResponseLengthChecksEveryTextOfASystemPreset(t *testing.T) {
	t.Parallel()
	modes := []world.NarratorMode{world.ModeNovel}
	for name, p := range map[string]preset.Preset{
		"role":          {Type: preset.System, Role: "{{response_length}}", AllowedModes: modes},
		"instructions":  {Type: preset.System, Instructions: "{{response_length}}", AllowedModes: modes},
		"writing_style": {Type: preset.System, WritingStyle: "{{response_length}}", AllowedModes: modes},
		"output_format": {Type: preset.System, OutputFormat: "{{response_length}}", AllowedModes: modes},
	} {
		if !p.UsesResponseLength() {
			t.Errorf("%s placeholder not found", name)
		}
	}
	without := preset.Preset{Type: preset.System, Role: "Plain.", AllowedModes: modes}
	if without.UsesResponseLength() {
		t.Error("preset without placeholder uses response length")
	}
	quantifier := preset.Preset{Type: preset.Quantifier, OutputFormat: "{{response_length}}", AllowedModes: modes}
	if quantifier.UsesResponseLength() {
		t.Error("quantifier preset reported response length")
	}
}

func TestNormalizeAllowedModesAndSlotChecks(t *testing.T) {
	t.Parallel()
	if got, err := preset.NormalizeAllowedModes(nil); !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "Choose at least one mode") || got != nil {
		t.Fatalf("empty modes = (%v, %v)", got, err)
	}
	if _, err := preset.NormalizeAllowedModes([]world.NarratorMode{"bogus"}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("bogus mode err = %v", err)
	}
	deduped, err := preset.NormalizeAllowedModes([]world.NarratorMode{world.ModeNovel, world.ModeNovel, world.ModeInteractiveFiction})
	if err != nil || !slices.Equal(deduped, preset.BothModes()) {
		t.Fatalf("deduped = (%v, %v)", deduped, err)
	}

	p := preset.Preset{
		ID: "sys-1", Name: "Novel Sys", Type: preset.System,
		AllowedModes: []world.NarratorMode{world.ModeNovel},
	}
	if err := p.CheckSlot(preset.System, world.ModeNovel); err != nil {
		t.Fatalf("valid CheckSlot = %v", err)
	}
	if err := p.CheckSlot(preset.Quantifier, world.ModeNovel); !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "cannot be used for Quantifier") {
		t.Fatalf("wrong type CheckSlot = %v", err)
	}
	if err := p.CheckSlot(preset.System, world.ModeInteractiveFiction); !errors.Is(err, errtext.ErrPresetModeNotAllowed) {
		t.Fatalf("disallowed mode CheckSlot = %v", err)
	}
	if err := p.CheckSavable(true); !errors.Is(err, errtext.ErrReadOnly) {
		t.Fatalf("shipped CheckSavable = %v", err)
	}
	if err := p.CheckTypeUnchanged(preset.Quantifier); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("CheckTypeUnchanged = %v", err)
	}
	if err := p.CheckUsedInMode(world.ModeInteractiveFiction); !errors.Is(err, errtext.ErrInUse) {
		t.Fatalf("CheckUsedInMode = %v", err)
	}
	if err := preset.CheckNameAvailable([]preset.Preset{p}, preset.System, " novel sys ", ""); !errors.Is(err, errtext.ErrDuplicateName) {
		t.Fatalf("CheckNameAvailable = %v", err)
	}
}
