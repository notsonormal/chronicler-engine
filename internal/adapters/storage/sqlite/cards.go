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

const cardCols = "name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image"

type cardRow struct {
	world, id, name, desc, pers, scen, sec, ex, inv, rels, prof, head string
}

func (r *cardRow) dests() []any {
	return []any{&r.world, &r.id, &r.name, &r.desc, &r.pers, &r.scen, &r.sec, &r.ex, &r.inv, &r.rels, &r.prof, &r.head}
}

func (r cardRow) args() []any {
	return []any{r.world, r.id, r.name, r.desc, r.pers, r.scen, r.sec, r.ex, r.inv, r.rels, r.prof, r.head}
}

func newCardRow(world, id string, cs world.CardSheet) (cardRow, error) {
	inv, err := encodeJSON(nonNilStrings(cs.Inventory))
	if err != nil {
		return cardRow{}, err
	}
	rels, err := encodeRelationships(cs.Relationships)
	if err != nil {
		return cardRow{}, err
	}
	return cardRow{
		world: world, id: id, name: cs.Name, desc: cs.Description, pers: cs.Personality,
		scen: cs.Scenario, sec: cs.Secrets, ex: cs.ExampleDialogue, inv: inv, rels: rels,
		prof: cs.ProfileImage, head: cs.HeadshotImage,
	}, nil
}

func (r cardRow) sheet() (world.CardSheet, error) {
	cs := world.CardSheet{
		Name: r.name, Description: r.desc, Personality: r.pers, Scenario: r.scen,
		Secrets: r.sec, ExampleDialogue: r.ex, ProfileImage: r.prof, HeadshotImage: r.head,
	}
	var inv []string
	if err := decodeJSON(r.inv, &inv); err != nil {
		return cs, err
	}
	cs.Inventory = nonNilStrings(inv)
	rels, err := decodeRelationships(r.rels)
	if err != nil {
		return cs, err
	}
	cs.Relationships = rels
	return cs, nil
}

func (r cardRow) character() (world.Character, error) {
	cs, err := r.sheet()
	return world.Character{WorldKey: ident.WorldKey(r.world), ID: ident.CharacterID(r.id), CardSheet: cs}, err
}

func (r cardRow) persona() (world.Persona, error) {
	cs, err := r.sheet()
	return world.Persona{Key: ident.PersonaKey(r.id), WorldKey: ident.WorldKey(r.world), CardSheet: cs}, err
}

const (
	charSelect = "SELECT world_key,id," + cardCols + " FROM characters"
	persSelect = "SELECT world_key,persona_key," + cardCols + " FROM personas"
)

func storedChar(ctx context.Context, q queryer, wk ident.WorldKey, id ident.CharacterID) (world.Character, bool, error) {
	var r cardRow
	err := q.QueryRowContext(ctx, charSelect+" WHERE world_key=? AND id=?", wk, id).Scan(r.dests()...)
	if errors.Is(err, sql.ErrNoRows) {
		return world.Character{}, false, nil
	}
	if err != nil {
		return world.Character{}, false, err
	}
	ch, err := r.character()
	return ch, err == nil, err
}

func storedPersona(ctx context.Context, q queryer, key ident.PersonaKey) (world.Persona, bool, error) {
	var r cardRow
	err := q.QueryRowContext(ctx, persSelect+" WHERE persona_key=?", key).Scan(r.dests()...)
	if errors.Is(err, sql.ErrNoRows) {
		return world.Persona{}, false, nil
	}
	if err != nil {
		return world.Persona{}, false, err
	}
	p, err := r.persona()
	return p, err == nil, err
}

