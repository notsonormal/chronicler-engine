package scenarios_test

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func seedLifePresets(s *ports.Shipped) {
	s.Presets = append(s.Presets,
		preset.Preset{ID: "sys_if", Name: "IF System", Type: preset.System, Role: "IF mode.", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		preset.Preset{ID: "quant_if", Name: "IF Quantifier", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		preset.Preset{ID: "imp_if", Name: "IF Impersonate", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		preset.Preset{ID: "opt_if", Name: "IF Options", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},

		preset.Preset{ID: "oc_if", Name: "IF Objective check", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		preset.Preset{ID: "oc_both", Name: "Both Objective check", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "sys_both", Name: "Both System", Type: preset.System, Role: "Both mode.", WritingStyle: "Clear prose.", AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "quant_both", Name: "Both Quantifier", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "imp_both", Name: "Both Impersonate", Type: preset.Impersonate, Role: "Write as {{user}}.", WritingStyle: "Imp prose.", AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		preset.Preset{ID: "opt_both", Name: "Both Options", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},

		preset.Preset{ID: "sys_novel_only", Name: "Novel Only System", Type: preset.System, Role: "Novel only.", AllowedModes: []world.NarratorMode{world.ModeNovel}},
		preset.Preset{ID: "quant_novel_only", Name: "Novel Only Quantifier", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel}},
		preset.Preset{ID: "imp_novel_only", Name: "Novel Only Impersonate", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeNovel}},
		preset.Preset{ID: "opt_novel_only", Name: "Novel Only Options", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel}},
	)
	for i := range s.Presets {
		if s.Presets[i].ID == "system_default" {
			s.Presets[i].Name = "Default Test System"
			s.Presets[i].WritingStyle = "Default prose."
		}
		if s.Presets[i].ID == "impersonate_default" {
			s.Presets[i].WritingStyle = "Default imp prose."
		}
	}
	s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = settings.ModePresetBundle{
		System: "sys_if", Quantifier: "quant_if", ObjectiveCheck: "oc_if", Impersonate: "imp_if", Options: "opt_if",
	}
}

func settingsFormValues(g story.Game) url.Values {
	return settingsFormFrom(g.DisplayName, g.Settings)
}

func settingsFormFrom(displayName string, s story.GameSettings) url.Values {
	v := url.Values{
		"display_name":              {displayName},
		"narrator_mode":             {string(s.NarratorMode)},
		"narrative_perspective":     {string(s.Perspective)},
		"narrative_tense":           {string(s.Tense)},
		"system_preset_id":          {string(s.Presets.System)},
		"quantifier_preset_id":      {string(s.Presets.Quantifier)},
		"objective_check_preset_id": {string(s.Presets.ObjectiveCheck)},
		"impersonate_preset_id":     {string(s.Presets.Impersonate)},
		"options_preset_id":         {string(s.Presets.Options)},
	}
	if s.OptionsAlwaysOn {
		v.Set("options_always_on", "true")
	}
	if s.AllowRoomChange {
		v.Set("allow_room_change", "true")
	}
	if s.Nudges != "" {
		v.Set("nudges", string(s.Nudges))
	}
	if s.Events != "" {
		v.Set("events", string(s.Events))
	}
	if s.AuthorsNote != "" {
		v.Set("authors_note", s.AuthorsNote)
	}
	return v
}

type gameSettingsState struct {
	DisplayName   string
	Settings      story.GameSettings
	SystemMissing bool
}

func (s gameSettingsState) form() url.Values {
	return settingsFormFrom(s.DisplayName, s.Settings)
}

func selectedChoiceValue(t *testing.T, opts []views.ChoiceOption, field string) string {
	t.Helper()
	for _, o := range opts {
		if o.Selected {
			return o.Value
		}
	}
	t.Fatalf("%s has no selected option", field)
	return ""
}

func selectedPresetOption(t *testing.T, opts []views.PresetOption, field string) views.PresetOption {
	t.Helper()
	for _, o := range opts {
		if o.Selected {
			return o
		}
	}
	t.Fatalf("%s has no selected preset", field)
	return views.PresetOption{}
}

func readGameSettings(t *testing.T, a *harness.App, id ident.GameID) gameSettingsState {
	t.Helper()
	form, found, err := a.Reader.GameSettingsForm(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatalf("Game %d not found", id)
	}
	sysOpt := selectedPresetOption(t, form.System, "system_preset_id")
	return gameSettingsState{
		DisplayName:   form.DisplayName,
		SystemMissing: strings.HasPrefix(sysOpt.Label, "(missing) "),
		Settings: story.GameSettings{
			NarratorMode: world.NarratorMode(selectedChoiceValue(t, form.Mode, "narrator_mode")),
			Perspective:  world.Perspective(selectedChoiceValue(t, form.Perspectives, "narrative_perspective")),
			Tense:        world.Tense(selectedChoiceValue(t, form.Tenses, "narrative_tense")),
			Presets: settings.ModePresetBundle{
				System:         ident.PresetID(sysOpt.Value),
				Quantifier:     ident.PresetID(selectedPresetOption(t, form.Quantifier, "quantifier_preset_id").Value),
				ObjectiveCheck: ident.PresetID(selectedPresetOption(t, form.ObjectiveCheck, "objective_check_preset_id").Value),
				Impersonate:    ident.PresetID(selectedPresetOption(t, form.Impersonate, "impersonate_preset_id").Value),
				Options:        ident.PresetID(selectedPresetOption(t, form.Options, "options_preset_id").Value),
			},
			OptionsAlwaysOn: form.OptionsAlwaysOn,
			AllowRoomChange: form.AllowRoomChange,
			Nudges:          story.NudgesMode(selectedChoiceValue(t, form.Nudges, "nudges")),
			Events:          story.EventsMode(selectedChoiceValue(t, form.Events, "events")),
			AuthorsNote:     form.AuthorsNote,
		},
	}
}

type presetSelectOption struct {
	Value, Text, Modes string
	Selected, Hidden   bool
}

func presetSelectOptions(t *testing.T, form, fieldName string) []presetSelectOption {
	t.Helper()
	body := selectBody(t, form, fieldName)
	var out []presetSelectOption
	for _, m := range optionRe.FindAllStringSubmatch(body, -1) {
		o := presetSelectOption{Text: html.UnescapeString(m[2])}
		for _, a := range optionAttrRe.FindAllStringSubmatch(m[1], -1) {
			switch a[1] {
			case "value":
				o.Value = html.UnescapeString(a[2])
			case "data-modes":
				o.Modes = a[2]
			case "selected":
				o.Selected = true
			case "hidden":
				o.Hidden = true
			}
		}
		out = append(out, o)
	}
	return out
}

func openSettingsForm(t *testing.T, a *harness.App, id ident.GameID) string {
	t.Helper()
	rec := a.Get("/fragment/games/" + id.String() + "/settings")
	if rec.Code != 200 {
		t.Fatalf("GET /fragment/games/%d/settings = %d %s", id, rec.Code, rec.Body)
	}
	return rec.Body.String()
}

// [docs/specs/games.md] SCENARIO: 4
func TestCreateWithDisplayNameAndGameSettingsPersistsAllValues(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithSeed(seedLifePresets))
	form := url.Values{
		"world_key":                 {"tower"},
		"persona_key":               {"amy"},
		"display_name":              {"  The Long Road  "},
		"narrator_mode":             {"interactive_fiction"},
		"narrative_perspective":     {"third"},
		"narrative_tense":           {"present"},
		"system_preset_id":          {"sys_both"},
		"quantifier_preset_id":      {"quant_both"},
		"objective_check_preset_id": {"oc_both"},
		"impersonate_preset_id":     {"imp_both"},
		"options_preset_id":         {"opt_both"},
		"options_always_on":         {"true"},
		"authors_note":              {"Nobody in this world can lie."},
	}
	rec := a.Post("/games", form)
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST /games = %d %q", rec.Code, rec.Body)
	}
	id := activeGame(t, a)
	g := readGameSettings(t, a, id)
	want := story.GameSettings{
		NarratorMode:    world.ModeInteractiveFiction,
		Perspective:     world.PerspectiveThird,
		Tense:           world.TensePresent,
		Presets:         settings.ModePresetBundle{System: "sys_both", Quantifier: "quant_both", ObjectiveCheck: "oc_both", Impersonate: "imp_both", Options: "opt_both"},
		OptionsAlwaysOn: true,
		Nudges:          story.NudgesNormal,
		Events:          story.EventsNormal,
		AuthorsNote:     "Nobody in this world can lie.",
	}
	if g.DisplayName != "The Long Road" || g.Settings != want {
		t.Fatalf("created Game = %q %+v, want %+v", g.DisplayName, g.Settings, want)
	}
}

