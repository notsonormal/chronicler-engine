package views_test

import (
	"context"
	"fmt"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestContextWindowReservedForReplyMatchesInputLimitAndSumsToMaxContext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	for _, maxOutput := range []int{0, 500} {
		t.Run(fmt.Sprintf("max_output_%d", maxOutput), func(t *testing.T) {
			t.Parallel()
			store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: clock{}.Now})
			storetest.WantOK(t, "Open", err)
			id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
			storetest.WantOK(t, "Create", err)

			cfg, err := store.Settings(ctx)
			storetest.WantOK(t, "Settings", err)
			cfg.Connections[0].MaxContextTokens = 4096
			cfg.Connections[0].MaxHistoryTokens = 1024
			cfg.Connections[0].MaxOutputTokens = maxOutput
			storetest.WantOK(t, "SaveSettings", store.SaveSettings(ctx, cfg))

			eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
				id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
			}}
			reader := views.NewReader(store, catalogue.NewWorlds(store), eng)

			v, err := reader.Context(ctx, id, false)
			storetest.WantOK(t, "Context", err)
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

	shipped := storetest.SampleShipped()
	shipped.Characters[0].Scenario = "Test scenario."
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	storetest.WantOK(t, "Open", err)
	svc := games.New(store, clock{}, nil, nil)

	g1, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy", DisplayName: "Filler"})
	storetest.WantOK(t, "Create g1", err)
	addFiller := func(n int) {
		storetest.WantOK(t, "filler", store.Update(ctx, g1, func(tx ports.GameTx) error {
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
	storetest.WantOK(t, "Create g2", err)

	addFiller(14)
	var id2, id3, id4, id5 ident.MessageID
	appendG2 := func(kind story.MessageKind, text string) ident.MessageID {
		var out ident.MessageID
		storetest.WantOK(t, "append g2", store.Update(ctx, g2, func(tx ports.GameTx) error {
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
	storetest.WantOK(t, "Story g2", err)
	id1 := storyMsgs[0].ID
	if id1 < 10 || id2-id1 < 10 || id3-id2 < 10 {
		t.Fatalf("expected gapped IDs, got [%d, %d, %d, %d, %d]", id1, id2, id3, id4, id5)
	}

	cfg, err := store.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	cfg.Connections[0].MaxContextTokens = 4096
	cfg.Connections[0].MaxHistoryTokens = 550
	cfg.Connections[0].MaxOutputTokens = 200
	storetest.WantOK(t, "SaveSettings", store.SaveSettings(ctx, cfg))

	storetest.WantOK(t, "seed memory and card change", store.Update(ctx, g2, func(tx ports.GameTx) error {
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

	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		g2: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store), eng)

	hist, err := reader.StoryHistory(ctx, g2, 1)
	storetest.WantOK(t, "StoryHistory", err)
	if len(hist.Entries) != 5 || hist.Entries[1].Index != 2 || hist.Entries[1].ID != id2 {
		t.Fatalf("unexpected StoryHistory entries: %+v", hist.Entries)
	}

	v, err := reader.Context(ctx, g2, false)
	storetest.WantOK(t, "Context", err)

	sliceByKind := sliceByKindMap(v.Slices)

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
			wantText := storyMsgs[2].Swipes[storyMsgs[2].ActiveSwipeIndex].Text
			if len(it.Fields) == 0 || it.Fields[0].Value != wantText {
				t.Fatalf("uncovered 3 Text = %+v, want %q", it.Fields, wantText)
			}
			if wantTok := prompt.MessageTokens(wantText); it.Tokens != wantTok {
				t.Fatalf("uncovered 3 Tokens = %d, want %d", it.Tokens, wantTok)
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

	shipped := storetest.SampleShipped()
	shipped.Worlds[0].Objectives = []world.Objective{
		{Key: "reach_courtyard", Name: "Reach the Courtyard", Direction: "Cross the yard.", DoneWhen: "At the gate."},
		{Key: "unlock_gate", Direction: "Unlock the iron gate.", DoneWhen: "Gate opens.", Needs: []ident.ObjectiveKey{"reach_courtyard"}},
	}
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	storetest.WantOK(t, "Open", err)
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	storetest.WantOK(t, "Create", err)

	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store), eng)

	msgs, err := store.Story(ctx, id)
	storetest.WantOK(t, "Story", err)
	baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State
	doneAt := msgs[0].ID
	baseState.Objectives = story.ObjectiveProgress{
		"reach_courtyard": {Status: story.ObjectiveDone, EndedAt: &doneAt},
		"unlock_gate":     {Status: story.ObjectiveDone, StartedAt: &doneAt, EndedAt: &doneAt},
		"seal_tower":      {Status: story.ObjectiveCurrent, StartedAt: &doneAt},
	}
	storetest.WantOK(t, "SaveText", store.Update(ctx, id, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Inside the gate.", State: baseState},
		})
		return e
	}))

	storetest.WantOK(t, "UpdateWorld", store.UpdateWorld(ctx, "tower", storetest.OnWorld(func(w *world.World) error {
		w.Objectives = []world.Objective{
			{Key: "reach_courtyard", Name: "Reach the Courtyard", Direction: "Cross the yard.", DoneWhen: "At the gate."},
			{Key: "unlock_gate", Direction: "Unlock the iron gate.", DoneWhen: "Gate opens.", Needs: []ident.ObjectiveKey{"reach_courtyard"}},
			{Key: "inspect_lantern", Name: "Inspect the Lantern", Direction: "Check the gate lantern.", Needs: []ident.ObjectiveKey{"reach_courtyard"}},
			{Key: "seal_tower", Direction: "Seal the tower.", Needs: []ident.ObjectiveKey{"unlock_gate"}},
			{Key: "ring_bell", Name: "Ring the Bell", Direction: "Ring the tower bell.", Needs: []ident.ObjectiveKey{"seal_tower"}},
		}
		return nil
	})))

	v, err := reader.Context(ctx, id, false)
	storetest.WantOK(t, "Context", err)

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

type stubStoryView struct {
	next storyview.NextNarrator
}

func (s stubStoryView) NextNarratorPrompt(context.Context, ident.GameID, string) (storyview.NextNarrator, error) {
	return s.next, nil
}

func (s stubStoryView) HistoryStartMessageID(context.Context, ident.GameID) (*ident.MessageID, error) {
	return nil, nil
}

func TestContextMissingWorldOrZeroMessageGameFallsBackWithoutCards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("missing_world", func(t *testing.T) {
		t.Parallel()
		reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
			next: storyview.NextNarrator{
				GameID:          1,
				GameDisplayName: "Broken Game",
				Missing:         &failure.Failure{Line: "Cannot read the World."},
			},
		}})
		v, err := reader.Context(ctx, 1, false)
		storetest.WantOK(t, "Context", err)
		if v.Missing == nil || !strings.Contains(v.Missing.Line, "World") {
			t.Fatalf("Missing = %+v, want world missing line", v.Missing)
		}
		if len(v.Slices) != 0 {
			t.Fatalf("expected zero slices when World is missing, got %+v", v.Slices)
		}
	})

	t.Run("partial_world_without_keys_emits_no_broken_edit_links", func(t *testing.T) {
		t.Parallel()
		reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
			next: storyview.NextNarrator{
				GameID:          1,
				GameDisplayName: "Partial Game",
				Missing:         &failure.Failure{Line: "Cannot read the start state."},
				Narration: prompt.Narration{
					World: world.World{
						Characters: []world.Character{{ID: "ann", CardSheet: world.CardSheet{Name: "Ann"}}},
					},
				},
			},
		}})
		v, err := reader.Context(ctx, 1, false)
		storetest.WantOK(t, "Context", err)
		if len(v.Slices) != 0 {
			t.Fatalf("expected no slices when World/Persona keys are missing, got %+v", v.Slices)
		}
	})

	t.Run("world_key_without_persona_key_returns_nil_slices", func(t *testing.T) {
		t.Parallel()
		reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
			next: storyview.NextNarrator{
				GameID:  1,
				Missing: &failure.Failure{Line: "Missing persona."},
				Narration: prompt.Narration{
					World: world.World{WorldMeta: world.WorldMeta{Key: "w"}},
				},
			},
		}})
		v, err := reader.Context(ctx, 1, false)
		storetest.WantOK(t, "Context", err)
		if len(v.Slices) != 0 {
			t.Fatalf("expected nil slices when Persona.Key is empty, got %+v", v.Slices)
		}
	})

	t.Run("world_and_persona_with_zero_characters_and_relationship_without_visible_filter", func(t *testing.T) {
		t.Parallel()
		reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
			next: storyview.NextNarrator{
				GameID:  1,
				Missing: &failure.Failure{Line: "Cannot read start state."},
				Narration: prompt.Narration{
					World: world.World{
						WorldMeta:  world.WorldMeta{Key: "w"},
						Characters: []world.Character{{ID: "bob", CardSheet: world.CardSheet{Name: "Bob"}}},
					},
					Persona: world.Persona{Key: "amy", CardSheet: world.CardSheet{Name: "Amy"}},
				},
				Inspection: prompt.Inspection{
					Overlaid: story.OverlaidCards{
						PersonaMeta: story.CardOverlayMetadata{
							TargetKind: story.CardPersona,
							Name:       "Amy",
							Relationships: []story.CardFieldState{{
								Field:            story.FieldRelationship,
								PartnerKind:      story.CardCharacter,
								PartnerID:        "bob",
								PartnerName:      "Bob",
								EffectiveHasLine: true,
								EffectiveText:    "Allies.",
							}},
						},
					},
				},
			},
		}})
		v, err := reader.Context(ctx, 1, false)
		storetest.WantOK(t, "Context", err)
		if len(v.Slices) != 1 || v.Slices[0].Count != 1 || v.Slices[0].Items[0].EditTargetKind != story.CardPersona {
			t.Fatalf("missing card slices = %+v", v.Slices)
		}
		if len(v.Slices[0].Items[0].Fields) != 1 || v.Slices[0].Items[0].Fields[0].Label != "Relationship: Bob" {
			t.Fatalf("persona fields when visible==nil = %+v", v.Slices[0].Items[0].Fields)
		}
	})

	t.Run("missing_cards_keep_character_relationship_when_visible_is_nil", func(t *testing.T) {
		t.Parallel()
		reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
			next: storyview.NextNarrator{
				GameID:  1,
				Missing: &failure.Failure{Line: "Cannot read start state."},
				Narration: prompt.Narration{
					World: world.World{
						WorldMeta: world.WorldMeta{Key: "w"},
						Characters: []world.Character{
							{ID: "ann", CardSheet: world.CardSheet{Name: "Ann"}},
							{ID: "bob", CardSheet: world.CardSheet{Name: "Bob"}},
						},
					},
					Persona: world.Persona{Key: "amy", CardSheet: world.CardSheet{Name: "Amy"}},
				},
				Inspection: prompt.Inspection{
					Overlaid: story.OverlaidCards{
						PersonaMeta: story.CardOverlayMetadata{TargetKind: story.CardPersona, Name: "Amy"},
						CharacterMeta: []story.CardOverlayMetadata{{
							TargetKind: story.CardCharacter,
							TargetID:   "ann",
							Name:       "Ann",
							Relationships: []story.CardFieldState{{
								Field:            story.FieldRelationship,
								PartnerKind:      story.CardCharacter,
								PartnerID:        "bob",
								PartnerName:      "Bob",
								EffectiveHasLine: true,
								EffectiveText:    "Friends.",
							}},
						}},
					},
				},
			},
		}})
		v, err := reader.Context(ctx, 1, false)
		storetest.WantOK(t, "Context", err)
		charFields := v.Slices[0].Items[0].Fields
		if len(charFields) != 1 || charFields[0].Label != "Relationship: Bob" {
			t.Fatalf("char fields when visible==nil = %+v", charFields)
		}
	})
}

