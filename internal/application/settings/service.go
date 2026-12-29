// Package settings implements app-wide Settings operations: Connection CRUD,
// slot assignments, text-check mode updates, API-key warnings, and Connection tests.
package settings

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	errContextWindow = "Context window must be a positive whole number, or empty for the provider default"
	errHistorySize   = "History size must be a positive whole number, or empty for the default"
	errMaxOutput     = "Max output tokens must be a positive whole number, or empty for the default"
	errCallTimeout   = "Timeout must be a positive whole number of seconds, or empty for the default"
)

// ConnectionInput carries raw form values for adding, editing, or testing a Connection.
type ConnectionInput struct {
	Name              string
	Provider          string
	Model             string
	APIKey            string
	BaseURL           string
	MaxContextTokens  string
	MaxHistoryTokens  string
	MaxOutputTokens   string
	CallTimeoutSecs   string
	ReasoningEffort   string
	SingleUserMessage bool
	ProviderOrder     string
	PinProviderOrder  bool
}

// ToConnection validates and converts form input into a domain Connection.
func (in ConnectionInput) ToConnection(id ident.ConnectionID) (settings.Connection, error) {
	provider, err := settings.ParseProvider(in.Provider)
	if err != nil {
		return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	maxContext, err := settings.ParseOptionalPositiveInt(in.MaxContextTokens, errContextWindow)
	if err != nil {
		return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	maxHistory, err := settings.ParseOptionalPositiveInt(in.MaxHistoryTokens, errHistorySize)
	if err != nil {
		return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	maxOutput, err := settings.ParseOptionalPositiveInt(in.MaxOutputTokens, errMaxOutput)
	if err != nil {
		return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	timeoutSecs, err := settings.ParseOptionalPositiveInt(in.CallTimeoutSecs, errCallTimeout)
	if err != nil {
		return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	effort, err := settings.ParseReasoningEffort(in.ReasoningEffort)
	if err != nil {
		return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	return settings.Connection{
		ID:                id,
		Name:              strings.TrimSpace(in.Name),
		Provider:          provider,
		Model:             in.Model,
		APIKey:            strings.TrimSpace(in.APIKey),
		BaseURL:           strings.TrimSpace(in.BaseURL),
		SingleUserMessage: in.SingleUserMessage,
		MaxContextTokens:  maxContext,
		MaxHistoryTokens:  maxHistory,
		MaxOutputTokens:   maxOutput,
		CallTimeoutSecs:   timeoutSecs,
		ReasoningEffort:   effort,
		ProviderOrder:     settings.ParseProviderOrder(in.ProviderOrder),
		PinProviderOrder:  in.PinProviderOrder,
	}, nil
}

// MissingAPIKeyWarning reports a slot-assigned Connection that lacks a usable API key.
type MissingAPIKeyWarning struct {
	ConnectionID ident.ConnectionID
	Message      string
}

// Service serializes Settings read-modify-write updates over ports.Store.
type Service struct {
	store                   ports.Store
	env                     calls.Env
	forceStopStoringPrompts bool
	mu                      sync.Mutex
	newID                   func() ident.ConnectionID
}

// New constructs a Settings Service reading provider env vars from env.
func New(store ports.Store, env calls.Env) *Service {
	if env == nil {
		env = func(string) string { return "" }
	}
	return &Service{
		store: store,
		env:   env,
		newID: randomConnectionID,
	}
}

// WithForceStopStoringPrompts configures whether the Instance file forces prompt storage off.
func (s *Service) WithForceStopStoringPrompts(forced bool) *Service {
	s.forceStopStoringPrompts = forced
	return s
}

// ForceStopStoringPrompts reports whether the Instance file forces prompt storage off.
func (s *Service) ForceStopStoringPrompts() bool {
	return s.forceStopStoringPrompts
}

func randomConnectionID() ident.ConnectionID {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("settings: generate connection id: %v", err))
	}
	return ident.ConnectionID("conn-" + hex.EncodeToString(b[:]))
}

// Get returns the current app-wide Settings.
func (s *Service) Get(ctx context.Context) (settings.Settings, error) {
	return s.store.Settings(ctx)
}

// AddConnection validates and appends a new Connection.
func (s *Service) AddConnection(ctx context.Context, input ConnectionInput) (settings.Connection, error) {
	conn, err := input.ToConnection(s.newID())
	if err != nil {
		return settings.Connection{}, err
	}
	if conn.Name == "" {
		return settings.Connection{}, fmt.Errorf("%w: Connection name cannot be empty", errtext.ErrInvalidInput)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return settings.Connection{}, err
	}
	if !settings.NameAvailable(cfg.Connections, conn.Name, "") {
		return settings.Connection{}, fmt.Errorf("%w: A connection named '%s' already exists", errtext.ErrDuplicateName, conn.Name)
	}
	cfg.Connections = append(cfg.Connections, conn)
	if err := s.store.SaveSettings(ctx, cfg); err != nil {
		return settings.Connection{}, err
	}
	return conn, nil
}

// UpdateConnection validates and replaces an existing Connection in place.
func (s *Service) UpdateConnection(ctx context.Context, id ident.ConnectionID, input ConnectionInput) (settings.Connection, error) {
	replacement, err := input.ToConnection(id)
	if err != nil {
		return settings.Connection{}, err
	}
	if replacement.Name == "" {
		return settings.Connection{}, fmt.Errorf("%w: Connection name cannot be empty", errtext.ErrInvalidInput)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return settings.Connection{}, err
	}
	idx := -1
	for i, c := range cfg.Connections {
		if c.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return settings.Connection{}, fmt.Errorf("%w: Connection not found", errtext.ErrNotFound)
	}
	if !settings.NameAvailable(cfg.Connections, replacement.Name, id) {
		return settings.Connection{}, fmt.Errorf("%w: A connection named '%s' already exists", errtext.ErrDuplicateName, replacement.Name)
	}
	cfg.Connections[idx] = replacement
	if err := s.store.SaveSettings(ctx, cfg); err != nil {
		return settings.Connection{}, err
	}
	return replacement, nil
}

// DeleteConnection removes a Connection unless it is the last one or used by Narration/Quantifier.
// Optional Impersonate and Options slots naming id are cleared atomically by the store.
func (s *Service) DeleteConnection(ctx context.Context, id ident.ConnectionID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return err
	}
	if refusal := cfg.DeleteRefusal(id); refusal != nil {
		switch refusal.Kind {
		case settings.RefusalNotFound:
			return fmt.Errorf("%w: %s", errtext.ErrNotFound, refusal.Message())
		case settings.RefusalLastConnection, settings.RefusalInUse:
			return fmt.Errorf("%w: %s", errtext.ErrInUse, refusal.Message())
		}
	}
	return s.store.DeleteConnection(ctx, id)
}

// setSlot stores id in the slot that assign writes. Only an optional slot can be emptied.
func (s *Service) setSlot(ctx context.Context, id ident.ConnectionID, optional bool, assign func(*settings.ConnectionSlots, ident.ConnectionID)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return err
	}
	if _, ok := cfg.Connection(id); !ok && (id != "" || !optional) {
		return fmt.Errorf("%w: Connection not found", errtext.ErrNotFound)
	}
	assign(&cfg.Slots, id)
	return s.store.SaveSettings(ctx, cfg)
}

// SetNarrator assigns the required Narration Connection slot.
func (s *Service) SetNarrator(ctx context.Context, id ident.ConnectionID) error {
	return s.setSlot(ctx, id, false, func(slots *settings.ConnectionSlots, cid ident.ConnectionID) {
		slots.Narration = cid
	})
}

// SetQuantifier assigns the required Quantifier Connection slot.
func (s *Service) SetQuantifier(ctx context.Context, id ident.ConnectionID) error {
	return s.setSlot(ctx, id, false, func(slots *settings.ConnectionSlots, cid ident.ConnectionID) {
		slots.Quantifier = cid
	})
}

// SetObjectiveCheck assigns the optional Objective check Connection slot. An empty id empties it,
// which means the Quantifier Connection.
func (s *Service) SetObjectiveCheck(ctx context.Context, id ident.ConnectionID) error {
	return s.setSlot(ctx, id, true, func(slots *settings.ConnectionSlots, cid ident.ConnectionID) {
		slots.ObjectiveCheck = cid
	})
}

// SetTextCheckMode strictly validates raw and stores the text-check mode.
// Unrecognized or empty values are refused with ErrInvalidInput rather than defaulting.
func (s *Service) SetTextCheckMode(ctx context.Context, raw string) error {
	mode, err := settings.ParseTextCheckMode(raw)
	if err != nil {
		return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return err
	}
	cfg.TextCheck.Mode = mode
	return s.store.SaveSettings(ctx, cfg)
}

// SetPromptStorage sets StopStoringPrompts and, when enabling with purge, clears stored prompts,
// replies, parsed text, and raw error details from existing LLM messages.
func (s *Service) SetPromptStorage(ctx context.Context, stop, purge bool) (int, error) {
	if s.forceStopStoringPrompts {
		return 0, fmt.Errorf("%w: Prompt storage is forced off by the instance file", errtext.ErrInvalidInput)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return 0, err
	}
	cfg.StopStoringPrompts = stop
	if err := s.store.SaveSettings(ctx, cfg); err != nil {
		return 0, err
	}
	if stop && purge {
		return s.store.PurgeLLMPrompts(ctx, calls.SafeErrorText)
	}
	return 0, nil
}

// PurgeStoredPrompts clears stored prompts, replies, parsed text, and raw error details from
// all existing LLM messages.
func (s *Service) PurgeStoredPrompts(ctx context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.PurgeLLMPrompts(ctx, calls.SafeErrorText)
}

// SetModeDefault makes the preset the default of its type for mode. It is here, and not with the
// presets, because every change of the Settings must take the same lock: the others write back the
// whole record that they read.
func (s *Service) SetModeDefault(ctx context.Context, mode world.NarratorMode, presetID ident.PresetID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.store.SetModeDefault(ctx, mode, presetID)
	if errors.Is(err, errtext.ErrPresetModeNotAllowed) {
		return fmt.Errorf("%w: Preset not allowed for %s mode", errtext.ErrPresetModeNotAllowed, mode)
	}
	return err
}

// MissingAPIKeys returns one warning per unique slot-assigned Connection that lacks a usable key
// under env.
func MissingAPIKeys(cfg settings.Settings, env calls.Env) []MissingAPIKeyWarning {
	if env == nil {
		env = func(string) string { return "" }
	}
	var warnings []MissingAPIKeyWarning
	for _, conn := range cfg.SlotConnections() {
		if err := calls.CheckKey(conn, env); err != nil {
			warnings = append(warnings, MissingAPIKeyWarning{
				ConnectionID: conn.ID,
				Message:      err.Error(),
			})
		}
	}
	return warnings
}
