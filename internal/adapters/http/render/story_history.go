package render

import (
	"fmt"
	"html/template"
	"math"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/markdown"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

var storyHistoryTagColors = [views.CharacterTagPaletteCount]string{
	"#60a5fa",
	"#34d399",
	"#f472b6",
	"#fbbf24",
	"#a78bfa",
	"#2dd4bf",
	"#fb7185",
	"#f97316",
	"#38bdf8",
	"#a3e635",
}

func storyHistoryTagColor(slot int) string {
	if slot >= 1 && slot <= len(storyHistoryTagColors) {
		return storyHistoryTagColors[slot-1]
	}
	return "#a3a3a3"
}

type storyHistoryBandData struct {
	RoomName   string
	RegionName string
	AddedRoom  bool
	Class      string
	WidthPct   string
	Title      string
	StartIndex int
	EndIndex   int
}

type storyHistoryMarkerData struct {
	Index          int
	MessageID      int64
	TargetPage     int
	LeftPct        string
	Label          string
	HasCardChanges bool
}

type storyHistoryCharTagData struct {
	Name  string
	Color string
}

type storyHistoryStateHeaderData struct {
	RoomName          string
	RegionName        string
	AddedRoom         bool
	StoryStart        bool
	CharactersPresent []storyHistoryCharTagData
}

type storyHistoryMemoryEntryData struct {
	FirstIndex   int
	LastIndex    int
	StoryTime    string
	Place        string
	TookPartText string
	OthersText   string
	WhatHappened string
}

type storyHistoryCardChangeData struct {
	SourceIndex  int
	TargetName   string
	FieldLabel   string
	ReplacedText string
	NewText      string
	Undone       bool
}

type storyHistoryCutData struct {
	RangeText         string
	DroppedLore       []views.StoryHistoryDroppedItem
	DroppedCharacters []views.StoryHistoryDroppedItem
}

type storyHistoryMemoryWriteData struct {
	OwningIndex     int
	OwningMessageID int64
	SummaryText     string
	CardChangeBadge string
	EntriesTitle    string
	Entries         []storyHistoryMemoryEntryData
	CardChanges     []storyHistoryCardChangeData
	HistoryCut      *storyHistoryCutData
}

type storyHistoryEntryData struct {
	Index              int
	ID                 int64
	Time               string
	LogType            string
	KindLabel          string
	SpeakerName        string
	EventHeader        string
	IsEvent            bool
	HTML               template.HTML
	HasMultipleSwipes  bool
	DisplaySwipeNumber int
	SwipeCount         int
	StateHeader        *storyHistoryStateHeaderData
	StartsHistorySpace bool
	MemoryWrite        *storyHistoryMemoryWriteData
}

type storyHistoryData struct {
	HasMessages     bool
	Page            int
	TotalPages      int
	PageSize        int
	TotalMessages   int
	FirstIndex      int
	LastIndex       int
	HasPrevious     bool
	HasNext         bool
	PreviousPage    int
	NextPage        int
	ScrubberReadout string
	BracketLeftPct  string
	BracketWidthPct string
	RoomBands       []storyHistoryBandData
	EventMarkers    []storyHistoryMarkerData
	MemoryMarkers   []storyHistoryMarkerData
	Ticks           []int
	Entries         []storyHistoryEntryData
}

func (r *Renderer) StoryHistory(v views.StoryHistory) (string, error) {
	if v.TotalMessages == 0 {
		return r.run("story-history", storyHistoryData{})
	}
	pageSize := v.PageSize
	if pageSize <= 0 {
		pageSize = views.StoryWindowSize
	}
	total := v.TotalMessages
	leftPct := float64(max(0, v.FirstIndex-1)) / float64(total) * 100
	rawWidthPct := float64(max(1, v.LastIndex-v.FirstIndex+1)) / float64(total) * 100
	widthPct := min(100.0, max(2.4, rawWidthPct))
	clampedLeft := min(leftPct, 100.0-widthPct)

	data := storyHistoryData{
		HasMessages:     true,
		Page:            v.Page,
		TotalPages:      v.TotalPages,
		PageSize:        pageSize,
		TotalMessages:   total,
		FirstIndex:      v.FirstIndex,
		LastIndex:       v.LastIndex,
		HasPrevious:     v.HasPrevious,
		HasNext:         v.HasNext,
		PreviousPage:    v.PreviousPage,
		NextPage:        v.NextPage,
		ScrubberReadout: fmt.Sprintf("Page %d of %d · Messages #%d–#%d", v.Page, v.TotalPages, v.FirstIndex, v.LastIndex),
		BracketLeftPct:  fmt.Sprintf("%.4f", clampedLeft),
		BracketWidthPct: fmt.Sprintf("%.4f", widthPct),
		Ticks:           storyHistoryTicks(total),
	}

	data.RoomBands = make([]storyHistoryBandData, 0, len(v.Timeline.RoomBands))
	for idx, b := range v.Timeline.RoomBands {
		count := max(1, b.EndIndex-b.StartIndex+1)
		bandWidth := float64(count) / float64(total) * 100
		cls := "is-odd"
		if b.AddedRoom {
			cls = "is-added"
		} else if idx%2 == 0 {
			cls = "is-even"
		}
		title := b.RoomName
		if b.RegionName != "" {
			title = fmt.Sprintf("%s (%s)", b.RoomName, b.RegionName)
		}
		data.RoomBands = append(data.RoomBands, storyHistoryBandData{
			RoomName:   b.RoomName,
			RegionName: b.RegionName,
			AddedRoom:  b.AddedRoom,
			Class:      cls,
			WidthPct:   fmt.Sprintf("%.4f", bandWidth),
			Title:      title,
			StartIndex: b.StartIndex,
			EndIndex:   b.EndIndex,
		})
	}

	data.EventMarkers = make([]storyHistoryMarkerData, 0, len(v.Timeline.EventMarkers))
	for _, ev := range v.Timeline.EventMarkers {
		pct := (float64(ev.Index-1) + 0.5) / float64(total) * 100
		label := fmt.Sprintf("#%d · %s", ev.Index, ev.EventName)
		if ev.RoomName != "" {
			label = fmt.Sprintf("#%d · %s (%s)", ev.Index, ev.EventName, ev.RoomName)
		}
		data.EventMarkers = append(data.EventMarkers, storyHistoryMarkerData{
			Index:      ev.Index,
			MessageID:  int64(ev.MessageID),
			TargetPage: (ev.Index-1)/pageSize + 1,
			LeftPct:    fmt.Sprintf("%.4f", pct),
			Label:      label,
		})
	}

	data.MemoryMarkers = make([]storyHistoryMarkerData, 0, len(v.Timeline.MemoryMarkers))
	for _, mw := range v.Timeline.MemoryMarkers {
		pct := (float64(mw.Index-1) + 0.5) / float64(total) * 100
		label := fmt.Sprintf("#%d · Story memory updated", mw.Index)
		if mw.EntryCount > 0 {
			label = fmt.Sprintf("#%d · Story memory updated (+%d %s, #%d–#%d)",
				mw.Index, mw.EntryCount, pluralWord(mw.EntryCount, "entry", "entries"), mw.FirstIndex, mw.LastIndex)
		}
		if mw.HasCardChanges {
			label += " · Card change"
		}
		data.MemoryMarkers = append(data.MemoryMarkers, storyHistoryMarkerData{
			Index:          mw.Index,
			MessageID:      int64(mw.MessageID),
			TargetPage:     (mw.Index-1)/pageSize + 1,
			LeftPct:        fmt.Sprintf("%.4f", pct),
			Label:          label,
			HasCardChanges: mw.HasCardChanges,
		})
	}

	data.Entries = make([]storyHistoryEntryData, 0, len(v.Entries))
	for _, e := range v.Entries {
		images := markdown.NoImages
		if e.ShowsImages {
			images = markdown.AllImages
		}
		data.Entries = append(data.Entries, storyHistoryEntryData{
			Index:              e.Index,
			ID:                 int64(e.ID),
			Time:               e.Time,
			LogType:            e.LogType,
			KindLabel:          e.KindLabel,
			SpeakerName:        e.SpeakerName,
			EventHeader:        e.EventHeader,
			IsEvent:            e.Kind == story.MessageEventNarration,
			HTML:               template.HTML(markdown.ToHTML(e.Text, images)), // the converter escapes raw HTML
			HasMultipleSwipes:  e.SwipeCount > 1,
			DisplaySwipeNumber: e.ActiveSwipeIndex + 1,
			SwipeCount:         e.SwipeCount,
			StateHeader:        renderStoryHistoryStateHeader(e.Index, e.StateHeader),
			StartsHistorySpace: e.StartsHistorySpace,
			MemoryWrite:        renderStoryHistoryMemoryWrite(e.MemoryWrite),
		})
	}
	return r.run("story-history", data)
}

func storyHistoryTicks(total int) []int {
	var raw []int
	if total > 10 {
		raw = []int{
			1,
			int(math.Round(float64(total) * 0.25)),
			int(math.Round(float64(total) * 0.5)),
			int(math.Round(float64(total) * 0.75)),
			total,
		}
	} else {
		raw = []int{1, total}
	}
	var out []int
	for _, n := range raw {
		if n >= 1 && n <= total && (len(out) == 0 || out[len(out)-1] < n) {
			out = append(out, n)
		}
	}
	return out
}

func renderStoryHistoryStateHeader(index int, h *views.StoryHistoryStateHeader) *storyHistoryStateHeaderData {
	if h == nil {
		return nil
	}
	chars := make([]storyHistoryCharTagData, 0, len(h.CharactersPresent))
	for _, ch := range h.CharactersPresent {
		chars = append(chars, storyHistoryCharTagData{
			Name:  ch.Name,
			Color: storyHistoryTagColor(ch.ColorSlot),
		})
	}
	return &storyHistoryStateHeaderData{
		RoomName:          h.RoomName,
		RegionName:        h.RegionName,
		AddedRoom:         h.AddedRoom,
		StoryStart:        index == 1,
		CharactersPresent: chars,
	}
}

func renderStoryHistoryMemoryWrite(mw *views.StoryHistoryMemoryWrite) *storyHistoryMemoryWriteData {
	if mw == nil {
		return nil
	}
	var summaryParts []string
	if len(mw.Entries) > 0 {
		first := mw.Entries[0].FirstIndex
		last := mw.Entries[len(mw.Entries)-1].LastIndex
		summaryParts = append(summaryParts, fmt.Sprintf("Added %d %s (#%d–#%d)",
			len(mw.Entries), pluralWord(len(mw.Entries), "entry", "entries"), first, last))
	}
	if mw.HistoryCut != nil {
		c := mw.HistoryCut
		summaryParts = append(summaryParts, fmt.Sprintf("%d %s left History space",
			c.LeftCount, pluralWord(c.LeftCount, "Message", "Messages")))
		if dropped := len(c.DroppedLore) + len(c.DroppedCharacters); dropped > 0 {
			summaryParts = append(summaryParts, fmt.Sprintf("%d dropped", dropped))
		}
	}
	if len(summaryParts) == 0 && len(mw.CardChanges) > 0 {
		summaryParts = append(summaryParts, "Card changes written")
	}

	var cardBadge string
	if n := len(mw.CardChanges); n > 0 {
		cardBadge = fmt.Sprintf("%d Card %s", n, pluralWord(n, "change", "changes"))
	}

	entries := make([]storyHistoryMemoryEntryData, 0, len(mw.Entries))
	for _, e := range mw.Entries {
		entries = append(entries, storyHistoryMemoryEntryData{
			FirstIndex:   e.FirstIndex,
			LastIndex:    e.LastIndex,
			StoryTime:    e.StoryTime,
			Place:        e.Place,
			TookPartText: strings.Join(e.TookPart, ", "),
			OthersText:   strings.Join(e.Others, ", "),
			WhatHappened: e.WhatHappened,
		})
	}

	changes := make([]storyHistoryCardChangeData, 0, len(mw.CardChanges))
	for _, c := range mw.CardChanges {
		label := cardFieldLabel(c.Field)
		if c.Field == story.FieldRelationship && c.PartnerName != "" {
			label += " (" + c.PartnerName + ")"
		}
		changes = append(changes, storyHistoryCardChangeData{
			SourceIndex:  c.SourceIndex,
			TargetName:   c.TargetName,
			FieldLabel:   label,
			ReplacedText: c.ReplacedText,
			NewText:      c.NewText,
			Undone:       c.Undone,
		})
	}

	var cut *storyHistoryCutData
	if mw.HistoryCut != nil {
		hc := mw.HistoryCut
		cut = &storyHistoryCutData{
			RangeText: fmt.Sprintf("#%d–#%d (%d %s)",
				hc.FirstLeftIndex, hc.LastLeftIndex, hc.LeftCount, pluralWord(hc.LeftCount, "Message", "Messages")),
			DroppedLore:       hc.DroppedLore,
			DroppedCharacters: hc.DroppedCharacters,
		}
	}

	return &storyHistoryMemoryWriteData{
		OwningIndex:     mw.OwningIndex,
		OwningMessageID: int64(mw.OwningMessageID),
		SummaryText:     strings.Join(summaryParts, " · "),
		CardChangeBadge: cardBadge,
		EntriesTitle:    pluralWord(len(mw.Entries), "Memory entry added", "Memory entries added"),
		Entries:         entries,
		CardChanges:     changes,
		HistoryCut:      cut,
	}
}
