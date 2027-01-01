package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const worldHistorySQL = `
CREATE TABLE world_history_heads (
    world_key TEXT PRIMARY KEY,
    newest    INTEGER NOT NULL,
    edited_at TEXT NOT NULL,
    last_step INTEGER NOT NULL
);
CREATE TABLE world_history (
    world_key TEXT NOT NULL,
    list      TEXT NOT NULL CHECK (list IN ('version','undo','redo')),
    id        INTEGER NOT NULL,
    at        TEXT NOT NULL,
    patch     TEXT NOT NULL CHECK (json_valid(patch)),
    images    TEXT NOT NULL,
    PRIMARY KEY (world_key, list, id)
);
`

const (
	listVersion = "version"
	listUndo    = "undo"
	listRedo    = "redo"
)

// The parts of a World are kept as the columns of the worlds table keep them.
type storedPatch struct {
	Details    *world.WorldMeta        `json:"details,omitempty"`
	Map        json.RawMessage         `json:"map,omitempty"`
	Scenarios  json.RawMessage         `json:"scenarios,omitempty"`
	Triggers   json.RawMessage         `json:"triggers,omitempty"`
	Lorebook   json.RawMessage         `json:"lorebook,omitempty"`
	Objectives json.RawMessage         `json:"objectives,omitempty"`
	Characters map[string]*storedSheet `json:"characters,omitempty"`
	Personas   map[string]*storedSheet `json:"personas,omitempty"`
}

type storedSheet struct {
	Name            string          `json:"name"`
	Description     string          `json:"description,omitempty"`
	Personality     string          `json:"personality,omitempty"`
	Scenario        string          `json:"scenario,omitempty"`
	Secrets         string          `json:"secrets,omitempty"`
	ExampleDialogue string          `json:"example_dialogue,omitempty"`
	Inventory       json.RawMessage `json:"inventory"`
	Relationships   json.RawMessage `json:"relationships"`
	ProfileImage    string          `json:"profile_image,omitempty"`
	HeadshotImage   string          `json:"headshot_image,omitempty"`
}

func encodePart[T any](part *T, encode func(T) (string, error)) (json.RawMessage, error) {
	if part == nil {
		return nil, nil
	}
	raw, err := encode(*part)
	return json.RawMessage(raw), err
}

func decodePart[T any](raw json.RawMessage, decode func(string) (T, error)) (*T, error) {
	if raw == nil {
		return nil, nil
	}
	part, err := decode(string(raw))
	return &part, err
}

func encodeSheets[K ~string](cards map[K]*world.CardSheet) (map[string]*storedSheet, error) {
	if len(cards) == 0 {
		return nil, nil
	}
	out := map[string]*storedSheet{}
	for key, cs := range cards {
		if cs == nil {
			out[string(key)] = nil
			continue
		}
		row, err := newCardRow("", "", *cs)
		if err != nil {
			return nil, err
		}
		out[string(key)] = &storedSheet{
			Name: row.name, Description: row.desc, Personality: row.pers, Scenario: row.scen, Secrets: row.sec,
			ExampleDialogue: row.ex, Inventory: json.RawMessage(row.inv), Relationships: json.RawMessage(row.rels),
			ProfileImage: row.prof, HeadshotImage: row.head,
		}
	}
	return out, nil
}

func decodeSheets[K ~string](cards map[string]*storedSheet) (map[K]*world.CardSheet, error) {
	if len(cards) == 0 {
		return nil, nil
	}
	out := map[K]*world.CardSheet{}
	for key, s := range cards {
		if s == nil {
			out[K(key)] = nil
			continue
		}
		cs, err := cardRow{
			name: s.Name, desc: s.Description, pers: s.Personality, scen: s.Scenario, sec: s.Secrets,
			ex: s.ExampleDialogue, inv: string(s.Inventory), rels: string(s.Relationships),
			prof: s.ProfileImage, head: s.HeadshotImage,
		}.sheet()
		if err != nil {
			return nil, err
		}
		out[K(key)] = &cs
	}
	return out, nil
}