// [docs/specs/games.md] SCENARIO: 6
func TestCreateWithDisallowedPresetIsRefusedNamingPreset(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	before := a.Game
	form := harness.CreateForm(t, a, "tower", "amy")
	form.Set("narrator_mode", "interactive_fiction")
	form.Set("system_preset_id", "sys_novel_only")
	form.Set("quantifier_preset_id", "quant_if")
	form.Set("impersonate_preset_id", "imp_if")
	form.Set("options_preset_id", "opt_if")

	rec := a.Post("/games", form)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Novel Only System") {
		t.Fatalf("POST /games = %d %s", rec.Code, rec.Body)
	}
	if activeGame(t, a) != before || len(a.GameNames()) != 1 {
		t.Fatalf("active=%d, games=%v", activeGame(t, a), a.GameNames())
	}
}

// [docs/specs/games.md] SCENARIO: 12
func TestSwitchToExistingGameAnswersEmpty200AndMakesItActive(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	id1 := a.Game
	id2 := a.StartGame("tower", "amy", nil)
	if activeGame(t, a) != id2 {
		t.Fatalf("setup active = %d, want %d", activeGame(t, a), id2)
	}

	rec := a.Post("/games/"+id1.String()+"/switch", nil)
	if rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("HX-Refresh") != "" {
		t.Fatalf("switch = %d body=%q headers=%v", rec.Code, rec.Body, rec.Header())
	}
	if activeGame(t, a) != id1 {
		t.Fatalf("active = %d, want %d", activeGame(t, a), id1)
	}
}

// [docs/specs/games.md] SCENARIO: 13
func TestSwitchToUnknownGameIDAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Post("/games/99999999/switch", nil)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Game not found") {
		t.Fatalf("switch unknown = %d %s", rec.Code, rec.Body)
	}
}

// [docs/specs/games.md] SCENARIO: 14
func TestJobContinuesForOwnGameWhileAnotherGameIsActive(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gameA := a.Game
	gateA := make(chan struct{})
	gateB := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Gate: gateA, Text: "Narration for Game A."},
		mock.Reply{Gate: gateB, Text: "Narration for Game B."},
	)

	a.Act("action for A")
	<-a.Model.Started()

	if rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy")); rec.Code != 200 {
		t.Fatalf("create Game B = %d %s", rec.Code, rec.Body)
	}
	gameB := activeGame(t, a)
	if gameB == gameA {
		t.Fatal("Game B did not become active")
	}
	a.Game = gameB
	a.Act("action for B")
	<-a.Model.Started()

	close(gateA)
	close(gateB)
	a.WaitFor(func() bool {
		return !a.Engine.Status(context.Background(), gameA).Busy &&
			!a.Engine.Status(context.Background(), gameB).Busy
	})

	if rec := a.Post("/games/"+gameA.String()+"/switch", nil); rec.Code != 200 {
		t.Fatalf("switch back to A = %d %s", rec.Code, rec.Body)
	}
	entriesA := storyEntriesOf(t, a, gameA)
	entriesB := storyEntriesOf(t, a, gameB)
	if len(entriesA) != 3 || entriesA[2].Text != "Narration for Game A." {
		t.Fatalf("Game A entries = %+v", entriesA)
	}
	if len(entriesB) != 3 || entriesB[2].Text != "Narration for Game B." {
		t.Fatalf("Game B entries = %+v", entriesB)
	}
}

// [docs/specs/games.md] SCENARIO: 15
func TestSwitchRejectedByStorageAnswers500AndKeepsActiveGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	id1 := a.Game
	id2 := a.StartGame("tower", "amy", nil)
	a.Faults.Fail("SetActiveGame", errors.New("switch write rejected"))

	rec := a.Post("/games/"+id1.String()+"/switch", nil)
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "switch write rejected") {
		t.Fatalf("switch = %d %s", rec.Code, rec.Body)
	}
	if activeGame(t, a) != id2 {
		t.Fatalf("active = %d, want %d", activeGame(t, a), id2)
	}
}

// [docs/specs/games.md] SCENARIO: 16
func TestDeleteNonActiveGameSucceeds(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	nonActive := a.Game
	a.StartGame("tower", "amy", nil)

	rec := a.Post("/games/"+nonActive.String()+"/delete", nil)
	if rec.Code != 200 {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Get("/fragment/games/" + nonActive.String() + "/settings"); rec.Code != 404 {
		t.Fatalf("deleted game settings = %d %s, want 404", rec.Code, rec.Body)
	}
	if panel := a.Screen("games"); strings.Contains(panel, `id="game-row-`+nonActive.String()+`"`) {
		t.Fatalf("deleted game still listed in games panel: %s", panel)
	}
}

// [docs/specs/games.md] SCENARIO: 17
func TestDeleteActiveGameAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Post("/games/"+a.Game.String()+"/delete", nil, "X-Chronicler-Game", a.Game.String())
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Cannot delete the active game") {
		t.Fatalf("delete active = %d %s", rec.Code, rec.Body)
	}
}

// [docs/specs/games.md] SCENARIO: 18
func TestDeleteUnknownGameIDIsIdempotent(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	saved := a.Game
	active := a.StartGame("tower", "amy", nil)

	rec := a.Post("/games/99999999/delete", nil)
	if rec.Code != 200 {
		t.Fatalf("delete unknown = %d %s", rec.Code, rec.Body)
	}
	if activeGame(t, a) != active {
		t.Fatalf("active changed to %d", activeGame(t, a))
	}
	if panel := a.Screen("games"); !strings.Contains(panel, `id="game-row-`+saved.String()+`"`) {
		t.Errorf("saved game missing from panel: %s", panel)
	}
}

// [docs/specs/games.md] SCENARIO: 19
func TestDeleteAnswersEmpty200AndShowsEmptyStateAfterLastSavedGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	id2 := a.Game
	id3 := a.StartGame("tower", "amy", nil)
	a.StartGame("tower", "amy", nil)

	rec := a.Post("/games/"+id2.String()+"/delete", nil)
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("first delete = %d %q", rec.Code, rec.Body)
	}
	panel := a.Screen("games")
	if !strings.Contains(panel, `id="game-row-`+id3.String()+`"`) || strings.Contains(panel, "No other saved games.") {
		t.Fatalf("panel after first delete = %s", panel)
	}

	rec = a.Post("/games/"+id3.String()+"/delete", nil)
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("second delete = %d %q", rec.Code, rec.Body)
	}
	panel = a.Screen("games")
	if !strings.Contains(panel, "No other saved games.") {
		t.Fatalf("panel after second delete missing empty state: %s", panel)
	}
}

