package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func (t *gtx) AddChatRequest(msgID ident.MessageID, text string) (ident.RequestID, error) {
	_, active, err := t.msg(msgID)
	if err != nil {
		return 0, err
	}
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO rewrite_requests(message_id,swipe_idx,seq,text,shown_draft)
VALUES(?, ?, (SELECT COALESCE(MAX(seq),-1)+1 FROM rewrite_requests WHERE message_id=? AND swipe_idx=?), ?, -1)`,
		msgID, active, msgID, active, text)
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	t.mark()
	return ident.RequestID(n), nil
}

func (t *gtx) requestOf(msgID ident.MessageID, swipeIdx int, reqID ident.RequestID) error {
	ok, err := exists(t.ctx, t.q,
		"SELECT 1 FROM rewrite_requests WHERE id=? AND message_id=? AND swipe_idx=?", reqID, msgID, swipeIdx)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: request %d", errtext.ErrNotFound, reqID)
	}
	return nil
}

func (t *gtx) StoreDraft(msgID ident.MessageID, reqID ident.RequestID, text string, llmMessageID *int64) (ident.DraftID, error) {
	_, active, err := t.msg(msgID)
	if err != nil {
		return 0, err
	}
	if err := t.requestOf(msgID, active, reqID); err != nil {
		return 0, err
	}
	var n int
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM rewrite_drafts WHERE request_id=?", reqID).Scan(&n); err != nil {
		return 0, err
	}
	var llmID any
	if llmMessageID != nil {
		llmID = *llmMessageID
	}
	res, err := t.q.ExecContext(t.ctx, "INSERT INTO rewrite_drafts(request_id,seq,text,used,llm_message_id,created_at) VALUES(?,?,?,0,?,?)",
		reqID, n, text, llmID, formatTime(t.db.now()))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE rewrite_requests SET shown_draft=? WHERE id=?", n, reqID); err != nil {
		return 0, err
	}
	t.mark()
	return ident.DraftID(id), nil
}

func (t *gtx) ShowDraft(msgID ident.MessageID, reqID ident.RequestID, draftIndex int) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	var seq, maxSeq int
	err = t.q.QueryRowContext(t.ctx,
		`SELECT r.seq, (SELECT MAX(seq) FROM rewrite_requests WHERE message_id=? AND swipe_idx=?)
FROM rewrite_requests r WHERE r.id=? AND r.message_id=? AND r.swipe_idx=?`,
		msgID, active, reqID, msgID, active).Scan(&seq, &maxSeq)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: request %d", errtext.ErrNotFound, reqID)
	}
	if err != nil {
		return err
	}
	if seq != maxSeq {
		return bad("request %d is not the last request", reqID)
	}
	var n int
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM rewrite_drafts WHERE request_id=?", reqID).Scan(&n); err != nil {
		return err
	}
	if draftIndex < 0 || draftIndex >= n {
		return fmt.Errorf("%w: %d of %d", ports.ErrInvalidDraftIndex, draftIndex, n)
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE rewrite_requests SET shown_draft=? WHERE id=?", draftIndex, reqID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gtx) UseDraft(msgID ident.MessageID, draftID ident.DraftID) (int, error) {
	kind, prior, err := t.requireLast(msgID)
	if err != nil {
		return 0, err
	}
	var text string
	var used bool
	var llmMsgID sql.NullInt64
	err = t.q.QueryRowContext(t.ctx,
		"SELECT d.text, d.used, d.llm_message_id FROM rewrite_drafts d JOIN rewrite_requests r ON r.id=d.request_id WHERE d.id=? AND r.message_id=? AND r.swipe_idx=?",
		draftID, msgID, prior).Scan(&text, &used, &llmMsgID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("%w: draft %d", errtext.ErrNotFound, draftID)
	}
	if err != nil {
		return 0, err
	}
	if used {
		return 0, fmt.Errorf("%w: draft %d", ports.ErrDraftUsed, draftID)
	}
	now := t.db.now()
	n, err := t.swipeCount(msgID)
	if err != nil {
		return 0, err
	}
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO swipes(message_id,idx,text,start_premise,authored,llm_message_id,edited,has_event,event_repeat,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
SELECT message_id, ?, ?, start_premise, 0, ?, 0, has_event, event_repeat, event_trigger_key, event_name, event_direction, guide_direction, impersonate_direction, state
FROM swipes WHERE message_id=? AND idx=?`, n, text, llmMsgID, msgID, prior)
	if err != nil {
		return 0, err
	}
	if c, err := res.RowsAffected(); err != nil || c != 1 {
		return 0, &ports.ReadError{Record: failure.RecordStory, Err: fmt.Errorf("message %d: active swipe %d missing", msgID, prior)}
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE rewrite_drafts SET used=1 WHERE id=?", draftID); err != nil {
		return 0, err
	}
	entries, err := loadMemory(t.ctx, t.q, t.id, true)
	if err != nil {
		return 0, err
	}
	changes, err := loadCards(t.ctx, t.q, t.id, true)
	if err != nil {
		return 0, err
	}
	cuts, err := loadHistoryCuts(t.ctx, t.q, t.id, true)
	if err != nil {
		return 0, err
	}
	var priorEntries []story.MemoryEntry
	for _, e := range entries {
		if e.OwningMessageID == msgID && e.OwningSwipeIndex == prior {
			priorEntries = append(priorEntries, e)
		}
	}
	var priorChanges []story.CardChange
	for _, c := range changes {
		if c.OwningMessageID != nil && *c.OwningMessageID == msgID &&
			c.OwningSwipeIndex != nil && *c.OwningSwipeIndex == prior {
			priorChanges = append(priorChanges, c)
		}
	}
	var priorCuts []story.HistoryCutRecord
	for _, h := range cuts {
		if h.OwningMessageID == msgID && h.OwningSwipeIndex == prior {
			priorCuts = append(priorCuts, h)
		}
	}
	keptEntries, keptChanges := story.KeptByDraft(priorEntries, priorChanges, msgID)
	keptCuts := story.KeptHistoryCutsByDraft(priorCuts, msgID)
	if len(keptEntries) > 0 {
		copies := make([]story.NewMemoryEntry, len(keptEntries))
		for i, e := range keptEntries {
			copies[i] = story.NewMemoryEntry{
				FirstMessageID: e.FirstMessageID, LastMessageID: e.LastMessageID,
				StoryTime: e.StoryTime, Place: e.Place, TookPart: e.TookPart, Others: e.Others,
				WhatHappened: e.WhatHappened, Position: e.Position,
			}
		}
		if _, err := t.SaveMemoryEntries(msgID, n, copies); err != nil {
			return 0, err
		}
	}
	for _, c := range keptChanges {
		if _, err := insertCard(t, msgID, n, story.NewCardChange{
			Origin: c.Origin, SourceMessageID: c.SourceMessageID,
			TargetKind: c.TargetKind, TargetID: c.TargetID, TargetName: c.TargetName,
			Field: c.Field, PartnerKind: c.PartnerKind, PartnerID: c.PartnerID, PartnerName: c.PartnerName,
			ReplacedText: c.ReplacedText, NewText: c.NewText,
		}, c.Undone, c.CreatedAt); err != nil {
			return 0, err
		}
	}
	for _, h := range keptCuts {
		if _, err := insertHistoryCut(t, msgID, n, story.NewHistoryCutRecord{
			FirstLeftMessageID:  h.FirstLeftMessageID,
			LastLeftMessageID:   h.LastLeftMessageID,
			DroppedLoreIDs:      h.DroppedLoreIDs,
			DroppedCharacterIDs: h.DroppedCharacterIDs,
		}, h.CreatedAt); err != nil {
			return 0, err
		}
	}
	res, err = t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=? AND game_id=?", n, msgID, t.id)
	if err := affected(res, err, errtext.ErrNotFound); err != nil {
		return 0, err
	}
	if story.IsNarrationKind(kind) {
		if err := t.emptyDock(); err != nil {
			return 0, err
		}
	}
	if err := t.bump(now); err != nil {
		return 0, err
	}
	t.markStory()
	return n, nil
}

