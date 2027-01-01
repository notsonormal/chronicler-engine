package catalogue_test

import (
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"

	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type charRefKey struct {
	world ident.WorldKey
	id    ident.CharacterID
}

type rapidModel struct {
	shippedWorlds   map[ident.WorldKey]world.World
	shippedChars    map[charRefKey]world.Character
	shippedPersonas map[ident.PersonaKey]world.Persona

	worlds       map[ident.WorldKey]world.World
	worldTombs   map[ident.WorldKey]bool
	chars        map[charRefKey]world.Character
	charTombs    map[charRefKey]bool
	personas     map[ident.PersonaKey]world.Persona
	personaTombs map[ident.PersonaKey]bool
	games        map[ident.GameID]story.Game
	nextGameSeq  int
	nextUserSeq  int
}

func rapidShippedSeed() ports.Shipped {
	return ports.Shipped{
		Worlds: []world.World{
			{
				WorldMeta: world.WorldMeta{
					Key:               "keep",
					Name:              "Alpha Keep",
					Description:       "Shipped keep.",
					NarratorMode:      world.ModeNovel,
					Perspective:       world.PerspectiveThird,
					Tense:             world.TensePast,
					DefaultScenarioID: "gate",
					Scenarios:         []world.Scenario{{ID: "gate", Name: "Gate", StartingRoomID: "gate_room"}},
					Map: world.Map{
						ID:   "keep_map",
						Name: "Keep",
						Regions: []world.Region{{
							ID:    "outer",
							Name:  "Outer",
							Rooms: []world.Room{{ID: "gate_room", Name: "Gate"}},
						}},
					},
				},
				Triggers: []world.Trigger{
					{
						Key:         "bell",
						CharacterID: "aria",
						Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
						Narration:   &world.TriggerNarration{Name: "Bell", Direction: "Ring the bell."},
						RegionID:    "outer",
						Loads:       world.TriggerLoads{Lore: []ident.LoreKey{"l1"}},
						Objective:   "o1",
						After:       intPtr(2),
					},
					{
						Key:         "watch",
						CharacterID: "bram",
						Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
						Narration:   &world.TriggerNarration{Name: "Watch", Direction: "Stand watch."},
						RoomID:      "gate_room",
						Repeat:      true,
					},
				},
				Lorebook:   world.Lorebook{Entries: []world.LoreEntry{{Key: "l1", Name: "Bell Lore", Text: "Old bronze."}}},
				Objectives: []world.Objective{{Key: "o1", Direction: "Enter the keep"}},
			},
			{
				WorldMeta: world.WorldMeta{
					Key:          "harbor",
					Name:         "Mist Harbor",
					Description:  "Shipped harbor.",
					NarratorMode: world.ModeInteractiveFiction,
					Perspective:  world.PerspectiveSecond,
					Tense:        world.TensePresent,
					Map: world.Map{
						ID:   "harbor_map",
						Name: "Harbor",
						Regions: []world.Region{{
							ID:    "docks",
							Name:  "Docks",
							Rooms: []world.Room{{ID: "pier", Name: "Pier"}},
						}},
					},
				},
				Triggers: []world.Trigger{
					{
						Key:         "fog",
						CharacterID: "aria",
						Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 1},
						Narration:   &world.TriggerNarration{Name: "Fog", Direction: "Fog rolls in."},
					},
				},
			},
		},
		Characters: []world.Character{
			{
				WorldKey: "keep",
				ID:       "aria",
				CardSheet: world.CardSheet{
					Name:          "Aria",
					Description:   "Warden.",
					Relationships: []world.Relationship{{With: "bram", Static: "Partner"}},
				},
			},
			{
				WorldKey:  "keep",
				ID:        "bram",
				CardSheet: world.CardSheet{Name: "Bram"},
			},
			{
				WorldKey:  "harbor",
				ID:        "aria",
				CardSheet: world.CardSheet{Name: "Harbor Aria"},
			},
		},
		Personas: []world.Persona{
			{Key: "knight", WorldKey: "keep", CardSheet: world.CardSheet{Name: "Knight"}},
			{Key: "sailor", WorldKey: "harbor", CardSheet: world.CardSheet{Name: "Sailor"}},
			{Key: "drifter", CardSheet: world.CardSheet{Name: "Drifter"}},
		},
	}
}

func intPtr(v int) *int { return &v }

