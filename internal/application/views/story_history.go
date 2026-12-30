package views

import (
	"cmp"
	"context"
	"errors"
	"hash/fnv"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type HistorySpaceReader interface {
	HistoryStartMessageID(ctx context.Context, gameID ident.GameID) (*ident.MessageID, error)
}

var characterTagPalette = []string{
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

func characterTagColor(id ident.CharacterID) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	return characterTagPalette[int(h.Sum32())%len(characterTagPalette)]
}

type StoryHistoryCharacterTag struct {
	ID    ident.CharacterID
	Name  string
	Color string
}

type StoryHistoryStateHeader struct {
	RoomID            ident.RoomID
	RoomName          string
	RegionID          ident.RegionID
	RegionName        string
	AddedRoom         bool
	RoomChanged       bool
	CharactersPresent []StoryHistoryCharacterTag
	CharactersChanged bool
	Joined            []StoryHistoryCharacterTag
	Left              []StoryHistoryCharacterTag
}

type StoryHistoryMemoryEntry struct {
	ID             ident.MemoryEntryID
	FirstIndex     int
	LastIndex      int
	FirstMessageID ident.MessageID
	LastMessageID  ident.MessageID
	StoryTime      string
	Place          string
	TookPart       []string
	Others         []string
	WhatHappened   string
}

type StoryHistoryCardChange struct {
	ID              ident.CardChangeID
	SourceIndex     int
	SourceMessageID ident.MessageID
	TargetKind      story.CardTargetKind
	TargetID        string
	TargetName      string
	Field           story.CardField
	PartnerName     string
	ReplacedText    string
	NewText         string
	Undone          bool
}

type StoryHistoryDroppedItem struct {
	ID   string
	Name string
}

type StoryHistoryCutDetails struct {
	FirstLeftIndex     int
	LastLeftIndex      int
	FirstLeftMessageID ident.MessageID
	LastLeftMessageID  ident.MessageID
	LeftCount          int
	DroppedLore        []StoryHistoryDroppedItem
	DroppedCharacters  []StoryHistoryDroppedItem
}

type StoryHistoryMemoryWrite struct {
	OwningIndex     int
	OwningMessageID ident.MessageID
	Entries         []StoryHistoryMemoryEntry
	CardChanges     []StoryHistoryCardChange
	HistoryCut      *StoryHistoryCutDetails
}

type StoryHistoryEntry struct {
	Index              int
	ID                 ident.MessageID
	Time               string
	Kind               story.MessageKind
	LogType            string
	KindLabel          string
	SpeakerName        string
	EventHeader        string
	Text               string
	ShowsImages        bool
	SwipeCount         int
	ActiveSwipeIndex   int
	StateHeader        *StoryHistoryStateHeader
	StartsHistorySpace bool
	MemoryWrite        *StoryHistoryMemoryWrite
}

type StoryHistoryRoomBand struct {
	RoomID     ident.RoomID
	RoomName   string
	RegionID   ident.RegionID
	RegionName string
	AddedRoom  bool
	StartIndex int
	EndIndex   int
}

type StoryHistoryEventMarker struct {
	Index     int
	MessageID ident.MessageID
	EventName string
	RoomName  string
}

type StoryHistoryMemoryMarker struct {
	Index          int
	MessageID      ident.MessageID
	EntryCount     int
	FirstIndex     int
	LastIndex      int
	HasCardChanges bool
	HasHistoryCut  bool
}

type StoryHistoryTimeline struct {
	TotalMessages int
	PageFirst     int
	PageLast      int
	RoomBands     []StoryHistoryRoomBand
	EventMarkers  []StoryHistoryEventMarker
	MemoryMarkers []StoryHistoryMemoryMarker
}

type StoryHistory struct {
	GameID                ident.GameID
	GameDisplayName       string
	WorldName             string
	PersonaName           string
	Page                  int
	TotalPages            int
	PageSize              int
	TotalMessages         int
	FirstIndex            int
	LastIndex             int
	HasPrevious           bool
	HasNext               bool
	PreviousPage          int
	NextPage              int
	HistoryStartMessageID *ident.MessageID
	Timeline              StoryHistoryTimeline
	Entries               []StoryHistoryEntry
}

func (r *Reader) StoryHistory(ctx context.Context, gameID ident.GameID, page int) (StoryHistory, error) {
	out := StoryHistory{
		GameID:       gameID,
		Page:         1,
		TotalPages:   1,
		PageSize:     StoryWindowSize,
		PreviousPage: 1,
		NextPage:     1,
	}
	outline, err := r.store.StoryOutline(ctx, gameID)
	if errors.Is(err, errtext.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return StoryHistory{}, err
	}
	game, err := r.store.Game(ctx, gameID)
	if errors.Is(err, errtext.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return StoryHistory{}, err
	}
	out.GameDisplayName = game.DisplayName

	w, err := r.store.World(ctx, game.WorldKey)
	if errors.Is(err, errtext.ErrNotFound) {
		w = world.World{WorldMeta: world.WorldMeta{Key: game.WorldKey, Name: string(game.WorldKey)}}
	} else if err != nil {
		return StoryHistory{}, err
	}
	out.WorldName = w.Name

	chars, err := r.store.Characters(ctx, game.WorldKey)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return StoryHistory{}, err
	}
	persona, err := r.store.Persona(ctx, game.PersonaKey)
	if errors.Is(err, errtext.ErrNotFound) {
		persona = world.Persona{Key: game.PersonaKey, CardSheet: world.CardSheet{Name: string(game.PersonaKey)}}
	} else if err != nil {
		return StoryHistory{}, err
	}
	out.PersonaName = persona.Name

	total := len(outline)
	out.TotalMessages = total
	out.TotalPages = max(1, (total+StoryWindowSize-1)/StoryWindowSize)
	out.Page = min(max(page, 1), out.TotalPages)
	out.HasPrevious = out.Page > 1
	out.HasNext = out.Page < out.TotalPages
	out.PreviousPage = max(1, out.Page-1)
	out.NextPage = min(out.TotalPages, out.Page+1)

	if total == 0 {
		return out, nil
	}

	if r.historySpace != nil {
		startID, err := r.historySpace.HistoryStartMessageID(ctx, gameID)
		if err != nil {
			return StoryHistory{}, err
		}
		out.HistoryStartMessageID = startID
	}

	memEntries, err := r.store.MemoryEntries(ctx, gameID)
	if err != nil {
		return StoryHistory{}, err
	}
	cardChanges, err := r.store.CardChanges(ctx, gameID)
	if err != nil {
		return StoryHistory{}, err
	}
	historyCuts, err := r.store.HistoryCuts(ctx, gameID)
	if err != nil {
		return StoryHistory{}, err
	}

	startIdx := (out.Page - 1) * StoryWindowSize
	win, err := r.store.StoryWindow(ctx, gameID, ports.StoryWindowQuery{
		FromID: outline[startIdx].ID,
		Limit:  StoryWindowSize,
	})
	if err != nil {
		return StoryHistory{}, err
	}

	messages := win.Messages
	if remaining := len(outline) - startIdx; len(messages) > remaining {
		messages = messages[:remaining]
	}

	if len(messages) == 0 {
		out.FirstIndex = 0
		out.LastIndex = 0
	} else {
		out.FirstIndex = startIdx + 1
		out.LastIndex = startIdx + len(messages)
	}

	lookups := newStoryHistoryLookups(outline, w, chars)
	memWriteByMsg := buildMemoryWritesByMessage(outline, lookups, memEntries, cardChanges, historyCuts)
	out.Timeline = buildStoryHistoryTimeline(outline, w, lookups, memWriteByMsg, out.FirstIndex, out.LastIndex)

	out.Entries = make([]StoryHistoryEntry, 0, len(messages))
	for i, msg := range messages {
		globalIdx := startIdx + i
		sw := activeSwipe(msg)
		var prevState *story.SwipeState
		switch {
		case globalIdx == 0:
			prevState = nil
		case i > 0:
			ps := activeSwipe(messages[i-1]).State
			prevState = &ps
		default:
			ps := outline[globalIdx-1].State
			prevState = &ps
		}

		entry := StoryHistoryEntry{
			Index:              globalIdx + 1,
			ID:                 msg.ID,
			Time:               msg.Timestamp.UTC().Format(timeOfDayLayout),
			Kind:               msg.Kind,
			LogType:            logType(msg.Kind),
			KindLabel:          storyHistoryKindLabel(msg.Kind),
			SpeakerName:        storyHistorySpeaker(msg.Kind, persona.Name),
			EventHeader:        eventHeaderOf(msg.Kind, sw.EventRecord),
			Text:               sw.Text,
			ShowsImages:        sw.Authored,
			SwipeCount:         len(msg.Swipes),
			ActiveSwipeIndex:   msg.ActiveSwipeIndex,
			StateHeader:        buildStateHeader(prevState, sw.State, w, lookups),
			StartsHistorySpace: out.HistoryStartMessageID != nil && msg.ID == *out.HistoryStartMessageID,
			MemoryWrite:        memWriteByMsg[msg.ID],
		}
		out.Entries = append(out.Entries, entry)
	}
	return out, nil
}

