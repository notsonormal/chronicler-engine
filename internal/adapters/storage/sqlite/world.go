package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const worldCols = "world_key,name,description,default_room_image,default_scenario_id,narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style"

type worldRow struct {
	key, name, desc, roomImg, defScn, mode, persp, tense    string
	optAlways                                               bool
	mapJSON, scn, trig, lore, obj, storyFrame, writingStyle string
}

func (r *worldRow) dests() []any {
	return []any{&r.key, &r.name, &r.desc, &r.roomImg, &r.defScn, &r.mode, &r.persp, &r.tense,
		&r.optAlways, &r.mapJSON, &r.scn, &r.trig, &r.lore, &r.obj, &r.storyFrame, &r.writingStyle}
}

func encodeWorldMetaCols(meta world.WorldMeta) (mapJSON, scn string, err error) {
	if mapJSON, err = encodeMap(meta.Map); err != nil {
		return "", "", err
	}
	if scn, err = encodeScenarios(meta.Scenarios); err != nil {
		return "", "", err
	}
	return mapJSON, scn, nil
}

func encodeWorldSections(w world.World) (trig, lore, obj string, err error) {
	if trig, err = encodeTriggers(w.Triggers); err != nil {
		return "", "", "", err
	}
	if lore, err = encodeLorebook(w.Lorebook); err != nil {
		return "", "", "", err
	}
	if obj, err = encodeObjectives(w.Objectives); err != nil {
		return "", "", "", err
	}
	return trig, lore, obj, nil
}