func (t *gtx) RemoveChatRequest(msgID ident.MessageID, reqID ident.RequestID) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	if err := t.requestOf(msgID, active, reqID); err != nil {
		return err
	}
	if _, err := t.q.ExecContext(t.ctx, `DELETE FROM rewrite_requests
WHERE message_id=? AND swipe_idx=? AND seq >=
(SELECT seq FROM rewrite_requests WHERE id=? AND message_id=? AND swipe_idx=?)`,
		msgID, active, reqID, msgID, active); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gtx) swipeExists(msgID ident.MessageID, idx int) error {
	ok, err := exists(t.ctx, t.q,
		"SELECT 1 FROM swipes s JOIN messages m ON m.id=s.message_id WHERE s.message_id=? AND s.idx=? AND m.game_id=?", msgID, idx, t.id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: message %d swipe %d", errtext.ErrNotFound, msgID, idx)
	}
	return nil
}

func (t *gtx) SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		t.mark()
		return nil, nil
	}
	ids := make([]ident.MemoryEntryID, 0, len(entries))
	for _, e := range entries {
		took, err := encodeJSON(nonNilStrings(e.TookPart))
		if err != nil {
			return nil, err
		}
		others, err := encodeJSON(nonNilStrings(e.Others))
		if err != nil {
			return nil, err
		}
		res, err := t.q.ExecContext(t.ctx, `INSERT INTO memory_entries(game_id,owning_message_id,owning_swipe_index,first_message_id,last_message_id,story_time,place,took_part,others,what_happened,position)
VALUES(?,?,?,?,?,?,?,?,?,?,?)`, t.id, msgID, swipeIndex, e.FirstMessageID, e.LastMessageID, e.StoryTime, e.Place,
			took, others, e.WhatHappened, e.Position)
		if err != nil {
			return nil, err
		}
		n, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, ident.MemoryEntryID(n))
	}
	t.mark()
	return ids, nil
}

