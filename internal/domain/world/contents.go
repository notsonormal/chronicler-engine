package world

import (
	"maps"
	"reflect"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Contents is a World with the cards that belong to it, as one edit sees and changes them: its
// Characters and its World Personas. A card here holds no World key, so an edit cannot write a card
// of another World or a free Persona.
type Contents struct {
	// World holds no Characters: they are in the map of this type.
	World      World
	Characters map[ident.CharacterID]CardSheet
	Personas   map[ident.PersonaKey]CardSheet
	// NewImages are the uploaded images that an edit brings with it. They are no part of a state of
	// the World: the store keeps those that the World or a card names, in the write of the edit.
	NewImages []Image
}

// NewContents takes, from personas, the ones of the World.
func NewContents(w World, characters []Character, personas []Persona) Contents {
	w.Characters = nil
	c := Contents{World: w, Characters: map[ident.CharacterID]CardSheet{}, Personas: map[ident.PersonaKey]CardSheet{}}
	for _, ch := range characters {
		c.Characters[ch.ID] = ch.CardSheet
	}
	for _, p := range personas {
		if p.WorldKey == w.Key {
			c.Personas[p.Key] = p.CardSheet
		}
	}
	return c
}

func (c Contents) Clone() Contents {
	out := Contents{
		World:      c.World.Clone(),
		Characters: make(map[ident.CharacterID]CardSheet, len(c.Characters)),
		Personas:   make(map[ident.PersonaKey]CardSheet, len(c.Personas)),
		NewImages:  slices.Clone(c.NewImages),
	}
	for id, sheet := range c.Characters {
		out.Characters[id] = sheet.Clone()
	}
	for key, sheet := range c.Personas {
		out.Personas[key] = sheet.Clone()
	}
	return out
}

// CharacterList gives the Characters in the order of their ids.
func (c Contents) CharacterList() []Character {
	out := make([]Character, 0, len(c.Characters))
	for _, id := range slices.Sorted(maps.Keys(c.Characters)) {
		out = append(out, Character{WorldKey: c.World.Key, ID: id, CardSheet: c.Characters[id]})
	}
	return out
}

// PersonaList gives the World Personas in the order of their keys.
func (c Contents) PersonaList() []Persona {
	out := make([]Persona, 0, len(c.Personas))
	for _, key := range slices.Sorted(maps.Keys(c.Personas)) {
		out = append(out, Persona{Key: key, WorldKey: c.World.Key, CardSheet: c.Personas[key]})
	}
	return out
}

// Bytes says about how much memory the World and its cards take.
func (c Contents) Bytes() int64 {
	n := c.World.Bytes()
	for id, sheet := range c.Characters {
		n += int64(len(id)) + sheet.Bytes()
	}
	for key, sheet := range c.Personas {
		n += int64(len(key)) + sheet.Bytes()
	}
	return n
}

// UploadedImageRefs gives each uploaded image that the World or one of its cards names, once.
func (c Contents) UploadedImageRefs() []string {
	refs := UploadedImageRefs(c.World)
	for _, ch := range c.CharacterList() {
		refs = append(refs, ch.UploadedImageRefs()...)
	}
	for _, p := range c.PersonaList() {
		refs = append(refs, p.UploadedImageRefs()...)
	}
	return MissingRefs(nil, refs)
}

// MissingRefs gives each of want that have does not hold, once.
func MissingRefs(have, want []string) []string {
	var out []string
	for _, ref := range want {
		if !slices.Contains(have, ref) && !slices.Contains(out, ref) {
			out = append(out, ref)
		}
	}
	return out
}

// ContentsChange is what a store has to write after an edit: only what differs.
type ContentsChange struct {
	World             bool
	SavedCharacters   []Character
	DeletedCharacters []ident.CharacterID
	SavedPersonas     []Persona
	DeletedPersonas   []ident.PersonaKey
	// ShownInStoryLog says that the story log of a Game can show the change. The log renders the
	// World and the Persona of the Game, and no Character.
	ShownInStoryLog bool
}

func (ch ContentsChange) Empty() bool {
	return !ch.World && len(ch.SavedCharacters)+len(ch.DeletedCharacters)+len(ch.SavedPersonas)+len(ch.DeletedPersonas) == 0
}

// ChangeTo compares the contents with what an edit made of them.
func (c Contents) ChangeTo(after Contents) ContentsChange {
	out := ContentsChange{World: !reflect.DeepEqual(c.World.Clone(), after.World.Clone())}
	saved, deleted := changedCards(c.Characters, after.Characters)
	for _, id := range saved {
		out.SavedCharacters = append(out.SavedCharacters, Character{WorldKey: c.World.Key, ID: id, CardSheet: after.Characters[id].Clone()})
	}
	out.DeletedCharacters = deleted
	savedPersonas, deletedPersonas := changedCards(c.Personas, after.Personas)
	for _, key := range savedPersonas {
		out.SavedPersonas = append(out.SavedPersonas, Persona{Key: key, WorldKey: c.World.Key, CardSheet: after.Personas[key].Clone()})
	}
	out.DeletedPersonas = deletedPersonas
	// A Persona that a Game uses cannot be deleted, so a delete changes no log.
	out.ShownInStoryLog = out.World || len(out.SavedPersonas) > 0
	return out
}

func changedCards[K ~string](before, after map[K]CardSheet) (saved, deleted []K) {
	for _, key := range slices.Sorted(maps.Keys(after)) {
		was, ok := before[key]
		if !ok || !reflect.DeepEqual(was.Clone(), after[key].Clone()) {
			saved = append(saved, key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(before)) {
		if _, ok := after[key]; !ok {
			deleted = append(deleted, key)
		}
	}
	return saved, deleted
}