func newRapidModel(seed ports.Shipped) *rapidModel {
	m := &rapidModel{
		shippedWorlds:   make(map[ident.WorldKey]world.World),
		shippedChars:    make(map[charRefKey]world.Character),
		shippedPersonas: make(map[ident.PersonaKey]world.Persona),
		worlds:          make(map[ident.WorldKey]world.World),
		worldTombs:      make(map[ident.WorldKey]bool),
		chars:           make(map[charRefKey]world.Character),
		charTombs:       make(map[charRefKey]bool),
		personas:        make(map[ident.PersonaKey]world.Persona),
		personaTombs:    make(map[ident.PersonaKey]bool),
		games:           make(map[ident.GameID]story.Game),
	}
	for _, w := range seed.Worlds {
		cp := w.Clone()
		m.shippedWorlds[w.Key] = cp.Clone()
		m.worlds[w.Key] = cp
	}
	for _, c := range seed.Characters {
		cp := c.Clone()
		ck := charRefKey{c.WorldKey, c.ID}
		m.shippedChars[ck] = cp.Clone()
		m.chars[ck] = cp
	}
	for _, p := range seed.Personas {
		cp := p.Clone()
		m.shippedPersonas[p.Key] = cp.Clone()
		m.personas[p.Key] = cp
	}
	return m
}

func (m *rapidModel) worldHasGames(wk ident.WorldKey) bool {
	for _, g := range m.games {
		if g.WorldKey == wk {
			return true
		}
	}
	return false
}

func (m *rapidModel) personaHasGames(pk ident.PersonaKey) bool {
	for _, g := range m.games {
		if g.PersonaKey == pk {
			return true
		}
	}
	return false
}

func (m *rapidModel) nextTag(rt *rapid.T) string {
	m.nextUserSeq++
	return strconv.Itoa(m.nextUserSeq) + "_" + strconv.Itoa(rapid.IntRange(1, 99).Draw(rt, "randTag"))
}

func (m *rapidModel) pickWorldKey(rt *rapid.T) ident.WorldKey {
	pool := []ident.WorldKey{"keep", "harbor", "custom_w1", "custom_w2"}
	for wk := range m.worlds {
		if !slices.Contains(pool, wk) {
			pool = append(pool, wk)
		}
	}
	slices.Sort(pool)
	return rapid.SampledFrom(pool).Draw(rt, "worldKey")
}

func (m *rapidModel) pickCharID(rt *rapid.T) ident.CharacterID {
	pool := []ident.CharacterID{"aria", "bram", "custom_c1", "custom_c2"}
	for ck := range m.chars {
		if !slices.Contains(pool, ck.id) {
			pool = append(pool, ck.id)
		}
	}
	slices.Sort(pool)
	return rapid.SampledFrom(pool).Draw(rt, "charID")
}

func (m *rapidModel) pickPersonaKey(rt *rapid.T) ident.PersonaKey {
	pool := []ident.PersonaKey{"knight", "sailor", "drifter", "custom_p1", "custom_p2"}
	for pk := range m.personas {
		if !slices.Contains(pool, pk) {
			pool = append(pool, pk)
		}
	}
	slices.Sort(pool)
	return rapid.SampledFrom(pool).Draw(rt, "personaKey")
}

