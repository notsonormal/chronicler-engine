// Package settings holds the engine settings: the model Connections and which
// Connection each slot uses.
package settings

import (
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	ProviderOpenRouter = "OpenRouter"
	ProviderOpenCodeGo = "OpenCodeGo"
	ProviderOllama     = "Ollama"
	ProviderMock       = "Mock"
)

// TextCheckMode selects the player-input text check behavior.
type TextCheckMode string

const (
	TextCheckDisabled     TextCheckMode = "disabled"
	TextCheckSpell        TextCheckMode = "spell"
	TextCheckGrammar      TextCheckMode = "grammar"
	TextCheckSpellGrammar TextCheckMode = "spell_grammar"
)

// AllTextCheckModes lists the valid text-check modes in form order.
var AllTextCheckModes = []TextCheckMode{
	TextCheckDisabled,
	TextCheckSpell,
	TextCheckGrammar,
	TextCheckSpellGrammar,
}

// Enabled reports whether a stored text-check mode turns the check on.
func (m TextCheckMode) Enabled() bool {
	switch m {
	case TextCheckDisabled:
		return false
	case TextCheckSpell, TextCheckGrammar, TextCheckSpellGrammar:
		return true
	default:
		return false
	}
}

// Label returns the display label for a text-check mode.
func (m TextCheckMode) Label() string {
	switch m {
	case TextCheckDisabled:
		return "Disabled"
	case TextCheckSpell:
		return "Spell Check Only"
	case TextCheckGrammar:
		return "Grammar Check Only"
	case TextCheckSpellGrammar:
		return "Spell + Grammar"
	default:
		return string(m)
	}
}

// ParseTextCheckMode strictly parses a text-check mode string without silently defaulting.
func ParseTextCheckMode(raw string) (TextCheckMode, error) {
	for _, mode := range AllTextCheckModes {
		if string(mode) == raw {
			return mode, nil
		}
	}
	return "", errtext.Errorf("Unknown text check mode: %s", raw)
}

// DeleteRefusalKind names why deleting a Connection cannot proceed.
type DeleteRefusalKind int

const (
	RefusalNotFound DeleteRefusalKind = iota + 1
	RefusalLastConnection
	RefusalInUse
)

// DeleteRefusal describes why a Connection cannot be deleted.
type DeleteRefusal struct {
	Kind  DeleteRefusalKind
	Roles []failure.Role
}

// Message returns the user-facing refusal wording shown in the Settings panel and HTTP 400 body.
func (r DeleteRefusal) Message() string {
	switch r.Kind {
	case RefusalNotFound:
		return "Connection not found"
	case RefusalLastConnection:
		return "Cannot delete the last connection"
	case RefusalInUse:
		switch len(r.Roles) {
		case 1:
			label := r.Roles[0].Label()
			return fmt.Sprintf("%s uses this connection. Change the %s role above before deleting it.", label, label)
		case 2:
			first, second := r.Roles[0].Label(), r.Roles[1].Label()
			return fmt.Sprintf("%s and %s use this connection. Change those roles above before deleting it.", first, second)
		default:
			return "A role uses this connection. Change that role above before deleting it."
		}
	default:
		return "Connection cannot be deleted"
	}
}

type Connection struct {
	ID                ident.ConnectionID `json:"id"`
	Name              string             `json:"name"`
	Provider          string             `json:"provider"`
	Model             string             `json:"model"`
	APIKey            string             `json:"api_key,omitempty"`
	BaseURL           string             `json:"base_url,omitempty"`
	SingleUserMessage bool               `json:"single_user_message"`
	MaxContextTokens  int                `json:"max_context_tokens,omitempty"`
	MaxHistoryTokens  int                `json:"max_history_tokens,omitempty"`
	MaxOutputTokens   int                `json:"max_output_tokens,omitempty"`
	CallTimeoutSecs   int                `json:"call_timeout_secs,omitempty"`
	ReasoningEffort   string             `json:"reasoning_effort,omitempty"`
	ProviderOrder     []string           `json:"provider_order,omitempty"`
	PinProviderOrder  bool               `json:"pin_provider_order,omitempty"`
}