type storyHistoryLookups struct {
	idToIndex   map[ident.MessageID]int
	regionNames map[ident.RegionID]string
	charNames   map[ident.CharacterID]string
	loreNames   map[ident.LoreKey]string
}

func newStoryHistoryLookups(outline []story.OutlineRow, w world.World, chars []world.Character) storyHistoryLookups {
	idToIndex := make(map[ident.MessageID]int, len(outline))
	for i, row := range outline {
		idToIndex[row.ID] = i + 1
	}
	regionNames := make(map[ident.RegionID]string, len(w.Map.Regions))
	for _, reg := range w.Map.Regions {
		regionNames[reg.ID] = reg.Name
	}
	charNames := make(map[ident.CharacterID]string, len(chars))
	for _, ch := range chars {
		charNames[ch.ID] = ch.Name
	}
	loreNames := make(map[ident.LoreKey]string, len(w.Lorebook.Entries))
	for _, entry := range w.Lorebook.Entries {
		loreNames[entry.Key] = entry.Name
	}
	return storyHistoryLookups{
		idToIndex:   idToIndex,
		regionNames: regionNames,
		charNames:   charNames,
		loreNames:   loreNames,
	}
}

type resolvedStoryRoom struct {
	RoomID     ident.RoomID
	RoomName   string
	RegionID   ident.RegionID
	RegionName string
	AddedRoom  bool
}

