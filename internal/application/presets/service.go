// Package presets manages custom and built-in prompt presets: validation,
// copy-on-edit creation and updates, duplication, and atomic deletion.
package presets

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// CreateInput carries the fields submitted to create a custom prompt preset.
type CreateInput struct {
	Name         string
	Type         string // lowercase wire name: system, quantifier, impersonate, or options
	Role         string
	Instructions string
	WritingStyle string
	OutputFormat string
	// AllowedModes selects permitted Narrator Modes; nil defaults to both modes.
	AllowedModes   []world.NarratorMode
	OptionCount    *int
	ResponseLength string // optional; empty leaves ResponseLength unset
}

// UpdateInput carries the fields submitted to edit a custom prompt preset.
// Type is intentionally absent so updates always keep the stored preset type.
type UpdateInput struct {
	Name         string
	Role         string
	Instructions string
	WritingStyle string
	OutputFormat string
	// AllowedModes replaces permitted Narrator Modes when non-nil; nil preserves stored modes.
	AllowedModes []world.NarratorMode
	// OptionCount replaces stored OptionCount when non-nil; nil preserves it.
	OptionCount *int
	// ResponseLength replaces stored ResponseLength when non-empty; empty preserves it.
	ResponseLength string
}

// Service coordinates prompt preset operations over ports.Store.
type Service struct {
	store ports.Store
	mu    sync.Mutex
	newID func() ident.PresetID
}

// New constructs a preset Service over store. Store.Options.OnCommit notifies the revision ledger.
func New(store ports.Store) *Service {
	return &Service{
		store: store,
		newID: randomPresetID,
	}
}

func randomPresetID() ident.PresetID {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("presets: generate preset id: %v", err))
	}
	return ident.PresetID("preset-" + hex.EncodeToString(b[:]))
}

func cloneIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func normalizeAllowedModes(modes []world.NarratorMode) ([]world.NarratorMode, error) {
	if len(modes) == 0 {
		return nil, fmt.Errorf("%w: preset needs at least one allowed mode", errtext.ErrInvalidInput)
	}
	out := make([]world.NarratorMode, 0, len(modes))
	for _, m := range modes {
		if !m.Valid() {
			return nil, fmt.Errorf("%w: unknown narrator mode %q", errtext.ErrInvalidInput, m)
		}
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out, nil
}

func bothModes() []world.NarratorMode {
	return []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
}

// ListByType returns all built-in and custom presets matching kind ordered by ID.
func (s *Service) ListByType(ctx context.Context, kind preset.Type) ([]preset.Preset, error) {
	all, err := s.store.Presets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]preset.Preset, 0)
	for _, p := range all {
		if p.Type == kind {
			out = append(out, p)
		}
	}
	return out, nil
}

// Get returns one built-in or custom preset by ID.
func (s *Service) Get(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	return s.store.Preset(ctx, id)
}

// Editable loads a preset and refuses built-in presets with ErrReadOnly.
func (s *Service) Editable(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	p, err := s.store.Preset(ctx, id)
	if err != nil {
		return preset.Preset{}, err
	}
	if err := EnsureEditable(p); err != nil {
		return preset.Preset{}, err
	}
	return p, nil
}

// EnsureEditable refuses built-in presets so callers never mutate shipped resources.
func EnsureEditable(p preset.Preset) error {
	if p.IsDefault {
		return fmt.Errorf("%w: Cannot edit default presets", errtext.ErrReadOnly)
	}
	return nil
}

