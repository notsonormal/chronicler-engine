package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/prompt_presets.md] SCENARIO: 27
func TestPromptPresetsDuplicateNameInSameCategoryAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	createCustomPreset(t, a, presets.CreateInput{Name: "Alpha", Type: "system"})

	for _, name := range []string{"Alpha", "  alpha  "} {
		body := postExpect400(t, a, "/prompt-presets", url.Values{
			"name":        {name},
			"preset_type": {"system"},
		})
		if !strings.Contains(body, "system preset") || !strings.Contains(body, "already exists") {
			t.Errorf("create %q = %q, want duplicate system preset message", name, body)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 28
func TestPromptPresetsSameNameInDifferentCategoryIsAllowed(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	createCustomPreset(t, a, presets.CreateInput{Name: "Alpha", Type: "system"})

	postExpectEmpty200(t, a, "/prompt-presets", url.Values{
		"name":        {"Alpha"},
		"preset_type": {"quantifier"},
	})
	sec := presetSectionHTML(t, presetPanel(t, a), "Quantifier Prompts")
	if !strings.Contains(sec, "Alpha") {
		t.Fatalf("Quantifier Prompts section missing Alpha: %s", sec)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 29
func TestPromptPresetsEditKeepsOwnName(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{Name: "Alpha", Type: "system", Instructions: "Old."})

	postExpectEmpty200(t, a, "/prompt-presets/"+string(p.ID), url.Values{
		"name":         {"Alpha"},
		"instructions": {"Changed instructions"},
	})
	card := presetCardHTML(t, presetPanel(t, a), p.ID)
	if !strings.Contains(card, "Alpha") || !strings.Contains(card, "Changed instructions") {
		t.Fatalf("updated card = %s", card)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 30
func TestPromptPresetsDuplicateThreeTimesYieldsDistinctCopies(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{Name: "Original", Type: "system"})

	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/duplicate", p.ID), nil)
	if panel := presetPanel(t, a); !strings.Contains(panel, "Original (Copy)") {
		t.Fatalf("first duplicate missing Original (Copy): %s", panel)
	}

	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/duplicate", p.ID), nil)
	panel2 := presetPanel(t, a)
	if !strings.Contains(panel2, "Original (Copy 2)") || !strings.Contains(panel2, "Original (Copy)") {
		t.Fatalf("second duplicate missing Copy/Copy 2: %s", panel2)
	}

	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/duplicate", p.ID), nil)
	panel3 := presetPanel(t, a)
	if !strings.Contains(panel3, "Original (Copy 3)") || !strings.Contains(panel3, "Original (Copy 2)") {
		t.Fatalf("third duplicate missing Copy 2/Copy 3: %s", panel3)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 31
func TestPromptPresetsRenameOntoSiblingNameAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	createCustomPreset(t, a, presets.CreateInput{Name: "Alpha", Type: "system"})
	beta := createCustomPreset(t, a, presets.CreateInput{Name: "Beta", Type: "system"})

	body := postExpect400(t, a, "/prompt-presets/"+string(beta.ID), url.Values{
		"name": {"Alpha"},
	})
	if !strings.Contains(body, "Alpha") || !strings.Contains(body, "system preset") || !strings.Contains(body, "already exists") {
		t.Fatalf("rename collision = %q", body)
	}
	stored, err := a.Presets.Get(context.Background(), beta.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Beta" {
		t.Fatalf("Beta changed to %q", stored.Name)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 32
func TestPromptPresetsPanelRendersOptionsPromptsSection(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	opt := createCustomPreset(t, a, presets.CreateInput{
		Name:         "Custom Options",
		Type:         "options",
		AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
	})

	body := presetPanel(t, a)
	sec := presetSectionHTML(t, body, "Options Prompts")
	if !strings.Contains(sec, `id="preset-add-open-options"`) || !strings.Contains(sec, "Add Options Prompt Preset") ||
		!strings.Contains(sec, `hx-get="/fragment/prompt-presets/new?type=options"`) {
		t.Errorf("Options Prompts section missing Add control: %s", sec)
	}
	addForm := getHTML(t, a, "/fragment/prompt-presets/new?type=options")
	if !strings.Contains(addForm, `<input type="hidden" name="preset_type" value="options"`) {
		t.Errorf("Options add form missing preset_type options: %s", addForm)
	}
	card := presetCardHTML(t, sec, opt.ID)
	for _, want := range []string{"Custom Options", "Make Novel default", "Make Interactive Fiction default"} {
		if !strings.Contains(card, want) {
			t.Errorf("Options card missing %q: %s", want, card)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 33
func TestPromptPresetsMakeOptionsModeDefaultUpdatesModeSlot(t *testing.T) {
	t.Parallel()
	a := appWithIFDefaults(t)
	ctx := context.Background()
	beforeCfg, err := a.Settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	novelOptBefore := beforeCfg.ModeDefaults[world.ModeNovel].Options

	opt := createCustomPreset(t, a, presets.CreateInput{
		Name:         "Custom Options",
		Type:         "options",
		AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
	})
	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/mode-default?mode=interactive_fiction", opt.ID), nil)

	card := presetCardHTML(t, presetPanel(t, a), opt.ID)
	if !strings.Contains(card, "Interactive Fiction default") {
		t.Errorf("Options card missing IF default badge: %s", card)
	}
	if strings.Contains(card, "Make Interactive Fiction default") {
		t.Errorf("Options card must hide Make Interactive Fiction default: %s", card)
	}
	if !strings.Contains(card, "Make Novel default") {
		t.Errorf("Options card must still offer Make Novel default: %s", card)
	}
	afterCfg, err := a.Settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if afterCfg.ModeDefaults[world.ModeInteractiveFiction].Options != opt.ID {
		t.Fatalf("IF options slot = %q, want %q", afterCfg.ModeDefaults[world.ModeInteractiveFiction].Options, opt.ID)
	}
	if afterCfg.ModeDefaults[world.ModeNovel].Options != novelOptBefore {
		t.Fatalf("Novel options slot changed: %q -> %q", novelOptBefore, afterCfg.ModeDefaults[world.ModeNovel].Options)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 34
func TestPromptPresetsSamplersAndConnectionMaxOutputSetModelCalls(t *testing.T) {
	t.Parallel()
	sysTemp, quantTemp := 0.3, 0.5
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.DefaultSettings.Connections = []settings.Connection{
			{ID: "c-narr", Name: "Narr", Provider: settings.ProviderMock, Model: "m-n", MaxContextTokens: 65536, MaxOutputTokens: 10000},
			{ID: "c-quant", Name: "Quant", Provider: settings.ProviderMock, Model: "m-q", MaxContextTokens: 65536, MaxOutputTokens: 9000},
			{ID: "c-opt", Name: "Opt", Provider: settings.ProviderMock, Model: "m-o", MaxContextTokens: 65536, MaxOutputTokens: 8000},
		}
		s.DefaultSettings.Slots = settings.ConnectionSlots{
			Narration:   "c-narr",
			Quantifier:  "c-quant",
			Impersonate: "c-narr",
			Options:     "c-opt",
		}
		s.Presets = append(s.Presets,
			preset.Preset{
				ID: "sys-03", Name: "Sys 0.3", Type: preset.System, Role: "Narrate.", AllowedModes: both,
				Parameters: preset.GenerationParameters{Temperature: &sysTemp},
			},
			preset.Preset{
				ID: "quant-05", Name: "Quant 0.5", Type: preset.Quantifier, Role: "Quantify.", AllowedModes: both,
				Parameters: preset.GenerationParameters{Temperature: &quantTemp},
			},
		)
		b := s.DefaultSettings.ModeDefaults[world.ModeNovel]
		b.System = "sys-03"
		b.Quantifier = "quant-05"
		s.DefaultSettings.ModeDefaults[world.ModeNovel] = b
	}))

	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
	a.Model.Queue("options", mock.Reply{Text: "<Option>Wait</Option>\n<Option>Check</Option>\n<Option>Leave</Option>"})
	a.Run("look")
	a.Run("/options")

	byKind := map[string]ports.ModelRequest{}
	for _, req := range a.Model.Requests() {
		byKind[mock.KindOf(req)] = req
	}
	narr := byKind["narration"]
	if narr.MaxTokens != 10000 || narr.Temperature == nil || *narr.Temperature != 0.3 || narr.GameID != a.Game {
		t.Fatalf("narration req = max:%d temp:%v game:%d", narr.MaxTokens, narr.Temperature, narr.GameID)
	}
	quant := byKind["quantifier"]
	if quant.MaxTokens != 9000 || quant.Temperature == nil || *quant.Temperature != 0.5 || quant.GameID != a.Game {
		t.Fatalf("quantifier req = max:%d temp:%v game:%d", quant.MaxTokens, quant.Temperature, quant.GameID)
	}
	opt := byKind["options"]
	if opt.MaxTokens != 8000 {
		t.Fatalf("options req MaxTokens = %d, want 8000", opt.MaxTokens)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 35
func TestPromptPresetsCreateModeFlagCombinations(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	cases := []struct {
		name string
		form url.Values
		want []world.NarratorMode
	}{
		{
			name: "NovelOnly",
			form: url.Values{"name": {"NovelOnly"}, "preset_type": {"system"}, "allowed_mode_novel": {"true"}},
			want: []world.NarratorMode{world.ModeNovel},
		},
		{
			name: "IFOnly",
			form: url.Values{"name": {"IFOnly"}, "preset_type": {"system"}, "allowed_mode_if": {"true"}},
			want: []world.NarratorMode{world.ModeInteractiveFiction},
		},
		{
			name: "BothFlags",
			form: url.Values{"name": {"BothFlags"}, "preset_type": {"system"}, "allowed_mode_novel": {"true"}, "allowed_mode_if": {"true"}},
			want: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
		},
		{
			name: "NoFlags",
			form: url.Values{"name": {"NoFlags"}, "preset_type": {"system"}},
			want: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
		},
	}
	for _, tc := range cases {
		postExpectEmpty200(t, a, "/prompt-presets", tc.form)
		p := findPresetByName(t, a, preset.System, tc.name)
		if !slices.Equal(p.AllowedModes, tc.want) {
			t.Errorf("%s AllowedModes = %v, want %v", tc.name, p.AllowedModes, tc.want)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 36
func TestPromptPresetsEachSectionShowsPresetsOfOwnType(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, tc := range []struct {
		name    string
		kind    string
		heading string
	}{
		{"Sys Unique", "system", "System Prompts"},
		{"Quant Unique", "quantifier", "Quantifier Prompts"},
		{"Obj Unique", "objective_check", "Objective Check Prompts"},
		{"Imp Unique", "impersonate", "Impersonate Prompts"},
		{"Opt Unique", "options", "Options Prompts"},
	} {
		createCustomPreset(t, a, presets.CreateInput{Name: tc.name, Type: tc.kind})
	}
	panel := presetPanel(t, a)
	sections := []struct {
		name    string
		heading string
	}{
		{"Sys Unique", "System Prompts"},
		{"Quant Unique", "Quantifier Prompts"},
		{"Obj Unique", "Objective Check Prompts"},
		{"Imp Unique", "Impersonate Prompts"},
		{"Opt Unique", "Options Prompts"},
	}
	for _, tc := range sections {
		sec := presetSectionHTML(t, panel, tc.heading)
		if !strings.Contains(sec, tc.name) {
			t.Errorf("section %q missing %q: %s", tc.heading, tc.name, sec)
		}
		for _, other := range sections {
			if other.heading != tc.heading && strings.Contains(sec, other.name) {
				t.Errorf("section %q unexpectedly contains %q: %s", tc.heading, other.name, sec)
			}
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 37
func TestPromptPresetsUnsetMaxOutputTokensUsesDefault32768(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.DefaultSettings.Connections = []settings.Connection{
			{ID: "c1", Name: "c1", Provider: settings.ProviderMock, Model: "m", MaxContextTokens: 65536, MaxOutputTokens: 0},
		}
		s.DefaultSettings.Slots = settings.ConnectionSlots{Narration: "c1", Quantifier: "c1", Impersonate: "c1", Options: "c1"}
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
	a.Model.Queue("options", mock.Reply{Text: "<Option>Wait</Option>\n<Option>Check</Option>\n<Option>Leave</Option>"})
	a.Run("look")
	a.Run("/options")

	for _, kind := range []string{"narration", "quantifier", "options"} {
		found := false
		for _, req := range a.Model.Requests() {
			if mock.KindOf(req) == kind {
				found = true
				if req.MaxTokens != settings.DefaultMaxOutputTokens {
					t.Errorf("%s MaxTokens = %d, want %d", kind, req.MaxTokens, settings.DefaultMaxOutputTokens)
				}
			}
		}
		if !found {
			t.Fatalf("missing %s request", kind)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 38
func TestPromptPresetsUsedByThisGameBadgeTracksActiveGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	firstGame := a.Game
	cp, err := a.Presets.Duplicate(ctx, "system_default")
	if err != nil {
		t.Fatal(err)
	}
	form := a.GameSettingsFormValues(firstGame)
	form.Set("display_name", "First")
	form.Set("system_preset_id", string(cp.ID))
	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/settings", firstGame), form)
	secondGame, err := a.Games.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/switch", firstGame), nil)

	panel1 := presetPanel(t, a)
	copyCard1 := presetCardHTML(t, panel1, cp.ID)
	defCard1 := presetCardHTML(t, panel1, "system_default")
	if !strings.Contains(copyCard1, "Used by this Game") || !strings.Contains(copyCard1, "Make Novel default") {
		t.Errorf("copy card while first active = %s", copyCard1)
	}
	if !strings.Contains(defCard1, "Novel default") || !strings.Contains(defCard1, "Built-in") || strings.Contains(defCard1, "Used by this Game") {
		t.Errorf("default card while first active = %s", defCard1)
	}

	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/switch", secondGame), nil)
	panel2 := presetPanel(t, a)
	copyCard2 := presetCardHTML(t, panel2, cp.ID)
	defCard2 := presetCardHTML(t, panel2, "system_default")
	if !strings.Contains(defCard2, "Used by this Game") || strings.Contains(copyCard2, "Used by this Game") {
		t.Errorf("after switch to second: def=%s\ncopy=%s", defCard2, copyCard2)
	}

	noGame := harness.New(t, harness.NoGame())
	if panelNone := presetPanel(t, noGame); strings.Contains(panelNone, "Used by this Game") {
		t.Fatalf("no active Game must show no Used by this Game badge: %s", panelNone)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 39
func TestPromptPresetsDialogsShowResponseLengthForSystemOnly(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	sys := createCustomPreset(t, a, presets.CreateInput{
		Name: "Sys Mod", Type: "system", OutputFormat: "Length: {{response_length}}", ResponseLength: "moderate",
	})
	quant := createCustomPreset(t, a, presets.CreateInput{
		Name: "Quant Plain", Type: "quantifier",
	})

	for _, kind := range preset.AllTypes {
		body := getHTML(t, a, "/fragment/prompt-presets/new?type="+kind.WireName())
		hasSelect := strings.Contains(body, `name="response_length"`)
		if kind == preset.System {
			if !hasSelect || !strings.Contains(body, `<option value="flexible" selected>`) {
				t.Errorf("system add form missing flexible default select: %s", body)
			}
		} else if hasSelect {
			t.Errorf("%s add form must omit response_length: %s", kind, body)
		}
	}

	sysEdit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", sys.ID))
	if !strings.Contains(sysEdit, `<option value="moderate" selected>`) {
		t.Errorf("system edit form missing selected moderate: %s", sysEdit)
	}
	quantEdit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", quant.ID))
	if strings.Contains(quantEdit, `name="response_length"`) {
		t.Errorf("quantifier edit form must omit response_length: %s", quantEdit)
	}

	sysView := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/view", sys.ID))
	if !strings.Contains(sysView, "Response Length") || !strings.Contains(sysView, `value="Moderate (150–300 words)"`) {
		t.Errorf("system view form missing Response Length value: %s", sysView)
	}
	quantView := getHTML(t, a, "/fragment/prompt-presets/quantifier_default/view")
	if strings.Contains(quantView, "Response Length") {
		t.Errorf("quantifier view form must omit Response Length: %s", quantView)
	}

	flex := createCustomPreset(t, a, presets.CreateInput{
		Name: "Sys Flex", Type: "system", OutputFormat: "Length: {{response_length}}",
	})
	flexEdit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", flex.ID))
	if !strings.Contains(flexEdit, `<option value="flexible" selected>`) {
		t.Errorf("unset system edit form must select flexible: %s", flexEdit)
	}
	flexView := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/view", flex.ID))
	if !strings.Contains(flexView, `value="Flexible"`) {
		t.Errorf("unset system view form must show Flexible: %s", flexView)
	}

	plain := createCustomPreset(t, a, presets.CreateInput{
		Name: "Plain Text Length", Type: "system", OutputFormat: "Write plain prose.", ResponseLength: "long",
	})
	for name, path := range map[string]string{
		"view": fmt.Sprintf("/fragment/prompt-presets/%s/view", plain.ID),
		"edit": fmt.Sprintf("/fragment/prompt-presets/%s/edit", plain.ID),
	} {
		body := getHTML(t, a, path)
		if !strings.Contains(body, "Set by the preset text") || strings.Contains(body, `name="response_length"`) {
			t.Errorf("%s form for preset without placeholder must say the length is set by the preset text: %s", name, body)
		}
		if strings.Contains(body, "Long (above 300 words)") {
			t.Errorf("%s form for preset without placeholder shows its stored length: %s", name, body)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 40
func TestPromptPresetsCreateDuplicateUpdateResponseLengthLifecycle(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	postExpectEmpty200(t, a, "/prompt-presets", url.Values{
		"name":            {"Short Story"},
		"preset_type":     {"system"},
		"output_format":   {"Length: {{response_length}}"},
		"response_length": {"short"},
	})
	src := findPresetByName(t, a, preset.System, "Short Story")
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", src.ID)); !strings.Contains(edit, `<option value="short" selected>`) {
		t.Fatalf("created edit form missing short selected: %s", edit)
	}

	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/duplicate", src.ID), nil)
	cp := findPresetByName(t, a, preset.System, "Short Story (Copy)")
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", cp.ID)); !strings.Contains(edit, `<option value="short" selected>`) {
		t.Fatalf("copy edit form missing short selected: %s", edit)
	}

	postExpectEmpty200(t, a, "/prompt-presets/"+string(cp.ID), url.Values{
		"name":            {"Long Story"},
		"preset_type":     {"system"},
		"output_format":   {"Length: {{response_length}}"},
		"response_length": {"long"},
	})
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", cp.ID)); !strings.Contains(edit, `<option value="long" selected>`) {
		t.Fatalf("updated edit form missing long selected: %s", edit)
	}

	postExpectEmpty200(t, a, "/prompt-presets/"+string(cp.ID), url.Values{
		"name":          {"Long Story Kept"},
		"preset_type":   {"system"},
		"output_format": {"Length: {{response_length}}"},
	})
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", cp.ID)); !strings.Contains(edit, `<option value="long" selected>`) {
		t.Fatalf("edit form after omitting response_length lost long: %s", edit)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 41
func TestPromptPresetsRejectsUnknownOrNonSystemResponseLength(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	sys := createCustomPreset(t, a, presets.CreateInput{Name: "Sys Kept", Type: "system", ResponseLength: "moderate"})
	quant := createCustomPreset(t, a, presets.CreateInput{Name: "Quant Kept", Type: "quantifier"})

	beforeAll := presetPanel(t, a)

	postExpect400(t, a, "/prompt-presets", url.Values{
		"name": {"Bad Sys"}, "preset_type": {"system"}, "response_length": {"bogus"},
	})
	postExpect400(t, a, "/prompt-presets/"+string(sys.ID), url.Values{
		"name": {"Sys Kept"}, "response_length": {"bogus"},
	})
	postExpect400(t, a, "/prompt-presets", url.Values{
		"name": {"Bad Quant"}, "preset_type": {"quantifier"}, "response_length": {"short"},
	})
	postExpect400(t, a, "/prompt-presets/"+string(quant.ID), url.Values{
		"name": {"Quant Kept"}, "response_length": {"short"},
	})

	afterAll := presetPanel(t, a)
	if afterAll != beforeAll {
		t.Fatalf("rejected creates changed prompt-presets screen:\n%s", afterAll)
	}
	if quantEdit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", quant.ID)); strings.Contains(quantEdit, `name="response_length"`) {
		t.Fatalf("quant edit form mutated on 400: %s", quantEdit)
	}
	gotSys, err := a.Presets.Get(ctx, sys.ID)
	if err != nil {
		t.Fatal(err)
	}
	gotQuant, err := a.Presets.Get(ctx, quant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotSys.ResponseLength != preset.LengthModerate || gotQuant.ResponseLength != "" {
		t.Fatalf("presets mutated on 400: sys=%+v quant=%+v", gotSys, gotQuant)
	}
}

func promptTextOfCall(t *testing.T, msg story.LLMMessage) string {
	t.Helper()
	var req struct {
		Messages []ports.Message `json:"messages"`
	}
	if err := json.Unmarshal(msg.RawRequest, &req); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(m.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

// [docs/specs/prompt_presets.md] SCENARIO: 42
func TestPromptPresetsResponseLengthRendersIntoNarratorPromptOnlyWithPlaceholder(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	sys := createCustomPreset(t, a, presets.CreateInput{
		Name:         "Length Test",
		Type:         "system",
		Role:         "Narrate.",
		OutputFormat: "Length rule: {{response_length}}",
	})
	form := a.GameSettingsFormValues(a.Game)
	form.Set("display_name", "Len Game")
	form.Set("system_preset_id", string(sys.ID))
	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/settings", a.Game), form)

	for _, rl := range []preset.ResponseLength{
		"",
		preset.LengthFlexible,
		preset.LengthShort,
		preset.LengthModerate,
		preset.LengthLong,
	} {
		cur, err := a.Presets.Get(ctx, sys.ID)
		if err != nil {
			t.Fatal(err)
		}
		cur.ResponseLength = rl
		if err := a.Store.SavePreset(ctx, cur); err != nil {
			t.Fatal(err)
		}
		before := len(a.Calls())
		a.Model.Queue("narration", mock.Reply{Text: "Scene reply."})
		a.Run("look")
		var narrCall *story.LLMMessage
		for _, c := range a.Calls()[before:] {
			if c.Kind == story.CallNarration {
				cCopy := c
				narrCall = &cCopy
			}
		}
		if narrCall == nil {
			t.Fatalf("missing narration call for response_length %q", rl)
		}
		want := strings.ReplaceAll(preset.ResponseLengthText(rl), "\n", "\n    ")
		if text := promptTextOfCall(t, *narrCall); !strings.Contains(text, want) {
			t.Fatalf("response_length %q: prompt missing %q:\n%s", rl, want, text)
		}
	}

	postExpectEmpty200(t, a, "/prompt-presets/"+string(sys.ID), url.Values{
		"name":            {sys.Name},
		"role":            {"Narrate."},
		"output_format":   {"Write plain prose."},
		"response_length": {"short"},
	})
	shortText := preset.ResponseLengthText(preset.LengthShort)

	beforeLook := len(a.Calls())
	a.Model.Queue("narration", mock.Reply{Text: "Plain reply."})
	a.Run("look")
	sawNarr := false
	for _, c := range a.Calls()[beforeLook:] {
		if c.Kind == story.CallNarration {
			sawNarr = true
			txt := promptTextOfCall(t, c)
			if strings.Contains(txt, "{{response_length}}") || strings.Contains(txt, shortText) {
				t.Fatalf("narrator without placeholder leaked length instruction:\n%s", txt)
			}
		}
	}
	if !sawNarr {
		t.Fatal("expected narration call after removing placeholder")
	}

	beforeImp := len(a.Calls())
	a.Model.Queue("narration", mock.Reply{Text: "I step forward."})
	a.Run("/impersonate step forward")
	sawImp := false
	for _, c := range a.Calls()[beforeImp:] {
		if c.Kind == story.CallImpersonate {
			sawImp = true
			txt := promptTextOfCall(t, c)
			if strings.Contains(txt, "{{response_length}}") || strings.Contains(txt, shortText) {
				t.Fatalf("impersonate leaked length instruction:\n%s", txt)
			}
		}
	}
	if !sawImp {
		t.Fatal("expected impersonate call")
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 43
func TestPromptPresetsWindowClampsOutputOfEveryCall(t *testing.T) {
	t.Parallel()
	const smallWindow = 4096
	const safetyMargin = 256
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.DefaultSettings.Connections = []settings.Connection{
			{ID: "c1", Name: "c1", Provider: settings.ProviderMock, Model: "m", MaxContextTokens: smallWindow, MaxOutputTokens: 0},
		}
		s.DefaultSettings.Slots = settings.ConnectionSlots{Narration: "c1", Quantifier: "c1", Impersonate: "c1", Options: "c1"}
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
	a.Model.Queue("options", mock.Reply{Text: "<Option>Wait</Option>\n<Option>Check</Option>\n<Option>Leave</Option>"})
	a.Run("look")
	a.Run("/options")

	seen := map[string]bool{}
	for _, req := range a.Model.Requests() {
		kind := mock.KindOf(req)
		seen[kind] = true
		if req.MaxTokens >= settings.DefaultMaxOutputTokens || req.MaxTokens <= 0 {
			t.Errorf("%s MaxTokens = %d, want clamped positive value < %d", kind, req.MaxTokens, settings.DefaultMaxOutputTokens)
		}
		promptTokens := 0
		for _, m := range req.Messages {
			promptTokens += prompt.MessageTokens(m.Text)
		}
		if promptTokens+req.MaxTokens+safetyMargin > smallWindow {
			t.Errorf("%s exceeds window: prompt(%d)+max(%d)+margin(%d) > %d",
				kind, promptTokens, req.MaxTokens, safetyMargin, smallWindow)
		}
	}
	for _, kind := range []string{"narration", "quantifier", "options"} {
		if !seen[kind] {
			t.Fatalf("missing %s request", kind)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 44
func TestPromptPresetsBothModesClearedAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	kept := createCustomPreset(t, a, presets.CreateInput{
		Name: "Kept", Type: "system", AllowedModes: []world.NarratorMode{world.ModeNovel},
	})

	createBody := postExpect400(t, a, "/prompt-presets", url.Values{
		"name":                  {"No Modes"},
		"preset_type":           {"system"},
		"allowed_modes_present": {"true"},
	})
	wantCreate := `<div class="error-message">The preset "No Modes" was not saved: Choose at least one mode.</div>`
	if createBody != wantCreate {
		t.Fatalf("create both cleared = %q, want %q", createBody, wantCreate)
	}
	if strings.Contains(presetPanel(t, a), "No Modes") {
		t.Fatalf("panel unexpectedly lists No Modes after 400")
	}

	falseFlagsBody := postExpect400(t, a, "/prompt-presets", url.Values{
		"name":               {"No Modes"},
		"preset_type":        {"system"},
		"allowed_mode_novel": {"false"},
		"allowed_mode_if":    {"false"},
	})
	if falseFlagsBody != wantCreate {
		t.Fatalf("create explicit false flags = %q, want %q", falseFlagsBody, wantCreate)
	}

	editBody := postExpect400(t, a, "/prompt-presets/"+string(kept.ID), url.Values{
		"name":                  {"Kept"},
		"preset_type":           {"system"},
		"allowed_modes_present": {"true"},
	})
	wantEdit := `<div class="error-message">The preset "Kept" was not saved: Choose at least one mode.</div>`
	if editBody != wantEdit {
		t.Fatalf("edit both cleared = %q, want %q", editBody, wantEdit)
	}
	stored, err := a.Presets.Get(context.Background(), kept.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored.AllowedModes, []world.NarratorMode{world.ModeNovel}) {
		t.Fatalf("Kept AllowedModes mutated to %v, want [novel]", stored.AllowedModes)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 45
func TestPromptPresetsDeleteNamedByAWorldIsRefusedAsAWorldUse(t *testing.T) {
	t.Parallel()
	w := seedWorld("world", "World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{harness.NewPersona("p", "Pat", "world")}
	})
	named := createCustomPreset(t, a, presets.CreateInput{
		Name: "Named", Type: "system", AllowedModes: []world.NarratorMode{world.ModeNovel},
	})
	postExpectEmpty200(t, a, "/worlds/world", worldFormValues("world", "World", "system_preset", string(named.ID)))
	a.StartGame("world", "p", nil)
	body := postExpect400(t, a, "/prompt-presets/"+string(named.ID)+"/delete", nil)
	want := `<div class="error-message">The preset "Named" was not deleted: Cannot delete preset used by 1 World.</div>`
	if body != want {
		t.Fatalf("delete preset named by a World = %q, want %q", body, want)
	}
	if _, err := a.Presets.Get(context.Background(), named.ID); err != nil {
		t.Fatalf("refused delete removed preset: %v", err)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 46
func TestPromptPresetsSavingAWorldNamedPresetWithoutTheWorldsModeIsRefused(t *testing.T) {
	t.Parallel()
	w := seedWorld("world", "World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{harness.NewPersona("p", "Pat", "world")}
	})
	named := createCustomPreset(t, a, presets.CreateInput{
		Name: "Named", Type: "system", AllowedModes: []world.NarratorMode{world.ModeNovel}, Instructions: "Original.",
	})
	postExpectEmpty200(t, a, "/worlds/world", worldFormValues("world", "World", "system_preset", string(named.ID)))
	body := postExpect400(t, a, "/prompt-presets/"+string(named.ID), url.Values{
		"name":                  {"Named"},
		"instructions":          {"Changed."},
		"allowed_modes_present": {"true"},
		"allowed_mode_if":       {"true"},
	})
	if !strings.Contains(body, `The preset "Named" was not saved:`) || !strings.Contains(body, "is in use for novel mode") {
		t.Fatalf("saving the World-named preset without Novel = %q, want in-use refusal for novel mode", body)
	}
	stored, err := a.Presets.Get(context.Background(), named.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Instructions != "Original." || !slices.Equal(stored.AllowedModes, []world.NarratorMode{world.ModeNovel}) {
		t.Fatalf("refused save changed preset: %+v", stored)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 47
func TestPromptPresetsSpeakerMarkupLifecycle(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()

	for _, kind := range preset.AllTypes {
		body := getHTML(t, a, "/fragment/prompt-presets/new?type="+kind.WireName())
		hasBox := strings.Contains(body, `name="speaker_markup"`)
		hasMarker := strings.Contains(body, `name="speaker_markup_present"`)
		if kind == preset.System {
			if !hasBox || !hasMarker || strings.Contains(body, `name="speaker_markup" value="true" checked`) {
				t.Errorf("system add form speaker_markup mismatch: %s", body)
			}
		} else if hasBox || hasMarker {
			t.Errorf("%s add form must omit speaker_markup: %s", kind, body)
		}
	}

	postExpectEmpty200(t, a, "/prompt-presets", url.Values{
		"name":           {"Speaker Sys"},
		"preset_type":    {"system"},
		"speaker_markup": {"true"},
	})
	src := findPresetByName(t, a, preset.System, "Speaker Sys")
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", src.ID)); !strings.Contains(edit, `name="speaker_markup" value="true" checked`) {
		t.Fatalf("created edit form missing checked speaker_markup: %s", edit)
	}
	if view := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/view", src.ID)); !strings.Contains(view, "Speaker Markup") || !strings.Contains(view, `value="Enabled"`) {
		t.Fatalf("created view form missing Speaker Markup Enabled: %s", view)
	}
	if defView := getHTML(t, a, "/fragment/prompt-presets/system_default/view"); !strings.Contains(defView, "Speaker Markup") || !strings.Contains(defView, `value="Disabled"`) {
		t.Fatalf("built-in system view form missing Speaker Markup Disabled: %s", defView)
	}

	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/duplicate", src.ID), nil)
	cp := findPresetByName(t, a, preset.System, "Speaker Sys (Copy)")
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", cp.ID)); !strings.Contains(edit, `name="speaker_markup" value="true" checked`) {
		t.Fatalf("copy edit form lost checked speaker_markup: %s", edit)
	}

	postExpectEmpty200(t, a, "/prompt-presets/"+string(cp.ID), url.Values{
		"name":        {"Speaker Sys Kept"},
		"preset_type": {"system"},
	})
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", cp.ID)); !strings.Contains(edit, `name="speaker_markup" value="true" checked`) {
		t.Fatalf("omitting speaker_markup_present dropped checked speaker_markup: %s", edit)
	}

	postExpectEmpty200(t, a, "/prompt-presets/"+string(cp.ID), url.Values{
		"name":                   {"Speaker Sys Off"},
		"preset_type":            {"system"},
		"speaker_markup_present": {"true"},
	})
	if edit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", cp.ID)); strings.Contains(edit, `name="speaker_markup" value="true" checked`) {
		t.Fatalf("unchecked speaker_markup_present did not clear speaker_markup: %s", edit)
	}

	quant := createCustomPreset(t, a, presets.CreateInput{Name: "Quant Plain SM", Type: "quantifier"})
	if quantEdit := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", quant.ID)); strings.Contains(quantEdit, `name="speaker_markup"`) {
		t.Fatalf("quantifier edit form must omit speaker_markup: %s", quantEdit)
	}
	if quantView := getHTML(t, a, "/fragment/prompt-presets/quantifier_default/view"); strings.Contains(quantView, "Speaker Markup") {
		t.Fatalf("quantifier view form must omit Speaker Markup: %s", quantView)
	}

	postExpect400(t, a, "/prompt-presets", url.Values{
		"name": {"Bad Quant SM"}, "preset_type": {"quantifier"}, "speaker_markup": {"true"},
	})
	postExpect400(t, a, "/prompt-presets/"+string(quant.ID), url.Values{
		"name": {"Quant Plain SM"}, "speaker_markup": {"true"},
	})
	gotQuant, err := a.Presets.Get(ctx, quant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotQuant.SpeakerMarkup {
		t.Fatalf("quantifier preset mutated SpeakerMarkup on 400: %+v", gotQuant)
	}
}
