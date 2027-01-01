package scenarios_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func gameCharField(t *testing.T, a *harness.App, gameID ident.GameID, charID ident.CharacterID, field story.CardField) views.GameCardFieldView {
	t.Helper()
	card, err := a.Reader.GameCharacterCard(t.Context(), gameID, story.CardCharacter, charID)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range card.Fields {
		if f.Field == field {
			return f
		}
	}
	t.Fatalf("field %s missing on character %s", field, charID)
	return views.GameCardFieldView{}
}

func twoCharactersSeed(s *ports.Shipped) {
	allCallKindsPromptSeed(s)
	bob := world.Character{
		WorldKey: "tower",
		ID:       "bob",
		CardSheet: world.CardSheet{
			Name:            "Bob",
			Description:     "World Bob description.",
			Personality:     "World Bob personality.",
			Scenario:        "World Bob scenario.",
			Secrets:         "World Bob secret.",
			ExampleDialogue: "World Bob line.",
		},
	}
	s.Worlds[0].Characters = append(s.Worlds[0].Characters, bob)
}

// [docs/specs/game_characters.md] SCENARIO: 1
func TestGameCharacterPreviewShowsOverlaidPublicFieldsAndOmitsSpoilers(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		allCallKindsPromptSeed(s)
		s.Worlds[0].Characters = append(s.Worlds[0].Characters,
			world.Character{
				WorldKey: "tower",
				ID:       "bob",
				CardSheet: world.CardSheet{
					Name:            "Bob",
					Description:     "Bob guards {{user}}.\nAppearance: Dark cloak.",
					Personality:     "Loyal to {{user}}.",
					Scenario:        "Hidden Bob scenario.",
					Secrets:         "Hidden Bob secret.",
					ExampleDialogue: "Hidden Bob dialogue.",
					Inventory:       []string{"Silver key for {{user}}"},
					Relationships:   []world.Relationship{{WithPersona: true, Static: "Hidden Bob relationship."}},
					ProfileImage:    "data/images/bob_profile.png",
					HeadshotImage:   "data/images/bob_head.png",
				},
			},
			world.Character{
				WorldKey: "tower",
				ID:       "cara",
				CardSheet: world.CardSheet{
					Name:          "Cara",
					HeadshotImage: "data/images/cara_head.png",
				},
			},
		)
	}))
	openingID := a.Rows()[0].ID
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		if err := tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardCharacter,
			TargetID:   "bob",
			Field:      story.FieldPersonality,
			NewText:    "Warm toward {{user}}.",
			WorldText:  "Loyal to {{user}}.",
		}); err != nil {
			return err
		}
		_, err := tx.SaveCardChanges(openingID, 0, []story.NewCardChange{{
			SourceMessageID: openingID,
			TargetKind:      story.CardCharacter,
			TargetID:        "bob",
			Field:           story.FieldRole,
			ReplacedText:    "Bob guards Amy.",
			NewText:         "Bob protects Amy.",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	rec := a.Get("/fragment/game/characters/bob/view")
	if rec.Code != 200 {
		t.Fatalf("GET /fragment/game/characters/bob/view = %d %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	contains(t, body,
		`id="game-character-preview"`,
		`src="/data/images/bob_profile.png"`,
		"Bob protects Amy.",
		"Appearance: Dark cloak.",
		"Warm toward Amy.",
		"Silver key for Amy",
		"data-close-dialog",
	)
	for _, forbidden := range []string{
		"bob_head.png",
		"Hidden Bob scenario.",
		"Hidden Bob secret.",
		"Hidden Bob dialogue.",
		"Hidden Bob relationship.",
		"Changed by",
		">Undo<",
		">Redo<",
		"Use the World's text",
		"<form",
		"<textarea",
		"Relationships",
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("preview leaked forbidden %q:\n%s", forbidden, body)
		}
	}

	caraRec := a.Get("/fragment/game/characters/cara/view")
	if caraRec.Code != 200 {
		t.Fatalf("GET /fragment/game/characters/cara/view = %d %s", caraRec.Code, caraRec.Body)
	}
	contains(t, caraRec.Body.String(), `src="/data/images/cara_head.png"`, "No public details yet.")
}

// [docs/specs/game_characters.md] SCENARIO: 2
func TestOpeningGameCharacterOrPersonaOmitsIdentityAndShowsWaitingStoryChanges(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))
	openingID := a.Rows()[0].ID
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveCardChanges(openingID, 0, []story.NewCardChange{{
			SourceMessageID: openingID,
			TargetKind:      story.CardCharacter,
			TargetID:        "bob",
			Field:           story.FieldScenario,
			ReplacedText:    "World Bob scenario.",
			NewText:         "Waiting story Bob scenario.",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	pRec := a.Get("/fragment/game/persona")
	bRec := a.Get("/fragment/game/characters/bob")
	if pRec.Code != 200 || bRec.Code != 200 {
		t.Fatalf("persona=%d bob=%d", pRec.Code, bRec.Code)
	}
	for _, body := range []string{pRec.Body.String(), bRec.Body.String()} {
		for _, want := range []string{
			`name="description"`,
			`name="personality"`,
			`name="scenario"`,
			`name="example_dialogue"`,
			`name="secrets"`,
			`name="relationships_json"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("form missing %s\n%s", want, body)
			}
		}
		for _, forbidden := range []string{`name="name"`, `name="id"`, `name="key"`, `name="inventory"`, `name="headshot_image"`, `name="profile_image"`} {
			if strings.Contains(body, forbidden) {
				t.Errorf("form unexpectedly contains %s\n%s", forbidden, body)
			}
		}
	}
	bBody := bRec.Body.String()
	contains(t, bBody,
		"Waiting story Bob scenario.",
		"Changed by the story",
		"World Bob scenario.",
		">Undo<",
		">Use the World's text<",
	)
}

// [docs/specs/game_characters.md] SCENARIO: 3
func TestSavingGameCharacterChangesStoresChangedFieldsOnlyAndIsolatesGames(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))
	g1 := a.Game
	g2, err := a.Games.Create(t.Context(), games.CreateRequest{
		WorldKey: "tower", PersonaKey: "amy", DisplayName: "Second Game",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep := a.Engine.SwitchGame(t.Context(), g1); rep.Refusal != nil {
		t.Fatalf("SwitchGame: %+v", rep.Refusal)
	}

	form := url.Values{
		"target_kind":                     {"character"},
		"target_id":                       {"ann"},
		"description":                     {"World Ann role. Appearance: grey cloak."},
		"starting_description":            {"World Ann role. Appearance: grey cloak."},
		"starting_world_description":      {"World Ann role. Appearance: grey cloak."},
		"personality":                     {"World Ann personality."},
		"starting_personality":            {"World Ann personality."},
		"starting_world_personality":      {"World Ann personality."},
		"scenario":                        {"Player edited Ann scenario."},
		"starting_scenario":               {"World Ann scenario."},
		"starting_world_scenario":         {"World Ann scenario."},
		"example_dialogue":                {"World Ann line."},
		"starting_example_dialogue":       {"World Ann line."},
		"starting_world_example_dialogue": {"World Ann line."},
		"secrets":                         {"World Ann secret."},
		"starting_secrets":                {"World Ann secret."},
		"starting_world_secrets":          {"World Ann secret."},
	}
	rec := a.Post("/game/characters/save", form)
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST save = %d %q", rec.Code, rec.Body)
	}
	g1Card, err := a.Reader.GameCharacterCard(t.Context(), g1, story.CardCharacter, "ann")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range g1Card.Fields {
		if f.Field == story.FieldScenario {
			if f.LastEditor != story.EditorPlayer || f.EffectiveText != "Player edited Ann scenario." {
				t.Fatalf("G1 scenario field = %+v", f)
			}
		} else if f.LastEditor != story.EditorWorld {
			t.Fatalf("G1 unchanged field %s mutated: %+v", f.Field, f)
		}
	}
	g1HTML := a.Get("/fragment/game/characters/ann", "X-Chronicler-Game", g1.String()).Body.String()
	contains(t, g1HTML, "Player edited Ann scenario.", "Changed by you")
	g2HTML := a.Get("/fragment/game/characters/ann", "X-Chronicler-Game", g2.String()).Body.String()
	if strings.Contains(g2HTML, "Player edited Ann scenario.") || strings.Contains(g2HTML, "Changed by you") {
		t.Fatalf("G2 card leaked G1 edit:\n%s", g2HTML)
	}

	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "G1 reply."}, mock.Reply{Text: "G2 reply."})
	a.Act("Look around.")
	a.Done()
	g1Prompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if !strings.Contains(g1Prompt, "Player edited Ann scenario.") {
		t.Fatalf("G1 prompt missing player edit:\n%s", g1Prompt)
	}

	seen = len(a.Model.Requests())
	if rec := a.Post("/action", url.Values{"command": {"Look in G2."}}, "X-Chronicler-Game", g2.String()); rec.Code != 200 {
		t.Fatalf("G2 action = %d %s", rec.Code, rec.Body)
	}
	a.WaitFor(func() bool { return !a.Engine.Status(t.Context(), g2).Busy })
	g2Prompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if strings.Contains(g2Prompt, "Player edited Ann scenario.") || !strings.Contains(g2Prompt, "World Ann scenario.") {
		t.Fatalf("G2 prompt leaked or lost world scenario:\n%s", g2Prompt)
	}

	beforeStamp, beforeRev := changesStamp(t, a)
	noopForm := url.Values{
		"target_kind":             {"character"},
		"target_id":               {"ann"},
		"scenario":                {"Player edited Ann scenario."},
		"starting_scenario":       {"Player edited Ann scenario."},
		"starting_world_scenario": {"World Ann scenario."},
	}
	noopRec := a.Post("/game/characters/save", noopForm)
	if noopRec.Code != 200 || noopRec.Body.Len() != 0 {
		t.Fatalf("noop save = %d %q", noopRec.Code, noopRec.Body)
	}
	afterStamp, afterRev := changesStamp(t, a)
	if afterRev != beforeRev || afterStamp != beforeStamp {
		t.Fatalf("noop save moved revision: %s -> %s", beforeStamp, afterStamp)
	}
}

// [docs/specs/game_characters.md] SCENARIO: 4
func TestSavingBlankRelationshipRemovesLineAndAddingRelationshipStoresIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))

	relsJSON, err := json.Marshal([]map[string]any{
		{
			"partner_kind":        "persona",
			"partner_id":          "",
			"starting_text":       "World Ann-Amy line.",
			"starting_world_text": "World Ann-Amy line.",
			"new_text":            "",
		},
		{
			"partner_kind":  "character",
			"partner_id":    "bob",
			"starting_text": "",
			"new_text":      "Ann owes Bob a favor.",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := a.Post("/game/characters/save", url.Values{
		"target_kind":        {"character"},
		"target_id":          {"ann"},
		"relationships_json": {string(relsJSON)},
	})
	if rec.Code != 200 {
		t.Fatalf("POST save rels = %d %s", rec.Code, rec.Body)
	}

	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Ann checks the hall."})
	a.Act("Look at Ann.")
	a.Done()
	txt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if strings.Contains(txt, "World Ann-Amy line.") {
		t.Fatalf("blank relationship was not removed:\n%s", txt)
	}
	if !strings.Contains(txt, "Ann owes Bob a favor.") {
		t.Fatalf("added relationship missing from prompt:\n%s", txt)
	}
}

// [docs/specs/game_characters.md] SCENARIO: 5
func TestResettingFieldFollowsWorldAndCoversStoryChanges(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))

	if rec := a.Post("/game/characters/save", url.Values{
		"target_kind":             {"character"},
		"target_id":               {"ann"},
		"scenario":                {"Player Ann scenario."},
		"starting_scenario":       {"World Ann scenario."},
		"starting_world_scenario": {"World Ann scenario."},
	}); rec.Code != 200 {
		t.Fatalf("save = %d %s", rec.Code, rec.Body)
	}
	openingID := a.Rows()[0].ID
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveCardChanges(openingID, 0, []story.NewCardChange{{
			SourceMessageID: openingID,
			TargetKind:      story.CardCharacter,
			TargetID:        "ann",
			Field:           story.FieldScenario,
			ReplacedText:    "Player Ann scenario.",
			NewText:         "Story Ann scenario.",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	resetRec := a.Post("/game/characters/reset", url.Values{
		"target_kind":         {"character"},
		"target_id":           {"ann"},
		"field":               {"scenario"},
		"starting_text":       {"Story Ann scenario."},
		"starting_world_text": {"World Ann scenario."},
	})
	if resetRec.Code != 200 || resetRec.Body.Len() != 0 {
		t.Fatalf("reset = %d %q", resetRec.Code, resetRec.Body)
	}
	cardBody := a.Get("/fragment/game/characters/ann").Body.String()
	if !strings.Contains(cardBody, "World Ann scenario.") || strings.Contains(cardBody, "Story Ann scenario.") {
		t.Fatalf("card after reset unexpected:\n%s", cardBody)
	}

	harness.UpdateCharacter(t, a, "tower", "ann", func(ch *world.Character) {
		ch.Scenario = "Author updated Ann scenario."
	})
	cardAfterWorld := a.Get("/fragment/game/characters/ann").Body.String()
	if !strings.Contains(cardAfterWorld, "Author updated Ann scenario.") {
		t.Fatalf("reset field did not follow updated World text:\n%s", cardAfterWorld)
	}
	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Next beat."})
	a.Act("Look.")
	a.Done()
	if txt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration")); !strings.Contains(txt, "Author updated Ann scenario.") {
		t.Fatalf("prompt did not follow updated World text:\n%s", txt)
	}
}

// [docs/specs/game_characters.md] SCENARIO: 6
func TestUndoingAndRedoingStoryCardChangePersistsAcrossRewrite(t *testing.T) {
	t.Parallel()
	a := harness.New(t,
		harness.WithSeed(allCallKindsPromptSeed),
		harness.WithConnection(func(c *settings.Connection) {
			c.MaxContextTokens = 131_072
			c.MaxHistoryTokens = 6_000
		}),
	)

	if rec := a.Post("/game/characters/save", url.Values{
		"target_kind":             {"character"},
		"target_id":               {"ann"},
		"scenario":                {"Player Ann scenario."},
		"starting_scenario":       {"World Ann scenario."},
		"starting_world_scenario": {"World Ann scenario."},
	}); rec.Code != 200 {
		t.Fatalf("save = %d %s", rec.Code, rec.Body)
	}
	padStory(a, 10, 205)
	a.Model.Queue("memory", sceneWithChanges(
		[]string{"Ann", "Amy"},
		memFirstEntry,
		scenarioChange("Ann", "Player Ann scenario.", "Story Ann after player.", 1),
	)).Queue("narration", mock.Reply{Text: "Past the cut."})
	a.Act("Step past cut.")
	a.Done()

	scenField := gameCharField(t, a, a.Game, "ann", story.FieldScenario)
	if len(scenField.AppliedStoryChanges) != 1 {
		t.Fatalf("AppliedStoryChanges = %+v, want 1", scenField.AppliedStoryChanges)
	}
	ccID := scenField.AppliedStoryChanges[0].ID

	undoRec := a.Post("/game/characters/card-change", url.Values{
		"target_kind":    {"character"},
		"target_id":      {"ann"},
		"card_change_id": {fmt.Sprint(ccID)},
		"undone":         {"true"},
		"starting_text":  {"Story Ann after player."},
	})
	if undoRec.Code != 200 || undoRec.Body.Len() != 0 {
		t.Fatalf("undo = %d %q", undoRec.Code, undoRec.Body)
	}
	bodyAfterUndo := a.Get("/fragment/game/characters/ann").Body.String()
	contains(t, bodyAfterUndo, "Player Ann scenario.", "Changed by you", ">Redo<")

	lastID := a.Last().ID
	a.Model.Queue("narration", mock.Reply{Text: "Drafted."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Tighten."}}); rec.Code != 200 {
		t.Fatalf("rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	draftID := firstDraftID(t, a, lastID)
	if rec := a.Post("/rewrite/use", url.Values{"message": {fmt.Sprint(lastID)}, "draft": {fmt.Sprint(draftID)}}); rec.Code != 200 {
		t.Fatalf("rewrite/use = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "After draft."})
	a.Act("Look.")
	a.Done()
	afterDraft := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if !strings.Contains(afterDraft, "Player Ann scenario.") || strings.Contains(afterDraft, "Story Ann after player.") {
		t.Fatalf("undone change leaked after Rewrite:\n%s", afterDraft)
	}

	redoRec := a.Post("/game/characters/card-change", url.Values{
		"target_kind":    {"character"},
		"target_id":      {"ann"},
		"card_change_id": {fmt.Sprint(ccID)},
		"undone":         {"false"},
		"starting_text":  {"Player Ann scenario."},
	})
	if redoRec.Code != 200 {
		t.Fatalf("redo = %d %s", redoRec.Code, redoRec.Body)
	}
	bodyAfterRedo := a.Get("/fragment/game/characters/ann").Body.String()
	contains(t, bodyAfterRedo, "Story Ann after player.", "Changed by the story", ">Undo<")
}

// [docs/specs/game_characters.md] SCENARIO: 7
func TestConcurrentEditConflictRerendersCurrentTextBesideDraft(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))

	harness.UpdateCharacter(t, a, "tower", "ann", func(ch *world.Character) {
		ch.Scenario = "Author updated scenario."
	})

	conflictRec := a.Post("/game/characters/save", url.Values{
		"target_kind":             {"character"},
		"target_id":               {"ann"},
		"scenario":                {"Player typed draft scenario."},
		"starting_scenario":       {"World Ann scenario."},
		"starting_world_scenario": {"World Ann scenario."},
	})
	if conflictRec.Code != 409 {
		t.Fatalf("conflict status = %d, want 409: %s", conflictRec.Code, conflictRec.Body)
	}
	if conflictRec.Header().Get("X-Chronicler-Card-Conflict") != "1" || conflictRec.Header().Get("X-Revision") == "" {
		t.Fatalf("missing conflict/revision headers: %+v", conflictRec.Header())
	}
	body := conflictRec.Body.String()
	contains(t, body,
		"Author updated scenario.",
		"Player typed draft scenario.",
		`name="starting_scenario" value="Author updated scenario."`,
	)

	retryRec := a.Post("/game/characters/save", url.Values{
		"target_kind":             {"character"},
		"target_id":               {"ann"},
		"scenario":                {"Player typed draft scenario."},
		"starting_scenario":       {"Author updated scenario."},
		"starting_world_scenario": {"Author updated scenario."},
	})
	if retryRec.Code != 200 {
		t.Fatalf("resolved save = %d %s", retryRec.Code, retryRec.Body)
	}
	if f := gameCharField(t, a, a.Game, "ann", story.FieldScenario); f.LastEditor != story.EditorPlayer || f.EffectiveText != "Player typed draft scenario." {
		t.Fatalf("Scenario after resolve = %+v", f)
	}
	resolvedHTML := a.Get("/fragment/game/characters/ann").Body.String()
	contains(t, resolvedHTML, "Player typed draft scenario.", "Changed by you")
}

// [docs/specs/game_characters.md] SCENARIO: 8
func TestWorldChangedAndSkippedStoryChangeNoticesShowOnCard(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))

	if rec := a.Post("/game/characters/save", url.Values{
		"target_kind":             {"character"},
		"target_id":               {"ann"},
		"scenario":                {"Player Ann scenario."},
		"starting_scenario":       {"World Ann scenario."},
		"starting_world_scenario": {"World Ann scenario."},
	}); rec.Code != 200 {
		t.Fatalf("save = %d %s", rec.Code, rec.Body)
	}
	harness.UpdateCharacter(t, a, "tower", "ann", func(ch *world.Character) {
		ch.Scenario = "World Ann changed later."
	})

	openingID := a.Rows()[0].ID
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveCardChanges(openingID, 0, []story.NewCardChange{{
			SourceMessageID: openingID,
			TargetKind:      story.CardCharacter,
			TargetID:        "ann",
			Field:           story.FieldSecrets,
			ReplacedText:    "Passage that no longer matches.",
			NewText:         "Skipped secret.",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	body := a.Get("/fragment/game/characters/ann").Body.String()
	contains(t, body,
		"The World's text changed since you edited this.",
		"World Ann changed later.",
		"A story Card change was skipped because the passage changed",
		">Use the World's text<",
	)
}

// [docs/specs/game_characters.md] SCENARIO: 9
func TestBusyGameRefusesCardRoutesWithRouteWords(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))
	release := a.Held("look", mock.Reply{Text: "Slow."})

	for _, tc := range []struct {
		uri      string
		form     url.Values
		sentence string
	}{
		{"/game/characters/save", url.Values{"target_kind": {"character"}, "target_id": {"ann"}, "scenario": {"Draft"}}, "the card changes were not saved"},
		{"/game/characters/reset", url.Values{"target_kind": {"character"}, "target_id": {"ann"}, "field": {"scenario"}}, "the field was not reset to the World's text"},
		{"/game/characters/card-change", url.Values{"card_change_id": {"1"}, "undone": {"true"}}, "the story card change was not updated"},
	} {
		rec := a.Post(tc.uri, tc.form)
		lines := errorLines(t, rec.Body.String())
		wantLine := "The Game is busy, so " + tc.sentence + "."
		if rec.Code != 409 || len(lines) != 2 || lines[0] != wantLine || lines[1] != "Still thinking..." {
			t.Errorf("busy %s = %d %q, want [%q, Still thinking...]", tc.uri, rec.Code, lines, wantLine)
		}
	}
	if f := gameCharField(t, a, a.Game, "ann", story.FieldScenario); f.LastEditor != story.EditorWorld || f.EffectiveText != "World Ann scenario." {
		t.Fatalf("busy save mutated Scenario: %+v", f)
	}
	if cardHTML := a.Get("/fragment/game/characters/ann").Body.String(); strings.Contains(cardHTML, "Draft") || strings.Contains(cardHTML, "Changed by you") {
		t.Fatalf("busy save mutated card:\n%s", cardHTML)
	}
	release()
	a.Done()
}

// [docs/specs/game_characters.md] SCENARIO: 10
func TestGameCharacterRoutesFollowHeaderAndRejectGoneGameAndDeletedCharacter(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(twoCharactersSeed))
	g1 := a.Game
	g2, err := a.Games.Create(t.Context(), games.CreateRequest{
		WorldKey: "tower", PersonaKey: "amy", DisplayName: "Game Two",
	})
	if err != nil {
		t.Fatal(err)
	}
	g3, err := a.Games.Create(t.Context(), games.CreateRequest{
		WorldKey: "tower", PersonaKey: "amy", DisplayName: "Game Three",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep := a.Engine.SwitchGame(t.Context(), g1); rep.Refusal != nil {
		t.Fatalf("SwitchGame: %+v", rep.Refusal)
	}
	if rec := a.Post("/games/"+g3.String()+"/delete", nil); rec.Code != 200 {
		t.Fatalf("delete g3 = %d %s", rec.Code, rec.Body)
	}

	if rec := a.Post("/game/characters/save", url.Values{
		"target_kind":             {"character"},
		"target_id":               {"ann"},
		"scenario":                {"G2 only scenario."},
		"starting_scenario":       {"World Ann scenario."},
		"starting_world_scenario": {"World Ann scenario."},
	}, "X-Chronicler-Game", g2.String()); rec.Code != 200 {
		t.Fatalf("save g2 = %d %s", rec.Code, rec.Body)
	}
	g2Body := a.Get("/fragment/game/characters/ann", "X-Chronicler-Game", g2.String()).Body.String()
	g1Body := a.Get("/fragment/game/characters/ann", "X-Chronicler-Game", g1.String()).Body.String()
	if !strings.Contains(g2Body, "G2 only scenario.") || strings.Contains(g1Body, "G2 only scenario.") {
		t.Fatalf("per-tab Game scoping failed: g2=%s g1=%s", g2Body, g1Body)
	}

	for _, path := range []string{"/fragment/game/characters/ann/view", "/fragment/game/persona", "/fragment/game/characters/ann"} {
		rec := a.Get(path, "X-Chronicler-Game", g3.String())
		if rec.Code != 409 || !strings.Contains(rec.Body.String(), "The Game is gone, so ") {
			t.Errorf("gone GET %s = %d %s", path, rec.Code, rec.Body)
		}
	}
	for _, path := range []string{"/game/characters/save", "/game/characters/reset", "/game/characters/card-change"} {
		rec := a.Post(path, nil, "X-Chronicler-Game", g3.String())
		if rec.Code != 409 || !strings.Contains(rec.Body.String(), "The Game is gone, so ") {
			t.Errorf("gone POST %s = %d %s", path, rec.Code, rec.Body)
		}
	}

	if err := storetest.DeleteCharacter(t.Context(), a.Store, "tower", ident.CharacterID("bob")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/fragment/game/characters/bob", "/fragment/game/characters/bob/view"} {
		if rec := a.Get(path); rec.Code != 404 {
			t.Fatalf("deleted character GET %s = %d, want 404: %s", path, rec.Code, rec.Body)
		}
	}
}