func sliceByKindMap(slices []views.ContextSlice) map[views.ContextSliceKind]views.ContextSlice {
	out := make(map[views.ContextSliceKind]views.ContextSlice, len(slices))
	for _, s := range slices {
		out[s.Kind] = s
	}
	return out
}

func TestContextSlicesAndWindowOverflowBoundaries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("accumulates_slice_counts_tokens_and_memory_active", func(t *testing.T) {
		t.Parallel()
		p1 := prompt.Part{Kind: prompt.PartPresetRole, Text: strings.Repeat("a", 20)}
		p2 := prompt.Part{Kind: prompt.PartPresetInstructions, Text: strings.Repeat("b", 40)}

		for _, memSpace := range []int{0, 100} {
			reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
				next: storyview.NextNarrator{
					GameID: 1,
					Inspection: prompt.Inspection{
						Built:       prompt.Built{Parts: []prompt.Part{p1, p2}},
						Budget:      prompt.Budget{MaxContext: 500},
						InputLimit:  400,
						MemorySpace: memSpace,
					},
				},
			}})
			v, err := reader.Context(ctx, 1, false)
			storetest.WantOK(t, "Context", err)
			if got, want := v.StoryMemory.Active, memSpace > 0; got != want {
				t.Fatalf("MemorySpace=%d StoryMemory.Active = %t, want %t", memSpace, got, want)
			}
			inst := sliceByKindMap(v.Slices)[views.SliceInstructions]
			wantTok := prompt.EstimateTokens(p1.Text) + prompt.EstimateTokens(p2.Text)
			if inst.Count != 2 || inst.Tokens != wantTok {
				t.Fatalf("SliceInstructions = (Count:%d, Tokens:%d), want (2, %d)", inst.Count, inst.Tokens, wantTok)
			}
		}
	})

	// Build texts whose EstimateTokens match exact target values (4 runes/token).
	tokText := func(tokens int) string {
		if tokens <= 0 {
			return ""
		}
		return strings.Repeat("a", tokens*4)
	}

	overflowCases := []struct {
		name           string
		insp           prompt.Inspection
		wantByTokens   int
		wantTooLarge   []views.ContextSliceKind
		wantEmptyParts bool
	}{
		{
			name: "system_overflow_marks_only_instructions",
			insp: prompt.Inspection{
				Built: prompt.Built{Parts: []prompt.Part{
					{Kind: prompt.PartPresetRole, Text: tokText(30)},
					{Kind: prompt.PartMessage, Item: "1", Text: tokText(20)},
				}},
				InputLimit:     1000,
				PromptTokens:   50,
				SystemOverflow: true,
				Overflow:       &prompt.OverflowError{Requested: 1200, Max: 1000},
			},
			wantByTokens: 200,
			wantTooLarge: []views.ContextSliceKind{views.SliceInstructions},
		},
		{
			name: "overflow_with_no_oversized_slices_uses_generic_line",
			insp: prompt.Inspection{
				Built: prompt.Built{Parts: []prompt.Part{
					{Kind: prompt.PartMessage, Item: "1", Text: tokText(100)},
				}},
				InputLimit:   100,
				PromptTokens: 100,
				Overflow:     &prompt.OverflowError{Requested: 110, Max: 100},
			},
			wantByTokens:   10,
			wantEmptyParts: true,
		},
		{
			name: "single_slice_over_limit_skips_greedy_fallback",
			insp: prompt.Inspection{
				Built: prompt.Built{Parts: []prompt.Part{
					{Kind: prompt.PartMessage, Item: "1", Text: tokText(110)},
					{Kind: prompt.PartWorld, Text: tokText(40)},
				}},
				InputLimit:   100,
				PromptTokens: 150,
				Overflow:     &prompt.OverflowError{Requested: 150, Max: 100},
			},
			wantByTokens: 50,
			wantTooLarge: []views.ContextSliceKind{views.SliceMessages},
		},
		{
			name: "greedy_fallback_sorts_descending_and_stops_when_excess_covered",
			insp: prompt.Inspection{
				Built: prompt.Built{Parts: []prompt.Part{
					{Kind: prompt.PartWorldLore, Item: "l1", Text: tokText(20)},
					{Kind: prompt.PartMessage, Item: "1", Text: tokText(30)},
					{Kind: prompt.PartWorld, Text: tokText(40)},
				}},
				InputLimit:   100,
				PromptTokens: 160,
				Overflow:     &prompt.OverflowError{Requested: 160, Max: 100},
			},
			wantByTokens: 60,
			wantTooLarge: []views.ContextSliceKind{views.SliceMessages, views.SliceNotes},
		},
		{
			name: "greedy_fallback_skips_system_marked_and_stops_on_exact_excess",
			insp: prompt.Inspection{
				Built: prompt.Built{Parts: []prompt.Part{
					{Kind: prompt.PartPresetRole, Text: tokText(50)},
					{Kind: prompt.PartWorldLore, Item: "l1", Text: tokText(40)},
					{Kind: prompt.PartMessage, Item: "1", Text: tokText(30)},
				}},
				InputLimit:     100,
				PromptTokens:   140,
				SystemOverflow: true,
				Overflow:       &prompt.OverflowError{Requested: 140, Max: 100},
			},
			wantByTokens: 40,
			wantTooLarge: []views.ContextSliceKind{views.SliceLore, views.SliceInstructions},
		},
		{
			name: "greedy_fallback_skips_zero_token_slices_even_when_excess_exceeds_slice_sum",
			insp: prompt.Inspection{
				Built: prompt.Built{Parts: []prompt.Part{
					{Kind: prompt.PartWorldLore, Item: "l1", Text: tokText(20)},
				}},
				InputLimit:   100,
				PromptTokens: 200,
				Overflow:     &prompt.OverflowError{Requested: 200, Max: 100},
			},
			wantByTokens: 100,
			wantTooLarge: []views.ContextSliceKind{views.SliceLore},
		},
	}

	for _, tc := range overflowCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
				next: storyview.NextNarrator{GameID: 1, Inspection: tc.insp},
			}})
			v, err := reader.Context(ctx, 1, false)
			storetest.WantOK(t, "Context", err)
			if !v.Window.Overflow || v.Window.OverflowByTokens != tc.wantByTokens {
				t.Fatalf("Overflow = (%t, %d), want (true, %d)", v.Window.Overflow, v.Window.OverflowByTokens, tc.wantByTokens)
			}
			if tc.wantEmptyParts {
				if len(v.Window.OverflowParts) != 0 || v.Window.OverflowLine != failure.LinePromptTooLong {
					t.Fatalf("empty overflow parts = (%v, %q)", v.Window.OverflowParts, v.Window.OverflowLine)
				}
			} else if !strings.Contains(v.Window.OverflowLine, fmt.Sprintf("%d tokens", tc.wantByTokens)) {
				t.Fatalf("OverflowLine = %q, want %d tokens", v.Window.OverflowLine, tc.wantByTokens)
			}
			wantSet := make(map[views.ContextSliceKind]bool, len(tc.wantTooLarge))
			for _, k := range tc.wantTooLarge {
				wantSet[k] = true
			}
			for _, s := range v.Slices {
				if s.TooLarge != wantSet[s.Kind] {
					t.Errorf("slice %s TooLarge = %t, want %t (tokens=%d)", s.Kind, s.TooLarge, wantSet[s.Kind], s.Tokens)
				}
			}
		})
	}
}

