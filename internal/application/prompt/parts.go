package prompt

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

type PartKind = story.PromptPartKind

const (
	PartPresetRole         PartKind = "preset_role"
	PartPresetInstructions PartKind = "preset_instructions"
	PartPresetWritingStyle PartKind = "preset_writing_style"
	PartPresetOutputFormat PartKind = "preset_output_format"
	PartStoryFrame         PartKind = "story_frame"
	PartWorldWritingStyle  PartKind = "world_writing_style"
	PartCharacter          PartKind = "character"
	PartCharacterEmpty     PartKind = "character_empty"
	PartPersona            PartKind = "persona"
	PartWorld              PartKind = "world"
	PartWorldLore          PartKind = "world_lore"
	PartLoadedCharacter    PartKind = "loaded_character"
	PartLoadedLore         PartKind = "loaded_lore"
	PartObjectiveStarted   PartKind = "objective_started"
	PartObjectiveEnded     PartKind = "objective_ended"
	PartObjectiveLore      PartKind = "objective_lore"
	PartStartPremise       PartKind = "start_premise"
	PartOpening            PartKind = "opening"
	PartMemoryEntry        PartKind = "memory_entry"
	PartHistoryEmpty       PartKind = "history_empty"
	PartMessage            PartKind = "message"
	PartGameState          PartKind = "game_state"
	PartCharactersPresent  PartKind = "characters_present"
	PartAuthorsNote        PartKind = "authors_note"
	PartObjective          PartKind = "objective"
	PartNudge              PartKind = "nudge"
	PartPlayerInput        PartKind = "player_input"
	PartGuide              PartKind = "guide"
	PartEvent              PartKind = "event"
	PartRewrite            PartKind = "rewrite"
	PartOptionsDirection   PartKind = "options_direction"
	PartOptionsClosing     PartKind = "options_closing"
	PartObjectiveCheck     PartKind = "objective_check"
	PartClosing            PartKind = "closing"
)

type Part struct {
	Kind    PartKind
	Item    string
	Name    string
	Message int
	Text    string
}

func mapPresetParts(src []preset.Part, presetID ident.PresetID, worldKey ident.WorldKey) []Part {
	if len(src) == 0 {
		return nil
	}
	out := make([]Part, len(src))
	for i, s := range src {
		var kind PartKind
		var name string
		item := string(presetID)
		switch s.Kind {
		case preset.SectionRole:
			kind = PartPresetRole
			name = "Role"
		case preset.SectionInstructions:
			kind = PartPresetInstructions
			name = "Instructions"
		case preset.SectionWritingStyle:
			kind = PartPresetWritingStyle
			name = "Writing style"
		case preset.SectionOutputFormat:
			kind = PartPresetOutputFormat
			name = "Output format"
		case preset.SectionStoryFrame:
			kind = PartStoryFrame
			item = string(worldKey)
			name = "Story frame"
		case preset.SectionWorldWritingStyle:
			kind = PartWorldWritingStyle
			item = string(worldKey)
			name = "World writing style"
		default:
			panic("prompt: unknown preset section kind: " + string(s.Kind))
		}
		out[i] = Part{Kind: kind, Item: item, Name: name, Text: s.Text}
	}
	return out
}

func partsText(parts []Part) string {
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0].Text
	}
	size := 0
	for _, p := range parts {
		size += len(p.Text)
	}
	var b strings.Builder
	b.Grow(size)
	for _, p := range parts {
		b.WriteString(p.Text)
	}
	return b.String()
}

func hasNonEmptyText(parts []Part) bool {
	for _, p := range parts {
		if p.Text != "" {
			return true
		}
	}
	return false
}

func appendLayerGroups(dst []Part, msgIdx int, groups ...[]Part) []Part {
	addedAny := false
	for _, g := range groups {
		if !hasNonEmptyText(g) {
			continue
		}
		if addedAny {
			dst[len(dst)-1].Text += layerSeparator
		}
		for _, p := range g {
			p.Message = msgIdx
			dst = append(dst, p)
		}
		addedAny = true
	}
	if addedAny {
		dst[len(dst)-1].Text = strings.TrimRight(dst[len(dst)-1].Text, " \t\r\n")
	}
	return dst
}

func joinPartGroupsText(groups ...[]Part) string {
	return partsText(appendLayerGroups(nil, 0, groups...))
}

