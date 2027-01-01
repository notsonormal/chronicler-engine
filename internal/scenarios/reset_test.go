package scenarios_test

import (
	"context"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/reset.md] SCENARIO: 1
func TestResetClearsPreviousGameStoryHistory(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You inspect the parapet."})
	a.Run("look around")
	if len(a.Rows()) != 3 {
		t.Fatalf("setup rows = %d, want 3", len(a.Rows()))
	}

	if rec := a.Post("/reset", nil); rec.Code != 200 {
		t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
	}
	a.Game = initialGame(t, a)
	rows := a.Rows()
	if len(rows) != 1 || !story.IsNarrationKind(rows[0].Kind) || rows[0].Text != "You stand on the roof." {
		t.Fatalf("rows after reset = %+v", rows)
	}
	entries := storyLogEntries(a)
	if len(entries) != 1 || entries[0].Class != "narration" {
		t.Fatalf("story-log entries after reset = %+v", entries)
	}
}

// [docs/specs/reset.md] SCENARIO: 2
func TestActionAfterResetProducesFreshInput(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("examine room")

	if rec := a.Post("/reset", nil); rec.Code != 200 {
		t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
	}
	a.Game = initialGame(t, a)
	a.Run("look around")

	rows := a.Rows()
	var inputs []string
	for _, r := range rows {
		if !story.IsNarrationKind(r.Kind) {
			inputs = append(inputs, r.Text)
		}
	}
	if len(inputs) != 1 || inputs[0] != "look around" {
		t.Fatalf("inputs after reset = %v, rows = %+v", inputs, rows)
	}
}

// [docs/specs/reset.md] SCENARIO: 3
func TestResetWhileJobRunsLeavesNewGameWithOpeningNarrationOnly(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)
	h := r.model.holdLate(jobspec.RoleNarrator)
	t.Cleanup(h.closeRelease)
	r.model.narrReplies = []struct {
		text string
		err  error
	}{{text: "Late narration that must be dropped."}}

	r.act("old action")
	<-h.started

	rec := r.post("/reset", nil)
	if rec.Code != 200 {
		t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
	}
	h.closeRelease()
	r.obs.waitOne(jobspec.ActLateAnswer)

	newID, ok, _ := r.games.Initial(context.Background())
	if !ok || newID == r.game {
		t.Fatalf("initial after reset = (%d, %v), old = %d", newID, ok, r.game)
	}
	msgs, err := r.store.Story(context.Background(), newID)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].Kind != story.MessageOpeningNarration {
		t.Fatalf("story after reset + late answer = %+v", msgs)
	}
}

// [docs/specs/reset.md] SCENARIO: 4
func TestResetAnswersEmpty200WithoutRefreshAndMakesNewGameTheInitialGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	before := a.Game

	rec := a.Post("/reset", nil)
	if rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("HX-Refresh") != "" {
		t.Fatalf("POST /reset = %d body=%q headers=%v", rec.Code, rec.Body, rec.Header())
	}
	after := initialGame(t, a)
	if after == before {
		t.Fatalf("initial Game did not change from %d", before)
	}
}

