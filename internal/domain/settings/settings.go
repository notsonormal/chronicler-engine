// Package settings holds the engine settings: the model Connections and which
// Connection each slot uses.
package settings

import (
	"errors"
	"fmt"
	"slices"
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
	ProviderNanoGPT    = "NanoGPT"
	ProviderNeuralWatt = "NeuralWatt"
	ProviderOllama     = "Ollama"
	// Any other endpoint that speaks the chat-completions format. It has no address of its own.
	ProviderCustom = "Custom"
	ProviderMock   = "Mock"
)

type TextCheckMode string

const (
	TextCheckDisabled     TextCheckMode = "disabled"
	TextCheckSpell        TextCheckMode = "spell"
	TextCheckGrammar      TextCheckMode = "grammar"
	TextCheckSpellGrammar TextCheckMode = "spell_grammar"
)

// In the order the form lists them.
var AllTextCheckModes = []TextCheckMode{
	TextCheckDisabled,
	TextCheckSpell,
	TextCheckGrammar,
	TextCheckSpellGrammar,
}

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

func ParseTextCheckMode(raw string) (TextCheckMode, error) {
	for _, mode := range AllTextCheckModes {
		if string(mode) == raw {
			return mode, nil
		}
	}
	return "", errtext.Errorf("Unknown text check mode: %s", raw)
}

type DeleteRefusalKind int

const (
	RefusalNotFound DeleteRefusalKind = iota + 1
	RefusalLastConnection
	RefusalInUse
)

type DeleteRefusal struct {
	Kind  DeleteRefusalKind
	Roles []failure.Role
}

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

