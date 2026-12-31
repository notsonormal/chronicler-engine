package scenarios_test

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func presetPanel(t *testing.T, a *harness.App) string {
	t.Helper()
	return a.Screen("prompt-presets")
}

func presetCardHTML(t *testing.T, panel string, id ident.PresetID) string {
	t.Helper()
	marker := fmt.Sprintf(`id="preset-card-%s">`, id)
	idx := strings.Index(panel, marker)
	if idx < 0 {
		t.Fatalf("preset card %q not found in panel:\n%s", id, panel)
	}
	start := strings.LastIndex(panel[:idx], `<div class="preset-card`)
	if start < 0 {
		t.Fatalf("preset card opening div not found for %q", id)
	}
	rest := panel[start+len(`<div class="preset-card`):]
	end := len(rest)
	for _, stop := range []string{`<div class="preset-card`, `<button type="button" class="btn-cyan" id="preset-add-open-`} {
		if pos := strings.Index(rest, stop); pos >= 0 && pos < end {
			end = pos
		}
	}
	return `<div class="preset-card` + rest[:end]
}

func presetSectionHTML(t *testing.T, panel, heading string) string {
	t.Helper()
	marker := "<h2>" + heading + "</h2>"
	_, rest, ok := strings.Cut(panel, marker)
	if !ok {
		t.Fatalf("section %q not found in panel:\n%s", heading, panel)
	}
	if before, _, found := strings.Cut(rest, `<div class="preset-section">`); found {
		rest = before
	}
	return marker + rest
}

func findPresetByName(t *testing.T, a *harness.App, kind preset.Type, name string) preset.Preset {
	t.Helper()
	all, err := a.Presets.ListByType(context.Background(), kind)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("preset %s/%q not found in %+v", kind, name, all)
	return preset.Preset{}
}

func createCustomPreset(t *testing.T, a *harness.App, in presets.CreateInput) preset.Preset {
	t.Helper()
	p, err := a.Presets.Create(context.Background(), in)
	if err != nil {
		t.Fatalf("create preset %+v: %v", in, err)
	}
	return p
}

func appWithIFDefaults(t *testing.T) *harness.App {
	t.Helper()
	return harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
		for i := range s.Presets {
			s.Presets[i].AllowedModes = both
		}
		s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = s.DefaultSettings.ModeDefaults[world.ModeNovel]
	}))
}

func postExpectStatus(t *testing.T, a *harness.App, path string, form url.Values, wantStatus int) string {
	t.Helper()
	rec := a.Post(path, form)
	if rec.Code != wantStatus {
		t.Fatalf("POST %s = %d, want %d: %s", path, rec.Code, wantStatus, rec.Body)
	}
	return html.UnescapeString(rec.Body.String())
}

