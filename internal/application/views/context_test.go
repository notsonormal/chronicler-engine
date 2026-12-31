package views_test

import (
	"context"
	"fmt"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func TestContextWindowReservedForReplyMatchesInputLimitAndSumsToMaxContext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	for _, maxOutput := range []int{0, 500} {
		t.Run(fmt.Sprintf("max_output_%d", maxOutput), func(t *testing.T) {
			t.Parallel()
			store, err := memstore.Open(ports.Options{Shipped: memstore.SampleShipped(), Clock: clock{}.Now})
			memstore.WantOK(t, "Open", err)
			id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
			memstore.WantOK(t, "Create", err)

			cfg, err := store.Settings(ctx)
			memstore.WantOK(t, "Settings", err)
			cfg.Connections[0].MaxContextTokens = 4096
			cfg.Connections[0].MaxHistoryTokens = 1024
			cfg.Connections[0].MaxOutputTokens = maxOutput
			memstore.WantOK(t, "SaveSettings", store.SaveSettings(ctx, cfg))

			steps := jobsteps.New(store, nil, clock{}, nil, nil)
			eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
				id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
			}}
			reader := views.NewReader(store, catalogue.NewWorlds(store), eng).WithNextPrompt(steps)

			v, err := reader.Context(ctx, id, false)
			memstore.WantOK(t, "Context", err)
			if v.Window.Overflow {
				t.Fatalf("unexpected overflow: %+v", v.Window)
			}
			wantReserved := max(v.Window.MaxContextTokens-v.Window.InputLimitTokens, 0)
			if v.Window.ReservedForReplyTokens != wantReserved {
				t.Fatalf("ReservedForReplyTokens = %d, want %d (window=%+v)", v.Window.ReservedForReplyTokens, wantReserved, v.Window)
			}
			if got := v.Window.UsedTokens + v.Window.FreeTokens + v.Window.ReservedForReplyTokens; got != v.Window.MaxContextTokens {
				t.Fatalf("Used (%d) + Free (%d) + ReservedForReply (%d) = %d, want MaxContext (%d)",
					v.Window.UsedTokens, v.Window.FreeTokens, v.Window.ReservedForReplyTokens, got, v.Window.MaxContextTokens)
			}
		})
	}
}