func encodePatch(p world.Patch) (string, error) {
	st := storedPatch{Details: p.Details}
	var errs [7]error
	st.Map, errs[0] = encodePart(p.Map, encodeMap)
	st.Scenarios, errs[1] = encodePart(p.Scenarios, encodeScenarios)
	st.Triggers, errs[2] = encodePart(p.Triggers, encodeTriggers)
	st.Lorebook, errs[3] = encodePart(p.Lorebook, encodeLorebook)
	st.Objectives, errs[4] = encodePart(p.Objectives, encodeObjectives)
	st.Characters, errs[5] = encodeSheets(p.Characters)
	st.Personas, errs[6] = encodeSheets(p.Personas)
	if err := errors.Join(errs[:]...); err != nil {
		return "", err
	}
	return encodeJSON(st)
}

func decodePatch(raw string) (world.Patch, error) {
	var st storedPatch
	if err := decodeJSON(raw, &st); err != nil {
		return world.Patch{}, err
	}
	p := world.Patch{Details: st.Details}
	var errs [7]error
	p.Map, errs[0] = decodePart(st.Map, decodeMap)
	p.Scenarios, errs[1] = decodePart(st.Scenarios, decodeScenarios)
	p.Triggers, errs[2] = decodePart(st.Triggers, decodeTriggers)
	p.Lorebook, errs[3] = decodePart(st.Lorebook, decodeLorebook)
	p.Objectives, errs[4] = decodePart(st.Objectives, decodeObjectives)
	p.Characters, errs[5] = decodeSheets[ident.CharacterID](st.Characters)
	p.Personas, errs[6] = decodeSheets[ident.PersonaKey](st.Personas)
	return p, errors.Join(errs[:]...)
}

// historyQ reads the history of a World. Without allVersions only the latest of the older versions
// is read, which is all that an edit changes: the number of versions has no limit.
func historyQ(ctx context.Context, q queryer, key ident.WorldKey, allVersions bool) (world.History, error) {
	var h world.History
	var editedAt string
	err := q.QueryRowContext(ctx, "SELECT newest,edited_at,last_step FROM world_history_heads WHERE world_key=?", key).
		Scan(&h.Newest, &editedAt, &h.LastStep)
	if errors.Is(err, sql.ErrNoRows) {
		return world.History{}, nil
	}
	if err != nil {
		return world.History{}, err
	}
	if h.EditedAt, err = parseTime(editedAt); err != nil {
		return world.History{}, err
	}
	err = eachRow(ctx, q, `SELECT list,id,at,patch FROM world_history WHERE world_key=?1 AND (?2 OR list<>'version'
		OR id=(SELECT max(id) FROM world_history WHERE world_key=?1 AND list='version')) ORDER BY list,id`,
		[]any{key, allVersions}, func(r *sql.Rows) error {
			var list, rawAt, raw string
			var id int
			if err := r.Scan(&list, &id, &rawAt, &raw); err != nil {
				return err
			}
			at, err := parseTime(rawAt)
			if err != nil {
				return err
			}
			patch, err := decodePatch(raw)
			if err != nil {
				return err
			}
			switch list {
			case listVersion:
				h.Older = append(h.Older, world.Version{Number: id, At: at, Back: patch})
			case listUndo:
				h.Undo = append(h.Undo, world.Step{ID: id, At: at, Back: patch})
			default:
				h.Redo = append(h.Redo, world.Step{ID: id, At: at, Back: patch})
			}
			return nil
		})
	return h, err
}

type historyRow struct {
	list  string
	id    int
	at    string
	patch world.Patch
}

