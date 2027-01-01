package render

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestStoryHistoryTimelinePlacesRulerTicksAcrossMessageRange(t *testing.T) {
	t.Parallel()
	cases := []struct {
		total int
		want  []int
	}{
		{0, nil},
		{1, []int{1}},
		{10, []int{1, 10}},
		{11, []int{1, 3, 6, 8, 11}},
		{20, []int{1, 5, 10, 15, 20}},
	}
	for _, tc := range cases {
		got := storyHistoryTicks(tc.total)
		if !slices.Equal(got, tc.want) {
			t.Errorf("storyHistoryTicks(%d) = %v, want %v", tc.total, got, tc.want)
		}
	}
}

func TestStoryHistoryAssignsCharacterDotClassesWithinPalette(t *testing.T) {
	t.Parallel()
	if got := storyHistoryTagDotClass(0); got != "" {
		t.Errorf("slot 0 = %q, want empty", got)
	}
	if got := storyHistoryTagDotClass(1); got != "story-history-char-dot-1" {
		t.Errorf("slot 1 = %q", got)
	}
	last := views.CharacterTagPaletteCount
	wantLast := fmt.Sprintf("story-history-char-dot-%d", last)
	if got := storyHistoryTagDotClass(last); got != wantLast {
		t.Errorf("slot %d = %q, want %q", last, got, wantLast)
	}
	if got := storyHistoryTagDotClass(last + 1); got != "" {
		t.Errorf("slot %d = %q, want empty", last+1, got)
	}
}

func TestStoryHistoryFormatsMemoryWritesCutsAndCardChanges(t *testing.T) {
	t.Parallel()
	if got := renderStoryHistoryMemoryWrite(nil); got != nil {
		t.Fatalf("nil input gave %+v, want nil", got)
	}

	empty := renderStoryHistoryMemoryWrite(&views.StoryHistoryMemoryWrite{OwningIndex: 5})
	if empty.SummaryText != "" || empty.CardChangeBadge != "" || empty.HistoryCut != nil {
		t.Fatalf("empty write = %+v", empty)
	}

	cardsOnly := renderStoryHistoryMemoryWrite(&views.StoryHistoryMemoryWrite{
		OwningIndex: 3,
		CardChanges: []views.StoryHistoryCardChange{
			{TargetName: "Bob", Field: story.FieldRelationship, PartnerName: "Amy"},
			{TargetName: "Bob", Field: story.FieldRelationship},
			{TargetName: "Bob", Field: story.FieldScenario, PartnerName: "Amy"},
		},
	})
	if cardsOnly.SummaryText != "Card changes written" {
		t.Errorf("cardsOnly.SummaryText = %q", cardsOnly.SummaryText)
	}
	if cardsOnly.CardChangeBadge != "3 Card changes" {
		t.Errorf("cardsOnly.CardChangeBadge = %q", cardsOnly.CardChangeBadge)
	}
	if got := cardsOnly.CardChanges[0].FieldLabel; got != "Relationship (Amy)" {
		t.Errorf("relationship with partner = %q", got)
	}
	if got := cardsOnly.CardChanges[1].FieldLabel; got != "Relationship" {
		t.Errorf("relationship without partner = %q", got)
	}
	if got := cardsOnly.CardChanges[2].FieldLabel; got != "Scenario" {
		t.Errorf("scenario with partner = %q", got)
	}

	entriesAndCut := renderStoryHistoryMemoryWrite(&views.StoryHistoryMemoryWrite{
		OwningIndex: 4,
		Entries:     []views.StoryHistoryMemoryEntry{{FirstIndex: 1, LastIndex: 2, WhatHappened: "Met."}},
		CardChanges: []views.StoryHistoryCardChange{{TargetName: "Bob", Field: story.FieldRole}},
		HistoryCut: &views.StoryHistoryCutDetails{
			FirstLeftIndex:    1,
			LastLeftIndex:     2,
			LeftCount:         2,
			DroppedLore:       []views.StoryHistoryDroppedItem{{Name: "Sigil"}},
			DroppedCharacters: []views.StoryHistoryDroppedItem{{Name: "Bob"}},
		},
	})
	if entriesAndCut.SummaryText != "Added 1 entry (#1–#2) · 2 Messages left History space · 2 dropped" {
		t.Errorf("entriesAndCut.SummaryText = %q", entriesAndCut.SummaryText)
	}
	if entriesAndCut.CardChangeBadge != "1 Card change" {
		t.Errorf("entriesAndCut.CardChangeBadge = %q", entriesAndCut.CardChangeBadge)
	}

	charOnlyCut := renderStoryHistoryMemoryWrite(&views.StoryHistoryMemoryWrite{
		HistoryCut: &views.StoryHistoryCutDetails{
			LeftCount:         1,
			DroppedCharacters: []views.StoryHistoryDroppedItem{{Name: "Bob"}},
		},
	})
	if charOnlyCut.SummaryText != "1 Message left History space · 1 dropped" {
		t.Errorf("charOnlyCut.SummaryText = %q", charOnlyCut.SummaryText)
	}

	noDropsCut := renderStoryHistoryMemoryWrite(&views.StoryHistoryMemoryWrite{
		HistoryCut: &views.StoryHistoryCutDetails{LeftCount: 1},
	})
	if noDropsCut.SummaryText != "1 Message left History space" {
		t.Errorf("noDropsCut.SummaryText = %q", noDropsCut.SummaryText)
	}
}

