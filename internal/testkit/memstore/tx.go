package memstore

import (
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type playTx struct {
	engine       *playEngine
	id           ident.GameID
	game         *gameRec
	seqs         idSeqs
	mutated      bool
	storyMutated bool
	checkSlot    func(ident.PresetID, preset.Type, world.NarratorMode) error
}

var _ ports.GameTx = (*playTx)(nil)

func (t *playTx) Game() (story.Game, error)       { return cloneGame(t.game.Game), nil }
func (t *playTx) Story() ([]story.Message, error) { return t.game.StoryCopy(), nil }
func (t *playTx) Dock() (story.Dock, error)       { return cloneDock(t.game.Dock), nil }
func (t *playTx) RewriteChats() (map[ident.MessageID]story.RewriteChat, error) {
	return t.game.chatsCopy(), nil
}
func (t *playTx) MemoryEntries() ([]story.MemoryEntry, error) { return t.game.activeMemories(), nil }
func (t *playTx) CardChanges() ([]story.CardChange, error)    { return t.game.activeCards(), nil }
func (t *playTx) HistoryCuts() ([]story.HistoryCutRecord, error) {
	return t.game.activeHistoryCuts(), nil
}
func (t *playTx) PlayerChanges() ([]story.PlayerChange, error) {
	return t.game.playerChangesCopy(), nil
}

func (t *playTx) msgIndex(id ident.MessageID) (int, error) {
	for i := range t.game.Messages {
		if t.game.Messages[i].ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("%w: message %d", errtext.ErrNotFound, id)
}

func (t *playTx) requireLast(id ident.MessageID) (int, error) {
	idx, err := t.msgIndex(id)
	if err != nil {
		return -1, err
	}
	if idx != len(t.game.Messages)-1 {
		return -1, fmt.Errorf("%w: message %d", ports.ErrNotLastMessage, id)
	}
	return idx, nil
}

func (t *playTx) swipeExists(msgID ident.MessageID, swipeIdx int) error {
	idx, err := t.msgIndex(msgID)
	if err != nil {
		return fmt.Errorf("%w: message %d swipe %d", errtext.ErrNotFound, msgID, swipeIdx)
	}
	if swipeIdx < 0 || swipeIdx >= len(t.game.Messages[idx].Swipes) {
		return fmt.Errorf("%w: message %d swipe %d", errtext.ErrNotFound, msgID, swipeIdx)
	}
	return nil
}

func (t *playTx) appendMessage(kind story.MessageKind, ts time.Time, sw story.NewSwipe) ident.MessageID {
	t.seqs.Msg++
	mid := t.seqs.Msg
	t.game.Messages = append(t.game.Messages, story.Message{
		ID:               mid,
		GameID:           t.id,
		Kind:             kind,
		Timestamp:        normTime(ts),
		ActiveSwipeIndex: 0,
		Swipes:           []story.Swipe{storedSwipe(0, sw)},
	})
	return mid
}

func (t *playTx) SaveText(entries ...story.NewMessage) ([]ident.MessageID, error) {
	if len(entries) == 0 {
		return nil, bad("no messages to save")
	}
	for _, e := range entries {
		if !story.ValidMessageKind(e.Kind) {
			return nil, bad("invalid message kind %q", e.Kind)
		}
	}
	now := t.engine.Now()
	ids := make([]ident.MessageID, 0, len(entries))
	emptyDock := false
	for _, e := range entries {
		ts := now
		if !e.Timestamp.IsZero() {
			ts = normTime(e.Timestamp)
		}
		ids = append(ids, t.appendMessage(e.Kind, ts, e.Swipe))
		if story.IsNarrationKind(e.Kind) {
			emptyDock = true
		}
	}
	if emptyDock {
		t.game.Dock = story.Dock{}
	}
	t.game.Game.UpdatedAt = now
	t.mutated = true
	t.storyMutated = true
	return ids, nil
}

func (t *playTx) AddSwipe(msgID ident.MessageID, swipe story.NewSwipe) (int, error) {
	idx, err := t.requireLast(msgID)
	if err != nil {
		return 0, err
	}
	m := &t.game.Messages[idx]
	next := len(m.Swipes)
	m.Swipes = append(m.Swipes, storedSwipe(next, swipe))
	m.ActiveSwipeIndex = next
	if story.IsNarrationKind(m.Kind) {
		t.game.Dock = story.Dock{}
	}
	t.game.Game.UpdatedAt = t.engine.Now()
	t.mutated = true
	t.storyMutated = true
	return next, nil
}

func (t *playTx) AddEvent(msg story.NewMessage) (ident.MessageID, error) {
	if msg.Kind == "" {
		msg.Kind = story.MessageEventNarration
	}
	if msg.Kind != story.MessageEventNarration {
		return 0, bad("AddEvent needs an event narration, got %q", msg.Kind)
	}
	now := t.engine.Now()
	ts := now
	if !msg.Timestamp.IsZero() {
		ts = normTime(msg.Timestamp)
	}
	id := t.appendMessage(msg.Kind, ts, msg.Swipe)
	t.game.Dock = story.Dock{}
	t.game.Game.UpdatedAt = now
	t.mutated = true
	t.storyMutated = true
	return id, nil
}

func (t *playTx) SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error {
	idx, err := t.msgIndex(msgID)
	if err != nil {
		return err
	}
	m := &t.game.Messages[idx]
	m.Swipes[m.ActiveSwipeIndex].State = cloneSwipeState(state)
	t.game.Game.UpdatedAt = t.engine.Now()
	t.mutated = true
	t.storyMutated = true
	return nil
}

func (t *playTx) EditMessage(msgID ident.MessageID, text string) error {
	idx, err := t.msgIndex(msgID)
	if err != nil {
		return err
	}
	m := &t.game.Messages[idx]
	m.Swipes[m.ActiveSwipeIndex].Text = text
	m.Swipes[m.ActiveSwipeIndex].Edited = true
	t.game.Game.UpdatedAt = t.engine.Now()
	t.mutated = true
	t.storyMutated = true
	return nil
}

func (t *playTx) SwitchSwipe(msgID ident.MessageID, swipeIndex int) error {
	idx, err := t.requireLast(msgID)
	if err != nil {
		return err
	}
	m := &t.game.Messages[idx]
	if swipeIndex < 0 || swipeIndex >= len(m.Swipes) {
		return bad("swipe index %d out of range 0..%d", swipeIndex, len(m.Swipes)-1)
	}
	m.ActiveSwipeIndex = swipeIndex
	t.game.Dock = story.Dock{}
	t.game.Game.Failure = nil
	t.game.Game.UpdatedAt = t.engine.Now()
	t.mutated = true
	t.storyMutated = true
	return nil
}

func (t *playTx) DeleteLast() error {
	n := len(t.game.Messages)
	if n == 0 {
		return fmt.Errorf("%w: game has no messages", errtext.ErrNotFound)
	}
	if n == 1 {
		return ports.ErrCannotDeleteOpening
	}
	lastID := t.game.Messages[n-1].ID
	t.game.Messages = t.game.Messages[:n-1]
	for k := range t.game.Chats {
		if k.message == lastID {
			delete(t.game.Chats, k)
		}
	}
	keptMem := t.game.Memories[:0]
	for _, e := range t.game.Memories {
		if e.OwningMessageID != lastID {
			keptMem = append(keptMem, e)
		}
	}
	clear(t.game.Memories[len(keptMem):])
	t.game.Memories = keptMem
	keptCards := t.game.Cards[:0]
	for _, c := range t.game.Cards {
		if c.OwningMessageID == nil || *c.OwningMessageID != lastID {
			keptCards = append(keptCards, c)
		}
	}
	clear(t.game.Cards[len(keptCards):])
	t.game.Cards = keptCards
	keptCuts := t.game.HistoryCuts[:0]
	for _, h := range t.game.HistoryCuts {
		if h.OwningMessageID != lastID {
			keptCuts = append(keptCuts, h)
		}
	}
	clear(t.game.HistoryCuts[len(keptCuts):])
	t.game.HistoryCuts = keptCuts
	t.game.Dock = story.Dock{}
	t.game.Game.Failure = nil
	t.game.Game.UpdatedAt = t.engine.Now()
	t.mutated = true
	t.storyMutated = true
	return nil
}

func (t *playTx) SetFailure(line *failure.Failure) error {
	t.game.Game.Failure = cloneFailure(line)
	t.mutated = true
	return nil
}

func (t *playTx) SetDock(dock story.Dock) error {
	t.game.Dock = cloneDock(dock)
	t.mutated = true
	return nil
}

func (t *playTx) UpdateGameSettings(displayName string, settings story.GameSettings) error {
	name := strings.TrimSpace(displayName)
	if name == "" {
		return bad("display name must not be empty")
	}
	if t.checkSlot != nil {
		cur := t.game.Game.Settings
		modeChanged := settings.NarratorMode != cur.NarratorMode
		held := cur.Presets.Slots()
		for i, slot := range settings.Presets.Slots() {
			if slot.ID == "" || (slot.ID == held[i].ID && !modeChanged) {
				continue
			}
			if err := t.checkSlot(slot.ID, slot.Type, settings.NarratorMode); err != nil {
				return err
			}
		}
	}
	t.game.Game.DisplayName = name
	t.game.Game.Settings = settings
	t.game.Game.UpdatedAt = t.engine.Now()
	t.mutated = true
	t.storyMutated = true
	return nil
}

func (t *playTx) activeChat(msgID ident.MessageID) (chatKey, story.RewriteChat, error) {
	idx, err := t.msgIndex(msgID)
	if err != nil {
		return chatKey{}, story.RewriteChat{}, err
	}
	m := t.game.Messages[idx]
	k := chatKey{message: msgID, swipe: m.ActiveSwipeIndex}
	c, ok := t.game.Chats[k]
	if !ok {
		c = story.RewriteChat{MessageID: msgID}
	}
	return k, c, nil
}

func (t *playTx) AddChatRequest(msgID ident.MessageID, text string) (ident.RequestID, error) {
	k, chat, err := t.activeChat(msgID)
	if err != nil {
		return 0, err
	}
	t.seqs.Req++
	rid := t.seqs.Req
	chat.Requests = append(chat.Requests, story.RewriteRequest{
		ID: rid, Text: text, ShownDraft: -1, Drafts: []story.Draft{},
	})
	t.game.Chats[k] = chat
	t.mutated = true
	return rid, nil
}

func (t *playTx) StoreDraft(msgID ident.MessageID, reqID ident.RequestID, text string, llmMessageID *int64) (ident.DraftID, error) {
	k, chat, err := t.activeChat(msgID)
	if err != nil {
		return 0, err
	}
	for i := range chat.Requests {
		if chat.Requests[i].ID != reqID {
			continue
		}
		t.seqs.Draft++
		did := t.seqs.Draft
		chat.Requests[i].Drafts = append(chat.Requests[i].Drafts, story.Draft{
			ID: did, Text: text, Used: false, LLMMessageID: cloneInt64Ptr(llmMessageID), CreatedAt: t.engine.Now(),
		})
		chat.Requests[i].ShownDraft = len(chat.Requests[i].Drafts) - 1
		t.game.Chats[k] = chat
		t.mutated = true
		return did, nil
	}
	return 0, fmt.Errorf("%w: request %d", errtext.ErrNotFound, reqID)
}

func (t *playTx) ShowDraft(msgID ident.MessageID, reqID ident.RequestID, draftIndex int) error {
	k, chat, err := t.activeChat(msgID)
	if err != nil {
		return err
	}
	found := -1
	for i := range chat.Requests {
		if chat.Requests[i].ID == reqID {
			found = i
			break
		}
	}
	if found < 0 {
		return fmt.Errorf("%w: request %d", errtext.ErrNotFound, reqID)
	}
	if found != len(chat.Requests)-1 {
		return bad("request %d is not the last request", reqID)
	}
	n := len(chat.Requests[found].Drafts)
	if draftIndex < 0 || draftIndex >= n {
		return fmt.Errorf("%w: %d of %d", ports.ErrInvalidDraftIndex, draftIndex, n)
	}
	chat.Requests[found].ShownDraft = draftIndex
	t.game.Chats[k] = chat
	t.mutated = true
	return nil
}

func (t *playTx) UseDraft(msgID ident.MessageID, draftID ident.DraftID) (int, error) {
	if _, err := t.requireLast(msgID); err != nil {
		return 0, err
	}
	k, chat, err := t.activeChat(msgID)
	if err != nil {
		return 0, err
	}
	ri, di := -1, -1
	for i := range chat.Requests {
		for j := range chat.Requests[i].Drafts {
			if chat.Requests[i].Drafts[j].ID == draftID {
				ri, di = i, j
				break
			}
		}
		if ri >= 0 {
			break
		}
	}
	if ri < 0 {
		return 0, fmt.Errorf("%w: draft %d", errtext.ErrNotFound, draftID)
	}
	draft := &chat.Requests[ri].Drafts[di]
	if draft.Used {
		return 0, fmt.Errorf("%w: draft %d", ports.ErrDraftUsed, draftID)
	}
	m := &t.game.Messages[len(t.game.Messages)-1]
	prior := m.ActiveSwipeIndex
	next := len(m.Swipes)
	base := m.Swipes[prior]
	m.Swipes = append(m.Swipes, storedSwipe(next, story.NewSwipe{
		Text:                 draft.Text,
		StartPremise:         base.StartPremise,
		LLMMessageID:         cloneInt64Ptr(draft.LLMMessageID),
		EventRecord:          base.EventRecord,
		GuideDirection:       base.GuideDirection,
		ImpersonateDirection: base.ImpersonateDirection,
		State:                base.State,
	}))
	draft.Used = true
	t.game.Chats[k] = chat

	var priorEntries []story.MemoryEntry
	for _, e := range t.game.Memories {
		if e.OwningMessageID == msgID && e.OwningSwipeIndex == prior {
			priorEntries = append(priorEntries, e)
		}
	}
	var priorChanges []story.CardChange
	for _, c := range t.game.Cards {
		if c.OwningMessageID != nil && *c.OwningMessageID == msgID &&
			c.OwningSwipeIndex != nil && *c.OwningSwipeIndex == prior {
			priorChanges = append(priorChanges, c)
		}
	}
	var priorCuts []story.HistoryCutRecord
	for _, h := range t.game.HistoryCuts {
		if h.OwningMessageID == msgID && h.OwningSwipeIndex == prior {
			priorCuts = append(priorCuts, h)
		}
	}
	keptEntries, keptChanges := story.KeptByDraft(priorEntries, priorChanges, msgID)
	keptCuts := story.KeptHistoryCutsByDraft(priorCuts, msgID)
	for _, e := range keptEntries {
		t.seqs.Mem++
		cp := cloneMemoryEntry(e)
		cp.ID = t.seqs.Mem
		cp.OwningSwipeIndex = next
		t.game.Memories = append(t.game.Memories, cp)
	}
	for _, c := range keptChanges {
		t.seqs.Card++
		cp := cloneCardChange(c)
		cp.ID = t.seqs.Card
		swIdx := next
		cp.OwningSwipeIndex = &swIdx
		t.game.Cards = append(t.game.Cards, cp)
	}
	for _, h := range keptCuts {
		t.seqs.HistoryCut++
		cp := cloneHistoryCutRecord(h)
		cp.ID = t.seqs.HistoryCut
		cp.OwningSwipeIndex = next
		t.game.HistoryCuts = append(t.game.HistoryCuts, cp)
	}
	m.ActiveSwipeIndex = next
	if story.IsNarrationKind(m.Kind) {
		t.game.Dock = story.Dock{}
	}
	t.game.Game.UpdatedAt = t.engine.Now()
	t.mutated = true
	t.storyMutated = true
	return next, nil
}

func (t *playTx) RemoveChatRequest(msgID ident.MessageID, reqID ident.RequestID) error {
	k, chat, err := t.activeChat(msgID)
	if err != nil {
		return err
	}
	found := -1
	for i := range chat.Requests {
		if chat.Requests[i].ID == reqID {
			found = i
			break
		}
	}
	if found < 0 {
		return fmt.Errorf("%w: request %d", errtext.ErrNotFound, reqID)
	}
	chat.Requests = chat.Requests[:found]
	if len(chat.Requests) == 0 {
		delete(t.game.Chats, k)
	} else {
		t.game.Chats[k] = chat
	}
	t.mutated = true
	return nil
}

func (t *playTx) SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		t.mutated = true
		return nil, nil
	}
	ids := make([]ident.MemoryEntryID, 0, len(entries))
	for _, e := range entries {
		t.seqs.Mem++
		id := t.seqs.Mem
		t.game.Memories = append(t.game.Memories, story.MemoryEntry{
			ID:               id,
			OwningMessageID:  msgID,
			OwningSwipeIndex: swipeIndex,
			FirstMessageID:   e.FirstMessageID,
			LastMessageID:    e.LastMessageID,
			StoryTime:        e.StoryTime,
			Place:            e.Place,
			TookPart:         cloneSlice(e.TookPart),
			Others:           cloneSlice(e.Others),
			WhatHappened:     e.WhatHappened,
			Position:         e.Position,
		})
		ids = append(ids, id)
	}
	t.mutated = true
	return ids, nil
}

