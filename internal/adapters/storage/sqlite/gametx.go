package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type gtx struct {
	ctx          context.Context
	q            queryer
	db           *database
	cat          *catalogStore
	id           ident.GameID
	storyMutated bool
}

var _ ports.GameTx = (*gtx)(nil)

func (t *gtx) markStory() { t.storyMutated = true }

func (t *gtx) Game() (story.Game, error) { return loadGame(t.ctx, t.q, t.id) }
func (t *gtx) Cards() ([]world.Character, world.Persona, error) {
	g, err := loadGame(t.ctx, t.q, t.id)
	if err != nil {
		return nil, world.Persona{}, err
	}
	vis, err := t.cat.worldVisible(t.ctx, t.q, g.WorldKey)
	if err != nil {
		return nil, world.Persona{}, wrapRead(failure.RecordWorld, err)
	}
	if !vis {
		return nil, world.Persona{}, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
	}
	chars, err := t.cat.charactersQ(t.ctx, t.q, g.WorldKey)
	if err != nil {
		return nil, world.Persona{}, wrapRead(failure.RecordCharacter, err)
	}
	persona, err := t.cat.personaQ(t.ctx, t.q, g.PersonaKey)
	if err != nil {
		return nil, world.Persona{}, err
	}
	return chars, persona, nil
}
func (t *gtx) Story() ([]story.Message, error) { return loadStory(t.ctx, t.q, t.id) }
func (t *gtx) Dock() (story.Dock, error)       { return loadDock(t.ctx, t.q, t.id) }
func (t *gtx) RewriteChats() (map[ident.MessageID]story.RewriteChat, error) {
	return loadChats(t.ctx, t.q, t.id)
}
func (t *gtx) MemoryEntries() ([]story.MemoryEntry, error) { return loadMemory(t.ctx, t.q, t.id, true) }
func (t *gtx) CardChanges() ([]story.CardChange, error)    { return loadCards(t.ctx, t.q, t.id, true) }
func (t *gtx) HistoryCuts() ([]story.HistoryCutRecord, error) {
	return loadHistoryCuts(t.ctx, t.q, t.id, true)
}
func (t *gtx) PlayerChanges() ([]story.PlayerChange, error) {
	return loadPlayerChanges(t.ctx, t.q, t.id)
}

func (t *gtx) msg(id ident.MessageID) (story.MessageKind, int, error) {
	var kind story.MessageKind
	var active int
	err := t.q.QueryRowContext(t.ctx, "SELECT kind,active_swipe_index FROM messages WHERE id=? AND game_id=?", id, t.id).Scan(&kind, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, fmt.Errorf("%w: message %d", errtext.ErrNotFound, id)
	}
	if err != nil {
		return "", 0, err
	}
	if !story.ValidMessageKind(kind) {
		return "", 0, &ports.ReadError{Record: failure.RecordStory, Err: fmt.Errorf("message %d: invalid kind %q", id, kind)}
	}
	return kind, active, nil
}

func (t *gtx) requireLast(id ident.MessageID) (story.MessageKind, int, error) {
	kind, active, err := t.msg(id)
	if err != nil {
		return "", 0, err
	}
	var last ident.MessageID
	if err := t.q.QueryRowContext(t.ctx, "SELECT COALESCE(MAX(id),0) FROM messages WHERE game_id=?", t.id).Scan(&last); err != nil {
		return "", 0, err
	}
	if last != id {
		return "", 0, fmt.Errorf("%w: message %d", ports.ErrNotLastMessage, id)
	}
	return kind, active, nil
}

func (t *gtx) bump(now time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET updated_at=? WHERE id=?", formatTime(now), t.id)
	return err
}

func (t *gtx) emptyDock() error { return setDock(t.ctx, t.q, t.id, story.Dock{}) }

func (t *gtx) clearFailureAndBump(now time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET failure_line=NULL, failure_raw=NULL, updated_at=? WHERE id=?", formatTime(now), t.id)
	return err
}

