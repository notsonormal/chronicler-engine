package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type playStore struct {
	db  *database
	cat *catalogStore
}

func newPlayStore(db *database, cat *catalogStore) *playStore { return &playStore{db: db, cat: cat} }

func (p *playStore) Update(ctx context.Context, gameID ident.GameID, fn func(ports.GameTx) error) error {
	var storyMutated bool
	changed, err := p.db.run(ctx, func(q queryer) (bool, error) {
		if _, err := loadGame(ctx, q, gameID); err != nil {
			return false, err
		}
		t := &gtx{ctx: ctx, q: q, db: p.db, cat: p.cat, id: gameID}
		if err := fn(t); err != nil {
			return false, err
		}
		storyMutated = t.storyMutated
		return t.mutated, nil
	})
	if err != nil {
		return err
	}
	p.db.notify(changed, storyMutated)
	return nil
}

func activeID(ctx context.Context, q queryer) (ident.GameID, bool, error) {
	var id ident.GameID
	err := q.QueryRowContext(ctx, "SELECT game_id FROM active_game WHERE id=1").Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, &ports.ReadError{Record: failure.RecordGame, Err: err}
	}
	ok, err := exists(ctx, q, "SELECT 1 FROM games WHERE id=?", id)
	if err != nil {
		return 0, false, &ports.ReadError{Record: failure.RecordGame, Err: err}
	}
	if !ok {
		return 0, false, &ports.ReadError{Record: failure.RecordGame, Err: errtext.ErrNotFound} // dangling: never repaired
	}
	return id, true, nil
}

func setActive(ctx context.Context, q queryer, id ident.GameID) error {
	_, err := q.ExecContext(ctx, "INSERT INTO active_game(id,game_id) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET game_id=excluded.game_id", id)
	return err
}

func (p *playStore) ActiveGame(ctx context.Context) (ident.GameID, bool, error) {
	type res struct {
		id ident.GameID
		ok bool
	}
	r, err := view(ctx, p.db, func(q queryer) (res, error) {
		id, ok, err := activeID(ctx, q)
		return res{id, ok}, err
	})
	return r.id, r.ok, err
}

func (p *playStore) SetActiveGame(ctx context.Context, id ident.GameID) error {
	return p.db.write(ctx, func(q queryer) (bool, error) {
		ok, err := exists(ctx, q, "SELECT 1 FROM games WHERE id=?", id)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, fmt.Errorf("%w: game %d", errtext.ErrNotFound, id)
		}
		if err := setActive(ctx, q, id); err != nil {
			return false, err
		}
		return true, nil
	})
}

func (p *playStore) Game(ctx context.Context, id ident.GameID) (story.Game, error) {
	return view(ctx, p.db, func(q queryer) (story.Game, error) { return loadGame(ctx, q, id) })
}

func (p *playStore) ListSavedGames(ctx context.Context, exclude *ident.GameID, page, pageSize int) (story.GamePage, error) {
	return view(ctx, p.db, func(q queryer) (story.GamePage, error) {
		countQuery := "SELECT COUNT(*) FROM games"
		listQuery := "SELECT " + gameCols + " FROM games"
		var countArgs []any
		var listArgs []any
		if exclude != nil {
			countQuery += " WHERE id <> ?"
			listQuery += " WHERE id <> ?"
			countArgs = []any{*exclude}
			listArgs = []any{*exclude}
		}
		var total int
		if err := q.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
			return story.GamePage{}, &ports.ReadError{Record: failure.RecordGame, Err: err}
		}
		out := story.NewGamePage(page, total, pageSize)
		listArgs = append(listArgs, out.PageSize, out.Offset())
		err := eachRow(ctx, q, listQuery+" ORDER BY updated_at DESC, id DESC LIMIT ? OFFSET ?",
			listArgs, func(r *sql.Rows) error {
				g, err := scanGame(r)
				if err != nil {
					return err
				}
				out.Items = append(out.Items, g)
				return nil
			})
		if err != nil {
			return story.GamePage{}, &ports.ReadError{Record: failure.RecordGame, Err: err}
		}
		return out, nil
	})
}

func (p *playStore) ListAllGameIDs(ctx context.Context) ([]ident.GameID, error) {
	return view(ctx, p.db, func(q queryer) ([]ident.GameID, error) {
		ids := []ident.GameID{}
		err := eachRow(ctx, q, "SELECT id FROM games ORDER BY id", nil, func(r *sql.Rows) error {
			var id ident.GameID
			if err := r.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
			return nil
		})
		return ids, err
	})
}