// The caller checks the World's visibility before calling.
func (c *catalogStore) charactersQ(ctx context.Context, q queryer, wk ident.WorldKey) ([]world.Character, error) {
	tomb, err := tombSet(ctx, q, "character", string(wk))
	if err != nil {
		return nil, err
	}
	byID := map[ident.CharacterID]world.Character{}
	for id, ch := range c.chars[wk] {
		if !tomb[string(id)] {
			byID[id] = ch.Clone()
		}
	}
	err = eachRow(ctx, q, charSelect+" WHERE world_key=?", []any{wk}, func(rows *sql.Rows) error {
		var r cardRow
		if err := rows.Scan(r.dests()...); err != nil {
			return err
		}
		ch, err := r.character()
		if err != nil {
			return err
		}
		byID[ch.ID] = ch
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]world.Character, 0, len(byID))
	for _, ch := range byID {
		out = append(out, ch)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (c *catalogStore) Characters(ctx context.Context, wk ident.WorldKey) ([]world.Character, error) {
	return view(ctx, c.db, func(q queryer) ([]world.Character, error) {
		vis, err := c.worldVisible(ctx, q, wk)
		if err != nil {
			return nil, wrapRead(failure.RecordWorld, err)
		}
		if !vis {
			return nil, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
		}
		out, err := c.charactersQ(ctx, q, wk)
		return out, wrapRead(failure.RecordCharacter, err)
	})
}

func (c *catalogStore) Character(ctx context.Context, wk ident.WorldKey, id ident.CharacterID) (world.Character, error) {
	return view(ctx, c.db, func(q queryer) (world.Character, error) {
		ch, ok, err := storedChar(ctx, q, wk, id)
		if err != nil {
			return world.Character{}, wrapRead(failure.RecordCharacter, err)
		}
		if ok {
			return ch, nil
		}
		if sc, has := c.chars[wk][id]; has {
			t, err := tombed(ctx, q, "character", string(wk), string(id))
			if err != nil {
				return world.Character{}, wrapRead(failure.RecordCharacter, err)
			}
			if !t {
				return sc.Clone(), nil
			}
		}
		return world.Character{}, &ports.ReadError{Record: failure.RecordCharacter, Err: errtext.ErrNotFound}
	})
}

// freeKey refuses the key of a deleted shipped card. A revert brings that card back, so it frees the
// key instead.
func freeKey(ctx context.Context, q queryer, revert bool, kind, scope, id string) (reserved bool, err error) {
	if !revert {
		return tombed(ctx, q, kind, scope, id)
	}
	_, err = q.ExecContext(ctx, "DELETE FROM tombstones WHERE kind=? AND scope=? AND id=?", kind, scope, id)
	return false, err
}

func putCharacter(ctx context.Context, q queryer, ch world.Character, revert bool) error {
	if ch.ID == "" {
		return bad("character needs an id")
	}
	if t, err := freeKey(ctx, q, revert, "character", string(ch.WorldKey), string(ch.ID)); err != nil {
		return err
	} else if t {
		return fmt.Errorf("%w: character %q in world %q", errtext.ErrKeyReserved, ch.ID, ch.WorldKey)
	}
	row, err := newCardRow(string(ch.WorldKey), string(ch.ID), ch.CardSheet)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, "INSERT OR REPLACE INTO characters(world_key,id,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
		row.args()...)
	return err
}

func (c *catalogStore) removeCharacter(ctx context.Context, q queryer, wk ident.WorldKey, id ident.CharacterID) error {
	if _, err := q.ExecContext(ctx, "DELETE FROM characters WHERE world_key=? AND id=?", wk, id); err != nil {
		return err
	}
	if _, shipped := c.chars[wk][id]; shipped {
		return addTomb(ctx, q, "character", string(wk), string(id))
	}
	return nil
}

func (c *catalogStore) personaQ(ctx context.Context, q queryer, key ident.PersonaKey) (world.Persona, error) {
	return resolve(ctx, q, failure.RecordPersona, "persona", key, c.personas, storedPersona)
}

func (c *catalogStore) Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	return view(ctx, c.db, func(q queryer) (world.Persona, error) { return c.personaQ(ctx, q, key) })
}