func (r DeleteRefusal) Err() error {
	switch r.Kind {
	case RefusalNotFound:
		return errtext.Wrap(errtext.ErrNotFound, r.Message())
	case RefusalLastConnection, RefusalInUse:
		return errtext.Wrap(errtext.ErrInUse, r.Message())
	default:
		return errtext.Wrap(errtext.ErrInUse, r.Message())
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
	StructuredAnswers bool               `json:"structured_answers,omitempty"`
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

type ModePresetBundle struct {
	System         ident.PresetID `json:"system"`
	Quantifier     ident.PresetID `json:"quantifier"`
	ObjectiveCheck ident.PresetID `json:"objective_check"`
	Impersonate    ident.PresetID `json:"impersonate"`
	Options        ident.PresetID `json:"options"`
}

// A new Game whose form names none uses this preset, whatever the Mode default is.
const DefaultObjectiveCheckPreset ident.PresetID = "objective_check_default"

type PresetSlot struct {
	Type preset.Type
	ID   ident.PresetID
}

func (b ModePresetBundle) Preset(kind preset.Type) ident.PresetID {
	for _, slot := range b.Slots() {
		if slot.Type == kind {
			return slot.ID
		}
	}
	return ""
}

func (b ModePresetBundle) Slots() []PresetSlot {
	return []PresetSlot{
		{preset.System, b.System},
		{preset.Quantifier, b.Quantifier},
		{preset.ObjectiveCheck, b.ObjectiveCheck},
		{preset.Impersonate, b.Impersonate},
		{preset.Options, b.Options},
	}
}

func (b ModePresetBundle) UsesPreset(id ident.PresetID) bool {
	return slices.ContainsFunc(b.Slots(), func(slot PresetSlot) bool { return slot.ID == id })
}

func (b *ModePresetBundle) SetPreset(kind preset.Type, id ident.PresetID) error {
	switch kind {
	case preset.System:
		b.System = id
	case preset.Quantifier:
		b.Quantifier = id
	case preset.ObjectiveCheck:
		b.ObjectiveCheck = id
	case preset.Impersonate:
		b.Impersonate = id
	case preset.Options:
		b.Options = id
	default:
		return errtext.Wrapf(errtext.ErrInvalidInput, "preset %q has unknown kind %q", id, kind)
	}
	return nil
}

// Empty slots are skipped so partially populated bundles (such as legacy Games or
// an incomplete ModeDefaults map) still validate their populated slots.
func (b ModePresetBundle) Check(mode world.NarratorMode, lookup func(ident.PresetID) (preset.Preset, error)) error {
	for _, slot := range b.Slots() {
		if slot.ID == "" {
			continue
		}
		p, err := lookup(slot.ID)
		if err != nil {
			return err
		}
		if err := p.CheckSlot(slot.Type, mode); err != nil {
			return err
		}
	}
	return nil
}

func CheckBundleTransition(base, chosen ModePresetBundle, baseMode, chosenMode world.NarratorMode, skipEmpty bool, lookup func(ident.PresetID) (preset.Preset, error)) error {
	modeChanged := chosenMode != baseMode
	held := base.Slots()
	for i, slot := range chosen.Slots() {
		if slot.ID == held[i].ID && !modeChanged {
			continue
		}
		if skipEmpty && slot.ID == "" {
			continue
		}
		p, err := lookup(slot.ID)
		if err != nil {
			return err
		}
		if err := p.CheckSlot(slot.Type, chosenMode); err != nil {
			return err
		}
	}
	return nil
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

// RequiredSlotConnection returns the Connection for kind, or an error that says
// whether Settings hold no Connection or the slot names one they do not hold.
func (s Settings) RequiredSlotConnection(kind preset.Type) (Connection, error) {
	if len(s.Connections) == 0 {
		return Connection{}, ErrNoConnection
	}
	conn, ok := s.SlotConnection(kind)
	if !ok {
		return Connection{}, errSlotConnectionMissing
	}
	return conn, nil
}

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

func (s Settings) DeleteConnection(id ident.ConnectionID) (Settings, error) {
	if refusal := s.DeleteRefusal(id); refusal != nil {
		return Settings{}, refusal.Err()
	}
	out := s
	if out.Slots.ObjectiveCheck == id {
		out.Slots.ObjectiveCheck = ""
	}
	if out.Slots.Impersonate == id {
		out.Slots.Impersonate = ""
	}
	if out.Slots.Options == id {
		out.Slots.Options = ""
	}
	out.Connections = make([]Connection, 0, len(s.Connections)-1)
	for _, cn := range s.Connections {
		if cn.ID != id {
			out.Connections = append(out.Connections, cn)
		}
	}
	return out, nil
}

func (s Settings) UsesPreset(id ident.PresetID) bool {
	for _, b := range s.ModeDefaults {
		if b.UsesPreset(id) {
			return true
		}
	}
	return false
}

func (s Settings) WithModeDefault(mode world.NarratorMode, p preset.Preset) (Settings, error) {
	if !mode.Valid() {
		return Settings{}, errtext.Wrapf(errtext.ErrInvalidInput, "unknown narrator mode %q", mode)
	}
	if err := p.CheckSlot(p.Type, mode); err != nil {
		return Settings{}, err
	}
	b := s.ModeDefaults[mode]
	if err := b.SetPreset(p.Type, p.ID); err != nil {
		return Settings{}, err
	}
	out := s
	out.ModeDefaults = cloneModeDefaults(s.ModeDefaults)
	if out.ModeDefaults == nil {
		out.ModeDefaults = map[world.NarratorMode]ModePresetBundle{}
	}
	out.ModeDefaults[mode] = b
	return out, nil
}

func PresetLookup(presets []preset.Preset) func(ident.PresetID) (preset.Preset, error) {
	byID := make(map[ident.PresetID]preset.Preset, len(presets))
	for _, p := range presets {
		byID[p.ID] = p
	}
	return func(id ident.PresetID) (preset.Preset, error) {
		p, ok := byID[id]
		if !ok {
			return preset.Preset{}, errtext.Wrapf(errtext.ErrNotFound, "preset %q", id)
		}
		return p, nil
	}
}

func (s Settings) PresetsOf(mode world.NarratorMode) (ModePresetBundle, bool) {
	bundle, ok := s.ModeDefaults[mode]
	return bundle, ok
}

var ErrNoConnection = errors.New("no Connection exists; add one in Settings")

var errSlotConnectionMissing = errors.New("a Role names a Connection that the settings do not hold")

// FillEmptyFromFirstConnection fills empty Narrator and Quantifier slots with the first Connection.
func (s ConnectionSlots) FillEmptyFromFirstConnection(conns []Connection) ConnectionSlots {
	if len(conns) == 0 {
		return s
	}
	if s.Narration == "" {
		s.Narration = conns[0].ID
	}
	if s.Quantifier == "" {
		s.Quantifier = conns[0].ID
	}
	return s
}

// WithConnection returns a copy holding c. The first Connection fills the Narrator and Quantifier slots.
func (s Settings) WithConnection(c Connection) Settings {
	out := s
	out.Connections = append(slices.Clone(s.Connections), c)
	out.Slots = out.Slots.FillEmptyFromFirstConnection(out.Connections)
	return out
}

// WithInitialConnections fills Connections and slots from defaults when s has no
// Connection, leaving every other field of s unchanged, and reports whether it changed s.
func (s Settings) WithInitialConnections(defaults Settings) (Settings, bool) {
	if len(s.Connections) > 0 || len(defaults.Connections) == 0 {
		return s, false
	}
	out := s
	out.Connections = slices.Clone(defaults.Connections)
	out.Slots = defaults.Slots
	return out, true
}

func (s Settings) IsZero() bool {
	return len(s.Connections) == 0 && s.Slots == ConnectionSlots{} && s.TextCheck.Mode == ""
}

// Fails on Settings that would otherwise fail in the middle of a generation.
func (s Settings) Check() error {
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
		if err := connection.CheckAddress(); err != nil {
			return fmt.Errorf("connection %q: %w", connection.ID, err)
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
		if len(s.Connections) == 0 && slot.id == "" {
			continue
		}
		if !ids[slot.id] && (slot.id != "" || !slot.optional) {
			return fmt.Errorf("the %s connection %q is not in the list of connections", slot.name, slot.id)
		}
	}
	if s.TextCheck.Mode != "" {
		if _, err := ParseTextCheckMode(string(s.TextCheck.Mode)); err != nil {
			return err
		}
	}
	for mode := range s.ModeDefaults {
		if !mode.Valid() {
			return fmt.Errorf("mode default has unknown narrator mode %q", mode)
		}
	}
	return nil
}

func (s Settings) CheckModeDefaults(lookup func(ident.PresetID) (preset.Preset, error)) error {
	for mode, bundle := range s.ModeDefaults {
		if !mode.Valid() {
			return errtext.Wrapf(errtext.ErrInvalidInput, "mode default has unknown narrator mode %q", mode)
		}
		if err := bundle.Check(mode, lookup); err != nil {
			return err
		}
	}
	return nil
}
