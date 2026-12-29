package world

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// EntryKind distinguishes a keyed Character from a keyed Lore entry.
type EntryKind string

const (
	EntryCharacter EntryKind = "character"
	EntryLore      EntryKind = "lore"
)

// Label returns the display label for an entry kind.
func (k EntryKind) Label() string {
	if k == EntryCharacter {
		return "Character"
	}
	return "Lore"
}

// LoadedEntryKey uniquely identifies a keyed Character or Lore entry.
type LoadedEntryKey struct {
	Kind        EntryKind
	CharacterID ident.CharacterID
	LoreKey     ident.LoreKey
}

// CharacterEntryKey builds a LoadedEntryKey for a Character.
func CharacterEntryKey(id ident.CharacterID) LoadedEntryKey {
	return LoadedEntryKey{Kind: EntryCharacter, CharacterID: id}
}

// LoreEntryKey builds a LoadedEntryKey for a Lore entry.
func LoreEntryKey(key ident.LoreKey) LoadedEntryKey {
	return LoadedEntryKey{Kind: EntryLore, LoreKey: key}
}

// Compare orders Character keys before Lore keys, then lexicographically by id or key.
func (k LoadedEntryKey) Compare(other LoadedEntryKey) int {
	if k.Kind != other.Kind {
		if k.Kind == EntryCharacter {
			return -1
		}
		return 1
	}
	if k.Kind == EntryCharacter {
		return cmp.Compare(k.CharacterID, other.CharacterID)
	}
	return cmp.Compare(k.LoreKey, other.LoreKey)
}

// UnpromptedEntry describes a keyed entry matched in output text that was not in the prompt.
type UnpromptedEntry struct {
	Kind EntryKind
	Key  string
	Name string
}

// CharacterMode returns the Character's configured loading mode, defaulting to always-on.
func (l Lorebook) CharacterMode(id ident.CharacterID) LoadingMode {
	for _, rule := range l.CharacterModes {
		if rule.CharacterID == id {
			if rule.Mode == LoadKeyed {
				return LoadKeyed
			}
			return LoadAlwaysOn
		}
	}
	return LoadAlwaysOn
}

// IsCharacterKeyed reports whether the Character loads by key word or Trigger.
func (l Lorebook) IsCharacterKeyed(id ident.CharacterID) bool {
	return l.CharacterMode(id) == LoadKeyed
}

// CharacterKeys returns the Character's non-blank configured keys, or DefaultCharacterKeys when
// none are configured.
func (l Lorebook) CharacterKeys(id ident.CharacterID, characterName string) []string {
	var configured []string
	for _, rule := range l.CharacterModes {
		if rule.CharacterID != id {
			continue
		}
		for _, key := range rule.Keys {
			if strings.TrimSpace(key) != "" {
				configured = append(configured, key)
			}
		}
		break
	}
	if len(configured) == 0 {
		return DefaultCharacterKeys(characterName)
	}
	return configured
}

// CharacterTags returns the Character's configured keys other than her first name and full name.
func (l Lorebook) CharacterTags(id ident.CharacterID, characterName string) []string {
	names := DefaultCharacterKeys(characterName)
	var tags []string
	for _, key := range l.CharacterKeys(id, characterName) {
		key = strings.TrimSpace(key)
		if !slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, key) }) {
			tags = append(tags, key)
		}
	}
	return tags
}

// DefaultCharacterKeys derives match keys from a Character's name: first word (when distinct)
// followed by the full trimmed name.
func DefaultCharacterKeys(characterName string) []string {
	fullName := strings.TrimSpace(characterName)
	if fullName == "" {
		return nil
	}
	fields := strings.Fields(fullName)
	if len(fields) > 0 && fields[0] != fullName {
		return []string{fields[0], fullName}
	}
	return []string{fullName}
}

// Entry looks up a Lore entry by key.
func (l Lorebook) Entry(key ident.LoreKey) (LoreEntry, bool) {
	for _, entry := range l.Entries {
		if entry.Key == key {
			return entry, true
		}
	}
	return LoreEntry{}, false
}

