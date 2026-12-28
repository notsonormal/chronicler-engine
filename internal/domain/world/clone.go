package world

import (
	"maps"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// The Clone methods return a copy that shares nothing with the original. A nil list or map becomes
// an empty one, as it is when a store reads it back. Each copies the whole struct first, so only a
// field that holds a list, a map or a pointer needs a line of its own.

func cloneList[T any](in []T) []T { return append(make([]T, 0, len(in)), in...) }

func cloneEach[T interface{ Clone() T }](in []T) []T {
	out := make([]T, len(in))
	for i, item := range in {
		out[i] = item.Clone()
	}
	return out
}

func clonePtr[T any](in *T) *T {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

// Clone copies w with everything it holds. Characters that are not loaded stay nil.
func (w World) Clone() World {
	w.WorldMeta = w.WorldMeta.Clone()
	if w.Characters != nil {
		w.Characters = cloneEach(w.Characters)
	}
	w.Triggers = cloneEach(w.Triggers)
	w.Lorebook = w.Lorebook.Clone()
	w.Objectives = cloneEach(w.Objectives)
	return w
}

// Clone copies m with its Scenarios and its Map.
func (m WorldMeta) Clone() WorldMeta {
	m.GlobalRules = cloneList(m.GlobalRules)
	m.Scenarios = cloneEach(m.Scenarios)
	m.Map = m.Map.Clone()
	return m
}

// Clone copies s.
func (s Scenario) Clone() Scenario {
	s.Characters = cloneList(s.Characters)
	s.FiredTriggers = cloneList(s.FiredTriggers)
	s.Objectives = cloneList(s.Objectives)
	return s
}

// Clone copies m with its Regions and Rooms.
func (m Map) Clone() Map {
	m.Regions = cloneEach(m.Regions)
	return m
}

// Clone copies r with its Rooms.
func (r Region) Clone() Region {
	r.Rooms = cloneEach(r.Rooms)
	return r
}

// Clone copies r.
func (r Room) Clone() Room {
	exits := make(map[string]ident.RoomID, len(r.Exits))
	maps.Copy(exits, r.Exits)
	r.Exits = exits
	r.Items = cloneList(r.Items)
	return r
}

// Clone copies t.
func (t Trigger) Clone() Trigger {
	t.Requirement = clonePtr(t.Requirement)
	t.Narration = clonePtr(t.Narration)
	t.Loads.Characters = cloneList(t.Loads.Characters)
	t.Loads.Lore = cloneList(t.Loads.Lore)
	t.After = clonePtr(t.After)
	t.Every = clonePtr(t.Every)
	return t
}

// Clone copies o.
func (o Objective) Clone() Objective {
	o.Needs = cloneList(o.Needs)
	o.Material = cloneList(o.Material)
	return o
}

// Clone copies l with its entries and its rules for Characters.
func (l Lorebook) Clone() Lorebook {
	l.CharacterModes = cloneEach(l.CharacterModes)
	l.Entries = cloneEach(l.Entries)
	return l
}

// Clone copies r.
func (r CharacterLoadRule) Clone() CharacterLoadRule {
	r.Keys = cloneList(r.Keys)
	return r
}

// Clone copies e.
func (e LoreEntry) Clone() LoreEntry {
	e.Keys = cloneList(e.Keys)
	return e
}

// Clone copies c.
func (c CardSheet) Clone() CardSheet {
	c.Inventory = cloneList(c.Inventory)
	c.Relationships = cloneList(c.Relationships)
	return c
}

// Clone copies c with its card.
func (c Character) Clone() Character {
	c.CardSheet = c.CardSheet.Clone()
	return c
}

// Clone copies p with its card.
func (p Persona) Clone() Persona {
	p.CardSheet = p.CardSheet.Clone()
	return p
}
