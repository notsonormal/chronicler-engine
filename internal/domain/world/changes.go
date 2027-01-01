package world

import (
	"cmp"
	"maps"
	"reflect"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// PartKind is a kind of part of a World, in the order in which the editor lists them.
type PartKind int

const (
	PartSettings PartKind = iota
	PartScenario
	PartObjective
	PartTrigger
	PartRegion
	PartRoom
	PartCharacter
	PartPersona
	PartLoreEntry
)

// PartRef names one part of a World. The World settings have no key.
type PartRef struct {
	Kind PartKind
	Key  string
}

// PartAction is what a change did to a part.
type PartAction int

const (
	PartChanged PartAction = iota
	PartAdded
	PartRemoved
)

// PartChange is one part that differs between two states of a World. Name is the name that the part
// has after the change, or had before it when it is gone.
type PartChange struct {
	PartRef
	Name   string
	Action PartAction
}

// ChangedParts compares two states of a World part by part, so that no edit has to describe itself.
// The parts are listed in the order of their kinds.
func ChangedParts(before, after Contents) []PartChange {
	var out []PartChange
	if !reflect.DeepEqual(settingsOf(before.World), settingsOf(after.World)) {
		out = append(out, PartChange{PartRef: PartRef{Kind: PartSettings}, Name: after.World.Name})
	}
	was, now := partsOf(before), partsOf(after)
	for _, ref := range slices.SortedFunc(maps.Keys(mergedRefs(was, now)), comparePartRefs) {
		old, had := was[ref]
		cur, has := now[ref]
		switch {
		case !had:
			out = append(out, PartChange{PartRef: ref, Name: cur.name, Action: PartAdded})
		case !has:
			out = append(out, PartChange{PartRef: ref, Name: old.name, Action: PartRemoved})
		case !reflect.DeepEqual(old.value, cur.value):
			out = append(out, PartChange{PartRef: ref, Name: cur.name, Action: PartChanged})
		}
	}
	return out
}

// settingsOf is the World without its parts, as the page of the World settings holds it. The
// default starting scenario follows the scenarios, so it is not a setting of its own.
func settingsOf(w World) WorldMeta {
	m := detailsOf(w)
	m.DefaultScenarioID = ""
	return m
}

type part struct {
	name  string
	value any
}

// characterPart is a Character with her loading mode and key words, which the Lorebook holds.
type characterPart struct {
	Sheet CardSheet
	Rule  CharacterLoadRule
}

// partsOf gives each part of the World with what it holds, as clones, so that a nil list and an
// empty one are the same.
func partsOf(c Contents) map[PartRef]part {
	c = c.Clone()
	w := c.World
	out := map[PartRef]part{}
	for _, s := range w.Scenarios {
		out[PartRef{PartScenario, string(s.ID)}] = part{s.Name, s}
	}
	for _, o := range w.Objectives {
		out[PartRef{PartObjective, string(o.Key)}] = part{o.DisplayName(), o}
	}
	for _, t := range w.Triggers {
		out[PartRef{PartTrigger, string(t.Key)}] = part{t.DisplayName(), t}
	}
	for _, region := range w.Map.Regions {
		for _, room := range region.Rooms {
			room.RegionID = region.ID
			out[PartRef{PartRoom, string(room.ID)}] = part{room.Name, room}
		}
		region.Rooms = nil
		out[PartRef{PartRegion, string(region.ID)}] = part{region.Name, region}
	}
	rules := map[ident.CharacterID]CharacterLoadRule{}
	for _, rule := range w.Lorebook.CharacterModes {
		rules[rule.CharacterID] = rule
	}
	for id, sheet := range c.Characters {
		out[PartRef{PartCharacter, string(id)}] = part{sheet.Name, characterPart{sheet, rules[id]}}
	}
	for key, sheet := range c.Personas {
		out[PartRef{PartPersona, string(key)}] = part{sheet.Name, sheet}
	}
	for _, e := range w.Lorebook.Entries {
		out[PartRef{PartLoreEntry, string(e.Key)}] = part{e.DisplayName(), e}
	}
	return out
}

func mergedRefs(a, b map[PartRef]part) map[PartRef]bool {
	out := map[PartRef]bool{}
	for ref := range a {
		out[ref] = true
	}
	for ref := range b {
		out[ref] = true
	}
	return out
}

func comparePartRefs(a, b PartRef) int {
	return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Key, b.Key))
}