func TestContextAlignsMessageOrdinalsAcrossGappedMessageIDs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	shipped := memstore.SampleShipped()
	shipped.Characters[0].Scenario = "Test scenario."
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	memstore.WantOK(t, "Open", err)
	svc := games.New(store, clock{}, nil, nil)

	// Create a filler game first and interleave saves so g2 has large, gapped MessageIDs.
	g1, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy", DisplayName: "Filler"})
	memstore.WantOK(t, "Create g1", err)
	addFiller := func(n int) {
		memstore.WantOK(t, "filler", store.Update(ctx, g1, func(tx ports.GameTx) error {
			var msgs []story.NewMessage
			for range n {
				msgs = append(msgs, story.NewMessage{
					Kind:  story.MessageNarration,
					Swipe: story.NewSwipe{Text: "filler", State: story.SwipeState{CurrentRoomID: "roof"}},
				})
			}
			_, e := tx.SaveText(msgs...)
			return e
		}))
	}
	addFiller(8)

	g2, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy", DisplayName: "Target"})
	memstore.WantOK(t, "Create g2", err)

	addFiller(14)
	var id2, id3, id4, id5 ident.MessageID
	appendG2 := func(kind story.MessageKind, text string) ident.MessageID {
		var out ident.MessageID
		memstore.WantOK(t, "append g2", store.Update(ctx, g2, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{
				Kind:  kind,
				Swipe: story.NewSwipe{Text: text, State: story.SwipeState{CurrentRoomID: "roof"}},
			})
			if e != nil {
				return e
			}
			out = ids[0]
			return nil
		}))
		return out
	}
	id2 = appendG2(story.MessageTypedInput, "Step 2: "+strings.Repeat("stone ", 140))
	addFiller(14)
	id3 = appendG2(story.MessageNarration, "Step 3: "+strings.Repeat("wind ", 140))
	addFiller(5)
	id4 = appendG2(story.MessageNarration, "Step 4: "+strings.Repeat("rain ", 140))
	addFiller(5)
	id5 = appendG2(story.MessageNarration, "Step 5: recent line.")

	storyMsgs, err := store.Story(ctx, g2)
	memstore.WantOK(t, "Story g2", err)
	id1 := storyMsgs[0].ID
	if id1 < 10 || id2-id1 < 10 || id3-id2 < 10 {
		t.Fatalf("expected gapped IDs, got [%d, %d, %d, %d, %d]", id1, id2, id3, id4, id5)
	}

	cfg, err := store.Settings(ctx)
	memstore.WantOK(t, "Settings", err)
	cfg.Connections[0].MaxContextTokens = 4096
	cfg.Connections[0].MaxHistoryTokens = 550
	cfg.Connections[0].MaxOutputTokens = 200
	memstore.WantOK(t, "SaveSettings", store.SaveSettings(ctx, cfg))

	// Save a dropped older single-message memory entry (#1), a kept memory entry (#2),
	// and a CardChange owned by and sourced from message ordinal 2 (raw id2) while leaving id3 uncovered.
	memstore.WantOK(t, "seed memory and card change", store.Update(ctx, g2, func(tx ports.GameTx) error {
		if _, e := tx.SaveMemoryEntries(id2, 0, []story.NewMemoryEntry{
			{
				FirstMessageID: id1,
				LastMessageID:  id1,
				StoryTime:      "Dawn",
				Place:          "Roof",
				TookPart:       []string{"Ann"},
				WhatHappened:   strings.Repeat("Very long memory entry that overflows memory space. ", 50),
			},
			{
				FirstMessageID: id2,
				LastMessageID:  id2,
				StoryTime:      "Morning",
				Place:          "Roof",
				TookPart:       []string{"Ann"},
				WhatHappened:   "Second message memory entry.",
			},
		}); e != nil {
			return e
		}
		_, e := tx.SaveCardChanges(id2, 0, []story.NewCardChange{{
			SourceMessageID: id2,
			TargetKind:      story.CardCharacter,
			TargetID:        "ann",
			TargetName:      "Ann",
			Field:           story.FieldScenario,
			ReplacedText:    "Test scenario.",
			NewText:         "Ann watches from the parapet.",
		}})
		return e
	}))

	steps := jobsteps.New(store, nil, clock{}, nil, nil)
	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		g2: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store), eng).WithNextPrompt(steps).WithHistorySpace(steps)

	hist, err := reader.StoryHistory(ctx, g2, 1)
	memstore.WantOK(t, "StoryHistory", err)
	if len(hist.Entries) != 5 || hist.Entries[1].Index != 2 || hist.Entries[1].ID != id2 {
		t.Fatalf("unexpected StoryHistory entries: %+v", hist.Entries)
	}

	v, err := reader.Context(ctx, g2, false)
	memstore.WantOK(t, "Context", err)

	sliceByKind := make(map[views.ContextSliceKind]views.ContextSlice, len(v.Slices))
	for _, s := range v.Slices {
		sliceByKind[s.Kind] = s
	}

	// 1. CardChange source note uses 1-based ordinal #2 rather than raw id2.
	var sawCardChange bool
	for _, it := range sliceByKind[views.SliceCharactersAndPersona].Items {
		if it.ID == "ann" {
			for _, f := range it.Fields {
				if f.CardChange {
					wantNote := "Engine Card change (from Message #2)"
					if f.CardChangeNote != wantNote {
						t.Fatalf("CardChangeNote = %q, want %q", f.CardChangeNote, wantNote)
					}
					sawCardChange = true
				}
			}
		}
	}
	if !sawCardChange {
		t.Fatal("expected CardChange field on Ann")
	}

	// 2. Story memory: Opening uses #1 (with stable raw ID), Memory entry uses #2 (single message).
	var sawOpening, sawMem bool
	for _, it := range sliceByKind[views.SliceStoryMemory].Items {
		if it.Kind == string(prompt.PartOpening) {
			sawOpening = true
			if it.ID != strconv.FormatInt(int64(id1), 10) {
				t.Fatalf("Opening ID = %q, want raw ID %d", it.ID, id1)
			}
			if it.Name != "Opening Narration (#1)" {
				t.Fatalf("Opening Name = %q, want %q", it.Name, "Opening Narration (#1)")
			}
			if it.Fields[0].Value != "#1" {
				t.Fatalf("Opening Message field = %q, want #1", it.Fields[0].Value)
			}
		}
		if it.Kind == string(prompt.PartMemoryEntry) {
			sawMem = true
			if it.Name != "Messages #2" {
				t.Fatalf("Memory Name = %q, want %q", it.Name, "Messages #2")
			}
			if it.Fields[0].Value != "#2" {
				t.Fatalf("Memory range field = %q, want #2", it.Fields[0].Value)
			}
		}
	}
	if !sawOpening || !sawMem {
		t.Fatalf("missing Story memory items: opening=%t mem=%t (items=%+v)", sawOpening, sawMem, sliceByKind[views.SliceStoryMemory].Items)
	}

	// 3. Kept Messages use 1-based ordinal while keeping raw MessageID in Item.ID.
	var sawKept5 bool
	for _, it := range sliceByKind[views.SliceMessages].Items {
		if it.ID == strconv.FormatInt(int64(id5), 10) {
			sawKept5 = true
			if it.Name != "Narration (#5)" {
				t.Fatalf("kept message 5 Name = %q, want %q", it.Name, "Narration (#5)")
			}
		}
	}
	if !sawKept5 {
		t.Fatalf("expected kept message ID %d in Messages slice: %+v", id5, sliceByKind[views.SliceMessages].Items)
	}

	// 4. NotInPrompt uncovered messages and dropped memory entries use 1-based ordinals.
	groupsByKind := make(map[string]views.ContextExcludedGroup, len(v.NotInPrompt.Groups))
	for _, g := range v.NotInPrompt.Groups {
		groupsByKind[g.Kind] = g
	}
	uncovered := groupsByKind["uncovered_messages"].Items
	if len(uncovered) == 0 {
		t.Fatal("expected uncovered messages in NotInPrompt")
	}
	var sawUncovered3 bool
	for _, it := range uncovered {
		if it.ID == strconv.FormatInt(int64(id3), 10) {
			sawUncovered3 = true
			if it.Name != "Message #3 (Narration)" {
				t.Fatalf("uncovered 3 Name = %q, want %q", it.Name, "Message #3 (Narration)")
			}
		}
	}
	if !sawUncovered3 {
		t.Fatalf("expected uncovered message %d in %+v", id3, uncovered)
	}

	droppedMem := groupsByKind["dropped_memory"].Items
	if len(droppedMem) == 0 {
		t.Fatal("expected dropped memory entry in NotInPrompt")
	}
	if droppedMem[0].Name != "Memory entry #1" || droppedMem[0].Fields[0].Value != "#1" {
		t.Fatalf("dropped memory item = %+v, want Memory entry #1 / #1", droppedMem[0])
	}
}

