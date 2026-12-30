package views_test

import (
	"context"
	"encoding/json"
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

func TestContextSentNoPromptTextAndSingleUserMessageDoNotFalselyFlagContainerSiblings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	for _, tc := range []struct {
		name              string
		singleUserMessage bool
		wantMode          views.ContextSentMode
	}{
		{name: "no_prompt_text", singleUserMessage: false, wantMode: views.SentModeNoPromptText},
		{name: "single_user_message", singleUserMessage: true, wantMode: views.SentModeSingleUserMessage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			shipped := memstore.SampleShipped()
			shipped.Characters = append(shipped.Characters,
				world.Character{
					WorldKey:  "tower",
					ID:        "zara",
					CardSheet: world.CardSheet{Name: "Zara", Description: "A watchmaker."},
				},
			)
			store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
			memstore.WantOK(t, "Open", err)
			id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
			memstore.WantOK(t, "Create", err)

			// Use a tight MaxHistoryTokens so Messages 1-2 leave History space and PartMemoryEntry
			// is rendered in Story memory.
			cfg, err := store.Settings(ctx)
			memstore.WantOK(t, "Settings", err)
			cfg.Connections[0].MaxContextTokens = 4096
			cfg.Connections[0].MaxHistoryTokens = 550
			cfg.Connections[0].MaxOutputTokens = 200
			memstore.WantOK(t, "SaveSettings", store.SaveSettings(ctx, cfg))

			var msg3ID ident.MessageID
			memstore.WantOK(t, "seed story", store.Update(ctx, id, func(tx ports.GameTx) error {
				g, err := tx.Game()
				if err != nil {
					return err
				}
				gs := g.Settings
				gs.AuthorsNote = "Short note."
				if err := tx.UpdateGameSettings(g.DisplayName, gs); err != nil {
					return err
				}
				ids, err := tx.SaveText(
					story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Step 2: " + strings.Repeat("stone ", 160), State: story.SwipeState{CurrentRoomID: "roof"}}},
					story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Step 3: " + strings.Repeat("wind ", 160), State: story.SwipeState{CurrentRoomID: "roof"}}},
					story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Recent step.", State: story.SwipeState{CurrentRoomID: "roof"}}},
				)
				if err != nil {
					return err
				}
				msg3ID = ids[1]
				_, err = tx.SaveMemoryEntries(msg3ID, 0, []story.NewMemoryEntry{{
					FirstMessageID: 1, LastMessageID: ids[0], StoryTime: "Dawn", Place: "Roof", TookPart: []string{"Amy"}, WhatHappened: "Started on the roof.",
				}})
				return err
			}))

			steps := jobsteps.New(store, nil, clock{}, nil, nil)
			eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
				id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
			}}
			reader := views.NewReader(store, eng).WithNextPrompt(steps)

			nextBefore, err := steps.NextNarratorPrompt(ctx, id, "")
			if err != nil {
				t.Fatalf("NextNarratorPrompt before: %v", err)
			}
			_, cleanParts := prompt.RemoveImagesWithParts(nextBefore.Inspection.Built.Messages, nextBefore.Inspection.Built.Parts)
			spans := make([]story.PromptPartSpan, 0, len(cleanParts))
			var sawMemBefore bool
			for _, p := range cleanParts {
				if p.Kind == prompt.PartMemoryEntry {
					sawMemBefore = true
				}
				spans = append(spans, story.PromptPartSpan{
					Kind:         string(p.Kind),
					Item:         p.Item,
					Name:         p.Name,
					MessageIndex: p.Message,
					Length:       len(p.Text),
					Tokens:       prompt.EstimateTokens(p.Text),
				})
			}
			if !sawMemBefore {
				t.Fatal("expected PartMemoryEntry in baseline prompt spans")
			}

			var rawReq []byte
			if tc.singleUserMessage {
				rawReq = []byte(`{"messages":[{"role":"user","content":"[SYSTEM]\nMerged prompt."}]}`)
			}
			llmID, err := store.RecordCall(ctx, story.LLMMessage{
				GameID:            &id,
				Role:              failure.Narrator,
				Kind:              story.CallNarration,
				Provider:          "Mock",
				Model:             "m1",
				RawRequest:        rawReq,
				PromptParts:       spans,
				SingleUserMessage: tc.singleUserMessage,
			})
			memstore.WantOK(t, "RecordCall", err)
			memstore.WantOK(t, "link swipe", store.Update(ctx, id, func(tx ports.GameTx) error {
				_, err := tx.SaveText(story.NewMessage{
					Kind: story.MessageNarration,
					Swipe: story.NewSwipe{
						Text:         "Linked narration.",
						State:        story.SwipeState{CurrentRoomID: "roof"},
						LLMMessageID: &llmID,
					},
				})
				return err
			}))

			// "able" sorts before "ann", shifting <CharacterCards> off "ann"; adding a memory entry shifts <StoryMemory>.
			memstore.WantOK(t, "add sibling character", store.SaveCharacter(ctx, world.Character{
				WorldKey:  "tower",
				ID:        "able",
				CardSheet: world.CardSheet{Name: "Able", Description: "New sibling character."},
			}))
			memstore.WantOK(t, "add sibling memory and authors note", store.Update(ctx, id, func(tx ports.GameTx) error {
				if _, err := tx.SaveMemoryEntries(msg3ID, 0, []story.NewMemoryEntry{{
					FirstMessageID: msg3ID, LastMessageID: msg3ID, StoryTime: "Morning", Place: "Roof", TookPart: []string{"Amy"}, WhatHappened: "Wind blew across the roof.",
				}}); err != nil {
					return err
				}
				g, err := tx.Game()
				if err != nil {
					return err
				}
				gs := g.Settings
				gs.AuthorsNote = "Keep the tension high throughout this scene with plenty of sensory detail and pacing."
				return tx.UpdateGameSettings(g.DisplayName, gs)
			}))

			sent, err := reader.ContextSent(ctx, id, false)
			memstore.WantOK(t, "ContextSent after sibling add", err)
			if sent.Mode != tc.wantMode {
				t.Fatalf("Mode = %q, want %q", sent.Mode, tc.wantMode)
			}

			findItem := func(view views.ContextSentView, sliceKind views.ContextSliceKind, partKind prompt.PartKind, itemID string) (views.ContextItem, bool) {
				for _, s := range view.Slices {
					if s.Kind != sliceKind {
						continue
					}
					for _, it := range s.Items {
						if it.Kind == string(partKind) && it.ID == itemID {
							return it, true
						}
					}
				}
				return views.ContextItem{}, false
			}

			annItem, ok := findItem(sent, views.SliceCharactersAndPersona, prompt.PartCharacter, "ann")
			if !ok {
				t.Fatal("expected ann item in Sent view")
			}
			if annItem.ChangedSinceCall {
				t.Fatalf("unchanged sibling character ann falsely marked ChangedSinceCall: %+v", annItem)
			}
			zaraItem, ok := findItem(sent, views.SliceCharactersAndPersona, prompt.PartCharacter, "zara")
			if !ok {
				t.Fatal("expected zara item in Sent view")
			}
			if zaraItem.ChangedSinceCall {
				t.Fatalf("unchanged sibling character zara falsely marked ChangedSinceCall: %+v", zaraItem)
			}

			var memCount int
			for _, s := range sent.Slices {
				if s.Kind != views.SliceStoryMemory {
					continue
				}
				for _, it := range s.Items {
					if it.Kind == string(prompt.PartMemoryEntry) {
						memCount++
						if it.ChangedSinceCall {
							t.Fatalf("unchanged sibling memory entry falsely marked ChangedSinceCall: %+v", it)
						}
					}
				}
			}
			if memCount == 0 {
				t.Fatal("expected PartMemoryEntry item in Story memory slice")
			}

			noteItem, ok := findItem(sent, views.SliceNotes, prompt.PartAuthorsNote, "")
			if !ok || !noteItem.ChangedSinceCall {
				t.Fatalf("expected unwrapped AuthorsNote marked ChangedSinceCall by token diff, got ok=%t item=%+v", ok, noteItem)
			}

			memstore.WantOK(t, "delete zara", store.DeleteCharacter(ctx, "tower", "zara"))
			sentAfterDelete, err := reader.ContextSent(ctx, id, false)
			memstore.WantOK(t, "ContextSent after delete", err)
			zaraAfter, foundZara := findItem(sentAfterDelete, views.SliceCharactersAndPersona, prompt.PartCharacter, "zara")
			if !foundZara || !zaraAfter.ChangedSinceCall {
				t.Fatalf("expected removed character zara marked ChangedSinceCall, got found=%t item=%+v", foundZara, zaraAfter)
			}
		})
	}
}