func contextFieldsByLabel(fields []views.ContextField) map[string]views.ContextField {
	out := make(map[string]views.ContextField, len(fields))
	for _, f := range fields {
		out[f.Label] = f
	}
	return out
}

func TestContextItemProjectionDetails(t *testing.T) {
	t.Parallel()

	baseNext := func() storyview.NextNarrator {
		return storyview.NextNarrator{
			GameID:           1,
			UsedStandIn:      true,
			StandInMessageID: 20,
			SavedRows: []story.Row{
				{ID: 10, Kind: story.MessageNarration},
				{ID: 20, Kind: story.MessageTypedInput},
			},
			Narration: prompt.Narration{
				World: world.World{
					WorldMeta: world.WorldMeta{Key: "w", Name: "Tower"},
					Characters: []world.Character{
						{ID: "ann", CardSheet: world.CardSheet{Name: "Ann"}},
						{ID: "bob", CardSheet: world.CardSheet{Name: "Bob"}},
					},
					Lorebook: world.Lorebook{
						Entries: []world.LoreEntry{
							{Key: "l_always", Name: "Always Lore", Mode: world.LoadAlwaysOn, Keys: []string{"k1"}, Text: "Always text"},
							{Key: "l_keyed_empty", Name: "Keyed Empty", Mode: world.LoadKeyed, Text: "Keyed empty text"},
							{Key: "l_keyed", Name: "Keyed Lore", Mode: world.LoadKeyed, Keys: []string{"sigil"}, Text: "Keyed text"},
						},
					},
					Objectives: []world.Objective{
						{Key: "obj_start_nodone", Name: "Start NoDone", Direction: "Begin."},
						{Key: "obj_start_done", Name: "Start Done", Direction: "Begin.", DoneWhen: "Done."},
						{Key: "obj_cur_nodone", Name: "Cur NoDone", Direction: "Now."},
						{Key: "obj_cur_done", Name: "Cur Done", Direction: "Now.", DoneWhen: "Finished."},
						{Key: "obj_end_noquote", Name: "End NoQuote"},
						{Key: "obj_end_quote", Name: "End Quote"},
					},
				},
				Persona: world.Persona{Key: "amy", CardSheet: world.CardSheet{Name: "Amy"}},
				Room:    world.Room{ID: "r1", Name: "Roof", Description: ""},
				ObjectiveProgress: story.ObjectiveProgress{
					"obj_end_noquote": {Status: story.ObjectiveDone},
					"obj_end_quote":   {Status: story.ObjectiveDone, Quote: "Victory."},
				},
				MemoryEntries: []story.MemoryEntry{
					{ID: 1, FirstMessageID: 10, LastMessageID: 10, StoryTime: "Dawn", Place: "Roof", WhatHappened: "Alone."},
					{ID: 2, FirstMessageID: 10, LastMessageID: 20, StoryTime: "Noon", Place: "Hall", TookPart: []string{"Ann"}, Others: []string{"Guard"}, WhatHappened: "Met."},
				},
			},
			Inspection: prompt.Inspection{
				Vars: preset.Vars{User: "Amy"},
				Overlaid: story.OverlaidCards{
					PersonaMeta: story.CardOverlayMetadata{TargetKind: story.CardPersona, Name: "Amy"},
					CharacterMeta: []story.CardOverlayMetadata{
						{
							TargetKind: story.CardCharacter,
							TargetID:   "ann",
							Name:       "",
							Fields: map[story.CardField]story.CardFieldState{
								story.FieldDescription:     {EffectiveText: ""},
								story.FieldPersonality:     {EffectiveText: ""},
								story.FieldSecrets:         {EffectiveText: "", AppliedStoryChanges: []story.CardChange{{SourceMessageID: 10}}},
								story.FieldExampleDialogue: {EffectiveText: "", PlayerChange: &story.PlayerChange{UseWorld: false}},
							},
							Relationships: []story.CardFieldState{
								{Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "bob", PartnerName: "Bob", EffectiveHasLine: true, EffectiveText: "Hidden"},
								{Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "stranger", PartnerName: "", EffectiveHasLine: true, EffectiveText: "Shown"},
								{Field: story.FieldRelationship, PartnerKind: story.CardPersona, PartnerID: "amy", PartnerName: "Amy", EffectiveHasLine: true, EffectiveText: "Shown"},
							},
						},
					},
				},
				CardPartners: map[ident.CharacterID]map[ident.CharacterID]bool{
					"ann": {"bob": false},
				},
			},
		}
	}

	readWithParts := func(t *testing.T, parts []prompt.Part) map[views.ContextSliceKind]views.ContextSlice {
		t.Helper()
		next := baseNext()
		next.Inspection.Built.Parts = parts
		reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{next: next}})
		v, err := reader.Context(context.Background(), 1, false)
		storetest.WantOK(t, "Context", err)
		return sliceByKindMap(v.Slices)
	}

	t.Run("card_fields_and_relationships", func(t *testing.T) {
		t.Parallel()
		byKind := readWithParts(t, []prompt.Part{{Kind: prompt.PartCharacter, Item: "ann", Text: "ann"}})
		charItem := byKind[views.SliceCharactersAndPersona].Items[0]
		if charItem.Name != "ann" || !strings.Contains(charItem.StatusNote, "Always on") || !charItem.HasCardChange || !charItem.HasPlayerChange {
			t.Fatalf("charItem header = (%q, %q, card:%t, player:%t)", charItem.Name, charItem.StatusNote, charItem.HasCardChange, charItem.HasPlayerChange)
		}
		fields := contextFieldsByLabel(charItem.Fields)
		for _, wantLabel := range []string{"Role / Description", "Secrets", "Example dialogue", "Relationship: stranger", "Relationship: Amy"} {
			if _, ok := fields[wantLabel]; !ok {
				t.Errorf("missing expected field %q in %+v", wantLabel, charItem.Fields)
			}
		}
		for _, omitLabel := range []string{"Personality", "Relationship: Bob"} {
			if _, ok := fields[omitLabel]; ok {
				t.Errorf("unexpected field %q in %+v", omitLabel, charItem.Fields)
			}
		}
	})

	t.Run("lore_keywords", func(t *testing.T) {
		t.Parallel()
		byKind := readWithParts(t, []prompt.Part{
			{Kind: prompt.PartWorldLore, Item: "l_always", Text: "l1"},
			{Kind: prompt.PartLoadedLore, Item: "l_keyed_empty", Text: "l2"},
			{Kind: prompt.PartLoadedLore, Item: "l_keyed", Text: "l3"},
		})
		loreItems := byKind[views.SliceLore].Items
		if _, ok := contextFieldsByLabel(loreItems[0].Fields)["Key words"]; ok {
			t.Errorf("LoadAlwaysOn lore should not emit Key words: %+v", loreItems[0].Fields)
		}
		if _, ok := contextFieldsByLabel(loreItems[1].Fields)["Key words"]; ok {
			t.Errorf("empty-key keyed lore should not emit Key words: %+v", loreItems[1].Fields)
		}
		if _, ok := contextFieldsByLabel(loreItems[2].Fields)["Key words"]; !ok {
			t.Errorf("keyed lore with keys missing Key words: %+v", loreItems[2].Fields)
		}
	})

	t.Run("objective_fields", func(t *testing.T) {
		t.Parallel()
		byKind := readWithParts(t, []prompt.Part{
			{Kind: prompt.PartObjectiveStarted, Item: "obj_start_nodone", Text: "o1"},
			{Kind: prompt.PartObjectiveStarted, Item: "obj_start_done", Text: "o2"},
			{Kind: prompt.PartObjective, Item: "obj_cur_nodone", Text: "o3"},
			{Kind: prompt.PartObjective, Item: "obj_cur_done", Text: "o4"},
			{Kind: prompt.PartObjectiveEnded, Item: "obj_end_noquote", Text: "o5"},
			{Kind: prompt.PartObjectiveEnded, Item: "obj_end_quote", Text: "o6"},
		})
		objItems := byKind[views.SliceObjectives].Items
		if _, ok := contextFieldsByLabel(objItems[0].Fields)["Done when"]; ok {
			t.Errorf("started objective without DoneWhen emitted Done when: %+v", objItems[0].Fields)
		}
		if _, ok := contextFieldsByLabel(objItems[1].Fields)["Done when"]; !ok {
			t.Errorf("started objective with DoneWhen missing Done when: %+v", objItems[1].Fields)
		}
		if _, ok := contextFieldsByLabel(objItems[2].Fields)["Done when"]; ok {
			t.Errorf("current objective without DoneWhen emitted Done when: %+v", objItems[2].Fields)
		}
		if _, ok := contextFieldsByLabel(objItems[3].Fields)["Done when"]; !ok {
			t.Errorf("current objective with DoneWhen missing Done when: %+v", objItems[3].Fields)
		}
		if _, ok := contextFieldsByLabel(objItems[4].Fields)["Quote"]; ok {
			t.Errorf("ended objective without Quote emitted Quote: %+v", objItems[4].Fields)
		}
		if _, ok := contextFieldsByLabel(objItems[5].Fields)["Quote"]; !ok {
			t.Errorf("ended objective with Quote missing Quote: %+v", objItems[5].Fields)
		}
	})

	t.Run("memory_and_opening", func(t *testing.T) {
		t.Parallel()
		byKind := readWithParts(t, []prompt.Part{
			{Kind: prompt.PartOpening, Item: "10", Text: "open"},
			{Kind: prompt.PartMemoryEntry, Item: "1", Text: "m1"},
			{Kind: prompt.PartMemoryEntry, Item: "2", Text: "m2"},
		})
		memItems := byKind[views.SliceStoryMemory].Items
		if textField, ok := contextFieldsByLabel(memItems[0].Fields)["Text"]; !ok || textField.Value != "" {
			t.Errorf("opening with empty history = %+v", memItems[0].Fields)
		}
		f1 := contextFieldsByLabel(memItems[1].Fields)
		if f1["Took part"].Value != "nobody of the cast" {
			t.Errorf("memory 1 Took part = %q", f1["Took part"].Value)
		}
		if _, ok := f1["Others"]; ok {
			t.Errorf("memory 1 without Others emitted Others: %+v", memItems[1].Fields)
		}
		f2 := contextFieldsByLabel(memItems[2].Fields)
		if f2["Took part"].Value != "Ann" {
			t.Errorf("memory 2 Took part = %q", f2["Took part"].Value)
		}
		if _, ok := f2["Others"]; !ok {
			t.Errorf("memory 2 with Others missing Others: %+v", memItems[2].Fields)
		}
	})

	t.Run("messages_and_room_state", func(t *testing.T) {
		t.Parallel()
		byKind := readWithParts(t, []prompt.Part{
			{Kind: prompt.PartMessage, Item: "10", Text: "msg10"},
			{Kind: prompt.PartMessage, Item: "20", Text: "msg20"},
			{Kind: prompt.PartGameState, Text: "room"},
		})
		msgItems := byKind[views.SliceMessages].Items
		if msgItems[0].StatusNote != "Narration" || msgItems[1].StatusNote != "Stand-in" {
			t.Errorf("msgItems status = %q, %q", msgItems[0].StatusNote, msgItems[1].StatusNote)
		}
		roomFields := contextFieldsByLabel(byKind[views.SliceNotes].Items[0].Fields)
		if _, ok := roomFields["Description"]; ok {
			t.Errorf("PartGameState with empty description emitted Description: %+v", roomFields)
		}
	})

	t.Run("non_numeric_message_not_matched_as_standin", func(t *testing.T) {
		t.Parallel()
		nonNumericReader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
			next: storyview.NextNarrator{
				GameID:           1,
				UsedStandIn:      true,
				StandInMessageID: 0,
				Inspection: prompt.Inspection{
					Built: prompt.Built{Parts: []prompt.Part{
						{Kind: prompt.PartMessage, Item: "nonint", Text: "msg"},
					}},
				},
			},
		}})
		vNonNum, err := nonNumericReader.Context(context.Background(), 1, false)
		storetest.WantOK(t, "Context non-numeric message", err)
		nonNumMsg := sliceByKindMap(vNonNum.Slices)[views.SliceMessages].Items[0]
		if nonNumMsg.StatusNote == "Stand-in" {
			t.Fatalf("non-numeric PartMessage falsely matched Stand-in: %+v", nonNumMsg)
		}
	})
}