// [docs/specs/prompt_presets.md] SCENARIO: 1
func TestPromptPresetsPanelRendersFullSurface(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := presetPanel(t, a)

	if strings.Contains(body, "prompt-presets-panel") {
		t.Errorf("panel must not repeat prompt-presets-panel root: %s", body)
	}
	for _, forbidden := range []string{"<form", "<textarea"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("panel must hold no %s: %s", forbidden, body)
		}
	}
	for _, want := range []string{
		"<h2>System Prompts</h2>",
		"<h2>Quantifier Prompts</h2>",
		"<h2>Impersonate Prompts</h2>",
		"Add System Prompt Preset",
		"Add Quantifier Prompt Preset",
		"Add Impersonate Prompt Preset",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("panel missing %q: %s", want, body)
		}
	}
	for _, id := range []ident.PresetID{"system_default", "quantifier_default", "impersonate_default", "options_default"} {
		card := presetCardHTML(t, body, id)
		if !strings.Contains(card, `<span class="card-title">Default</span>`) || !strings.Contains(card, `<span class="badge">Built-in</span>`) {
			t.Errorf("card %s missing name or Built-in badge: %s", id, card)
		}
		view := fmt.Sprintf(`hx-get="/fragment/prompt-presets/%s/view" hx-target="#edit-dialog-body"`, id)
		if !strings.Contains(card, view) {
			t.Errorf("card %s missing View control %q: %s", id, view, card)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 2
func TestPromptPresetsEachAddControlOpensDialog(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := presetPanel(t, a)

	for _, forbidden := range []string{"<details", "<summary"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("panel must hold no disclosure %q: %s", forbidden, body)
		}
	}
	for _, kind := range preset.AllTypes {
		wire := kind.WireName()
		want := fmt.Sprintf(`hx-get="/fragment/prompt-presets/new?type=%s" hx-target="#edit-dialog-body"`, wire)
		if !strings.Contains(body, want) {
			t.Errorf("panel missing Add control %q: %s", want, body)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 3
func TestPromptPresetsAddFormIsDialogFragmentForEachType(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, kind := range preset.AllTypes {
		wire := kind.WireName()
		body := getHTML(t, a, "/fragment/prompt-presets/new?type="+wire)
		for _, want := range []string{
			`data-dialog-form`,
			`id="edit-dialog-title"`,
			`hx-post="/prompt-presets"`,
			fmt.Sprintf(`<input type="hidden" name="preset_type" value="%s"`, wire),
			`name="name"`,
			`name="role"`,
			`name="instructions"`,
			`name="output_format"`,
			`name="allowed_modes_present" value="true"`,
			`name="allowed_mode_novel" value="true" checked`,
			`name="allowed_mode_if" value="true" checked`,
			fmt.Sprintf(`data-error-slot="preset-add-%s"`, wire),
			`data-close-dialog`,
			`Cancel`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s add form missing %q: %s", wire, want, body)
			}
		}
		hasStyle := strings.Contains(body, `name="writing_style"`)
		if kind == preset.Quantifier && hasStyle {
			t.Errorf("quantifier add form must omit writing_style: %s", body)
		}
		if kind != preset.Quantifier && !hasStyle {
			t.Errorf("%s add form missing writing_style: %s", wire, body)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 4
func TestPromptPresetsAddFormUnknownTypeAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Get("/fragment/prompt-presets/new?type=bogus")
	want := `<div class="error-message">The form was not opened: Invalid preset type.</div>`
	if rec.Code != 400 || rec.Body.String() != want {
		t.Fatalf("GET unknown type = %d %q, want 400 %q", rec.Code, rec.Body.String(), want)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 5
func TestPromptPresetsEditFormReturnsPopulatedFormForCustomPreset(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{
		Name: "Editable", Type: "system", Role: "R", Instructions: "I", WritingStyle: "W", OutputFormat: "O",
	})
	body := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", p.ID))
	for _, want := range []string{
		`class="preset-form edit-form" data-dialog-form`,
		`id="edit-dialog-title">Edit Editable</h2>`,
		fmt.Sprintf(`hx-post="/prompt-presets/%s"`, p.ID),
		`<input type="hidden" name="preset_type" value="system"`,
		`name="name" value="Editable"`,
		`<textarea id="edit-role-`, `name="role"`,
		`<textarea id="edit-instructions-`, `name="instructions"`,
		`<textarea id="edit-style-`, `name="writing_style"`,
		`<textarea id="edit-output-`, `name="output_format"`,
		`>Save</button>`,
		`data-close-dialog>Cancel</button>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("edit form missing %q: %s", want, body)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 6
func TestPromptPresetsEditFormForBuiltInPresetAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Get("/fragment/prompt-presets/system_default/edit")
	want := `<div class="error-message">The form was not opened: Cannot edit default presets.</div>`
	if rec.Code != 400 || rec.Body.String() != want {
		t.Fatalf("GET built-in edit = %d %q, want 400 %q", rec.Code, rec.Body.String(), want)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 7
func TestPromptPresetsViewFormReturnsReadOnlyForm(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Presets[0].Name = "Viewer"
	}))
	body := getHTML(t, a, "/fragment/prompt-presets/system_default/view")
	for _, want := range []string{
		`class="preset-form view-form" data-dialog-form`,
		`id="edit-dialog-title">View Viewer</h2>`,
		`value="Viewer" readonly`,
		`<label>Role</label>`,
		`<label>Instructions</label>`,
		`<label>Writing Style</label>`,
		`<label>Output Format</label>`,
		`<textarea rows="4" disabled>`,
		`<textarea rows="10" disabled>`,
		`<textarea rows="6" disabled>`,
		`data-close-dialog>Close</button>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("view form missing %q: %s", want, body)
		}
	}
	if got := strings.Count(body, "disabled></textarea>") + strings.Count(body, "disabled>You write.</textarea>"); got != 4 {
		t.Errorf("view form has %d disabled textareas, want 4: %s", got, body)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 8
func TestPromptPresetsCreateSystemPresetShowsCardInPanel(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	postExpectEmpty200(t, a, "/prompt-presets", url.Values{
		"name":         {"My System Prompt"},
		"instructions": {"You are a test narrator."},
		"preset_type":  {"system"},
	})
	p := findPresetByName(t, a, preset.System, "My System Prompt")
	card := presetCardHTML(t, presetPanel(t, a), p.ID)
	for _, want := range []string{
		"My System Prompt",
		"You are a test narrator.",
		"Make Novel default",
		">Edit</button>",
		fmt.Sprintf(`hx-get="/fragment/prompt-presets/%s/edit" hx-target="#edit-dialog-body"`, p.ID),
	} {
		if !strings.Contains(card, want) {
			t.Errorf("created card missing %q: %s", want, card)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 9
func TestPromptPresetsCreateQuantifierPresetShowsCardInPanel(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	postExpectEmpty200(t, a, "/prompt-presets", url.Values{
		"name":         {"My Quantifier Prompt"},
		"instructions": {"Quantify this scene."},
		"preset_type":  {"quantifier"},
	})
	p := findPresetByName(t, a, preset.Quantifier, "My Quantifier Prompt")
	card := presetCardHTML(t, presetPanel(t, a), p.ID)
	if !strings.Contains(card, "My Quantifier Prompt") || !strings.Contains(card, "Quantify this scene.") {
		t.Fatalf("created quantifier card = %s", card)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 10
func TestPromptPresetsCreateInvalidTypeAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := postExpect400(t, a, "/prompt-presets", url.Values{
		"name":         {"Bad Type"},
		"instructions": {"Test."},
		"preset_type":  {"invalid"},
	})
	want := `<div class="error-message">The preset was not saved: Invalid preset type.</div>`
	if body != want {
		t.Fatalf("got %q, want %q", body, want)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 11
func TestPromptPresetsCreateMissingPresetTypeReturns422(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := postExpectStatus(t, a, "/prompt-presets", url.Values{
		"name":         {"Missing Type"},
		"instructions": {"Test."},
	}, 422)
	if !strings.Contains(body, "preset_type") {
		t.Fatalf("422 body must name preset_type: %s", body)
	}
	if strings.Contains(presetPanel(t, a), "Missing Type") {
		t.Fatalf("panel must not list Missing Type after 422")
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 12
func TestPromptPresetsUpdateChangesNameAndPreservesOmittedModesAndParameters(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	temp := 0.42
	seeded := preset.Preset{
		ID:           "custom-preserve",
		Name:         "Before",
		Type:         preset.System,
		Instructions: "Initial.",
		AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
		Parameters:   preset.GenerationParameters{Temperature: &temp},
	}
	if err := a.Store.SavePreset(context.Background(), seeded); err != nil {
		t.Fatal(err)
	}

	postExpectEmpty200(t, a, "/prompt-presets/"+string(seeded.ID), url.Values{
		"name":         {"After"},
		"instructions": {"Updated text."},
		"preset_type":  {"system"},
	})

	card := presetCardHTML(t, presetPanel(t, a), seeded.ID)
	if !strings.Contains(card, "After") || strings.Contains(card, "Before") {
		t.Fatalf("card after update = %s", card)
	}
	got, err := a.Presets.Get(context.Background(), seeded.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.AllowedModes) != 1 || got.AllowedModes[0] != world.ModeInteractiveFiction {
		t.Fatalf("AllowedModes = %v, want [interactive_fiction]", got.AllowedModes)
	}
	if got.Parameters.Temperature == nil || *got.Parameters.Temperature != 0.42 {
		t.Fatalf("Parameters = %+v, want Temperature 0.42", got.Parameters)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 13
func TestPromptPresetsUpdateIgnoresFormPresetType(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{Name: "Before", Type: "system", Instructions: "Init."})
	postExpectEmpty200(t, a, "/prompt-presets/"+string(p.ID), url.Values{
		"name":         {"Updated"},
		"instructions": {"Updated."},
		"preset_type":  {"quantifier"},
	})
	got, err := a.Presets.Get(context.Background(), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != preset.System || got.Name != "Updated" {
		t.Fatalf("stored preset = %+v, want system/Updated", got)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 14
func TestPromptPresetsUpdateBuiltInPresetReturns400WithTypedName(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := postExpect400(t, a, "/prompt-presets/system_default", url.Values{
		"name":         {"Changed"},
		"instructions": {"Changed."},
		"preset_type":  {"system"},
	})
	want := `<div class="error-message">The preset "Changed" was not saved: Cannot edit default presets.</div>`
	if body != want {
		t.Fatalf("got %q, want %q", body, want)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 15
func TestPromptPresetsDeleteCustomPresetRemovesItFromPanel(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{Name: "Disposable", Type: "system"})
	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/delete", p.ID), nil)
	if strings.Contains(presetPanel(t, a), "Disposable") {
		t.Fatalf("deleted preset still listed in panel")
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 16
func TestPromptPresetsDeleteBuiltInPresetReturns400(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Presets[0].Name = "Default Test System"
	}))
	body := postExpect400(t, a, "/prompt-presets/system_default/delete", nil)
	want := `<div class="error-message">The preset "Default Test System" was not deleted: Cannot delete default presets.</div>`
	if body != want {
		t.Fatalf("got %q, want %q", body, want)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 17
func TestPromptPresetsDeleteModeDefaultRefusedWith400(t *testing.T) {
	t.Parallel()
	a := appWithIFDefaults(t)
	ctx := context.Background()

	ifSys := createCustomPreset(t, a, presets.CreateInput{
		Name: "IF Sys Default", Type: "system", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
	})
	if err := a.Settings.SetModeDefault(ctx, world.ModeInteractiveFiction, ifSys.ID); err != nil {
		t.Fatal(err)
	}
	body := postExpect400(t, a, fmt.Sprintf("/prompt-presets/%s/delete", ifSys.ID), nil)
	if !strings.Contains(body, "Preset is a mode default; change the default before deleting") {
		t.Fatalf("IF system default delete = %q", body)
	}
	if _, err := a.Presets.Get(ctx, ifSys.ID); err != nil {
		t.Fatalf("IF system default was deleted: %v", err)
	}

	for _, tc := range []struct {
		name string
		kind string
	}{
		{"Novel Quant Default", "quantifier"},
		{"Novel Imp Default", "impersonate"},
		{"Novel Objective check Default", "objective_check"},
	} {
		p := createCustomPreset(t, a, presets.CreateInput{
			Name: tc.name, Type: tc.kind, AllowedModes: []world.NarratorMode{world.ModeNovel},
		})
		if err := a.Settings.SetModeDefault(ctx, world.ModeNovel, p.ID); err != nil {
			t.Fatal(err)
		}
		delBody := postExpect400(t, a, fmt.Sprintf("/prompt-presets/%s/delete", p.ID), nil)
		if !strings.Contains(delBody, "Preset is a mode default; change the default before deleting") {
			t.Fatalf("%s delete = %q", tc.kind, delBody)
		}
		if _, err := a.Presets.Get(ctx, p.ID); err != nil {
			t.Fatalf("%s mode default was deleted: %v", tc.kind, err)
		}
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 18
func TestPromptPresetsDeleteOptionsModeDefaultRefusedWith400(t *testing.T) {
	t.Parallel()
	a := appWithIFDefaults(t)
	ctx := context.Background()
	opt := createCustomPreset(t, a, presets.CreateInput{
		Name: "IF Opt Default", Type: "options", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
	})
	if err := a.Settings.SetModeDefault(ctx, world.ModeInteractiveFiction, opt.ID); err != nil {
		t.Fatal(err)
	}
	body := postExpect400(t, a, fmt.Sprintf("/prompt-presets/%s/delete", opt.ID), nil)
	if !strings.Contains(body, "Preset is a mode default; change the default before deleting") {
		t.Fatalf("IF options default delete = %q", body)
	}
	if _, err := a.Presets.Get(ctx, opt.ID); err != nil {
		t.Fatalf("IF options default was deleted: %v", err)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 19
func TestPromptPresetsDeletePresetUsedByGamesAnswers400WithExactCount(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	ctx := context.Background()
	p := createCustomPreset(t, a, presets.CreateInput{Name: "Game Ref", Type: "system"})

	cfg, err := a.Settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	w, err := a.Store.World(ctx, "tower")
	if err != nil {
		t.Fatal(err)
	}
	gs := story.SettingsOf(w, cfg.ModeDefaults[world.ModeNovel])
	gs.Presets.System = p.ID

	if _, err := a.Games.Create(ctx, games.CreateRequest{
		WorldKey: "tower", PersonaKey: "amy", Settings: &gs,
	}); err != nil {
		t.Fatal(err)
	}
	body1 := postExpect400(t, a, fmt.Sprintf("/prompt-presets/%s/delete", p.ID), nil)
	want1 := `<div class="error-message">The preset "Game Ref" was not deleted: Cannot delete preset used by 1 game.</div>`
	if body1 != want1 {
		t.Fatalf("1 game delete = %q, want %q", body1, want1)
	}

	if _, err := a.Games.Create(ctx, games.CreateRequest{
		WorldKey: "tower", PersonaKey: "amy", Settings: &gs,
	}); err != nil {
		t.Fatal(err)
	}
	body2 := postExpect400(t, a, fmt.Sprintf("/prompt-presets/%s/delete", p.ID), nil)
	want2 := `<div class="error-message">The preset "Game Ref" was not deleted: Cannot delete preset used by 2 games.</div>`
	if body2 != want2 {
		t.Fatalf("2 games delete = %q, want %q", body2, want2)
	}
	if _, err := a.Presets.Get(ctx, p.ID); err != nil {
		t.Fatalf("preset used by games was deleted: %v", err)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 20
func TestPromptPresetsDuplicateCreatesCopyCard(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{Name: "Original", Type: "system", Instructions: "Source."})
	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/duplicate", p.ID), nil)
	cp := findPresetByName(t, a, preset.System, "Original (Copy)")
	card := presetCardHTML(t, presetPanel(t, a), cp.ID)
	if !strings.Contains(card, "Original (Copy)") {
		t.Fatalf("duplicate card = %s", card)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 21
func TestPromptPresetsSetNovelModeDefaultShowsBadgeAndHidesButton(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{Name: "Novel Candidate", Type: "system"})
	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/mode-default?mode=novel", p.ID), nil)

	card := presetCardHTML(t, presetPanel(t, a), p.ID)
	wantBadge := `title="New Novel Games, and Games switched to Novel, start with this preset.">Novel default</span>`
	if !strings.Contains(card, wantBadge) {
		t.Errorf("card missing Novel default badge with tooltip: %s", card)
	}
	if strings.Contains(card, "Make Novel default") {
		t.Errorf("card must hide Make Novel default button once active: %s", card)
	}

	q := createCustomPreset(t, a, presets.CreateInput{Name: "Quant Candidate", Type: "quantifier"})
	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/mode-default?mode=novel", q.ID), nil)
	cfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	novel := cfg.ModeDefaults[world.ModeNovel]
	if novel.Quantifier != q.ID || novel.System != p.ID {
		t.Fatalf("Novel bundle = quantifier %q, system %q, want %q and %q", novel.Quantifier, novel.System, q.ID, p.ID)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 22
func TestPromptPresetsSetIFOnlyModeDefaultUpdatesIFBundle(t *testing.T) {
	t.Parallel()
	a := appWithIFDefaults(t)
	p := createCustomPreset(t, a, presets.CreateInput{
		Name: "IF Candidate", Type: "system", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
	})
	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/mode-default?mode=interactive_fiction", p.ID), nil)

	card := presetCardHTML(t, presetPanel(t, a), p.ID)
	wantBadge := `title="New Interactive Fiction Games, and Games switched to Interactive Fiction, start with this preset.">Interactive Fiction default</span>`
	if !strings.Contains(card, wantBadge) {
		t.Errorf("card missing IF default badge with tooltip: %s", card)
	}
	cfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ModeDefaults[world.ModeInteractiveFiction].System != p.ID {
		t.Fatalf("IF bundle system = %q, want %q", cfg.ModeDefaults[world.ModeInteractiveFiction].System, p.ID)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 23
func TestPromptPresetsModeDefaultDisallowedModeAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ifOnly := createCustomPreset(t, a, presets.CreateInput{
		Name: "IF Only", Type: "system", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
	})
	both := createCustomPreset(t, a, presets.CreateInput{
		Name: "Both Modes", Type: "system", AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
	})
	beforeCfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	body := postExpect400(t, a, fmt.Sprintf("/prompt-presets/%s/mode-default?mode=novel", ifOnly.ID), nil)
	want := `<div class="error-message">The preset "IF Only" was not made Mode default: Preset not allowed for novel mode.</div>`
	if body != want {
		t.Fatalf("?mode=novel: got %q, want %q", body, want)
	}

	for _, tc := range []struct {
		query string
		want  string
	}{
		{"", `<div class="error-message">The preset "Both Modes" was not made Mode default: Narrator mode is required.</div>`},
		{"?mode=bogus", `<div class="error-message">The preset "Both Modes" was not made Mode default: Unknown narrator mode: bogus.</div>`},
	} {
		got := postExpect400(t, a, fmt.Sprintf("/prompt-presets/%s/mode-default%s", both.ID, tc.query), nil)
		if got != tc.want {
			t.Fatalf("%q: got %q, want %q", tc.query, got, tc.want)
		}
	}

	afterCfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if afterCfg.ModeDefaults[world.ModeNovel] != beforeCfg.ModeDefaults[world.ModeNovel] ||
		afterCfg.ModeDefaults[world.ModeInteractiveFiction] != beforeCfg.ModeDefaults[world.ModeInteractiveFiction] {
		t.Fatalf("ModeDefaults mutated after rejected mode-default requests: %+v -> %+v", beforeCfg.ModeDefaults, afterCfg.ModeDefaults)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 24
func TestPromptPresetsPanelGatesModeDefaultButtonsByAllowedModes(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{
		Name: "IF Only", Type: "system", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
	})
	card := presetCardHTML(t, presetPanel(t, a), p.ID)
	if !strings.Contains(card, "Make Interactive Fiction default") {
		t.Errorf("missing Make Interactive Fiction default: %s", card)
	}
	if strings.Contains(card, "Make Novel default") {
		t.Errorf("unexpected Make Novel default on IF-only preset: %s", card)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 25
func TestPromptPresetsDuplicateEditFormAndSaveKeepsBothModeDefaultButtons(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	src := createCustomPreset(t, a, presets.CreateInput{
		Name:         "Both Modes",
		Type:         "system",
		AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
	})
	postExpectEmpty200(t, a, fmt.Sprintf("/prompt-presets/%s/duplicate", src.ID), nil)
	cp := findPresetByName(t, a, preset.System, "Both Modes (Copy)")

	editForm := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", cp.ID))
	for _, want := range []string{
		`name="allowed_mode_novel" value="true" checked`,
		`name="allowed_mode_if" value="true" checked`,
	} {
		if !strings.Contains(editForm, want) {
			t.Errorf("edit form missing checked checkbox %q: %s", want, editForm)
		}
	}

	postExpectEmpty200(t, a, "/prompt-presets/"+string(cp.ID), url.Values{
		"name":               {cp.Name},
		"allowed_mode_novel": {"true"},
		"allowed_mode_if":    {"true"},
	})
	card := presetCardHTML(t, presetPanel(t, a), cp.ID)
	if !strings.Contains(card, "Make Interactive Fiction default") || !strings.Contains(card, "Make Novel default") {
		t.Fatalf("saved copy missing mode buttons: %s", card)
	}
	stored, err := a.Presets.Get(context.Background(), cp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.Allows(world.ModeNovel) || !stored.Allows(world.ModeInteractiveFiction) {
		t.Fatalf("stored modes = %v, want both", stored.AllowedModes)
	}
}

// [docs/specs/prompt_presets.md] SCENARIO: 26
func TestPromptPresetsEditFormChecksOnlyAllowedModes(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	p := createCustomPreset(t, a, presets.CreateInput{
		Name: "Novel Only", Type: "system", AllowedModes: []world.NarratorMode{world.ModeNovel},
	})
	editForm := getHTML(t, a, fmt.Sprintf("/fragment/prompt-presets/%s/edit", p.ID))
	if !strings.Contains(editForm, `name="allowed_mode_novel" value="true" checked`) {
		t.Errorf("novel checkbox should be checked: %s", editForm)
	}
	if strings.Contains(editForm, `name="allowed_mode_if" value="true" checked`) {
		t.Errorf("if checkbox should be unchecked: %s", editForm)
	}
	if !strings.Contains(editForm, `name="allowed_mode_if" value="true"`) {
		t.Errorf("if checkbox missing: %s", editForm)
	}
}