func TestContextSentObjectiveLoreWithAndWithoutClosingTagDoesNotFalselyFlagChanged(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	for _, tc := range []struct {
		name      string
		storeText bool
		wantMode  views.ContextSentMode
	}{
		{name: "sliced_with_text", storeText: true, wantMode: views.SentModeSliced},
		{name: "no_prompt_text", storeText: false, wantMode: views.SentModeNoPromptText},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			shipped := memstore.SampleShipped()
			shipped.Worlds[0].Lorebook.Entries = []world.LoreEntry{
				{Key: "iron_key", Name: "Iron Key", Mode: world.LoadKeyed, Text: "The iron key opens the cellar."},
				{Key: "brass_lamp", Name: "Brass Lamp", Mode: world.LoadKeyed, Text: "The brass lamp burns blue oil."},
			}
			shipped.Worlds[0].Objectives = []world.Objective{
				{
					Key:       "find_cellar",
					Direction: "Unlock the cellar.",
					Material:  []ident.LoreKey{"iron_key"},
				},
			}
			store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
			memstore.WantOK(t, "Open", err)
			id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
			memstore.WantOK(t, "Create", err)

			startID := ident.MessageID(1)
			objProgress := story.ObjectiveProgress{
				"find_cellar": {Status: story.ObjectiveCurrent, StartedAt: &startID},
			}
			memstore.WantOK(t, "start objective", store.Update(ctx, id, func(tx ports.GameTx) error {
				return tx.SaveSwipeState(startID, story.SwipeState{
					CurrentRoomID: "roof",
					Objectives:    objProgress,
				})
			}))

			steps := jobsteps.New(store, nil, clock{}, nil, nil)
			eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
				id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
			}}
			reader := views.NewReader(store, eng).WithNextPrompt(steps)

			nextBefore, err := steps.NextNarratorPrompt(ctx, id, "")
			if err != nil {
				t.Fatalf("NextNarratorPrompt before: %v", err)
			}
			cleanMsgs, cleanParts := prompt.RemoveImagesWithParts(nextBefore.Inspection.Built.Messages, nextBefore.Inspection.Built.Parts)
			spans := make([]story.PromptPartSpan, 0, len(cleanParts))
			var sawObjectiveLore bool
			for _, p := range cleanParts {
				if p.Kind == prompt.PartObjectiveLore && p.Item == "iron_key" {
					sawObjectiveLore = true
					if !strings.Contains(p.Text, "</ObjectiveStarted>") {
						t.Fatalf("expected baseline PartObjectiveLore to end with </ObjectiveStarted>, got %q", p.Text)
					}
				}
				spans = append(spans, story.PromptPartSpan{
					Kind:         string(p.Kind),
					Item:         p.Item,
					Name:         p.Name,
					MessageIndex: p.Message,
					Length:       len(p.Text),
					Tokens:       prompt.EstimateTokens(p.Text),
				})
			}
			if !sawObjectiveLore {
				t.Fatal("expected PartObjectiveLore for iron_key in baseline prompt spans")
			}

			var rawReq []byte
			if tc.storeText {
				type wireMsg struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				}
				wireMsgs := make([]wireMsg, len(cleanMsgs))
				for i, m := range cleanMsgs {
					wireMsgs[i] = wireMsg{Role: string(m.Role), Content: m.Text}
				}
				rawReq, err = json.Marshal(struct {
					Messages []wireMsg `json:"messages"`
				}{Messages: wireMsgs})
				if err != nil {
					t.Fatal(err)
				}
			}

			llmID, err := store.RecordCall(ctx, story.LLMMessage{
				GameID:      &id,
				Role:        failure.Narrator,
				Kind:        story.CallNarration,
				Provider:    "Mock",
				Model:       "m1",
				RawRequest:  rawReq,
				PromptParts: spans,
			})
			memstore.WantOK(t, "RecordCall", err)
			memstore.WantOK(t, "link swipe", store.Update(ctx, id, func(tx ports.GameTx) error {
				_, err := tx.SaveText(story.NewMessage{
					Kind: story.MessageNarration,
					Swipe: story.NewSwipe{
						Text:         "Linked narration.",
						State:        story.SwipeState{CurrentRoomID: "roof", Objectives: objProgress},
						LLMMessageID: &llmID,
					},
				})
				return err
			}))

			// Adding a second material entry moves </ObjectiveStarted> off iron_key onto brass_lamp.
			w, err := store.World(ctx, "tower")
			memstore.WantOK(t, "World", err)
			w.Objectives[0].Material = []ident.LoreKey{"iron_key", "brass_lamp"}
			memstore.WantOK(t, "SaveWorld", store.SaveWorld(ctx, w.WorldMeta))

			sent, err := reader.ContextSent(ctx, id, false)
			memstore.WantOK(t, "ContextSent", err)
			if sent.Mode != tc.wantMode {
				t.Fatalf("Mode = %q, want %q", sent.Mode, tc.wantMode)
			}

			var keyItem views.ContextItem
			var found bool
			for _, s := range sent.Slices {
				for _, it := range s.Items {
					if it.Kind == string(prompt.PartObjectiveLore) && it.ID == "iron_key" {
						keyItem = it
						found = true
					}
				}
			}
			if !found {
				t.Fatal("expected PartObjectiveLore iron_key item in Sent view")
			}
			if keyItem.ChangedSinceCall {
				t.Fatalf("unchanged PartObjectiveLore iron_key falsely marked ChangedSinceCall: %+v", keyItem)
			}
		})
	}
}