func (p *playStore) start(ctx context.Context, q queryer, g story.Game, w world.World, per world.Persona) (ident.GameID, error) {
	gid, err := p.insertGame(ctx, q, g, w, per)
	if err != nil {
		return 0, err
	}
	if err := setActive(ctx, q, gid); err != nil {
		return 0, err
	}
	return gid, nil
}

func (p *playStore) insertGame(ctx context.Context, q queryer, g story.Game, w world.World, per world.Persona) (ident.GameID, error) {
	dupErr := func() error { return fmt.Errorf("%w: game name %q", errtext.ErrDuplicateName, g.Name) }
	if dup, err := exists(ctx, q, "SELECT 1 FROM games WHERE name=?", g.Name); err != nil {
		return 0, err
	} else if dup {
		return 0, dupErr()
	}
	var err error
	if w.Characters, err = p.cat.charactersQ(ctx, q, g.WorldKey); err != nil {
		return 0, err
	}
	now := p.db.now()
	g.CreatedAt, g.UpdatedAt, g.Failure = now, now, nil
	res, err := q.ExecContext(ctx, `INSERT INTO games(world_key,persona_key,name,display_name,created_at,updated_at,narrator_mode,perspective,tense,
preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,authors_note,failure_line,failure_raw)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NULL,NULL)`,
		g.WorldKey, g.PersonaKey, g.Name, g.DisplayName, formatTime(now), formatTime(now),
		g.Settings.NarratorMode, g.Settings.Perspective, g.Settings.Tense,
		g.Settings.Presets.System, g.Settings.Presets.Quantifier, g.Settings.Presets.ObjectiveCheck,
		g.Settings.Presets.Impersonate, g.Settings.Presets.Options,
		boolInt(g.Settings.OptionsAlwaysOn), boolInt(g.Settings.AllowRoomChange), g.Settings.AuthorsNote)
	if err != nil {
		if isUnique(err, "games.name") {
			return 0, dupErr()
		}
		return 0, err
	}
	n, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	gid := ident.GameID(n)
	swipes, active := story.NewOpening(w, per.Name)
	res, err = q.ExecContext(ctx, "INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?,?,?,?)",
		gid, story.MessageOpeningNarration, formatTime(now), active)
	if err != nil {
		return 0, err
	}
	mid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, sw := range swipes {
		if err := insertSwipe(ctx, q, ident.MessageID(mid), i, sw); err != nil {
			return 0, err
		}
	}
	if err := setDock(ctx, q, gid, story.Dock{}); err != nil {
		return 0, err
	}
	return gid, nil
}

