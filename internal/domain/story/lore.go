package story

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (l LoadedEntries) Keys() []world.LoadedEntryKey {
	keys := make([]world.LoadedEntryKey, 0, len(l.Characters)+len(l.Lore))
	for id := range l.Characters {
		keys = append(keys, world.CharacterEntryKey(id))
	}
	for key := range l.Lore {
		keys = append(keys, world.LoreEntryKey(key))
	}
	slices.SortFunc(keys, world.LoadedEntryKey.Compare)
	return keys
}

func (l LoadedEntries) Get(key world.LoadedEntryKey) (ident.MessageID, bool) {
	if key.Kind == world.EntryCharacter {
		id, ok := l.Characters[key.CharacterID]
		return id, ok
	}
	id, ok := l.Lore[key.LoreKey]
	return id, ok
}

func (l *LoadedEntries) RecordIfAbsent(key world.LoadedEntryKey, atMessage ident.MessageID) {
	if _, exists := l.Get(key); exists {
		return
	}
	l.SetAnchor(key, atMessage)
}

func (l *LoadedEntries) SetAnchor(key world.LoadedEntryKey, atMessage ident.MessageID) {
	if key.Kind == world.EntryCharacter {
		if l.Characters == nil {
			l.Characters = make(map[ident.CharacterID]ident.MessageID)
		}
		l.Characters[key.CharacterID] = atMessage
		return
	}
	if l.Lore == nil {
		l.Lore = make(map[ident.LoreKey]ident.MessageID)
	}
	l.Lore[key.LoreKey] = atMessage
}

func (l *LoadedEntries) RecordMatchesAt(lorebook world.Lorebook, characters []world.Character, text string, atMessage ident.MessageID) {
	if strings.TrimSpace(text) == "" {
		return
	}
	for _, key := range lorebook.MatchingKeyedEntries(characters, text) {
		l.RecordIfAbsent(key, atMessage)
	}
}
