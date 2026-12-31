package scenarios_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func lastNarrationRequest(t *testing.T, a *harness.App) ports.ModelRequest {
	t.Helper()
	reqs := a.Model.Requests()
	for i := len(reqs) - 1; i >= 0; i-- {
		if mock.KindOf(reqs[i]) == "narration" {
			return reqs[i]
		}
	}
	t.Fatal("no narration request recorded")
	return ports.ModelRequest{}
}

func assertPartsJoinIntoMessages(t *testing.T, parts []prompt.Part, msgs []ports.Message) {
	t.Helper()
	joined := make([]strings.Builder, len(msgs))
	for _, p := range parts {
		if p.Message < 0 || p.Message >= len(msgs) {
			t.Fatalf("part %s has Message=%d out of range [0,%d)", p.Kind, p.Message, len(msgs))
		}
		joined[p.Message].WriteString(p.Text)
	}
	for i, msg := range msgs {
		if got := joined[i].String(); got != msg.Text {
			t.Fatalf("message %d joined parts != message text:\ngot:  %q\nwant: %q", i, got, msg.Text)
		}
	}
}

// [docs/specs/context.md] SCENARIO: 1
func TestContextMatchesThePromptSentByTheNextAction(t *testing.T) {
	t.Parallel()

	t.Run("with_memory_entries_and_card_changes", func(t *testing.T) {
		t.Parallel()
		a := newStoryMemoryApp(t, memShapeNearACut, withAnnScenario("Persona start."))
		a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}).
			Queue("memory", sceneWithChanges([]string{"Ann"}, memFirstEntry,
				scenarioChange("Ann", "Test scenario.", "Ann waits at the gate.", 1)))
		a.Run("look")
		waitForMemoryEntry(a, memFirstEntry)

		action := memInputShorterThanStandIn
		next, err := a.StoryView.NextNarratorPrompt(t.Context(), a.Game, action)
		if err != nil {
			t.Fatalf("NextNarratorPrompt: %v", err)
		}
		if next.Missing != nil {
			t.Fatalf("unexpected Missing: %+v", next.Missing)
		}
		if next.Inspection.KeptFrom == 0 {
			t.Fatal("expected KeptFrom > 0 so Memory entries and Card changes apply")
		}
		assertPartsJoinIntoMessages(t, next.Inspection.Built.Parts, next.Inspection.Built.Messages)
		fullText := harness.RequestText(ports.ModelRequest{Messages: next.Inspection.Built.Messages})
		if !strings.Contains(fullText, memFirstEntry) || !strings.Contains(fullText, "Ann waits at the gate.") {
			t.Fatalf("expected memory entry and card change in prompt, got:\n%s", fullText)
		}

		a.Model.Queue("narration", mock.Reply{Text: "You listen carefully."})
		a.Run(action)

		sent := lastNarrationRequest(t, a)
		wantMsgs := prompt.RemoveImages(next.Inspection.Built.Messages)
		if !reflect.DeepEqual(sent.Messages, wantMsgs) {
			t.Fatalf("sent messages differ from Context next prompt:\ngot:  %+v\nwant: %+v", sent.Messages, wantMsgs)
		}
		if sent.MaxTokens != next.Inspection.Built.MaxTokens {
			t.Fatalf("sent MaxTokens = %d, want %d", sent.MaxTokens, next.Inspection.Built.MaxTokens)
		}
	})

	t.Run("when_messages_leave_the_prompt", func(t *testing.T) {
		t.Parallel()
		a := newStoryMemoryApp(t, memShapeNearACut)
		a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}).
			Queue("memory", sceneReply(memFirstEntry))
		a.Run("look")
		waitForMemoryEntry(a, memFirstEntry)

		action := strings.TrimSpace(inputAsLongAsStandIn())
		next, err := a.StoryView.NextNarratorPrompt(t.Context(), a.Game, action)
		if err != nil {
			t.Fatalf("NextNarratorPrompt: %v", err)
		}
		if next.Missing != nil {
			t.Fatalf("unexpected Missing: %+v", next.Missing)
		}
		if next.Inspection.KeptFrom == 0 {
			t.Fatal("expected Messages to leave the prompt (KeptFrom > 0)")
		}
		assertPartsJoinIntoMessages(t, next.Inspection.Built.Parts, next.Inspection.Built.Messages)

		a.Model.Queue("narration", mock.Reply{Text: "The drivers stay put."})
		a.Run(action)

		sent := lastNarrationRequest(t, a)
		wantMsgs := prompt.RemoveImages(next.Inspection.Built.Messages)
		if !reflect.DeepEqual(sent.Messages, wantMsgs) {
			if len(sent.Messages) != len(wantMsgs) {
				t.Fatalf("len(sent.Messages)=%d != len(wantMsgs)=%d", len(sent.Messages), len(wantMsgs))
			}
			for i := range sent.Messages {
				if sent.Messages[i] != wantMsgs[i] {
					t.Fatalf("msg[%d] differs:\nsent: %q\nwant: %q", i, sent.Messages[i], wantMsgs[i])
				}
			}
			t.Fatalf("sent messages differ when Messages leave prompt:\ngot:  %+v\nwant: %+v", sent.Messages, wantMsgs)
		}
		if sent.MaxTokens != next.Inspection.Built.MaxTokens {
			t.Fatalf("sent MaxTokens = %d, want %d", sent.MaxTokens, next.Inspection.Built.MaxTokens)
		}
	})
}