func TestContextNotInPromptClassifications(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	reader := views.NewReader(nil, nil, nil, views.ReaderConfig{StoryView: stubStoryView{
		next: storyview.NextNarrator{
			GameID: 1,
			Narration: prompt.Narration{
				World: world.World{
					WorldMeta: world.WorldMeta{Key: "w"},
					Lorebook: world.Lorebook{
						CharacterModes: []world.CharacterLoadRule{
							{CharacterID: "bob", Mode: world.LoadKeyed, Keys: []string{"bob"}},
							{CharacterID: "cara", Mode: world.LoadKeyed, Keys: []string{"cara"}},
						},
						Entries: []world.LoreEntry{
							{Key: "l_always", Name: "Always", Mode: world.LoadAlwaysOn},
							{Key: "l_in_prompt", Name: "InPrompt", Mode: world.LoadKeyed, Keys: []string{"k"}},
							{Key: "l_nokeys", Name: "NoKeys", Mode: world.LoadKeyed},
							{Key: "l_withkeys", Name: "WithKeys", Mode: world.LoadKeyed, Keys: []string{"sigil"}},
						},
					},
					Objectives: []world.Objective{
						{Key: "o_wait_plain", Name: "Wait Plain", Direction: "Wait."},
						{Key: "o_wait_needs", Name: "Wait Needs", Direction: "Wait.", DoneWhen: "Done.", Needs: []ident.ObjectiveKey{"o_wait_plain"}},
					},
				},
				Persona: world.Persona{Key: "amy"},
			},
			Inspection: prompt.Inspection{
				Overlaid: story.OverlaidCards{
					CharacterMeta: []story.CardOverlayMetadata{
						{TargetKind: story.CardCharacter, TargetID: "ann", Name: "Ann"},
						{TargetKind: story.CardCharacter, TargetID: "bob", Name: "Bob"},
						{TargetKind: story.CardCharacter, TargetID: "cara", Name: "Cara"},
					},
				},
				Built: prompt.Built{
					Parts: []prompt.Part{
						{Kind: prompt.PartLoadedLore, Item: "l_in_prompt"},
						{Kind: prompt.PartLoadedCharacter, Item: "bob"},
					},
					DroppedMemoryEntries: []story.MemoryEntry{
						{ID: 42, FirstMessageID: 1, LastMessageID: 1, WhatHappened: "With ID."},
						{ID: 0, FirstMessageID: 2, LastMessageID: 3, WhatHappened: "Without ID."},
					},
				},
			},
		},
	}})

	v, err := reader.Context(ctx, 1, false)
	storetest.WantOK(t, "Context", err)
	groups := make(map[string]views.ContextExcludedGroup, len(v.NotInPrompt.Groups))
	for _, g := range v.NotInPrompt.Groups {
		groups[g.Kind] = g
	}
	if v.NotInPrompt.TotalCount != 7 {
		t.Fatalf("TotalCount = %d, want 7 (groups=%+v)", v.NotInPrompt.TotalCount, v.NotInPrompt.Groups)
	}
	if len(groups["lore"].Items) != 2 ||
		!strings.Contains(groups["lore"].Items[0].Reason, "no key words") ||
		!strings.Contains(groups["lore"].Items[1].Reason, "sigil") {
		t.Fatalf("excluded lore = %+v", groups["lore"].Items)
	}
	if len(groups["characters"].Items) != 1 || groups["characters"].Items[0].ID != "cara" {
		t.Fatalf("excluded characters = %+v", groups["characters"].Items)
	}
	objs := groups["objectives"].Items
	if len(objs) != 2 || objs[0].Reason != "Has not started yet" || objs[1].Reason == "Has not started yet" {
		t.Fatalf("excluded objectives = %+v", objs)
	}
	if _, ok := contextFieldsByLabel(objs[0].Fields)["Done when"]; ok {
		t.Fatalf("excluded objective without DoneWhen emitted Done when: %+v", objs[0].Fields)
	}
	if _, ok := contextFieldsByLabel(objs[1].Fields)["Done when"]; !ok {
		t.Fatalf("excluded objective with DoneWhen missing Done when: %+v", objs[1].Fields)
	}
	mems := groups["dropped_memory"].Items
	if len(mems) != 2 || mems[0].ID != "42" || mems[1].ID != "2-3" {
		t.Fatalf("dropped memory IDs = %+v", mems)
	}
}

