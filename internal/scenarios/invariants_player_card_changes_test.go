package scenarios_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func allCallKindsPromptSeed(s *ports.Shipped) {
	s.Worlds[0].Characters = []world.Character{{
		WorldKey: "tower",
		ID:       "ann",
		CardSheet: world.CardSheet{
			Name:            "Ann",
			Description:     "World Ann role. Appearance: grey cloak.",
			Personality:     "World Ann personality.",
			Scenario:        "World Ann scenario.",
			Secrets:         "World Ann secret.",
			ExampleDialogue: "World Ann line.",
			Relationships:   []world.Relationship{{WithPersona: true, Static: "World Ann-Amy line."}},
		},
	}}
	s.Worlds[0].OptionsAlwaysOn = true
	s.Worlds[0].Scenarios[0].Characters = []ident.CharacterID{"ann"}
	s.Worlds[0].Objectives = []world.Objective{{
		Key:       "obj_watch",
		Direction: "Watch the tower.",
		DoneWhen:  "When {{persona_description}} enters the hall.",
	}}
	s.Worlds[0].Triggers = []world.Trigger{{
		Key:         "trig_ann",
		CharacterID: "ann",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Bell", Direction: "Ann rings the bell."},
	}}
	for i := range s.Personas {
		if s.Personas[i].Key == "amy" {
			s.Personas[i].CardSheet = world.CardSheet{
				Name:            "Amy",
				Description:     "World Amy description.",
				Personality:     "World Amy personality.",
				Scenario:        "World Amy scenario.",
				Secrets:         "World Amy secret.",
				ExampleDialogue: "World Amy line.",
				Relationships:   []world.Relationship{{With: "ann", Static: "World Amy-Ann line."}},
			}
		}
	}
	for i := range s.Presets {
		switch s.Presets[i].Type {
		case preset.Quantifier:
			s.Presets[i].Instructions += "\nPersonaNote: {{persona_description}} | {{persona_personality}} | {{persona_background}}"
		case preset.Impersonate:
			s.Presets[i].Instructions += "\nImpPersona: {{persona_description}} | {{persona_personality}} | {{persona_background}}"
		case preset.System, preset.ObjectiveCheck, preset.Options:
		}
	}
	for i := range s.DefaultSettings.Agents {
		if s.DefaultSettings.Agents[i].AgentType == "objective_check" || s.DefaultSettings.Agents[i].AgentType == "options" {
			s.DefaultSettings.Agents[i].Enabled = true
		}
	}
}

