package memstore

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Clock supplies deterministic UTC timestamps that advance on demand or per call.
type Clock struct {
	mu  sync.Mutex
	cur time.Time
}

// NewClock returns a Clock starting at start (normalized to UTC).
func NewClock(start time.Time) *Clock {
	return &Clock{cur: start.UTC()}
}

// BaseTime is a fixed UTC timestamp with nanosecond precision for deterministic storage tests.
func BaseTime() time.Time {
	return time.Date(2026, 3, 14, 15, 9, 26, 123456789, time.UTC)
}

// Now returns the current clock instant.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cur
}

// Advance adds d to the clock and returns the new instant.
func (c *Clock) Advance(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cur = c.cur.Add(d)
	return c.cur
}

// Set replaces the clock instant (preserving whatever location was passed so callers can test
// UTC normalization).
func (c *Clock) Set(ts time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cur = ts
}

// Commits counts Options.OnCommit calls safely across goroutines.
type Commits struct {
	mu    sync.Mutex
	count int
	hook  func()
}

// NewCommits returns a fresh commit counter.
func NewCommits() *Commits { return &Commits{} }

// Inc increments the counter and invokes any installed hook after releasing its lock.
func (c *Commits) Inc() {
	c.mu.Lock()
	c.count++
	h := c.hook
	c.mu.Unlock()
	if h != nil {
		h()
	}
}

// SetHook installs an optional function invoked on each commit callback.
func (c *Commits) SetHook(fn func()) {
	c.mu.Lock()
	c.hook = fn
	c.mu.Unlock()
}

// Count returns the total commits observed so far.
func (c *Commits) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

// Reset zeroes the counter and returns the previous count.
func (c *Commits) Reset() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	prev := c.count
	c.count = 0
	return prev
}

// HashBytes returns the lowercase hex SHA-256 digest of data.
func HashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// MakeImage builds a valid content-addressed Image from raw payload bytes.
func MakeImage(mime string, payload []byte) world.Image {
	cp := append([]byte(nil), payload...)
	return world.Image{
		Hash:     HashBytes(cp),
		MIMEType: mime,
		Data:     cp,
	}
}

// IntPtr returns a pointer to v.
func IntPtr(v int) *int { return &v }

// GameIDPtr returns a pointer to v.
func GameIDPtr(v ident.GameID) *ident.GameID { return &v }

// DefaultPresetBundle returns the built-in preset IDs in DefaultShipped.
func DefaultPresetBundle() settings.ModePresetBundle {
	return settings.ModePresetBundle{
		System:         "sys-default",
		Quantifier:     "quant-default",
		ObjectiveCheck: "obj-default",
		Impersonate:    "imp-default",
		Options:        "opt-default",
	}
}

// DefaultSettings returns valid app-wide Settings referencing DefaultPresetBundle.
func DefaultSettings() settings.Settings {
	b := DefaultPresetBundle()
	return settings.Settings{
		Connections: []settings.Connection{
			{
				ID:               "conn-main",
				Name:             "Main Connection",
				Provider:         settings.ProviderMock,
				Model:            "mock-1",
				APIKey:           "sk-secret-key-should-never-export",
				MaxContextTokens: 8192,
				MaxHistoryTokens: 4096,
				MaxOutputTokens:  1024,
				CallTimeoutSecs:  30,
				ProviderOrder:    []string{"alpha", "beta"},
				PinProviderOrder: true,
			},
			{
				ID:       "conn-aux",
				Name:     "Aux Connection",
				Provider: settings.ProviderOllama,
				Model:    "llama-local",
				BaseURL:  "http://127.0.0.1:11434",
			},
		},
		Slots: settings.ConnectionSlots{
			Narration:   "conn-main",
			Quantifier:  "conn-main",
			Impersonate: "conn-aux",
			Options:     "conn-aux",
		},
		TextCheck: settings.TextCheck{
			Mode:         settings.TextCheckSpell,
			IgnoredWords: []string{"eldoria", "runestone"},
		},
		Agents: []settings.Agent{
			{Name: "narrator-agent", AgentType: "narrator", Enabled: true},
			{Name: "memory-agent", AgentType: "memory", Enabled: false},
		},
		ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel:              b,
			world.ModeInteractiveFiction: b,
		},
	}
}