func (t *gtx) swipeCount(msgID ident.MessageID) (int, error) {
	var n int
	err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM swipes WHERE message_id=?", msgID).Scan(&n)
	return n, err
}

func insertMessage(ctx context.Context, q queryer, gid ident.GameID, kind story.MessageKind, ts time.Time, sw story.NewSwipe) (ident.MessageID, error) {
	res, err := q.ExecContext(ctx, "INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?,?,?,0)", gid, kind, formatTime(ts))
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := insertSwipe(ctx, q, ident.MessageID(n), 0, sw); err != nil {
		return 0, err
	}
	return ident.MessageID(n), nil
}

func (t *gtx) SaveText(entries ...story.NewMessage) ([]ident.MessageID, error) {
	if len(entries) == 0 {
		return nil, bad("no messages to save")
	}
	for _, e := range entries {
		if !story.ValidMessageKind(e.Kind) {
			return nil, bad("invalid message kind %q", e.Kind)
		}
	}
	now := t.db.now()
	ids := make([]ident.MessageID, 0, len(entries))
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
		if story.IsNarrationKind(e.Kind) {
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
	t.markStory()
	return ids, nil
}

func (t *gtx) AddSwipe(msgID ident.MessageID, swipe story.NewSwipe) (int, error) {
	kind, _, err := t.requireLast(msgID)
	if err != nil {
		return 0, err
	}
	n, err := t.swipeCount(msgID)
	if err != nil {
		return 0, err
	}
	if err := insertSwipe(t.ctx, t.q, msgID, n, swipe); err != nil {
		return 0, err
	}
	res, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=? AND game_id=?", n, msgID, t.id)
	if err := affected(res, err, errtext.ErrNotFound); err != nil {
		return 0, err
	}
	if story.IsNarrationKind(kind) {
		if err := t.emptyDock(); err != nil {
			return 0, err
		}
	}
	if err := t.bump(t.db.now()); err != nil {
		return 0, err
	}
	t.markStory()
	return n, nil
}

func (t *gtx) AddEvent(msg story.NewMessage) (ident.MessageID, error) {
	if msg.Kind == "" {
		msg.Kind = story.MessageEventNarration
	}
	if msg.Kind != story.MessageEventNarration {
		return 0, bad("AddEvent needs an event narration, got %q", msg.Kind)
	}
	now := t.db.now()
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
	if err := t.bump(now); err != nil {
		return 0, err
	}
	t.markStory()
	return id, nil
}

func (t *gtx) SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	stateJSON, err := encodeSwipeState(state)
	if err != nil {
		return err
	}
	res, err := t.q.ExecContext(t.ctx, "UPDATE swipes SET state=? WHERE message_id=? AND idx=?", stateJSON, msgID, active)
	if err := affected(res, err, errtext.ErrNotFound); err != nil {
		return err
	}
	if err := t.bump(t.db.now()); err != nil {
		return err
	}
	t.markStory()
	return nil
}

func (t *gtx) EditMessage(msgID ident.MessageID, text string) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	res, err := t.q.ExecContext(t.ctx, "UPDATE swipes SET text=?, edited=1 WHERE message_id=? AND idx=?", text, msgID, active)
	if err := affected(res, err, errtext.ErrNotFound); err != nil {
		return err
	}
	if err := t.bump(t.db.now()); err != nil {
		return err
	}
	t.markStory()
	return nil
}

func (t *gtx) SwitchSwipe(msgID ident.MessageID, swipeIndex int) error {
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
	res, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=? AND game_id=?", swipeIndex, msgID, t.id)
	if err := affected(res, err, errtext.ErrNotFound); err != nil {
		return err
	}
	if err := t.emptyDock(); err != nil {
		return err
	}
	if err := t.clearFailureAndBump(t.db.now()); err != nil {
		return err
	}
	t.markStory()
	return nil
}

