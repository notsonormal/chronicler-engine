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

type ConnectionInput struct {
	ConnectionID      string
	Name              string
	Provider          string
	Model             string
	APIKey            string
	ClearAPIKey       bool
	BaseURL           string
	MaxContextTokens  string
	MaxHistoryTokens  string
	MaxOutputTokens   string
	CallTimeoutSecs   string
	ReasoningEffort   string
	SingleUserMessage bool
	ProviderOrder     string
	PinProviderOrder  bool
	StructuredAnswers bool
}

func (in ConnectionInput) ToConnection(id ident.ConnectionID) (settings.Connection, error) {
	if in.ClearAPIKey && strings.TrimSpace(in.APIKey) != "" {
		return settings.Connection{}, fmt.Errorf("%w: Enter a new API key or clear the stored one, not both", errtext.ErrInvalidInput)
	}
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
	conn := settings.Connection{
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
		StructuredAnswers: in.StructuredAnswers,
	}
	if err := conn.CheckAddress(); err != nil {
		return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	return conn, nil
}

type MissingAPIKeyWarning struct {
	ConnectionID ident.ConnectionID
	Message      string
}

type Service struct {
	store                   ports.Store
	env                     calls.Env
	demo                    calls.DemoKey
	forceStopStoringPrompts bool
	browserStorageMode      bool
	mu                      sync.Mutex
	newID                   func() ident.ConnectionID
}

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

func (s *Service) WithForceStopStoringPrompts(forced bool) *Service {
	s.forceStopStoringPrompts = forced
	return s
}

func (s *Service) WithBrowserStorageMode(enabled bool) *Service {
	s.browserStorageMode = enabled
	return s
}

func (s *Service) WithDemo(demo calls.DemoKey) *Service {
	s.demo = demo
	return s
}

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

func (s *Service) Get(ctx context.Context) (settings.Settings, error) {
	return s.store.Settings(ctx)
}

func (s *Service) AddConnection(ctx context.Context, input ConnectionInput) (settings.Connection, error) {
	conn, err := input.ToConnection(s.newID())
	if err != nil {
		return settings.Connection{}, err
	}
	if conn.Name == "" {
		return settings.Connection{}, fmt.Errorf("%w: Connection name cannot be empty", errtext.ErrInvalidInput)
	}
	if s.demo.Policy.Enabled {
		if err := s.demo.Policy.ValidateVisitorConnection(conn); err != nil {
			return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
		}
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

func (s *Service) UpdateConnection(ctx context.Context, id ident.ConnectionID, input ConnectionInput) (settings.Connection, error) {
	if s.demo.Policy.IsLockedConnection(id) {
		return settings.Connection{}, fmt.Errorf("%w: The demo connection cannot be edited", errtext.ErrInvalidInput)
	}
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
	existing := cfg.Connections[idx]
	if replacement.APIKey == "" && !input.ClearAPIKey &&
		replacement.Provider == existing.Provider &&
		strings.TrimSpace(replacement.BaseURL) == strings.TrimSpace(existing.BaseURL) {
		replacement.APIKey = existing.APIKey
	}
	if s.demo.Policy.Enabled {
		if err := s.demo.Policy.ValidateVisitorConnection(replacement); err != nil {
			return settings.Connection{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
		}
	}
	cfg.Connections[idx] = replacement
	if err := s.store.SaveSettings(ctx, cfg); err != nil {
		return settings.Connection{}, err
	}
	return replacement, nil
}

func (s *Service) DeleteConnection(ctx context.Context, id ident.ConnectionID) error {
	if s.demo.Policy.IsLockedConnection(id) {
		return fmt.Errorf("%w: The demo connection cannot be deleted", errtext.ErrInvalidInput)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.store.Settings(ctx)
	if err != nil {
		return err
	}
	if refusal := cfg.DeleteRefusal(id); refusal != nil {
		return refusal.Err()
	}
	return s.store.DeleteConnection(ctx, id)
}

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

func (s *Service) SetNarrator(ctx context.Context, id ident.ConnectionID) error {
	return s.setSlot(ctx, id, false, func(slots *settings.ConnectionSlots, cid ident.ConnectionID) {
		slots.Narration = cid
	})
}

func (s *Service) SetQuantifier(ctx context.Context, id ident.ConnectionID) error {
	return s.setSlot(ctx, id, false, func(slots *settings.ConnectionSlots, cid ident.ConnectionID) {
		slots.Quantifier = cid
	})
}

func (s *Service) SetObjectiveCheck(ctx context.Context, id ident.ConnectionID) error {
	return s.setSlot(ctx, id, true, func(slots *settings.ConnectionSlots, cid ident.ConnectionID) {
		slots.ObjectiveCheck = cid
	})
}

func (s *Service) SetTextCheckMode(ctx context.Context, raw string) error {
	if s.demo.Policy.Enabled {
		return fmt.Errorf("%w: Text check is disabled in demo mode", errtext.ErrInvalidInput)
	}
	mode, err := settings.ParseTextCheckMode(raw)
	if err != nil {
		return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	if s.browserStorageMode && mode.Enabled() {
		return fmt.Errorf("%w: Text check is unavailable in browser storage mode", errtext.ErrInvalidInput)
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

func (s *Service) SetPromptStorage(ctx context.Context, stop, purge bool) (int, error) {
	if s.forceStopStoringPrompts {
		return 0, fmt.Errorf("%w: Prompt storage is forced off by the server config", errtext.ErrInvalidInput)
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

func (s *Service) PurgeStoredPrompts(ctx context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.PurgeLLMPrompts(ctx, calls.SafeErrorText)
}

// Lives on settings.Service so it shares s.mu with full-record Settings writes.
func (s *Service) SetModeDefault(ctx context.Context, mode world.NarratorMode, presetID ident.PresetID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.store.SetModeDefault(ctx, mode, presetID)
	if errors.Is(err, errtext.ErrPresetModeNotAllowed) {
		return fmt.Errorf("%w: Preset not allowed for %s mode", errtext.ErrPresetModeNotAllowed, mode)
	}
	return err
}

func MissingAPIKeys(cfg settings.Settings, env calls.Env, demo calls.DemoKey) []MissingAPIKeyWarning {
	if env == nil {
		env = func(string) string { return "" }
	}
	var warnings []MissingAPIKeyWarning
	for _, conn := range cfg.SlotConnections() {
		if _, err := calls.ResolveKey(conn, env, demo); err != nil {
			warnings = append(warnings, MissingAPIKeyWarning{
				ConnectionID: conn.ID,
				Message:      err.Error(),
			})
		}
	}
	return warnings
}