func (m *rapidModel) assertInvariants(
	ctx context.Context,
	t *rapid.T,
	store ports.Store,
) {
	gotWorlds, err := store.Worlds(ctx)
	if err != nil {
		t.Fatalf("Worlds: %v", err)
	}
	var wantWorlds []world.World
	for _, w := range m.worlds {
		wantWorlds = append(wantWorlds, w)
	}
	sort.Slice(wantWorlds, func(i, j int) bool { return wantWorlds[i].Key < wantWorlds[j].Key })
	if len(gotWorlds) != len(wantWorlds) {
		t.Fatalf("world count = %d, want %d", len(gotWorlds), len(wantWorlds))
	}
	for i := range gotWorlds {
		if gotWorlds[i].Key != wantWorlds[i].Key ||
			gotWorlds[i].Name != wantWorlds[i].Name ||
			gotWorlds[i].Description != wantWorlds[i].Description ||
			len(gotWorlds[i].Triggers) != len(wantWorlds[i].Triggers) ||
			!lorebookEqual(gotWorlds[i].Lorebook, wantWorlds[i].Lorebook) ||
			!slices.EqualFunc(gotWorlds[i].Objectives, wantWorlds[i].Objectives, objectiveEqual) {
			t.Fatalf("world[%d] mismatch:\ngot:  %+v\nwant: %+v", i, gotWorlds[i], wantWorlds[i])
		}
		gotTr := gotWorlds[i].Triggers
		for ti := range gotTr {
			if !triggerEqual(gotTr[ti], wantWorlds[i].Triggers[ti]) {
				t.Fatalf("world %q trigger[%d] mismatch:\ngot:  %+v\nwant: %+v", gotWorlds[i].Key, ti, gotTr[ti], wantWorlds[i].Triggers[ti])
			}
		}

		gotChars, err := store.Characters(ctx, gotWorlds[i].Key)
		if err != nil {
			t.Fatalf("store.Characters(%q): %v", gotWorlds[i].Key, err)
		}
		var wantChars []world.Character
		for ck, c := range m.chars {
			if ck.world == gotWorlds[i].Key {
				wantChars = append(wantChars, c)
			}
		}
		sort.Slice(wantChars, func(a, b int) bool { return wantChars[a].ID < wantChars[b].ID })
		if len(gotChars) != len(wantChars) {
			t.Fatalf("world %q char count = %d, want %d", gotWorlds[i].Key, len(gotChars), len(wantChars))
		}
		for ci := range gotChars {
			if gotChars[ci].ID != wantChars[ci].ID || gotChars[ci].Name != wantChars[ci].Name || gotChars[ci].Description != wantChars[ci].Description {
				t.Fatalf("world %q char[%d] mismatch:\ngot:  %+v\nwant: %+v", gotWorlds[i].Key, ci, gotChars[ci], wantChars[ci])
			}
		}
	}

	gotPersonas, err := store.Personas(ctx)
	if err != nil {
		t.Fatalf("Personas: %v", err)
	}
	var wantPersonas []world.Persona
	for _, p := range m.personas {
		wantPersonas = append(wantPersonas, p)
	}
	sort.Slice(wantPersonas, func(i, j int) bool { return wantPersonas[i].Key < wantPersonas[j].Key })
	if len(gotPersonas) != len(wantPersonas) {
		t.Fatalf("persona count = %d, want %d", len(gotPersonas), len(wantPersonas))
	}
	for i := range gotPersonas {
		if gotPersonas[i].Key != wantPersonas[i].Key ||
			gotPersonas[i].WorldKey != wantPersonas[i].WorldKey ||
			gotPersonas[i].Name != wantPersonas[i].Name ||
			gotPersonas[i].Description != wantPersonas[i].Description {
			t.Fatalf("persona[%d] mismatch:\ngot:  %+v\nwant: %+v", i, gotPersonas[i], wantPersonas[i])
		}
	}
}

func lorebookEqual(a, b world.Lorebook) bool {
	return slices.EqualFunc(a.CharacterModes, b.CharacterModes, func(x, y world.CharacterLoadRule) bool {
		return x.CharacterID == y.CharacterID && x.Mode == y.Mode && slices.Equal(x.Keys, y.Keys)
	}) && slices.EqualFunc(a.Entries, b.Entries, func(x, y world.LoreEntry) bool {
		return x.Key == y.Key && x.Name == y.Name && x.Text == y.Text && x.Mode == y.Mode && slices.Equal(x.Keys, y.Keys)
	})
}

func triggerEqual(a, b world.Trigger) bool {
	if a.Key != b.Key || a.CharacterID != b.CharacterID || a.Repeat != b.Repeat ||
		a.RoomID != b.RoomID || a.RegionID != b.RegionID || a.Objective != b.Objective {
		return false
	}
	if !reflect.DeepEqual(a.Requirement, b.Requirement) || !reflect.DeepEqual(a.Narration, b.Narration) || !reflect.DeepEqual(a.After, b.After) {
		return false
	}
	return len(a.Loads.Characters) == len(b.Loads.Characters) &&
		slices.Equal(a.Loads.Characters, b.Loads.Characters) &&
		len(a.Loads.Lore) == len(b.Loads.Lore) &&
		slices.Equal(a.Loads.Lore, b.Loads.Lore)
}