func (t *playTx) appendCard(owner *ident.MessageID, swipeIdx int, c story.NewCardChange, now time.Time) ident.CardChangeID {
	t.seqs.Card++
	id := t.seqs.Card
	var om *ident.MessageID
	var oi *int
	if owner != nil {
		m := *owner
		i := swipeIdx
		om, oi = &m, &i
	}
	t.game.Cards = append(t.game.Cards, story.CardChange{
		ID: id, GameID: t.id, OwningMessageID: om, OwningSwipeIndex: oi,
		Origin: c.Origin, SourceMessageID: c.SourceMessageID,
		TargetKind: c.TargetKind, TargetID: c.TargetID, TargetName: c.TargetName,
		Field: c.Field, PartnerKind: c.PartnerKind, PartnerID: c.PartnerID, PartnerName: c.PartnerName,
		ReplacedText: c.ReplacedText, NewText: c.NewText, CreatedAt: now,
	})
	return id
}

func (t *playTx) SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		t.mutated = true
		return nil, nil
	}
	checked := make([]story.NewCardChange, 0, len(changes))
	for _, c := range changes {
		c, err := c.Checked(story.OriginMemoryWriter)
		if err != nil {
			return nil, bad("%v", err)
		}
		checked = append(checked, c)
	}
	now := t.engine.Now()
	ids := make([]ident.CardChangeID, 0, len(changes))
	for _, c := range checked {
		ids = append(ids, t.appendCard(&msgID, swipeIndex, c, now))
	}
	t.mutated = true
	return ids, nil
}