// [docs/specs/context.md] SCENARIO: 2
func TestContextShowsStandInAsYourNextActionAfterNarrationAndOmitsItAfterInput(t *testing.T) {
	t.Parallel()
	a := harness.New(t)

	ctxView, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("Context: %v", err)
	}
	var msgSlice views.ContextSlice
	for _, s := range ctxView.Slices {
		if s.Kind == views.SliceMessages {
			msgSlice = s
		}
	}
	if len(msgSlice.Items) == 0 {
		t.Fatal("expected Messages slice items")
	}
	lastItem := msgSlice.Items[len(msgSlice.Items)-1]
	if lastItem.Name != "your next Action" || lastItem.StatusNote != "Stand-in" {
		t.Fatalf("last Messages item = %+v, want Name=\"your next Action\", StatusNote=\"Stand-in\"", lastItem)
	}
	if lastItem.Tokens < prompt.StandInInputTokens-5 {
		t.Fatalf("stand-in tokens = %d, want ~%d", lastItem.Tokens, prompt.StandInInputTokens)
	}
	if strings.Contains(lastItem.Name, "xxxx") || strings.Contains(lastItem.StatusNote, "xxxx") {
		t.Fatalf("raw stand-in placeholder leaked: %+v", lastItem)
	}
	if len(lastItem.Fields) == 0 {
		t.Fatalf("expected structured fields on Stand-in item: %+v", lastItem)
	}
	for _, f := range lastItem.Fields {
		if strings.Contains(f.Value, "xxxx") {
			t.Fatalf("raw stand-in placeholder leaked in field: %+v", f)
		}
	}

	msgs, err := a.Store.Story(t.Context(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind: story.MessageTypedInput,
			Swipe: story.NewSwipe{
				Text:  "I check the hatch.",
				State: msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State,
			},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	afterInput, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("Context after input: %v", err)
	}
	for _, s := range afterInput.Slices {
		if s.Kind != views.SliceMessages {
			continue
		}
		last := s.Items[len(s.Items)-1]
		if last.Name == "your next Action" || last.StatusNote == "Stand-in" {
			t.Fatalf("unexpected Stand-in after Input: %+v", last)
		}
		if len(last.Fields) == 0 || last.Fields[0].Value != "I check the hatch." {
			t.Fatalf("expected existing Input at end of Messages, got %+v", last)
		}
	}
}