func TestContextDisplaysObjectiveNamesAndJoinedSkippedReasons(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	shipped := memstore.SampleShipped()
	shipped.Worlds[0].Objectives = []world.Objective{
		{Key: "reach_courtyard", Name: "Reach the Courtyard", Direction: "Cross the yard.", DoneWhen: "At the gate."},
		{Key: "unlock_gate", Direction: "Unlock the iron gate.", DoneWhen: "Gate opens.", Needs: []ident.ObjectiveKey{"reach_courtyard"}},
	}
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	memstore.WantOK(t, "Open", err)
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	memstore.WantOK(t, "Create", err)

	steps := jobsteps.New(store, nil, clock{}, nil, nil)
	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store), eng).WithNextPrompt(steps)

	// Mark reach_courtyard and unlock_gate done so Join detects the newly-added sibling
	// inspect_lantern as skipped rather than waiting.
	msgs, err := store.Story(ctx, id)
	memstore.WantOK(t, "Story", err)
	baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State
	doneAt := msgs[0].ID
	baseState.Objectives = story.ObjectiveProgress{
		"reach_courtyard": {Status: story.ObjectiveDone, EndedAt: &doneAt},
		"unlock_gate":     {Status: story.ObjectiveDone, StartedAt: &doneAt, EndedAt: &doneAt},
		"seal_tower":      {Status: story.ObjectiveCurrent, StartedAt: &doneAt},
	}
	memstore.WantOK(t, "SaveText", store.Update(ctx, id, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Inside the gate.", State: baseState},
		})
		return e
	}))

	memstore.WantOK(t, "UpdateWorld", store.UpdateWorld(ctx, "tower", func(w *world.World) error {
		w.Objectives = []world.Objective{
			{Key: "reach_courtyard", Name: "Reach the Courtyard", Direction: "Cross the yard.", DoneWhen: "At the gate."},
			{Key: "unlock_gate", Direction: "Unlock the iron gate.", DoneWhen: "Gate opens.", Needs: []ident.ObjectiveKey{"reach_courtyard"}},
			{Key: "inspect_lantern", Name: "Inspect the Lantern", Direction: "Check the gate lantern.", Needs: []ident.ObjectiveKey{"reach_courtyard"}},
			{Key: "seal_tower", Direction: "Seal the tower.", Needs: []ident.ObjectiveKey{"unlock_gate"}},
			{Key: "ring_bell", Name: "Ring the Bell", Direction: "Ring the tower bell.", Needs: []ident.ObjectiveKey{"seal_tower"}},
		}
		return nil
	}))

	v, err := reader.Context(ctx, id, false)
	memstore.WantOK(t, "Context", err)

	var objNames []string
	for _, s := range v.Slices {
		if s.Kind == views.SliceObjectives {
			for _, it := range s.Items {
				objNames = append(objNames, it.Name)
			}
		}
	}
	if len(objNames) == 0 || objNames[0] != "Reach the Courtyard (ended)" {
		t.Fatalf("SliceObjectives Names = %v, want Reach the Courtyard (ended) and Seal tower", objNames)
	}
	var sawSealTower bool
	for _, name := range objNames {
		if name == "Seal tower" {
			sawSealTower = true
		}
	}
	if !sawSealTower {
		t.Fatalf("SliceObjectives Names = %v, missing Seal tower", objNames)
	}

	var excluded []views.ContextExcludedItem
	for _, g := range v.NotInPrompt.Groups {
		if g.Kind == "objectives" {
			excluded = g.Items
		}
	}
	if len(excluded) != 2 {
		t.Fatalf("excluded objectives = %+v, want 2 (inspect_lantern skipped, ring_bell waiting)", excluded)
	}
	if excluded[0].Name != "Inspect the Lantern" {
		t.Fatalf("skipped item Name = %q, want %q", excluded[0].Name, "Inspect the Lantern")
	}
	if !strings.Contains(strings.ToLower(excluded[0].Reason), "skipped") || strings.Contains(excluded[0].Reason, "Has not started yet") {
		t.Fatalf("skipped item Reason = %q, want skipped reason", excluded[0].Reason)
	}
	if excluded[1].Name != "Ring the Bell" {
		t.Fatalf("waiting item Name = %q, want %q", excluded[1].Name, "Ring the Bell")
	}
	wantWaitReason := "Waiting for needed Objectives to finish: Seal tower"
	if excluded[1].Reason != wantWaitReason {
		t.Fatalf("waiting item Reason = %q, want %q", excluded[1].Reason, wantWaitReason)
	}
}