func (t *playTx) SaveHistoryCuts(msgID ident.MessageID, swipeIndex int, cuts []story.NewHistoryCutRecord) ([]ident.HistoryCutID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(cuts) == 0 {
		t.mutated = true
		return nil, nil
	}
	for _, c := range cuts {
		if err := c.Validate(); err != nil {
			return nil, bad("%v", err)
		}
	}
	now := t.engine.Now()
	ids := make([]ident.HistoryCutID, 0, len(cuts))
	for _, c := range cuts {
		t.seqs.HistoryCut++
		id := t.seqs.HistoryCut
		t.game.HistoryCuts = append(t.game.HistoryCuts, story.HistoryCutRecord{
			ID:                  id,
			GameID:              t.id,
			OwningMessageID:     msgID,
			OwningSwipeIndex:    swipeIndex,
			FirstLeftMessageID:  c.FirstLeftMessageID,
			LastLeftMessageID:   c.LastLeftMessageID,
			DroppedLoreIDs:      cloneSliceOrNil(c.DroppedLoreIDs),
			DroppedCharacterIDs: cloneSliceOrNil(c.DroppedCharacterIDs),
			CreatedAt:           now,
		})
		ids = append(ids, id)
	}
	t.mutated = true
	return ids, nil
}

func (t *playTx) SetCardChangeUndone(id ident.CardChangeID, undone bool) error {
	active := t.game.activeSwipeMap()
	for i := range t.game.Cards {
		c := &t.game.Cards[i]
		if c.ID != id {
			continue
		}
		if c.OwningMessageID == nil || c.OwningSwipeIndex == nil {
			continue
		}
		if idx, ok := active[*c.OwningMessageID]; !ok || idx != *c.OwningSwipeIndex {
			continue
		}
		c.Undone = undone
		t.mutated = true
		return nil
	}
	return fmt.Errorf("%w: card change %d", errtext.ErrNotFound, id)
}