// [docs/specs/context.md] SCENARIO: 3
func TestContextShowsOrderedSlicesCapacityAndCompanionMeters(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeNearACut, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Objectives = []world.Objective{{
			Key:       "inspect_gate",
			Direction: "Inspect the gate before dusk.",
			DoneWhen:  "The gate lock is examined.",
		}}
		w.Lorebook.Entries = append(w.Lorebook.Entries, world.LoreEntry{
			Key: "always_lore", Name: "Tower History", Mode: world.LoadAlwaysOn, Text: "Built long ago.",
		})
	}))
	a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}).
		Queue("memory", sceneReply(memFirstEntry))
	a.Run("look")
	waitForMemoryEntry(a, memFirstEntry)

	v, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("Context: %v", err)
	}
	if !strings.Contains(v.ForecastNotice, "estimates") ||
		!strings.Contains(v.ForecastNotice, "Lore") ||
		!strings.Contains(v.ForecastNotice, "History space") {
		t.Fatalf("unexpected ForecastNotice: %q", v.ForecastNotice)
	}
	wantLabels := []string{
		"Characters & Persona",
		"Lore",
		"Objectives",
		"Story memory",
		"Messages",
		"World & State",
		"Instructions",
	}
	if len(v.Slices) != len(wantLabels) {
		t.Fatalf("slices len = %d, want %d", len(v.Slices), len(wantLabels))
	}
	for i, want := range wantLabels {
		if v.Slices[i].Label != want {
			t.Fatalf("slice[%d].Label = %q, want %q", i, v.Slices[i].Label, want)
		}
		if v.Slices[i].Count == 0 || v.Slices[i].Tokens == 0 {
			t.Fatalf("expected non-empty slice %q, got count=%d tokens=%d", want, v.Slices[i].Count, v.Slices[i].Tokens)
		}
	}
	if v.Window.MaxContextTokens <= 0 || v.Window.UsedTokens <= 0 || v.Window.ReservedForReplyTokens <= 0 || v.Window.FreeTokens <= 0 {
		t.Fatalf("unexpected window capacities: %+v", v.Window)
	}
	if !v.Window.Overflow && v.Window.InputLimitTokens <= v.Window.MaxContextTokens {
		if got := v.Window.UsedTokens + v.Window.FreeTokens + v.Window.ReservedForReplyTokens; got != v.Window.MaxContextTokens {
			t.Fatalf("Used (%d) + Free (%d) + ReservedForReply (%d) = %d, want MaxContext (%d)",
				v.Window.UsedTokens, v.Window.FreeTokens, v.Window.ReservedForReplyTokens, got, v.Window.MaxContextTokens)
		}
	}
	if !v.HistorySpace.Active || v.HistorySpace.BudgetTokens <= 0 ||
		v.HistorySpace.UsedTokens+v.HistorySpace.LeftTokens != v.HistorySpace.BudgetTokens {
		t.Fatalf("unexpected HistorySpace meter: %+v", v.HistorySpace)
	}
	if !v.StoryMemory.Active || v.StoryMemory.BudgetTokens <= 0 ||
		v.StoryMemory.UsedTokens+v.StoryMemory.LeftTokens != v.StoryMemory.BudgetTokens {
		t.Fatalf("unexpected StoryMemory meter: %+v", v.StoryMemory)
	}
}