// [docs/specs/games.md] SCENARIO: 20
func TestDeleteSavedGameWhileJobHoldsItLeavesActiveGameIdle(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)
	first := r.game
	h := r.model.holdLate(jobspec.RoleNarrator)
	t.Cleanup(h.closeRelease)
	r.model.narrReplies = []struct {
		text string
		err  error
	}{{text: "Late reply for deleted game."}}

	r.act("look")
	<-h.started

	if _, err := r.games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	if rec := r.post("/games/"+first.String()+"/delete", nil); rec.Code != 200 {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	if panel := r.screen("games"); strings.Contains(panel, `id="game-row-`+first.String()+`"`) {
		t.Errorf("deleted game still listed: %s", panel)
	}
	if st := r.screen("status-display"); !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, ">Ready<") {
		t.Errorf("status before late answer = %s", st)
	}

	h.closeRelease()
	r.obs.waitOne(jobspec.ActLateAnswer)
	if st := r.screen("status-display"); !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, ">Ready<") {
		t.Errorf("status after late answer = %s", st)
	}
}

// [docs/specs/games.md] SCENARIO: 21
func TestSaveGameSettingsUpdatesDisplayNameAndAllSettings(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	seedSampleStaticImages(t, a)
	origGF := exportGameFile(t, a, a.Game)

	form := url.Values{
		"display_name":              {"  Night Watch  "},
		"narrator_mode":             {"interactive_fiction"},
		"narrative_perspective":     {"second"},
		"narrative_tense":           {"present"},
		"system_preset_id":          {"sys_both"},
		"quantifier_preset_id":      {"quant_both"},
		"objective_check_preset_id": {"oc_both"},
		"impersonate_preset_id":     {"imp_both"},
		"options_preset_id":         {"opt_both"},
		"options_always_on":         {"true"},
		"authors_note":              {"Harry Potter with guns."},
	}
	rec := a.Post("/games/"+a.Game.String()+"/settings", form)
	if rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("HX-Refresh") != "" {
		t.Fatalf("POST settings = %d body=%q headers=%v", rec.Code, rec.Body, rec.Header())
	}

	updated := readGameSettings(t, a, a.Game)
	updatedGF := exportGameFile(t, a, a.Game)
	want := story.GameSettings{
		NarratorMode:    world.ModeInteractiveFiction,
		Perspective:     world.PerspectiveSecond,
		Tense:           world.TensePresent,
		Presets:         settings.ModePresetBundle{System: "sys_both", Quantifier: "quant_both", ObjectiveCheck: "oc_both", Impersonate: "imp_both", Options: "opt_both"},
		OptionsAlwaysOn: true,
		Nudges:          story.NudgesNormal,
		Events:          story.EventsNormal,
		AuthorsNote:     "Harry Potter with guns.",
	}
	if updated.DisplayName != "Night Watch" || updatedGF.Game.Name != origGF.Game.Name || updated.Settings != want {
		t.Fatalf("updated = %+v, want display=Night Watch name=%q settings=%+v", updated, origGF.Game.Name, want)
	}
	if header := a.Screen("header"); !strings.Contains(header, `<span class="game-name">Night Watch</span>`) {
		t.Errorf("header = %s", header)
	}
}

// [docs/specs/games.md] SCENARIO: 22
func TestSaveGameSettingsWithBlankDisplayNameIsRefusedAndWritesNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	before := readGameSettings(t, a, a.Game)

	form := before.form()
	form.Set("display_name", "   ")
	form.Set("narrator_mode", "interactive_fiction")
	rec := a.Post("/games/"+a.Game.String()+"/settings", form)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The Display name cannot be empty") {
		t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
	}

	after := readGameSettings(t, a, a.Game)
	if after != before {
		t.Fatalf("game mutated: %+v vs %+v", after, before)
	}
}

// [docs/specs/games.md] SCENARIO: 23
func TestSaveGameSettingsWithDisallowedPresetIsRefusedNamingPreset(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	before := readGameSettings(t, a, a.Game)

	form := url.Values{
		"display_name":          {before.DisplayName},
		"narrator_mode":         {"interactive_fiction"},
		"narrative_perspective": {"second"},
		"narrative_tense":       {"past"},
		"system_preset_id":      {"sys_novel_only"},
		"quantifier_preset_id":  {"quant_if"},
		"impersonate_preset_id": {"imp_if"},
		"options_preset_id":     {"opt_if"},
	}
	rec := a.Post("/games/"+a.Game.String()+"/settings", form)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The Game settings were not saved: Preset not allowed for interactive_fiction mode: Novel Only System") {
		t.Fatalf("disallowed new preset = %d %s", rec.Code, rec.Body)
	}
	// The preset loses the Mode between the check and the write.
	a.Faults.Fail("UpdateGameSettings", errtext.ErrPresetModeNotAllowed)
	rec = a.Post("/games/"+a.Game.String()+"/settings", before.form())
	a.Faults.Heal("UpdateGameSettings")
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The Game settings were not saved: "+errtext.ErrPresetModeNotAllowed.Error()) {
		t.Fatalf("preset refused by the write = %d %s", rec.Code, rec.Body)
	}

	form.Set("system_preset_id", string(before.Settings.Presets.System))
	rec = a.Post("/games/"+a.Game.String()+"/settings", form)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Default Test System") {
		t.Fatalf("disallowed own preset = %d %s", rec.Code, rec.Body)
	}

	after := readGameSettings(t, a, a.Game)
	if after != before {
		t.Fatalf("game mutated: %+v vs %+v", after, before)
	}
}

// [docs/specs/games.md] SCENARIO: 24
func TestSaveGameSettingsKeepsDeletedPresetOnlyWhileModeStays(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	g0 := readGameSettings(t, a, a.Game)
	g0.Settings.Presets.System = "deleted_sys_preset"
	if err := memstore.SetLegacyGamePresets(a.Store, a.Game, g0.Settings.NarratorMode, g0.Settings.Presets); err != nil {
		t.Fatal(err)
	}
	g := readGameSettings(t, a, a.Game)

	sameMode := g.form()
	sameMode.Set("narrative_tense", "present")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", sameMode); rec.Code != 200 {
		t.Fatalf("same mode save = %d %s", rec.Code, rec.Body)
	}
	updated := readGameSettings(t, a, a.Game)
	if updated.Settings.Presets.System != "deleted_sys_preset" || updated.Settings.Tense != world.TensePresent {
		t.Fatalf("updated = %+v", updated.Settings)
	}

	switchedMode := updated.form()
	switchedMode.Set("narrator_mode", "interactive_fiction")
	rec := a.Post("/games/"+a.Game.String()+"/settings", switchedMode)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Preset not found") {
		t.Fatalf("mode switch with deleted preset = %d %s", rec.Code, rec.Body)
	}
	after := readGameSettings(t, a, a.Game)
	if after.Settings.NarratorMode != world.ModeNovel {
		t.Fatalf("NarratorMode changed to %s", after.Settings.NarratorMode)
	}
}