// Create validates input and persists a new custom preset.
func (s *Service) Create(ctx context.Context, in CreateInput) (preset.Preset, error) {
	kind, err := preset.ParseType(in.Type)
	if err != nil {
		return preset.Preset{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	respLen, err := preset.ParseResponseLength(in.ResponseLength)
	if err != nil {
		return preset.Preset{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	if strings.TrimSpace(in.Name) == "" {
		return preset.Preset{}, fmt.Errorf("%w: Preset name cannot be empty", errtext.ErrInvalidInput)
	}
	modes := bothModes()
	if in.AllowedModes != nil {
		modes, err = normalizeAllowedModes(in.AllowedModes)
		if err != nil {
			return preset.Preset{}, err
		}
	}
	p := preset.Preset{
		ID:             s.newID(),
		Name:           in.Name,
		Type:           kind,
		Role:           in.Role,
		Instructions:   in.Instructions,
		WritingStyle:   in.WritingStyle,
		OutputFormat:   in.OutputFormat,
		AllowedModes:   modes,
		IsDefault:      false,
		OptionCount:    cloneIntPtr(in.OptionCount),
		ResponseLength: respLen,
	}
	if err := p.Validate(); err != nil {
		return preset.Preset{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.SavePreset(ctx, p); err != nil {
		return preset.Preset{}, err
	}
	return p, nil
}

// Update edits a custom preset while preserving its stored Type and any omitted fields.
func (s *Service) Update(ctx context.Context, id ident.PresetID, in UpdateInput) (preset.Preset, error) {
	respLen, err := preset.ParseResponseLength(in.ResponseLength)
	if err != nil {
		return preset.Preset{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	if strings.TrimSpace(in.Name) == "" {
		return preset.Preset{}, fmt.Errorf("%w: Preset name cannot be empty", errtext.ErrInvalidInput)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.Editable(ctx, id)
	if err != nil {
		return preset.Preset{}, err
	}
	cur.Name = in.Name
	cur.Role = in.Role
	cur.Instructions = in.Instructions
	cur.WritingStyle = in.WritingStyle
	cur.OutputFormat = in.OutputFormat
	if in.AllowedModes != nil {
		modes, err := normalizeAllowedModes(in.AllowedModes)
		if err != nil {
			return preset.Preset{}, err
		}
		cur.AllowedModes = modes
	}
	if in.OptionCount != nil {
		cur.OptionCount = cloneIntPtr(in.OptionCount)
	}
	if in.ResponseLength != "" {
		cur.ResponseLength = respLen
	}
	if err := cur.Validate(); err != nil {
		return preset.Preset{}, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	if err := s.store.SavePreset(ctx, cur); err != nil {
		return preset.Preset{}, err
	}
	return cur, nil
}

// Duplicate creates a custom copy of a built-in or custom preset using "<name> (Copy)" or
// "<name> (Copy N)" to keep sibling names unique within the preset category.
func (s *Service) Duplicate(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	src, err := s.store.Preset(ctx, id)
	if err != nil {
		return preset.Preset{}, err
	}
	const maxAttempts = 64
	for range maxAttempts {
		siblings, err := s.ListByType(ctx, src.Type)
		if err != nil {
			return preset.Preset{}, err
		}
		copyPreset := preset.Preset{
			ID:             s.newID(),
			Name:           nextCopyName(siblings, src),
			Type:           src.Type,
			Role:           src.Role,
			Instructions:   src.Instructions,
			WritingStyle:   src.WritingStyle,
			OutputFormat:   src.OutputFormat,
			AllowedModes:   slices.Clone(src.AllowedModes),
			IsDefault:      false,
			Parameters:     src.Parameters.Clone(),
			OptionCount:    cloneIntPtr(src.OptionCount),
			ResponseLength: src.ResponseLength,
		}
		err = s.store.SavePreset(ctx, copyPreset)
		if errors.Is(err, errtext.ErrDuplicateName) {
			continue
		}
		if err != nil {
			return preset.Preset{}, err
		}
		return copyPreset, nil
	}
	return preset.Preset{}, fmt.Errorf("%w: could not allocate unique copy name for %q", errtext.ErrDuplicateName, src.Name)
}

func nextCopyName(siblings []preset.Preset, src preset.Preset) string {
	base := src.Name + " (Copy)"
	if preset.NameAvailable(siblings, src.Type, base, "") {
		return base
	}
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s (Copy %d)", src.Name, n)
		if preset.NameAvailable(siblings, src.Type, candidate, "") {
			return candidate
		}
	}
}

// Delete removes a custom preset atomically inside one storage transaction.
// Built-in, mode-default, and Game-usage checks run inside Store.DeletePreset so concurrent
// Game creation, Game settings updates, and Mode default changes cannot leave a dangling ID.
func (s *Service) Delete(ctx context.Context, id ident.PresetID) error {
	return s.store.DeletePreset(ctx, id)
}

// Unusable says why a Game cannot use the presets of chosen: the library lacks one, one is of
// another type than the place it is chosen for, or its Narrator Mode is not allowed. It is empty
// when the Game can. A preset that stays as it is in base passes while the Narrator Mode stays
// too, so a Game keeps a preset that was deleted.
func Unusable(ctx context.Context, store ports.Store, base, chosen story.GameSettings) (string, error) {
	modeChanged := chosen.NarratorMode != base.NarratorMode
	held := base.Presets.Slots()
	for i, slot := range chosen.Presets.Slots() {
		if slot.ID == held[i].ID && !modeChanged {
			continue
		}
		p, err := store.Preset(ctx, slot.ID)
		if errors.Is(err, errtext.ErrNotFound) {
			return "Preset not found: " + string(slot.ID), nil
		}
		if err != nil {
			return "", err
		}
		if p.Type != slot.Type {
			return fmt.Sprintf("Preset '%s' is of type %s and cannot be used for %s", p.Name, p.Type.Label(), slot.Type.Label()), nil
		}
		if !p.Allows(chosen.NarratorMode) {
			return fmt.Sprintf("Preset not allowed for %s mode: %s", chosen.NarratorMode, p.Name), nil
		}
	}
	return "", nil
}