func (p *playStore) CreateGame(ctx context.Context, g story.NewGame) (ident.GameID, error) {
	if strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.DisplayName) == "" {
		return 0, bad("game name and display name must not be empty")
	}
	var id ident.GameID
	err := p.db.writeStory(ctx, func(q queryer) (bool, error) {
		w, err := p.cat.worldQ(ctx, q, g.WorldKey)
		if err != nil {
			return false, err
		}
		per, err := p.cat.personaQ(ctx, q, g.PersonaKey)
		if err != nil {
			return false, err
		}
		if !per.FitsWorld(g.WorldKey) {
			return false, fmt.Errorf("%w: persona %q, world %q", ports.ErrPersonaMismatch, g.PersonaKey, g.WorldKey)
		}
		if err := p.cat.checkBundle(ctx, q, g.Settings.Presets, g.Settings.NarratorMode); err != nil {
			return false, err
		}
		game := story.Game{WorldKey: g.WorldKey, PersonaKey: g.PersonaKey, Name: g.Name,
			DisplayName: strings.TrimSpace(g.DisplayName), Settings: g.Settings}
		id, err = p.start(ctx, q, game, w, per)
		return err == nil, err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (p *playStore) ResetGame(ctx context.Context, id ident.GameID, newName string) (ident.GameID, error) {
	if strings.TrimSpace(newName) == "" {
		return 0, bad("new game name must not be empty")
	}
	var nid ident.GameID
	err := p.db.writeStory(ctx, func(q queryer) (bool, error) {
		old, err := loadGame(ctx, q, id)
		if err != nil {
			return false, err
		}
		w, err := p.cat.worldQ(ctx, q, old.WorldKey)
		if err != nil {
			return false, err
		}
		per, err := p.cat.personaQ(ctx, q, old.PersonaKey)
		if err != nil {
			return false, err
		}
		if newName == old.Name {
			return false, fmt.Errorf("%w: game name %q", errtext.ErrDuplicateName, newName)
		}
		wasActive, err := exists(ctx, q, "SELECT 1 FROM active_game WHERE id=1 AND game_id=?", id)
		if err != nil {
			return false, err
		}
		hasAnyActive, err := exists(ctx, q, "SELECT 1 FROM active_game WHERE id=1")
		if err != nil {
			return false, err
		}
		g := story.Game{WorldKey: old.WorldKey, PersonaKey: old.PersonaKey, Name: newName,
			DisplayName: old.DisplayName, Settings: old.Settings}
		nid, err = p.insertGame(ctx, q, g, w, per)
		if err != nil {
			return false, err
		}
		if wasActive || !hasAnyActive {
			if err := setActive(ctx, q, nid); err != nil {
				return false, err
			}
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO player_changes(game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
SELECT ?,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at
FROM player_changes WHERE game_id=? ORDER BY id`, nid, id); err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "UPDATE llm_messages SET game_id=? WHERE game_id=?", nid, id); err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM games WHERE id=?", id); err != nil {
			return false, err
		}
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return nid, nil
}

func (p *playStore) DeleteGame(ctx context.Context, id ident.GameID) error {
	return p.db.writeStory(ctx, func(q queryer) (bool, error) {
		ok, err := exists(ctx, q, "SELECT 1 FROM games WHERE id=?", id)
		if err != nil || !ok {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM active_game WHERE id=1 AND game_id=?", id); err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM llm_messages WHERE game_id=?", id); err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, "DELETE FROM games WHERE id=?", id) // cascades the rest
		return err == nil, err
	})
}

func gameView[T any](ctx context.Context, p *playStore, id ident.GameID, load func(queryer) (T, error)) (T, error) {
	return view(ctx, p.db, func(q queryer) (T, error) {
		if _, err := loadGame(ctx, q, id); err != nil {
			var zero T
			return zero, err
		}
		return load(q)
	})
}

func (p *playStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	return gameView(ctx, p, id, func(q queryer) ([]story.Message, error) { return loadStory(ctx, q, id) })
}

func (p *playStore) StoryWindow(ctx context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	return gameView(ctx, p, id, func(q queryer) (ports.StoryWindow, error) { return loadStoryWindow(ctx, q, id, query) })
}

func (p *playStore) StoryOutline(ctx context.Context, id ident.GameID) ([]story.OutlineRow, error) {
	return gameView(ctx, p, id, func(q queryer) ([]story.OutlineRow, error) { return loadStoryOutline(ctx, q, id) })
}

func (p *playStore) ActiveSwipeStates(ctx context.Context, id ident.GameID) ([]story.SwipeState, error) {
	return gameView(ctx, p, id, func(q queryer) ([]story.SwipeState, error) { return loadActiveSwipeStates(ctx, q, id) })
}

func (p *playStore) Dock(ctx context.Context, id ident.GameID) (story.Dock, error) {
	return gameView(ctx, p, id, func(q queryer) (story.Dock, error) { return loadDock(ctx, q, id) })
}

func (p *playStore) RewriteChats(ctx context.Context, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	return gameView(ctx, p, id, func(q queryer) (map[ident.MessageID]story.RewriteChat, error) { return loadChats(ctx, q, id) })
}

func (p *playStore) MemoryEntries(ctx context.Context, id ident.GameID) ([]story.MemoryEntry, error) {
	return gameView(ctx, p, id, func(q queryer) ([]story.MemoryEntry, error) { return loadMemory(ctx, q, id, true) })
}

func (p *playStore) CardChanges(ctx context.Context, id ident.GameID) ([]story.CardChange, error) {
	return gameView(ctx, p, id, func(q queryer) ([]story.CardChange, error) { return loadCards(ctx, q, id, true) })
}

func (p *playStore) HistoryCuts(ctx context.Context, id ident.GameID) ([]story.HistoryCutRecord, error) {
	return gameView(ctx, p, id, func(q queryer) ([]story.HistoryCutRecord, error) { return loadHistoryCuts(ctx, q, id, true) })
}

func (p *playStore) PlayerChanges(ctx context.Context, id ident.GameID) ([]story.PlayerChange, error) {
	return gameView(ctx, p, id, func(q queryer) ([]story.PlayerChange, error) { return loadPlayerChanges(ctx, q, id) })
}
