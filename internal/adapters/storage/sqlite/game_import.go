package sqlite

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func (p *playStore) ImportGame(ctx context.Context, imp ports.GameImport) (ident.GameID, error) {
	if err := imp.Validate(); err != nil {
		return 0, err
	}
	var gid ident.GameID
	err := p.db.write(ctx, func(q queryer) (bool, error) {
		now := p.db.now()
		if dup, err := exists(ctx, q, "SELECT 1 FROM games WHERE name=?", imp.Game.Name); err != nil {
			return false, err
		} else if dup {
			return false, &ports.ImportCollisionError{Record: failure.RecordGame, Key: imp.Game.Name, Err: errtext.ErrDuplicateName}
		}

		if !imp.ReuseWorld {
			if err := p.cat.insertWorldImport(ctx, q, imp.World); err != nil {
				return false, err
			}
		} else {
			vis, err := p.cat.worldVisible(ctx, q, imp.Game.WorldKey)
			if err != nil {
				return false, err
			}
			if !vis {
				return false, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
			}
			if err := insertImportedImages(ctx, q, imp.World.Images); err != nil {
				return false, err
			}
		}

		if imp.FreePersona != nil {
			fp := *imp.FreePersona
			if err := p.cat.checkImportedPersonaFree(ctx, q, fp.Key); err != nil {
				return false, err
			}
			if err := checkImages(ctx, q, fp.CardSheet); err != nil {
				return false, err
			}
			row, err := newCardRow("", string(fp.Key), fp.CardSheet)
			if err != nil {
				return false, err
			}
			if _, err := q.ExecContext(ctx, "INSERT INTO personas(world_key,persona_key,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", row.args()...); err != nil {
				return false, err
			}
		}

		per, err := p.cat.personaQ(ctx, q, imp.Game.PersonaKey)
		if err != nil {
			return false, err
		}
		if !per.FitsWorld(imp.Game.WorldKey) {
			return false, fmt.Errorf("%w: persona %q, world %q", ports.ErrPersonaMismatch, imp.Game.PersonaKey, imp.Game.WorldKey)
		}

		for _, pr := range imp.Presets {
			if err := p.cat.insertImportedPreset(ctx, q, pr); err != nil {
				return false, err
			}
		}
		if err := p.cat.checkBundle(ctx, q, imp.Game.Settings.Presets, imp.Game.Settings.NarratorMode); err != nil {
			return false, err
		}

		createdAt := imp.Game.CreatedAt
		if createdAt.IsZero() {
			createdAt = now
		} else {
			createdAt = createdAt.UTC()
		}
		updatedAt := imp.Game.UpdatedAt
		if updatedAt.IsZero() {
			updatedAt = createdAt
		} else {
			updatedAt = updatedAt.UTC()
		}
		var fl, fr any
		if imp.Game.Failure != nil {
			fl, fr = imp.Game.Failure.Line, imp.Game.Failure.Raw
		}
		res, err := q.ExecContext(ctx, `INSERT INTO games(world_key,persona_key,name,display_name,created_at,updated_at,narrator_mode,perspective,tense,
preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,authors_note,failure_line,failure_raw)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			imp.Game.WorldKey, imp.Game.PersonaKey, imp.Game.Name, strings.TrimSpace(imp.Game.DisplayName),
			formatTime(createdAt), formatTime(updatedAt),
			imp.Game.Settings.NarratorMode, imp.Game.Settings.Perspective, imp.Game.Settings.Tense,
			imp.Game.Settings.Presets.System, imp.Game.Settings.Presets.Quantifier, imp.Game.Settings.Presets.ObjectiveCheck,
			imp.Game.Settings.Presets.Impersonate, imp.Game.Settings.Presets.Options,
			boolInt(imp.Game.Settings.OptionsAlwaysOn), boolInt(imp.Game.Settings.AllowRoomChange), imp.Game.Settings.AuthorsNote, fl, fr)
		if err != nil {
			if isUnique(err, "games.name") {
				return false, &ports.ImportCollisionError{Record: failure.RecordGame, Key: imp.Game.Name, Err: errtext.ErrDuplicateName}
			}
			return false, err
		}
		n, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		gid = ident.GameID(n)

		if err := setDock(ctx, q, gid, imp.Dock); err != nil {
			return false, err
		}

		msgIDMap := make(map[ident.MessageID]ident.MessageID, len(imp.Messages))
		newMsgIDs := make([]ident.MessageID, len(imp.Messages))
		for i, m := range imp.Messages {
			ts := m.Timestamp
			if ts.IsZero() {
				ts = now
			} else {
				ts = ts.UTC()
			}
			mRes, err := q.ExecContext(ctx, "INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?,?,?,?)",
				gid, m.Kind, formatTime(ts), m.ActiveSwipeIndex)
			if err != nil {
				return false, err
			}
			mid, err := mRes.LastInsertId()
			if err != nil {
				return false, err
			}
			newID := ident.MessageID(mid)
			newMsgIDs[i] = newID
			msgIDMap[m.SourceID] = newID
		}

		for i, m := range imp.Messages {
			newMsgID := newMsgIDs[i]
			for swIdx, sw := range m.Swipes {
				newSwipe := sw.Swipe
				newSwipe.State = ports.RemapSwipeState(sw.Swipe.State, msgIDMap)
				if err := insertSwipe(ctx, q, newMsgID, swIdx, newSwipe); err != nil {
					return false, err
				}
				if err := insertImportedRewriteChat(ctx, q, newMsgID, swIdx, sw.RewriteChat, now); err != nil {
					return false, err
				}
				if err := insertImportedMemories(ctx, q, gid, newMsgID, swIdx, sw.MemoryEntries, msgIDMap); err != nil {
					return false, err
				}
				for _, cc := range sw.CardChanges {
					if err := insertImportedCard(ctx, q, gid, &newMsgID, swIdx, cc, msgIDMap, now); err != nil {
						return false, err
					}
				}
			}
		}
		for _, cc := range imp.ManualChanges {
			if err := insertImportedCard(ctx, q, gid, nil, 0, cc, msgIDMap, now); err != nil {
				return false, err
			}
		}
		if err := setActive(ctx, q, gid); err != nil {
			return false, err
		}
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return gid, nil
}

func insertImportedRewriteChat(ctx context.Context, q queryer, msgID ident.MessageID, swipeIdx int, reqs []story.RewriteRequest, fallbackNow time.Time) error {
	for rSeq, req := range reqs {
		res, err := q.ExecContext(ctx, `INSERT INTO rewrite_requests(message_id,swipe_idx,seq,text,shown_draft) VALUES(?,?,?,?,?)`,
			msgID, swipeIdx, rSeq, req.Text, req.ShownDraft)
		if err != nil {
			return err
		}
		reqID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for dSeq, d := range req.Drafts {
			dt := d.CreatedAt
			if dt.IsZero() {
				dt = fallbackNow
			} else {
				dt = dt.UTC()
			}
			if _, err := q.ExecContext(ctx, `INSERT INTO rewrite_drafts(request_id,seq,text,used,created_at) VALUES(?,?,?,?,?)`,
				reqID, dSeq, d.Text, boolInt(d.Used), formatTime(dt)); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertImportedMemories(ctx context.Context, q queryer, gid ident.GameID, msgID ident.MessageID, swipeIdx int, entries []story.NewMemoryEntry, msgIDMap map[ident.MessageID]ident.MessageID) error {
	for _, rawEntry := range entries {
		e := ports.RemapMemoryEntry(rawEntry, msgIDMap)
		took, err := encodeJSON(nonNilStrings(e.TookPart))
		if err != nil {
			return err
		}
		others, err := encodeJSON(nonNilStrings(e.Others))
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO memory_entries(game_id,owning_message_id,owning_swipe_index,first_message_id,last_message_id,story_time,place,took_part,others,what_happened,position)
VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			gid, msgID, swipeIdx, e.FirstMessageID, e.LastMessageID, e.StoryTime, e.Place,
			took, others, e.WhatHappened, e.Position); err != nil {
			return err
		}
	}
	return nil
}

func insertImportedCard(ctx context.Context, q queryer, gid ident.GameID, owner *ident.MessageID, swipe int, cc ports.ImportedCardChange, msgIDMap map[ident.MessageID]ident.MessageID, fallbackNow time.Time) error {
	fallbackOrigin := story.OriginPlayer
	if owner != nil {
		fallbackOrigin = story.OriginMemoryWriter
	}
	checked, err := ports.RemapCardChange(cc.Change, msgIDMap).Checked(fallbackOrigin)
	if err != nil {
		return bad("%v", err)
	}
	ts := cc.CreatedAt
	if ts.IsZero() {
		ts = fallbackNow
	} else {
		ts = ts.UTC()
	}
	var om, oi any
	if owner != nil {
		om, oi = int64(*owner), swipe
	}
	_, err = q.ExecContext(ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		gid, om, oi, checked.Origin, checked.SourceMessageID, checked.TargetKind, checked.TargetID, checked.TargetName, checked.Field,
		checked.PartnerKind, checked.PartnerID, checked.PartnerName, checked.ReplacedText, checked.NewText, formatTime(ts))
	return err
}