func TestContextPartDisplayNameFallbacksViaContextSent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: clock{}.Now})
	storetest.WantOK(t, "Open", err)
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	storetest.WantOK(t, "Create", err)

	spans := []story.PromptPartSpan{
		{Kind: story.PromptPartKind(prompt.PartMessage), Item: ""},
		{Kind: story.PromptPartKind(prompt.PartMessage), Item: "nonint"},
		{Kind: story.PromptPartKind("custom_kind"), Item: "Custom Name"},
		{Kind: story.PromptPartKind("custom_kind"), Item: ""},
	}
	llmID, err := store.RecordCall(ctx, story.LLMMessage{
		GameID:      &id,
		Role:        failure.Narrator,
		Kind:        story.CallNarration,
		Provider:    "Mock",
		Model:       "m1",
		PromptParts: spans,
	})
	storetest.WantOK(t, "RecordCall", err)
	storetest.WantOK(t, "SaveText", store.Update(ctx, id, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Reply.", State: story.SwipeState{CurrentRoomID: "roof"}, LLMMessageID: &llmID},
		})
		return e
	}))

	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store), eng)
	sent, err := reader.ContextSent(ctx, id, false)
	storetest.WantOK(t, "ContextSent", err)

	sliceByKind := sliceByKindMap(sent.Slices)
	msgItems := sliceByKind[views.SliceMessages].Items
	if len(msgItems) != 2 || msgItems[0].Name != "Message" || msgItems[1].Name != "Message #nonint" {
		t.Fatalf("message fallback names = %+v", msgItems)
	}
	instItems := sliceByKind[views.SliceInstructions].Items
	if len(instItems) != 2 || instItems[0].Name != "Custom Name" || instItems[1].Name != "custom_kind" {
		t.Fatalf("custom fallback names = %+v", instItems)
	}
}
