package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

const (
	gameSettingsCols = "narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,nudges,events,authors_note"
	gameCols         = "id,world_key,persona_key,name,display_name,created_at,updated_at," + gameSettingsCols + ",failure_line,failure_raw"
)

var (
	gameSettingsColList      = strings.Split(gameSettingsCols, ",")
	gameSettingsPlaceholders = strings.TrimSuffix(strings.Repeat("?,", len(gameSettingsColList)), ",")
	gameSettingsUpdateSet    = buildSetClause(gameSettingsColList)
)

func buildSetClause(cols []string) string {
	parts := make([]string, len(cols))
	for i, col := range cols {
		parts[i] = col + "=?"
	}
	return strings.Join(parts, ", ")
}

func gameSettingsDests(s *story.GameSettings) []any {
	return []any{
		&s.NarratorMode,
		&s.Perspective,
		&s.Tense,
		&s.Presets.System,
		&s.Presets.Quantifier,
		&s.Presets.ObjectiveCheck,
		&s.Presets.Impersonate,
		&s.Presets.Options,
		&s.OptionsAlwaysOn,
		&s.AllowRoomChange,
		&s.Nudges,
		&s.Events,
		&s.AuthorsNote,
	}
}

func gameSettingsArgs(s story.GameSettings) []any {
	return []any{
		s.NarratorMode,
		s.Perspective,
		s.Tense,
		s.Presets.System,
		s.Presets.Quantifier,
		s.Presets.ObjectiveCheck,
		s.Presets.Impersonate,
		s.Presets.Options,
		boolInt(s.OptionsAlwaysOn),
		boolInt(s.AllowRoomChange),
		s.Nudges.OrDefault(),
		s.Events.OrDefault(),
		s.AuthorsNote,
	}
}

func scanGame(sc rowScanner) (story.Game, error) {
	var g story.Game
	var created, updated string
	var fl, fr sql.NullString
	dests := make([]any, 0, 7+len(gameSettingsColList)+2)
	dests = append(dests, &g.ID, &g.WorldKey, &g.PersonaKey, &g.Name, &g.DisplayName, &created, &updated)
	dests = append(dests, gameSettingsDests(&g.Settings)...)
	dests = append(dests, &fl, &fr)
	if err := sc.Scan(dests...); err != nil {
		return g, err
	}
	g.Settings = g.Settings.WithDefaults()
	var err error
	if g.CreatedAt, err = parseTime(created); err != nil {
		return g, err
	}
	if g.UpdatedAt, err = parseTime(updated); err != nil {
		return g, err
	}
	if fl.Valid {
		g.Failure = &failure.Failure{Line: fl.String, Raw: fr.String}
	}
	return g, nil
}