func resolveStoryRoom(state story.SwipeState, w world.World, regionNames map[ident.RegionID]string) resolvedStoryRoom {
	if rm, ok := w.Map.Room(state.CurrentRoomID); ok {
		name := rm.Name
		if name == "" {
			name = string(state.CurrentRoomID)
		}
		regName := regionNames[rm.RegionID]
		if regName == "" && rm.RegionID != "" {
			regName = string(rm.RegionID)
		}
		return resolvedStoryRoom{
			RoomID:     state.CurrentRoomID,
			RoomName:   name,
			RegionID:   rm.RegionID,
			RegionName: regName,
		}
	}
	if added, ok := state.AddedRooms[state.CurrentRoomID]; ok {
		name := added.Name
		if name == "" {
			name = string(state.CurrentRoomID)
		}
		regName := regionNames[added.RegionID]
		if regName == "" && added.RegionID != "" {
			regName = string(added.RegionID)
		}
		return resolvedStoryRoom{
			RoomID:     state.CurrentRoomID,
			RoomName:   name,
			RegionID:   added.RegionID,
			RegionName: regName,
			AddedRoom:  true,
		}
	}
	return resolvedStoryRoom{
		RoomID:   state.CurrentRoomID,
		RoomName: string(state.CurrentRoomID),
	}
}

func resolveCharacterTag(id ident.CharacterID, charNames map[ident.CharacterID]string) StoryHistoryCharacterTag {
	name := charNames[id]
	if name == "" {
		name = string(id)
	}
	return StoryHistoryCharacterTag{
		ID:    id,
		Name:  name,
		Color: characterTagColor(id),
	}
}

func buildStateHeader(prev *story.SwipeState, curr story.SwipeState, w world.World, lookups storyHistoryLookups) *StoryHistoryStateHeader {
	room := resolveStoryRoom(curr, w, lookups.regionNames)
	roomChanged := prev == nil || prev.CurrentRoomID != curr.CurrentRoomID
	var prevChars []ident.CharacterID
	if prev != nil {
		prevChars = prev.CharactersPresent
	}
	joined, left := diffCharactersPresent(prevChars, curr.CharactersPresent, lookups.charNames)
	charsChanged := len(joined) > 0 || len(left) > 0
	if !roomChanged && !charsChanged {
		return nil
	}
	present := make([]StoryHistoryCharacterTag, 0, len(curr.CharactersPresent))
	seen := make(map[ident.CharacterID]bool, len(curr.CharactersPresent))
	for _, id := range curr.CharactersPresent {
		if seen[id] {
			continue
		}
		seen[id] = true
		present = append(present, resolveCharacterTag(id, lookups.charNames))
	}
	return &StoryHistoryStateHeader{
		RoomID:            room.RoomID,
		RoomName:          room.RoomName,
		RegionID:          room.RegionID,
		RegionName:        room.RegionName,
		AddedRoom:         room.AddedRoom,
		RoomChanged:       roomChanged,
		CharactersPresent: present,
		CharactersChanged: charsChanged,
		Joined:            joined,
		Left:              left,
	}
}