// [docs/specs/games.md] SCENARIO: 25
func TestSaveGameSettingsRejectsInvalidValuesWith400AndReason(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	before := readGameSettings(t, a, a.Game)
	with := func(edit func(url.Values)) url.Values {
		f := before.form()
		edit(f)
		return f
	}

	for _, tc := range []struct {
		name string
		path string
		form url.Values
		want string
	}{
		{"unknown mode", "/games/" + a.Game.String() + "/settings", with(func(f url.Values) { f.Set("narrator_mode", "no_such_mode") }), "no_such_mode"},
		{"missing tense", "/games/" + a.Game.String() + "/settings", with(func(f url.Values) { f.Del("narrative_tense") }), "The Game settings are incomplete"},
		{"invalid options flag", "/games/" + a.Game.String() + "/settings", with(func(f url.Values) { f.Set("options_always_on", "maybe") }), "Invalid value for Generate options after each narration"},
		{"missing preset", "/games/" + a.Game.String() + "/settings", with(func(f url.Values) { f.Set("system_preset_id", "missing_preset_id") }), "Preset not found"},
		{"unknown game", "/games/999999/settings", before.form(), "Game not found"},
	} {
		rec := a.Post(tc.path, tc.form)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
	}

	after := readGameSettings(t, a, a.Game)
	if after != before {
		t.Fatalf("game mutated: %+v vs %+v", after, before)
	}
}

// [docs/specs/games.md] SCENARIO: 26
func TestSaveGameSettingsStorageFailureAnswers500AndKeepsSettings(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	before := readGameSettings(t, a, a.Game)
	a.Faults.Fail("UpdateGameSettings", errors.New("settings storage rejected"))

	form := before.form()
	form.Set("display_name", "Should Not Save")
	form.Set("narrative_tense", "present")
	rec := a.Post("/games/"+a.Game.String()+"/settings", form)
	if lines := errorLines(t, rec.Body.String()); rec.Code != 500 || !slices.Equal(lines, []string{"The Game settings were not saved.", "settings storage rejected"}) {
		t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
	}

	after := readGameSettings(t, a, a.Game)
	if after != before {
		t.Fatalf("game mutated on 500: %+v vs %+v", after, before)
	}
}

// [docs/specs/games.md] SCENARIO: 27
func TestSaveGameSettingsStoresFormValuesAndAuthorsNoteVerbatim(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	ctx := context.Background()
	initial := story.GameSettings{
		NarratorMode: world.ModeNovel,
		Perspective:  world.PerspectiveThird,
		Tense:        world.TensePast,
		Presets:      settings.ModePresetBundle{System: "sys_both", Quantifier: "quant_both", ObjectiveCheck: "oc_both", Impersonate: "imp_both", Options: "opt_both"},
		AuthorsNote:  "An old note.",
	}
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		return tx.UpdateGameSettings("The Tower", initial)
	}); err != nil {
		t.Fatal(err)
	}

	form := url.Values{
		"display_name":              {"The Tower"},
		"narrator_mode":             {"interactive_fiction"},
		"narrative_perspective":     {"third"},
		"narrative_tense":           {"past"},
		"system_preset_id":          {"sys_both"},
		"quantifier_preset_id":      {"quant_both"},
		"objective_check_preset_id": {"oc_both"},
		"impersonate_preset_id":     {"imp_both"},
		"options_preset_id":         {"opt_both"},
		"authors_note":              {"  {{user}} cannot lie.\n  "},
	}
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("first save = %d %s", rec.Code, rec.Body)
	}
	got := readGameSettings(t, a, a.Game)
	if got.Settings.NarratorMode != world.ModeInteractiveFiction ||
		got.Settings.Perspective != world.PerspectiveThird ||
		got.Settings.Presets != initial.Presets ||
		got.Settings.AuthorsNote != "  {{user}} cannot lie.\n  " {
		t.Fatalf("saved settings = %+v", got.Settings)
	}

	form.Del("authors_note")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("second save = %d %s", rec.Code, rec.Body)
	}
	cleared := readGameSettings(t, a, a.Game)
	if cleared.Settings.AuthorsNote != "" {
		t.Fatalf("AuthorsNote = %q, want empty", cleared.Settings.AuthorsNote)
	}
}

// [docs/specs/games.md] SCENARIO: 28
func TestAuthorsNoteAppearsAfterTheSceneAndBeforeWritingStyle(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	g := readGameSettings(t, a, a.Game)
	form := g.form()
	form.Set("narrative_tense", "present")
	form.Set("authors_note", "Nobody in this world can lie, not even {{user}}. Narrate in the {{narrative_tense}} tense.")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("setup settings = %d %s", rec.Code, rec.Body)
	}

	a.Model.Queue("narration", mock.Reply{Text: "Amy speaks plainly."}, mock.Reply{Text: "The wind rises."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("/impersonate")

	wantBlock := "<AuthorsNote>\nNobody in this world can lie, not even Amy. Narrate in the present tense.\n</AuthorsNote>"
	impReqs := a.RequestTexts("narration")
	if len(impReqs) != 1 {
		t.Fatalf("narration reqs = %d", len(impReqs))
	}
	assertBlockOrder(t, "impersonate", impReqs[0], "<GameState>", wantBlock, "<WritingStyle>")
	if strings.Contains(impReqs[0], "<CharactersPresent>") {
		t.Errorf("impersonate prompt holds <CharactersPresent>: %s", impReqs[0])
	}

	form.Set("options_always_on", "true")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("enable options = %d %s", rec.Code, rec.Body)
	}
	a.Run("look")

	narrReqs := a.RequestTexts("narration")
	if len(narrReqs) != 2 {
		t.Fatalf("narration reqs = %d", len(narrReqs))
	}
	assertBlockOrder(t, "narration", narrReqs[1], "<CharactersPresent>", wantBlock, "<WritingStyle>")

	optReqs := a.RequestTexts("options")
	if len(optReqs) != 1 {
		t.Fatalf("options reqs = %d", len(optReqs))
	}
	assertBlockOrder(t, "options", optReqs[0], "<GameState>", wantBlock, "Based on the scene above, respond with options")
	if strings.Contains(optReqs[0], "<CharactersPresent>") {
		t.Errorf("options prompt holds <CharactersPresent>: %s", optReqs[0])
	}

	quantReqs := a.RequestTexts("quantifier")
	if len(quantReqs) == 0 {
		t.Fatal("missing quantifier request")
	}
	for _, q := range quantReqs {
		if strings.Contains(q, "<AuthorsNote>") {
			t.Errorf("quantifier prompt unexpectedly holds <AuthorsNote>: %s", q)
		}
	}
}

func assertBlockOrder(t *testing.T, label, text, first, middle, last string) {
	t.Helper()
	i1 := strings.Index(text, first)
	i2 := strings.Index(text, middle)
	i3 := strings.Index(text, last)
	if i1 < 0 || i2 <= i1 || i3 <= i2 {
		t.Fatalf("%s block order invalid (%d, %d, %d) in:\n%s", label, i1, i2, i3, text)
	}
}

// [docs/specs/games.md] SCENARIO: 29
func TestBlankAuthorsNoteOmitsBlockFromNarratorAndOptions(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	g := readGameSettings(t, a, a.Game)
	form := g.form()
	form.Set("options_always_on", "true")
	form.Set("authors_note", "   \n\t  \n ")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("setup settings = %d %s", rec.Code, rec.Body)
	}

	a.Model.Queue("narration", mock.Reply{Text: "Quiet roof."})
	a.Model.Queue("options", mock.Reply{Text: setA})
	a.Run("look")

	for _, req := range a.RequestTexts("narration") {
		if strings.Contains(req, "<AuthorsNote>") {
			t.Errorf("narrator prompt holds blank <AuthorsNote>: %s", req)
		}
	}
	for _, req := range a.RequestTexts("options") {
		if strings.Contains(req, "<AuthorsNote>") {
			t.Errorf("options prompt holds blank <AuthorsNote>: %s", req)
		}
	}
}