func loadGame(ctx context.Context, q queryer, id ident.GameID) (story.Game, error) {
	g, err := scanGame(q.QueryRowContext(ctx, "SELECT "+gameCols+" FROM games WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		err = errtext.ErrNotFound
	}
	if err != nil {
		return story.Game{}, &ports.ReadError{Record: failure.RecordGame, Err: err}
	}
	return g, nil
}

const swipeCols = `s.message_id,s.idx,s.text,s.start_premise,s.authored,s.edited,s.llm_message_id,s.has_event,s.event_repeat,s.event_trigger_key,s.event_name,s.event_direction,
s.guide_direction,s.impersonate_direction,s.state`

func scanSwipe(r interface{ Scan(...any) error }) (ident.MessageID, story.Swipe, error) {
	var mid ident.MessageID
	var sw story.Swipe
	var llmMsgID sql.NullInt64
	var has, repeat bool
	var key, name, dir, state string
	if err := r.Scan(&mid, &sw.Index, &sw.Text, &sw.StartPremise, &sw.Authored, &sw.Edited, &llmMsgID, &has, &repeat, &key, &name, &dir, &sw.GuideDirection, &sw.ImpersonateDirection, &state); err != nil {
		return 0, story.Swipe{}, err
	}
	if llmMsgID.Valid {
		v := llmMsgID.Int64
		sw.LLMMessageID = &v
	}
	if has {
		sw.EventRecord = &story.EventRecord{TriggerKey: ident.TriggerKey(key), Repeat: repeat, Name: name, Direction: dir}
	}
	decoded, err := decodeSwipeState(state)
	if err != nil {
		return 0, story.Swipe{}, fmt.Errorf("message %d swipe %d: bad state: %w", mid, sw.Index, err)
	}
	sw.State = decoded
	return mid, sw, nil
}

func loadSwipe(ctx context.Context, q queryer, msgID ident.MessageID, idx int) (story.Swipe, error) {
	_, sw, err := scanSwipe(q.QueryRowContext(ctx, "SELECT "+swipeCols+" FROM swipes s WHERE s.message_id=? AND s.idx=?", msgID, idx))
	if errors.Is(err, sql.ErrNoRows) {
		return story.Swipe{}, &ports.ReadError{Record: failure.RecordStory, Err: fmt.Errorf("message %d: active swipe %d missing", msgID, idx)}
	}
	return sw, err
}

func insertSwipe(ctx context.Context, q queryer, msgID ident.MessageID, idx int, sw story.NewSwipe) error {
	return insertSwipeRow(ctx, q, msgID, idx, sw, false)
}

func insertSwipeRow(ctx context.Context, q queryer, msgID ident.MessageID, idx int, sw story.NewSwipe, edited bool) error {
	stateJSON, err := encodeSwipeState(sw.State)
	if err != nil {
		return err
	}
	var key, name, dir string
	has, repeat := false, false
	if sw.EventRecord != nil {
		has = true
		repeat = sw.EventRecord.Repeat
		key, name, dir = string(sw.EventRecord.TriggerKey), sw.EventRecord.Name, sw.EventRecord.Direction
	}
	var llmMsgID any
	if sw.LLMMessageID != nil {
		llmMsgID = *sw.LLMMessageID
	}
	_, err = q.ExecContext(ctx, `INSERT INTO swipes(message_id,idx,text,start_premise,authored,llm_message_id,edited,has_event,event_repeat,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		msgID, idx, sw.Text, sw.StartPremise, boolInt(sw.Authored), llmMsgID, boolInt(edited), boolInt(has), boolInt(repeat), key, name, dir, sw.GuideDirection, sw.ImpersonateDirection, stateJSON)
	return err
}

func setDock(ctx context.Context, q queryer, id ident.GameID, d story.Dock) error {
	offered, err := encodeJSON(d.Offered)
	if err != nil {
		return err
	}
	var fl, fr any
	if d.Failure != nil {
		fl, fr = d.Failure.Line, d.Failure.Raw
	}
	_, err = q.ExecContext(ctx, `INSERT INTO docks(game_id,offered,failure_line,failure_raw) VALUES(?,?,?,?)
ON CONFLICT(game_id) DO UPDATE SET offered=excluded.offered, failure_line=excluded.failure_line, failure_raw=excluded.failure_raw`,
		id, offered, fl, fr)
	return err
}

func loadStory(ctx context.Context, q queryer, id ident.GameID) ([]story.Message, error) {
	w, err := loadStoryWindow(ctx, q, id, ports.StoryWindowQuery{})
	if err != nil {
		return nil, err
	}
	return w.Messages, nil
}

func loadStoryWindow(ctx context.Context, q queryer, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	fail := func(err error) (ports.StoryWindow, error) {
		return ports.StoryWindow{}, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	if query.FromID < 0 || query.BeforeID < 0 || query.Limit < 0 || query.EarlierLimit < 0 {
		return ports.StoryWindow{}, bad("invalid story window query")
	}
	var total int
	if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM messages WHERE game_id=?", id).Scan(&total); err != nil {
		return fail(err)
	}
	if total == 0 {
		return ports.StoryWindow{Messages: []story.Message{}}, nil
	}

	var cond strings.Builder
	cond.WriteString("WHERE game_id=?")
	args := []any{id}
	if query.FromID > 0 {
		cond.WriteString(" AND id >= ?")
		args = append(args, query.FromID)
	}
	if query.BeforeID > 0 {
		cond.WriteString(" AND id < ?")
		args = append(args, query.BeforeID)
	}
	reverse := false
	sqlStr := "SELECT id,kind,timestamp,active_swipe_index FROM messages " + cond.String()
	if query.FromID == 0 && query.Limit > 0 {
		sqlStr += " ORDER BY id DESC LIMIT ?"
		args = append(args, query.Limit)
		reverse = true
	} else {
		sqlStr += " ORDER BY id ASC"
		if query.Limit > 0 {
			sqlStr += " LIMIT ?"
			args = append(args, query.Limit)
		}
	}

	msgs := []story.Message{}
	err := eachRow(ctx, q, sqlStr, args, func(r *sql.Rows) error {
		m := story.Message{GameID: id}
		var ts string
		if err := r.Scan(&m.ID, &m.Kind, &ts, &m.ActiveSwipeIndex); err != nil {
			return err
		}
		if !story.ValidMessageKind(m.Kind) {
			return fmt.Errorf("message %d: invalid kind %q", m.ID, m.Kind)
		}
		t, err := parseTime(ts)
		if err != nil {
			return err
		}
		m.Timestamp = t
		msgs = append(msgs, m)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	if reverse {
		slices.Reverse(msgs)
	}
	if len(msgs) == 0 {
		hasEarlier := false
		if query.FromID > 0 || query.BeforeID > 0 {
			boundary := query.FromID
			if query.BeforeID > 0 && (boundary == 0 || query.BeforeID < boundary) {
				boundary = query.BeforeID
			}
			var err error
			hasEarlier, err = exists(ctx, q, "SELECT 1 FROM messages WHERE game_id=? AND id < ? LIMIT 1", id, boundary)
			if err != nil {
				return fail(err)
			}
		}
		return ports.StoryWindow{Messages: msgs, Total: total, HasEarlier: hasEarlier}, nil
	}

	pos := make(map[ident.MessageID]int, len(msgs))
	for i := range msgs {
		pos[msgs[i].ID] = i
	}
	minID, maxID := msgs[0].ID, msgs[len(msgs)-1].ID
	err = eachRow(ctx, q, "SELECT "+swipeCols+" FROM swipes s JOIN messages m ON m.id=s.message_id "+
		"WHERE m.game_id=? AND m.id >= ? AND m.id <= ? ORDER BY s.message_id, s.idx", []any{id, minID, maxID}, func(r *sql.Rows) error {
		mid, sw, err := scanSwipe(r)
		if err != nil {
			return err
		}
		i, ok := pos[mid]
		if !ok {
			return fmt.Errorf("swipe of unknown message %d", mid)
		}
		m := &msgs[i]
		if sw.Index != len(m.Swipes) {
			return fmt.Errorf("message %d: non-contiguous swipe index %d", mid, sw.Index)
		}
		m.Swipes = append(m.Swipes, sw)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	for _, m := range msgs {
		if len(m.Swipes) == 0 {
			return fail(fmt.Errorf("message %d has no swipes", m.ID))
		}
		if m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
			return fail(fmt.Errorf("message %d: active swipe %d out of range", m.ID, m.ActiveSwipeIndex))
		}
	}
	hasEarlier, err := exists(ctx, q, "SELECT 1 FROM messages WHERE game_id=? AND id < ? LIMIT 1", id, minID)
	if err != nil {
		return fail(err)
	}
	var earlierFrom ident.MessageID
	if hasEarlier && query.EarlierLimit > 0 {
		err = eachRow(ctx, q, "SELECT id FROM messages WHERE game_id=? AND id < ? ORDER BY id DESC LIMIT ?", []any{id, minID, query.EarlierLimit}, func(r *sql.Rows) error {
			return r.Scan(&earlierFrom)
		})
		if err != nil {
			return fail(err)
		}
	}
	return ports.StoryWindow{Messages: msgs, Total: total, HasEarlier: hasEarlier, EarlierFrom: earlierFrom}, nil
}

func loadStoryOutline(ctx context.Context, q queryer, id ident.GameID) ([]story.OutlineRow, error) {
	fail := func(err error) ([]story.OutlineRow, error) {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	var total int
	if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM messages WHERE game_id=?", id).Scan(&total); err != nil {
		return fail(err)
	}
	if total == 0 {
		return []story.OutlineRow{}, nil
	}
	rows := make([]story.OutlineRow, 0, total)
	err := eachRow(ctx, q, `SELECT m.id,m.kind,m.active_swipe_index,LENGTH(s.text),s.has_event,s.event_repeat,s.event_trigger_key,s.event_name,s.event_direction,s.state
FROM messages m
JOIN swipes s ON s.message_id=m.id AND s.idx=m.active_swipe_index
WHERE m.game_id=? ORDER BY m.id ASC`, []any{id}, func(r *sql.Rows) error {
		var row story.OutlineRow
		var has, repeat bool
		var key, name, dir, state string
		if err := r.Scan(&row.ID, &row.Kind, &row.ActiveSwipeIndex, &row.TextRunes, &has, &repeat, &key, &name, &dir, &state); err != nil {
			return err
		}
		if !story.ValidMessageKind(row.Kind) {
			return fmt.Errorf("message %d: invalid kind %q", row.ID, row.Kind)
		}
		if has {
			row.EventRecord = &story.EventRecord{TriggerKey: ident.TriggerKey(key), Repeat: repeat, Name: name, Direction: dir}
		}
		decoded, err := decodeSwipeState(state)
		if err != nil {
			return fmt.Errorf("message %d swipe %d: bad state: %w", row.ID, row.ActiveSwipeIndex, err)
		}
		row.State = decoded
		rows = append(rows, row)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	if len(rows) != total {
		return fail(fmt.Errorf("story outline row count %d != message count %d", len(rows), total))
	}
	return rows, nil
}

func loadDock(ctx context.Context, q queryer, id ident.GameID) (story.Dock, error) {
	var offered string
	var fl, fr sql.NullString
	err := q.QueryRowContext(ctx, "SELECT offered,failure_line,failure_raw FROM docks WHERE game_id=?", id).Scan(&offered, &fl, &fr)
	if errors.Is(err, sql.ErrNoRows) {
		err = errtext.ErrNotFound
	}
	var d story.Dock
	if err == nil {
		err = decodeJSON(offered, &d.Offered)
	}
	if err != nil {
		return story.Dock{}, &ports.ReadError{Record: failure.RecordDock, Err: err}
	}
	if fl.Valid {
		d.Failure = &failure.Failure{Line: fl.String, Raw: fr.String}
	}
	return d, nil
}

func loadChats(ctx context.Context, q queryer, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	list, err := loadRewriteChats(ctx, q, id, true)
	if err != nil {
		return nil, err
	}
	out := make(map[ident.MessageID]story.RewriteChat, len(list))
	for _, c := range list {
		out[c.MessageID] = story.RewriteChat{MessageID: c.MessageID, Requests: c.Requests}
	}
	return out, nil
}

func loadAllChats(ctx context.Context, q queryer, id ident.GameID) ([]ports.SwipeRewriteChat, error) {
	return loadRewriteChats(ctx, q, id, false)
}

func loadRewriteChats(ctx context.Context, q queryer, id ident.GameID, activeOnly bool) ([]ports.SwipeRewriteChat, error) {
	fail := func(err error) ([]ports.SwipeRewriteChat, error) {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	filter := ""
	if activeOnly {
		filter = " AND r.swipe_idx=m.active_swipe_index"
	}
	type chatKey struct {
		msg   ident.MessageID
		swipe int
	}
	type loc struct {
		chat *ports.SwipeRewriteChat
		i    int
	}
	var order []chatKey
	chats := map[chatKey]*ports.SwipeRewriteChat{}
	reqs := map[ident.RequestID]loc{}
	err := eachRow(ctx, q, `SELECT r.message_id,r.swipe_idx,r.id,r.text,r.shown_draft
FROM rewrite_requests r JOIN messages m ON m.id=r.message_id
WHERE m.game_id=?`+filter+`
ORDER BY r.message_id, r.swipe_idx, r.seq`, []any{id}, func(rows *sql.Rows) error {
		var mid ident.MessageID
		var swipeIdx int
		rq := story.RewriteRequest{Drafts: []story.Draft{}}
		if err := rows.Scan(&mid, &swipeIdx, &rq.ID, &rq.Text, &rq.ShownDraft); err != nil {
			return err
		}
		k := chatKey{mid, swipeIdx}
		c := chats[k]
		if c == nil {
			c = &ports.SwipeRewriteChat{MessageID: mid, SwipeIndex: swipeIdx}
			chats[k] = c
			order = append(order, k)
		}
		c.Requests = append(c.Requests, rq)
		reqs[rq.ID] = loc{c, len(c.Requests) - 1}
		return nil
	})
	if err != nil {
		return fail(err)
	}
	err = eachRow(ctx, q, `SELECT d.request_id,d.id,d.text,d.used,d.llm_message_id,d.created_at FROM rewrite_drafts d
JOIN rewrite_requests r ON r.id=d.request_id JOIN messages m ON m.id=r.message_id
WHERE m.game_id=?`+filter+`
ORDER BY d.request_id, d.seq`, []any{id}, func(rows *sql.Rows) error {
		var rid ident.RequestID
		var d story.Draft
		var llmMsgID sql.NullInt64
		var ts string
		if err := rows.Scan(&rid, &d.ID, &d.Text, &d.Used, &llmMsgID, &ts); err != nil {
			return err
		}
		if llmMsgID.Valid {
			v := llmMsgID.Int64
			d.LLMMessageID = &v
		}
		t, err := parseTime(ts)
		if err != nil {
			return err
		}
		d.CreatedAt = t
		l, ok := reqs[rid]
		if !ok {
			return fmt.Errorf("draft of unknown request %d", rid)
		}
		l.chat.Requests[l.i].Drafts = append(l.chat.Requests[l.i].Drafts, d)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	out := make([]ports.SwipeRewriteChat, 0, len(order))
	for _, k := range order {
		out = append(out, *chats[k])
	}
	return out, nil
}

func loadMemory(ctx context.Context, q queryer, id ident.GameID, activeOnly bool) ([]story.MemoryEntry, error) {
	query := `SELECT e.id,e.owning_message_id,e.owning_swipe_index,e.first_message_id,e.last_message_id,e.story_time,e.place,
e.took_part,e.others,e.what_happened,e.position FROM memory_entries e`
	if activeOnly {
		query += " JOIN messages m ON m.id=e.owning_message_id AND m.active_swipe_index=e.owning_swipe_index"
	}
	query += " WHERE e.game_id=? ORDER BY e.owning_message_id,e.owning_swipe_index,e.position,e.id"
	out := []story.MemoryEntry{}
	err := eachRow(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var e story.MemoryEntry
		var tookRaw, othersRaw string
		if err := r.Scan(&e.ID, &e.OwningMessageID, &e.OwningSwipeIndex, &e.FirstMessageID, &e.LastMessageID,
			&e.StoryTime, &e.Place, &tookRaw, &othersRaw, &e.WhatHappened, &e.Position); err != nil {
			return err
		}
		var took, others []string
		if err := decodeJSON(tookRaw, &took); err != nil {
			return err
		}
		if err := decodeJSON(othersRaw, &others); err != nil {
			return err
		}
		e.TookPart = nonNilStrings(took)
		e.Others = nonNilStrings(others)
		out = append(out, e)
		return nil
	})
	if err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return out, nil
}

func loadCards(ctx context.Context, q queryer, id ident.GameID, activeOnly bool) ([]story.CardChange, error) {
	query := `SELECT id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,
partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at FROM card_changes c WHERE game_id=?`
	if activeOnly {
		query += " AND EXISTS (SELECT 1 FROM messages m WHERE m.id=c.owning_message_id AND m.active_swipe_index=c.owning_swipe_index)"
	}
	query += " ORDER BY created_at, id"
	out := []story.CardChange{}
	err := eachRow(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var c story.CardChange
		var om, oi sql.NullInt64
		var ts string
		if err := r.Scan(&c.ID, &c.GameID, &om, &oi, &c.Origin, &c.SourceMessageID, &c.TargetKind, &c.TargetID, &c.TargetName,
			&c.Field, &c.PartnerKind, &c.PartnerID, &c.PartnerName, &c.ReplacedText, &c.NewText, &c.Undone, &ts); err != nil {
			return err
		}
		if om.Valid {
			m := ident.MessageID(om.Int64)
			i := int(oi.Int64)
			c.OwningMessageID, c.OwningSwipeIndex = &m, &i
		}
		t, err := parseTime(ts)
		if err != nil {
			return err
		}
		c.CreatedAt = t
		if err := c.Validate(); err != nil {
			return fmt.Errorf("card change %d: %w", c.ID, err)
		}
		out = append(out, c)
		return nil
	})
	if err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return out, nil
}

func loadPlayerChanges(ctx context.Context, q queryer, id ident.GameID) ([]story.PlayerChange, error) {
	query := `SELECT id,game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at
FROM player_changes WHERE game_id=? ORDER BY created_at, id`
	out := []story.PlayerChange{}
	err := eachRow(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var p story.PlayerChange
		var ts string
		if err := r.Scan(&p.ID, &p.GameID, &p.TargetKind, &p.TargetID, &p.Field, &p.PartnerKind, &p.PartnerID,
			&p.UseWorld, &p.NewText, &p.WorldText, &ts); err != nil {
			return err
		}
		if err := p.Validate(); err != nil {
			return fmt.Errorf("player change %d: %w", p.ID, err)
		}
		t, err := parseTime(ts)
		if err != nil {
			return err
		}
		p.CreatedAt = t
		out = append(out, p)
		return nil
	})
	if err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return out, nil
}

func loadHistoryCuts(ctx context.Context, q queryer, id ident.GameID, activeOnly bool) ([]story.HistoryCutRecord, error) {
	query := `SELECT h.id,h.game_id,h.owning_message_id,h.owning_swipe_index,h.first_left_message_id,h.last_left_message_id,
h.dropped_lore_ids,h.dropped_character_ids,h.created_at FROM history_cuts h`
	if activeOnly {
		query += " JOIN messages m ON m.id=h.owning_message_id AND m.active_swipe_index=h.owning_swipe_index"
	}
	query += " WHERE h.game_id=?"
	if activeOnly {
		query += " ORDER BY h.owning_message_id ASC, h.id ASC"
	} else {
		query += " ORDER BY h.owning_message_id ASC, h.owning_swipe_index ASC, h.id ASC"
	}
	out := []story.HistoryCutRecord{}
	err := eachRow(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var h story.HistoryCutRecord
		var loreRaw, charsRaw, ts string
		if err := r.Scan(&h.ID, &h.GameID, &h.OwningMessageID, &h.OwningSwipeIndex, &h.FirstLeftMessageID, &h.LastLeftMessageID,
			&loreRaw, &charsRaw, &ts); err != nil {
			return err
		}
		if err := h.Validate(); err != nil {
			return fmt.Errorf("history cut %d: %w", h.ID, err)
		}
		var lore []string
		if err := decodeJSON(loreRaw, &lore); err != nil {
			return err
		}
		if len(lore) > 0 {
			h.DroppedLoreIDs = fromStrings[ident.LoreKey](lore)
		}
		var chars []string
		if err := decodeJSON(charsRaw, &chars); err != nil {
			return err
		}
		if len(chars) > 0 {
			h.DroppedCharacterIDs = fromStrings[ident.CharacterID](chars)
		}
		t, err := parseTime(ts)
		if err != nil {
			return err
		}
		h.CreatedAt = t
		out = append(out, h)
		return nil
	})
	if err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return out, nil
}
