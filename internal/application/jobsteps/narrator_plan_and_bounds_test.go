package jobsteps

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestActiveSwipeStateBoundsCheck(t *testing.T) {
	t.Parallel()
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: -1, Swipes: []story.Swipe{{}}}); ok {
		t.Fatal("expected false for negative ActiveSwipeIndex")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 1, Swipes: []story.Swipe{{}}}); ok {
		t.Fatal("expected false for out-of-range ActiveSwipeIndex")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 0}); ok {
		t.Fatal("expected false for empty Swipes")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 0, Swipes: []story.Swipe{{}}}); !ok {
		t.Fatal("expected true for valid ActiveSwipeIndex")
	}
}

func TestCutFloorOfBoundaries(t *testing.T) {
	t.Parallel()
	hist := []prompt.HistoryMessage{{ID: 10}, {ID: 20}, {ID: 30}}

	cases := []struct {
		name            string
		keptFrom        int
		hist            []prompt.HistoryMessage
		savedCount      int
		hasPendingInput bool
		want            jobspec.CutFloor
	}{
		{
			name:     "keptFrom zero means no cut",
			keptFrom: 0, hist: hist, savedCount: 2, hasPendingInput: true,
			want: jobspec.CutFloor{NoCut: true},
		},
		{
			name:     "keptFrom below both savedCount and len(hist) picks message ID",
			keptFrom: 1, hist: hist, savedCount: 2, hasPendingInput: true,
			want: jobspec.CutFloor{Message: 20},
		},
		{
			name:     "keptFrom equals savedCount with pending input uses pending input",
			keptFrom: 2, hist: hist, savedCount: 2, hasPendingInput: true,
			want: jobspec.CutFloor{UsePendingInput: true},
		},
		{
			name:     "keptFrom equals savedCount without pending input uses current",
			keptFrom: 2, hist: hist, savedCount: 2, hasPendingInput: false,
			want: jobspec.CutFloor{UseCurrent: true},
		},
		{
			name:     "keptFrom below savedCount but equal to len(hist) uses current",
			keptFrom: 2, hist: hist[:2], savedCount: 3, hasPendingInput: true,
			want: jobspec.CutFloor{UseCurrent: true},
		},
		{
			name:     "keptFrom above savedCount with pending input uses current",
			keptFrom: 3, hist: hist, savedCount: 2, hasPendingInput: true,
			want: jobspec.CutFloor{UseCurrent: true},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := cutFloorOf(tc.keptFrom, tc.hist, tc.savedCount, tc.hasPendingInput); got != tc.want {
				t.Fatalf("cutFloorOf = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestResolveCutFloor(t *testing.T) {
	t.Parallel()
	if got := resolveCutFloor(jobspec.CutFloor{NoCut: true, Message: 5}, 9); got != 0 {
		t.Fatalf("NoCut resolved to %d, want 0", got)
	}
	if got := resolveCutFloor(jobspec.CutFloor{Message: 5}, 9); got != 5 {
		t.Fatalf("Message resolved to %d, want 5", got)
	}
	if got := resolveCutFloor(jobspec.CutFloor{UseCurrent: true}, 9); got != 9 {
		t.Fatalf("UseCurrent resolved to %d, want 9", got)
	}
	if got := resolveCutFloor(jobspec.CutFloor{}, 9); got != 9 {
		t.Fatalf("zero CutFloor resolved to %d, want 9", got)
	}
}

func TestPreviousInput(t *testing.T) {
	t.Parallel()
	if got := previousInput(nil); got != "" {
		t.Fatalf("previousInput(nil) = %q, want empty", got)
	}
	if got := previousInput([]story.Row{{Kind: story.MessageTypedInput, Text: "open door"}}); got != "open door" {
		t.Fatalf("previousInput(typed) = %q, want open door", got)
	}
	if got := previousInput([]story.Row{{Kind: story.MessageNarration, Text: "narr"}}); got != "" {
		t.Fatalf("previousInput(narration) = %q, want empty", got)
	}
}

func TestLoadedForCallRules(t *testing.T) {
	t.Parallel()
	w := world.World{
		Lorebook: world.Lorebook{
			Entries: []world.LoreEntry{
				{Key: "action_lore", Mode: world.LoadKeyed, Keys: []string{"amber"}},
				{Key: "guide_lore", Mode: world.LoadKeyed, Keys: []string{"lantern"}},
			},
		},
	}

	// Impersonate scans action at last history ID.
	loaded := loadedForCall(jobspec.CallImpersonate, narratorSpec{
		impersonate: true, action: "amber", history: []prompt.HistoryMessage{{ID: 11}},
	}, w, nil)
	if at, ok := loaded.Lore["action_lore"]; !ok || at != 11 || len(loaded.Lore) != 1 {
		t.Fatalf("impersonate loaded = %+v, want action_lore at 11", loaded.Lore)
	}

	// Narration (non-retry) scans action at last history ID.
	loaded = loadedForCall(jobspec.CallNarration, narratorSpec{
		callKind: story.CallNarration, action: "amber", history: []prompt.HistoryMessage{{ID: 12}},
	}, w, nil)
	if at, ok := loaded.Lore["action_lore"]; !ok || at != 12 || len(loaded.Lore) != 1 {
		t.Fatalf("narration loaded = %+v, want action_lore at 12", loaded.Lore)
	}

	// Retry of narration with prior typed action must NOT re-scan action; it scans guide if present.
	loaded = loadedForCall(jobspec.CallRetry, narratorSpec{
		callKind: story.CallNarration, action: "amber", guide: "lantern",
		history: []prompt.HistoryMessage{{ID: 13}},
	}, w, []story.Row{{ID: 99}})
	if at, ok := loaded.Lore["guide_lore"]; !ok || at != 13 || len(loaded.Lore) != 1 {
		t.Fatalf("retry with guide loaded = %+v, want only guide_lore at 13", loaded.Lore)
	}

	// Retry of narration with prior typed action and no guide scans nothing.
	loaded = loadedForCall(jobspec.CallRetry, narratorSpec{
		callKind: story.CallNarration, action: "amber",
		history: []prompt.HistoryMessage{{ID: 13}},
	}, w, []story.Row{{ID: 99}})
	if len(loaded.Lore) != 0 {
		t.Fatalf("retry without guide loaded = %+v, want empty", loaded.Lore)
	}

	// Guide action without spec.action scans guide.
	loaded = loadedForCall(jobspec.CallNarration, narratorSpec{
		callKind: story.CallNarration, guide: "lantern",
		history: []prompt.HistoryMessage{{ID: 14}},
	}, w, nil)
	if at, ok := loaded.Lore["guide_lore"]; !ok || at != 14 || len(loaded.Lore) != 1 {
		t.Fatalf("guide loaded = %+v, want guide_lore at 14", loaded.Lore)
	}

	// Blank scanText does not match anything.
	loaded = loadedForCall(jobspec.CallNarration, narratorSpec{
		callKind: story.CallNarration, guide: "   ",
		history: []prompt.HistoryMessage{{ID: 15}},
	}, w, nil)
	if len(loaded.Lore) != 0 {
		t.Fatalf("blank guide loaded = %+v, want empty", loaded.Lore)
	}
}

func TestPlanNarratorEdgeCases(t *testing.T) {
	t.Parallel()
	startState := story.SwipeState{CurrentRoomID: "hall"}

	// Out-of-bounds active swipe index returns error (does not panic on == len).
	for _, idx := range []int{-1, 1} {
		_, err := planNarrator(jobspec.Call{Kind: jobspec.CallNarration}, []story.Message{
			{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: idx, Swipes: []story.Swipe{{State: startState}}},
		})
		if err == nil {
			t.Fatalf("ActiveSwipeIndex=%d: expected error", idx)
		}
	}

	msgsWithEvent := []story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "open", State: startState}}},
		{ID: 2, Kind: story.MessageEventNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{
			Text: "ev", State: story.SwipeState{CurrentRoomID: "vault"},
			EventRecord: &story.EventRecord{TriggerKey: "bell", Direction: "toll"},
		}}},
	}

	// CallEvent falls back to lastActive.EventRecord when State.EventRecord is nil, and errors when both nil.
	spec, err := planNarrator(jobspec.Call{Kind: jobspec.CallEvent}, msgsWithEvent)
	if err != nil || spec.eventDir != "toll" || spec.eventTrigger != "bell" {
		t.Fatalf("CallEvent fallback spec=%+v err=%v", spec, err)
	}
	_, err = planNarrator(jobspec.Call{Kind: jobspec.CallEvent}, []story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "open", State: startState}}},
	})
	if err == nil {
		t.Fatal("CallEvent with no event record: expected error")
	}

	// CallRetry on MessageEventNarration without EventRecord errors cleanly.
	_, err = planNarrator(jobspec.Call{Kind: jobspec.CallRetry}, []story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "open", State: startState}}},
		{ID: 2, Kind: story.MessageEventNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "ev", State: startState}}},
	})
	if err == nil {
		t.Fatal("CallRetry on event without EventRecord: expected error")
	}

	// CallRetry on MessageNarration following MessageTypedInput keeps previousInput in spec.action.
	spec, err = planNarrator(jobspec.Call{Kind: jobspec.CallRetry}, []story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "open", State: startState}}},
		{ID: 2, Kind: story.MessageTypedInput, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "knock", State: startState}}},
		{ID: 3, Kind: story.MessageNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "creak", GuideDirection: "soft", State: startState}}},
	})
	if err != nil || spec.action != "knock" || spec.guide != "soft" {
		t.Fatalf("CallRetry(narration) spec=%+v err=%v", spec, err)
	}

	// CallDraft sets impersonate true only for MessageImpersonateInput.
	impMsgs := []story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "open", State: startState}}},
		{ID: 2, Kind: story.MessageImpersonateInput, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "say hi", State: startState}}},
	}
	spec, err = planNarrator(jobspec.Call{Kind: jobspec.CallDraft}, impMsgs)
	if err != nil || !spec.impersonate {
		t.Fatalf("CallDraft(impersonate) spec.impersonate=%v err=%v", spec.impersonate, err)
	}
	narrMsgs := []story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "open", State: startState}}},
		{ID: 2, Kind: story.MessageNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Text: "reply", State: startState}}},
	}
	spec, err = planNarrator(jobspec.Call{Kind: jobspec.CallDraft}, narrMsgs)
	if err != nil || spec.impersonate {
		t.Fatalf("CallDraft(narration) spec.impersonate=%v err=%v", spec.impersonate, err)
	}
}