// [docs/specs/games.md] SCENARIO: 35
func TestGameSettingsFormShowsDisplayNameFixedWorldPersonaAndSettings(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		seedLifePresets(s)
		s.Worlds[0].NarratorMode = world.ModeNovel
		s.Worlds[0].Perspective = world.PerspectiveSecond
		s.Worlds[0].Tense = world.TensePast
		s.Worlds[0].OptionsAlwaysOn = false
	}))
	ctx := context.Background()
	custom := story.GameSettings{
		NarratorMode:    world.ModeInteractiveFiction,
		Perspective:     world.PerspectiveThird,
		Tense:           world.TensePresent,
		Presets:         settings.ModePresetBundle{System: "sys_both", Quantifier: "quant_both", ObjectiveCheck: "oc_both", Impersonate: "imp_both", Options: "opt_both"},
		OptionsAlwaysOn: true,
		AuthorsNote:     "Keep everyone honest.",
	}
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		return tx.UpdateGameSettings("The Long Road", custom)
	}); err != nil {
		t.Fatal(err)
	}

	form := openSettingsForm(t, a, a.Game)
	contains(t, form,
		`<div class="game-settings-form" data-dialog-form>`,
		`<h2 id="edit-dialog-title">Game settings</h2>`,
		`hx-post="/games/`+a.Game.String()+`/settings"`,
		`<span class="game-settings-fixed">The Tower</span>`,
		`<span class="game-settings-fixed">Amy</span>`,
		`aria-describedby="game-settings-mode-description game-settings-mode-hint"`,
		`id="game-settings-mode-description">You type short Actions. The narrator turns them into what your Persona does and says.</p>`,
		`id="game-settings-mode-hint">Changing the Mode also sets the Perspective and the prompt presets to that Mode's defaults.</p>`,
		`<textarea id="game-settings-authors-note" name="authors_note" rows="4" aria-describedby="game-settings-authors-note-hint">Keep everyone honest.</textarea>`,
		`<details class="game-settings-advanced">`,
		`data-error-slot="game-settings"`,
		`>Save</button>`,
		`data-close-dialog>Cancel</button>`,
	)
	nameInput := regexp.MustCompile(`<input [^>]*name="display_name"[^>]*>`).FindString(form)
	if !strings.Contains(nameInput, `value="The Long Road"`) || !strings.Contains(nameInput, "required") {
		t.Errorf("display_name input = %q", nameInput)
	}
	for _, forbidden := range []string{`name="world_key"`, `name="persona_key"`} {
		if strings.Contains(form, forbidden) {
			t.Errorf("form unexpectedly holds %s", forbidden)
		}
	}
	if !regexp.MustCompile(`<input [^>]*name="options_always_on"[^>]*checked`).MatchString(form) {
		t.Error("options_always_on checkbox not checked")
	}
	if strings.Contains(form, `<details class="game-settings-advanced" open`) {
		t.Error("advanced details element is unexpectedly open")
	}
	for field, want := range map[string]string{
		"narrator_mode":             "interactive_fiction",
		"narrative_perspective":     "third",
		"narrative_tense":           "present",
		"system_preset_id":          "sys_both",
		"quantifier_preset_id":      "quant_both",
		"objective_check_preset_id": "oc_both",
		"impersonate_preset_id":     "imp_both",
		"options_preset_id":         "opt_both",
	} {
		if got := selected(t, form, field).Value; got != want {
			t.Errorf("%s selected = %q, want %q", field, got, want)
		}
	}
}

// [docs/specs/games.md] SCENARIO: 38
func TestGameSettingsFormPresetSelectsTagModesHideDisallowedAndShowMissing(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Presets = []preset.Preset{
			{ID: "sys_n", Name: "Sys Novel", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}},
			{ID: "sys_i", Name: "Sys IF", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			{ID: "sys_b", Name: "Sys Both", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},

			{ID: "q_n", Name: "Quant Novel", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel}},
			{ID: "q_i", Name: "Quant IF", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			{ID: "q_b", Name: "Quant Both", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},

			{ID: "oc_n", Name: "OC Novel", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeNovel}},
			{ID: "oc_i", Name: "OC IF", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			{ID: "oc_b", Name: "OC Both", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},

			{ID: "i_n", Name: "Imp Novel", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeNovel}},
			{ID: "i_i", Name: "Imp IF", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			{ID: "i_b", Name: "Imp Both", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},

			{ID: "o_n", Name: "Opt Novel", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel}},
			{ID: "o_i", Name: "Opt IF", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			{ID: "o_b", Name: "Opt Both", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		}
		s.DefaultSettings.ModeDefaults = map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel:              {System: "sys_n", Quantifier: "q_n", ObjectiveCheck: "oc_n", Impersonate: "i_n", Options: "o_n"},
			world.ModeInteractiveFiction: {System: "sys_i", Quantifier: "q_i", ObjectiveCheck: "oc_i", Impersonate: "i_i", Options: "o_i"},
		}
	}))
	setPresets := func(bundle settings.ModePresetBundle) {
		if err := memstore.SetLegacyGamePresets(a.Store, a.Game, world.ModeNovel, bundle); err != nil {
			t.Fatal(err)
		}
	}

	type slotSpec struct {
		field, novelID, ifID, bothID string
	}
	slots := []slotSpec{
		{"system_preset_id", "sys_n", "sys_i", "sys_b"},
		{"quantifier_preset_id", "q_n", "q_i", "q_b"},
		{"objective_check_preset_id", "oc_n", "oc_i", "oc_b"},
		{"impersonate_preset_id", "i_n", "i_i", "i_b"},
		{"options_preset_id", "o_n", "o_i", "o_b"},
	}

	setPresets(settings.ModePresetBundle{System: "sys_b", Quantifier: "q_b", ObjectiveCheck: "oc_b", Impersonate: "i_b", Options: "o_b"})
	form := openSettingsForm(t, a, a.Game)
	if strings.Contains(form, "(missing)") {
		t.Fatalf("unexpected (missing) option: %s", form)
	}
	for _, sl := range slots {
		opts := presetSelectOptions(t, form, sl.field)
		if len(opts) != 3 {
			t.Fatalf("%s options = %+v", sl.field, opts)
		}
		for _, o := range opts {
			switch o.Value {
			case sl.novelID:
				if o.Modes != "novel" || o.Hidden || o.Selected {
					t.Errorf("%s novel opt = %+v", sl.field, o)
				}
			case sl.ifID:
				if o.Modes != "interactive_fiction" || !o.Hidden || o.Selected {
					t.Errorf("%s if opt = %+v", sl.field, o)
				}
			case sl.bothID:
				if o.Modes != "novel interactive_fiction" || o.Hidden || !o.Selected {
					t.Errorf("%s both opt = %+v", sl.field, o)
				}
			}
		}
	}

	setPresets(settings.ModePresetBundle{System: "sys_i", Quantifier: "q_i", ObjectiveCheck: "oc_i", Impersonate: "i_i", Options: "o_i"})
	form = openSettingsForm(t, a, a.Game)
	for _, sl := range slots {
		for _, o := range presetSelectOptions(t, form, sl.field) {
			if o.Value == sl.ifID && (!o.Selected || o.Hidden || o.Modes != "interactive_fiction") {
				t.Errorf("%s selected IF opt = %+v", sl.field, o)
			}
		}
	}

	setPresets(settings.ModePresetBundle{System: "gone_sys", Quantifier: "gone_q", ObjectiveCheck: "gone_oc", Impersonate: "gone_i", Options: "gone_o"})
	form = openSettingsForm(t, a, a.Game)
	for _, sl := range slots {
		opts := presetSelectOptions(t, form, sl.field)
		first := opts[0]
		if !strings.HasPrefix(first.Text, "(missing) gone_") || !first.Selected || first.Hidden || first.Modes != "novel" {
			t.Errorf("%s missing first opt = %+v", sl.field, first)
		}
	}
}

