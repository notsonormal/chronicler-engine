// Package world holds the authored data of a World: its map of Rooms, its
// Characters, its Triggers, its Lorebook, its Objectives, its Scenarios and the
// Personas that ship with it.
package world

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type Room struct {
	ID                    ident.RoomID            `json:"id"`
	Name                  string                  `json:"name"`
	Description           string                  `json:"description"`
	Exits                 map[string]ident.RoomID `json:"exits,omitempty"`
	NavigationDescription string                  `json:"navigation_description,omitempty"`
	Items                 []string                `json:"items,omitempty"`
	ImagePath             string                  `json:"image_path,omitempty"`
	RegionID              ident.RegionID          `json:"region_id,omitempty"`
}

type Region struct {
	ID    ident.RegionID `json:"id"`
	Name  string         `json:"name"`
	Rooms []Room         `json:"rooms"`
}

// Map is a World's authored map of Regions and Rooms.
type Map struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Regions []Region `json:"regions"`
}

func (m Map) Room(id ident.RoomID) (Room, bool) {
	for _, region := range m.Regions {
		for _, room := range region.Rooms {
			if room.ID == id {
				room.RegionID = region.ID
				return room, true
			}
		}
	}
	return Room{}, false
}

func (m Map) HasRegion(id ident.RegionID) bool {
	return slices.ContainsFunc(m.Regions, func(r Region) bool { return r.ID == id })
}

// Rooms lists every Room of the map, Region by Region, each with its Region id.
func (m Map) Rooms() []Room {
	var rooms []Room
	for _, region := range m.Regions {
		for _, room := range region.Rooms {
			room.RegionID = region.ID
			rooms = append(rooms, room)
		}
	}
	return rooms
}

// Scenario is the starting state of a new Game.
type Scenario struct {
	ID             ident.ScenarioID    `json:"id"`
	Name           string              `json:"name"`
	Description    string              `json:"description"`
	StartingRoomID ident.RoomID        `json:"starting_room_id"`
	Text           string              `json:"text"`
	StartPremise   string              `json:"start_premise,omitempty"`
	Characters     []ident.CharacterID `json:"characters"`
	FiredTriggers  []ident.TriggerKey  `json:"fired_triggers,omitempty"`
	// Objectives are current at the start of a Game of the Scenario; what they need starts done.
	Objectives []ident.ObjectiveKey `json:"objectives,omitempty"`
}

type Relationship struct {
	With   ident.CharacterID `json:"with"`
	Static string            `json:"static"`
}

// CardSheet is what a Character and a Persona share.
type CardSheet struct {
	Name            string         `json:"name"`
	Description     string         `json:"description"`
	Personality     string         `json:"personality"`
	Scenario        string         `json:"scenario"`
	Secrets         string         `json:"secrets"`
	ExampleDialogue string         `json:"example_dialogue"`
	Inventory       []string       `json:"inventory"`
	Relationships   []Relationship `json:"relationships,omitempty"`
	ProfileImage    string         `json:"profile_image,omitempty"`
	HeadshotImage   string         `json:"headshot_image,omitempty"`
}

// PreferredImage is the headshot, else the profile image, else empty.
func (s CardSheet) PreferredImage() string {
	if s.HeadshotImage != "" {
		return s.HeadshotImage
	}
	return s.ProfileImage
}

// Character belongs to one World and is not played by the player.
type Character struct {
	WorldKey ident.WorldKey    `json:"-"`
	ID       ident.CharacterID `json:"id"`
	CardSheet
}

// Persona is the protagonist that the player plays. A World Persona has a World key.
type Persona struct {
	Key      ident.PersonaKey `json:"-"`
	WorldKey ident.WorldKey   `json:"-"`
	CardSheet
}

func (p Persona) BelongsToWorld(key ident.WorldKey) bool { return p.WorldKey == key }

func (p Persona) IsFree() bool { return p.WorldKey == "" }

func (p Persona) FitsWorld(key ident.WorldKey) bool { return p.IsFree() || p.WorldKey == key }

// WorldMeta holds a World's metadata, Scenarios and Map.
type WorldMeta struct {
	Key               ident.WorldKey   `json:"id"`
	Name              string           `json:"name"`
	Description       string           `json:"description"`
	GlobalRules       []string         `json:"global_rules"`
	StoryFrame        string           `json:"story_frame"`
	WritingStyle      string           `json:"writing_style"`
	DefaultRoomImage  string           `json:"default_room_image"`
	Scenarios         []Scenario       `json:"scenarios"`
	DefaultScenarioID ident.ScenarioID `json:"default_scenario_id"`
	NarratorMode      NarratorMode     `json:"narrator_mode"`
	Perspective       Perspective      `json:"narrative_perspective"`
	Tense             Tense            `json:"narrative_tense"`
	OptionsAlwaysOn   bool             `json:"options_always_on"`
	Map               Map              `json:"-"`
}

// World is a complete resolved World including its Characters, Triggers, Lorebook and Objectives.
type World struct {
	WorldMeta
	Characters []Character `json:"-"`
	Triggers   []Trigger   `json:"-"`
	Lorebook   Lorebook    `json:"-"`
	Objectives []Objective `json:"-"`
}

// WithDefaults fills what an authored World leaves out: Novel, third person, past tense.
func (w World) WithDefaults() World {
	if w.NarratorMode == "" {
		w.NarratorMode = ModeNovel
	}
	if w.Perspective == "" {
		w.Perspective = PerspectiveThird
	}
	if w.Tense == "" {
		w.Tense = TensePast
	}
	return w
}

// DefaultScenario is the Scenario that the World names, else the first.
func (w World) DefaultScenario() (Scenario, bool) {
	for _, scenario := range w.Scenarios {
		if scenario.ID == w.DefaultScenarioID && w.DefaultScenarioID != "" {
			return scenario, true
		}
	}
	if len(w.Scenarios) == 0 {
		return Scenario{}, false
	}
	return w.Scenarios[0], true
}

func (w World) Character(id ident.CharacterID) (Character, bool) {
	for _, character := range w.Characters {
		if character.ID == id {
			return character, true
		}
	}
	return Character{}, false
}

// Objective returns the Objective with key, or false when the World lacks it.
func (w World) Objective(key ident.ObjectiveKey) (Objective, bool) {
	for _, obj := range w.Objectives {
		if obj.Key == key {
			return obj, true
		}
	}
	return Objective{}, false
}