type stubNextPrompt struct {
	next prompt.NextNarrator
}

func (s stubNextPrompt) NextNarratorPrompt(context.Context, ident.GameID, string) (prompt.NextNarrator, error) {
	return s.next, nil
}

func TestContextMissingWorldOrZeroMessageGameFallsBackWithoutCards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("missing_world", func(t *testing.T) {
		t.Parallel()
		reader := views.NewReader(nil, nil, nil).WithNextPrompt(stubNextPrompt{
			next: prompt.NextNarrator{
				GameID:          1,
				GameDisplayName: "Broken Game",
				Missing:         &failure.Failure{Line: "Cannot read the World."},
			},
		})
		v, err := reader.Context(ctx, 1, false)
		memstore.WantOK(t, "Context", err)
		if v.Missing == nil || !strings.Contains(v.Missing.Line, "World") {
			t.Fatalf("Missing = %+v, want world missing line", v.Missing)
		}
		if len(v.Slices) != 0 {
			t.Fatalf("expected zero slices when World is missing, got %+v", v.Slices)
		}
	})

	t.Run("partial_world_without_keys_emits_no_broken_edit_links", func(t *testing.T) {
		t.Parallel()
		reader := views.NewReader(nil, nil, nil).WithNextPrompt(stubNextPrompt{
			next: prompt.NextNarrator{
				GameID:          1,
				GameDisplayName: "Partial Game",
				Missing:         &failure.Failure{Line: "Cannot read the start state."},
				Narration: prompt.Narration{
					World: world.World{
						Characters: []world.Character{{ID: "ann", CardSheet: world.CardSheet{Name: "Ann"}}},
					},
				},
			},
		})
		v, err := reader.Context(ctx, 1, false)
		memstore.WantOK(t, "Context", err)
		if len(v.Slices) != 0 {
			t.Fatalf("expected no slices when World/Persona keys are missing, got %+v", v.Slices)
		}
	})
}
