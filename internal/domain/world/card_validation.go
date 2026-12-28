package world

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// MaxCardKeyLen is the maximum length of a Character, Persona or Trigger key.
const MaxCardKeyLen = 64

// CardPrepareErrorKind distinguishes invalid input from a name collision on a card save.
type CardPrepareErrorKind int

const (
	// CardPrepareInvalid indicates a malformed or empty card field.
	CardPrepareInvalid CardPrepareErrorKind = iota + 1
	// CardPrepareAlreadyExists indicates a case-insensitive trimmed name collision in the same scope.
	CardPrepareAlreadyExists
)

// CardPrepareError reports a card sheet validation or uniqueness failure.
type CardPrepareError struct {
	Kind    CardPrepareErrorKind
	Message string
}

func (e *CardPrepareError) Error() string { return e.Message }

// NamedCard pairs a card's key with its display name for uniqueness checks.
type NamedCard struct {
	Key  string
	Name string
}

// IsValidCardKey checks ^[a-z][a-z0-9_]{0,63}$.
func IsValidCardKey(key string) bool {
	if len(key) == 0 || len(key) > MaxCardKeyLen {
		return false
	}
	if key[0] < 'a' || key[0] > 'z' {
		return false
	}
	for i := 1; i < len(key); i++ {
		b := key[i]
		isLower := b >= 'a' && b <= 'z'
		isDigit := b >= '0' && b <= '9'
		if !isLower && !isDigit && b != '_' {
			return false
		}
	}
	return true
}

// ValidateCardKey enforces the shared key rule for Characters, Personas and Triggers.
func ValidateCardKey(key, kindLabel string) (string, error) {
	if key == "" {
		return "", errtext.Errorf("%s key cannot be empty.", kindLabel)
	}
	if !IsValidCardKey(key) {
		return "", errtext.Errorf(
			"%s key must start with a lowercase letter and use only lowercase letters, digits, and underscores (max %d characters).",
			kindLabel, MaxCardKeyLen,
		)
	}
	return key, nil
}

// CardScopePhrase describes where a card name must be unique.
func CardScopePhrase(worldName string) string {
	if worldName != "" {
		return "in " + worldName
	}
	return "among Free Personas"
}

// ValidateCardName trims name and rejects empty values.
func ValidateCardName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errtext.New("Name cannot be empty")
	}
	return trimmed, nil
}

// NameIsAvailable reports whether candidate does not collide (case-insensitively after trimming)
// with any card in existing other than exceptKey.
func NameIsAvailable(existing []NamedCard, candidate, exceptKey string) bool {
	want := strings.ToLower(strings.TrimSpace(candidate))
	for _, item := range existing {
		if exceptKey != "" && item.Key == exceptKey {
			continue
		}
		if strings.ToLower(strings.TrimSpace(item.Name)) == want {
			return false
		}
	}
	return true
}

// EnsureUniqueCardName returns a human-readable collision error when candidate is already used.
func EnsureUniqueCardName(existing []NamedCard, candidate, exceptKey, kindLabel, scopePhrase string) error {
	if !NameIsAvailable(existing, candidate, exceptKey) {
		return errtext.Errorf("A %s named '%s' already exists %s", kindLabel, strings.TrimSpace(candidate), scopePhrase)
	}
	return nil
}

// PrepareCardSheet validates and normalizes a Character or Persona CardSheet before persistence.
// Pass an empty exceptKey for a create.
func PrepareCardSheet(exceptKey string, sheet CardSheet, samePlace []NamedCard, kindLabel, scopePhrase string) (CardSheet, error) {
	name, err := ValidateCardName(sheet.Name)
	if err != nil {
		return CardSheet{}, &CardPrepareError{Kind: CardPrepareInvalid, Message: err.Error()}
	}
	if err := EnsureUniqueCardName(samePlace, name, exceptKey, kindLabel, scopePhrase); err != nil {
		return CardSheet{}, &CardPrepareError{Kind: CardPrepareAlreadyExists, Message: err.Error()}
	}
	sheet.Name = name
	return sheet, nil
}

// CleanInventory splits raw by line, trims whitespace, and drops blank lines.
func CleanInventory(raw string) []string {
	lines := strings.Split(raw, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// ParseRelationshipsJSON decodes a relationship list JSON field; blank input yields an empty slice.
func ParseRelationshipsJSON(raw string) ([]Relationship, error) {
	if strings.TrimSpace(raw) == "" {
		return []Relationship{}, nil
	}
	var rels []Relationship
	if err := json.Unmarshal([]byte(raw), &rels); err != nil || rels == nil {
		return nil, errtext.New("Relationships field is malformed")
	}
	return rels, nil
}

// ValidateAndCleanRelationships trims relationship rows, drops blank pairs, and rejects missing
// targets, missing descriptions, self-relationships, and duplicate targets.
func ValidateAndCleanRelationships(selfKey ident.CharacterID, relationships []Relationship) ([]Relationship, error) {
	seen := make(map[ident.CharacterID]struct{}, len(relationships))
	cleaned := make([]Relationship, 0, len(relationships))
	for _, rel := range relationships {
		with := ident.CharacterID(strings.TrimSpace(string(rel.With)))
		staticText := strings.TrimSpace(rel.Static)
		if with == "" && staticText == "" {
			continue
		}
		if with == "" {
			return nil, errtext.New("Choose a Character for each relationship")
		}
		if staticText == "" {
			return nil, errtext.Errorf("Relationship with '%s' needs a description", with)
		}
		if with == selfKey {
			return nil, errtext.New("A Character cannot have a relationship with herself")
		}
		if _, dup := seen[with]; dup {
			return nil, errtext.Errorf("Duplicate relationship with '%s'", with)
		}
		seen[with] = struct{}{}
		cleaned = append(cleaned, Relationship{With: with, Static: staticText})
	}
	return cleaned, nil
}

// SortByNameThenKey sorts list stably by lowercase name, breaking ties by key ascending.
func SortByNameThenKey[T any](list []T, nameAndKey func(T) (string, string)) {
	sort.SliceStable(list, func(i, j int) bool {
		ni, ki := nameAndKey(list[i])
		nj, kj := nameAndKey(list[j])
		if a, b := strings.ToLower(ni), strings.ToLower(nj); a != b {
			return a < b
		}
		return ki < kj
	})
}
