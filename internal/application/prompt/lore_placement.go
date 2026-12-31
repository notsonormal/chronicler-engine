package prompt

import (
	"maps"
	"strings"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type lorePlacements struct {
	atOpening []world.LoadedEntryKey
	perKept   [][]world.LoadedEntryKey
}

type loreScan struct {
	openingMatches     map[world.LoadedEntryKey]bool
	steeringMatches    map[world.LoadedEntryKey]bool
	historyMatches     []map[world.LoadedEntryKey]bool
	memoryEntryMatches []map[world.LoadedEntryKey]bool
}

func newLoreScan(n Narration) loreScan {
	scanText := func(text string) map[world.LoadedEntryKey]bool {
		return keySet(n.World.Lorebook.MatchingKeyedEntries(n.World.Characters, text))
	}
	historyMatches := make([]map[world.LoadedEntryKey]bool, len(n.History))
	for i, row := range n.History {
		historyMatches[i] = scanText(row.Text)
	}
	var openingMatches map[world.LoadedEntryKey]bool
	if len(historyMatches) > 0 {
		openingMatches = historyMatches[0]
	}
	if strings.TrimSpace(n.StartPremise) != "" {
		premiseMatches := scanText(n.StartPremise)
		if len(premiseMatches) > 0 {
			if openingMatches == nil {
				openingMatches = make(map[world.LoadedEntryKey]bool, len(premiseMatches))
			} else {
				openingMatches = maps.Clone(openingMatches)
			}
			maps.Copy(openingMatches, premiseMatches)
		}
	}
	var steeringMatches map[world.LoadedEntryKey]bool
	switch {
	case n.Guide != "":
		steeringMatches = scanText(n.Guide)
	case n.Impersonate && n.Rewrite == nil && n.Options == nil && n.Action != "":
		steeringMatches = scanText(n.Action)
	}
	memoryEntryMatches := make([]map[world.LoadedEntryKey]bool, len(n.MemoryEntries))
	for i, entry := range n.MemoryEntries {
		memoryEntryMatches[i] = scanText(renderMemoryEntry(entry))
	}
	return loreScan{
		openingMatches:     openingMatches,
		steeringMatches:    steeringMatches,
		historyMatches:     historyMatches,
		memoryEntryMatches: memoryEntryMatches,
	}
}

func keySet(keys []world.LoadedEntryKey) map[world.LoadedEntryKey]bool {
	if len(keys) == 0 {
		return nil
	}
	set := make(map[world.LoadedEntryKey]bool, len(keys))
	for _, key := range keys {
		set[key] = true
	}
	return set
}

type lorePlacer struct {
	world                   world.World
	allCharacters           []world.Character
	history                 []HistoryMessage
	loadedEntries           story.LoadedEntries
	heldByRepeatingTriggers map[world.LoadedEntryKey]bool
	vars                    preset.Vars
	scan                    loreScan
}

func (p lorePlacer) rendersKeyedEntry(key world.LoadedEntryKey) bool {
	if !p.world.Lorebook.IsKeyedEntry(key) {
		return false
	}
	if key.Kind == world.EntryCharacter {
		return hasCharacterID(p.allCharacters, key.CharacterID)
	}
	return true
}

func (p lorePlacer) postCutKeys(firstKept *ident.MessageID, visibleMemoryIndices []int) map[world.LoadedEntryKey]bool {
	var keys map[world.LoadedEntryKey]bool
	for _, key := range p.loadedEntries.Keys() {
		atMessage, ok := p.loadedEntries.Get(key)
		if !ok || !p.world.Lorebook.IsKeyedEntry(key) {
			continue
		}
		if firstKept != nil && atMessage >= *firstKept {
			continue
		}
		inMemory := false
		for _, idx := range visibleMemoryIndices {
			if p.scan.memoryEntryMatches[idx][key] {
				inMemory = true
				break
			}
		}
		if p.scan.openingMatches[key] || p.heldByRepeatingTriggers[key] || inMemory {
			if keys == nil {
				keys = make(map[world.LoadedEntryKey]bool)
			}
			keys[key] = true
		}
	}
	return keys
}

func (p lorePlacer) resolveLorePlacements(
	keptFrom int,
	firstKept *ident.MessageID,
	handledBeforeKept map[world.LoadedEntryKey]bool,
) lorePlacements {
	if keptFrom > len(p.history) {
		keptFrom = len(p.history)
	}
	keptRows := p.history[keptFrom:]
	var atOpening []world.LoadedEntryKey
	perKept := make([][]world.LoadedEntryKey, len(keptRows))
	for _, key := range p.loadedEntries.Keys() {
		atMessage, ok := p.loadedEntries.Get(key)
		if !ok || !p.world.Lorebook.IsKeyedEntry(key) || handledBeforeKept[key] {
			continue
		}
		if firstKept != nil && atMessage >= *firstKept {
			if len(keptRows) == 0 {
				continue
			}
			target := len(keptRows) - 1
			for pos, row := range keptRows {
				if row.ID >= atMessage {
					target = pos
					break
				}
			}
			perKept[target] = append(perKept[target], key)
			continue
		}
		if keptFrom == 0 {
			atOpening = append(atOpening, key)
			continue
		}
		placed := false
		for pos := range keptRows {
			if p.scan.historyMatches[keptFrom+pos][key] {
				perKept[pos] = append(perKept[pos], key)
				placed = true
				break
			}
		}
		if !placed && p.scan.steeringMatches[key] && len(keptRows) > 0 {
			perKept[len(keptRows)-1] = append(perKept[len(keptRows)-1], key)
		}
	}
	return lorePlacements{atOpening: atOpening, perKept: perKept}
}

func (p lorePlacer) extraPartnerDeltaTokens(
	basePlacements lorePlacements,
	basePartnersBeforeKept map[ident.CharacterID]bool,
	persistentKeys map[world.LoadedEntryKey]bool,
	candidateKeys map[world.LoadedEntryKey]bool,
) int {
	var extraCharIDs map[ident.CharacterID]bool
	for key := range candidateKeys {
		if persistentKeys[key] || key.Kind != world.EntryCharacter {
			continue
		}
		if extraCharIDs == nil {
			extraCharIDs = make(map[ident.CharacterID]bool)
		}
		extraCharIDs[key.CharacterID] = true
	}
	if len(extraCharIDs) == 0 {
		return 0
	}
	basePartners := maps.Clone(basePartnersBeforeKept)
	withCandidatePartners := maps.Clone(basePartnersBeforeKept)
	extendVisiblePartnersMap(withCandidatePartners, candidateKeys)
	extraTokens := 0
	for _, keys := range basePlacements.perKept {
		extendVisiblePartners(basePartners, keys)
		extendVisiblePartners(withCandidatePartners, keys)
		posDeltaChars := 0
		for _, key := range keys {
			if candidateKeys[key] {
				continue
			}
			posDeltaChars += p.cardPartnerDeltaChars(key, extraCharIDs, basePartners, withCandidatePartners)
		}
		if posDeltaChars > 0 {
			extraTokens += (posDeltaChars + charsPerToken - 1) / charsPerToken
		}
	}
	return extraTokens
}

func (p lorePlacer) cardPartnerDeltaChars(
	key world.LoadedEntryKey,
	extraCharIDs map[ident.CharacterID]bool,
	basePartners map[ident.CharacterID]bool,
	withCandidatePartners map[ident.CharacterID]bool,
) int {
	if key.Kind != world.EntryCharacter {
		return 0
	}
	ch, ok := findCharacter(p.allCharacters, key.CharacterID)
	if !ok {
		return 0
	}
	relevant := false
	for _, rel := range ch.Relationships {
		if !rel.WithPersona && extraCharIDs[rel.With] {
			relevant = true
			break
		}
	}
	if !relevant {
		return 0
	}
	withLen := utf8.RuneCountInString(characterCardWithPartners(ch, p.allCharacters, withCandidatePartners, p.vars))
	baseLen := utf8.RuneCountInString(characterCardWithPartners(ch, p.allCharacters, basePartners, p.vars))
	return max(withLen-baseLen, 0)
}

func (p lorePlacer) renderPerKeptParts(perKept [][]world.LoadedEntryKey, visiblePartners map[ident.CharacterID]bool) [][]Part {
	blocks := make([][]Part, len(perKept))
	for i, keys := range perKept {
		if len(keys) == 0 {
			continue
		}
		extendVisiblePartners(visiblePartners, keys)
		blocks[i] = renderLoadedLoreParts(
			p.world,
			p.allCharacters,
			keys,
			visiblePartners,
			loadedLoreAddedHeader,
			p.vars,
		)
	}
	return blocks
}

func extendVisiblePartners(visible map[ident.CharacterID]bool, keys []world.LoadedEntryKey) {
	for _, key := range keys {
		if key.Kind == world.EntryCharacter {
			visible[key.CharacterID] = true
		}
	}
}

func extendVisiblePartnersMap(visible map[ident.CharacterID]bool, keys map[world.LoadedEntryKey]bool) {
	for key := range keys {
		if key.Kind == world.EntryCharacter {
			visible[key.CharacterID] = true
		}
	}
}

func hasCharacterID(all []world.Character, id ident.CharacterID) bool {
	_, ok := findCharacter(all, id)
	return ok
}

func findCharacter(all []world.Character, id ident.CharacterID) (world.Character, bool) {
	for _, ch := range all {
		if ch.ID == id {
			return ch, true
		}
	}
	return world.Character{}, false
}