// IsKeyedEntry reports whether key names a keyed Character or an existing keyed Lore entry.
func (l Lorebook) IsKeyedEntry(key LoadedEntryKey) bool {
	if key.Kind == EntryCharacter {
		return l.IsCharacterKeyed(key.CharacterID)
	}
	entry, ok := l.Entry(key.LoreKey)
	return ok && entry.Mode == LoadKeyed
}

// PartitionEntries splits Lore entries into always-on and keyed slices, preserving order.
func (l Lorebook) PartitionEntries() (alwaysOn, keyed []LoreEntry) {
	for _, entry := range l.Entries {
		if entry.Mode == LoadKeyed {
			keyed = append(keyed, entry)
		} else {
			alwaysOn = append(alwaysOn, entry)
		}
	}
	return alwaysOn, keyed
}

// MatchingKeyedEntries returns all keyed Characters and Lore entries whose keys match text on
// word boundaries, deduplicated and sorted in LoadedEntryKey order.
func (l Lorebook) MatchingKeyedEntries(characters []Character, text string) []LoadedEntryKey {
	normText := normalizeForMatch(text)
	if normText == "" {
		return nil
	}
	seen := make(map[LoadedEntryKey]struct{})
	var matches []LoadedEntryKey
	add := func(key LoadedEntryKey) {
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		matches = append(matches, key)
	}
	for _, ch := range characters {
		if !l.IsCharacterKeyed(ch.ID) {
			continue
		}
		for _, key := range l.CharacterKeys(ch.ID, ch.Name) {
			if normalizedTextMatchesKey(normText, key) {
				add(CharacterEntryKey(ch.ID))
				break
			}
		}
	}
	for _, entry := range l.Entries {
		if entry.Mode != LoadKeyed {
			continue
		}
		for _, key := range entry.Keys {
			if normalizedTextMatchesKey(normText, key) {
				add(LoreEntryKey(entry.Key))
				break
			}
		}
	}
	slices.SortFunc(matches, LoadedEntryKey.Compare)
	return matches
}

// UnpromptedEntries returns keyed entries matched in text that were not in prompted.
func (l Lorebook) UnpromptedEntries(characters []Character, text string, prompted map[LoadedEntryKey]bool) []UnpromptedEntry {
	matches := l.MatchingKeyedEntries(characters, text)
	var out []UnpromptedEntry
	for _, key := range matches {
		if prompted[key] {
			continue
		}
		if key.Kind == EntryCharacter {
			for _, ch := range characters {
				if ch.ID == key.CharacterID {
					out = append(out, UnpromptedEntry{Kind: EntryCharacter, Key: string(ch.ID), Name: ch.Name})
					break
				}
			}
			continue
		}
		if entry, ok := l.Entry(key.LoreKey); ok {
			out = append(out, UnpromptedEntry{Kind: EntryLore, Key: string(entry.Key), Name: entry.Name})
		}
	}
	return out
}

func normalizedTextMatchesKey(normText, key string) bool {
	normKey := normalizeForMatch(key)
	if normKey == "" || normText == "" {
		return false
	}
	searchFrom := 0
	for searchFrom <= len(normText)-len(normKey) {
		rel := strings.Index(normText[searchFrom:], normKey)
		if rel < 0 {
			return false
		}
		start := searchFrom + rel
		end := start + len(normKey)
		if isWordBoundary(normText, start, end) {
			return true
		}
		_, size := utf8.DecodeRuneInString(normText[start:])
		if size == 0 {
			return false
		}
		searchFrom = start + size
	}
	return false
}

func normalizeForMatch(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	pendingSpace := false
	for _, r := range input {
		if unicode.IsSpace(r) {
			pendingSpace = b.Len() > 0
			continue
		}
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		b.WriteString(strings.ToLower(string(r)))
	}
	return b.String()
}

func isWordBoundary(text string, start, end int) bool {
	if start > 0 {
		prev, _ := utf8.DecodeLastRuneInString(text[:start])
		if isAlphanumeric(prev) {
			return false
		}
	}
	if end < len(text) {
		next, _ := utf8.DecodeRuneInString(text[end:])
		if isAlphanumeric(next) {
			return false
		}
	}
	return true
}

func isAlphanumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}