func insertCard(t *gtx, owner ident.MessageID, swipe int, c story.NewCardChange, undone bool, now time.Time) (ident.CardChangeID, error) {
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, t.id, int64(owner), swipe, c.Origin, c.SourceMessageID, c.TargetKind, c.TargetID, c.TargetName, c.Field,
		c.PartnerKind, c.PartnerID, c.PartnerName, c.ReplacedText, c.NewText, boolInt(undone), formatTime(now))
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	return ident.CardChangeID(n), err
}

func (t *gtx) SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		t.mark()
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
	now := t.db.now()
	ids := make([]ident.CardChangeID, 0, len(changes))
	for _, c := range checked {
		id, err := insertCard(t, msgID, swipeIndex, c, false, now)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	t.mark()
	return ids, nil
}

func insertHistoryCut(t *gtx, owner ident.MessageID, swipe int, h story.NewHistoryCutRecord, now time.Time) (ident.HistoryCutID, error) {
	lore, err := encodeJSON(toStrings(h.DroppedLoreIDs))
	if err != nil {
		return 0, err
	}
	chars, err := encodeJSON(toStrings(h.DroppedCharacterIDs))
	if err != nil {
		return 0, err
	}
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO history_cuts(game_id,owning_message_id,owning_swipe_index,first_left_message_id,last_left_message_id,dropped_lore_ids,dropped_character_ids,created_at)
VALUES(?,?,?,?,?,?,?,?)`, t.id, int64(owner), swipe, h.FirstLeftMessageID, h.LastLeftMessageID, lore, chars, formatTime(now))
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	return ident.HistoryCutID(n), err
}

func (t *gtx) SaveHistoryCuts(msgID ident.MessageID, swipeIndex int, cuts []story.NewHistoryCutRecord) ([]ident.HistoryCutID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(cuts) == 0 {
		t.mark()
		return nil, nil
	}
	for _, c := range cuts {
		if err := c.Validate(); err != nil {
			return nil, bad("%v", err)
		}
	}
	now := t.db.now()
	ids := make([]ident.HistoryCutID, 0, len(cuts))
	for _, c := range cuts {
		id, err := insertHistoryCut(t, msgID, swipeIndex, c, now)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	t.mark()
	return ids, nil
}