// [docs/specs/games.md] SCENARIO: 39
func TestGameFormsCarryWorldAndModeDefaultsJSON(t *testing.T) {
	t.Parallel()
	wNovel := harness.NewWorld("test", "Test World", "novel")
	wNovel.Perspective, wNovel.Tense, wNovel.OptionsAlwaysOn = world.PerspectiveSecond, world.TensePast, false
	wIF := harness.NewWorld("if_world", "IF World", "interactive_fiction")
	wIF.Perspective, wIF.Tense, wIF.OptionsAlwaysOn = world.PerspectiveThird, world.TensePresent, true

	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{wNovel, wIF},
		[]world.Persona{harness.NewPersona("amy", "Amy", "")},
	))
	a.StartGame("test", "amy", &story.GameSettings{
		NarratorMode:    world.ModeNovel,
		Perspective:     world.PerspectiveThird,
		Tense:           world.TensePresent,
		Presets:         presetsOf("novel"),
		OptionsAlwaysOn: true,
	})

	newForm := openForm(t, a)
	worldBody := selectBody(t, newForm, "world_key")
	dataSettingsRe := regexp.MustCompile(`value="([^"]*)"[^>]*data-settings="([^"]*)"`)
	worldSettings := map[string]map[string]any{}
	for _, m := range dataSettingsRe.FindAllStringSubmatch(worldBody, -1) {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(html.UnescapeString(m[2])), &parsed); err != nil {
			t.Fatalf("unmarshal data-settings for %s: %v", m[1], err)
		}
		if _, has := parsed["authors_note"]; has {
			t.Errorf("world %s data-settings unexpectedly carries authors_note: %v", m[1], parsed)
		}
		worldSettings[m[1]] = parsed
	}
	if len(worldSettings) != 2 {
		t.Fatalf("worldSettings keys = %v", worldSettings)
	}
	if ws := worldSettings["test"]; ws["narrator_mode"] != "novel" || ws["narrative_perspective"] != "second" ||
		ws["narrative_tense"] != "past" || ws["options_always_on"] != nil ||
		ws["system_preset_id"] != harness.PresetID(preset.System, "novel") {
		t.Errorf("test world data-settings = %v", ws)
	}
	if ws := worldSettings["if_world"]; ws["narrator_mode"] != "interactive_fiction" || ws["narrative_perspective"] != "third" ||
		ws["narrative_tense"] != "present" || ws["options_always_on"] != "true" ||
		ws["system_preset_id"] != harness.PresetID(preset.System, "interactive_fiction") {
		t.Errorf("if_world data-settings = %v", ws)
	}

	modeDefaultsRe := regexp.MustCompile(`data-mode-defaults="([^"]*)"`)
	mNew := modeDefaultsRe.FindStringSubmatch(newForm)
	if mNew == nil {
		t.Fatalf("new game form missing data-mode-defaults:\n%s", newForm)
	}
	settingsForm := openSettingsForm(t, a, a.Game)
	mEdit := modeDefaultsRe.FindStringSubmatch(settingsForm)
	if mEdit == nil {
		t.Fatalf("settings form missing data-mode-defaults:\n%s", settingsForm)
	}
	rawNew := html.UnescapeString(mNew[1])
	rawEdit := html.UnescapeString(mEdit[1])
	if rawNew != rawEdit {
		t.Fatalf("mode defaults differ between forms:\nnew:  %s\nedit: %s", rawNew, rawEdit)
	}
	var defaults map[string]map[string]string
	if err := json.Unmarshal([]byte(rawNew), &defaults); err != nil {
		t.Fatal(err)
	}
	if d := defaults["novel"]; d["narrative_perspective"] != "third" || d["system_preset_id"] != harness.PresetID(preset.System, "novel") ||
		d["quantifier_preset_id"] != harness.PresetID(preset.Quantifier, "novel") ||
		d["objective_check_preset_id"] != harness.PresetID(preset.ObjectiveCheck, "novel") ||
		d["impersonate_preset_id"] != harness.PresetID(preset.Impersonate, "novel") ||
		d["options_preset_id"] != harness.PresetID(preset.Options, "novel") {
		t.Errorf("novel mode defaults = %v", d)
	}
	if d := defaults["interactive_fiction"]; d["narrative_perspective"] != "second" || d["system_preset_id"] != harness.PresetID(preset.System, "interactive_fiction") ||
		d["quantifier_preset_id"] != harness.PresetID(preset.Quantifier, "interactive_fiction") ||
		d["objective_check_preset_id"] != harness.PresetID(preset.ObjectiveCheck, "interactive_fiction") ||
		d["impersonate_preset_id"] != harness.PresetID(preset.Impersonate, "interactive_fiction") ||
		d["options_preset_id"] != harness.PresetID(preset.Options, "interactive_fiction") {
		t.Errorf("interactive_fiction mode defaults = %v", d)
	}
}

// [docs/specs/games.md] SCENARIO: 49
func TestSaveSettingsValidatesPresetsInsideWriteHoldAcrossConcurrentModeSwitch(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	ctx := context.Background()
	novelSettings := story.GameSettings{
		NarratorMode: world.ModeNovel,
		Perspective:  world.PerspectiveSecond,
		Tense:        world.TensePast,
		Presets:      settings.ModePresetBundle{System: "sys_novel_only", Quantifier: "quant_both", ObjectiveCheck: "oc_both", Impersonate: "imp_both", Options: "opt_both"},
	}
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		return tx.UpdateGameSettings("The Tower", novelSettings)
	}); err != nil {
		t.Fatal(err)
	}
	customNovelSys := preset.Preset{
		ID: "custom_novel_sys", Name: "Custom Novel Sys", Type: preset.System,
		AllowedModes: []world.NarratorMode{world.ModeNovel},
	}
	if err := a.Store.SavePreset(ctx, customNovelSys); err != nil {
		t.Fatal(err)
	}
	novelSettings.Presets.System = customNovelSys.ID
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		return tx.UpdateGameSettings("The Tower", novelSettings)
	}); err != nil {
		t.Fatal(err)
	}

	pause := a.Faults.PauseNext("Preset")
	doneA := make(chan *httptest.ResponseRecorder, 1)
	formA := url.Values{
		"display_name":              {"The Tower"},
		"narrator_mode":             {"novel"},
		"narrative_perspective":     {"second"},
		"narrative_tense":           {"past"},
		"system_preset_id":          {string(customNovelSys.ID)},
		"quantifier_preset_id":      {"quantifier_default"},
		"objective_check_preset_id": {"oc_both"},
		"impersonate_preset_id":     {"imp_both"},
		"options_preset_id":         {"opt_both"},
	}
	go func() {
		doneA <- a.Post("/games/"+a.Game.String()+"/settings", formA)
	}()
	<-pause.Entered()

	doneB := make(chan *httptest.ResponseRecorder, 1)
	formB := url.Values{
		"display_name":              {"The Tower"},
		"narrator_mode":             {"interactive_fiction"},
		"narrative_perspective":     {"third"},
		"narrative_tense":           {"present"},
		"system_preset_id":          {"sys_if"},
		"quantifier_preset_id":      {"quant_both"},
		"objective_check_preset_id": {"oc_both"},
		"impersonate_preset_id":     {"imp_both"},
		"options_preset_id":         {"opt_both"},
	}
	go func() {
		rec := a.Post("/games/"+a.Game.String()+"/settings", formB)
		if rec.Code == 200 {
			if err := a.Store.DeletePreset(context.Background(), customNovelSys.ID); err != nil {
				t.Errorf("DeletePreset = %v", err)
			}
		}
		doneB <- rec
	}()

	pause.Release()
	recA := <-doneA
	recB := <-doneB
	if recB.Code != 200 {
		t.Fatalf("concurrent IF mode switch = %d %s (A = %d %s)", recB.Code, recB.Body, recA.Code, recA.Body)
	}
	saved := readGameSettings(t, a, a.Game)
	if saved.SystemMissing {
		t.Fatalf("saved system preset %q missing from GameSettingsForm (A=%d %q)",
			saved.Settings.Presets.System, recA.Code, recA.Body)
	}
	if rec := a.Get("/fragment/prompt-presets/" + string(saved.Settings.Presets.System) + "/view"); rec.Code != 200 {
		t.Fatalf("saved system preset %q view = %d %s (A=%d %q)",
			saved.Settings.Presets.System, rec.Code, rec.Body, recA.Code, recA.Body)
	}
}

