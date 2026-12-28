package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// catalogStore serves World, Character, Persona, preset, Settings and image operations.
type catalogStore struct {
	db       *database
	worlds   map[ident.WorldKey]world.World
	chars    map[ident.WorldKey]map[ident.CharacterID]world.Character
	personas map[ident.PersonaKey]world.Persona
	presets  map[ident.PresetID]preset.Preset
}

// newCatalogStore builds a catalogStore over deep copies of the shipped data, which are never mutated afterwards.
func newCatalogStore(db *database, shipped ports.Shipped) *catalogStore {
	c := &catalogStore{
		db:       db,
		worlds:   map[ident.WorldKey]world.World{},
		chars:    map[ident.WorldKey]map[ident.CharacterID]world.Character{},
		personas: map[ident.PersonaKey]world.Persona{},
		presets:  map[ident.PresetID]preset.Preset{},
	}
	for _, w := range shipped.Worlds {
		c.worlds[w.Key] = w.Clone()
	}
	for _, ch := range shipped.Characters {
		m := c.chars[ch.WorldKey]
		if m == nil {
			m = map[ident.CharacterID]world.Character{}
			c.chars[ch.WorldKey] = m
		}
		m[ch.ID] = ch.Clone()
	}
	for _, p := range shipped.Personas {
		c.personas[p.Key] = p.Clone()
	}
	for _, p := range shipped.Presets {
		p = p.Clone()
		p.IsDefault = true
		c.presets[p.ID] = p
	}
	return c
}

// seed stores the boot Settings without calling OnCommit.
func (c *catalogStore) seed(ctx context.Context, s settings.Settings) error {
	return c.db.writeSilent(ctx, func(q queryer) error { return putSettings(ctx, q, s) })
}

func wrapRead(rec failure.Record, err error) error {
	if err == nil {
		return nil
	}
	var re *ports.ReadError
	if errors.As(err, &re) {
		return err
	}
	return &ports.ReadError{Record: rec, Err: err}
}

func tombed(ctx context.Context, q queryer, kind, scope, id string) (bool, error) {
	return exists(ctx, q, "SELECT 1 FROM tombstones WHERE kind=? AND scope=? AND id=?", kind, scope, id)
}

func addTomb(ctx context.Context, q queryer, kind, scope, id string) error {
	_, err := q.ExecContext(ctx, "INSERT OR IGNORE INTO tombstones(kind,scope,id) VALUES(?,?,?)", kind, scope, id)
	return err
}

func tombSet(ctx context.Context, q queryer, kind, scope string) (map[string]bool, error) {
	set := map[string]bool{}
	err := eachRow(ctx, q, "SELECT id FROM tombstones WHERE kind=? AND scope=?", []any{kind, scope}, func(r *sql.Rows) error {
		var id string
		if err := r.Scan(&id); err != nil {
			return err
		}
		set[id] = true
		return nil
	})
	return set, err
}