func diffCharactersPresent(prev, curr []ident.CharacterID, charNames map[ident.CharacterID]string) (joined, left []StoryHistoryCharacterTag) {
	prevSet := make(map[ident.CharacterID]bool, len(prev))
	for _, id := range prev {
		prevSet[id] = true
	}
	currSet := make(map[ident.CharacterID]bool, len(curr))
	for _, id := range curr {
		if currSet[id] {
			continue
		}
		currSet[id] = true
		if !prevSet[id] {
			joined = append(joined, resolveCharacterTag(id, charNames))
		}
	}
	seenLeft := make(map[ident.CharacterID]bool, len(prev))
	for _, id := range prev {
		if seenLeft[id] {
			continue
		}
		seenLeft[id] = true
		if !currSet[id] {
			left = append(left, resolveCharacterTag(id, charNames))
		}
	}
	return joined, left
}

func buildMemoryWritesByMessage(
	outline []story.OutlineRow,
	lookups storyHistoryLookups,
	memEntries []story.MemoryEntry,
	cardChanges []story.CardChange,
	historyCuts []story.HistoryCutRecord,
) map[ident.MessageID]*StoryHistoryMemoryWrite {
	byMsg := map[ident.MessageID]*StoryHistoryMemoryWrite{}
	ensure := func(msgID ident.MessageID) *StoryHistoryMemoryWrite {
		if mw := byMsg[msgID]; mw != nil {
			return mw
		}
		mw := &StoryHistoryMemoryWrite{
			OwningIndex:     lookups.idToIndex[msgID],
			OwningMessageID: msgID,
		}
		byMsg[msgID] = mw
		return mw
	}

	for _, e := range memEntries {
		mw := ensure(e.OwningMessageID)
		mw.Entries = append(mw.Entries, StoryHistoryMemoryEntry{
			ID:             e.ID,
			FirstIndex:     lookups.idToIndex[e.FirstMessageID],
			LastIndex:      lookups.idToIndex[e.LastMessageID],
			FirstMessageID: e.FirstMessageID,
			LastMessageID:  e.LastMessageID,
			StoryTime:      e.StoryTime,
			Place:          e.Place,
			TookPart:       e.TookPart,
			Others:         e.Others,
			WhatHappened:   e.WhatHappened,
		})
	}
	for _, c := range cardChanges {
		if c.OwningMessageID == nil {
			continue
		}
		mw := ensure(*c.OwningMessageID)
		mw.CardChanges = append(mw.CardChanges, StoryHistoryCardChange{
			ID:              c.ID,
			SourceIndex:     lookups.idToIndex[c.SourceMessageID],
			SourceMessageID: c.SourceMessageID,
			TargetKind:      c.TargetKind,
			TargetID:        c.TargetID,
			TargetName:      c.TargetName,
			Field:           c.Field,
			PartnerName:     c.PartnerName,
			ReplacedText:    c.ReplacedText,
			NewText:         c.NewText,
			Undone:          c.Undone,
		})
	}

	cutsByMsg := map[ident.MessageID][]story.HistoryCutRecord{}
	for _, h := range historyCuts {
		cutsByMsg[h.OwningMessageID] = append(cutsByMsg[h.OwningMessageID], h)
	}
	for msgID, cuts := range cutsByMsg {
		mw := ensure(msgID)
		mw.HistoryCut = mergeHistoryCutDetails(outline, lookups, cuts)
	}
	return byMsg
}

func mergeHistoryCutDetails(outline []story.OutlineRow, lookups storyHistoryLookups, cuts []story.HistoryCutRecord) *StoryHistoryCutDetails {
	if len(cuts) == 0 {
		return nil
	}
	firstID := cuts[0].FirstLeftMessageID
	lastID := cuts[0].LastLeftMessageID
	loreSet := map[ident.LoreKey]bool{}
	charSet := map[ident.CharacterID]bool{}
	for _, c := range cuts {
		if c.FirstLeftMessageID < firstID {
			firstID = c.FirstLeftMessageID
		}
		if c.LastLeftMessageID > lastID {
			lastID = c.LastLeftMessageID
		}
		for _, k := range c.DroppedLoreIDs {
			loreSet[k] = true
		}
		for _, ch := range c.DroppedCharacterIDs {
			charSet[ch] = true
		}
	}
	leftCount := 0
	for _, row := range outline {
		if row.ID >= firstID && row.ID <= lastID {
			leftCount++
		}
	}
	var droppedLore []StoryHistoryDroppedItem
	for k := range loreSet {
		name := lookups.loreNames[k]
		if name == "" {
			name = string(k)
		}
		droppedLore = append(droppedLore, StoryHistoryDroppedItem{ID: string(k), Name: name})
	}
	slices.SortFunc(droppedLore, func(a, b StoryHistoryDroppedItem) int { return cmp.Compare(a.ID, b.ID) })

	var droppedChars []StoryHistoryDroppedItem
	for ch := range charSet {
		name := lookups.charNames[ch]
		if name == "" {
			name = string(ch)
		}
		droppedChars = append(droppedChars, StoryHistoryDroppedItem{ID: string(ch), Name: name})
	}
	slices.SortFunc(droppedChars, func(a, b StoryHistoryDroppedItem) int { return cmp.Compare(a.ID, b.ID) })

	return &StoryHistoryCutDetails{
		FirstLeftIndex:     lookups.idToIndex[firstID],
		LastLeftIndex:      lookups.idToIndex[lastID],
		FirstLeftMessageID: firstID,
		LastLeftMessageID:  lastID,
		LeftCount:          leftCount,
		DroppedLore:        droppedLore,
		DroppedCharacters:  droppedChars,
	}
}

