package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/importcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const worldCols = "world_key,name,description,default_room_image,default_scenario_id,narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style,system_preset"

type worldRow struct {
	key, name, desc, roomImg, defScn, mode, persp, tense    string
	optAlways                                               bool
	mapJSON, scn, trig, lore, obj, storyFrame, writingStyle string
	systemPreset                                            string
}

func (r *worldRow) dests() []any {
	return []any{&r.key, &r.name, &r.desc, &r.roomImg, &r.defScn, &r.mode, &r.persp, &r.tense,
		&r.optAlways, &r.mapJSON, &r.scn, &r.trig, &r.lore, &r.obj, &r.storyFrame, &r.writingStyle, &r.systemPreset}
}

func (r worldRow) world() (world.World, error) {
	var w world.World
	w.Key = ident.WorldKey(r.key)
	w.Name = r.name
	w.Description = r.desc
	w.StoryFrame = r.storyFrame
	w.WritingStyle = r.writingStyle
	w.SystemPreset = ident.PresetID(r.systemPreset)
	w.DefaultRoomImage = r.roomImg
	w.DefaultScenarioID = ident.ScenarioID(r.defScn)
	w.NarratorMode = world.NarratorMode(r.mode)
	w.Perspective = world.Perspective(r.persp)
	w.Tense = world.Tense(r.tense)
	w.OptionsAlwaysOn = r.optAlways
	var err error
	if w.Map, err = decodeMap(r.mapJSON); err != nil {
		return world.World{}, err
	}
	if w.Scenarios, err = decodeScenarios(r.scn); err != nil {
		return world.World{}, err
	}
	if w.Triggers, err = decodeTriggers(r.trig); err != nil {
		return world.World{}, err
	}
	if w.Lorebook, err = decodeLorebook(r.lore); err != nil {
		return world.World{}, err
	}
	if w.Objectives, err = decodeObjectives(r.obj); err != nil {
		return world.World{}, err
	}
	return w, nil
}

func userWorld(ctx context.Context, q queryer, key ident.WorldKey) (world.World, bool, error) {
	var r worldRow
	err := q.QueryRowContext(ctx, "SELECT "+worldCols+" FROM worlds WHERE world_key=?", key).Scan(r.dests()...)
	if errors.Is(err, sql.ErrNoRows) {
		return world.World{}, false, nil
	}
	if err != nil {
		return world.World{}, false, err
	}
	w, err := r.world()
	if err != nil {
		return world.World{}, false, err
	}
	return w, true, nil
}

func resolve[K ~string, T interface{ Clone() T }](
	ctx context.Context, q queryer, record failure.Record, tombstoneKind string, key K, shipped map[K]T,
	stored func(context.Context, queryer, K) (T, bool, error),
) (T, error) {
	var none T
	if v, ok, err := stored(ctx, q, key); err != nil {
		return none, &ports.ReadError{Record: record, Err: err}
	} else if ok {
		return v, nil
	}
	if v, ok := shipped[key]; ok {
		hidden, err := tombed(ctx, q, tombstoneKind, "", string(key))
		if err != nil {
			return none, &ports.ReadError{Record: record, Err: err}
		}
		if !hidden {
			return v.Clone(), nil
		}
	}
	return none, &ports.ReadError{Record: record, Err: errtext.ErrNotFound}
}

func (c *catalogStore) worldQ(ctx context.Context, q queryer, key ident.WorldKey) (world.World, error) {
	return resolve(ctx, q, failure.RecordWorld, "world", key, c.worlds, userWorld)
}

func (c *catalogStore) worldVisible(ctx context.Context, q queryer, key ident.WorldKey) (bool, error) {
	if ok, err := exists(ctx, q, "SELECT 1 FROM worlds WHERE world_key=?", key); err != nil || ok {
		return ok, err
	}
	if _, has := c.worlds[key]; !has {
		return false, nil
	}
	t, err := tombed(ctx, q, "world", "", string(key))
	return !t, err
}

