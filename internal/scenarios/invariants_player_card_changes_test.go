package scenarios_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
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
			Relationships:   []world.Relationship{{With: "Amy", Static: "World Ann-Amy line."}},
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
				Relationships:   []world.Relationship{{With: "Ann", Static: "World Amy-Ann line."}},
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

	// Create a second Game in the same World with no Player changes.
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

	// 1. Action triggers Narrator, Quantifier (firing trig_ann), Event narration, ObjectiveCheck, Options.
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

	// 2. Impersonate sees the new text.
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

	// 3. Rewrite (Draft) sees the new text.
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

	// 4. Story memory writer sees the new text on a cut.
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

	// 5. Game 2 of the same World still sees the original World text.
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

func TestPlayerCardChangeConflictBusyNoopAndDeletedCharacter(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(allCallKindsPromptSeed))
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}

	// 1. No-op save stores nothing and keeps revision unchanged.
	revBefore := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter,
		TargetID:   "ann",
		Fields: []jobspec.PlayerFieldEdit{{
			Field:        story.FieldScenario,
			StartingText: "World Ann scenario.",
			NewText:      "World Ann scenario.",
		}},
	})
	if revBefore.Refusal != nil {
		t.Fatalf("no-op save refused: %+v", revBefore.Refusal)
	}
	if pcs, _ := a.Store.PlayerChanges(t.Context(), a.Game); len(pcs) != 0 {
		t.Fatalf("no-op save stored %+v", pcs)
	}

	// 2. Concurrent World edit causes 409 conflict with current text returned.
	ann, err := a.Store.Character(t.Context(), "tower", "ann")
	if err != nil {
		t.Fatal(err)
	}
	ann.Scenario = "Author updated scenario."
	if err := a.Store.SaveCharacter(t.Context(), ann); err != nil {
		t.Fatal(err)
	}
	conflictRep := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter,
		TargetID:   "ann",
		Fields: []jobspec.PlayerFieldEdit{{
			Field:        story.FieldScenario,
			StartingText: "World Ann scenario.",
			NewText:      "Player typed scenario.",
		}},
	})
	if conflictRep.Refusal == nil || conflictRep.Refusal.Status != 409 || conflictRep.Refusal.Reason != jobspec.ReasonConflict {
		t.Fatalf("expected 409 conflict, got %+v", conflictRep.Refusal)
	}
	if len(conflictRep.Refusal.CardConflicts) != 1 || conflictRep.Refusal.CardConflicts[0].CurrentText != "Author updated scenario." {
		t.Fatalf("unexpected CardConflicts: %+v", conflictRep.Refusal.CardConflicts)
	}
	if pcs, _ := a.Store.PlayerChanges(t.Context(), a.Game); len(pcs) != 0 {
		t.Fatalf("conflicted save stored %+v", pcs)
	}

	// 3. Save a player edit, then edit World again -> ResetPlayerField with stale StartingWorldText conflicts.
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
	if err := a.Store.SaveCharacter(t.Context(), ann); err != nil {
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

	// 4. Concurrent story edit conflict on SavePlayerChanges and SetCardChangeUndone.
	msgs, _ := a.Store.Story(t.Context(), a.Game)
	var ccID ident.CardChangeID
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		ids, e := tx.SaveCardChanges(msgs[0].ID, 0, []story.NewCardChange{{
			SourceMessageID: msgs[0].ID,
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

	// 5. Busy refusal while Game is busy (during narration).
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "Slow reply.", Gate: gate})
	a.Act("Wait.")
	<-a.Model.Started()
	busySave := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardPersona,
		Fields:     []jobspec.PlayerFieldEdit{{Field: story.FieldSecrets, StartingText: "World Amy secret.", NewText: "Busy secret."}},
	})
	busyReset := a.Engine.ResetPlayerField(t.Context(), ref, jobspec.PlayerFieldReset{
		TargetKind: story.CardCharacter, TargetID: "ann", Field: story.FieldScenario, StartingText: "Story scenario.",
	})
	busyUndo := a.Engine.SetCardChangeUndone(t.Context(), ref, jobspec.CardChangeUndo{CardChangeID: ccID, Undone: true})
	for _, rep := range []jobspec.Reply{busySave, busyReset, busyUndo} {
		if rep.Refusal == nil || rep.Refusal.Status != 409 || rep.Refusal.Reason != jobspec.ReasonBusy {
			t.Fatalf("expected busy refusal, got %+v", rep.Refusal)
		}
	}
	close(gate)
	a.Done()

	// 6. Deleted Character cannot be edited, and its existing PlayerChange/CardChange are skipped gracefully.
	if err := a.Store.DeleteCharacter(t.Context(), "tower", "ann"); err != nil {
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

func TestPlayerCardChangeUndoRewriteRetrySkippedAndReset(t *testing.T) {
	t.Parallel()
	a := harness.New(t,
		harness.WithSeed(allCallKindsPromptSeed),
		harness.WithConnection(func(c *settings.Connection) {
			c.MaxContextTokens = 131_072
			c.MaxHistoryTokens = 6_000
		}),
	)
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}

	// Save player change on Ann's scenario and blank Amy's relationship with Ann.
	if rep := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter,
		TargetID:   "ann",
		Fields: []jobspec.PlayerFieldEdit{{
			Field: story.FieldScenario, StartingText: "World Ann scenario.", NewText: "Player Ann scenario.",
		}},
	}); rep.Refusal != nil {
		t.Fatalf("SavePlayerChanges Ann: %+v", rep.Refusal)
	}
	if rep := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardPersona,
		Fields: []jobspec.PlayerFieldEdit{{
			Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "ann",
			StartingText: "World Amy-Ann line.", NewText: "",
		}},
	}); rep.Refusal != nil {
		t.Fatalf("SavePlayerChanges Amy blank rel: %+v", rep.Refusal)
	}

	// Pad past cut so story memory writes a CardChange after PlayerChange, then undo it.
	padStory(a, 10, 205)
	a.Model.Queue("memory", sceneWithChanges(
		[]string{"Ann", "Amy"},
		memFirstEntry,
		scenarioChange("Ann", "Player Ann scenario.", "Story Ann after player.", 1),
	)).Queue("narration", mock.Reply{Text: "Initial cut narration."})
	a.Act("Advance story.")
	a.Done()

	ccs, err := a.Store.CardChanges(t.Context(), a.Game)
	if err != nil || len(ccs) != 1 {
		t.Fatalf("CardChanges = %+v, err=%v", ccs, err)
	}
	ccID := ccs[0].ID

	// Undo the story change -> effective text reverts to Player Ann scenario.
	curText := "Story Ann after player."
	if rep := a.Engine.SetCardChangeUndone(t.Context(), ref, jobspec.CardChangeUndo{
		CardChangeID: ccID, Undone: true, StartingText: &curText,
	}); rep.Refusal != nil {
		t.Fatalf("SetCardChangeUndone: %+v", rep.Refusal)
	}

	// Rewrite + DraftUse on the last Message preserves Undone=true so the undone change never returns.
	lastID := a.Last().ID
	a.Model.Queue("narration", mock.Reply{Text: "Rewritten cut narration."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Tighter."}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	draftID := firstDraftID(t, a, lastID)
	if rec := a.Post("/rewrite/use", url.Values{"message": {fmt.Sprint(lastID)}, "draft": {fmt.Sprint(draftID)}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite/use = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	afterUseCCS, _ := a.Store.CardChanges(t.Context(), a.Game)
	if len(afterUseCCS) != 1 || !afterUseCCS[0].Undone {
		t.Fatalf("DraftUse lost undone mark: %+v", afterUseCCS)
	}
	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "After draft use."})
	a.Act("Check Ann.")
	a.Done()
	afterDraftPrompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if !strings.Contains(afterDraftPrompt, "Player Ann scenario.") || strings.Contains(afterDraftPrompt, "Story Ann after player.") {
		t.Fatalf("undone change returned after DraftUse:\n%s", afterDraftPrompt)
	}
	if strings.Contains(afterDraftPrompt, "World Amy-Ann line.") {
		t.Fatalf("blank relationship line was not removed:\n%s", afterDraftPrompt)
	}

	// ResetPlayerField ("Use the World's text") restores World text and ignores earlier story changes.
	if rep := a.Engine.ResetPlayerField(t.Context(), ref, jobspec.PlayerFieldReset{
		TargetKind: story.CardCharacter, TargetID: "ann", Field: story.FieldScenario, StartingText: "Player Ann scenario.",
	}); rep.Refusal != nil {
		t.Fatalf("ResetPlayerField: %+v", rep.Refusal)
	}
	// World author updates scenario -> because ResetPlayerField set UseWorld, Game follows the new World text.
	ann, _ := a.Store.Character(t.Context(), "tower", "ann")
	ann.Scenario = "World Ann updated after reset."
	if err := a.Store.SaveCharacter(t.Context(), ann); err != nil {
		t.Fatal(err)
	}
	seen = len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "After world update."})
	a.Act("Check updated world.")
	a.Done()
	afterWorldPrompt := promptText(ofKind(t, a.Model.Requests()[seen:], "narration"))
	if !strings.Contains(afterWorldPrompt, "World Ann updated after reset.") {
		t.Fatalf("UseWorld did not follow updated World text:\n%s", afterWorldPrompt)
	}

	// ResetGame keeps PlayerChanges and removes story CardChanges.
	if rep := a.Engine.SavePlayerChanges(t.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: story.CardCharacter, TargetID: "ann",
		Fields: []jobspec.PlayerFieldEdit{{
			Field: story.FieldSecrets, StartingText: "World Ann secret.", NewText: "Keep across reset.",
		}},
	}); rep.Refusal != nil {
		t.Fatalf("SavePlayerChanges secrets: %+v", rep.Refusal)
	}
	resetRep, newID := a.Engine.Reset(t.Context(), ref)
	if resetRep.Refusal != nil || newID == 0 {
		t.Fatalf("Reset refused: %+v", resetRep.Refusal)
	}
	resetCCs, _ := a.Store.CardChanges(t.Context(), newID)
	resetPCs, _ := a.Store.PlayerChanges(t.Context(), newID)
	if len(resetCCs) != 0 {
		t.Fatalf("Reset kept story card changes: %+v", resetCCs)
	}
	if len(resetPCs) != 3 {
		t.Fatalf("Reset PlayerChanges len = %d, want 3 (ann scenario UseWorld, ann secrets, amy rel): %+v", len(resetPCs), resetPCs)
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

	// Action 1 triggers write-ahead memory writer on Swipe 0, producing a CardChange owned by lastID.
	a.Model.Queue("narration",
		mock.Reply{Text: longFirst},
		mock.Reply{Text: longRetry},
	).Queue("memory", sceneWithChanges(
		[]string{"Ann", "Amy"},
		memFirstEntry,
		scenarioChange("Ann", "World Ann scenario.", "First writer scenario.", 1),
	))
	a.Act("Look.")
	a.Done()

	ccs, err := a.Store.CardChanges(t.Context(), a.Game)
	if err != nil || len(ccs) != 1 {
		t.Fatalf("CardChanges = %+v, err=%v, want 1", ccs, err)
	}
	cur := "First writer scenario."
	if rep := a.Engine.SetCardChangeUndone(t.Context(), ref, jobspec.CardChangeUndo{
		CardChangeID: ccs[0].ID, Undone: true, StartingText: &cur,
	}); rep.Refusal != nil {
		t.Fatalf("SetCardChangeUndone: %+v", rep.Refusal)
	}

	// Retry creates Swipe 1 and runs write-ahead cleanly, producing a fresh non-undone CardChange on Swipe 1
	// while preserving Swipe 0's undone mark.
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

	afterRetry, err := a.Store.CardChanges(t.Context(), a.Game)
	if err != nil || len(afterRetry) != 1 || afterRetry[0].Undone || afterRetry[0].NewText != "Retried writer scenario." {
		t.Fatalf("after Retry active CardChanges = %+v, err=%v", afterRetry, err)
	}
	// Swipe 0 keeps its undone mark; switching back to Swipe 1 restores the fresh retried change.
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", lastID), nil); rec.Code != 200 {
		t.Fatalf("switch swipe 0 = %d %s", rec.Code, rec.Body)
	}
	swipe0, err := a.Store.CardChanges(t.Context(), a.Game)
	if err != nil || len(swipe0) != 1 || !swipe0[0].Undone || swipe0[0].NewText != "First writer scenario." {
		t.Fatalf("swipe 0 CardChanges = %+v, err=%v", swipe0, err)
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
	// Verify JSON marshal/unmarshal of CardFieldConflict works cleanly for Part 2 diagnostics.
	b, err := json.Marshal(jobspec.CardFieldConflict{Field: story.FieldScenario, CurrentText: afterRetry[0].NewText, LastEditor: story.EditorStory})
	if err != nil || !strings.Contains(string(b), "Retried writer scenario.") {
		t.Fatalf("marshal conflict: %v %s", err, b)
	}
}