// [docs/specs/context.md] SCENARIO: 4
func TestContextMarksEngineCardChangesPlayerChangesAndObjectiveMaterial(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeNearACut,
		withAnnScenario("Original Ann scenario."),
		harness.WithSeed(func(s *ports.Shipped) {
			w := &s.Worlds[0]
			w.Lorebook.Entries = append(w.Lorebook.Entries, world.LoreEntry{
				Key:  "obj_material",
				Name: "Gate Blueprint",
				Mode: world.LoadKeyed,
				Keys: []string{"blueprint"},
				Text: "Secret hinge inside the north pillar.",
			})
			w.Objectives = []world.Objective{{
				Key:       "find_hinge",
				Direction: "Find the hidden hinge.",
				DoneWhen:  "The hinge is opened.",
				Material:  []ident.LoreKey{"obj_material"},
			}}
		}),
	)
	a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}).
		Queue("objective_check", mock.Reply{Text: `{"completed":[]}`}).
		Queue("memory", sceneWithChanges([]string{"Ann"}, memFirstEntry,
			scenarioChange("Ann", "Test scenario.", "Ann guards the hinge.", 1)))
	a.Run("look")
	if entries, err := a.Store.MemoryEntries(t.Context(), a.Game); err != nil || len(entries) == 0 {
		t.Fatalf("expected memory entries after look, got %+v (err=%v, status=%s)", entries, err, a.Status())
	}

	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		return tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardPersona,
			Field:      story.FieldSecrets,
			NewText:    "Amy holds the spare key.",
		})
	}); err != nil {
		t.Fatal(err)
	}

	v, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("Context: %v", err)
	}

	byKind := map[views.ContextSliceKind]views.ContextSlice{}
	for _, s := range v.Slices {
		byKind[s.Kind] = s
	}

	var sawAnnCardChange, sawAmyPlayerChange bool
	for _, item := range byKind[views.SliceCharactersAndPersona].Items {
		if item.ID == "ann" {
			if !item.HasCardChange || !strings.Contains(item.StatusNote, "Engine Card change") {
				t.Fatalf("Ann missing card change marker: %+v", item)
			}
			for _, f := range item.Fields {
				if f.Label == "Scenario / Background" && f.CardChange && strings.Contains(f.CardChangeNote, "#1") {
					sawAnnCardChange = true
				}
			}
		}
		if item.ID == "amy" {
			if !item.HasPlayerChange || !strings.Contains(item.StatusNote, "Edited") {
				t.Fatalf("Amy missing player change marker: %+v", item)
			}
			for _, f := range item.Fields {
				if f.Label == "Secrets" && f.PlayerChange && f.Value == "Amy holds the spare key." {
					sawAmyPlayerChange = true
				}
			}
		}
	}
	if !sawAnnCardChange || !sawAmyPlayerChange {
		t.Fatalf("markers missing: annCard=%t amyPlayer=%t", sawAnnCardChange, sawAmyPlayerChange)
	}

	var sawObjMaterial bool
	for _, item := range byKind[views.SliceLore].Items {
		if item.ID == "obj_material" && item.StatusNote == "Loaded by Objective" {
			sawObjMaterial = true
		}
	}
	if !sawObjMaterial {
		t.Fatalf("expected obj_material marked 'Loaded by Objective' in Lore slice: %+v", byKind[views.SliceLore].Items)
	}

	for _, kind := range []views.ContextSliceKind{
		views.SliceObjectives, views.SliceStoryMemory, views.SliceMessages, views.SliceNotes, views.SliceInstructions,
	} {
		if len(byKind[kind].Items) == 0 {
			t.Fatalf("expected items in slice %s", kind)
		}
		for _, item := range byKind[kind].Items {
			if len(item.Fields) == 0 {
				t.Fatalf("expected structured fields on %s item %q", kind, item.Name)
			}
		}
	}
}