func TestStoryHistoryStateHeaderMarksStoryStartAndCharactersPresent(t *testing.T) {
	t.Parallel()
	if got := renderStoryHistoryStateHeader(1, nil); got != nil {
		t.Fatalf("nil header gave %+v, want nil", got)
	}
	h := &views.StoryHistoryStateHeader{
		RoomName:          "Roof",
		RegionName:        "Upper",
		AddedRoom:         true,
		CharactersPresent: []views.StoryHistoryCharacterTag{{Name: "Bob", ColorSlot: 1}},
	}
	first := renderStoryHistoryStateHeader(1, h)
	if !first.StoryStart {
		t.Errorf("index 1 StoryStart = false, want true")
	}
	if len(first.CharactersPresent) != 1 || first.CharactersPresent[0].DotClass != "story-history-char-dot-1" {
		t.Errorf("CharactersPresent = %+v", first.CharactersPresent)
	}
	second := renderStoryHistoryStateHeader(2, h)
	if second.StoryStart {
		t.Errorf("index 2 StoryStart = true, want false")
	}
}

func elementSpan(t *testing.T, html, attr, openTag, closeTag string) string {
	t.Helper()
	idx := strings.Index(html, attr)
	if idx < 0 {
		t.Fatalf("missing element with %s", attr)
	}
	start := strings.LastIndex(html[:idx], openTag)
	if start < 0 {
		t.Fatalf("missing %s before %s", openTag, attr)
	}
	end := strings.Index(html[idx:], closeTag)
	if end < 0 {
		t.Fatalf("missing %s after %s", closeTag, attr)
	}
	return html[start : idx+end+len(closeTag)]
}

