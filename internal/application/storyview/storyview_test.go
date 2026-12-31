package storyview_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type forbidStoryStore struct {
	ports.Store
	storyCalls int
}

func (s *forbidStoryStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	s.storyCalls++
	return nil, errors.New("storyview must not call Store.Story")
}

func TestHistoryStartMessageIDMatchesNextNarratorPromptAfterNarrationAndInputWithoutFullStoryRead(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	e := newTestEnv(t)

	cfg, err := e.store.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	cfg.Connections[0].MaxContextTokens = 16384
	cfg.Connections[0].MaxHistoryTokens = 900
	cfg.Connections[0].MaxOutputTokens = 200
	storetest.WantOK(t, "SaveSettings", e.store.SaveSettings(ctx, cfg))

	msgs, err := e.store.Story(ctx, e.gid)
	storetest.WantOK(t, "Story", err)
	baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State

	storetest.WantOK(t, "seed story", e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
		var batch []story.NewMessage
		for i := 2; i <= 65; i++ {
			kind := story.MessageNarration
			if i%2 == 0 {
				kind = story.MessageTypedInput
			}
			batch = append(batch, story.NewMessage{
				Kind:  kind,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Turn %d %s", i, strings.Repeat("lantern ", 40)), State: baseState},
			})
		}
		_, err := tx.SaveText(batch...)
		return err
	}))

	guarded := &forbidStoryStore{Store: e.store}
	guardedSV := storyview.New(guarded)

	nextAfterNarr, err := guardedSV.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt after narration: %v", err)
	}
	if !nextAfterNarr.UsedStandIn {
		t.Fatal("expected Stand-in after Narration")
	}
	if nextAfterNarr.Inspection.KeptFrom <= 0 || nextAfterNarr.Inspection.KeptFrom >= len(nextAfterNarr.SavedRows) {
		t.Fatalf("unexpected KeptFrom=%d for SavedRows=%d", nextAfterNarr.Inspection.KeptFrom, len(nextAfterNarr.SavedRows))
	}
	wantAfterNarr := nextAfterNarr.SavedRows[nextAfterNarr.Inspection.KeptFrom].ID

	gotAfterNarr, err := guardedSV.HistoryStartMessageID(ctx, e.gid)
	if err != nil {
		t.Fatalf("HistoryStartMessageID after narration: %v", err)
	}
	if guarded.storyCalls != 0 {
		t.Fatalf("Store.Story called %d times, want 0", guarded.storyCalls)
	}
	if gotAfterNarr == nil || *gotAfterNarr != wantAfterNarr {
		t.Fatalf("after Narration: HistoryStartMessageID = %v, want %d (KeptFrom=%d)", gotAfterNarr, wantAfterNarr, nextAfterNarr.Inspection.KeptFrom)
	}

	storetest.WantOK(t, "append input", e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageTypedInput,
			Swipe: story.NewSwipe{Text: "I check the latch.", State: baseState},
		})
		return err
	}))

	nextAfterInput, err := guardedSV.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt after input: %v", err)
	}
	if nextAfterInput.UsedStandIn {
		t.Fatal("expected no Stand-in after TypedInput")
	}
	if nextAfterInput.Inspection.KeptFrom <= 0 || nextAfterInput.Inspection.KeptFrom >= len(nextAfterInput.SavedRows) {
		t.Fatalf("unexpected KeptFrom=%d for SavedRows=%d", nextAfterInput.Inspection.KeptFrom, len(nextAfterInput.SavedRows))
	}
	wantAfterInput := nextAfterInput.SavedRows[nextAfterInput.Inspection.KeptFrom].ID

	gotAfterInput, err := guardedSV.HistoryStartMessageID(ctx, e.gid)
	if err != nil {
		t.Fatalf("HistoryStartMessageID after input: %v", err)
	}
	if guarded.storyCalls != 0 {
		t.Fatalf("Store.Story called %d times, want 0", guarded.storyCalls)
	}
	if gotAfterInput == nil || *gotAfterInput != wantAfterInput {
		var gotVal ident.MessageID
		if gotAfterInput != nil {
			gotVal = *gotAfterInput
		}
		t.Fatalf("after TypedInput: HistoryStartMessageID = %d (nonNil=%t), want %d (KeptFrom=%d)", gotVal, gotAfterInput != nil, wantAfterInput, nextAfterInput.Inspection.KeptFrom)
	}
	if *gotAfterInput == *gotAfterNarr {
		t.Fatalf("expected TypedInput without Stand-in to shift HistoryStartMessageID from %d, got same", *gotAfterNarr)
	}
}