func TestRapidCopyOnEditAndTombstones(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ops := []string{
		"create_world", "update_world", "delete_world",
		"create_char", "update_char", "copy_char", "delete_char",
		"create_persona", "update_persona", "copy_persona", "delete_persona",
		"create_trigger", "update_trigger", "move_trigger", "delete_trigger",
		"create_game", "delete_game",
	}

	rapid.Check(t, func(rt *rapid.T) {
		shipped := rapidShippedSeed()
		store, err := memstore.Open(ports.Options{Shipped: shipped})
		if err != nil {
			rt.Fatal(err)
		}
		defer func() { _ = store.Close() }()

		worldsSvc := catalogue.NewWorlds(store)
		charsSvc := catalogue.NewCharacters(worldsSvc)
		personasSvc := catalogue.NewPersonas(worldsSvc)
		triggersSvc := catalogue.NewTriggers(catalogue.NewWorlds(store))
		m := newRapidModel(shipped)

		steps := rapid.IntRange(20, 35).Draw(rt, "steps")
		for range steps {
			op := rapid.SampledFrom(ops).Draw(rt, "op")
			switch op {
			case "create_world":
				wk := m.pickWorldKey(rt)
				tag := m.nextTag(rt)
				meta := world.WorldMeta{
					Key:          wk,
					Name:         "World " + tag,
					Description:  "Desc " + tag,
					NarratorMode: world.ModeNovel,
					Perspective:  world.PerspectiveThird,
					Tense:        world.TensePast,
				}
				err := storetest.CreateWorld(ctx, store, meta)
				switch {
				case m.worlds[wk].Key != "":
					if !errors.Is(err, errtext.ErrDuplicateName) {
						rt.Fatalf("create existing world %q err = %v", wk, err)
					}
				case m.worldTombs[wk]:
					if !errors.Is(err, errtext.ErrKeyReserved) {
						rt.Fatalf("create tombstoned world %q err = %v", wk, err)
					}
				default:
					if err != nil {
						rt.Fatalf("create world %q unexpected err = %v", wk, err)
					}
					m.worlds[wk] = world.World{WorldMeta: meta}
				}

			case "update_world":
				wk := m.pickWorldKey(rt)
				tag := m.nextTag(rt)
				w, exists := m.worlds[wk]
				name, description := "Edited "+tag, "Edited desc "+tag
				_, err := worldsSvc.EditSettings(ctx, wk, world.SettingsEdit{Name: &name, Description: &description}, nil)
				if !exists {
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("update missing world %q err = %v", wk, err)
					}
				} else {
					if err != nil {
						rt.Fatalf("update world %q err = %v", wk, err)
					}
					w.Name, w.Description = name, description
					m.worlds[wk] = w
				}

			case "delete_world":
				wk := m.pickWorldKey(rt)
				err := worldsSvc.Delete(ctx, wk)
				switch {
				case m.worldHasGames(wk):
					if !errors.Is(err, errtext.ErrInUse) {
						rt.Fatalf("delete in-use world %q err = %v", wk, err)
					}
				case m.worlds[wk].Key == "":
					if err != nil {
						rt.Fatalf("delete missing world %q err = %v", wk, err)
					}
				default:
					if err != nil {
						rt.Fatalf("delete world %q err = %v", wk, err)
					}
					delete(m.worlds, wk)
					if _, isShipped := m.shippedWorlds[wk]; isShipped {
						m.worldTombs[wk] = true
					}
					for ck := range m.chars {
						if ck.world == wk {
							delete(m.chars, ck)
							if _, isShipped := m.shippedChars[ck]; isShipped {
								m.charTombs[ck] = true
							}
						}
					}
					for pk, p := range m.personas {
						if p.WorldKey == wk {
							delete(m.personas, pk)
							if _, isShipped := m.shippedPersonas[pk]; isShipped {
								m.personaTombs[pk] = true
							}
						}
					}
				}

			case "create_char":
				wk := m.pickWorldKey(rt)
				tag := m.nextTag(rt)
				name := "Char " + tag
				if rapid.Bool().Draw(rt, "collideCharName") {
					for ck, c := range m.chars {
						if ck.world == wk {
							name = strings.ToUpper(c.Name)
							break
						}
					}
				}
				id, err := charsSvc.Add(ctx, wk, name)
				_, worldExists := m.worlds[wk]
				nameUsed := false
				for existingKey, existing := range m.chars {
					if existingKey.world == wk && strings.EqualFold(strings.TrimSpace(existing.Name), strings.TrimSpace(name)) {
						nameUsed = true
						break
					}
				}
				switch {
				case !worldExists:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("add char in missing world %q err = %v", wk, err)
					}
				case nameUsed:
					if !errors.Is(err, errtext.ErrDuplicateName) {
						rt.Fatalf("add colliding char name %q err = %v", name, err)
					}
				default:
					if err != nil {
						rt.Fatalf("add char %q err = %v", name, err)
					}
					ck := charRefKey{wk, id}
					if _, taken := m.chars[ck]; taken || m.charTombs[ck] {
						rt.Fatalf("add char took the used key %+v", ck)
					}
					m.chars[ck] = world.Character{ID: id, WorldKey: wk, CardSheet: world.CardSheet{Name: strings.TrimSpace(name)}}
				}

			case "update_char":
				wk := m.pickWorldKey(rt)
				cid := m.pickCharID(rt)
				name, description := "UpdChar "+m.nextTag(rt), "upd"
				edit := world.CharacterEdit{CardEdit: world.CardEdit{Name: &name, Description: &description}}
				_, err := charsSvc.Edit(ctx, wk, cid, edit, catalogue.PortraitUploads{})
				ck := charRefKey{wk, cid}
				_, worldExists := m.worlds[wk]
				card, charExists := m.chars[ck]
				switch {
				case !worldExists || !charExists:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("edit missing char %+v err = %v", ck, err)
					}
				default:
					if err != nil {
						rt.Fatalf("edit char %+v err = %v", ck, err)
					}
					card.Name, card.Description = name, description
					m.chars[ck] = card
				}

			case "copy_char":
				srcW := m.pickWorldKey(rt)
				dstW := m.pickWorldKey(rt)
				cid := m.pickCharID(rt)
				copied, err := charsSvc.Copy(ctx, srcW, cid, dstW)
				_, srcWOk := m.worlds[srcW]
				srcC, srcCOk := m.chars[charRefKey{srcW, cid}]
				_, dstWOk := m.worlds[dstW]
				nameUsed := false
				if srcCOk && dstWOk {
					for ck, c := range m.chars {
						if ck.world == dstW && strings.EqualFold(strings.TrimSpace(c.Name), strings.TrimSpace(srcC.Name)) {
							nameUsed = true
							break
						}
					}
				}
				switch {
				case !srcWOk || !srcCOk || !dstWOk:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("copy char missing src/dst err = %v", err)
					}
				case srcW == dstW:
					if !errors.Is(err, errtext.ErrInvalidInput) {
						rt.Fatalf("copy char same world err = %v", err)
					}
				case nameUsed:
					if !errors.Is(err, errtext.ErrDuplicateName) {
						rt.Fatalf("copy char duplicate name err = %v", err)
					}
				default:
					if err != nil {
						rt.Fatalf("copy char unexpected err = %v", err)
					}
					if m.charTombs[charRefKey{dstW, copied.ID}] {
						rt.Fatalf("copy char landed on tombstoned key %q", copied.ID)
					}
					m.chars[charRefKey{dstW, copied.ID}] = copied.Clone()
				}

			case "delete_char":
				wk := m.pickWorldKey(rt)
				cid := m.pickCharID(rt)
				_, err := charsSvc.Delete(ctx, wk, cid)
				ck := charRefKey{wk, cid}
				_, worldExists := m.worlds[wk]
				_, charExists := m.chars[ck]
				if !worldExists || !charExists {
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("delete missing char %+v err = %v", ck, err)
					}
				} else {
					if err != nil {
						rt.Fatalf("delete char %+v err = %v", ck, err)
					}
					delete(m.chars, ck)
					if _, isShipped := m.shippedChars[ck]; isShipped {
						m.charTombs[ck] = true
					}
				}

			case "create_persona":
				var wk ident.WorldKey
				if rapid.Bool().Draw(rt, "worldScopedPersona") {
					wk = m.pickWorldKey(rt)
				}
				name := "Persona " + m.nextTag(rt)
				if wk != "" {
					// A World Persona gets its key from its name.
					key, err := personasSvc.Add(ctx, wk, name)
					if _, worldExists := m.worlds[wk]; !worldExists {
						if !errors.Is(err, errtext.ErrNotFound) {
							rt.Fatalf("add persona to missing world %q err = %v", wk, err)
						}
						break
					}
					if err != nil {
						rt.Fatalf("add persona %q err = %v", name, err)
					}
					if _, taken := m.personas[key]; taken || m.personaTombs[key] {
						rt.Fatalf("add persona took the used key %q", key)
					}
					m.personas[key] = world.Persona{Key: key, WorldKey: wk, CardSheet: world.CardSheet{Name: name}}
					break
				}
				pk := m.pickPersonaKey(rt)
				card := world.Persona{Key: pk, CardSheet: world.CardSheet{Name: name}}
				created, err := personasSvc.Create(ctx, card, catalogue.PortraitUploads{})
				_, personaExists := m.personas[pk]
				switch {
				case personaExists:
					if !errors.Is(err, errtext.ErrDuplicateName) {
						rt.Fatalf("create duplicate persona %q err = %v", pk, err)
					}
				case m.personaTombs[pk]:
					if !errors.Is(err, errtext.ErrKeyReserved) {
						rt.Fatalf("create tombstoned persona %q err = %v", pk, err)
					}
				default:
					if err != nil {
						rt.Fatalf("create persona %q err = %v", pk, err)
					}
					m.personas[pk] = created.Clone()
				}

			case "update_persona":
				pk := m.pickPersonaKey(rt)
				var wk ident.WorldKey
				if p, ok := m.personas[pk]; ok && rapid.Bool().Draw(rt, "useOwnedWorld") {
					wk = p.WorldKey
				} else if rapid.Bool().Draw(rt, "updateWorldPersona") {
					wk = m.pickWorldKey(rt)
				}
				name, description := "UpdPersona "+m.nextTag(rt), "upd"
				var err error
				if wk == "" {
					card := world.Persona{CardSheet: world.CardSheet{Name: name, Description: description}}
					_, err = personasSvc.Update(ctx, pk, card, catalogue.PortraitUploads{})
				} else {
					edit := world.CardEdit{Name: &name, Description: &description}
					_, err = personasSvc.Edit(ctx, wk, pk, edit, catalogue.PortraitUploads{})
				}
				p, personaExists := m.personas[pk]
				switch {
				case !personaExists || p.WorldKey != wk:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("update missing/wrong-place persona %q in %q err = %v", pk, wk, err)
					}
				default:
					if err != nil {
						rt.Fatalf("update persona %q err = %v", pk, err)
					}
					if wk == "" {
						p.CardSheet = world.CardSheet{Name: name, Description: description}
					} else {
						p.Name, p.Description = name, description
					}
					m.personas[pk] = p
				}

			case "copy_persona":
				pk := m.pickPersonaKey(rt)
				srcP, srcExists := m.personas[pk]
				var srcW ident.WorldKey
				if srcExists && rapid.Bool().Draw(rt, "matchSrcPlace") {
					srcW = srcP.WorldKey
				} else if rapid.Bool().Draw(rt, "srcHasWorld") {
					srcW = m.pickWorldKey(rt)
				}
				var dstW ident.WorldKey
				if rapid.Bool().Draw(rt, "dstHasWorld") {
					dstW = m.pickWorldKey(rt)
				}
				copied, err := personasSvc.Copy(ctx, srcW, pk, dstW)
				_, srcWOk := m.worlds[srcW]
				_, dstWOk := m.worlds[dstW]
				nameUsed := false
				if srcExists && srcP.WorldKey == srcW && (dstW == "" || dstWOk) {
					for _, existing := range m.personas {
						if existing.WorldKey == dstW && strings.EqualFold(strings.TrimSpace(existing.Name), strings.TrimSpace(srcP.Name)) {
							nameUsed = true
							break
						}
					}
				}
				switch {
				case srcW != "" && !srcWOk:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("copy persona missing src world %q err = %v", srcW, err)
					}
				case !srcExists || srcP.WorldKey != srcW:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("copy persona missing/wrong src %q in %q err = %v", pk, srcW, err)
					}
				case dstW != "" && !dstWOk:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("copy persona missing dst world %q err = %v", dstW, err)
					}
				case srcW == dstW:
					if !errors.Is(err, errtext.ErrInvalidInput) {
						rt.Fatalf("copy persona same place err = %v", err)
					}
				case nameUsed:
					if !errors.Is(err, errtext.ErrDuplicateName) {
						rt.Fatalf("copy persona duplicate name err = %v", err)
					}
				default:
					if err != nil {
						rt.Fatalf("copy persona err = %v", err)
					}
					if m.personaTombs[copied.Key] {
						rt.Fatalf("copy persona landed on tombstoned key %q", copied.Key)
					}
					m.personas[copied.Key] = copied.Clone()
				}

			case "delete_persona":
				pk := m.pickPersonaKey(rt)
				p, exists := m.personas[pk]
				var wk ident.WorldKey
				if exists {
					wk = p.WorldKey
				}
				err := personasSvc.Delete(ctx, wk, pk)
				switch {
				case !exists:
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("delete missing persona %q err = %v", pk, err)
					}
				case m.personaHasGames(pk):
					if !errors.Is(err, errtext.ErrInUse) {
						rt.Fatalf("delete in-use persona %q err = %v", pk, err)
					}
				default:
					if err != nil {
						rt.Fatalf("delete persona %q err = %v", pk, err)
					}
					delete(m.personas, pk)
					if _, isShipped := m.shippedPersonas[pk]; isShipped {
						m.personaTombs[pk] = true
					}
				}

			case "create_trigger":
				wk := m.pickWorldKey(rt)
				tk := ident.TriggerKey(rapid.SampledFrom([]string{"bell", "watch", "t_new1", "t_new2"}).Draw(rt, "trigKey"))
				tag := m.nextTag(rt)
				tr := world.Trigger{
					Key:         tk,
					CharacterID: "aria",
					Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
					Narration:   &world.TriggerNarration{Name: "Trig " + tag, Direction: "Dir " + tag},
					Repeat:      rapid.Bool().Draw(rt, "repeat"),
				}
				err := triggersSvc.Create(ctx, wk, tr)
				w, exists := m.worlds[wk]
				if !exists {
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("create trigger in missing world %q err = %v", wk, err)
					}
				} else {
					dup := false
					for _, existing := range w.Triggers {
						if existing.Key == tk {
							dup = true
							break
						}
					}
					if dup {
						if !errors.Is(err, errtext.ErrDuplicateName) {
							rt.Fatalf("create dup trigger %q err = %v", tk, err)
						}
					} else {
						if err != nil {
							rt.Fatalf("create trigger %q err = %v", tk, err)
						}
						w.Triggers = append(slices.Clone(w.Triggers), tr)
						m.worlds[wk] = w
					}
				}

			case "update_trigger":
				wk := m.pickWorldKey(rt)
				w, wExists := m.worlds[wk]
				tk := ident.TriggerKey(rapid.SampledFrom([]string{"bell", "watch", "fog", "t_new1", "missing_t"}).Draw(rt, "updTrigKey"))
				if wExists && len(w.Triggers) > 0 && rapid.Bool().Draw(rt, "pickExistingTrig") {
					tk = w.Triggers[rapid.IntRange(0, len(w.Triggers)-1).Draw(rt, "trigIdx")].Key
				}
				tag := m.nextTag(rt)
				var roomID ident.RoomID
				if rapid.Bool().Draw(rt, "setRoom") {
					roomID = "gate_room"
				}
				edit := catalogue.TriggerEdit{
					CharacterID: "aria",
					Operator:    world.OperatorGte,
					Threshold:   rapid.IntRange(0, 3).Draw(rt, "threshold"),
					RoomID:      roomID,
					Repeat:      rapid.Bool().Draw(rt, "repeat"),
					Name:        "UpdTrig " + tag,
					Direction:   "UpdDir " + tag,
				}
				err := triggersSvc.Update(ctx, wk, tk, edit)
				if !wExists {
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("update trigger missing world err = %v", err)
					}
				} else {
					idx := -1
					for i, existing := range w.Triggers {
						if existing.Key == tk {
							idx = i
							break
						}
					}
					if idx < 0 {
						if !errors.Is(err, errtext.ErrNotFound) {
							rt.Fatalf("update missing trigger %q err = %v", tk, err)
						}
					} else {
						if err != nil {
							rt.Fatalf("update trigger %q err = %v", tk, err)
						}
						stored := w.Triggers[idx]
						reg := stored.RegionID
						if edit.RoomID != "" {
							reg = ""
						}
						nextTr := world.Trigger{
							Key:         tk,
							CharacterID: edit.CharacterID,
							Requirement: &world.TriggerRequirement{Operator: edit.Operator, Threshold: edit.Threshold},
							Narration:   &world.TriggerNarration{Name: edit.Name, Direction: edit.Direction},
							Repeat:      edit.Repeat,
							RoomID:      edit.RoomID,
							RegionID:    reg,
							Loads:       stored.Loads,
							Objective:   stored.Objective,
							After:       stored.After,
						}
						w.Triggers = slices.Clone(w.Triggers)
						w.Triggers[idx] = nextTr
						m.worlds[wk] = w
					}
				}

			case "move_trigger":
				wk := m.pickWorldKey(rt)
				w, wExists := m.worlds[wk]
				tk := ident.TriggerKey("missing_t")
				if wExists && len(w.Triggers) > 0 && rapid.Bool().Draw(rt, "pickMoveTrig") {
					tk = w.Triggers[rapid.IntRange(0, len(w.Triggers)-1).Draw(rt, "moveTrigIdx")].Key
				}
				dir := world.MoveUp
				if rapid.Bool().Draw(rt, "moveDown") {
					dir = world.MoveDown
				}
				err := triggersSvc.Move(ctx, wk, tk, dir)
				if !wExists {
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("move trigger missing world err = %v", err)
					}
				} else {
					idx := -1
					for i, existing := range w.Triggers {
						if existing.Key == tk {
							idx = i
							break
						}
					}
					target := -1
					if idx >= 0 {
						step := -1
						if dir == world.MoveDown {
							step = 1
						}
						moved := w.Triggers[idx]
						for i := idx + step; i >= 0 && i < len(w.Triggers); i += step {
							if w.Triggers[i].Objective == moved.Objective && (w.Triggers[i].Nudge == "") == (moved.Nudge == "") {
								target = i
								break
							}
						}
					}
					switch {
					case idx < 0:
						if !errors.Is(err, errtext.ErrNotFound) {
							rt.Fatalf("move missing trigger %q err = %v", tk, err)
						}
					case target < 0:
						if !errors.Is(err, errtext.ErrInvalidInput) {
							rt.Fatalf("move trigger %q past its end err = %v", tk, err)
						}
					default:
						if err != nil {
							rt.Fatalf("move trigger %q err = %v", tk, err)
						}
						w.Triggers = slices.Clone(w.Triggers)
						w.Triggers[idx], w.Triggers[target] = w.Triggers[target], w.Triggers[idx]
						m.worlds[wk] = w
					}
				}

			case "delete_trigger":
				wk := m.pickWorldKey(rt)
				w, wExists := m.worlds[wk]
				tk := ident.TriggerKey("missing_t")
				if wExists && len(w.Triggers) > 0 && rapid.Bool().Draw(rt, "pickDelTrig") {
					tk = w.Triggers[rapid.IntRange(0, len(w.Triggers)-1).Draw(rt, "delTrigIdx")].Key
				}
				_, err := triggersSvc.Delete(ctx, wk, tk)
				if !wExists {
					if !errors.Is(err, errtext.ErrNotFound) {
						rt.Fatalf("delete trigger missing world err = %v", err)
					}
				} else {
					idx := -1
					for i, existing := range w.Triggers {
						if existing.Key == tk {
							idx = i
							break
						}
					}
					if idx < 0 {
						if !errors.Is(err, errtext.ErrNotFound) {
							rt.Fatalf("delete missing trigger %q err = %v", tk, err)
						}
					} else {
						if err != nil {
							rt.Fatalf("delete trigger %q err = %v", tk, err)
						}
						w.Triggers = slices.Delete(slices.Clone(w.Triggers), idx, idx+1)
						m.worlds[wk] = w
					}
				}

			case "create_game":
				var candidates []struct {
					wk ident.WorldKey
					pk ident.PersonaKey
				}
				for wk := range m.worlds {
					for pk, p := range m.personas {
						if p.FitsWorld(wk) {
							candidates = append(candidates, struct {
								wk ident.WorldKey
								pk ident.PersonaKey
							}{wk, pk})
						}
					}
				}
				if len(candidates) == 0 {
					continue
				}
				pick := rapid.SampledFrom(candidates).Draw(rt, "gamePair")
				m.nextGameSeq++
				name := fmt.Sprintf("g-%d", m.nextGameSeq)
				gid, err := store.CreateGame(ctx, story.NewGame{
					WorldKey:    pick.wk,
					PersonaKey:  pick.pk,
					Name:        name,
					DisplayName: "Game " + name,
				})
				if err != nil {
					rt.Fatalf("CreateGame(%q, %q): %v", pick.wk, pick.pk, err)
				}
				m.games[gid] = story.Game{ID: gid, WorldKey: pick.wk, PersonaKey: pick.pk}

			case "delete_game":
				if len(m.games) == 0 {
					continue
				}
				var ids []ident.GameID
				for id := range m.games {
					ids = append(ids, id)
				}
				slices.Sort(ids)
				gid := rapid.SampledFrom(ids).Draw(rt, "delGameID")
				activeID, hasActive, err := store.ActiveGame(ctx)
				if err != nil {
					rt.Fatalf("ActiveGame: %v", err)
				}
				if err := store.DeleteGame(ctx, gid); err != nil {
					rt.Fatalf("DeleteGame(%d): %v", gid, err)
				}
				delete(m.games, gid)
				if hasActive && gid == activeID {
					if _, stillActive, err := store.ActiveGame(ctx); err != nil || stillActive {
						rt.Fatalf("ActiveGame after deleting active(%d) = (%v, %v)", gid, stillActive, err)
					}
				}
			}

			m.assertInvariants(ctx, rt, store)
		}
		if !reflect.DeepEqual(shipped, rapidShippedSeed()) {
			rt.Fatalf("shipped baseline mutated!")
		}
	})
}

func objectiveEqual(a, b world.Objective) bool {
	return a.Key == b.Key && a.Direction == b.Direction && a.DoneWhen == b.DoneWhen && a.DoneBy == b.DoneBy &&
		slices.Equal(a.Needs, b.Needs) && slices.Equal(a.Material, b.Material)
}