// DefaultShipped returns a rich, deterministic Shipped fixture covering two Worlds, World and Free
// Personas, built-in Presets for every slot, and valid DefaultSettings.
func DefaultShipped() ports.Shipped {
	return ports.Shipped{
		Worlds: []world.World{
			ShippedWorldAlpha(),
			ShippedWorldBeta(),
		},
		Characters: []world.Character{
			{
				WorldKey: "alpha",
				ID:       "aria",
				CardSheet: world.CardSheet{
					Name:        "Aria",
					Description: "Archivist of the keep",
					Personality: "Calm and observant",
					Inventory:   []string{"lantern", "key"},
					Relationships: []world.Relationship{
						{With: "bram", Static: "Old rival"},
					},
					ProfileImage: "/static/aria.png",
				},
			},
			{
				WorldKey: "alpha",
				ID:       "bram",
				CardSheet: world.CardSheet{
					Name:        "Bram",
					Description: "Gate captain",
					Personality: "Blunt",
					Inventory:   []string{"halberd"},
				},
			},
			{
				WorldKey: "beta",
				ID:       "aria",
				CardSheet: world.CardSheet{
					Name:        "Aria of Beta",
					Description: "Harbor pilot",
				},
			},
		},
		Personas: []world.Persona{
			{
				Key:      "hero-alpha",
				WorldKey: "alpha",
				CardSheet: world.CardSheet{
					Name:        "Rowan",
					Description: "Wandering scribe",
					Inventory:   []string{"journal"},
				},
			},
			{
				Key:      "traveler-free",
				WorldKey: "",
				CardSheet: world.CardSheet{
					Name:        "Morgan",
					Description: "Free traveler",
					Inventory:   []string{"compass"},
				},
			},
		},
		Presets: []preset.Preset{
			{
				ID:             "sys-default",
				Name:           "Default System",
				Type:           preset.System,
				Role:           "Narrator",
				Instructions:   "Stay grounded.",
				WritingStyle:   "Clear prose.",
				OutputFormat:   "Plain text.",
				AllowedModes:   []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
				IsDefault:      true,
				ResponseLength: preset.LengthModerate,
			},
			{
				ID:           "quant-default",
				Name:         "Default Quantifier",
				Type:         preset.Quantifier,
				Instructions: "Track state.",
				AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
				IsDefault:    true,
			},
			{
				ID:           "obj-default",
				Name:         "Default Objective Check",
				Type:         preset.ObjectiveCheck,
				Instructions: "Check outcomes.",
				AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
				IsDefault:    true,
			},
			{
				ID:           "imp-default",
				Name:         "Default Impersonate",
				Type:         preset.Impersonate,
				Instructions: "Write action.",
				AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
				IsDefault:    true,
			},
			{
				ID:           "opt-default",
				Name:         "Default Options",
				Type:         preset.Options,
				Instructions: "Offer choices.",
				AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
				IsDefault:    true,
				OptionCount:  IntPtr(3),
			},
		},
		DefaultSettings: DefaultSettings(),
	}
}