func historyRows(h world.History) []historyRow {
	var rows []historyRow
	for _, v := range h.Older {
		rows = append(rows, historyRow{listVersion, v.Number, formatTime(v.At), v.Back})
	}
	for _, s := range h.Undo {
		rows = append(rows, historyRow{listUndo, s.ID, formatTime(s.At), s.Back})
	}
	for _, s := range h.Redo {
		rows = append(rows, historyRow{listRedo, s.ID, formatTime(s.At), s.Back})
	}
	return rows
}

// putHistory writes only the rows that differ between old and h.
func putHistory(ctx context.Context, q queryer, key ident.WorldKey, old, h world.History) error {
	type rowKey struct {
		list string
		id   int
	}
	had := map[rowKey]historyRow{}
	for _, row := range historyRows(old) {
		had[rowKey{row.list, row.id}] = row
	}
	for _, row := range historyRows(h) {
		k := rowKey{row.list, row.id}
		was, ok := had[k]
		delete(had, k)
		if ok && was.at == row.at && reflect.DeepEqual(was.patch, row.patch) {
			continue
		}
		patch, err := encodePatch(row.patch)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, "INSERT OR REPLACE INTO world_history(world_key,list,id,at,patch,images) VALUES(?,?,?,?,?,?)",
			key, row.list, row.id, row.at, patch, strings.Join(row.patch.UploadedImageRefs(), "\n")); err != nil {
			return err
		}
	}
	for k := range had {
		if _, err := q.ExecContext(ctx, "DELETE FROM world_history WHERE world_key=? AND list=? AND id=?", key, k.list, k.id); err != nil {
			return err
		}
	}
	if h.Newest == old.Newest && h.LastStep == old.LastStep && h.EditedAt.Equal(old.EditedAt) {
		return nil
	}
	_, err := q.ExecContext(ctx, "INSERT OR REPLACE INTO world_history_heads(world_key,newest,edited_at,last_step) VALUES(?,?,?,?)",
		key, h.Newest, formatTime(h.EditedAt), h.LastStep)
	return err
}

// deleteHistory deletes the history of a World without decoding it, so that a damaged row does not
// keep it, and gives the images that it named.
func deleteHistory(ctx context.Context, q queryer, key ident.WorldKey) ([]string, error) {
	var refs []string
	err := eachRow(ctx, q, "SELECT images FROM world_history WHERE world_key=?", []any{key}, func(r *sql.Rows) error {
		var images string
		if err := r.Scan(&images); err != nil {
			return err
		}
		refs = append(refs, strings.Fields(images)...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, stmt := range []string{"DELETE FROM world_history_heads WHERE world_key=?", "DELETE FROM world_history WHERE world_key=?"} {
		if _, err := q.ExecContext(ctx, stmt, key); err != nil {
			return nil, err
		}
	}
	return refs, nil
}

func (c *catalogStore) WorldHistory(ctx context.Context, key ident.WorldKey) (world.Contents, world.History, error) {
	type read struct {
		contents world.Contents
		history  world.History
	}
	out, err := view(ctx, c.db, func(q queryer) (read, error) {
		contents, err := c.contentsQ(ctx, q, key)
		if err != nil {
			return read{}, err
		}
		history, err := historyQ(ctx, q, key, true)
		return read{contents, history}, wrapRead(failure.RecordWorld, err)
	})
	return out.contents, out.history, err
}

func (c *catalogStore) HistorySteps(ctx context.Context, key ident.WorldKey) (undo, redo bool, err error) {
	type steps struct{ undo, redo bool }
	has, err := view(ctx, c.db, func(q queryer) (has steps, err error) {
		err = q.QueryRowContext(ctx, `SELECT
			EXISTS(SELECT 1 FROM world_history WHERE world_key=? AND list=?),
			EXISTS(SELECT 1 FROM world_history WHERE world_key=? AND list=?)`,
			key, listUndo, key, listRedo).Scan(&has.undo, &has.redo)
		return has, wrapRead(failure.RecordWorld, err)
	})
	return has.undo, has.redo, err
}