func buildMessages(roles []ports.ChatRole, parts []Part) []ports.Message {
	sizes := make([]int, len(roles))
	for _, p := range parts {
		sizes[p.Message] += len(p.Text)
	}
	builders := make([]strings.Builder, len(roles))
	for i := range builders {
		if sizes[i] > 0 {
			builders[i].Grow(sizes[i])
		}
	}
	for _, p := range parts {
		builders[p.Message].WriteString(p.Text)
	}
	msgs := make([]ports.Message, len(roles))
	for i, role := range roles {
		msgs[i] = ports.Message{Role: role, Text: builders[i].String()}
	}
	return msgs
}

func StripPartFraming(kind PartKind, text string) string {
	s := strings.TrimSpace(text)
	switch kind {
	case PartMessage, PartHistoryEmpty:
		s = strings.TrimPrefix(s, strings.TrimSpace(historyOpen))
		s = strings.TrimPrefix(s, strings.TrimSpace(lastMessageOpen))
		s = strings.TrimSuffix(s, strings.TrimSpace(historyClose))
		s = strings.TrimSuffix(s, strings.TrimSpace(lastMessageClose))
	case PartCharacter, PartCharacterEmpty:
		s = strings.TrimPrefix(s, characterCardsOpen)
		s = strings.TrimSuffix(s, characterCardsClose)
	case PartLoadedCharacter, PartLoadedLore:
		s = strings.TrimPrefix(s, loadedLoreOpen)
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, loadedLoreAddedHeader)
		s = strings.TrimPrefix(s, loadedLorePostCutHeader)
		s = strings.TrimSuffix(s, loadedLoreClose)
	case PartWorld:
		s = strings.TrimPrefix(s, worldLoreOpen)
		s = strings.TrimSuffix(s, worldLoreClose)
	case PartWorldLore:
		s = strings.TrimSuffix(s, worldLoreClose)
	case PartObjectiveStarted:
		s = strings.TrimPrefix(s, objectiveStartedOpen)
		s = strings.TrimSuffix(s, objectiveStartedClose)
		s = strings.TrimSpace(s)
		s = strings.TrimSuffix(s, objectiveStartedHeader)
		s = strings.TrimSuffix(s, objectivePostCutHeader)
	case PartObjectiveLore:
		s = strings.TrimSuffix(s, objectiveStartedClose)
	case PartObjectiveEnded:
		s = strings.TrimPrefix(s, objectiveEndedOpen)
		s = strings.TrimSuffix(s, objectiveEndedClose)
	case PartOpening:
		s = strings.TrimPrefix(s, strings.TrimSpace(storyMemoryOpen))
		s = strings.TrimSuffix(s, strings.TrimSpace(storyMemoryClose))
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, strings.TrimSpace(openingOpen))
		s = strings.TrimSuffix(s, strings.TrimSpace(openingClose))
	case PartMemoryEntry:
		s = strings.TrimPrefix(s, strings.TrimSpace(storyMemoryOpen))
		s = strings.TrimSuffix(s, strings.TrimSpace(storyMemoryClose))
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, strings.TrimSpace(memoryEntriesOpen))
		s = strings.TrimSuffix(s, strings.TrimSpace(memoryEntriesClose))
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, memoryEntriesHead)
	case PartObjective:
		s = strings.TrimPrefix(s, objectiveOpen)
		s = strings.TrimSuffix(s, objectiveClose)
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, strings.TrimSpace(objectiveLeadIn))
	case PartNudge:
		s = strings.TrimPrefix(s, nudgeOpen)
		s = strings.TrimSuffix(s, nudgeClose)
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, strings.TrimSpace(nudgeLeadIn))
	case PartEvent:
		s = strings.TrimPrefix(s, eventOpen)
		s = strings.TrimSuffix(s, eventClose)
	case PartCharactersPresent:
		s = stripOuterTag(s, "CharactersPresent")
	case PartPresetRole:
		s = stripOuterTag(s, "Role")
	case PartPresetInstructions:
		s = stripOuterTag(s, "Instructions")
	case PartPresetWritingStyle:
		s = stripOuterTag(s, "WritingStyle")
	case PartPresetOutputFormat:
		s = stripOuterTag(s, "OutputFormat")
	case PartRewrite:
		s = stripOuterTag(s, "Rewrite")
	case PartOptionsDirection:
		s = stripOuterTag(s, "Direction")
	}
	return strings.TrimSpace(s)
}

func stripOuterTag(s, tag string) string {
	s = strings.TrimPrefix(s, "<"+tag+">")
	s = strings.TrimSuffix(s, "</"+tag+">")
	return strings.TrimSpace(s)
}