// ShippedWorldAlpha returns the primary shipped World with two Scenarios, Triggers, Lorebook and
// Objectives.
func ShippedWorldAlpha() world.World {
	return world.World{
		WorldMeta: world.WorldMeta{
			Key:               "alpha",
			Name:              "Alpha Keep",
			Description:       "A rain-washed citadel.",
			GlobalRules:       []string{"No modern slang."},
			StoryFrame:        "Raise the stakes.",
			WritingStyle:      "Dry and plain.",
			DefaultRoomImage:  "/static/keep.png",
			DefaultScenarioID: "courtyard",
			NarratorMode:      world.ModeInteractiveFiction,
			Perspective:       world.PerspectiveSecond,
			Tense:             world.TensePresent,
			OptionsAlwaysOn:   true,
			Scenarios: []world.Scenario{
				{
					ID:             "gate",
					Name:           "At the Gate",
					Description:    "Arrival before dusk.",
					StartingRoomID: "",
					Text:           "{{user}} pauses at the iron gate.",
					Characters:     []ident.CharacterID{"bram", "ghost", "bram", "aria"},
					FiredTriggers:  []ident.TriggerKey{"trig-open"},
				},
				{
					ID:             "courtyard",
					Name:           "In the Courtyard",
					Description:    "Inside the outer wall.",
					StartingRoomID: "yard",
					Text:           "{{user}} steps onto wet cobbles as bells ring for {{user}}.",
					Characters:     []ident.CharacterID{"aria", "ghost", "aria"},
					FiredTriggers:  []ident.TriggerKey{"trig-bell"},
					Objectives:     []ident.ObjectiveKey{"obj-2"},
				},
			},
			Map: world.Map{
				ID:   "map-alpha",
				Name: "Keep Map",
				Regions: []world.Region{
					{
						ID:   "outer",
						Name: "Outer Ward",
						Rooms: []world.Room{
							{
								ID:                    "yard",
								Name:                  "Courtyard",
								Description:           "Wet stone flagstones.",
								Exits:                 map[string]ident.RoomID{"north": "hall"},
								NavigationDescription: "A passage leads north.",
								Items:                 []string{"bucket"},
								RegionID:              "outer",
							},
							{
								ID:          "hall",
								Name:        "Entry Hall",
								Description: "Warm torches line the wall.",
								Exits:       map[string]ident.RoomID{"south": "yard"},
								RegionID:    "outer",
							},
						},
					},
				},
			},
		},
		Triggers: []world.Trigger{
			{
				Key:         "trig-bell",
				CharacterID: "aria",
				Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
				Narration:   &world.TriggerNarration{Name: "Bell Tolls", Direction: "Mention the bell."},
				Loads:       world.TriggerLoads{Characters: []ident.CharacterID{"aria"}, Lore: []ident.LoreKey{"bell-lore"}},
				After:       IntPtr(2),
			},
			{
				Key:         "trig-nudge",
				CharacterID: "aria",
				Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 5},
				Nudge:       "Mention the bell.",
				Every:       IntPtr(3),
			},
		},
		Lorebook: world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "aria", Mode: world.LoadAlwaysOn, Keys: []string{"aria"}},
			},
			Entries: []world.LoreEntry{
				{Key: "bell-lore", Name: "The Keep Bell", Text: "Rung at sundown.", Mode: world.LoadKeyed, Keys: []string{"bell"}},
			},
		},
		Objectives: []world.Objective{
			{Key: "obj-1", Direction: "Enter the keep.", DoneWhen: "Inside the yard."},
			{Key: "obj-2", Direction: "Speak with Aria.", DoneBy: "trig-bell", Needs: []ident.ObjectiveKey{"obj-1"}},
		},
	}
}

// ShippedWorldBeta returns a second shipped World with no Scenarios or Objectives.
func ShippedWorldBeta() world.World {
	return world.World{
		WorldMeta: world.WorldMeta{
			Key:          "beta",
			Name:         "Beta Harbor",
			Description:  "A quiet fog-bound port.",
			StoryFrame:   "Hold the harbor's quiet.",
			WritingStyle: "Spare, salt-worn prose.",
			NarratorMode: world.ModeNovel,
			Perspective:  world.PerspectiveThird,
			Tense:        world.TensePast,
		},
	}
}

// SampleGameSettings returns valid GameSettings matching DefaultPresetBundle.
func SampleGameSettings() story.GameSettings {
	return story.GameSettings{
		NarratorMode:    world.ModeInteractiveFiction,
		Perspective:     world.PerspectiveSecond,
		Tense:           world.TensePresent,
		Presets:         DefaultPresetBundle(),
		OptionsAlwaysOn: true,
		AuthorsNote:     "Keep sentences crisp.",
	}
}

// SampleSwipeState returns a non-empty SwipeState with initialized maps and slices.
func SampleSwipeState(room ident.RoomID) story.SwipeState {
	return story.SwipeState{
		CurrentRoomID:     room,
		AddedRooms:        map[ident.RoomID]story.AddedRoom{},
		PlayerChosenRoom:  false,
		CharactersPresent: []ident.CharacterID{"aria"},
		Encounters: map[ident.CharacterID]story.Encounter{
			"aria": {TimesMet: 1, CurrentlyMeeting: true},
		},
		FiredTriggers:   []ident.TriggerKey{"trig-bell"},
		NarrationCount:  2,
		NudgeFirstShown: map[ident.TriggerKey]int{"trig-nudge": 1},
		LoadedEntries: story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{},
			Lore:       map[ident.LoreKey]ident.MessageID{},
		},
		Objectives: story.ObjectiveProgress{
			"obj-1": {Status: story.ObjectiveDone, StartedAt: new(ident.MessageID(0)), EndedAt: new(ident.MessageID(4)), Quote: "The bell rang twice."},
			"obj-2": {Status: story.ObjectiveCurrent, Narrations: 1, StartedAt: new(ident.MessageID(4))},
			"obj-3": {Status: story.ObjectiveWaiting},
		},
	}
}
