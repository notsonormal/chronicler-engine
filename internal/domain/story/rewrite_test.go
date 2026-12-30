package story_test

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func entryNames(entries []story.MemoryEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.WhatHappened
	}
	return out
}

func changeNames(changes []story.CardChange) []string {
	out := make([]string, len(changes))
	for i, c := range changes {
		out[i] = c.NewText
	}
	return out
}

func msgPtr(id ident.MessageID) *ident.MessageID { return &id }
func intPtr(i int) *int                          { return &i }

func TestKeptByDraftKeepsEntriesBeforeTheRewrittenMessageAndDropsItsOwnScene(t *testing.T) {
	t.Parallel()
	const last = ident.MessageID(5)
	entries := []story.MemoryEntry{
		{WhatHappened: "earlier-message", OwningMessageID: 2, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: 2},
		{WhatHappened: "earlier-scene", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: 4},
		{WhatHappened: "own-scene", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: last},
		{WhatHappened: "past-the-end", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: last + 1},
		{WhatHappened: "gone-start-before", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 99998, LastMessageID: 4},
		{WhatHappened: "gone-end-at", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: 99999},
		{WhatHappened: "gone-start-and-end", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 99998, LastMessageID: 99999},
	}
	kept, _ := story.KeptByDraft(entries, nil, last)
	want := []string{"earlier-message", "earlier-scene", "gone-start-before"}
	if got := entryNames(kept); !slices.Equal(got, want) {
		t.Fatalf("KeptByDraft entries = %v, want %v", got, want)
	}
}

func TestKeptByDraftAppliesCardChangeSourceAndMemoryRules(t *testing.T) {
	t.Parallel()
	const last = ident.MessageID(5)

	t.Run("without memory entries on the rewritten Swipe", func(t *testing.T) {
		t.Parallel()
		entries := []story.MemoryEntry{
			{WhatHappened: "earlier", OwningMessageID: 2, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: 2},
		}
		changes := []story.CardChange{
			{NewText: "unowned", SourceMessageID: 0},
			{NewText: "earlier-message", OwningMessageID: msgPtr(2), OwningSwipeIndex: intPtr(0), SourceMessageID: 1},
			{NewText: "owned-source-before", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: 4},
			{NewText: "owned-source-zero", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: 0},
			{NewText: "owned-source-at", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: last},
			{NewText: "owned-source-after", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: last + 1},
			{NewText: "owner-after", OwningMessageID: msgPtr(last + 1), OwningSwipeIndex: intPtr(0), SourceMessageID: 1},
		}
		_, kept := story.KeptByDraft(entries, changes, last)
		want := []string{"unowned", "earlier-message", "owned-source-before"}
		if got := changeNames(kept); !slices.Equal(got, want) {
			t.Fatalf("KeptByDraft changes = %v, want %v", got, want)
		}
	})

	t.Run("with memory entries on the rewritten Swipe", func(t *testing.T) {
		t.Parallel()
		entries := []story.MemoryEntry{
			{WhatHappened: "kept-entry", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 2, LastMessageID: 3},
			{WhatHappened: "own-entry", OwningMessageID: last, OwningSwipeIndex: 0, FirstMessageID: 1, LastMessageID: last},
		}
		changes := []story.CardChange{
			{NewText: "inside-kept-entry", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: 2},
			{NewText: "inside-own-entry", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: 1},
			{NewText: "outside-entries", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: 4},
			{NewText: "source-zero", OwningMessageID: msgPtr(last), OwningSwipeIndex: intPtr(0), SourceMessageID: 0},
		}
		_, kept := story.KeptByDraft(entries, changes, last)
		want := []string{"inside-kept-entry"}
		if got := changeNames(kept); !slices.Equal(got, want) {
			t.Fatalf("KeptByDraft changes = %v, want %v", got, want)
		}
	})

	t.Run("unowned changes stay even with source zero and no entries", func(t *testing.T) {
		t.Parallel()
		changes := []story.CardChange{
			{NewText: "unowned-zero", SourceMessageID: 0},
			{NewText: "unowned-last", SourceMessageID: last},
		}
		_, kept := story.KeptByDraft(nil, changes, last)
		want := []string{"unowned-zero", "unowned-last"}
		if got := changeNames(kept); !slices.Equal(got, want) {
			t.Fatalf("KeptByDraft changes = %v, want %v", got, want)
		}
	})
}

func TestKeptHistoryCutsByDraft(t *testing.T) {
	t.Parallel()
	const last = ident.MessageID(5)
	cuts := []story.HistoryCutRecord{
		{ID: 1, OwningMessageID: 2, FirstLeftMessageID: 1, LastLeftMessageID: 2},
		{ID: 2, OwningMessageID: last, FirstLeftMessageID: 1, LastLeftMessageID: 4},
		{ID: 3, OwningMessageID: last, FirstLeftMessageID: 1, LastLeftMessageID: last},
		{ID: 4, OwningMessageID: last + 1, FirstLeftMessageID: 1, LastLeftMessageID: 2},
	}
	kept := story.KeptHistoryCutsByDraft(cuts, last)
	if len(kept) != 2 || kept[0].ID != 1 || kept[1].ID != 2 {
		t.Fatalf("KeptHistoryCutsByDraft = %+v, want IDs [1 2]", kept)
	}
}