// [docs/specs/games.md] SCENARIO: 54
func TestStopActsOnActiveGameOnlyLeavingOtherGameJobRunning(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gameA := a.Game
	gateA := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Gate: gateA, Text: "Late narration for Game A."})

	a.Act("look on A")
	<-a.Model.Started()

	if rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy")); rec.Code != 200 {
		t.Fatalf("create Game B = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("stop on Game B = %d %s", rec.Code, rec.Body)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, ">Ready<") {
		t.Errorf("Game B status = %s", st)
	}

	if rec := a.Post("/games/"+gameA.String()+"/switch", nil); rec.Code != 200 {
		t.Fatalf("switch back to Game A = %d %s", rec.Code, rec.Body)
	}
	a.Game = gameA
	if st := a.Status(); !strings.Contains(st, "Generating narration…") {
		t.Fatalf("Game A status after stopping Game B = %s", st)
	}

	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("stop on Game A = %d %s", rec.Code, rec.Body)
	}
	close(gateA)
	a.WaitLate(1)

	st := a.Status()
	if !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, ">Ready<") || strings.Contains(st, "error-disclosure") {
		t.Errorf("Game A status after stop = %s", st)
	}
	entries := storyEntriesOf(t, a, gameA)
	if len(entries) != 1 || entries[0].LogType != "narration" || entries[0].Text != "You stand on the roof." {
		t.Fatalf("Game A entries after stop = %+v", entries)
	}
}

// [docs/specs/games.md] SCENARIO: 55
func TestSaveWithoutTheObjectiveCheckPresetKeepsTheGamesOne(t *testing.T) {
	t.Parallel()
	t.Run("save keeps existing preset", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithSeed(seedLifePresets))
		g := readGameSettings(t, a, a.Game)
		g.Settings.Presets.ObjectiveCheck = "oc_both"
		form := g.form()
		path := "/games/" + a.Game.String() + "/settings"
		postExpectEmpty200(t, a, path, form)

		form.Del("objective_check_preset_id")
		form.Set("display_name", "A Saved Name")
		postExpectEmpty200(t, a, path, form)
		form.Set("objective_check_preset_id", "  ")
		postExpectEmpty200(t, a, path, form)

		saved := readGameSettings(t, a, a.Game)
		if saved.DisplayName != "A Saved Name" || saved.Settings.Presets.ObjectiveCheck != "oc_both" {
			t.Fatalf("saved Game = %q, Objective check preset %q", saved.DisplayName, saved.Settings.Presets.ObjectiveCheck)
		}
	})

	// The World's Mode default need not allow the Narrator Mode of the form.
	t.Run("new game uses builtin preset", func(t *testing.T) {
		t.Parallel()
		for name, sent := range map[string][]string{"left out": nil, "blank": {"  "}} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
					seedLifePresets(s)
					s.Presets = append(s.Presets, preset.Preset{ID: "oc_novel_only", Name: "Novel check",
						Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeNovel}})
					novel := s.DefaultSettings.ModeDefaults[world.ModeNovel]
					novel.ObjectiveCheck = "oc_novel_only"
					s.DefaultSettings.ModeDefaults[world.ModeNovel] = novel
				}))
				form := harness.CreateForm(t, a, "tower", "amy")
				if got := form.Get("objective_check_preset_id"); got != "oc_novel_only" {
					t.Fatalf("the World starts from %q, want the Mode default oc_novel_only", got)
				}
				form.Set("narrator_mode", "interactive_fiction")
				form.Set("system_preset_id", "sys_if")
				form.Set("quantifier_preset_id", "quant_if")
				form.Set("impersonate_preset_id", "imp_if")
				form.Set("options_preset_id", "opt_if")
				form.Del("objective_check_preset_id")
				if sent != nil {
					form["objective_check_preset_id"] = sent
				}
				postExpectEmpty200(t, a, "/games", form)

				g := readGameSettings(t, a, activeGame(t, a))
				if got := g.Settings.Presets.ObjectiveCheck; got != settings.DefaultObjectiveCheckPreset {
					t.Errorf("Objective check preset = %q, want the built-in one", got)
				}
			})
		}
	})
}

func TestAPresetOfAnotherTypeIsRefusedForANewGameAndForASave(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(seedLifePresets))
	before := readGameSettings(t, a, a.Game)
	for field, tc := range map[string]struct{ id, want string }{
		"system_preset_id":          {"quant_both", "Preset 'Both Quantifier' is of type Quantifier and cannot be used for System"},
		"quantifier_preset_id":      {"oc_both", "Preset 'Both Objective check' is of type Objective check and cannot be used for Quantifier"},
		"objective_check_preset_id": {"quant_both", "Preset 'Both Quantifier' is of type Quantifier and cannot be used for Objective check"},
		"impersonate_preset_id":     {"opt_both", "Preset 'Both Options' is of type Options and cannot be used for Impersonate"},
		"options_preset_id":         {"imp_both", "Preset 'Both Impersonate' is of type Impersonate and cannot be used for Options"},
	} {
		create := harness.CreateForm(t, a, "tower", "amy")
		create.Set(field, tc.id)
		if body := postExpect400(t, a, "/games", create); !strings.Contains(body, tc.want) {
			t.Errorf("new Game, %s: %s, want %q", field, body, tc.want)
		}
		save := before.form()
		save.Set(field, tc.id)
		if body := postExpect400(t, a, "/games/"+a.Game.String()+"/settings", save); !strings.Contains(body, "The Game settings were not saved: "+tc.want) {
			t.Errorf("Save, %s: %s, want %q", field, body, tc.want)
		}
	}
	after := readGameSettings(t, a, a.Game)
	if after != before || len(a.GameNames()) != 1 {
		t.Errorf("settings %+v, Games %v: something changed", after.Settings, a.GameNames())
	}
}