func (t *gtx) DeleteLast() error {
	var n int
	var last ident.MessageID
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*), COALESCE(MAX(id),0) FROM messages WHERE game_id=?", t.id).Scan(&n, &last); err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: game has no messages", errtext.ErrNotFound)
	}
	if n == 1 {
		return ports.ErrCannotDeleteOpening
	}
	if _, err := t.q.ExecContext(t.ctx, "DELETE FROM messages WHERE id=?", last); err != nil { // cascades swipes, chat, owned memory/cards
		return err
	}
	if err := t.emptyDock(); err != nil {
		return err
	}
	if err := t.clearFailureAndBump(t.db.now()); err != nil {
		return err
	}
	t.markStory()
	return nil
}

func (t *gtx) SetFailure(line *failure.Failure) error {
	var fl, fr any
	if line != nil {
		fl, fr = line.Line, line.Raw
	}
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET failure_line=?, failure_raw=? WHERE id=?", fl, fr, t.id)
	return err
}

func (t *gtx) SetDock(dock story.Dock) error {
	return setDock(t.ctx, t.q, t.id, dock)
}

func (t *gtx) UpdateGameSettings(displayName string, s story.GameSettings) error {
	name := strings.TrimSpace(displayName)
	if name == "" {
		return bad("display name must not be empty")
	}
	s, err := s.NormalizeAndCheck()
	if err != nil {
		return bad("%s", err)
	}
	cur, err := loadGame(t.ctx, t.q, t.id)
	if err != nil {
		return err
	}
	if err := settings.CheckBundleTransition(cur.Settings.Presets, s.Presets, cur.Settings.NarratorMode, s.NarratorMode, true, t.cat.presetLookup(t.ctx, t.q)); err != nil {
		return err
	}
	_, err = t.q.ExecContext(t.ctx, `UPDATE games SET display_name=?, narrator_mode=?, perspective=?, tense=?, preset_system=?, preset_quantifier=?,
preset_objective_check=?, preset_impersonate=?, preset_options=?, options_always_on=?, allow_room_change=?, nudges=?, events=?, authors_note=?, updated_at=? WHERE id=?`,
		name, s.NarratorMode, s.Perspective, s.Tense, s.Presets.System, s.Presets.Quantifier,
		s.Presets.ObjectiveCheck, s.Presets.Impersonate, s.Presets.Options,
		boolInt(s.OptionsAlwaysOn), boolInt(s.AllowRoomChange), s.Nudges, s.Events, s.AuthorsNote, formatTime(t.db.now()), t.id)
	if err != nil {
		return err
	}
	t.markStory()
	return nil
}

func (t *gtx) SetCardChangeUndone(id ident.CardChangeID, undone bool) error {
	res, err := t.q.ExecContext(t.ctx, `UPDATE card_changes SET undone=?
WHERE id=? AND game_id=? AND EXISTS (
    SELECT 1 FROM messages m WHERE m.id = card_changes.owning_message_id AND m.active_swipe_index = card_changes.owning_swipe_index
)`, boolInt(undone), id, t.id)
	return affected(res, err, fmt.Errorf("%w: card change %d", errtext.ErrNotFound, id))
}

func (t *gtx) SavePlayerChanges(changes ...story.NewPlayerChange) error {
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
	now := formatTime(t.db.now())
	for _, c := range checked {
		if _, err := t.q.ExecContext(t.ctx, `INSERT INTO player_changes(game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(game_id,target_kind,target_id,field,partner_kind,partner_id) DO UPDATE SET
    use_world=excluded.use_world,
    new_text=excluded.new_text,
    world_text=excluded.world_text,
    created_at=excluded.created_at`,
			t.id, c.TargetKind, c.TargetID, c.Field, c.PartnerKind, c.PartnerID, boolInt(c.UseWorld), c.NewText, c.WorldText, now); err != nil {
			return err
		}
	}
	return nil
}
