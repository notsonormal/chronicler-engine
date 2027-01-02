package world

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

const MaxCardKeyLen = 64

type CardPrepareErrorKind int

const (
	CardPrepareInvalid CardPrepareErrorKind = iota + 1
	// CardPrepareAlreadyExists indicates a case-insensitive trimmed name collision in the same scope.
	CardPrepareAlreadyExists
)

type CardPrepareError struct {
	Kind    CardPrepareErrorKind
	Message string
}

func (e *CardPrepareError) Error() string { return e.Message }

type NamedCard struct {
	Key  string
	Name string
}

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

func CardScopePhrase(worldName string) string {
	if worldName != "" {
		return "in " + worldName
	}
	return "among Free Personas"
}

func ValidateCardName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errtext.New("Name cannot be empty")
	}
	return trimmed, nil
}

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

func EnsureUniqueCardName(existing []NamedCard, candidate, exceptKey, kindLabel, scopePhrase string) error {
	if !NameIsAvailable(existing, candidate, exceptKey) {
		return errtext.Errorf("A %s named '%s' already exists %s", kindLabel, strings.TrimSpace(candidate), scopePhrase)
	}
	return nil
}

// Pass an empty exceptKey for a create.
func PrepareCardSheet(exceptKey string, sheet CardSheet, samePlace []NamedCard, kindLabel, scopePhrase string) (CardSheet, error) {
	name, err := ValidateCardName(sheet.Name)
	if err != nil {
		return CardSheet{}, &CardPrepareError{Kind: CardPrepareInvalid, Message: err.Error()}
	}
	colour, err := ParseCardColour(sheet.Colour)
	if err != nil {
		return CardSheet{}, &CardPrepareError{Kind: CardPrepareInvalid, Message: err.Error()}
	}
	if err := EnsureUniqueCardName(samePlace, name, exceptKey, kindLabel, scopePhrase); err != nil {
		return CardSheet{}, &CardPrepareError{Kind: CardPrepareAlreadyExists, Message: err.Error()}
	}
	sheet.Name = name
	sheet.Colour = colour
	return sheet, nil
}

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

func ValidateAndCleanRelationships(selfKey ident.CharacterID, relationships []Relationship) ([]Relationship, error) {
	seen := make(map[ident.CharacterID]struct{}, len(relationships))
	seenPersona := false
	cleaned := make([]Relationship, 0, len(relationships))
	for _, rel := range relationships {
		with := ident.CharacterID(strings.TrimSpace(string(rel.With)))
		staticText := strings.TrimSpace(rel.Static)
		if rel.WithPersona {
			if with != "" {
				return nil, errtext.New("A Persona relationship cannot also name a Character")
			}
			if staticText == "" {
				return nil, errtext.New("Relationship with the Persona needs a description")
			}
			if seenPersona {
				return nil, errtext.New("Duplicate relationship with the Persona")
			}
			seenPersona = true
			cleaned = append(cleaned, Relationship{WithPersona: true, Static: staticText})
			continue
		}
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