// [docs/specs/games.md] SCENARIO: 60
func TestAnotherTabCanDeleteStoredInitialGameAndUnnamedScreenFallsBack(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	g1 := a.Game
	g2 := a.StartGame("tower", "amy", nil)
	if rec := a.Post("/games/"+g1.String()+"/switch", nil); rec.Code != 200 {
		t.Fatalf("switch initial to g1 = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/games/"+g1.String()+"/delete", nil, "X-Chronicler-Game", g2.String()); rec.Code != 200 {
		t.Fatalf("delete g1 from g2 tab = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Get("/fragment/games/" + g1.String() + "/settings"); rec.Code != 404 {
		t.Fatalf("g1 settings = %d %s, want 404", rec.Code, rec.Body)
	}
	gone := a.Get("/screen?parts=header,story-log,games&game=" + g1.String())
	if gone.Code != 200 || gone.Header().Get("X-Game") != "" || !strings.Contains(gone.Body.String(), "Game not found") || !strings.Contains(gone.Body.String(), `id="game-row-`+g2.String()+`"`) {
		t.Fatalf("gone screen = %d X-Game=%q body=%s", gone.Code, gone.Header().Get("X-Game"), gone.Body.String())
	}
	fallback := a.Get("/screen?parts=header")
	if fallback.Code != 200 || fallback.Header().Get("X-Game") != g2.String() {
		t.Fatalf("unnamed fallback = %d X-Game=%q, want %s", fallback.Code, fallback.Header().Get("X-Game"), g2)
	}
}

// [docs/specs/games.md] SCENARIO: 57
func TestNewGameStartsWithAllowRoomChangeOffAndWorldHasNoSuchField(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	newForm := a.Get("/fragment/games/new")
	if newForm.Code != 200 {
		t.Fatalf("new Game form = %d %s", newForm.Code, newForm.Body)
	}
	if strings.Contains(newForm.Body.String(), "allow_room_change") || strings.Contains(newForm.Body.String(), "Allow changing the Room") {
		t.Errorf("New Game form unexpectedly carries Allow changing the Room: %s", newForm.Body)
	}
	worldForm := a.Get("/worlds/tower/edit")
	if worldForm.Code != 200 {
		t.Fatalf("World form = %d %s", worldForm.Code, worldForm.Body)
	}
	if strings.Contains(worldForm.Body.String(), "allow_room_change") || strings.Contains(worldForm.Body.String(), "Allow changing the Room") {
		t.Errorf("World form unexpectedly carries Allow changing the Room: %s", worldForm.Body)
	}
	postExpectEmpty200(t, a, "/games", harness.CreateForm(t, a, "tower", "amy"))
	id := activeGame(t, a)
	form := openSettingsForm(t, a, id)
	if regexp.MustCompile(`<input [^>]*name="allow_room_change"[^>]*checked`).MatchString(form) {
		t.Error("new Game's Allow changing the Room checkbox is checked")
	}
	if !regexp.MustCompile(`<input [^>]*name="allow_room_change"[^>]*value="true"`).MatchString(form) {
		t.Errorf("Game settings form lacks allow_room_change checkbox: %s", form)
	}
}

// [docs/specs/games.md] SCENARIO: 58
func TestDebugSectionOfGameSettingsSavesAllowRoomChangeOnAndOff(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	id := a.Game
	form := openSettingsForm(t, a, id)
	contains(t, form,
		`<details class="game-settings-debug">`,
		`<summary>Debug</summary>`,
		`id="game-settings-allow-room-change" name="allow_room_change" value="true"`,
		`Allow changing the Room`,
	)
	if strings.Contains(form, `<details class="game-settings-debug" open`) {
		t.Error("Debug details element is open")
	}
	checkbox := regexp.MustCompile(`<input [^>]*name="allow_room_change"[^>]*>`).FindString(form)
	if checkbox == "" || strings.Contains(checkbox, "checked") {
		t.Errorf("allow_room_change checkbox = %q, want unchecked", checkbox)
	}

	g := readGameSettings(t, a, id)
	onForm := g.form()
	onForm.Set("allow_room_change", "true")
	postExpectEmpty200(t, a, "/games/"+id.String()+"/settings", onForm)
	form = openSettingsForm(t, a, id)
	checkbox = regexp.MustCompile(`<input [^>]*name="allow_room_change"[^>]*>`).FindString(form)
	if checkbox == "" || !strings.Contains(checkbox, "checked") {
		t.Errorf("allow_room_change checkbox after on = %q, want checked", checkbox)
	}

	g = readGameSettings(t, a, id)
	offForm := g.form()
	offForm.Del("allow_room_change")
	postExpectEmpty200(t, a, "/games/"+id.String()+"/settings", offForm)
	form = openSettingsForm(t, a, id)
	checkbox = regexp.MustCompile(`<input [^>]*name="allow_room_change"[^>]*>`).FindString(form)
	if checkbox == "" || strings.Contains(checkbox, "checked") {
		t.Errorf("allow_room_change checkbox after off = %q, want unchecked", checkbox)
	}

	badForm := g.form()
	badForm.Set("allow_room_change", "maybe")
	body := postExpect400(t, a, "/games/"+id.String()+"/settings", badForm)
	if !strings.Contains(body, "Invalid value for Allow changing the Room") {
		t.Errorf("invalid allow_room_change body = %s", body)
	}
	form = openSettingsForm(t, a, id)
	checkbox = regexp.MustCompile(`<input [^>]*name="allow_room_change"[^>]*>`).FindString(form)
	if checkbox == "" || strings.Contains(checkbox, "checked") {
		t.Errorf("allow_room_change checkbox after refused save = %q, want unchanged off", checkbox)
	}
}

// [docs/specs/games.md] SCENARIO: 69
func TestGameSettingsFormSavesNudgesAndEventsDefaultsAndRejectsUnknown(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	created := a.Post("/games", harness.CreateForm(t, a, "tower", "amy"))
	if created.Code != 200 {
		t.Fatalf("POST /games = %d %s", created.Code, created.Body)
	}
	id := activeGame(t, a)
	g := readGameSettings(t, a, id)
	formHTML := openSettingsForm(t, a, id)
	if got := selected(t, formHTML, "nudges").Value; got != "normal" {
		t.Errorf("default nudges selected = %q, want normal", got)
	}
	if got := selected(t, formHTML, "events").Value; got != "normal" {
		t.Errorf("default events selected = %q, want normal", got)
	}

	save1 := g.form()
	save1.Set("nudges", "off")
	save1.Set("events", "manual")
	postExpectEmpty200(t, a, "/games/"+id.String()+"/settings", save1)
	formHTML = openSettingsForm(t, a, id)
	if got := selected(t, formHTML, "nudges").Value; got != "off" {
		t.Errorf("after save1 nudges = %q, want off", got)
	}
	if got := selected(t, formHTML, "events").Value; got != "manual" {
		t.Errorf("after save1 events = %q, want manual", got)
	}

	save2 := g.form()
	save2.Set("nudges", "instant")
	save2.Set("events", "instant")
	postExpectEmpty200(t, a, "/games/"+id.String()+"/settings", save2)
	formHTML = openSettingsForm(t, a, id)
	if got := selected(t, formHTML, "nudges").Value; got != "instant" {
		t.Errorf("after save2 nudges = %q, want instant", got)
	}
	if got := selected(t, formHTML, "events").Value; got != "instant" {
		t.Errorf("after save2 events = %q, want instant", got)
	}

	for _, field := range []string{"nudges", "events"} {
		bad := g.form()
		bad.Set("nudges", "instant")
		bad.Set("events", "instant")
		bad.Set(field, "bogus")
		body := postExpect400(t, a, "/games/"+id.String()+"/settings", bad)
		if !strings.Contains(body, "bogus") {
			t.Errorf("invalid %s body = %s", field, body)
		}
	}
	formHTML = openSettingsForm(t, a, id)
	if got := selected(t, formHTML, "nudges").Value; got != "instant" {
		t.Errorf("after rejected save nudges = %q, want instant", got)
	}
	if got := selected(t, formHTML, "events").Value; got != "instant" {
		t.Errorf("after rejected save events = %q, want instant", got)
	}
}
