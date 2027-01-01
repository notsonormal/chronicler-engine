package sqlite

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/application/importcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func (p *playStore) ImportGame(ctx context.Context, imp ports.GameImport) (ident.GameID, error) {
	if err := importcheck.ValidateGameImport(imp); err != nil {
		return 0, err
	}
	var gid ident.GameID
	err := p.db.write(ctx, func(q queryer) error {
		now := p.db.now()
		if dup, err := exists(ctx, q, "SELECT 1 FROM games WHERE name=?", imp.Game.Name); err != nil {
			return err
		} else if dup {
			return &ports.ImportCollisionError{Record: failure.RecordGame, Key: imp.Game.Name, Err: errtext.ErrDuplicateName}
		}

		if !imp.ReuseWorld {
			if err := p.cat.insertWorldImport(ctx, q, imp.World); err != nil {
				return err
			}
		} else {
			vis, err := p.cat.worldVisible(ctx, q, imp.Game.WorldKey)
			if err != nil {
				return err
			}
			if !vis {
				return &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
			}
			if err := insertImages(ctx, q, imp.World.Images); err != nil {
				return err
			}
		}

		if imp.FreePersona != nil {
			fp := *imp.FreePersona
			if err := p.cat.checkImportedPersonaFree(ctx, q, fp.Key); err != nil {
				return err
			}
			if err := checkImageRefs(ctx, q, fp.CardSheet.UploadedImageRefs(), nil); err != nil {
				return err
			}
			row, err := newCardRow("", string(fp.Key), fp.CardSheet)
			if err != nil {
				return err
			}
			if _, err := q.ExecContext(ctx, "INSERT INTO personas(world_key,persona_key,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", row.args()...); err != nil {
				return err
			}
		}

		per, err := p.cat.personaQ(ctx, q, imp.Game.PersonaKey)
		if err != nil {
			return err
		}
		if err := importcheck.CheckPersonaWorld(per, imp.Game.WorldKey); err != nil {
			return err
		}

		for _, pr := range imp.Presets {
			if err := p.cat.insertImportedPreset(ctx, q, pr); err != nil {
				return err
			}
		}
		if err := p.cat.checkBundle(ctx, q, imp.Game.Settings.Presets, imp.Game.Settings.NarratorMode); err != nil {
			return err
		}

		normGame := importcheck.NormalizeImportedGame(imp.Game, now)
		var fl, fr any
		if normGame.Failure != nil {
			fl, fr = normGame.Failure.Line, normGame.Failure.Raw
		}
		res, err := q.ExecContext(ctx, `INSERT INTO games(world_key,persona_key,name,display_name,created_at,updated_at,narrator_mode,perspective,tense,
preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,nudges,events,authors_note,failure_line,failure_raw)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			normGame.WorldKey, normGame.PersonaKey, normGame.Name, normGame.DisplayName,
			formatTime(normGame.CreatedAt), formatTime(normGame.UpdatedAt),
			normGame.Settings.NarratorMode, normGame.Settings.Perspective, normGame.Settings.Tense,
			normGame.Settings.Presets.System, normGame.Settings.Presets.Quantifier, normGame.Settings.Presets.ObjectiveCheck,
			normGame.Settings.Presets.Impersonate, normGame.Settings.Presets.Options,
			boolInt(normGame.Settings.OptionsAlwaysOn), boolInt(normGame.Settings.AllowRoomChange),
			normGame.Settings.Nudges, normGame.Settings.Events, normGame.Settings.AuthorsNote, fl, fr)
		if err != nil {
			if isUnique(err, "games.name") {
				return &ports.ImportCollisionError{Record: failure.RecordGame, Key: imp.Game.Name, Err: errtext.ErrDuplicateName}
			}
			return err
		}
		n, err := res.LastInsertId()
		if err != nil {
			return err
		}
		gid = ident.GameID(n)

		if err := setDock(ctx, q, gid, imp.Dock); err != nil {
			return err
		}

		newMsgIDs := make([]ident.MessageID, len(imp.Messages))
		for i, m := range imp.Messages {
			mRes, err := q.ExecContext(ctx, "INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?,?,?,?)",
				gid, m.Kind, formatTime(importcheck.ImportTime(m.Timestamp, now)), m.ActiveSwipeIndex)
			if err != nil {
				return err
			}
			mid, err := mRes.LastInsertId()
			if err != nil {
				return err
			}
			newMsgIDs[i] = ident.MessageID(mid)
		}

		prep, err := importcheck.PrepareGameRecords(imp, newMsgIDs, now)
		if err != nil {
			return err
		}
		for i, m := range prep.Messages {
			newMsgID := newMsgIDs[i]
			for swIdx, sw := range m.Swipes {
				if err := insertSwipeRow(ctx, q, newMsgID, swIdx, sw.Swipe, sw.Edited); err != nil {
					return err
				}
				if err := insertImportedRewriteChat(ctx, q, newMsgID, swIdx, sw.RewriteChat); err != nil {
					return err
				}
				if err := insertImportedMemories(ctx, q, gid, newMsgID, swIdx, sw.MemoryEntries); err != nil {
					return err
				}
				for _, cc := range sw.CardChanges {
					if err := insertImportedCard(ctx, q, gid, newMsgID, swIdx, cc); err != nil {
						return err
					}
				}
				if err := insertImportedHistoryCuts(ctx, q, gid, newMsgID, swIdx, sw.HistoryCuts); err != nil {
					return err
				}
			}
		}
		if err := insertImportedPlayerChanges(ctx, q, gid, prep.PlayerChanges); err != nil {
			return err
		}
		return setActive(ctx, q, gid)
	})
	if err != nil {
		return 0, err
	}
	return gid, nil
}

func insertImportedRewriteChat(ctx context.Context, q queryer, msgID ident.MessageID, swipeIdx int, reqs []story.RewriteRequest) error {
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
			if _, err := q.ExecContext(ctx, `INSERT INTO rewrite_drafts(request_id,seq,text,used,created_at) VALUES(?,?,?,?,?)`,
				reqID, dSeq, d.Text, boolInt(d.Used), formatTime(d.CreatedAt)); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertImportedMemories(ctx context.Context, q queryer, gid ident.GameID, msgID ident.MessageID, swipeIdx int, entries []story.NewMemoryEntry) error {
	for _, e := range entries {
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

func insertImportedCard(ctx context.Context, q queryer, gid ident.GameID, owner ident.MessageID, swipe int, cc ports.ImportedCardChange) error {
	c := cc.Change
	_, err := q.ExecContext(ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		gid, int64(owner), swipe, c.Origin, c.SourceMessageID, c.TargetKind, c.TargetID, c.TargetName, c.Field,
		c.PartnerKind, c.PartnerID, c.PartnerName, c.ReplacedText, c.NewText, boolInt(cc.Undone), formatTime(cc.CreatedAt))
	return err
}

func insertImportedHistoryCuts(ctx context.Context, q queryer, gid ident.GameID, msgID ident.MessageID, swipeIdx int, cuts []ports.ImportedHistoryCut) error {
	for _, hc := range cuts {
		c := hc.Cut
		lore, err := encodeJSON(toStrings(c.DroppedLoreIDs))
		if err != nil {
			return err
		}
		chars, err := encodeJSON(toStrings(c.DroppedCharacterIDs))
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO history_cuts(game_id,owning_message_id,owning_swipe_index,first_left_message_id,last_left_message_id,dropped_lore_ids,dropped_character_ids,created_at)
VALUES(?,?,?,?,?,?,?,?)`,
			gid, msgID, swipeIdx, c.FirstLeftMessageID, c.LastLeftMessageID, lore, chars, formatTime(hc.CreatedAt)); err != nil {
			return err
		}
	}
	return nil
}

func insertImportedPlayerChanges(ctx context.Context, q queryer, gid ident.GameID, changes []story.PlayerChange) error {
	for _, pc := range changes {
		if _, err := q.ExecContext(ctx, `INSERT INTO player_changes(game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?)`,
			gid, pc.TargetKind, pc.TargetID, pc.Field, pc.PartnerKind, pc.PartnerID,
			boolInt(pc.UseWorld), pc.NewText, pc.WorldText, formatTime(pc.CreatedAt)); err != nil {
			return err
		}
	}
	return nil
}