func (r worldRow) world() (world.World, error) {
	var w world.World
	w.Key = ident.WorldKey(r.key)
	w.Name = r.name
	w.Description = r.desc
	w.StoryFrame = r.storyFrame
	w.WritingStyle = r.writingStyle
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

func (c *catalogStore) requireWorld(ctx context.Context, q queryer, key ident.WorldKey) error {
	if err := c.notTombed(ctx, q, key); err != nil {
		return err
	}
	vis, err := c.worldVisible(ctx, q, key)
	if err != nil {
		return err
	}
	if !vis {
		return fmt.Errorf("%w: world %q", errtext.ErrNotFound, key)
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

func (c *catalogStore) CreateWorld(ctx context.Context, meta world.WorldMeta) error {
	if meta.Key == "" {
		return bad("world key is empty")
	}
	mapJSON, scn, err := encodeWorldMetaCols(meta)
	if err != nil {
		return err
	}
	trig, lore, obj, err := encodeWorldSections(world.World{})
	if err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if err := c.notTombed(ctx, q, meta.Key); err != nil {
			return false, err
		}
		if vis, err := c.worldVisible(ctx, q, meta.Key); err != nil {
			return false, err
		} else if vis {
			return false, fmt.Errorf("%w: world %q already exists", errtext.ErrDuplicateName, meta.Key)
		}
		_, err := q.ExecContext(ctx, `INSERT INTO worlds(`+worldCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			meta.Key, meta.Name, meta.Description, meta.DefaultRoomImage, meta.DefaultScenarioID,
			meta.NarratorMode, meta.Perspective, meta.Tense, boolInt(meta.OptionsAlwaysOn), mapJSON, scn, trig, lore, obj,
			meta.StoryFrame, meta.WritingStyle)
		if isUnique(err, "worlds.world_key") {
			return false, fmt.Errorf("%w: world %q already exists", errtext.ErrDuplicateName, meta.Key)
		}
		return err == nil, err
	})
}

func (c *catalogStore) SaveWorld(ctx context.Context, meta world.WorldMeta) error {
	if meta.Key == "" {
		return bad("world key is empty")
	}
	mapJSON, scn, err := encodeWorldMetaCols(meta)
	if err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if err := c.notTombed(ctx, q, meta.Key); err != nil {
			return false, err
		}
		exists, err := exists(ctx, q, "SELECT 1 FROM worlds WHERE world_key=?", meta.Key)
		if err != nil {
			return false, err
		}
		if exists {
			oldWorld, hadOld, err := userWorld(ctx, q, meta.Key)
			if err != nil {
				return false, err
			}
			_, err = q.ExecContext(ctx, `UPDATE worlds SET name=?, description=?, default_room_image=?,
default_scenario_id=?, narrator_mode=?, perspective=?, tense=?, options_always_on=?, map_json=?, scenarios=?,
story_frame=?, writing_style=? WHERE world_key=?`,
				meta.Name, meta.Description, meta.DefaultRoomImage, meta.DefaultScenarioID,
				meta.NarratorMode, meta.Perspective, meta.Tense, boolInt(meta.OptionsAlwaysOn), mapJSON, scn,
				meta.StoryFrame, meta.WritingStyle, meta.Key)
			if err != nil {
				return false, err
			}
			if hadOld {
				if err := gcImages(ctx, q, world.UploadedImageRefs(oldWorld)); err != nil {
					return false, err
				}
			}
			return true, nil
		}
		var seed world.World
		if sw, has := c.worlds[meta.Key]; has {
			seed = sw
		}
		trig, lore, obj, err := encodeWorldSections(seed)
		if err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, `INSERT INTO worlds(`+worldCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(world_key) DO UPDATE SET name=excluded.name, description=excluded.description,
default_room_image=excluded.default_room_image, default_scenario_id=excluded.default_scenario_id, narrator_mode=excluded.narrator_mode,
perspective=excluded.perspective, tense=excluded.tense, options_always_on=excluded.options_always_on, map_json=excluded.map_json, scenarios=excluded.scenarios,
story_frame=excluded.story_frame, writing_style=excluded.writing_style`,
			meta.Key, meta.Name, meta.Description, meta.DefaultRoomImage, meta.DefaultScenarioID,
			meta.NarratorMode, meta.Perspective, meta.Tense, boolInt(meta.OptionsAlwaysOn), mapJSON, scn, trig, lore, obj,
			meta.StoryFrame, meta.WritingStyle)
		return err == nil, err
	})
}

func (c *catalogStore) SaveTriggers(ctx context.Context, key ident.WorldKey, triggers []world.Trigger) error {
	raw, err := encodeTriggers(triggers)
	if err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if err := c.notTombed(ctx, q, key); err != nil {
			return false, err
		}
		exists, err := exists(ctx, q, "SELECT 1 FROM worlds WHERE world_key=?", key)
		if err != nil {
			return false, err
		}
		if exists {
			_, err = q.ExecContext(ctx, "UPDATE worlds SET triggers=? WHERE world_key=?", raw, key)
			return err == nil, err
		}
		sw, has := c.worlds[key]
		if !has {
			return false, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
		}
		mapJSON, scn, err := encodeWorldMetaCols(sw.WorldMeta)
		if err != nil {
			return false, err
		}
		_, lore, obj, err := encodeWorldSections(sw)
		if err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, "INSERT INTO worlds("+worldCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
			sw.Key, sw.Name, sw.Description, sw.DefaultRoomImage, sw.DefaultScenarioID,
			sw.NarratorMode, sw.Perspective, sw.Tense, boolInt(sw.OptionsAlwaysOn), mapJSON, scn, raw, lore, obj,
			sw.StoryFrame, sw.WritingStyle)
		return err == nil, err
	})
}

func (c *catalogStore) ImportWorld(ctx context.Context, imp ports.WorldImport) error {
	if err := imp.Validate(); err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if err := c.insertWorldImport(ctx, q, imp); err != nil {
			return false, err
		}
		return true, nil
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

func insertImportedImages(ctx context.Context, q queryer, imgs []world.Image) error {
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
	mapJSON, scn, err := encodeWorldMetaCols(imp.World.WorldMeta)
	if err != nil {
		return err
	}
	trig, lore, obj, err := encodeWorldSections(imp.World)
	if err != nil {
		return err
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
	if err := insertImportedImages(ctx, q, imp.Images); err != nil {
		return err
	}
	if err := checkImageRefs(ctx, q, world.UploadedImageRefs(imp.World)); err != nil {
		return err
	}
	for _, ch := range imp.Characters {
		if err := checkImages(ctx, q, ch.CardSheet); err != nil {
			return err
		}
	}
	for _, p := range imp.Personas {
		if err := checkImages(ctx, q, p.CardSheet); err != nil {
			return err
		}
	}
	w := imp.World
	if _, err := q.ExecContext(ctx, `INSERT INTO worlds(`+worldCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		w.Key, w.Name, w.Description, w.DefaultRoomImage, w.DefaultScenarioID,
		w.NarratorMode, w.Perspective, w.Tense, boolInt(w.OptionsAlwaysOn), mapJSON, scn, trig, lore, obj,
		w.StoryFrame, w.WritingStyle); err != nil {
		return err
	}
	for _, row := range charRows {
		if _, err := q.ExecContext(ctx, "INSERT INTO characters(world_key,id,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", row.args()...); err != nil {
			return err
		}
	}
	for _, row := range persRows {
		if _, err := q.ExecContext(ctx, "INSERT INTO personas(world_key,persona_key,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", row.args()...); err != nil {
			return err
		}
	}
	return nil
}

func (c *catalogStore) DeleteWorld(ctx context.Context, key ident.WorldKey) error {
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if used, err := exists(ctx, q, "SELECT 1 FROM games WHERE world_key=?", key); err != nil {
			return false, err
		} else if used {
			return false, fmt.Errorf("%w: world %q has games", errtext.ErrInUse, key)
		}
		vis, err := c.worldVisible(ctx, q, key)
		if err != nil {
			return false, err
		}
		if !vis {
			return false, fmt.Errorf("%w: world %q", errtext.ErrNotFound, key)
		}
		var refs []string
		if oldWorld, hadWorld, err := userWorld(ctx, q, key); err != nil {
			return false, err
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
			return false, err
		}
		for _, stmt := range []string{
			"DELETE FROM worlds WHERE world_key=?",
			"DELETE FROM characters WHERE world_key=?",
			"DELETE FROM personas WHERE world_key=?",
		} {
			if _, err := q.ExecContext(ctx, stmt, key); err != nil {
				return false, err
			}
		}
		if _, shipped := c.worlds[key]; shipped {
			if err := addTomb(ctx, q, "world", "", string(key)); err != nil {
				return false, err
			}
		}
		for id := range c.chars[key] {
			if err := addTomb(ctx, q, "character", string(key), string(id)); err != nil {
				return false, err
			}
		}
		for pk, p := range c.personas {
			if p.WorldKey == key {
				if err := addTomb(ctx, q, "persona", "", string(pk)); err != nil {
					return false, err
				}
			}
		}
		if err := gcImages(ctx, q, refs); err != nil {
			return false, err
		}
		return true, nil
	})
}
