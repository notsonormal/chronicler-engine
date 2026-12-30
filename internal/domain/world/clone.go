package world

import (
	"maps"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// A nil slice or map becomes an empty one, as when a store reads it back.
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

// Characters that are not loaded stay nil.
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

func (m WorldMeta) Clone() WorldMeta {
	m.Scenarios = cloneEach(m.Scenarios)
	m.Map = m.Map.Clone()
	return m
}

func (s Scenario) Clone() Scenario {
	s.Characters = cloneList(s.Characters)
	s.FiredTriggers = cloneList(s.FiredTriggers)
	s.Objectives = cloneList(s.Objectives)
	return s
}

func (m Map) Clone() Map {
	m.Regions = cloneEach(m.Regions)
	return m
}

func (r Region) Clone() Region {
	r.Rooms = cloneEach(r.Rooms)
	directions := make(map[ident.RegionID]string, len(r.TravelDirections))
	maps.Copy(directions, r.TravelDirections)
	r.TravelDirections = directions
	return r
}

func (r Room) Clone() Room {
	exits := make(map[string]ident.RoomID, len(r.Exits))
	maps.Copy(exits, r.Exits)
	r.Exits = exits
	r.Items = cloneList(r.Items)
	return r
}

func (t Trigger) Clone() Trigger {
	t.Requirement = clonePtr(t.Requirement)
	t.Narration = clonePtr(t.Narration)
	t.Loads.Characters = cloneList(t.Loads.Characters)
	t.Loads.Lore = cloneList(t.Loads.Lore)
	t.After = clonePtr(t.After)
	t.Every = clonePtr(t.Every)
	return t
}

func (o Objective) Clone() Objective {
	o.Shows = cloneList(o.Shows)
	o.Needs = cloneList(o.Needs)
	o.Material = cloneList(o.Material)
	return o
}

func (l Lorebook) Clone() Lorebook {
	l.CharacterModes = cloneEach(l.CharacterModes)
	l.Entries = cloneEach(l.Entries)
	return l
}

func (r CharacterLoadRule) Clone() CharacterLoadRule {
	r.Keys = cloneList(r.Keys)
	return r
}

func (e LoreEntry) Clone() LoreEntry {
	e.Keys = cloneList(e.Keys)
	return e
}

func (c CardSheet) Clone() CardSheet {
	c.Inventory = cloneList(c.Inventory)
	c.Relationships = cloneList(c.Relationships)
	return c
}

func (c Character) Clone() Character {
	c.CardSheet = c.CardSheet.Clone()
	return c
}

func (p Persona) Clone() Persona {
	p.CardSheet = p.CardSheet.Clone()
	return p
}