func TestWindowedCutParityMatchesFullStoryOnMemoryBearingAndMemoryFreeStories(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name             string
		withMemory       bool
		startPremise     string
		includeEmptyMsgs bool
		msgCount         int
		maxHistory       int
	}{
		{name: "memory_free_hysteresis_short", withMemory: false, msgCount: 24, maxHistory: 500},
		{name: "memory_free_long_utf8", withMemory: false, msgCount: 95, maxHistory: 900},
		{name: "memory_bearing_with_entries", withMemory: true, msgCount: 80, maxHistory: 700},
		{name: "non_empty_start_premise_hysteresis", withMemory: false, startPremise: strings.Repeat("The lighthouse keeper vanished three winters ago, leaving only brass keys. ", 4), msgCount: 30, maxHistory: 550},
		{name: "empty_and_whitespace_messages", withMemory: false, includeEmptyMsgs: true, msgCount: 32, maxHistory: 520},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			e := newTestEnv(t)

			cfg, err := e.store.Settings(ctx)
			storetest.WantOK(t, "Settings", err)
			cfg.Connections[0].MaxContextTokens = 16384
			cfg.Connections[0].MaxHistoryTokens = tc.maxHistory
			cfg.Connections[0].MaxOutputTokens = 200
			storetest.WantOK(t, "SaveSettings", e.store.SaveSettings(ctx, cfg))

			initialMsgs, err := e.store.Story(ctx, e.gid)
			storetest.WantOK(t, "initial Story", err)
			baseState := initialMsgs[0].Swipes[initialMsgs[0].ActiveSwipeIndex].State

			if tc.startPremise != "" {
				storetest.WantOK(t, "set start premise", e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
					sw := initialMsgs[0].Swipes[initialMsgs[0].ActiveSwipeIndex]
					_, err := tx.AddSwipe(initialMsgs[0].ID, story.NewSwipe{
						Text:         sw.Text,
						StartPremise: tc.startPremise,
						Authored:     sw.Authored,
						State:        sw.State,
					})
					return err
				}))
			}

			// Seed messages with varying lengths and multi-byte runes so CutHistory
			// hysteresis depends on cumulative cuts from Message #1.
			storetest.WantOK(t, "seed messages", e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
				var batch []story.NewMessage
				for i := 2; i <= tc.msgCount; i++ {
					kind := story.MessageNarration
					if i%2 == 0 {
						kind = story.MessageTypedInput
					}
					reps := 18 + (i%5)*9
					text := fmt.Sprintf("Step %d — %s", i, strings.Repeat("amber—light ", reps))
					if tc.includeEmptyMsgs {
						switch i {
						case 3, 18:
							text = ""
						case 4, 19:
							text = "   \t\n"
						}
					}
					batch = append(batch, story.NewMessage{
						Kind:  kind,
						Swipe: story.NewSwipe{Text: text, State: baseState},
					})
				}
				_, err := tx.SaveText(batch...)
				return err
			}))

			fullMsgs, err := e.store.Story(ctx, e.gid)
			storetest.WantOK(t, "full Story", err)
			if tc.withMemory {
				storetest.WantOK(t, "seed memory entries", e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
					mid := len(fullMsgs) / 2
					_, err := tx.SaveMemoryEntries(fullMsgs[mid].ID, 0, []story.NewMemoryEntry{
						{
							FirstMessageID: fullMsgs[0].ID,
							LastMessageID:  fullMsgs[mid-1].ID,
							StoryTime:      "Evening",
							Place:          "Hall",
							TookPart:       []string{"Aria"},
							WhatHappened:   "Crossed the hall and spoke with Aria.",
						},
					})
					return err
				}))
			}

			// Compute full-story reference cut directly from complete Store.Story.
			g, err := e.store.Game(ctx, e.gid)
			storetest.WantOK(t, "Game", err)
			w, err := storyview.LoadWorld(ctx, e.store, g.WorldKey)
			storetest.WantOK(t, "World", err)
			persona, err := e.store.Persona(ctx, g.PersonaKey)
			storetest.WantOK(t, "Persona", err)
			mem, cards, players, err := storyview.LoadStoryAnnotations(ctx, e.store, e.gid)
			storetest.WantOK(t, "Annotations", err)
			sysPreset, err := e.store.Preset(ctx, g.Settings.Presets.System)
			storetest.WantOK(t, "System Preset", err)
			conn, ok := cfg.SlotConnection(preset.System)
			if !ok {
				t.Fatal("missing system connection")
			}

			fullRows := story.Rows(fullMsgs)
			fullHist := make([]prompt.HistoryMessage, len(fullRows))
			for i, r := range fullRows {
				role := ports.RoleUser
				if story.IsNarrationKind(r.Kind) {
					role = ports.RoleAssistant
				}
				fullHist[i] = prompt.HistoryMessage{ID: r.ID, Role: role, Text: r.Text}
			}
			last := fullMsgs[len(fullMsgs)-1]
			plan := storyview.PlanNextStep(last.Kind)
			if plan.NeedsStandIn {
				fullHist = append(fullHist, prompt.HistoryMessage{
					ID: last.ID + 1, Role: ports.RoleUser, Text: storyview.StandInActionText(),
				})
			}
			lastState := last.Swipes[last.ActiveSwipeIndex].State
			room, _ := lastState.Room(w.Map)
			var present []world.Character
			for _, cid := range lastState.CharactersPresent {
				if c, ok := w.Character(cid); ok {
					present = append(present, c)
				}
			}
			var nudges []string
			for _, tr := range rules.DueNudges(lastState, w) {
				nudges = append(nudges, tr.Nudge)
			}
			fullNarration := prompt.Narration{
				World:                   w,
				Persona:                 persona,
				Perspective:             string(g.Settings.Perspective),
				Tense:                   string(g.Settings.Tense),
				Room:                    room,
				Present:                 present,
				StartPremise:            fullMsgs[0].Swipes[fullMsgs[0].ActiveSwipeIndex].StartPremise,
				History:                 fullHist,
				AuthorsNote:             g.Settings.AuthorsNote,
				ObjectiveProgress:       lastState.Objectives,
				Nudges:                  nudges,
				MemoryEntries:           mem,
				CardChanges:             cards,
				PlayerChanges:           players,
				LoadedEntries:           lastState.LoadedEntries,
				HeldByRepeatingTriggers: lastState.HeldByRepeatingTriggers,
				Preset:                  sysPreset,
			}
			if plan.NeedsStandIn {
				fullNarration.Action = storyview.StandInActionText()
			}
			budget := prompt.BudgetOf(conn)
			fullReserved := prompt.ReserveCut(fullNarration, budget)
			fullInsp := prompt.InspectWithCut(fullNarration, budget, fullReserved)

			guarded := &forbidStoryStore{Store: e.store}
			guardedSV := storyview.New(guarded)

			gotNext, err := guardedSV.NextNarratorPrompt(ctx, e.gid, "")
			storetest.WantOK(t, "NextNarratorPrompt", err)
			if guarded.storyCalls != 0 {
				t.Fatalf("NextNarratorPrompt called Store.Story %d times, want 0", guarded.storyCalls)
			}
			if gotNext.Inspection.KeptFrom != fullInsp.KeptFrom {
				t.Fatalf("KeptFrom = %d, want full-story %d", gotNext.Inspection.KeptFrom, fullInsp.KeptFrom)
			}
			if !reflect.DeepEqual(gotNext.Inspection.Built.Messages, fullInsp.Built.Messages) {
				t.Fatalf("Built.Messages mismatch between windowed and full-story cuts:\ngot:  %+v\nwant: %+v", gotNext.Inspection.Built.Messages, fullInsp.Built.Messages)
			}

			gotStartID, err := guardedSV.HistoryStartMessageID(ctx, e.gid)
			storetest.WantOK(t, "HistoryStartMessageID", err)
			if guarded.storyCalls != 0 {
				t.Fatalf("HistoryStartMessageID called Store.Story %d times, want 0", guarded.storyCalls)
			}
			var wantStartID *ident.MessageID
			if fullInsp.KeptFrom > 0 && fullInsp.KeptFrom < len(fullRows) {
				id := fullRows[fullInsp.KeptFrom].ID
				wantStartID = &id
			}
			if (gotStartID == nil) != (wantStartID == nil) || (gotStartID != nil && *gotStartID != *wantStartID) {
				t.Fatalf("HistoryStartMessageID = %v, want %v", gotStartID, wantStartID)
			}

			// Verify multi-candidate PlanWindowedCuts (System + Impersonate) and EnsureRowsFrom
			// match full-story ReserveCut without calling Store.Story.
			outline, err := guarded.StoryOutline(ctx, e.gid)
			storetest.WantOK(t, "StoryOutline", err)
			impPreset, err := guarded.Preset(ctx, g.Settings.Presets.Impersonate)
			storetest.WantOK(t, "Impersonate Preset", err)
			impConn, ok := cfg.SlotConnection(preset.Impersonate)
			if !ok {
				t.Fatal("missing impersonate connection")
			}
			planned, err := storyview.PlanWindowedCuts(ctx, guarded, storyview.CutInput{
				GameID:        e.gid,
				GameSettings:  storyview.SettingsSnapshotOf(g),
				World:         w,
				Persona:       persona,
				Room:          room,
				State:         lastState,
				Outline:       outline,
				MemoryEntries: mem,
				CardChanges:   cards,
				PlayerChanges: players,
			}, []storyview.CutCandidate{
				{Kind: preset.System, Preset: sysPreset, Connection: conn, UseStandIn: plan.NeedsStandIn},
				{Kind: preset.Impersonate, Preset: impPreset, Connection: impConn, Impersonate: true},
			})
			storetest.WantOK(t, "PlanWindowedCuts", err)
			if len(planned.Results) != 2 || planned.Results[0].Reserved.Cut().KeptFrom() != fullInsp.KeptFrom {
				t.Fatalf("PlanWindowedCuts System KeptFrom = %d, want %d", planned.Results[0].Reserved.Cut().KeptFrom(), fullInsp.KeptFrom)
			}
			impFullNarration := fullNarration
			impFullNarration.Impersonate = true
			impFullNarration.Preset = impPreset
			impFullNarration.Action = ""
			impFullNarration.History = fullHist[:len(fullRows)]
			impFullCut := prompt.ReserveCut(impFullNarration, prompt.BudgetOf(impConn))
			if gotImpKept := planned.Results[1].Reserved.Cut().KeptFrom(); gotImpKept != impFullCut.Cut().KeptFrom() {
				t.Fatalf("PlanWindowedCuts Impersonate KeptFrom = %d, want %d", gotImpKept, impFullCut.Cut().KeptFrom())
			}
			if planned.WindowStart > 2 {
				wantIdx := planned.WindowStart - 2
				storetest.WantOK(t, "EnsureRowsFrom", planned.EnsureRowsFrom(ctx, guarded, e.gid, wantIdx))
				if planned.Rows[wantIdx].Text != fullRows[wantIdx].Text {
					t.Fatalf("EnsureRowsFrom row[%d] text = %q, want %q", wantIdx, planned.Rows[wantIdx].Text, fullRows[wantIdx].Text)
				}
			}
			if guarded.storyCalls != 0 {
				t.Fatalf("PlanWindowedCuts/EnsureRowsFrom called Store.Story %d times, want 0", guarded.storyCalls)
			}
		})
	}
}