// [docs/specs/context.md] SCENARIO: 5
func TestContextNotInPromptListsAllFiveKindsWithReasons(t *testing.T) {
	t.Parallel()
	a := harness.New(t,
		harness.WithConnection(func(c *settings.Connection) {
			c.MaxContextTokens = 2100
			c.MaxHistoryTokens = 400
			c.MaxOutputTokens = 400
		}),
		harness.WithSeed(func(s *ports.Shipped) {
			w := &s.Worlds[0]
			w.Lorebook.Entries = append(w.Lorebook.Entries, world.LoreEntry{
				Key:  "secret_vault",
				Name: "Secret Vault",
				Mode: world.LoadKeyed,
				Keys: []string{"obsidian key"},
				Text: "Hidden under the cistern.",
			})
			w.Lorebook.CharacterModes = append(w.Lorebook.CharacterModes, world.CharacterLoadRule{
				CharacterID: "bob",
				Mode:        world.LoadKeyed,
				Keys:        []string{"Bob"},
			})
			w.Objectives = []world.Objective{
				{Key: "first_step", Direction: "Cross the yard.", DoneWhen: "You reach the door."},
				{Key: "after_start", Direction: "Open the vault.", Needs: []ident.ObjectiveKey{"first_step"}},
			}
		}),
	)

	msgs, err := a.Store.Story(t.Context(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		for i := 0; i < 6; i++ {
			kind := story.MessageTypedInput
			if i%2 == 1 {
				kind = story.MessageNarration
			}
			if _, err := tx.SaveText(story.NewMessage{
				Kind: kind,
				Swipe: story.NewSwipe{
					Text:  strings.Repeat("The rain falls steadily across the stone roof. ", 18),
					State: baseState,
				},
			}); err != nil {
				return err
			}
		}
		allMsgs, err := tx.Story()
		if err != nil {
			return err
		}
		_, err = tx.SaveMemoryEntries(allMsgs[len(allMsgs)-1].ID, 0, []story.NewMemoryEntry{
			{
				FirstMessageID: allMsgs[0].ID,
				LastMessageID:  allMsgs[0].ID,
				StoryTime:      "Day 1, dawn",
				Place:          "Roof",
				TookPart:       []string{"Ann"},
				WhatHappened:   strings.Repeat("A very detailed memory entry that overflows Story memory space. ", 50),
			},
			{
				FirstMessageID: allMsgs[1].ID,
				LastMessageID:  allMsgs[1].ID,
				StoryTime:      "Day 1, morning",
				Place:          "Roof",
				TookPart:       []string{"Ann"},
				WhatHappened:   "Short memory entry.",
			},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	v, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("Context: %v", err)
	}
	if v.Missing != nil {
		t.Fatalf("unexpected Missing: %+v", v.Missing)
	}
	wantKinds := []string{"lore", "characters", "objectives", "uncovered_messages", "dropped_memory"}
	if len(v.NotInPrompt.Groups) != len(wantKinds) {
		t.Fatalf("NotInPrompt groups = %d, want %d", len(v.NotInPrompt.Groups), len(wantKinds))
	}
	for i, kind := range wantKinds {
		g := v.NotInPrompt.Groups[i]
		if g.Kind != kind {
			t.Fatalf("group[%d].Kind = %q, want %q", i, g.Kind, kind)
		}
		if g.Count == 0 || len(g.Items) == 0 {
			t.Fatalf("expected at least 1 excluded item in group %q (total=%d)", kind, v.NotInPrompt.TotalCount)
		}
		for _, item := range g.Items {
			if strings.TrimSpace(item.Reason) == "" {
				t.Fatalf("group %q item %q has empty reason", kind, item.Name)
			}
		}
	}
}

// [docs/specs/context.md] SCENARIO: 6
func TestContextStillOpensOnOverflowAndNamesOversizedPart(t *testing.T) {
	t.Parallel()

	t.Run("oversized_character_card", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t,
			harness.WithConnection(func(c *settings.Connection) {
				c.MaxContextTokens = 2000
				c.MaxHistoryTokens = 800
				c.MaxOutputTokens = 400
			}),
			harness.WithSeed(func(s *ports.Shipped) {
				s.Worlds[0].Characters[0].Description = strings.Repeat("Stone sentinel watching the tower. ", 250)
			}),
		)
		v, err := a.Reader.Context(t.Context(), a.Game, false)
		if err != nil {
			t.Fatalf("Context should still open on overflow, got err: %v", err)
		}
		if !v.Window.Overflow {
			t.Fatalf("expected Window.Overflow == true, got %+v", v.Window)
		}
		if !strings.Contains(v.Window.OverflowLine, "Characters & Persona") {
			t.Fatalf("expected OverflowLine to name Characters & Persona, got %q", v.Window.OverflowLine)
		}
		if len(v.Slices) == 0 || !v.Slices[0].TooLarge {
			t.Fatalf("expected Characters & Persona slice marked TooLarge: %+v", v.Slices)
		}
	})

	t.Run("oversized_system_instructions", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t,
			harness.WithConnection(func(c *settings.Connection) {
				c.MaxContextTokens = 1600
				c.MaxHistoryTokens = 400
				c.MaxOutputTokens = 256
			}),
			harness.WithSeed(func(s *ports.Shipped) {
				for i := range s.Presets {
					if s.Presets[i].ID == "system_default" {
						s.Presets[i].Instructions = strings.Repeat("Follow every rule carefully. ", 300)
					}
				}
			}),
		)
		v, err := a.Reader.Context(t.Context(), a.Game, false)
		if err != nil {
			t.Fatalf("Context should still open on system overflow, got err: %v", err)
		}
		if !v.Window.Overflow {
			t.Fatalf("expected Window.Overflow == true, got %+v", v.Window)
		}
		if !strings.Contains(v.Window.OverflowLine, "Instructions") {
			t.Fatalf("expected OverflowLine to name Instructions, got %q", v.Window.OverflowLine)
		}
	})
}

// [docs/specs/context.md] SCENARIO: 7
func TestContextReadsStoredStateAndShowsBusyNoticeWhileJobRuns(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "Later."})

	v, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("Context while busy: %v", err)
	}
	if !v.IsBusy {
		t.Fatal("expected IsBusy == true while Job is held")
	}
	if !strings.Contains(v.BusyNotice, "Job is running") {
		t.Fatalf("unexpected BusyNotice: %q", v.BusyNotice)
	}
	if len(v.Slices) != 7 {
		t.Fatalf("expected 7 slices from stored state, got %d", len(v.Slices))
	}

	release()
	a.Done()
}

