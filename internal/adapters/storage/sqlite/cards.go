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

// cardRow is the private stored form of a Character or Persona card (world, id, then the card columns).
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

// charactersQ lists the visible Characters of a World (caller has checked the World) by ID.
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

// Characters lists the visible Characters of a visible World.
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

// Character returns one visible Character.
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

// SaveCharacter stores a user copy of a Character.
func (c *catalogStore) SaveCharacter(ctx context.Context, ch world.Character) error {
	if ch.WorldKey == "" || ch.ID == "" {
		return bad("character needs a world key and an id")
	}
	row, err := newCardRow(string(ch.WorldKey), string(ch.ID), ch.CardSheet)
	if err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if err := c.requireWorld(ctx, q, ch.WorldKey); err != nil {
			return false, err
		}
		if t, err := tombed(ctx, q, "character", string(ch.WorldKey), string(ch.ID)); err != nil {
			return false, err
		} else if t {
			return false, fmt.Errorf("%w: character %q in world %q", errtext.ErrKeyReserved, ch.ID, ch.WorldKey)
		}
		if err := checkImages(ctx, q, ch.CardSheet); err != nil {
			return false, err
		}
		old, had, err := storedChar(ctx, q, ch.WorldKey, ch.ID)
		if err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "INSERT OR REPLACE INTO characters(world_key,id,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			row.args()...); err != nil {
			return false, err
		}
		if had {
			if err := gcImages(ctx, q, cardRefs(old.CardSheet)); err != nil {
				return false, err
			}
		}
		return true, nil
	})
}

// DeleteCharacter removes a Character, tombstoning it if it is shipped.
func (c *catalogStore) DeleteCharacter(ctx context.Context, wk ident.WorldKey, id ident.CharacterID) error {
	return c.db.write(ctx, func(q queryer) (bool, error) {
		old, had, err := storedChar(ctx, q, wk, id)
		if err != nil {
			return false, err
		}
		_, shipped := c.chars[wk][id]
		visible := had
		if !visible && shipped {
			t, err := tombed(ctx, q, "character", string(wk), string(id))
			if err != nil {
				return false, err
			}
			visible = !t
		}
		if !visible {
			return false, fmt.Errorf("%w: character %q in world %q", errtext.ErrNotFound, id, wk)
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM characters WHERE world_key=? AND id=?", wk, id); err != nil {
			return false, err
		}
		if shipped {
			if err := addTomb(ctx, q, "character", string(wk), string(id)); err != nil {
				return false, err
			}
		}
		if had {
			if err := gcImages(ctx, q, cardRefs(old.CardSheet)); err != nil {
				return false, err
			}
		}
		return true, nil
	})
}

func (c *catalogStore) personaQ(ctx context.Context, q queryer, key ident.PersonaKey) (world.Persona, error) {
	return resolve(ctx, q, failure.RecordPersona, "persona", key, c.personas, storedPersona)
}

// Persona returns one visible Persona.
func (c *catalogStore) Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	return view(ctx, c.db, func(q queryer) (world.Persona, error) { return c.personaQ(ctx, q, key) })
}

// Personas lists visible Personas ordered by Key.
func (c *catalogStore) Personas(ctx context.Context) ([]world.Persona, error) {
	out, err := view(ctx, c.db, func(q queryer) ([]world.Persona, error) {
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
	})
	return out, wrapRead(failure.RecordPersona, err)
}

// SavePersona stores a user copy of a Persona.
func (c *catalogStore) SavePersona(ctx context.Context, p world.Persona) error {
	if p.Key == "" {
		return bad("persona key is empty")
	}
	row, err := newCardRow(string(p.WorldKey), string(p.Key), p.CardSheet)
	if err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if p.WorldKey != "" {
			if err := c.requireWorld(ctx, q, p.WorldKey); err != nil {
				return false, err
			}
		}
		if t, err := tombed(ctx, q, "persona", "", string(p.Key)); err != nil {
			return false, err
		} else if t {
			return false, fmt.Errorf("%w: persona %q", errtext.ErrKeyReserved, p.Key)
		}
		if err := checkImages(ctx, q, p.CardSheet); err != nil {
			return false, err
		}
		old, had, err := storedPersona(ctx, q, p.Key)
		if err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "INSERT OR REPLACE INTO personas(world_key,persona_key,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			row.args()...); err != nil {
			return false, err
		}
		if had {
			if err := gcImages(ctx, q, cardRefs(old.CardSheet)); err != nil {
				return false, err
			}
		}
		return true, nil
	})
}

// DeletePersona removes a Persona, tombstoning it if it is shipped.
func (c *catalogStore) DeletePersona(ctx context.Context, key ident.PersonaKey) error {
	return c.db.write(ctx, func(q queryer) (bool, error) {
		if used, err := exists(ctx, q, "SELECT 1 FROM games WHERE persona_key=?", key); err != nil {
			return false, err
		} else if used {
			return false, fmt.Errorf("%w: persona %q has games", errtext.ErrInUse, key)
		}
		old, had, err := storedPersona(ctx, q, key)
		if err != nil {
			return false, err
		}
		_, shipped := c.personas[key]
		visible := had
		if !visible && shipped {
			t, err := tombed(ctx, q, "persona", "", string(key))
			if err != nil {
				return false, err
			}
			visible = !t
		}
		if !visible {
			return false, fmt.Errorf("%w: persona %q", errtext.ErrNotFound, key)
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM personas WHERE persona_key=?", key); err != nil {
			return false, err
		}
		if shipped {
			if err := addTomb(ctx, q, "persona", "", string(key)); err != nil {
				return false, err
			}
		}
		if had {
			if err := gcImages(ctx, q, cardRefs(old.CardSheet)); err != nil {
				return false, err
			}
		}
		return true, nil
	})
}