func (c *catalogStore) notTombed(ctx context.Context, q queryer, key ident.WorldKey) error {
	t, err := tombed(ctx, q, "world", "", string(key))
	if err != nil {
		return err
	}
	if t {
		return fmt.Errorf("%w: world %q", errtext.ErrKeyReserved, key)
	}
	return nil
}

func (c *catalogStore) Worlds(ctx context.Context) ([]world.World, error) {
	out, err := view(ctx, c.db, func(q queryer) ([]world.World, error) {
		tomb, err := tombSet(ctx, q, "world", "")
		if err != nil {
			return nil, err
		}
		byKey := map[ident.WorldKey]world.World{}
		for k, w := range c.worlds {
			if !tomb[string(k)] {
				byKey[k] = w.Clone()
			}
		}
		err = eachRow(ctx, q, "SELECT "+worldCols+" FROM worlds", nil, func(rows *sql.Rows) error {
			var r worldRow
			if err := rows.Scan(r.dests()...); err != nil {
				return err
			}
			w, err := r.world()
			if err != nil {
				return err
			}
			byKey[w.Key] = w
			return nil
		})
		if err != nil {
			return nil, err
		}
		list := make([]world.World, 0, len(byKey))
		for _, w := range byKey {
			list = append(list, w)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
		return list, nil
	})
	return out, wrapRead(failure.RecordWorld, err)
}

func (c *catalogStore) World(ctx context.Context, key ident.WorldKey) (world.World, error) {
	return view(ctx, c.db, func(q queryer) (world.World, error) { return c.worldQ(ctx, q, key) })
}

func putWorld(ctx context.Context, q queryer, w world.World) error {
	mapJSON, err := encodeMap(w.Map)
	if err != nil {
		return err
	}
	scenarios, err := encodeScenarios(w.Scenarios)
	if err != nil {
		return err
	}
	triggers, err := encodeTriggers(w.Triggers)
	if err != nil {
		return err
	}
	lorebook, err := encodeLorebook(w.Lorebook)
	if err != nil {
		return err
	}
	objectives, err := encodeObjectives(w.Objectives)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO worlds(`+worldCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(world_key) DO UPDATE SET name=excluded.name, description=excluded.description,
default_room_image=excluded.default_room_image, default_scenario_id=excluded.default_scenario_id, narrator_mode=excluded.narrator_mode,
perspective=excluded.perspective, tense=excluded.tense, options_always_on=excluded.options_always_on, map_json=excluded.map_json, scenarios=excluded.scenarios,
triggers=excluded.triggers, lorebook=excluded.lorebook, objectives=excluded.objectives,
story_frame=excluded.story_frame, writing_style=excluded.writing_style, system_preset=excluded.system_preset`,
		w.Key, w.Name, w.Description, w.DefaultRoomImage, w.DefaultScenarioID,
		w.NarratorMode, w.Perspective, w.Tense, boolInt(w.OptionsAlwaysOn), mapJSON, scenarios, triggers, lorebook, objectives,
		w.StoryFrame, w.WritingStyle, w.SystemPreset)
	return err
}

func (c *catalogStore) CreateWorld(ctx context.Context, meta world.WorldMeta) error {
	if meta.Key == "" {
		return bad("world key is empty")
	}
	return c.db.write(ctx, func(q queryer) error {
		if err := c.notTombed(ctx, q, meta.Key); err != nil {
			return err
		}
		if vis, err := c.worldVisible(ctx, q, meta.Key); err != nil {
			return err
		} else if vis {
			return fmt.Errorf("%w: world %q already exists", errtext.ErrDuplicateName, meta.Key)
		}
		old, err := deleteHistory(ctx, q, meta.Key)
		if err != nil {
			return err
		}
		if err := putWorld(ctx, q, world.World{WorldMeta: meta}); err != nil {
			return err
		}
		return gcImages(ctx, q, old)
	})
}

func (c *catalogStore) UpdateWorld(ctx context.Context, key ident.WorldKey, edit func(*world.Contents) error) error {
	return c.updateWorld(ctx, key, false, func(before world.Contents, history world.History) (world.Write, error) {
		return world.EditWrite(before, history, c.db.now(), edit)
	})
}

func (c *catalogStore) RevertWorld(
	ctx context.Context, key ident.WorldKey, revert func(*world.Contents, *world.History, time.Time) error,
) error {
	return c.updateWorld(ctx, key, true, func(before world.Contents, history world.History) (world.Write, error) {
		return world.RevertWrite(before, history, c.db.now(), revert)
	})
}

// An edit changes only the latest of the older versions, so only a revert reads them all.
func (c *catalogStore) updateWorld(
	ctx context.Context, key ident.WorldKey, allVersions bool,
	decide func(world.Contents, world.History) (world.Write, error),
) error {
	return c.db.writeShown(ctx, func(q queryer) (bool, error) {
		if err := c.notTombed(ctx, q, key); err != nil {
			return false, err
		}
		before, err := c.contentsQ(ctx, q, key)
		if err != nil {
			return false, err
		}
		old, err := historyQ(ctx, q, key, allVersions)
		if err != nil {
			return false, wrapRead(failure.RecordWorld, err)
		}
		w, err := decide(before, old)
		if err != nil {
			return false, err
		}
		if err := checkRooms(ctx, q, before, w.After); err != nil {
			return false, err
		}
		if err := checkWrite(ctx, q, w); err != nil {
			return false, err
		}
		if err := insertImages(ctx, q, w.Images); err != nil {
			return false, err
		}
		if err := c.putContentsChange(ctx, q, w.After.World, w.Change); err != nil {
			return false, err
		}
		if err := putHistory(ctx, q, key, old, w.History); err != nil {
			return false, err
		}
		named := append(before.UploadedImageRefs(), old.UploadedImageRefs()...)
		// An image that was missing and came with the edit shows in the log as a change does.
		return w.Change.ShownInStoryLog || len(w.Images) > 0 && w.Change.Empty(), gcImages(ctx, q, named)
	})
}

// checkWrite looks up the records that the Write names.
func checkWrite(ctx context.Context, q queryer, w world.Write) error {
	key := w.After.World.Key
	for _, id := range w.FreeCharacters {
		if t, err := tombed(ctx, q, "character", string(key), string(id)); err != nil {
			return err
		} else if t {
			return fmt.Errorf("%w: character %q in world %q", errtext.ErrKeyReserved, id, key)
		}
	}
	for _, pk := range w.FreePersonas {
		if t, err := tombed(ctx, q, "persona", "", string(pk)); err != nil {
			return err
		} else if t {
			return fmt.Errorf("%w: persona %q", errtext.ErrKeyReserved, pk)
		}
	}
	return checkImageRefs(ctx, q, w.NeedImages, w.Images)
}

func checkRooms(ctx context.Context, q queryer, before, after world.Contents) error {
	if len(story.RemovedMapRooms(before.World.Map, after.World.Map)) == 0 {
		return nil
	}
	games, err := activeGameRoomsForWorld(ctx, q, after.World.Key)
	if err != nil {
		return err
	}
	return story.CheckWorldMapEdit(before.World.Map, after.World.Map, games)
}

func (c *catalogStore) contentsQ(ctx context.Context, q queryer, key ident.WorldKey) (world.Contents, error) {
	w, err := c.worldQ(ctx, q, key)
	if err != nil {
		return world.Contents{}, err
	}
	characters, err := c.charactersQ(ctx, q, key)
	if err != nil {
		return world.Contents{}, wrapRead(failure.RecordCharacter, err)
	}
	personas, err := c.personasQ(ctx, q)
	if err != nil {
		return world.Contents{}, wrapRead(failure.RecordPersona, err)
	}
	return world.NewContents(w, characters, personas), nil
}

func (c *catalogStore) putContentsChange(ctx context.Context, q queryer, w world.World, change world.ContentsChange) error {
	if change.World {
		if err := putWorld(ctx, q, w); err != nil {
			return err
		}
	}
	for _, ch := range change.SavedCharacters {
		if err := putCharacter(ctx, q, ch); err != nil {
			return err
		}
	}
	for _, id := range change.DeletedCharacters {
		if err := c.removeCharacter(ctx, q, w.Key, id); err != nil {
			return err
		}
	}
	for _, p := range change.SavedPersonas {
		if err := c.putWorldPersona(ctx, q, p); err != nil {
			return err
		}
	}
	for _, key := range change.DeletedPersonas {
		if err := c.removePersona(ctx, q, key); err != nil {
			return err
		}
	}
	return nil
}

func activeGameRoomsForWorld(ctx context.Context, q queryer, key ident.WorldKey) ([]story.ActiveGameRoom, error) {
	var out []story.ActiveGameRoom
	err := eachRow(ctx, q, `SELECT g.id, g.display_name, g.name, s.state
FROM games g
JOIN messages m ON m.id = (SELECT m2.id FROM messages m2 WHERE m2.game_id = g.id ORDER BY m2.id DESC LIMIT 1)
JOIN swipes s ON s.message_id = m.id AND s.idx = m.active_swipe_index
WHERE g.world_key = ?
ORDER BY g.id ASC`, []any{key}, func(r *sql.Rows) error {
		var id ident.GameID
		var displayName, name, rawState string
		if err := r.Scan(&id, &displayName, &name, &rawState); err != nil {
			return err
		}
		st, err := decodeSwipeState(rawState)
		if err != nil {
			return fmt.Errorf("game %d: bad state: %w", id, err)
		}
		displayName = strings.TrimSpace(displayName)
		if displayName == "" {
			displayName = strings.TrimSpace(name)
		}
		out = append(out, story.ActiveGameRoom{
			GameID:      id,
			DisplayName: displayName,
			State:       st,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *catalogStore) ImportWorld(ctx context.Context, imp ports.WorldImport) error {
	if err := importcheck.ValidateWorldImport(imp); err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) error {
		return c.insertWorldImport(ctx, q, imp)
	})
}

func (c *catalogStore) checkImportedPersonaFree(ctx context.Context, q queryer, key ident.PersonaKey) error {
	if t, err := tombed(ctx, q, "persona", "", string(key)); err != nil {
		return err
	} else if t {
		return &ports.ImportCollisionError{Record: failure.RecordPersona, Key: string(key), Err: errtext.ErrKeyReserved}
	}
	_, had, err := storedPersona(ctx, q, key)
	if err != nil {
		return err
	}
	if _, shipped := c.personas[key]; had || shipped {
		return &ports.ImportCollisionError{Record: failure.RecordPersona, Key: string(key), Err: errtext.ErrDuplicateName}
	}
	return nil
}

func insertImages(ctx context.Context, q queryer, imgs []world.Image) error {
	for _, img := range imgs {
		if _, err := q.ExecContext(ctx, "INSERT OR IGNORE INTO images(hash,mime_type,data) VALUES(?,?,?)", img.Hash, img.MIMEType, img.Data); err != nil {
			return err
		}
	}
	return nil
}

func (c *catalogStore) insertWorldImport(ctx context.Context, q queryer, imp ports.WorldImport) error {
	charRows := make([]cardRow, 0, len(imp.Characters))
	for _, ch := range imp.Characters {
		row, err := newCardRow(string(ch.WorldKey), string(ch.ID), ch.CardSheet)
		if err != nil {
			return err
		}
		charRows = append(charRows, row)
	}
	persRows := make([]cardRow, 0, len(imp.Personas))
	for _, p := range imp.Personas {
		row, err := newCardRow(string(p.WorldKey), string(p.Key), p.CardSheet)
		if err != nil {
			return err
		}
		persRows = append(persRows, row)
	}
	if err := c.notTombed(ctx, q, imp.World.Key); err != nil {
		return &ports.ImportCollisionError{Record: failure.RecordWorld, Key: string(imp.World.Key), Err: errtext.ErrKeyReserved}
	}
	if vis, err := c.worldVisible(ctx, q, imp.World.Key); err != nil {
		return err
	} else if vis {
		return &ports.ImportCollisionError{Record: failure.RecordWorld, Key: string(imp.World.Key), Err: errtext.ErrDuplicateName}
	}
	for _, p := range imp.Personas {
		if err := c.checkImportedPersonaFree(ctx, q, p.Key); err != nil {
			return err
		}
	}
	orphaned, err := deleteHistory(ctx, q, imp.World.Key)
	if err != nil {
		return err
	}
	if err := insertImages(ctx, q, imp.Images); err != nil {
		return err
	}
	if err := checkImageRefs(ctx, q, world.UploadedImageRefs(imp.World), nil); err != nil {
		return err
	}
	for _, ch := range imp.Characters {
		if err := checkImageRefs(ctx, q, ch.UploadedImageRefs(), nil); err != nil {
			return err
		}
	}
	for _, p := range imp.Personas {
		if err := checkImageRefs(ctx, q, p.UploadedImageRefs(), nil); err != nil {
			return err
		}
	}
	if err := putWorld(ctx, q, imp.World); err != nil {
		return err
	}
	for _, row := range charRows {
		if _, err := q.ExecContext(ctx, "INSERT INTO characters(world_key,id,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)", row.args()...); err != nil {
			return err
		}
	}
	for _, row := range persRows {
		if _, err := q.ExecContext(ctx, "INSERT INTO personas(world_key,persona_key,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)", row.args()...); err != nil {
			return err
		}
	}
	return gcImages(ctx, q, orphaned)
}

func (c *catalogStore) DeleteWorld(ctx context.Context, key ident.WorldKey) error {
	return c.db.write(ctx, func(q queryer) error {
		if used, err := exists(ctx, q, "SELECT 1 FROM games WHERE world_key=?", key); err != nil {
			return err
		} else if used {
			return fmt.Errorf("%w: world %q has games", errtext.ErrInUse, key)
		}
		vis, err := c.worldVisible(ctx, q, key)
		if err != nil {
			return err
		}
		if !vis {
			return fmt.Errorf("%w: world %q", errtext.ErrNotFound, key)
		}
		var refs []string
		if oldWorld, hadWorld, err := userWorld(ctx, q, key); err != nil {
			return err
		} else if hadWorld {
			refs = append(refs, world.UploadedImageRefs(oldWorld)...)
		}
		err = eachRow(ctx, q,
			"SELECT profile_image, headshot_image FROM characters WHERE world_key=? UNION ALL SELECT profile_image, headshot_image FROM personas WHERE world_key=?",
			[]any{key, key}, func(r *sql.Rows) error {
				var a, b string
				if err := r.Scan(&a, &b); err != nil {
					return err
				}
				refs = append(refs, a, b)
				return nil
			})
		if err != nil {
			return err
		}
		history, err := deleteHistory(ctx, q, key)
		if err != nil {
			return err
		}
		refs = append(refs, history...)
		for _, stmt := range []string{
			"DELETE FROM worlds WHERE world_key=?",
			"DELETE FROM characters WHERE world_key=?",
			"DELETE FROM personas WHERE world_key=?",
		} {
			if _, err := q.ExecContext(ctx, stmt, key); err != nil {
				return err
			}
		}
		if _, shipped := c.worlds[key]; shipped {
			if err := addTomb(ctx, q, "world", "", string(key)); err != nil {
				return err
			}
		}
		for id := range c.chars[key] {
			if err := addTomb(ctx, q, "character", string(key), string(id)); err != nil {
				return err
			}
		}
		for pk, p := range c.personas {
			if p.WorldKey == key {
				if err := addTomb(ctx, q, "persona", "", string(pk)); err != nil {
					return err
				}
			}
		}
		return gcImages(ctx, q, refs)
	})
}