// [docs/specs/context.md] SCENARIO: 8
func TestContextMissingRoomPresetOrConnectionMatchesRealCallFailureLine(t *testing.T) {
	t.Parallel()

	assertEditableCards := func(t *testing.T, v views.ContextView) {
		t.Helper()
		if len(v.Slices) != 1 || v.Slices[0].Kind != views.SliceCharactersAndPersona {
			t.Fatalf("expected only Characters & Persona fallback slice, got %+v", v.Slices)
		}
		var sawAnn, sawAmy bool
		for _, it := range v.Slices[0].Items {
			if it.ID == "ann" && it.EditTargetKind == story.CardCharacter && it.EditTargetID == "ann" {
				sawAnn = true
			}
			if it.EditTargetKind == story.CardPersona {
				sawAmy = true
			}
		}
		if !sawAnn || !sawAmy {
			t.Fatalf("expected editable Ann and Persona items in fallback slice: %+v", v.Slices[0].Items)
		}
	}

	t.Run("missing_room", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.SaveState(func(s *story.SwipeState) {
			s.CurrentRoomID = "lost_room"
		})
		v, err := a.Reader.Context(t.Context(), a.Game, false)
		if err != nil {
			t.Fatalf("Context: %v", err)
		}
		if v.Missing == nil {
			t.Fatal("expected v.Missing != nil for missing room")
		}
		assertEditableCards(t, v)
		a.Run("look")
		want := harness.ReadDisclosure(a.Status()).Line
		if v.Missing.Line != want {
			t.Fatalf("Context missing room line = %q, real call = %q", v.Missing.Line, want)
		}
	})

	t.Run("missing_preset", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithPresetsOfNovel("preset_that_is_gone", "quantifier_default"))
		v, err := a.Reader.Context(t.Context(), a.Game, false)
		if err != nil {
			t.Fatalf("Context: %v", err)
		}
		if v.Missing == nil {
			t.Fatal("expected v.Missing != nil for missing preset")
		}
		assertEditableCards(t, v)
		a.Run("look")
		want := harness.ReadDisclosure(a.Status()).Line
		if v.Missing.Line != want {
			t.Fatalf("Context missing preset line = %q, real call = %q", v.Missing.Line, want)
		}
	})

	t.Run("missing_connection", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Faults.Fail("Settings", ports.ErrMissingSettings)
		v, err := a.Reader.Context(t.Context(), a.Game, false)
		if err != nil {
			t.Fatalf("Context: %v", err)
		}
		if v.Missing == nil {
			t.Fatal("expected v.Missing != nil for missing connection")
		}
		assertEditableCards(t, v)
		a.Run("look")
		want := harness.ReadDisclosure(a.Status()).Line
		if v.Missing.Line != want {
			t.Fatalf("Context missing connection line = %q, real call = %q", v.Missing.Line, want)
		}
	})

	t.Run("missing_world_and_zero_message_have_no_card_edits", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Faults.Fail("World", errtext.ErrNotFound)
		v, err := a.Reader.Context(t.Context(), a.Game, false)
		if err != nil {
			t.Fatalf("Context missing world: %v", err)
		}
		if v.Missing == nil {
			t.Fatal("expected v.Missing != nil for missing world")
		}
		if len(v.Slices) != 0 {
			t.Fatalf("expected no slices when World is missing, got %+v", v.Slices)
		}

		z := harness.New(t)
		z.Faults.Fail("Story", errors.New("the Game has no Message"))
		zv, err := z.Reader.Context(t.Context(), z.Game, false)
		if err != nil {
			t.Fatalf("Context zero-message: %v", err)
		}
		if zv.Missing == nil {
			t.Fatal("expected zv.Missing != nil for zero-message story")
		}
		if len(zv.Slices) != 0 {
			t.Fatalf("expected no slices when Story has no Messages, got %+v", zv.Slices)
		}
	})
}

