.NarratorMode, &g.Settings.Perspective, &g.Settings.Tense,
		&g.Settings.Presets.System, &g.Settings.Presets.Quantifier, &g.Settings.Presets.Impersonate, &g.Settings.Presets.Options,
		&g.Settings.OptionsAlwaysOn, &g.Settings.AuthorsNote, &fl, &fr); err != nil {
		return g, err
	}
	var err error
	if g.CreatedAt, err = dbx.ParseTime(created); err != nil {
		return g, err
	}
	if g.UpdatedAt, err = dbx.ParseTime(updated); err != nil {
		return g, err
	}
	if fl.Valid {
		g.Failure = &sp.FailureLine{Line: fl.String, Raw: fr.String}
	}
	return g, nil
}

// LoadGame reads one Game; a missing or unreadable Game is *ReadError{RecordGame}.
func LoadGame(ctx context.Context, q dbx.Q, id sp.GameID) (sp.Game, error) {
	g, err := scanGame(q.QueryRowContext(ctx, "SELECT "+gameCols+" FROM games WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		err = sp.ErrNotFound
	}
	if err != nil {
		return sp.Game{}, &sp.ReadError{Record: sp.RecordGame, Err: err}
	}
	return g, nil
}

func insertSwipe(ctx context.Context, q dbx.Q, msgID sp.MessageID, idx int, sw sp.NewSwipe) error {
	var key, name, dir string
	has := false
	if sw.EventRecord != nil {
		has = true
		key, name, dir = string(sw.EventRecord.TriggerKey), sw.EventRecord.Name, sw.EventRecord.Direction
	}
	_, err := q.ExecContext(ctx, `INSERT INTO swipes(message_id,idx,text,has_event,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
VALUES(?,?,?,?,?,?,?,?,?,?)`,
		msgID, idx, sw.Text, dbx.Bool(has), key, name, dir, sw.GuideDirection, sw.ImpersonateDirection, dbx.Enc(sw.State))
	return err
}

func setDock(ctx context.Context, q dbx.Q, id sp.GameID, d sp.Dock) error {
	var fl, fr any
	if d.Failure != nil {
		fl, fr = d.Failure.Line, d.Failure.Raw
	}
	_, err := q.ExecContext(ctx, `INSERT INTO docks(game_id,offered,failure_line,failure_raw) VALUES(?,?,?,?)
ON CONFLICT(game_id) DO UPDATE SET offered=excluded.offered, failure_line=excluded.failure_line, failure_raw=excluded.failure_raw`,
		id, dbx.Enc(d.Offered), fl, fr)
	return err
}

// LoadStory reads all Messages oldest-first with Swipes, verifying every Story invariant.
func LoadStory(ctx context.Context, q dbx.Q, id sp.GameID) ([]sp.Message, error) {
	fail := func(err error) ([]sp.Message, error) {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	msgs := []sp.Message{}
	pos := map[sp.MessageID]int{}
	err := dbx.Each(ctx, q, "SELECT id,kind,timestamp,active_swipe_index FROM messages WHERE game_id=? ORDER BY id", []any{id},
		func(r *sql.Rows) error {
			m := sp.Message{GameID: id}
			var ts string
			if err := r.Scan(&m.ID, &m.Kind, &ts, &m.ActiveSwipeIndex); err != nil {
				return err
			}
			t, err := dbx.ParseTime(ts)
			if err != nil {
				return err
			}
			m.Timestamp = t
			pos[m.ID] = len(msgs)
			msgs = append(msgs, m)
			return nil
		})
	if err != nil {
		return fail(err)
	}
	err = dbx.Each(ctx, q, `SELECT s.message_id,s.idx,s.text,s.has_event,s.event_trigger_key,s.event_name,s.event_direction,
s.guide_direction,s.impersonate_direction,s.state FROM swipes s JOIN messages m ON m.id=s.message_id
WHERE m.game_id=? ORDER BY s.message_id, s.idx`, []any{id}, func(r *sql.Rows) error {
		var mid sp.MessageID
		var sw sp.Swipe
		var has bool
		var key, name, dir, state string
		if err := r.Scan(&mid, &sw.Index, &sw.Text, &has, &key, &name, &dir, &sw.GuideDirection, &sw.ImpersonateDirection, &state); err != nil {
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
		if has {
			sw.EventRecord = &sp.EventRecord{TriggerKey: sp.TriggerKey(key), Name: name, Direction: dir}
		}
		if err := dbx.Dec(state, &sw.State); err != nil {
			return fmt.Errorf("message %d swipe %d: bad state: %w", mid, sw.Index, err)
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
	return msgs, nil
}

// LoadDock reads the Game's dock.
func LoadDock(ctx context.Context, q dbx.Q, id sp.GameID) (sp.Dock, error) {
	var offered string
	var fl, fr sql.NullString
	err := q.QueryRowContext(ctx, "SELECT offered,failure_line,failure_raw FROM docks WHERE game_id=?", id).Scan(&offered, &fl, &fr)
	if errors.Is(err, sql.ErrNoRows) {
		err = sp.ErrNotFound
	}
	var d sp.Dock
	if err == nil {
		err = dbx.Dec(offered, &d.Offered)
	}
	if err != nil {
		return sp.Dock{}, &sp.ReadError{Record: sp.RecordDock, Err: err}
	}
	if fl.Valid {
		d.Failure = &sp.FailureLine{Line: fl.String, Raw: fr.String}
	}
	return d, nil
}

// LoadChats reads all Rewrite chats of the Game keyed by Message.
func LoadChats(ctx context.Context, q dbx.Q, id sp.GameID) (map[sp.MessageID]sp.RewriteChat, error) {
	fail := func(err error) (map[sp.MessageID]sp.RewriteChat, error) {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	type loc struct {
		chat *sp.RewriteChat
		i    int
	}
	chats := map[sp.MessageID]*sp.RewriteChat{}
	reqs := map[sp.RequestID]loc{}
	err := dbx.Each(ctx, q, `SELECT r.message_id,r.id,r.text,r.shown_draft FROM rewrite_requests r JOIN messages m ON m.id=r.message_id
WHERE m.game_id=? ORDER BY r.message_id, r.seq`, []any{id}, func(rows *sql.Rows) error {
		var mid sp.MessageID
		rq := sp.RewriteRequest{Drafts: []sp.Draft{}}
		if err := rows.Scan(&mid, &rq.ID, &rq.Text, &rq.ShownDraft); err != nil {
			return err
		}
		c := chats[mid]
		if c == nil {
			c = &sp.RewriteChat{MessageID: mid}
			chats[mid] = c
		}
		c.Requests = append(c.Requests, rq)
		reqs[rq.ID] = loc{c, len(c.Requests) - 1}
		return nil
	})
	if err != nil {
		return fail(err)
	}
	err = dbx.Each(ctx, q, `SELECT d.request_id,d.id,d.text,d.used,d.created_at FROM rewrite_drafts d
JOIN rewrite_requests r ON r.id=d.request_id JOIN messages m ON m.id=r.message_id
WHERE m.game_id=? ORDER BY d.request_id, d.seq`, []any{id}, func(rows *sql.Rows) error {
		var rid sp.RequestID
		var d sp.Draft
		var ts string
		if err := rows.Scan(&rid, &d.ID, &d.Text, &d.Used, &ts); err != nil {
			return err
		}
		t, err := dbx.ParseTime(ts)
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
	out := make(map[sp.MessageID]sp.RewriteChat, len(chats))
	for k, c := range chats {
		out[k] = *c
	}
	return out, nil
}

// LoadMemory reads Memory entries: of active Swipes only, or of every Swipe.
func LoadMemory(ctx context.Context, q dbx.Q, id sp.GameID, activeOnly bool) ([]sp.MemoryEntry, error) {
	query := `SELECT e.id,e.owning_message_id,e.owning_swipe_index,e.first_message_id,e.last_message_id,e.story_time,e.place,
e.took_part,e.others,e.what_happened,e.position FROM memory_entries e`
	if activeOnly {
		query += " JOIN messages m ON m.id=e.owning_message_id AND m.active_swipe_index=e.owning_swipe_index"
	}
	query += " WHERE e.game_id=? ORDER BY e.owning_message_id,e.owning_swipe_index,e.position,e.id"
	out := []sp.MemoryEntry{}
	err := dbx.Each(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var e sp.MemoryEntry
		var took, others string
		if err := r.Scan(&e.ID, &e.OwningMessageID, &e.OwningSwipeIndex, &e.FirstMessageID, &e.LastMessageID,
			&e.StoryTime, &e.Place, &took, &others, &e.WhatHappened, &e.Position); err != nil {
			return err
		}
		if err := dbx.Dec(took, &e.TookPart); err != nil {
			return err
		}
		if err := dbx.Dec(others, &e.Others); err != nil {
			return err
		}
		out = append(out, e)
		return nil
	})
	if err != nil {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	return out, nil
}

// LoadCards reads unowned Card changes plus owned ones (of active Swipes only, or of every Swipe).
func LoadCards(ctx context.Context, q dbx.Q, id sp.GameID, activeOnly bool) ([]sp.CardChange, error) {
	query := `SELECT id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,
partner_kind,partner_id,partner_name,replaced_text,new_text,created_at FROM card_changes c WHERE game_id=?`
	if activeOnly {
		query += " AND (owning_message_id IS NULL OR EXISTS (SELECT 1 FROM messages m WHERE m.id=c.owning_message_id AND m.active_swipe_index=c.owning_swipe_index))"
	}
	query += " ORDER BY created_at, id"
	out := []sp.CardChange{}
	err := dbx.Each(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var c sp.CardChange
		var om, oi sql.NullInt64
		var ts string
		if err := r.Scan(&c.ID, &c.GameID, &om, &oi, &c.Origin, &c.SourceMessageID, &c.TargetKind, &c.TargetID, &c.TargetName,
			&c.Field, &c.PartnerKind, &c.PartnerID, &c.PartnerName, &c.ReplacedText, &c.NewText, &ts); err != nil {
			return err
		}
		if om.Valid {
			m := sp.MessageID(om.Int64)
			i := int(oi.Int64)
			c.OwningMessageID, c.OwningSwipeIndex = &m, &i
		}
		t, err := dbx.ParseTime(ts)
		if err != nil {
			return err
		}
		c.CreatedAt = t
		out = append(out, c)
		return nil
	})
	if err != nil {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	return out, nil
}
```

```go
// file: internal/adapters/storage/chronicle/play/gametx.go
package play

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// gtx is the GameTx handed to Update callbacks. It only ever uses the write transaction q.
type gtx struct {
	ctx     context.Context
	q       dbx.Q
	db      *dbx.DB
	id      sp.GameID
	mutated bool
}

var _ sp.GameTx = (*gtx)(nil)

func isNarr(k sp.MessageKind) bool {
	return k == sp.MessageOpeningNarration || k == sp.MessageNarration || k == sp.MessageEventNarration
}

func validKind(k sp.MessageKind) bool {
	switch k {
	case sp.MessageOpeningNarration, sp.MessageTypedInput, sp.MessageImpersonateInput, sp.MessageNarration, sp.MessageEventNarration:
		return true
	}
	return false
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sp.ErrNotFound
	}
	return nil
}

func (t *gtx) Game() (sp.Game, error)      { return LoadGame(t.ctx, t.q, t.id) }
func (t *gtx) Story() ([]sp.Message, error) { return LoadStory(t.ctx, t.q, t.id) }
func (t *gtx) Dock() (sp.Dock, error)       { return LoadDock(t.ctx, t.q, t.id) }
func (t *gtx) RewriteChats() (map[sp.MessageID]sp.RewriteChat, error) {
	return LoadChats(t.ctx, t.q, t.id)
}
func (t *gtx) MemoryEntries() ([]sp.MemoryEntry, error) { return LoadMemory(t.ctx, t.q, t.id, true) }
func (t *gtx) CardChanges() ([]sp.CardChange, error)    { return LoadCards(t.ctx, t.q, t.id, true) }

// msg checks that msgID belongs to this Game and returns its kind and active Swipe index.
func (t *gtx) msg(id sp.MessageID) (sp.MessageKind, int, error) {
	var kind sp.MessageKind
	var active int
	err := t.q.QueryRowContext(t.ctx, "SELECT kind,active_swipe_index FROM messages WHERE id=? AND game_id=?", id, t.id).Scan(&kind, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, fmt.Errorf("%w: message %d", sp.ErrNotFound, id)
	}
	return kind, active, err
}

func (t *gtx) requireLast(id sp.MessageID) (sp.MessageKind, int, error) {
	kind, active, err := t.msg(id)
	if err != nil {
		return "", 0, err
	}
	var last sp.MessageID
	if err := t.q.QueryRowContext(t.ctx, "SELECT COALESCE(MAX(id),0) FROM messages WHERE game_id=?", t.id).Scan(&last); err != nil {
		return "", 0, err
	}
	if last != id {
		return "", 0, fmt.Errorf("%w: message %d", sp.ErrNotLastMessage, id)
	}
	return kind, active, nil
}

func (t *gtx) bump(now time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET updated_at=? WHERE id=?", dbx.FormatTime(now), t.id)
	return err
}

func (t *gtx) emptyDock() error { return setDock(t.ctx, t.q, t.id, sp.Dock{}) }

func (t *gtx) clearFailureAndBump(now time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET failure_line=NULL, failure_raw=NULL, updated_at=? WHERE id=?", dbx.FormatTime(now), t.id)
	return err
}

func (t *gtx) swipeCount(msgID sp.MessageID) (int, error) {
	var n int
	err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM swipes WHERE message_id=?", msgID).Scan(&n)
	return n, err
}

func (t *gtx) state(msgID sp.MessageID, idx int) (sp.SwipeState, error) {
	var raw string
	err := t.q.QueryRowContext(t.ctx, "SELECT state FROM swipes WHERE message_id=? AND idx=?", msgID, idx).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return sp.SwipeState{}, sp.ErrNotFound
	}
	if err != nil {
		return sp.SwipeState{}, err
	}
	var st sp.SwipeState
	if err := dbx.Dec(raw, &st); err != nil {
		return sp.SwipeState{}, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	return st, nil
}

func insertMessage(ctx context.Context, q dbx.Q, gid sp.GameID, kind sp.MessageKind, ts time.Time, sw sp.NewSwipe) (sp.MessageID, error) {
	res, err := q.ExecContext(ctx, "INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?,?,?,0)", gid, kind, dbx.FormatTime(ts))
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := insertSwipe(ctx, q, sp.MessageID(n), 0, sw); err != nil {
		return 0, err
	}
	return sp.MessageID(n), nil
}

func (t *gtx) SaveText(entries ...sp.NewMessage) ([]sp.MessageID, error) {
	if len(entries) == 0 {
		return nil, bad("no messages to save")
	}
	for _, e := range entries {
		if !validKind(e.Kind) {
			return nil, bad("invalid message kind %q", e.Kind)
		}
	}
	t.mutated = true
	now := t.db.Now()
	ids := make([]sp.MessageID, 0, len(entries))
	empty := false
	for _, e := range entries {
		ts := now
		if !e.Timestamp.IsZero() {
			ts = e.Timestamp.UTC()
		}
		id, err := insertMessage(t.ctx, t.q, t.id, e.Kind, ts, e.Swipe)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
		if isNarr(e.Kind) {
			empty = true
		}
	}
	if empty {
		if err := t.emptyDock(); err != nil {
			return nil, err
		}
	}
	if err := t.bump(now); err != nil {
		return nil, err
	}
	return ids, nil
}

func (t *gtx) AddSwipe(msgID sp.MessageID, swipe sp.NewSwipe) (int, error) {
	kind, _, err := t.requireLast(msgID)
	if err != nil {
		return 0, err
	}
	n, err := t.swipeCount(msgID)
	if err != nil {
		return 0, err
	}
	t.mutated = true
	if err := insertSwipe(t.ctx, t.q, msgID, n, swipe); err != nil {
		return 0, err
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=?", n, msgID); err != nil {
		return 0, err
	}
	if isNarr(kind) {
		if err := t.emptyDock(); err != nil {
			return 0, err
		}
	}
	return n, t.bump(t.db.Now())
}

func (t *gtx) AddEvent(msg sp.NewMessage) (sp.MessageID, error) {
	if msg.Kind == "" {
		msg.Kind = sp.MessageEventNarration
	}
	if msg.Kind != sp.MessageEventNarration {
		return 0, bad("AddEvent needs an event narration, got %q", msg.Kind)
	}
	t.mutated = true
	now := t.db.Now()
	ts := now
	if !msg.Timestamp.IsZero() {
		ts = msg.Timestamp.UTC()
	}
	id, err := insertMessage(t.ctx, t.q, t.id, msg.Kind, ts, msg.Swipe)
	if err != nil {
		return 0, err
	}
	if err := t.emptyDock(); err != nil {
		return 0, err
	}
	return id, t.bump(now)
}

func (t *gtx) SaveReading(msgID sp.MessageID, state sp.SwipeState) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	t.mutated = true
	if err := affected(t.q.ExecContext(t.ctx, "UPDATE swipes SET state=? WHERE message_id=? AND idx=?", dbx.Enc(state), msgID, active)); err != nil {
		return err
	}
	return t.bump(t.db.Now())
}

func (t *gtx) EditMessage(msgID sp.MessageID, text string) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	t.mutated = true
	if err := affected(t.q.ExecContext(t.ctx, "UPDATE swipes SET text=? WHERE message_id=? AND idx=?", text, msgID, active)); err != nil {
		return err
	}
	return t.bump(t.db.Now())
}

func (t *gtx) SetRoom(msgID sp.MessageID, roomID sp.RoomID, addedRoom *sp.AddedRoom) error {
	_, active, err := t.requireLast(msgID)
	if err != nil {
		return err
	}
	if addedRoom != nil && addedRoom.ID != "" && addedRoom.ID != roomID {
		return bad("added room id %q does not match room %q", addedRoom.ID, roomID)
	}
	st, err := t.state(msgID, active)
	if err != nil {
		return err
	}
	st.CurrentRoomID = roomID
	st.PlayerChosenRoom = true
	if addedRoom != nil {
		ar := *addedRoom
		ar.ID = roomID
		if st.AddedRooms == nil {
			st.AddedRooms = map[sp.RoomID]sp.AddedRoom{}
		}
		st.AddedRooms[roomID] = ar
	}
	t.mutated = true
	if err := affected(t.q.ExecContext(t.ctx, "UPDATE swipes SET state=? WHERE message_id=? AND idx=?", dbx.Enc(st), msgID, active)); err != nil {
		return err
	}
	return t.bump(t.db.Now())
}

func (t *gtx) SwitchSwipe(msgID sp.MessageID, swipeIndex int) error {
	if _, _, err := t.requireLast(msgID); err != nil {
		return err
	}
	n, err := t.swipeCount(msgID)
	if err != nil {
		return err
	}
	if swipeIndex < 0 || swipeIndex >= n {
		return bad("swipe index %d out of range 0..%d", swipeIndex, n-1)
	}
	t.mutated = true
	if _, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=?", swipeIndex, msgID); err != nil {
		return err
	}
	if err := t.emptyDock(); err != nil {
		return err
	}
	return t.clearFailureAndBump(t.db.Now())
}

func (t *gtx) DeleteLast() error {
	var n int
	var last sp.MessageID
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*), COALESCE(MAX(id),0) FROM messages WHERE game_id=?", t.id).Scan(&n, &last); err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: game has no messages", sp.ErrNotFound)
	}
	if n == 1 {
		return sp.ErrCannotDeleteOpening
	}
	t.mutated = true
	if _, err := t.q.ExecContext(t.ctx, "DELETE FROM messages WHERE id=?", last); err != nil { // cascades swipes, chat, owned memory/cards
		return err
	}
	if err := t.emptyDock(); err != nil {
		return err
	}
	return t.clearFailureAndBump(t.db.Now())
}

func (t *gtx) SetFailure(line *sp.FailureLine) error {
	var fl, fr any
	if line != nil {
		fl, fr = line.Line, line.Raw
	}
	t.mutated = true
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET failure_line=?, failure_raw=? WHERE id=?", fl, fr, t.id)
	return err
}

func (t *gtx) SetDock(dock sp.Dock) error {
	t.mutated = true
	return setDock(t.ctx, t.q, t.id, dock)
}

func (t *gtx) UpdateGameSettings(displayName string, s sp.GameSettings) error {
	name := strings.TrimSpace(displayName)
	if name == "" {
		return bad("display name must not be empty")
	}
	t.mutated = true
	_, err := t.q.ExecContext(t.ctx, `UPDATE games SET display_name=?, narrator_mode=?, perspective=?, tense=?, preset_system=?, preset_quantifier=?,
preset_impersonate=?, preset_options=?, options_always_on=?, authors_note=?, updated_at=? WHERE id=?`,
		name, s.NarratorMode, s.Perspective, s.Tense, s.Presets.System, s.Presets.Quantifier, s.Presets.Impersonate, s.Presets.Options,
		dbx.Bool(s.OptionsAlwaysOn), s.AuthorsNote, dbx.FormatTime(t.db.Now()), t.id)
	return err
}
```

```go
// file: internal/adapters/storage/chronicle/play/rewrite.go
package play

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func (t *gtx) AddChatRequest(msgID sp.MessageID, text string) (sp.RequestID, error) {
	if _, _, err := t.msg(msgID); err != nil {
		return 0, err
	}
	t.mutated = true
	if _, err := t.q.ExecContext(t.ctx, "INSERT OR IGNORE INTO rewrite_chats(message_id) VALUES(?)", msgID); err != nil {
		return 0, err
	}
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO rewrite_requests(message_id,seq,text,shown_draft)
VALUES(?, (SELECT COALESCE(MAX(seq),-1)+1 FROM rewrite_requests WHERE message_id=?), ?, -1)`, msgID, msgID, text)
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	return sp.RequestID(n), err
}

func (t *gtx) requestOf(msgID sp.MessageID, reqID sp.RequestID) error {
	ok, err := dbx.Exists(t.ctx, t.q, "SELECT 1 FROM rewrite_requests WHERE id=? AND message_id=?", reqID, msgID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: request %d", sp.ErrNotFound, reqID)
	}
	return nil
}

func (t *gtx) StoreDraft(msgID sp.MessageID, reqID sp.RequestID, text string) (sp.DraftID, error) {
	if _, _, err := t.msg(msgID); err != nil {
		return 0, err
	}
	if err := t.requestOf(msgID, reqID); err != nil {
		return 0, err
	}
	var n int
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM rewrite_drafts WHERE request_id=?", reqID).Scan(&n); err != nil {
		return 0, err
	}
	t.mutated = true
	res, err := t.q.ExecContext(t.ctx, "INSERT INTO rewrite_drafts(request_id,seq,text,used,created_at) VALUES(?,?,?,0,?)",
		reqID, n, text, dbx.FormatTime(t.db.Now()))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = t.q.ExecContext(t.ctx, "UPDATE rewrite_requests SET shown_draft=? WHERE id=?", n, reqID)
	return sp.DraftID(id), err
}

func (t *gtx) ShowDraft(msgID sp.MessageID, reqID sp.RequestID, draftIndex int) error {
	if _, _, err := t.msg(msgID); err != nil {
		return err
	}
	var seq, maxSeq int
	err := t.q.QueryRowContext(t.ctx,
		"SELECT r.seq, (SELECT MAX(seq) FROM rewrite_requests WHERE message_id=?) FROM rewrite_requests r WHERE r.id=? AND r.message_id=?",
		msgID, reqID, msgID).Scan(&seq, &maxSeq)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: request %d", sp.ErrNotFound, reqID)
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
		return fmt.Errorf("%w: %d of %d", sp.ErrInvalidDraftIndex, draftIndex, n)
	}
	t.mutated = true
	_, err = t.q.ExecContext(t.ctx, "UPDATE rewrite_requests SET shown_draft=? WHERE id=?", draftIndex, reqID)
	return err
}

func (t *gtx) UseDraft(msgID sp.MessageID, draftID sp.DraftID) (int, error) {
	kind, prior, err := t.requireLast(msgID)
	if err != nil {
		return 0, err
	}
	var text string
	var used bool
	err = t.q.QueryRowContext(t.ctx,
		"SELECT d.text, d.used FROM rewrite_drafts d JOIN rewrite_requests r ON r.id=d.request_id WHERE d.id=? AND r.message_id=?",
		draftID, msgID).Scan(&text, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("%w: draft %d", sp.ErrNotFound, draftID)
	}
	if err != nil {
		return 0, err
	}
	if used {
		return 0, fmt.Errorf("%w: draft %d", sp.ErrDraftUsed, draftID)
	}
	now := t.db.Now()
	n, err := t.swipeCount(msgID)
	if err != nil {
		return 0, err
	}
	t.mutated = true
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO swipes(message_id,idx,text,has_event,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
SELECT message_id, ?, ?, has_event, event_trigger_key, event_name, event_direction, guide_direction, impersonate_direction, state
FROM swipes WHERE message_id=? AND idx=?`, n, text, msgID, prior)
	if err != nil {
		return 0, err
	}
	if c, err := res.RowsAffected(); err != nil || c != 1 {
		return 0, &sp.ReadError{Record: sp.RecordStory, Err: fmt.Errorf("message %d: active swipe %d missing", msgID, prior)}
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE rewrite_drafts SET used=1 WHERE id=?", draftID); err != nil {
		return 0, err
	}
	// Copy Memory entries that do not cover msgID. Message IDs ascend with story order, so
	// first<=msgID<=last (both endpoints present in this Game) is the "covers" test; an entry with a
	// missing endpoint is copied.
	if _, err := t.q.ExecContext(t.ctx, `INSERT INTO memory_entries(game_id,owning_message_id,owning_swipe_index,first_message_id,last_message_id,story_time,place,took_part,others,what_happened,position)
SELECT game_id, owning_message_id, ?, first_message_id, last_message_id, story_time, place, took_part, others, what_happened, position
FROM memory_entries e WHERE owning_message_id=? AND owning_swipe_index=?
AND NOT (EXISTS (SELECT 1 FROM messages WHERE id=e.first_message_id AND game_id=e.game_id)
     AND EXISTS (SELECT 1 FROM messages WHERE id=e.last_message_id AND game_id=e.game_id)
     AND e.first_message_id <= ? AND e.last_message_id >= ?)
ORDER BY e.id`, n, msgID, prior, msgID, msgID); err != nil {
		return 0, err
	}
	if _, err := t.q.ExecContext(t.ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,created_at)
SELECT game_id, owning_message_id, ?, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at
FROM card_changes WHERE owning_message_id=? AND owning_swipe_index=? AND source_message_id<>? ORDER BY id`, n, msgID, prior, msgID); err != nil {
		return 0, err
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=?", n, msgID); err != nil {
		return 0, err
	}
	if isNarr(kind) {
		if err := t.emptyDock(); err != nil {
			return 0, err
		}
	}
	return n, t.bump(now)
}

func (t *gtx) swipeExists(msgID sp.MessageID, idx int) error {
	ok, err := dbx.Exists(t.ctx, t.q,
		"SELECT 1 FROM swipes s JOIN messages m ON m.id=s.message_id WHERE s.message_id=? AND s.idx=? AND m.game_id=?", msgID, idx, t.id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: message %d swipe %d", sp.ErrNotFound, msgID, idx)
	}
	return nil
}

func (t *gtx) SaveMemoryEntries(msgID sp.MessageID, swipeIndex int, entries []sp.NewMemoryEntry) ([]sp.MemoryEntryID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, nil
	}
	t.mutated = true
	ids := make([]sp.MemoryEntryID, 0, len(entries))
	for _, e := range entries {
		res, err := t.q.ExecContext(t.ctx, `INSERT INTO memory_entries(game_id,owning_message_id,owning_swipe_index,first_message_id,last_message_id,story_time,place,took_part,others,what_happened,position)
VALUES(?,?,?,?,?,?,?,?,?,?,?)`, t.id, msgID, swipeIndex, e.FirstMessageID, e.LastMessageID, e.StoryTime, e.Place,
			dbx.Enc(e.TookPart), dbx.Enc(e.Others), e.WhatHappened, e.Position)
		if err != nil {
			return nil, err
		}
		n, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, sp.MemoryEntryID(n))
	}
	return ids, nil
}

func insertCard(t *gtx, owner *sp.MessageID, swipe int, c sp.NewCardChange, origin sp.CardChangeOrigin, now time.Time) (sp.CardChangeID, error) {
	var om, oi any
	if owner != nil {
		om, oi = int64(*owner), swipe
	}
	if c.Origin != "" {
		origin = c.Origin
	}
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, t.id, om, oi, origin, c.SourceMessageID, c.TargetKind, c.TargetID, c.TargetName, c.Field,
		c.PartnerKind, c.PartnerID, c.PartnerName, c.ReplacedText, c.NewText, dbx.FormatTime(now))
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	return sp.CardChangeID(n), err
}

func (t *gtx) SaveCardChanges(msgID sp.MessageID, swipeIndex int, changes []sp.NewCardChange) ([]sp.CardChangeID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return nil, nil
	}
	t.mutated = true
	now := t.db.Now()
	ids := make([]sp.CardChangeID, 0, len(changes))
	for _, c := range changes {
		id, err := insertCard(t, &msgID, swipeIndex, c, sp.OriginMemoryWriter, now)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (t *gtx) SaveManualCardChange(change sp.NewCardChange) (sp.CardChangeID, error) {
	t.mutated = true
	return insertCard(t, nil, 0, change, sp.OriginPlayer, t.db.Now())
}
```

```go
// file: internal/adapters/storage/chronicle/ledger/ledger.go
// Package ledger implements LLM message records, Role health, pruning and Game export.
package ledger

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/catalog"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// Ledger serves model-call records and ExportGame.
type Ledger struct {
	db  *dbx.DB
	cat *catalog.Catalog
}

// New builds a Ledger.
func New(db *dbx.DB, cat *catalog.Catalog) *Ledger { return &Ledger{db: db, cat: cat} }

const llmCols = "id,game_id,role,kind,connection_name,provider,model,called_at,raw_request,raw_response,parsed_text,error_text,unprompted_entries"

func scanLLM(sc dbx.Scanner) (sp.LLMMessage, error) {
	var m sp.LLMMessage
	var gid sql.NullInt64
	var at string
	var unp sql.NullString
	if err := sc.Scan(&m.ID, &gid, &m.Role, &m.Kind, &m.ConnectionName, &m.Provider, &m.Model, &at,
		&m.RawRequest, &m.RawResponse, &m.ParsedText, &m.Error, &unp); err != nil {
		return m, err
	}
	t, err := dbx.ParseTime(at)
	if err != nil {
		return m, err
	}
	m.At = t
	if gid.Valid {
		g := sp.GameID(gid.Int64)
		m.GameID = &g
	}
	if unp.Valid {
		if err := dbx.Dec(unp.String, &m.UnpromptedEntries); err != nil {
			return m, err
		}
	}
	return m, nil
}

// LoadCalls reads LLM rows with an optional WHERE clause and a full ORDER/LIMIT suffix.
func LoadCalls(ctx context.Context, q dbx.Q, where string, args []any, suffix string) ([]sp.LLMMessage, error) {
	out := []sp.LLMMessage{}
	err := dbx.Each(ctx, q, "SELECT "+llmCols+" FROM llm_messages "+where+" "+suffix, args, func(r *sql.Rows) error {
		m, err := scanLLM(r)
		if err != nil {
			return err
		}
		out = append(out, m)
		return nil
	})
	return out, err
}

func validRole(r sp.Role) bool {
	switch r {
	case sp.RoleNarrator, sp.RoleQuantifier, sp.RoleOptions, sp.RoleTrigger, sp.RoleStoryMemory:
		return true
	}
	return false
}

func validCallKind(k sp.CallKind) bool {
	switch k {
	case sp.CallNarration, sp.CallImpersonate, sp.CallEvent, sp.CallQuantifier, sp.CallOptions, sp.CallStoryMemory, sp.CallRewrite:
		return true
	}
	return false
}

func blob(b []byte) any {
	if b == nil {
		return nil
	}
	return b
}

// RecordCall stores one model call; it never touches Game.Failure.
func (l *Ledger) RecordCall(ctx context.Context, msg sp.LLMMessage) (int64, error) {
	if !validRole(msg.Role) || !validCallKind(msg.Kind) {
		return 0, fmt.Errorf("%w: role %q kind %q", sp.ErrInvalidInput, msg.Role, msg.Kind)
	}
	var id int64
	err := l.db.Write(ctx, func(q dbx.Q) (bool, error) {
		var gid any
		if msg.GameID != nil {
			ok, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE id=?", *msg.GameID)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, fmt.Errorf("%w: game %d", sp.ErrNotFound, *msg.GameID)
			}
			gid = int64(*msg.GameID)
		}
		at := msg.At.UTC()
		if msg.At.IsZero() {
			at = l.db.Now()
		}
		var unp any
		if msg.UnpromptedEntries != nil {
			unp = dbx.Enc(msg.UnpromptedEntries)
		}
		res, err := q.ExecContext(ctx, "INSERT INTO llm_messages("+llmCols[len("id,"):]+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			gid, msg.Role, msg.Kind, msg.ConnectionName, msg.Provider, msg.Model, dbx.FormatTime(at),
			blob(msg.RawRequest), blob(msg.RawResponse), msg.ParsedText, msg.Error, unp)
		if err != nil {
			return false, err
		}
		id, err = res.LastInsertId()
		return err == nil, err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// ListLLMMessages returns rows newest first, optionally for one Game.
func (l *Ledger) ListLLMMessages(ctx context.Context, gameFilter *sp.GameID, limit int) ([]sp.LLMMessage, error) {
	if limit <= 0 {
		limit = sp.DefaultLLMMessagesLimit
	}
	return dbx.View(ctx, l.db, func(q dbx.Q) ([]sp.LLMMessage, error) {
		if gameFilter == nil {
			return LoadCalls(ctx, q, "", nil, "ORDER BY id DESC LIMIT ?")
		}
		return LoadCalls(ctx, q, "WHERE game_id=?", nil, "ORDER BY id DESC LIMIT ?")
	}), nil
}
```

Wait: that last function has a bug (wrong return shape, missing args). Corrected replacement for `ListLLMMessages` (this supersedes the one above; the rest of `ledger.go` continues below it):

```go
// file: internal/adapters/storage/chronicle/ledger/ledger.go (ListLLMMessages, corrected)
func (l *Ledger) ListLLMMessages(ctx context.Context, gameFilter *sp.GameID, limit int) ([]sp.LLMMessage, error) {
	if limit <= 0 {
		limit = sp.DefaultLLMMessagesLimit
	}
	return dbx.View(ctx, l.db, func(q dbx.Q) ([]sp.LLMMessage, error) {
		if gameFilter == nil {
			return LoadCalls(ctx, q, "", []any{limit}, "ORDER BY id DESC LIMIT ?")
		}
		return LoadCalls(ctx, q, "WHERE game_id=?", []any{*gameFilter, limit}, "ORDER BY id DESC LIMIT ?")
	})
}

// ListAllLLMMessages returns every row ascending by ID.
func (l *Ledger) ListAllLLMMessages(ctx context.Context) ([]sp.LLMMessage, error) {
	return dbx.View(ctx, l.db, func(q dbx.Q) ([]sp.LLMMessage, error) {
		return LoadCalls(ctx, q, "", nil, "ORDER BY id ASC")
	})
}

// NewestPerRole returns the newest row of each Role that has any row, across all Games.
func (l *Ledger) NewestPerRole(ctx context.Context) (map[sp.Role]sp.LLMMessage, error) {
	return dbx.View(ctx, l.db, func(q dbx.Q) (map[sp.Role]sp.LLMMessage, error) {
		rows, err := LoadCalls(ctx, q, "WHERE id IN (SELECT MAX(id) FROM llm_messages GROUP BY role)", nil, "ORDER BY id")
		out := make(map[sp.Role]sp.LLMMessage, len(rows))
		for _, m := range rows {
			out[m.Role] = m
		}
		return out, err
	})
}

// PruneLLMMessages keeps the newest keepPerGame rows per Game (and per NULL group), but never the
// single newest row of any Role.
func (l *Ledger) PruneLLMMessages(ctx context.Context, keepPerGame int) (int, error) {
	if keepPerGame < 0 {
		return 0, fmt.Errorf("%w: keepPerGame %d", sp.ErrInvalidInput, keepPerGame)
	}
	var deleted int
	err := l.db.Write(ctx, func(q dbx.Q) (bool, error) {
		res, err := q.ExecContext(ctx, `DELETE FROM llm_messages
WHERE id NOT IN (SELECT MAX(id) FROM llm_messages GROUP BY role)
  AND id IN (SELECT id FROM (SELECT id, ROW_NUMBER() OVER (PARTITION BY game_id ORDER BY id DESC) AS rn FROM llm_messages) WHERE rn > ?)`, keepPerGame)
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		deleted = int(n)
		return n > 0, err
	})
	if err != nil {
		return 0, err
	}
	return deleted, nil
}
```

In the file as submitted, delete the first (broken) `ListLLMMessages` and keep the corrected one.

```go
// file: internal/adapters/storage/chronicle/ledger/export.go
package ledger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/catalog"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/play"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func copyOf[T any](s []T) []T { return append([]T{}, s...) }

type swKey struct {
	m sp.MessageID
	i int
}

// ExportGame builds a consistent read-only GameExport inside one read snapshot.
func (l *Ledger) ExportGame(ctx context.Context, id sp.GameID) (sp.GameExport, error) {
	return dbx.View(ctx, l.db, func(q dbx.Q) (sp.GameExport, error) {
		var zero sp.GameExport
		g, err := play.LoadGame(ctx, q, id)
		if err != nil {
			return zero, err
		}
		w, err := l.cat.WorldQ(ctx, q, g.WorldKey)
		if err != nil {
			return zero, err
		}
		per, err := l.cat.PersonaQ(ctx, q, g.PersonaKey)
		if err != nil {
			return zero, err
		}
		chars, err := l.cat.CharactersQ(ctx, q, g.WorldKey)
		if err != nil {
			return zero, &sp.ReadError{Record: sp.RecordCharacter, Err: err}
		}
		set, err := catalog.LoadSettings(ctx, q)
		if err != nil {
			return zero, err
		}
		story, err := play.LoadStory(ctx, q, id)
		if err != nil {
			return zero, err
		}
		mem, err := play.LoadMemory(ctx, q, id, false)
		if err != nil {
			return zero, err
		}
		allCards, err := play.LoadCards(ctx, q, id, false)
		if err != nil {
			return zero, err
		}
		activeCards, err := play.LoadCards(ctx, q, id, true)
		if err != nil {
			return zero, err
		}
		calls, err := LoadCalls(ctx, q, "WHERE game_id=?", []any{id}, "ORDER BY id ASC")
		if err != nil {
			return zero, err
		}
		pick := func(pid sp.PresetID) (*sp.ExportPreset, error) {
			if pid == "" {
				return nil, nil
			}
			p, err := l.cat.PresetQ(ctx, q, pid)
			if err != nil {
				if errors.Is(err, sp.ErrNotFound) {
					return nil, nil
				}
				return nil, err
			}
			return exportPreset(p), nil
		}
		var chosen sp.ExportChosenPresets
		if chosen.System, err = pick(g.Settings.Presets.System); err != nil {
			return zero, err
		}
		if chosen.Quantifier, err = pick(g.Settings.Presets.Quantifier); err != nil {
			return zero, err
		}
		if chosen.Impersonate, err = pick(g.Settings.Presets.Impersonate); err != nil {
			return zero, err
		}
		if chosen.Options, err = pick(g.Settings.Presets.Options); err != nil {
			return zero, err
		}

		memBy := map[swKey][]sp.ExportMemoryEntry{}
		for _, e := range mem {
			k := swKey{e.OwningMessageID, e.OwningSwipeIndex}
			memBy[k] = append(memBy[k], sp.ExportMemoryEntry{
				ID: e.ID, OwningMessageID: e.OwningMessageID, OwningSwipeIndex: e.OwningSwipeIndex,
				FirstMessageID: e.FirstMessageID, LastMessageID: e.LastMessageID, StoryTime: e.StoryTime, Place: e.Place,
				TookPart: copyOf(e.TookPart), Others: copyOf(e.Others), WhatHappened: e.WhatHappened, Position: e.Position,
			})
		}
		cardBy := map[swKey][]sp.ExportCardChange{}
		for _, c := range allCards {
			if c.OwningMessageID != nil && c.OwningSwipeIndex != nil {
				k := swKey{*c.OwningMessageID, *c.OwningSwipeIndex}
				cardBy[k] = append(cardBy[k], exportCard(c))
			}
		}

		ex := sp.GameExport{
			SchemaVersion: sp.ExportSchemaVersion,
			ExportedAt:    ts(l.db.Now()),
			Game:          exportGame(g),
			World:         exportWorld(w, per, chars),
			Story:         make([]sp.ExportMessage, 0, len(story)),
			CardChanges:   make([]sp.ExportCardChange, 0, len(activeCards)),
			LLMMessages:   make([]sp.ExportLLMMessage, 0, len(calls)),
			Settings:      exportSettings(set, chosen),
		}
		for _, m := range story {
			em := sp.ExportMessage{ID: m.ID, Kind: m.Kind, Timestamp: ts(m.Timestamp), ActiveSwipeIndex: m.ActiveSwipeIndex,
				Swipes: make([]sp.ExportSwipe, 0, len(m.Swipes))}
			for _, s := range m.Swipes {
				k := swKey{m.ID, s.Index}
				es := sp.ExportSwipe{
					Index: s.Index, Active: s.Index == m.ActiveSwipeIndex, Text: s.Text,
					GuideDirection: s.GuideDirection, ImpersonateDirection: s.ImpersonateDirection,
					SwipeState:    exportState(s.State),
					MemoryEntries: append([]sp.ExportMemoryEntry{}, memBy[k]...),
					CardChanges:   append([]sp.ExportCardChange{}, cardBy[k]...),
				}
				if s.EventRecord != nil {
					es.EventRecord = &sp.ExportEventRecord{TriggerKey: s.EventRecord.TriggerKey, Name: s.EventRecord.Name, Direction: s.EventRecord.Direction}
				}
				em.Swipes = append(em.Swipes, es)
			}
			ex.Story = append(ex.Story, em)
		}
		for _, c := range activeCards {
			ex.CardChanges = append(ex.CardChanges, exportCard(c))
		}
		for _, c := range calls {
			ex.LLMMessages = append(ex.LLMMessages, exportCall(c))
		}
		return ex, nil
	})
}

func exportGame(g sp.Game) sp.ExportGameInfo {
	info := sp.ExportGameInfo{
		ID: g.ID, WorldKey: g.WorldKey, PersonaKey: g.PersonaKey, Name: g.Name, DisplayName: g.DisplayName,
		CreatedAt: ts(g.CreatedAt), UpdatedAt: ts(g.UpdatedAt),
		Settings: sp.ExportGameSettings{
			NarratorMode: g.Settings.NarratorMode, Perspective: g.Settings.Perspective, Tense: g.Settings.Tense,
			Presets: sp.ExportPresetBundle{System: g.Settings.Presets.System, Quantifier: g.Settings.Presets.Quantifier,
				Impersonate: g.Settings.Presets.Impersonate, Options: g.Settings.Presets.Options},
			OptionsAlwaysOn: g.Settings.OptionsAlwaysOn, AuthorsNote: g.Settings.AuthorsNote,
		},
	}
	if g.Failure != nil {
		info.Failure = &sp.ExportFailureLine{Line: g.Failure.Line, Raw: g.Failure.Raw}
	}
	return info
}

func exportRels(in []sp.Relationship) []sp.ExportRelationship {
	if len(in) == 0 {
		return nil
	}
	out := make([]sp.ExportRelationship, 0, len(in))
	for _, r := range in {
		out = append(out, sp.ExportRelationship{With: r.With, Static: r.Static})
	}
	return out
}

func exportWorld(w sp.World, per sp.Persona, chars []sp.Character) sp.ExportWorldSnapshot {
	out := sp.ExportWorldSnapshot{
		WorldKey: w.Key, Name: w.Name, OptionsAlwaysOn: w.OptionsAlwaysOn,
		Scenarios:  make([]sp.ExportScenario, 0, len(w.Scenarios)),
		Objectives: make([]sp.ExportObjective, 0, len(w.Objectives)),
		Persona: sp.ExportPersona{
			Key: per.Key, WorldKey: per.WorldKey, Name: per.Name, Description: per.Description, Personality: per.Personality,
			Scenario: per.Scenario, Secrets: per.Secrets, ExampleDialogue: per.ExampleDialogue, Inventory: copyOf(per.Inventory),
			Relationships: exportRels(per.Relationships), ProfileImage: per.ProfileImage, HeadshotImage: per.HeadshotImage,
		},
		Characters: make([]sp.ExportCharacter, 0, len(chars)),
	}
	for _, s := range w.Scenarios {
		out.Scenarios = append(out.Scenarios, sp.ExportScenario{
			ID: s.ID, Name: s.Name, Description: s.Description, StartingRoomID: s.StartingRoomID, Text: s.Text,
			Characters: copyOf(s.Characters), FiredTriggers: s.FiredTriggers, Objective: s.Objective,
		})
	}
	for _, o := range w.Objectives {
		out.Objectives = append(out.Objectives, sp.ExportObjective{Key: o.Key, Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: o.DoneBy})
	}
	for _, c := range chars {
		out.Characters = append(out.Characters, sp.ExportCharacter{
			ID: c.ID, Name: c.Name, Description: c.Description, Personality: c.Personality, Scenario: c.Scenario,
			Secrets: c.Secrets, ExampleDialogue: c.ExampleDialogue, Inventory: copyOf(c.Inventory),
			Relationships: exportRels(c.Relationships), ProfileImage: c.ProfileImage, HeadshotImage: c.HeadshotImage,
		})
	}
	return out
}

func exportState(s sp.SwipeState) sp.ExportSwipeState {
	out := sp.ExportSwipeState{
		CurrentRoomID: s.CurrentRoomID, PlayerChosenRoom: s.PlayerChosenRoom,
		AddedRooms:        map[sp.RoomID]sp.ExportAddedRoom{},
		CharactersPresent: copyOf(s.CharactersPresent),
		Encounters:        map[sp.CharacterID]sp.ExportEncounter{},
		FiredTriggers:     copyOf(s.FiredTriggers),
		LoadedEntries: sp.ExportLoadedEntries{
			Characters: map[sp.CharacterID]sp.MessageID{},
			Lore:       map[sp.LoreKey]sp.MessageID{},
		},
		ObjectiveProgress: sp.ExportObjectiveProgress{Done: s.ObjectiveProgress.Done, CurrentKey: s.ObjectiveProgress.CurrentKey,
			NarrationCount: s.ObjectiveProgress.NarrationCount},
	}
	for k, r := range s.AddedRooms {
		out.AddedRooms[k] = sp.ExportAddedRoom{ID: r.ID, Name: r.Name, Description: r.Description, RegionID: r.RegionID}
	}
	for k, e := range s.Encounters {
		out.Encounters[k] = sp.ExportEncounter{TimesMet: e.TimesMet, CurrentlyMeeting: e.CurrentlyMeeting}
	}
	for k, v := range s.LoadedEntries.Characters {
		out.LoadedEntries.Characters[k] = v
	}
	for k, v := range s.LoadedEntries.Lore {
		out.LoadedEntries.Lore[k] = v
	}
	return out
}

func exportCard(c sp.CardChange) sp.ExportCardChange {
	out := sp.ExportCardChange{
		ID: c.ID, GameID: c.GameID, Origin: c.Origin, SourceMessageID: c.SourceMessageID, TargetKind: c.TargetKind,
		TargetID: c.TargetID, TargetName: c.TargetName, Field: c.Field, PartnerKind: c.PartnerKind, PartnerID: c.PartnerID,
		PartnerName: c.PartnerName, ReplacedText: c.ReplacedText, NewText: c.NewText, CreatedAt: ts(c.CreatedAt),
	}
	if c.OwningMessageID != nil {
		m := *c.OwningMessageID
		out.OwningMessageID = &m
	}
	if c.OwningSwipeIndex != nil {
		i := *c.OwningSwipeIndex
		out.OwningSwipeIndex = &i
	}
	return out
}

func rawJSON(b []byte) json.RawMessage {
	if len(bytes.TrimSpace(b)) == 0 {
		return json.RawMessage("null")
	}
	if json.Valid(b) {
		return json.RawMessage(append([]byte{}, b...))
	}
	s, err := json.Marshal(string(b))
	if err != nil {
		return json.RawMessage("null")
	}
	return s
}

func exportCall(m sp.LLMMessage) sp.ExportLLMMessage {
	out := sp.ExportLLMMessage{
		ID: m.ID, Role: m.Role, Kind: m.Kind, ConnectionName: m.ConnectionName, Provider: m.Provider, Model: m.Model,
		At: ts(m.At), RawRequest: rawJSON(m.RawRequest), RawResponse: rawJSON(m.RawResponse), ParsedText: m.ParsedText,
		Error: m.Error, UnpromptedEntries: m.UnpromptedEntries,
	}
	if m.GameID != nil {
		g := *m.GameID
		out.GameID = &g
	}
	return out
}

func exportPreset(p sp.Preset) *sp.ExportPreset {
	var oc *int
	if p.OptionCount != nil {
		v := *p.OptionCount
		oc = &v
	}
	return &sp.ExportPreset{
		ID: p.ID, Name: p.Name, Kind: p.Kind, Role: p.Role, Instructions: p.Instructions, WritingStyle: p.WritingStyle,
		OutputFormat: p.OutputFormat, AllowedModes: copyOf(p.AllowedModes), IsDefault: p.IsDefault, OptionCount: oc,
		ResponseLength: p.ResponseLength,
	}
}

// exportSettings never reads Connection.APIKey: ExportConnection has no such field.
func exportSettings(s sp.Settings, chosen sp.ExportChosenPresets) sp.ExportSettingsSnapshot {
	out := sp.ExportSettingsSnapshot{
		Connections: make([]sp.ExportConnection, 0, len(s.Connections)),
		Slots: sp.ExportConnectionSlots{Narration: s.Slots.Narration, Quantifier: s.Slots.Quantifier,
			Impersonate: s.Slots.Impersonate, Options: s.Slots.Options},
		Agents:  make([]sp.ExportAgent, 0, len(s.Agents)),
		Presets: chosen,
	}
	for _, c := range s.Connections {
		out.Connections = append(out.Connections, sp.ExportConnection{
			ID: c.ID, Name: c.Name, Provider: c.Provider, Model: c.Model, BaseURL: c.BaseURL,
			SingleUserMessage: c.SingleUserMessage, MaxContextTokens: c.MaxContextTokens, MaxHistoryTokens: c.MaxHistoryTokens,
			MaxOutputTokens: c.MaxOutputTokens, CallTimeoutSecs: c.CallTimeoutSecs, ReasoningEffort: c.ReasoningEffort,
			ProviderOrder: copyOf(c.ProviderOrder), PinProviderOrder: c.PinProviderOrder,
		})
	}
	for _, a := range s.Agents {
		out.Agents = append(out.Agents, sp.ExportAgent{Name: a.Name, AgentType: a.AgentType, Enabled: a.Enabled})
	}
	return out
}
```

---

## 7. Requirement trace

| Req | Design section and function | Kind |
|---|---|---|
| S1 | §2: `Design`, `schema.Migrations`, `assemble` (default clock), `dbx.FormatTime` (UTC, nanosecond) | forced |
| S2 | §2.3: `peekUserVersion`, `OpenSQLite`, `schema.Apply` | free (header peek) |
| S3 | §2.3, §4: `fileDSN`, writer and reader pools, `dbx.DB.Write` | free (pool sizes) |
| S4 | §2.3: `acquireLock`, `store.Close` | forced |
| S5 | §4: `dbx.DB.Write`/`WriteSilent`, `changed` flags in each method | forced |
| S6 | §4: `Play.Update`, `dbx.DB.run` | forced |
| S7 | §1 and A1: `OpenMemory` runs the same engine on an in-process SQLite | free |
| S8 | §2: private `worldRow`, `cardRow` and column scans; no tags on `storespec` | free (JSON documents, A4) |
| S9 | §3: `WorldQ`, `CharactersQ`, `PersonaQ`, `PresetQ`, list methods | forced |
| S10 | §3: `tombstones`, `addTomb`, `notTombed`, `requireWorld` | forced |
| S11 | §3: `SaveWorld`, `editable`, `SaveTriggers`/`SaveLorebook`/`SaveObjectives` | forced |
| S12 | §3: `DeleteWorld` | forced |
| S13 | `SaveCharacter`, `DeleteCharacter`, `gcImages` | forced |
| S14 | `SavePersona`, `DeletePersona` | forced |
| S15 | `SavePreset`, `DeletePreset` | forced |
| S16 | §2.3 and §3: `checkBoot`, `Seed`, `LoadSettings` | free (validate even when not fresh, A5) |
| S17 | `ValidateSettings`, `SaveSettings`, `putSettings` | forced |
| S18 | `DeleteConnection` | forced |
| S19 | `SetModeDefault` | forced |
| S20 | `games` table, `scanGame`, `LoadGame`, `Play.start` | forced |
| S21 | `activeID`, `ActiveGame`, `SetActiveGame` | forced |
| S22 | `ListSavedGames` | forced |
| S23 | `CreateGame`, `start`, `openingSwipes` | forced |
| S24 | `ResetGame` | forced |
| S25 | `DeleteGame` | forced |
| S26 | §5: schema (trigger, deferred FK), `LoadStory`, `affected` | forced |
| S27 | `gtx` methods in `gametx.go` | forced |
| S28 | `rewrite.go`: `AddChatRequest`, `StoreDraft`, `ShowDraft`, `UseDraft` | forced |
| S29 | `SaveMemoryEntries`, `SaveCardChanges`, `SaveManualCardChange`, `LoadMemory`, `LoadCards` | forced |
| S30 | `Ledger.RecordCall`, `ListLLMMessages`, `ListAllLLMMessages`, `NewestPerRole` | forced |
| S31 | `PruneLLMMessages` | free (SQL window function) |
| S32 | `PutImage`, `Image`, `checkImages`, `gcImages` | forced |
| S33 | §5: `ExportGame`, `export*` helpers | forced |
| S34 | `Play.ListAllGameIDs`, `ListAllLLMMessages`, `ExportGame` | forced |

## 8. Assumptions

- **A1: memory store is SQLite `:memory:`.** The spec asks for identical behaviour, so I reuse the SQLite engine. A private `:memory:` database, held by one pooled connection, involves no disk I/O and no lock file. The cost is that it is not a pure-Go map implementation.
- **A2: foreign keys reference only existing owner rows.** I add no FK from `games` to Worlds, Personas or presets. Shipped data has no rows, and `ResetGame` must work after a preset is deleted.
- **A3: timestamps are stored as fixed-width text**, `2006-01-02T15:04:05.000000000Z`. This is nanosecond-exact, sorts correctly, and works for all years.
- **A4: document columns are `encoding/json` of `storespec` value types.** The row structs are private, and the stored shape is versioned by migrations. Nil and empty slices or maps round-trip faithfully. Export converts to non-nil.
- **A5: `DefaultSettings` validation runs on every open** when `Connections` is non-empty, not only on fresh databases. Seeding itself happens only on fresh databases.
- **A6: `AUTOINCREMENT`** is used for Game, Message, Rewrite and LLM IDs, so IDs are never reused.
- **A7: errors for missing records in write paths** (`SaveCharacter` for a missing World, `DeleteConnection`, `SetActiveGame`, `RecordCall` for a missing Game) are wrapped plain sentinels (`fmt.Errorf("%w …")`), not `*ReadError`, where the spec names only the sentinel. `errors.Is` works in both cases.
- **A8: clock calls.** The clock is called once per mutating `GameTx` method and once in `start`. A caller-supplied timestamp is used as given (`.UTC()`), but the clock is still called for the `UpdatedAt` bump.
- **A9: partial writes after a swallowed error.** `GameTx` methods validate before writing. If a callback swallows a database error from a method, the later writes still commit. I add no savepoints.
- **A10: `Ledger.RecordCall` ignores `msg.ID`**, and `Settings.ModeDefaults` keys are not validated on save.
- **A11: no tests are included.** I could not run them, so I left them out rather than ship unverified ones.
- **A12: the `PutImage` mime check precedes the hash format check.** Both give `ErrInvalidInput`.
- **A13: reader transactions use a deferred `BEGIN`** (no read-only option). `query_only` stops writes on reader connections.

## 9. Questions for the owner

1. **Is a SQLite-backed `:memory:` acceptable for `OpenMemory` (S7)?** It matters because one engine means one set of behaviours. If a pure map-based store is required, the `catalog`, `play` and `ledger` packages would need a second backend. *Default if unanswered:* keep SQLite `:memory:`.
2. **Should nil collections be normalized on read** (for example `Triggers`, `Dock.Offered`, Swipe state maps) instead of round-tripped as saved? *Default:* round-trip faithfully, and normalize only in export.
3. **May `DefaultSettings` validation skip non-fresh databases (S16)?** *Default:* validate always when `Connections` is non-empty.
4. **Should `Update` wrap each mutating method in a savepoint** so that a swallowed error cannot leave partial writes? *Default:* no.
5. **Do you want `ErrNotFound` from write-path validation returned as `*ReadError`** (for example `SaveCharacter` for a missing World)? The spec lists the plain sentinel. *Default:* plain sentinel wrapped with context.
6. **Should `PruneLLMMessages` also preserve the newest row per Role per Game?** S31 says across the whole database only. *Default:* whole-database newest per Role only.
7. **The first `ListLLMMessages` in `ledger.go` is an unfixed draft that I left in the output** and replaced immediately after with the corrected version. Please delete the first one when assembling the file.