func buildStoryHistoryTimeline(
	outline []story.OutlineRow,
	w world.World,
	lookups storyHistoryLookups,
	memWriteByMsg map[ident.MessageID]*StoryHistoryMemoryWrite,
	pageFirst, pageLast int,
) StoryHistoryTimeline {
	tl := StoryHistoryTimeline{
		TotalMessages: len(outline),
		PageFirst:     pageFirst,
		PageLast:      pageLast,
	}
	for i, row := range outline {
		idx := i + 1
		room := resolveStoryRoom(row.State, w, lookups.regionNames)
		if n := len(tl.RoomBands); n > 0 &&
			tl.RoomBands[n-1].RoomID == room.RoomID &&
			tl.RoomBands[n-1].AddedRoom == room.AddedRoom &&
			tl.RoomBands[n-1].RoomName == room.RoomName &&
			tl.RoomBands[n-1].RegionID == room.RegionID {
			tl.RoomBands[n-1].EndIndex = idx
		} else {
			tl.RoomBands = append(tl.RoomBands, StoryHistoryRoomBand{
				RoomID:     room.RoomID,
				RoomName:   room.RoomName,
				RegionID:   room.RegionID,
				RegionName: room.RegionName,
				AddedRoom:  room.AddedRoom,
				StartIndex: idx,
				EndIndex:   idx,
			})
		}

		if row.Kind == story.MessageEventNarration {
			tl.EventMarkers = append(tl.EventMarkers, StoryHistoryEventMarker{
				Index:     idx,
				MessageID: row.ID,
				EventName: eventHeaderOf(row.Kind, row.EventRecord),
				RoomName:  room.RoomName,
			})
		}

		if mw := memWriteByMsg[row.ID]; mw != nil {
			firstIdx, lastIdx := 0, 0
			if len(mw.Entries) > 0 {
				firstIdx = mw.Entries[0].FirstIndex
				lastIdx = mw.Entries[len(mw.Entries)-1].LastIndex
			} else if mw.HistoryCut != nil {
				firstIdx = mw.HistoryCut.FirstLeftIndex
				lastIdx = mw.HistoryCut.LastLeftIndex
			}
			tl.MemoryMarkers = append(tl.MemoryMarkers, StoryHistoryMemoryMarker{
				Index:          idx,
				MessageID:      row.ID,
				EntryCount:     len(mw.Entries),
				FirstIndex:     firstIdx,
				LastIndex:      lastIdx,
				HasCardChanges: len(mw.CardChanges) > 0,
				HasHistoryCut:  mw.HistoryCut != nil,
			})
		}
	}
	return tl
}

func storyHistoryKindLabel(k story.MessageKind) string {
	switch k {
	case story.MessageOpeningNarration:
		return "Opening Narration"
	case story.MessageTypedInput:
		return "Persona Input"
	case story.MessageImpersonateInput:
		return "Impersonate Input"
	case story.MessageEventNarration:
		return "Event Narration"
	case story.MessageNarration:
		return "Narration"
	default:
		return string(k)
	}
}

func storyHistorySpeaker(k story.MessageKind, personaName string) string {
	if !story.IsNarrationKind(k) {
		return personaName
	}
	return ""
}

func eventHeaderOf(k story.MessageKind, rec *story.EventRecord) string {
	if rec == nil {
		if k == story.MessageEventNarration {
			return "Event"
		}
		return ""
	}
	if rec.Name != "" {
		return rec.Name
	}
	if rec.TriggerKey != "" {
		return string(rec.TriggerKey)
	}
	if k == story.MessageEventNarration {
		return "Event"
	}
	return ""
}