func promptText(req ports.ModelRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(m.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestPlayerCardChangePromptCoverageAcrossAllCallKindsAndIsolatedGames(t *testing.T) {
	t.Parallel()
	a := harness.New(t,
		harness.WithSeed(allCallKindsPromptSeed),
		harness.WithConnection(func(c *settings.Connection) {
			c.MaxContextTokens = 131_072
			c.MaxHistoryTokens = 6_000
		}),
	)

	game2, err := a.Games.Create(t.Context(), games.CreateRequest{
		WorldKey:    "tower",
		PersonaKey:  "amy",
		DisplayName: "Unchanged Game",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep := a.Engine.SwitchGame(t.Context(), a.Game); rep.Refusal != nil {
		t.Fatalf("SwitchGame: %+v", rep.Refusal)
	}

	const (
		annDesc = "Player Ann role. Appearance: crimson coat."
		annPers = "Player Ann personality."
		annScen = "Player Ann scenario."
		annSecr = "Player Ann secret."
		annEx   = "Player Ann example line."
		annRel  = "Player Ann trusts Amy."

		amyDesc = "Player Amy description."
		amyPers = "Player Amy personality."
		amyScen = "Player Amy scenario."
		amySecr = "Player Amy secret."
		amyEx   = "Player Amy example line."
		amyRel  = "Player Amy relies on Ann."
	)

	rep := a.Engine.SavePlayerChanges(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter,
		TargetID:   "ann",
		Fields: []jobspec.PlayerFieldEdit{
			{Field: story.FieldDescription, StartingText: "World Ann role. Appearance: grey cloak.", NewText: annDesc},
			{Field: story.FieldPersonality, StartingText: "World Ann personality.", NewText: annPers},
			{Field: story.FieldScenario, StartingText: "World Ann scenario.", NewText: annScen},
			{Field: story.FieldSecrets, StartingText: "World Ann secret.", NewText: annSecr},
			{Field: story.FieldExampleDialogue, StartingText: "World Ann line.", NewText: annEx},
			{Field: story.FieldRelationship, PartnerKind: story.CardPersona, StartingText: "World Ann-Amy line.", NewText: annRel},
		},
	})
	if rep.Refusal != nil {
		t.Fatalf("SavePlayerChanges Ann refused: %+v", rep.Refusal)
	}

	rep = a.Engine.SavePlayerChanges(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}, jobspec.PlayerCardEdit{
		TargetKind: story.CardPersona,
		Fields: []jobspec.PlayerFieldEdit{
			{Field: story.FieldDescription, StartingText: "World Amy description.", NewText: amyDesc},
			{Field: story.FieldPersonality, StartingText: "World Amy personality.", NewText: amyPers},
			{Field: story.FieldScenario, StartingText: "World Amy scenario.", NewText: amyScen},
			{Field: story.FieldSecrets, StartingText: "World Amy secret.", NewText: amySecr},
			{Field: story.FieldExampleDialogue, StartingText: "World Amy line.", NewText: amyEx},
			{Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "ann", StartingText: "World Amy-Ann line.", NewText: amyRel},
		},
	})
	if rep.Refusal != nil {
		t.Fatalf("SavePlayerChanges Amy refused: %+v", rep.Refusal)
	}

	seen := len(a.Model.Requests())
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration in the hall."},
		mock.Reply{Text: "Event narration: Ann rings the bell."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`},
	).Queue("objective_check",
		mock.Reply{Text: `[{"key":"obj_watch","done":false,"quote":""}]`},
		mock.Reply{Text: `[{"key":"obj_watch","done":false,"quote":""}]`},
	).Queue("options",
		mock.Reply{Text: "<Option>Ask Ann</Option>\n<Option>Check the bell</Option>\n<Option>Wait</Option>"},
	)
	a.Act("Look around.")
	a.Done()

	reqs := a.Model.Requests()[seen:]
	var sawNarr, sawEvent, sawQuant, sawObjCheck, sawOpts bool
	for _, req := range reqs {
		txt := promptText(req)
		switch mock.KindOf(req) {
		case "narration":
			if strings.Contains(txt, "Ann rings the bell.") {
				sawEvent = true
				for _, want := range []string{annDesc, annPers, annScen, annSecr, annEx, annRel, amyDesc, amyPers, amyScen, amySecr, amyEx, amyRel} {
					if !strings.Contains(txt, want) {
						t.Fatalf("event narration prompt missing %q:\n%s", want, txt)
					}
				}
			} else {
				sawNarr = true
				for _, want := range []string{annDesc, annPers, annScen, annSecr, annEx, annRel, amyDesc, amyPers, amyScen, amySecr, amyEx, amyRel} {
					if !strings.Contains(txt, want) {
						t.Fatalf("narrator prompt missing %q:\n%s", want, txt)
					}
				}
			}
		case "quantifier":
			sawQuant = true
			for _, want := range []string{annDesc, amyDesc, amyPers, amyScen} {
				if !strings.Contains(txt, want) {
					t.Fatalf("quantifier prompt missing %q:\n%s", want, txt)
				}
			}
		case "objective_check":
			sawObjCheck = true
			for _, want := range []string{annDesc, amyDesc, amyPers, amyScen, "When " + amyDesc + " enters the hall."} {
				if !strings.Contains(txt, want) {
					t.Fatalf("objective_check prompt missing %q:\n%s", want, txt)
				}
			}
		case "options":
			sawOpts = true
			for _, want := range []string{annDesc, annPers, annScen, annSecr, annEx, annRel, amyDesc, amyPers, amyScen, amySecr, amyEx, amyRel} {
				if !strings.Contains(txt, want) {
					t.Fatalf("options prompt missing %q:\n%s", want, txt)
				}
			}
		}
	}
	if !sawNarr || !sawEvent || !sawQuant || !sawObjCheck || !sawOpts {
		t.Fatalf("missing expected calls: narr=%v event=%v quant=%v obj=%v opts=%v", sawNarr, sawEvent, sawQuant, sawObjCheck, sawOpts)
	}

	seen = len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Amy steps forward."})
	a.Act("/impersonate")
	a.Done()
	impPrompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	for _, want := range []string{annDesc, annPers, annScen, annSecr, annEx, annRel, amyDesc, amyPers, amyScen, amySecr, amyEx, amyRel} {
		if !strings.Contains(impPrompt, want) {
			t.Fatalf("impersonate prompt missing %q:\n%s", want, impPrompt)
		}
	}

	lastID := a.Last().ID
	seen = len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Amy steps forward quietly."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Softer."}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	draftPrompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	for _, want := range []string{annDesc, annSecr, amySecr, amyEx} {
		if !strings.Contains(draftPrompt, want) {
			t.Fatalf("rewrite prompt missing %q:\n%s", want, draftPrompt)
		}
	}

	padStory(a, 10, 200)
	seen = len(a.Model.Requests())
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "After the cut."})
	a.Act("Step past the cut.")
	a.Done()
	memPrompt := promptText(ofKind(t, a.Model.Requests()[seen:], "memory"))
	for _, want := range []string{annDesc, annPers, annScen, annSecr, annEx, annRel, "Role: Player Ann role.", amyScen, amySecr, amyRel} {
		if !strings.Contains(memPrompt, want) {
			t.Fatalf("memory writer prompt missing %q:\n%s", want, memPrompt)
		}
	}

	if rep := a.Engine.SwitchGame(t.Context(), game2); rep.Refusal != nil {
		t.Fatalf("SwitchGame game2: %+v", rep.Refusal)
	}
	seen = len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Game 2 narration."})
	if rec := a.Post("/action", url.Values{"command": {"Look in game 2."}, "game": {game2.String()}}); rec.Code != 200 {
		t.Fatalf("game2 /action = %d %s", rec.Code, rec.Body)
	}
	a.WaitFor(func() bool {
		return !a.Engine.Status(t.Context(), game2).Busy
	})
	g2Prompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if !strings.Contains(g2Prompt, "World Ann role. Appearance: grey cloak.") || strings.Contains(g2Prompt, annDesc) {
		t.Fatalf("game 2 leaked player change or lost world text:\n%s", g2Prompt)
	}
}

func TestPlayerCardChangeResetAndStoryConflictsAndDeletedCharacter(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(allCallKindsPromptSeed))
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}

	editCtx, err := a.Characters.EditContext(t.Context(), "tower", "ann")
	if err != nil {
		t.Fatal(err)
	}
	ann := *editCtx.Character
	ann.Scenario = "Author updated scenario."
	if err := storetest.SaveCharacter(t.Context(), a.Store, ann); err != nil {
		t.Fatal(err)
	}

	saveRep := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter,
		TargetID:   "ann",
		Fields: []jobspec.PlayerFieldEdit{{
			Field:        story.FieldScenario,
			StartingText: "Author updated scenario.",
			NewText:      "Player scenario.",
		}},
	})
	if saveRep.Refusal != nil {
		t.Fatalf("valid save refused: %+v", saveRep.Refusal)
	}
	ann.Scenario = "Author changed after player."
	if err := storetest.SaveCharacter(t.Context(), a.Store, ann); err != nil {
		t.Fatal(err)
	}
	staleWorld := "Author updated scenario."
	resetConflict := a.Engine.ResetPlayerField(t.Context(), ref, jobspec.PlayerFieldReset{
		TargetKind:        story.CardCharacter,
		TargetID:          "ann",
		Field:             story.FieldScenario,
		StartingText:      "Player scenario.",
		StartingWorldText: &staleWorld,
	})
	if resetConflict.Refusal == nil || resetConflict.Refusal.Reason != jobspec.ReasonConflict ||
		len(resetConflict.Refusal.CardConflicts) != 1 || resetConflict.Refusal.CardConflicts[0].WorldText != "Author changed after player." {
		t.Fatalf("expected ResetPlayerField conflict with new WorldText, got %+v", resetConflict.Refusal)
	}

	openingID := a.Rows()[0].ID
	var ccID ident.CardChangeID
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		ids, e := tx.SaveCardChanges(openingID, 0, []story.NewCardChange{{
			SourceMessageID: openingID,
			TargetKind:      story.CardCharacter,
			TargetID:        "ann",
			Field:           story.FieldScenario,
			ReplacedText:    "Player scenario.",
			NewText:         "Story scenario.",
		}})
		if e != nil {
			return e
		}
		ccID = ids[0]
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	storyConflict := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter,
		TargetID:   "ann",
		Fields: []jobspec.PlayerFieldEdit{{
			Field:        story.FieldScenario,
			StartingText: "Player scenario.",
			NewText:      "Second player scenario.",
		}},
	})
	if storyConflict.Refusal == nil || storyConflict.Refusal.Reason != jobspec.ReasonConflict ||
		storyConflict.Refusal.CardConflicts[0].CurrentText != "Story scenario." ||
		storyConflict.Refusal.CardConflicts[0].LastEditor != story.EditorStory {
		t.Fatalf("expected story conflict, got %+v", storyConflict.Refusal)
	}
	staleStart := "Player scenario."
	undoConflict := a.Engine.SetCardChangeUndone(t.Context(), ref, jobspec.CardChangeUndo{
		CardChangeID: ccID,
		Undone:       true,
		StartingText: &staleStart,
	})
	if undoConflict.Refusal == nil || undoConflict.Refusal.Reason != jobspec.ReasonConflict {
		t.Fatalf("expected SetCardChangeUndone conflict, got %+v", undoConflict.Refusal)
	}

	if err := storetest.DeleteCharacter(t.Context(), a.Store, "tower", "ann"); err != nil {
		t.Fatal(err)
	}
	delSave := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter, TargetID: "ann",
		Fields: []jobspec.PlayerFieldEdit{{Field: story.FieldSecrets, NewText: "Ghost edit."}},
	})
	if delSave.Refusal == nil || delSave.Refusal.Status != 400 || delSave.Refusal.Reason != jobspec.ReasonInvalid {
		t.Fatalf("expected 400 invalid for deleted character, got %+v", delSave.Refusal)
	}
	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "World without Ann."})
	a.Act("Look again.")
	a.Done()
	txt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if strings.Contains(txt, "Player scenario.") || strings.Contains(txt, "Story scenario.") {
		t.Fatalf("deleted character changes leaked into prompt:\n%s", txt)
	}
}

func TestPlayerCardChangeRetryCreatesNewStoryChangeAfterCut(t *testing.T) {
	t.Parallel()
	a := harness.New(t,
		harness.WithSeed(allCallKindsPromptSeed),
		harness.WithConnection(func(c *settings.Connection) {
			c.MaxContextTokens = 131_072
			c.MaxHistoryTokens = 2_000
		}),
	)
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}
	longFirst := textOfTokens("FIRST-SCENE-NEEDLE ")
	longRetry := textOfTokens("RETRY-SCENE-NEEDLE ")

	a.Model.Queue("narration",
		mock.Reply{Text: longFirst},
		mock.Reply{Text: longFirst},
		mock.Reply{Text: longRetry},
	).Queue("memory", sceneWithChanges(
		[]string{"Ann", "Amy"},
		memFirstEntry,
		scenarioChange("Ann", "World Ann scenario.", "First writer scenario.", 1),
	))
	a.Act("Look.")
	a.Done()

	scenarioField := func() views.GameCardFieldView {
		t.Helper()
		card, err := a.Reader.GameCharacterCard(t.Context(), a.Game, story.CardCharacter, "ann")
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range card.Fields {
			if f.Field == story.FieldScenario {
				return f
			}
		}
		t.Fatal("missing scenario field on card")
		return views.GameCardFieldView{}
	}

	field := scenarioField()
	if len(field.AppliedStoryChanges) != 1 {
		t.Fatalf("AppliedStoryChanges = %+v, want 1", field.AppliedStoryChanges)
	}
	cur := "First writer scenario."
	undoRep := a.Engine.SetCardChangeUndone(t.Context(), ref, jobspec.CardChangeUndo{
		CardChangeID: field.AppliedStoryChanges[0].ID, Undone: true, StartingText: &cur,
	})
	if undoRep.Refusal != nil {
		t.Fatalf("SetCardChangeUndone: %+v", undoRep.Refusal)
	}
	afterUndo := "World Ann scenario."
	noopUndo := a.Engine.SetCardChangeUndone(t.Context(), ref, jobspec.CardChangeUndo{
		CardChangeID: field.AppliedStoryChanges[0].ID, Undone: true, StartingText: &afterUndo,
	})
	if noopUndo.Refusal != nil || noopUndo.Revision != undoRep.Revision {
		t.Fatalf("no-op SetCardChangeUndone = %+v, want rev %d unchanged", noopUndo, undoRep.Revision)
	}

	lastID := a.Last().ID
	a.Model.Queue("memory", sceneWithChanges(
		[]string{"Ann", "Amy"},
		memSecondEntry,
		scenarioChange("Ann", "World Ann scenario.", "Retried writer scenario.", 1),
	))
	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(lastID)}}); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	afterRetry := scenarioField()
	if len(afterRetry.AppliedStoryChanges) != 1 || len(afterRetry.UndoneStoryChanges) != 0 || afterRetry.AppliedStoryChanges[0].NewText != "Retried writer scenario." {
		t.Fatalf("after Retry active CardChanges = applied:%+v undone:%+v", afterRetry.AppliedStoryChanges, afterRetry.UndoneStoryChanges)
	}
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", lastID), nil); rec.Code != 200 {
		t.Fatalf("switch swipe 0 = %d %s", rec.Code, rec.Body)
	}
	swipe0 := scenarioField()
	if len(swipe0.AppliedStoryChanges) != 0 || len(swipe0.UndoneStoryChanges) != 1 || swipe0.UndoneStoryChanges[0].NewText != "First writer scenario." {
		t.Fatalf("swipe 0 CardChanges = applied:%+v undone:%+v", swipe0.AppliedStoryChanges, swipe0.UndoneStoryChanges)
	}
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/1", lastID), nil); rec.Code != 200 {
		t.Fatalf("switch swipe 1 = %d %s", rec.Code, rec.Body)
	}
	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Next beat."})
	a.Act("Wait.")
	a.Done()
	nextPrompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if !strings.Contains(nextPrompt, "Retried writer scenario.") {
		t.Fatalf("next prompt after Retry missing retried CardChange:\n%s", nextPrompt)
	}
}
