// Package catalogue manages authored Worlds, Characters, Personas, Triggers and uploaded
// images over ports.Store, enforcing shared validation, copy-on-edit and tombstone rules.
package catalogue

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// CopyTarget describes one destination offered by a Character or Persona copy dialog.
// An empty WorldKey denotes Free Personas.
type CopyTarget struct {
	WorldKey ident.WorldKey
	Label    string
}

// CopyPlace names the World (or Free Personas, when IsWorld is false) that owns a card.
type CopyPlace struct {
	IsWorld   bool
	WorldKey  ident.WorldKey
	WorldName string
}

// CopyContext supplies the copy dialog for a Character or Persona.
type CopyContext struct {
	SourcePlace CopyPlace
	SourceKey   string
	SourceName  string
	Targets     []CopyTarget
}

// CopyKeyRule chooses whether a copy reuses the base key when available or always takes a suffix.
type CopyKeyRule int

const (
	// KeepBaseIfFree keeps the source key when free in the target World (used for Characters).
	KeepBaseIfFree CopyKeyRule = iota
	// AlwaysSuffix always appends _2, _3, ... because Persona keys are globally unique.
	AlwaysSuffix
)

// PersonaPlaceLabel returns the display line describing where a Persona belongs.
func PersonaPlaceLabel(worldName string) string {
	if worldName != "" {
		return "World Persona of " + worldName
	}
	return "Free Persona (no World)"
}

// ChooseCopyKey picks the first candidate key accepted by isTaken, truncating the prefix to fit
// world.MaxCardKeyLen and stripping trailing underscores before the numeric suffix.
func ChooseCopyKey(base string, rule CopyKeyRule, isTaken func(string) (bool, error)) (string, error) {
	if rule == KeepBaseIfFree {
		taken, err := isTaken(base)
		if err != nil {
			return "", err
		}
		if !taken {
			return base, nil
		}
	}
	for suffix := uint64(2); ; suffix++ {
		suffixText := "_" + strconv.FormatUint(suffix, 10)
		maxPrefix := max(world.MaxCardKeyLen-len(suffixText), 0)
		runes := []rune(base)
		if len(runes) > maxPrefix {
			runes = runes[:maxPrefix]
		}
		prefix := strings.TrimRight(string(runes), "_")
		candidate := prefix + suffixText
		taken, err := isTaken(candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
}

func mapPrepareError(err error) error {
	var prep *world.CardPrepareError
	if errors.As(err, &prep) {
		if prep.Kind == world.CardPrepareAlreadyExists {
			return fmt.Errorf("%w: %s", errtext.ErrDuplicateName, prep.Message)
		}
		return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, prep.Message)
	}
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
}

func worldNotFound(key ident.WorldKey) error {
	return fmt.Errorf("%w: World %q not found", errtext.ErrNotFound, key)
}

func characterNotFound(key ident.CharacterID) error {
	return fmt.Errorf("%w: Character %q not found", errtext.ErrNotFound, key)
}

func personaNotFound(key ident.PersonaKey) error {
	return fmt.Errorf("%w: Persona %q not found", errtext.ErrNotFound, key)
}

func triggerNotFound(key ident.TriggerKey) error {
	return fmt.Errorf("%w: Trigger %q not found", errtext.ErrNotFound, key)
}

func invalid(msg string) error {
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, msg)
}