// [docs/specs/reset.md] SCENARIO: 5
func TestResetKeepsDisplayNameAndGameSettings(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Presets = append(s.Presets,
			preset.Preset{ID: "sys_custom", Name: "Custom Sys", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			preset.Preset{ID: "quant_custom", Name: "Custom Quant", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			preset.Preset{ID: "oc_custom", Name: "Custom Check", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			preset.Preset{ID: "imp_custom", Name: "Custom Imp", Type: preset.Impersonate, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			preset.Preset{ID: "opt_custom", Name: "Custom Opt", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
		)
	}))
	form := url.Values{
		"display_name":              {"Custom Watch"},
		"narrator_mode":             {"interactive_fiction"},
		"narrative_perspective":     {"third"},
		"narrative_tense":           {"present"},
		"system_preset_id":          {"sys_custom"},
		"quantifier_preset_id":      {"quant_custom"},
		"objective_check_preset_id": {"oc_custom"},
		"impersonate_preset_id":     {"imp_custom"},
		"options_preset_id":         {"opt_custom"},
		"options_always_on":         {"true"},
		"allow_room_change":         {"true"},
		"authors_note":              {"  Nobody lies here.\n  "},
	}
	if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
		t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
	}
	oldID := a.Game
	if rec := a.Post("/reset", nil); rec.Code != 200 {
		t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
	}
	newID := initialGame(t, a)
	if newID == oldID {
		t.Fatal("initial Game did not change")
	}
	gotForm, found, err := a.Reader.GameSettingsForm(context.Background(), newID)
	if err != nil || !found {
		t.Fatalf("GameSettingsForm(%d) = (found=%v, err=%v)", newID, found, err)
	}
	if gotForm.DisplayName != "Custom Watch" ||
		harness.SelectedChoiceValue(gotForm.Mode) != string(world.ModeInteractiveFiction) ||
		harness.SelectedChoiceValue(gotForm.Perspectives) != string(world.PerspectiveThird) ||
		harness.SelectedChoiceValue(gotForm.Tenses) != string(world.TensePresent) ||
		harness.SelectedPresetValue(gotForm.System) != "sys_custom" ||
		harness.SelectedPresetValue(gotForm.Quantifier) != "quant_custom" ||
		harness.SelectedPresetValue(gotForm.ObjectiveCheck) != "oc_custom" ||
		harness.SelectedPresetValue(gotForm.Impersonate) != "imp_custom" ||
		harness.SelectedPresetValue(gotForm.Options) != "opt_custom" ||
		!gotForm.OptionsAlwaysOn ||
		!gotForm.AllowRoomChange ||
		harness.SelectedChoiceValue(gotForm.Nudges) != string(story.NudgesNormal) ||
		harness.SelectedChoiceValue(gotForm.Events) != string(story.EventsNormal) ||
		gotForm.AuthorsNote != "  Nobody lies here.\n  " {
		t.Fatalf("reset Game settings form = %+v", gotForm)
	}
	settingsHTML := getHTML(t, a, "/fragment/games/"+newID.String()+"/settings")
	contains(t, settingsHTML, `value="Custom Watch"`, "  Nobody lies here.")
	if sel := selected(t, settingsHTML, "system_preset_id"); sel.Value != "sys_custom" {
		t.Fatalf("settings HTML selected system preset = %+v, want sys_custom", sel)
	}
}

// [docs/specs/reset.md] SCENARIO: 6
func TestResetKeepsPresetNotInStorage(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithPresetsOfNovel("deleted_system_preset", "quantifier_default"))
	ctx := context.Background()

	if rec := a.Post("/reset", nil); rec.Code != 200 {
		t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
	}
	newID := initialGame(t, a)
	gotForm, found, err := a.Reader.GameSettingsForm(ctx, newID)
	if err != nil || !found {
		t.Fatalf("GameSettingsForm(%d) = (found=%v, err=%v)", newID, found, err)
	}
	if got := harness.SelectedPresetValue(gotForm.System); got != "deleted_system_preset" {
		t.Fatalf("reset System preset = %q, want deleted_system_preset", got)
	}
	settingsHTML := getHTML(t, a, "/fragment/games/"+newID.String()+"/settings")
	if sel := selected(t, settingsHTML, "system_preset_id"); sel.Value != "deleted_system_preset" || sel.Text != "(missing) deleted_system_preset" {
		t.Fatalf("settings HTML selected system preset = %+v, want deleted_system_preset", sel)
	}
}

// [docs/specs/reset.md] SCENARIO: 7
func TestResetConfirmExplainsWhatIsDeletedAndWhatIsKept(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	panel := a.Screen("games")
	contains(t, panel,
		`hx-post="/reset"`,
		`hx-confirm="Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept."`,
	)
}