// ConnectionSlots assigns Connections to call kinds. Narration and Quantifier are required.
// The others are optional: an empty Objective check slot uses the Quantifier Connection, an
// empty Impersonate or Options slot uses the Narration Connection.
type ConnectionSlots struct {
	Narration      ident.ConnectionID `json:"narration"`
	Quantifier     ident.ConnectionID `json:"quantifier"`
	ObjectiveCheck ident.ConnectionID `json:"objective_check,omitempty"`
	Impersonate    ident.ConnectionID `json:"impersonate,omitempty"`
	Options        ident.ConnectionID `json:"options,omitempty"`
}

type TextCheck struct {
	Mode         TextCheckMode `json:"mode"`
	IgnoredWords []string      `json:"ignored_words"`
}

type Agent struct {
	Name      string `json:"name"`
	AgentType string `json:"agent_type"`
	Enabled   bool   `json:"enabled"`
}

// ModePresetBundle names one prompt preset of each type for a Narrator Mode or a Game.
type ModePresetBundle struct {
	System         ident.PresetID `json:"system"`
	Quantifier     ident.PresetID `json:"quantifier"`
	ObjectiveCheck ident.PresetID `json:"objective_check"`
	Impersonate    ident.PresetID `json:"impersonate"`
	Options        ident.PresetID `json:"options"`
}

// DefaultObjectiveCheckPreset is the built-in Objective check preset. A new Game whose form names
// none uses it, whatever the Mode default is.
const DefaultObjectiveCheckPreset ident.PresetID = "objective_check_default"

// PresetSlot is the preset that a bundle names for one type.
type PresetSlot struct {
	Type preset.Type
	ID   ident.PresetID
}

// Preset is what b names for kind, empty for a kind that it lacks.
func (b ModePresetBundle) Preset(kind preset.Type) ident.PresetID {
	for _, slot := range b.Slots() {
		if slot.Type == kind {
			return slot.ID
		}
	}
	return ""
}

// Slots lists what b names for each preset type, in the order of preset.AllTypes.
func (b ModePresetBundle) Slots() []PresetSlot {
	return []PresetSlot{
		{preset.System, b.System},
		{preset.Quantifier, b.Quantifier},
		{preset.ObjectiveCheck, b.ObjectiveCheck},
		{preset.Impersonate, b.Impersonate},
		{preset.Options, b.Options},
	}
}

type Settings struct {
	Connections        []Connection                            `json:"connections"`
	Slots              ConnectionSlots                         `json:"slots"`
	TextCheck          TextCheck                               `json:"text_check"`
	Agents             []Agent                                 `json:"agents"`
	ModeDefaults       map[world.NarratorMode]ModePresetBundle `json:"mode_defaults"`
	StopStoringPrompts bool                                    `json:"stop_storing_prompts,omitempty"`
}

func (s Settings) Connection(id ident.ConnectionID) (Connection, bool) {
	for _, connection := range s.Connections {
		if connection.ID == id {
			return connection, true
		}
	}
	return Connection{}, false
}

// NameAvailable reports whether name is unique among connections after trimming and folding case,
// ignoring the connection with exceptID (empty checks all connections).
func NameAvailable(connections []Connection, name string, exceptID ident.ConnectionID) bool {
	key := strings.ToLower(strings.TrimSpace(name))
	for _, connection := range connections {
		if exceptID != "" && connection.ID == exceptID {
			continue
		}
		if strings.ToLower(strings.TrimSpace(connection.Name)) == key {
			return false
		}
	}
	return true
}

// SlotConnection returns the Connection assigned to kind. An empty Objective check slot falls
// back to the Quantifier slot, an empty Impersonate or Options slot to the Narration slot.
func (s Settings) SlotConnection(kind preset.Type) (Connection, bool) {
	id := s.Slots.Narration
	switch kind {
	case preset.Quantifier:
		id = s.Slots.Quantifier
	case preset.ObjectiveCheck:
		id = s.Slots.ObjectiveCheck
		if id == "" {
			id = s.Slots.Quantifier
		}
	case preset.Impersonate:
		if s.Slots.Impersonate != "" {
			id = s.Slots.Impersonate
		}
	case preset.Options:
		if s.Slots.Options != "" {
			id = s.Slots.Options
		}
	case preset.System:
	}
	return s.Connection(id)
}

