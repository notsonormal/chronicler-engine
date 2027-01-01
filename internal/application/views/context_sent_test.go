package views_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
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
			shipped := storetest.SampleShipped()
			shipped.Characters = append(shipped.Characters,
				world.Character{
					WorldKey:  "tower",
					ID:        "zara",
					CardSheet: world.CardSheet{Name: "Zara", Description: "A watchmaker."},
				},
			)
			store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
			storetest.WantOK(t, "Open", err)
			id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
			storetest.WantOK(t, "Create", err)

			// Use a tight MaxHistoryTokens so Messages 1-2 leave History space and PartMemoryEntry
			// is rendered in Story memory.
			cfg, err := store.Settings(ctx)
			storetest.WantOK(t, "Settings", err)
			cfg.Connections[0].MaxContextTokens = 4096
			cfg.Connections[0].MaxHistoryTokens = 550
			cfg.Connections[0].MaxOutputTokens = 200
			storetest.WantOK(t, "SaveSettings", store.SaveSettings(ctx, cfg))

			var msg3ID ident.MessageID
			storetest.WantOK(t, "seed story", store.Update(ctx, id, func(tx ports.GameTx) error {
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

			sv := storyview.New(store)
			eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
				id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
			}}
			reader := views.NewReader(store, catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)), eng, views.ReaderConfig{StoryView: sv})

			nextBefore, err := sv.NextNarratorPrompt(ctx, id, "")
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
					Kind:         p.Kind,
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
			storetest.WantOK(t, "RecordCall", err)
			storetest.WantOK(t, "link swipe", store.Update(ctx, id, func(tx ports.GameTx) error {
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
			storetest.WantOK(t, "add sibling character", storetest.SaveCharacter(ctx, store, world.Character{
				WorldKey:  "tower",
				ID:        "able",
				CardSheet: world.CardSheet{Name: "Able", Description: "New sibling character."},
			}))
			storetest.WantOK(t, "add sibling memory and authors note", store.Update(ctx, id, func(tx ports.GameTx) error {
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
			storetest.WantOK(t, "ContextSent after sibling add", err)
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

			storetest.WantOK(t, "delete zara", storetest.DeleteCharacter(ctx, store, "tower", "zara"))
			sentAfterDelete, err := reader.ContextSent(ctx, id, false)
			storetest.WantOK(t, "ContextSent after delete", err)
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
			shipped := storetest.SampleShipped()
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
			storetest.WantOK(t, "Open", err)
			id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
			storetest.WantOK(t, "Create", err)

			startID := ident.MessageID(1)
			objProgress := story.ObjectiveProgress{
				"find_cellar": {Status: story.ObjectiveCurrent, StartedAt: &startID},
			}
			storetest.WantOK(t, "start objective", store.Update(ctx, id, func(tx ports.GameTx) error {
				return tx.SaveSwipeState(startID, story.SwipeState{
					CurrentRoomID: "roof",
					Objectives:    objProgress,
				})
			}))

			sv := storyview.New(store)
			eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
				id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
			}}
			reader := views.NewReader(store, catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)), eng, views.ReaderConfig{StoryView: sv})

			nextBefore, err := sv.NextNarratorPrompt(ctx, id, "")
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
					Kind:         p.Kind,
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
			storetest.WantOK(t, "RecordCall", err)
			storetest.WantOK(t, "link swipe", store.Update(ctx, id, func(tx ports.GameTx) error {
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
			storetest.WantOK(t, "World", err)
			w.Objectives[0].Material = []ident.LoreKey{"iron_key", "brass_lamp"}
			storetest.WantOK(t, "UpdateWorld", store.UpdateWorld(ctx, "tower", storetest.OnWorld(func(stored *world.World) error {
				stored.WorldMeta = w.WorldMeta
				return nil
			})))

			sent, err := reader.ContextSent(ctx, id, false)
			storetest.WantOK(t, "ContextSent", err)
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

func TestContextSentAlignsMessageOrdinalsAcrossGappedMessageIDs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: clock{}.Now})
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
	addFiller(9)

	g2, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy", DisplayName: "Target"})
	storetest.WantOK(t, "Create g2", err)

	addFiller(14)
	var id2, id3 ident.MessageID
	storetest.WantOK(t, "append g2 msg 2", store.Update(ctx, g2, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageTypedInput,
			Swipe: story.NewSwipe{Text: "Step 2: " + strings.Repeat("stone ", 160), State: story.SwipeState{CurrentRoomID: "roof"}},
		})
		if e != nil {
			return e
		}
		id2 = ids[0]
		return nil
	}))
	addFiller(14)
	storetest.WantOK(t, "append g2 msg 3", store.Update(ctx, g2, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Step 3: recent line.", State: story.SwipeState{CurrentRoomID: "roof"}},
		})
		if e != nil {
			return e
		}
		id3 = ids[0]
		return nil
	}))

	storyMsgs, err := store.Story(ctx, g2)
	storetest.WantOK(t, "Story g2", err)
	id1 := storyMsgs[0].ID
	if id1 < 10 || id2-id1 < 10 || id3-id2 < 10 {
		t.Fatalf("expected gapped IDs, got [%d, %d, %d]", id1, id2, id3)
	}

	cfg, err := store.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	cfg.Connections[0].MaxContextTokens = 4096
	cfg.Connections[0].MaxHistoryTokens = 550
	cfg.Connections[0].MaxOutputTokens = 200
	storetest.WantOK(t, "SaveSettings", store.SaveSettings(ctx, cfg))

	storetest.WantOK(t, "save memory entry", store.Update(ctx, g2, func(tx ports.GameTx) error {
		_, e := tx.SaveMemoryEntries(id3, 0, []story.NewMemoryEntry{{
			FirstMessageID: id1,
			LastMessageID:  id2,
			StoryTime:      "Dawn",
			Place:          "Roof",
			TookPart:       []string{"Amy"},
			WhatHappened:   "Covered messages 1 and 2.",
		}})
		return e
	}))

	sv := storyview.New(store)
	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		g2: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	reader := views.NewReader(store, catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)), eng, views.ReaderConfig{StoryView: sv})

	next, err := sv.NextNarratorPrompt(ctx, g2, "")
	storetest.WantOK(t, "NextNarratorPrompt", err)

	cleanMsgs, cleanParts := prompt.RemoveImagesWithParts(next.Inspection.Built.Messages, next.Inspection.Built.Parts)
	spans := make([]story.PromptPartSpan, 0, len(cleanParts))
	for _, p := range cleanParts {
		spans = append(spans, story.PromptPartSpan{
			Kind:         p.Kind,
			Item:         p.Item,
			Name:         p.Name,
			MessageIndex: p.Message,
			Length:       len(p.Text),
			Tokens:       prompt.EstimateTokens(p.Text),
		})
	}
	type wireMsg struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	wireMsgs := make([]wireMsg, len(cleanMsgs))
	for i, m := range cleanMsgs {
		wireMsgs[i] = wireMsg{Role: string(m.Role), Content: m.Text}
	}
	rawReq, err := json.Marshal(struct {
		Messages []wireMsg `json:"messages"`
	}{Messages: wireMsgs})
	storetest.WantOK(t, "marshal rawReq", err)

	llmID, err := store.RecordCall(ctx, story.LLMMessage{
		GameID:      &g2,
		Role:        failure.Narrator,
		Kind:        story.CallNarration,
		Provider:    "Mock",
		Model:       "m1",
		RawRequest:  rawReq,
		PromptParts: spans,
	})
	storetest.WantOK(t, "RecordCall", err)
	storetest.WantOK(t, "link swipe", store.Update(ctx, g2, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration,
			Swipe: story.NewSwipe{
				Text:         "Step 4: linked reply.",
				State:        story.SwipeState{CurrentRoomID: "roof"},
				LLMMessageID: &llmID,
			},
		})
		return e
	}))

	sent, err := reader.ContextSent(ctx, g2, false)
	storetest.WantOK(t, "ContextSent", err)

	byKind := make(map[views.ContextSliceKind]views.ContextSlice, len(sent.Slices))
	for _, s := range sent.Slices {
		byKind[s.Kind] = s
	}

	var sawOpening, sawMem bool
	for _, it := range byKind[views.SliceStoryMemory].Items {
		if it.Kind == string(prompt.PartOpening) {
			sawOpening = true
			wantID := strconv.FormatInt(int64(id1), 10)
			if it.ID != wantID {
				t.Fatalf("Opening ID = %q, want raw ID %s", it.ID, wantID)
			}
			if it.Name != "Opening Narration (#1)" {
				t.Fatalf("Sent Opening Name = %q, want %q", it.Name, "Opening Narration (#1)")
			}
		}
		if it.Kind == string(prompt.PartMemoryEntry) {
			sawMem = true
			if it.Name != "Messages #1–#2" {
				t.Fatalf("Sent Memory Name = %q, want %q", it.Name, "Messages #1–#2")
			}
		}
	}
	if !sawOpening || !sawMem {
		t.Fatalf("missing Sent Story memory items: opening=%t mem=%t", sawOpening, sawMem)
	}

	var sawMsg3 bool
	wantID3 := strconv.FormatInt(int64(id3), 10)
	for _, it := range byKind[views.SliceMessages].Items {
		if it.ID == wantID3 {
			sawMsg3 = true
			if it.Name != "Narration (#3)" {
				t.Fatalf("Sent Message 3 Name = %q, want %q", it.Name, "Narration (#3)")
			}
		}
	}
	if !sawMsg3 {
		t.Fatalf("expected Message %d in Sent Messages slice: %+v", id3, byKind[views.SliceMessages].Items)
	}
}