func (t *playTx) SavePlayerChanges(changes ...story.NewPlayerChange) error {
	if len(changes) == 0 {
		return nil
	}
	checked := make([]story.NewPlayerChange, 0, len(changes))
	for _, c := range changes {
		v, err := c.Checked()
		if err != nil {
			return bad("%v", err)
		}
		checked = append(checked, v)
	}
	now := t.engine.Now()
	for _, c := range checked {
		replaced := false
		for i := range t.game.PlayerChanges {
			p := &t.game.PlayerChanges[i]
			if p.TargetKind == c.TargetKind && p.TargetID == c.TargetID &&
				p.Field == c.Field && p.PartnerKind == c.PartnerKind && p.PartnerID == c.PartnerID {
				p.UseWorld = c.UseWorld
				p.NewText = c.NewText
				p.WorldText = c.WorldText
				p.CreatedAt = now
				replaced = true
				break
			}
		}
		if !replaced {
			t.seqs.PlayerCard++
			t.game.PlayerChanges = append(t.game.PlayerChanges, story.PlayerChange{
				ID:          t.seqs.PlayerCard,
				GameID:      t.id,
				TargetKind:  c.TargetKind,
				TargetID:    c.TargetID,
				Field:       c.Field,
				PartnerKind: c.PartnerKind,
				PartnerID:   c.PartnerID,
				UseWorld:    c.UseWorld,
				NewText:     c.NewText,
				WorldText:   c.WorldText,
				CreatedAt:   now,
			})
		}
	}
	t.mutated = true
	return nil
}