// SlotConnections returns each distinct Connection that a Connection slot uses, in Narration,
// Impersonate, Quantifier, Objective check, Options order.
func (s Settings) SlotConnections() []Connection {
	order := []preset.Type{preset.System, preset.Impersonate, preset.Quantifier, preset.ObjectiveCheck, preset.Options}
	seen := make(map[ident.ConnectionID]bool, len(order))
	var out []Connection
	for _, kind := range order {
		conn, ok := s.SlotConnection(kind)
		if !ok || seen[conn.ID] {
			continue
		}
		seen[conn.ID] = true
		out = append(out, conn)
	}
	return out
}

// OrderedConnections returns the Connections with the Narration and Quantifier Connections first,
// followed by the rest in stored order.
func (s Settings) OrderedConnections() []Connection {
	active := []ident.ConnectionID{s.Slots.Narration}
	if s.Slots.Quantifier != s.Slots.Narration {
		active = append(active, s.Slots.Quantifier)
	}
	inActive := func(id ident.ConnectionID) bool {
		for _, a := range active {
			if a == id {
				return true
			}
		}
		return false
	}
	ordered := make([]Connection, 0, len(s.Connections))
	for _, id := range active {
		if conn, ok := s.Connection(id); ok {
			ordered = append(ordered, conn)
		}
	}
	for _, conn := range s.Connections {
		if !inActive(conn.ID) {
			ordered = append(ordered, conn)
		}
	}
	return ordered
}

// DeleteRefusal returns why deleting id is refused, or nil when deletion is allowed.
func (s Settings) DeleteRefusal(id ident.ConnectionID) *DeleteRefusal {
	if _, ok := s.Connection(id); !ok {
		return &DeleteRefusal{Kind: RefusalNotFound}
	}
	if len(s.Connections) <= 1 {
		return &DeleteRefusal{Kind: RefusalLastConnection}
	}
	var roles []failure.Role
	if s.Slots.Narration == id {
		roles = append(roles, failure.Narrator)
	}
	if s.Slots.Quantifier == id {
		roles = append(roles, failure.Quantifier)
	}
	if len(roles) > 0 {
		return &DeleteRefusal{Kind: RefusalInUse, Roles: roles}
	}
	return nil
}

// PresetsOf is the preset bundle of a Narrator Mode.
func (s Settings) PresetsOf(mode world.NarratorMode) (ModePresetBundle, bool) {
	bundle, ok := s.ModeDefaults[mode]
	return bundle, ok
}

// IsZero reports whether s names no Connection, no slot and no text check mode.
func (s Settings) IsZero() bool {
	return len(s.Connections) == 0 && s.Slots == ConnectionSlots{} && s.TextCheck.Mode == ""
}

// Check fails on Settings that would otherwise fail in the middle of a generation: no Connection,
// a Connection without its own id and name, a slot that names no Connection, or an unknown text
// check mode.
func (s Settings) Check() error {
	if len(s.Connections) == 0 {
		return errors.New("at least one connection is required")
	}
	ids := map[ident.ConnectionID]bool{}
	for _, connection := range s.Connections {
		if connection.ID == "" || ids[connection.ID] {
			return fmt.Errorf("connection id %q is empty or duplicated", connection.ID)
		}
		ids[connection.ID] = true
	}
	for _, connection := range s.Connections {
		if strings.TrimSpace(connection.Name) == "" {
			return fmt.Errorf("connection %q has an empty name", connection.ID)
		}
		if !NameAvailable(s.Connections, connection.Name, connection.ID) {
			return fmt.Errorf("connection name %q is used twice", connection.Name)
		}
	}
	for _, slot := range []struct {
		name     string
		id       ident.ConnectionID
		optional bool
	}{
		{"narration", s.Slots.Narration, false},
		{"quantifier", s.Slots.Quantifier, false},
		{"objective check", s.Slots.ObjectiveCheck, true},
		{"impersonate", s.Slots.Impersonate, true},
		{"options", s.Slots.Options, true},
	} {
		if !ids[slot.id] && (slot.id != "" || !slot.optional) {
			return fmt.Errorf("the %s connection %q is not in the list of connections", slot.name, slot.id)
		}
	}
	if s.TextCheck.Mode != "" {
		if _, err := ParseTextCheckMode(string(s.TextCheck.Mode)); err != nil {
			return err
		}
	}
	return nil
}