// [docs/specs/context.md] SCENARIO: 9
func TestScreenContextPartScopesPerTabAndHandlesBusyMissingOverflowAndReadOnlyChrome(t *testing.T) {
	t.Parallel()

	t.Run("per_tab_scoping_standin_busy_and_readonly", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		second, err := a.Games.Create(context.Background(), games.CreateRequest{
			WorldKey: "tower", PersonaKey: "amy", DisplayName: "Tab Two Game",
		})
		if err != nil {
			t.Fatal(err)
		}
		if sw := a.Post("/games/"+fmt.Sprint(a.Game)+"/switch", nil); sw.Code != 200 {
			t.Fatalf("switch back to G1: %d %s", sw.Code, sw.Body)
		}

		release := a.Held("look", mock.Reply{Text: "Held reply."})
		revision, calls := revisionOf(t, a), len(a.Model.Requests())
		rec1 := a.Get("/screen?parts=context", "X-Chronicler-Game", fmt.Sprint(a.Game))
		rec2 := a.Get("/screen?parts=context", "X-Chronicler-Game", fmt.Sprint(second))
		if rec1.Code != 200 || rec2.Code != 200 {
			t.Fatalf("screen context codes = %d, %d", rec1.Code, rec2.Code)
		}
		b1, b2 := rec1.Body.String(), rec2.Body.String()
		if after := revisionOf(t, a); after != revision || len(a.Model.Requests()) != calls {
			t.Errorf("the reads wrote or called a model: revision %d -> %d, calls %d -> %d", revision, after, calls, len(a.Model.Requests()))
		}

		if !strings.Contains(b1, "A Job is running.") || !strings.Contains(b1, "The Tower — 17 May 2026 (1)") {
			t.Fatalf("expected busy notice and G1 name in G1 context: %s", b1)
		}
		if strings.Contains(b2, "A Job is running.") || !strings.Contains(b2, "Tab Two Game") {
			t.Fatalf("expected idle G2 context without G1 busy notice: %s", b2)
		}
		if !strings.Contains(b2, "your next Action") || strings.Contains(b2, "xxxx") {
			t.Fatalf("expected Stand-in as 'your next Action' without raw placeholder: %s", b2)
		}
		for _, want := range []string{
			`data-context-slice="characters"`,
			`data-context-slice="lore"`,
			`data-context-slice="objectives"`,
			`data-context-slice="story_memory"`,
			`data-context-slice="messages"`,
			`data-context-slice="notes"`,
			`data-context-slice="instructions"`,
			`data-context-slice="not-in-prompt"`,
		} {
			if !strings.Contains(b2, want) {
				t.Errorf("missing %s in idle context part:\n%s", want, b2)
			}
		}
		for _, want := range []string{
			`id="context-edit-persona"`,
			`hx-get="/fragment/game/persona"`,
			`id="context-edit-character-ann"`,
			`hx-get="/fragment/game/characters/ann"`,
		} {
			if !strings.Contains(b1, want) || !strings.Contains(b2, want) {
				t.Fatalf("expected Edit button %q in Next prompt Context", want)
			}
		}
		for _, forbidden := range []string{"<input", "<textarea", "<select", ">Save<", ">Cancel<", "Undo Card change"} {
			if strings.Contains(b1, forbidden) || strings.Contains(b2, forbidden) {
				t.Fatalf("found forbidden edit/filter control %q in Context markup", forbidden)
			}
		}

		release()
		a.Done()

		sentRec := a.Get("/screen?parts=context&context_mode=sent", "X-Chronicler-Game", fmt.Sprint(a.Game))
		if sentRec.Code != 200 || strings.Contains(sentRec.Body.String(), "context-item-edit-btn") {
			t.Fatalf("Last prompt sent should not include Edit buttons: %d %s", sentRec.Code, sentRec.Body)
		}
	})

	t.Run("missing_room_preset_connection_lines", func(t *testing.T) {
		t.Parallel()
		assertFallbackCardsHTTP := func(t *testing.T, a *harness.App, body, wantLine string) {
			t.Helper()
			for _, want := range []string{
				wantLine,
				`id="context-missing-failure"`,
				`id="context-edit-persona"`,
				`hx-get="/fragment/game/persona"`,
				`id="context-edit-character-ann"`,
				`hx-get="/fragment/game/characters/ann"`,
			} {
				if !strings.Contains(body, want) {
					t.Fatalf("missing %q in fallback Context HTML:\n%s", want, body)
				}
			}
			if got := a.Get("/fragment/game/persona"); got.Code != 200 {
				t.Fatalf("GET /fragment/game/persona = %d %s", got.Code, got.Body)
			}
			if got := a.Get("/fragment/game/characters/ann"); got.Code != 200 {
				t.Fatalf("GET /fragment/game/characters/ann = %d %s", got.Code, got.Body)
			}
		}

		a := harness.New(t)
		a.SaveState(func(s *story.SwipeState) { s.CurrentRoomID = "lost_room" })
		rec := a.Get("/screen?parts=context")
		a.Run("look")
		want := harness.ReadDisclosure(a.Status()).Line
		if rec.Code != 200 {
			t.Fatalf("missing room screen = %d %s", rec.Code, rec.Body)
		}
		assertFallbackCardsHTTP(t, a, rec.Body.String(), want)

		p := harness.New(t, harness.WithPresetsOfNovel("gone_preset", "quantifier_default"))
		pRec := p.Get("/screen?parts=context")
		p.Run("look")
		pWant := harness.ReadDisclosure(p.Status()).Line
		if pRec.Code != 200 {
			t.Fatalf("missing preset screen = %d %s", pRec.Code, pRec.Body)
		}
		assertFallbackCardsHTTP(t, p, pRec.Body.String(), pWant)

		c := harness.New(t)
		c.Faults.Fail("Settings", ports.ErrMissingSettings)
		cRec := c.Get("/screen?parts=context")
		c.Run("look")
		cWant := harness.ReadDisclosure(c.Status()).Line
		if cRec.Code != 200 {
			t.Fatalf("missing connection screen = %d %s", cRec.Code, cRec.Body)
		}
		assertFallbackCardsHTTP(t, c, cRec.Body.String(), cWant)

		mw := harness.New(t)
		mw.Faults.Fail("World", errtext.ErrNotFound)
		mwRec := mw.Get("/screen?parts=context")
		if mwRec.Code != 200 || !strings.Contains(mwRec.Body.String(), `id="context-missing-failure"`) || strings.Contains(mwRec.Body.String(), "context-item-edit-btn") {
			t.Fatalf("missing world screen should render failure without edit buttons: %d %s", mwRec.Code, mwRec.Body)
		}

		zm := harness.New(t)
		zm.Faults.Fail("Story", errors.New("the Game has no Message"))
		zmRec := zm.Get("/screen?parts=context")
		if zmRec.Code != 200 || !strings.Contains(zmRec.Body.String(), `id="context-missing-failure"`) || strings.Contains(zmRec.Body.String(), "context-item-edit-btn") {
			t.Fatalf("zero-message screen should render failure without edit buttons: %d %s", zmRec.Code, zmRec.Body)
		}
	})

	t.Run("overflow_still_opens_and_names_oversized_slice", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t,
			harness.WithConnection(func(c *settings.Connection) {
				c.MaxContextTokens = 2000
				c.MaxHistoryTokens = 800
				c.MaxOutputTokens = 400
			}),
			harness.WithSeed(func(s *ports.Shipped) {
				s.Worlds[0].Characters[0].Description = strings.Repeat("Stone sentinel watching the tower. ", 250)
			}),
		)
		rec := a.Get("/screen?parts=context")
		if rec.Code != 200 {
			t.Fatalf("overflow screen code = %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `id="context-overflow-notice"`) || !strings.Contains(body, "Characters &amp; Persona") {
			t.Fatalf("expected overflow notice naming Characters & Persona, got:\n%s", body)
		}
	})
}

// [docs/specs/context.md] SCENARIO: 10
func TestContextWithNoConnectionShowsNoConnectionLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.DefaultSettings.Connections = nil
		s.DefaultSettings.Slots = settings.ConnectionSlots{}
	}))
	rec := a.Get("/screen?parts=context", "X-Chronicler-Game", fmt.Sprint(a.Game))
	if rec.Code != 200 {
		t.Fatalf("screen context with no Connection = %d: %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	if !strings.Contains(body, failure.LineNoConnection) {
		t.Fatalf("Context lacks %q:\n%s", failure.LineNoConnection, body)
	}
	if strings.Contains(body, "The data for this request is missing: the settings.") {
		t.Fatalf("Context still shows the missing-settings line:\n%s", body)
	}
}