type forbidStoryStore struct {
	ports.Store
	storyCalls int
}

func (s *forbidStoryStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	s.storyCalls++
	return nil, errors.New("Context and ContextSent must not call Store.Story")
}

func TestContextSentPartObjectiveStartedDoesNotFalselyFlagChangedAndAvoidsFullStoryRead(t *testing.T) {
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
			shipped := storetest.SampleShipped()
			shipped.Worlds[0].Lorebook.Entries = []world.LoreEntry{
				{Key: "iron_key", Name: "Iron Key", Mode: world.LoadKeyed, Text: "The iron key opens the cellar."},
			}
			shipped.Worlds[0].Objectives = []world.Objective{
				{
					Key:       "find_cellar",
					Name:      "Find the Cellar",
					Direction: "Unlock the cellar.",
				},
			}
			store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
			storetest.WantOK(t, "Open", err)
			id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
			storetest.WantOK(t, "Create", err)

			startID := ident.MessageID(1)
			objProgress := story.ObjectiveProgress{
				"find_cellar": {Status: story.ObjectiveCurrent, StartedAt: &startID},
			}
			storetest.WantOK(t, "start objective", store.Update(ctx, id, func(tx ports.GameTx) error {
				return tx.SaveSwipeState(startID, story.SwipeState{
					CurrentRoomID: "roof",
					Objectives:    objProgress,
				})
			}))

			sv := storyview.New(store)
			nextBefore, err := sv.NextNarratorPrompt(ctx, id, "")
			storetest.WantOK(t, "NextNarratorPrompt before", err)

			cleanMsgs, cleanParts := prompt.RemoveImagesWithParts(nextBefore.Inspection.Built.Messages, nextBefore.Inspection.Built.Parts)
			spans := make([]story.PromptPartSpan, 0, len(cleanParts))
			var sawStarted bool
			for _, p := range cleanParts {
				if p.Kind == prompt.PartObjectiveStarted && p.Item == "find_cellar" {
					sawStarted = true
				}
				spans = append(spans, story.PromptPartSpan{
					Kind:         p.Kind,
					Item:         p.Item,
					Name:         p.Name,
					MessageIndex: p.Message,
					Length:       len(p.Text),
					Tokens:       prompt.EstimateTokens(p.Text),
				})
			}
			if !sawStarted {
				t.Fatal("expected PartObjectiveStarted for find_cellar in baseline spans")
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
				storetest.WantOK(t, "marshal rawReq", err)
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
			storetest.WantOK(t, "RecordCall", err)
			storetest.WantOK(t, "link swipe", store.Update(ctx, id, func(tx ports.GameTx) error {
				_, e := tx.SaveText(story.NewMessage{
					Kind: story.MessageNarration,
					Swipe: story.NewSwipe{
						Text:         "Linked narration.",
						State:        story.SwipeState{CurrentRoomID: "roof", Objectives: objProgress},
						LLMMessageID: &llmID,
					},
				})
				return e
			}))

			// Adding keyed material moves </ObjectiveStarted> off PartObjectiveStarted onto PartObjectiveLore,
			// changing PartObjectiveStarted's byte/token size without changing the started Objective itself.
			w, err := store.World(ctx, "tower")
			storetest.WantOK(t, "World", err)
			w.Objectives[0].Material = []ident.LoreKey{"iron_key"}
			storetest.WantOK(t, "UpdateWorld", store.UpdateWorld(ctx, "tower", storetest.OnWorld(func(stored *world.World) error {
				stored.WorldMeta = w.WorldMeta
				return nil
			})))

			guarded := &forbidStoryStore{Store: store}
			eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
				id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
			}}
			reader := views.NewReader(guarded, catalogue.NewWorlds(guarded, storetest.NewClock(storetest.Now)), eng)

			ctxView, err := reader.Context(ctx, id, false)
			storetest.WantOK(t, "Context without Store.Story", err)
			if len(ctxView.Slices) == 0 {
				t.Fatal("expected Context slices")
			}

			sent, err := reader.ContextSent(ctx, id, false)
			storetest.WantOK(t, "ContextSent without Store.Story", err)
			if guarded.storyCalls != 0 {
				t.Fatalf("Store.Story called %d times, want 0", guarded.storyCalls)
			}
			if sent.Mode != tc.wantMode {
				t.Fatalf("Mode = %q, want %q", sent.Mode, tc.wantMode)
			}

			var startedItem views.ContextItem
			var found bool
			for _, s := range sent.Slices {
				for _, it := range s.Items {
					if it.Kind == string(prompt.PartObjectiveStarted) && it.ID == "find_cellar" {
						startedItem = it
						found = true
					}
				}
			}
			if !found {
				t.Fatal("expected PartObjectiveStarted find_cellar item in Sent view")
			}
			if startedItem.ChangedSinceCall {
				t.Fatalf("unchanged PartObjectiveStarted find_cellar falsely marked ChangedSinceCall: %+v", startedItem)
			}

			storetest.WantOK(t, "clear objectives", store.UpdateWorld(ctx, "tower", storetest.OnWorld(func(stored *world.World) error {
				stored.Objectives = nil
				return nil
			})))
			sentRemoved, err := reader.ContextSent(ctx, id, false)
			storetest.WantOK(t, "ContextSent after objective removal", err)
			var removedItem views.ContextItem
			var foundAfter bool
			for _, s := range sentRemoved.Slices {
				for _, it := range s.Items {
					if it.Kind == string(prompt.PartObjectiveStarted) && it.ID == "find_cellar" {
						removedItem = it
						foundAfter = true
					}
				}
			}
			if !foundAfter || !removedItem.ChangedSinceCall {
				t.Fatalf("expected removed PartObjectiveStarted marked ChangedSinceCall, got found=%t item=%+v", foundAfter, removedItem)
			}
		})
	}
}