// [docs/specs/reset.md] SCENARIO: 8
func TestResetWhileQuantifierOrOptionsCallHeldLeavesNewGameUntouched(t *testing.T) {
	t.Parallel()
	t.Run("held at Quantifier call", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t)
		h := r.model.holdLate(jobspec.RoleQuantifier)
		t.Cleanup(h.closeRelease)
		r.model.quantReplies = []struct {
			res jobspec.QuantifierResult
			err error
		}{{res: jobspec.QuantifierResult{Room: "hall", Present: []string{"bob"}}}}

		r.act("go downstairs")
		<-h.started

		if rec := r.post("/reset", nil); rec.Code != 200 {
			t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
		}
		h.closeRelease()
		r.obs.waitOne(jobspec.ActLateAnswer)

		newID, ok, _ := r.games.Initial(context.Background())
		if !ok || newID == r.game {
			t.Fatalf("initial after reset = (%d, %v)", newID, ok)
		}
		msgs, err := r.store.Story(context.Background(), newID)
		if err != nil {
			t.Fatal(err)
		}
		state := msgs[len(msgs)-1].Swipes[0].State
		if state.CurrentRoomID != "roof" || !slices.Equal(state.CharactersPresent, []ident.CharacterID{"ann"}) {
			t.Fatalf("new Game state mutated: room=%q present=%v", state.CurrentRoomID, state.CharactersPresent)
		}
		if st := r.screen("status-display"); !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, ">Ready<") {
			t.Errorf("status = %s", st)
		}
	})

	t.Run("held at Options call", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, alwaysOnSeed)
		h := r.model.holdLate(jobspec.RoleOptions)
		t.Cleanup(h.closeRelease)
		r.model.optionsReplies = [][]string{setAItems}

		r.act("look")
		<-h.started

		if rec := r.post("/reset", nil); rec.Code != 200 {
			t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
		}
		h.closeRelease()
		r.obs.waitOne(jobspec.ActLateAnswer)

		dock := r.screen("options-dock")
		if strings.Contains(dock, "options-strip") || strings.Contains(dock, "options-notice-line") {
			t.Fatalf("dock after reset + late Options = %s", dock)
		}
	})
}