func TestStoryHistoryRenderBranches(t *testing.T) {
	t.Parallel()
	r := newTestRenderer(t)

	t.Run("default page size when non-positive", func(t *testing.T) {
		t.Parallel()
		html, err := r.StoryHistory(views.StoryHistory{
			Page:          1,
			TotalPages:    2,
			PageSize:      0,
			TotalMessages: views.StoryWindowSize + 5,
			FirstIndex:    1,
			LastIndex:     views.StoryWindowSize,
			HasNext:       true,
			PreviousPage:  1,
			NextPage:      2,
			Timeline: views.StoryHistoryTimeline{
				EventMarkers: []views.StoryHistoryEventMarker{
					{Index: views.StoryWindowSize + 1, MessageID: 51, EventName: "Dawn"},
				},
			},
			Entries: []views.StoryHistoryEntry{{
				Index: 1, ID: 1, Kind: story.MessageNarration, LogType: "narration", KindLabel: "Narration", Text: "Start.",
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		wantPrev := fmt.Sprintf("← Previous %d", views.StoryWindowSize)
		wantNext := fmt.Sprintf("Next %d →", views.StoryWindowSize)
		for _, want := range []string{wantPrev, wantNext} {
			if !strings.Contains(html, want) {
				t.Errorf("missing %q", want)
			}
		}
		ev51 := elementSpan(t, html, `data-jump-index="51"`, "<button", "</button>")
		for _, want := range []string{`data-jump-page="2"`, `#51`, `Dawn`} {
			if !strings.Contains(ev51, want) {
				t.Errorf("event marker 51 missing %q: %s", want, ev51)
			}
		}
		msg1 := elementSpan(t, html, `id="history-msg-1"`, "<article", "</article>")
		if strings.Contains(msg1, "is-event") {
			t.Errorf("non-event narration marked as event: %s", msg1)
		}
		if !strings.Contains(msg1, "Narration") || !strings.Contains(msg1, "Start.") {
			t.Errorf("message 1 missing expected content: %s", msg1)
		}
	})

	t.Run("memory marker target page boundaries", func(t *testing.T) {
		t.Parallel()
		html, err := r.StoryHistory(views.StoryHistory{
			Page:          1,
			TotalPages:    2,
			PageSize:      10,
			TotalMessages: 15,
			FirstIndex:    1,
			LastIndex:     10,
			HasNext:       true,
			PreviousPage:  1,
			NextPage:      2,
			Timeline: views.StoryHistoryTimeline{
				MemoryMarkers: []views.StoryHistoryMemoryMarker{
					{Index: 10, MessageID: 10, EntryCount: 0, HasCardChanges: true},
					{Index: 11, MessageID: 11, EntryCount: 2, FirstIndex: 8, LastIndex: 9, HasCardChanges: false},
				},
			},
			Entries: []views.StoryHistoryEntry{{
				Index: 1, ID: 1, Kind: story.MessageNarration, LogType: "narration", KindLabel: "Narration", Text: "One.",
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		mw10 := elementSpan(t, html, `data-jump-memory="10"`, "<button", "</button>")
		for _, want := range []string{`data-jump-page="1"`, `#10`, `Card change`} {
			if !strings.Contains(mw10, want) {
				t.Errorf("memory marker 10 missing %q: %s", want, mw10)
			}
		}
		mw11 := elementSpan(t, html, `data-jump-memory="11"`, "<button", "</button>")
		for _, want := range []string{`data-jump-page="2"`, `#11`, `2 entries`, `#8–#9`} {
			if !strings.Contains(mw11, want) {
				t.Errorf("memory marker 11 missing %q: %s", want, mw11)
			}
		}
		if strings.Contains(mw11, "Card change") {
			t.Errorf("memory marker 11 unexpectedly mentions Card change: %s", mw11)
		}
	})

	t.Run("event markers bands image filtering swipes and headers", func(t *testing.T) {
		t.Parallel()
		html, err := r.StoryHistory(views.StoryHistory{
			Page:          1,
			TotalPages:    2,
			PageSize:      10,
			TotalMessages: 15,
			FirstIndex:    1,
			LastIndex:     10,
			HasNext:       true,
			PreviousPage:  1,
			NextPage:      2,
			Timeline: views.StoryHistoryTimeline{
				RoomBands: []views.StoryHistoryRoomBand{
					{RoomName: "Roof", RegionName: "Upper", StartIndex: 1, EndIndex: 8},
					{RoomName: "Loft", StartIndex: 9, EndIndex: 15},
				},
				EventMarkers: []views.StoryHistoryEventMarker{
					{Index: 10, MessageID: 10, EventName: "Bell", RoomName: "Roof"},
					{Index: 11, MessageID: 11, EventName: "Alarm"},
				},
			},
			Entries: []views.StoryHistoryEntry{
				{
					Index: 1, ID: 1, Kind: story.MessageOpeningNarration, LogType: "narration", KindLabel: "Opening",
					Text: "Look:\n\n![shown](shown.png)", ShowsImages: true,
					SwipeCount: 2, ActiveSwipeIndex: 1,
					StateHeader: &views.StoryHistoryStateHeader{
						RoomName: "Roof", RegionName: "Upper",
						CharactersPresent: []views.StoryHistoryCharacterTag{{Name: "Bob", ColorSlot: 1}},
					},
				},
				{
					Index: 2, ID: 2, Kind: story.MessageEventNarration, LogType: "narration", KindLabel: "Event",
					EventHeader: "Bell",
					Text:        "Hidden:\n\n![hidden](hidden.png)", ShowsImages: false,
					SwipeCount: 1, ActiveSwipeIndex: 0,
					StateHeader: &views.StoryHistoryStateHeader{RoomName: "Loft"},
					MemoryWrite: &views.StoryHistoryMemoryWrite{
						OwningIndex: 2, OwningMessageID: 2,
						CardChanges: []views.StoryHistoryCardChange{{
							SourceIndex: 1, TargetName: "Bob", Field: story.FieldRelationship, PartnerName: "Amy",
							ReplacedText: "Strangers", NewText: "Allies",
						}},
					},
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		band1 := elementSpan(t, html, `data-start="1"`, "<span", "</span>")
		if !strings.Contains(band1, "Roof") || !strings.Contains(band1, "Upper") {
			t.Errorf("band 1 missing room/region: %s", band1)
		}
		band2 := elementSpan(t, html, `data-start="9"`, "<span", "</span>")
		if !strings.Contains(band2, "Loft") || strings.Contains(band2, "(") {
			t.Errorf("band 2 = %s", band2)
		}
		ev10 := elementSpan(t, html, `data-jump-index="10"`, "<button", "</button>")
		for _, want := range []string{`data-jump-page="1"`, `#10`, `Bell`, `Roof`} {
			if !strings.Contains(ev10, want) {
				t.Errorf("event marker 10 missing %q: %s", want, ev10)
			}
		}
		ev11 := elementSpan(t, html, `data-jump-index="11"`, "<button", "</button>")
		for _, want := range []string{`data-jump-page="2"`, `#11`, `Alarm`} {
			if !strings.Contains(ev11, want) {
				t.Errorf("event marker 11 missing %q: %s", want, ev11)
			}
		}
		if strings.Contains(ev11, "(") {
			t.Errorf("event marker 11 without room should omit parens: %s", ev11)
		}
		msg1 := elementSpan(t, html, `id="history-msg-1"`, "<article", "</article>")
		if strings.Contains(msg1, "is-event") {
			t.Errorf("opening message marked as event: %s", msg1)
		}
		msg2 := elementSpan(t, html, `id="history-msg-2"`, "<article", "</article>")
		if !strings.Contains(msg2, "is-event") || !strings.Contains(msg2, "Bell") {
			t.Errorf("event message missing event marker or header: %s", msg2)
		}
		for _, want := range []string{
			`<img src="shown.png"`,
			`Swipe 2 / 2`,
			`· Story start`,
			`Alone`,
			`Card changes written`,
			`1 Card change`,
			`Relationship (Amy)`,
		} {
			if !strings.Contains(html, want) {
				t.Errorf("missing %q", want)
			}
		}
		if strings.Contains(html, `hidden.png`) {
			t.Errorf("ShowsImages=false should filter out image markdown: %s", html)
		}
		if strings.Contains(html, `Swipe 1 / 1`) {
			t.Errorf("single swipe should not render swipe badge")
		}
	})
}