func TestEventTriggerOfAndConvertStoryBounds(t *testing.T) {
	t.Parallel()
	ev := &story.EventRecord{TriggerKey: "bell"}

	if got := eventTriggerOf(story.Message{
		Kind: story.MessageNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{EventRecord: ev}},
	}); got != "" {
		t.Fatalf("non-event message returned trigger %q", got)
	}
	if got := eventTriggerOf(story.Message{
		Kind: story.MessageEventNarration, ActiveSwipeIndex: -1, Swipes: []story.Swipe{{EventRecord: ev}},
	}); got != "" {
		t.Fatalf("negative swipe index returned trigger %q", got)
	}
	if got := eventTriggerOf(story.Message{
		Kind: story.MessageEventNarration, ActiveSwipeIndex: 1, Swipes: []story.Swipe{{EventRecord: ev}},
	}); got != "" {
		t.Fatalf("out-of-range swipe index returned trigger %q", got)
	}
	if got := eventTriggerOf(story.Message{
		Kind: story.MessageEventNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{EventRecord: ev}},
	}); got != "bell" {
		t.Fatalf("valid event trigger = %q, want bell", got)
	}

	converted := convertStory([]story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{State: story.SwipeState{EventRecord: ev}}}},
		{ID: 2, Kind: story.MessageNarration, ActiveSwipeIndex: -1, Swipes: []story.Swipe{{}}},
		{ID: 3, Kind: story.MessageNarration, ActiveSwipeIndex: 1, Swipes: []story.Swipe{{}}},
	}, nil)
	if converted[0].Active != 1 || !converted[0].HasEvent {
		t.Fatalf("converted[0] = %+v, want Active=1 HasEvent=true", converted[0])
	}
	if converted[1].HasEvent || converted[2].HasEvent {
		t.Fatalf("out-of-bounds swipes reported HasEvent: %+v", converted)
	}
}