// [docs/specs/reset.md] SCENARIO: 9
func TestResettingOneTabLeavesAnotherTabIntactAndOldGameGone(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	g1 := a.Game
	g2 := a.StartGame("tower", "amy", nil)

	res := a.Post("/reset", nil, "X-Chronicler-Game", g1.String())
	if res.Code != 200 || res.Header().Get("X-Game") == "" || res.Header().Get("X-Game") == g1.String() || res.Header().Get("X-Game") == g2.String() {
		t.Fatalf("reset g1 = %d X-Game=%q body=%s", res.Code, res.Header().Get("X-Game"), res.Body.String())
	}
	if rec := a.Get("/screen?parts=header,story-log&game=" + g2.String()); rec.Code != 200 || rec.Header().Get("X-Game") != g2.String() {
		t.Fatalf("g2 screen after resetting g1 = %d X-Game=%q: %s", rec.Code, rec.Header().Get("X-Game"), rec.Body)
	}
	if rec := a.Get("/fragment/games/" + g2.String() + "/settings"); rec.Code != 200 {
		t.Fatalf("g2 settings after resetting g1 = %d: %s", rec.Code, rec.Body)
	}
	stale := a.Post("/action", harness.Command("look"), "X-Chronicler-Game", g1.String())
	if stale.Code != 409 {
		t.Fatalf("stale action on reset g1 = %d, want 409: %s", stale.Code, stale.Body.String())
	}

	before, _ := changesStamp(t, a)
	for label, rec := range map[string]*httptest.ResponseRecorder{
		"header": a.Post("/reset", nil, "X-Chronicler-Game", g1.String()),
		"query":  a.Post("/reset?game="+g1.String(), nil),
	} {
		lines := errorLines(t, rec.Body.String())
		if rec.Code != 409 || len(lines) != 2 || lines[0] != "The Game is gone, so the Game was not reset." ||
			lines[1] != "The request named a Game that does not exist." {
			t.Errorf("reset of the gone Game by %s = %d %q", label, rec.Code, lines)
		}
	}
	if after, _ := changesStamp(t, a); after != before {
		t.Errorf("a refused reset moved the revision: %s -> %s", before, after)
	}

	if rec := a.Post("/reset?game="+g2.String(), nil); rec.Code != 200 {
		t.Fatalf("reset by query = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Get("/fragment/games/" + g2.String() + "/settings"); rec.Code != 404 {
		t.Errorf("g2 settings after reset = %d, want 404", rec.Code)
	}
	if rec := a.Post("/action", harness.Command("look"), "X-Chronicler-Game", g2.String()); rec.Code != 409 {
		t.Errorf("g2 action after reset = %d, want 409", rec.Code)
	}
}

// [docs/specs/reset.md] SCENARIO: 10
func TestResetKeepsPlayerChanges(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))

	if rec := a.Post("/game/characters/save", url.Values{
		"target_kind":                {"character"},
		"target_id":                  {"ann"},
		"scenario":                   {"Player Ann scenario kept across reset."},
		"starting_scenario":          {"World Ann scenario."},
		"starting_world_scenario":    {"World Ann scenario."},
		"personality":                {"Player Ann personality."},
		"starting_personality":       {"World Ann personality."},
		"starting_world_personality": {"World Ann personality."},
	}); rec.Code != 200 {
		t.Fatalf("save player change = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/game/characters/reset", url.Values{
		"target_kind":         {"character"},
		"target_id":           {"ann"},
		"field":               {"personality"},
		"starting_text":       {"Player Ann personality."},
		"starting_world_text": {"World Ann personality."},
	}); rec.Code != 200 {
		t.Fatalf("reset personality to world = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/game/characters/save", url.Values{
		"target_kind":        {"persona"},
		"relationships_json": {`[{"partner_kind":"character","partner_id":"ann","starting_text":"World Amy-Ann line.","starting_world_text":"World Amy-Ann line.","new_text":""}]`},
	}); rec.Code != 200 {
		t.Fatalf("save blank relationship removal = %d %s", rec.Code, rec.Body)
	}
	openingID := a.Rows()[0].ID
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveCardChanges(openingID, 0, []story.NewCardChange{{
			SourceMessageID: openingID,
			TargetKind:      story.CardCharacter,
			TargetID:        "ann",
			Field:           story.FieldRole,
			ReplacedText:    "World Ann role.",
			NewText:         "Story Ann role.",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if rec := a.Post("/reset", nil); rec.Code != 200 {
		t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body)
	}
	a.Game = initialGame(t, a)

	card := a.Get("/fragment/game/characters/ann").Body.String()
	contains(t, card, "Player Ann scenario kept across reset.", "Changed by you", "World Ann personality.")
	if strings.Contains(card, "Changed by the story") || strings.Contains(card, "Story Ann role.") || strings.Contains(card, "Player Ann personality.") {
		t.Fatalf("Reset kept story card change or unreset personality on card:\n%s", card)
	}
	personaCard := a.Get("/fragment/game/persona").Body.String()
	contains(t, personaCard, "Changed by you", `aria-label="Relationship with Ann" placeholder="Leave blank to remove this relationship in this Game"></textarea>`)

	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Reset narration."})
	a.Run("look")
	txt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if !strings.Contains(txt, "Player Ann scenario kept across reset.") ||
		!strings.Contains(txt, "World Ann personality.") ||
		strings.Contains(txt, "Story Ann role.") ||
		strings.Contains(txt, "World Amy-Ann line.") {
		t.Fatalf("prompt after reset = %q", txt)
	}
}