func (c *catalogStore) personasQ(ctx context.Context, q queryer) ([]world.Persona, error) {
	tomb, err := tombSet(ctx, q, "persona", "")
	if err != nil {
		return nil, err
	}
	byKey := map[ident.PersonaKey]world.Persona{}
	for k, p := range c.personas {
		if !tomb[string(k)] {
			byKey[k] = p.Clone()
		}
	}
	err = eachRow(ctx, q, persSelect, nil, func(rows *sql.Rows) error {
		var r cardRow
		if err := rows.Scan(r.dests()...); err != nil {
			return err
		}
		p, err := r.persona()
		if err != nil {
			return err
		}
		byKey[p.Key] = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	list := make([]world.Persona, 0, len(byKey))
	for _, p := range byKey {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
	return list, nil
}

func (c *catalogStore) Personas(ctx context.Context) ([]world.Persona, error) {
	out, err := view(ctx, c.db, func(q queryer) ([]world.Persona, error) {
		return c.personasQ(ctx, q)
	})
	return out, wrapRead(failure.RecordPersona, err)
}

func putPersona(ctx context.Context, q queryer, p world.Persona) error {
	row, err := newCardRow(string(p.WorldKey), string(p.Key), p.CardSheet)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, "INSERT OR REPLACE INTO personas(world_key,persona_key,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
		row.args()...)
	return err
}

func (c *catalogStore) putWorldPersona(ctx context.Context, q queryer, p world.Persona, revert bool) error {
	if p.Key == "" {
		return bad("persona key is empty")
	}
	if t, err := freeKey(ctx, q, revert, "persona", "", string(p.Key)); err != nil {
		return err
	} else if t {
		return fmt.Errorf("%w: persona %q", errtext.ErrKeyReserved, p.Key)
	}
	old, err := c.personaQ(ctx, q, p.Key)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return err
	}
	if err == nil && old.WorldKey != p.WorldKey {
		return fmt.Errorf("%w: A Persona with key '%s' already exists", errtext.ErrDuplicateName, p.Key)
	}
	return putPersona(ctx, q, p)
}

// removePersona refuses a Persona that a Game uses.
func (c *catalogStore) removePersona(ctx context.Context, q queryer, key ident.PersonaKey) error {
	if used, err := exists(ctx, q, "SELECT 1 FROM games WHERE persona_key=?", key); err != nil {
		return err
	} else if used {
		return fmt.Errorf("%w: persona %q has games", errtext.ErrInUse, key)
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM personas WHERE persona_key=?", key); err != nil {
		return err
	}
	if _, shipped := c.personas[key]; shipped {
		return addTomb(ctx, q, "persona", "", string(key))
	}
	return nil
}

func (c *catalogStore) SavePersona(ctx context.Context, p world.Persona) error {
	if p.Key == "" {
		return bad("persona key is empty")
	}
	if !p.IsFree() {
		return bad("a World Persona is written with its World")
	}
	return c.db.writeStory(ctx, func(q queryer) error {
		if t, err := tombed(ctx, q, "persona", "", string(p.Key)); err != nil {
			return err
		} else if t {
			return fmt.Errorf("%w: persona %q", errtext.ErrKeyReserved, p.Key)
		}
		var had []string
		visible, err := c.personaQ(ctx, q, p.Key)
		if err != nil && !errors.Is(err, errtext.ErrNotFound) {
			return err
		}
		if err == nil {
			if !visible.IsFree() {
				return fmt.Errorf("%w: A Persona with key '%s' already exists", errtext.ErrDuplicateName, p.Key)
			}
			had = visible.UploadedImageRefs()
		}
		if err := checkImageRefs(ctx, q, world.MissingRefs(had, p.UploadedImageRefs())); err != nil {
			return err
		}
		old, stored, err := storedPersona(ctx, q, p.Key)
		if err != nil {
			return err
		}
		if err := putPersona(ctx, q, p); err != nil {
			return err
		}
		if stored {
			return gcImages(ctx, q, old.UploadedImageRefs())
		}
		return nil
	})
}

func (c *catalogStore) DeletePersona(ctx context.Context, key ident.PersonaKey) error {
	return c.db.write(ctx, func(q queryer) error {
		old, had, err := storedPersona(ctx, q, key)
		if err != nil {
			return err
		}
		visible, err := c.personaQ(ctx, q, key)
		if errors.Is(err, errtext.ErrNotFound) {
			return fmt.Errorf("%w: persona %q", errtext.ErrNotFound, key)
		}
		if err != nil {
			return err
		}
		if !visible.IsFree() {
			return bad("a World Persona is deleted with an edit of its World")
		}
		if err := c.removePersona(ctx, q, key); err != nil {
			return err
		}
		if had {
			return gcImages(ctx, q, old.UploadedImageRefs())
		}
		return nil
	})
}
