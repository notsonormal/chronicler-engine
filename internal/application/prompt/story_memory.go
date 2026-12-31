package prompt

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	storyMemoryOpen    = "<StoryMemory>\n"
	storyMemoryClose   = "</StoryMemory>\n"
	openingOpen        = "<Opening>\n"
	openingClose       = "\n</Opening>\n"
	memoryEntriesOpen  = "<MemoryEntries>\n"
	memoryEntriesClose = "\n</MemoryEntries>\n"
	memoryEntriesHead  = "Past scenes, oldest first. Each entry records what happened then. " +
		"A state that an entry describes (a place, a mood, an object, a plan) may have changed since."

	memoryWriterSystem = "You write the memory entries of the memory of an interactive story. " +
		"The oldest Messages of the story leave the narrator's context now. You record them as memory entries, " +
		"so that the narrator can continue the story without contradicting them. An entry is written once and " +
		"never changes. You also keep the Character cards true: you change a card only where the Messages make " +
		"a passage of it no longer true. Answer with one JSON object only."
	noPreviousEntryLabel = "(none: these are the first Messages of the story)"
	narrationLabel       = "Narration"
)

// A zero MemorySpace disables the whole <StoryMemory> block, including <Opening>.
type MemorySpace struct {
	tokens int
}

func NewMemorySpace(tokens int) MemorySpace {
	if tokens <= 0 {
		return MemorySpace{}
	}
	return MemorySpace{tokens: tokens}
}

func (s MemorySpace) Tokens() int { return s.tokens }

func (s MemorySpace) IsSet() bool { return s.tokens > 0 }

func (s MemorySpace) AtMost(tokens int) MemorySpace {
	return NewMemorySpace(min(s.tokens, tokens))
}

func renderMemoryEntry(entry story.MemoryEntry) string {
	tookPart := "nobody of the cast"
	if len(entry.TookPart) > 0 {
		tookPart = strings.Join(entry.TookPart, ", ")
	}
	others := ""
	if len(entry.Others) > 0 {
		others = " Others: " + strings.Join(entry.Others, ", ") + "."
	}
	return fmt.Sprintf("[#%d-#%d] %s. %s. Took part: %s.%s\n%s",
		entry.FirstMessageID,
		entry.LastMessageID,
		EscapeXML(entry.StoryTime),
		EscapeXML(entry.Place),
		EscapeXML(tookPart),
		EscapeXML(others),
		EscapeXML(strings.TrimSpace(entry.WhatHappened)),
	)
}

func renderStoryMemoryFitParts(
	history []HistoryMessage,
	entries []story.MemoryEntry,
	space MemorySpace,
	postCutFor func(dropped int) ([]Part, int),
) (storyMemory, postCut []Part, chosenDropped, usedTokens int) {
	if !space.IsSet() {
		return nil, nil, len(entries), 0
	}
	opening := openingText(history)
	var openingID ident.MessageID
	if len(history) > 0 {
		openingID = history[0].ID
	}
	rendered := make([]string, len(entries))
	for i, entry := range entries {
		rendered[i] = renderMemoryEntry(entry)
	}
	for dropped := 0; dropped <= len(rendered); dropped++ {
		postCutParts, extraTokens := postCutFor(dropped)
		memParts := storyMemoryParts(opening, openingID, entries[dropped:], rendered[dropped:])
		used := combinedLayerTokens(partsText(memParts), partsText(postCutParts)) + extraTokens
		if used <= space.Tokens() {
			return memParts, postCutParts, dropped, used
		}
	}
	postCutParts, extraTokens := postCutFor(len(rendered))
	memParts := storyMemoryParts(opening, openingID, nil, nil)
	used := combinedLayerTokens(partsText(memParts), partsText(postCutParts)) + extraTokens
	return memParts, postCutParts, len(rendered), used
}

func openingText(history []HistoryMessage) string {
	if len(history) == 0 {
		return ""
	}
	return openingOpen + EscapeXML(strings.TrimSpace(history[0].Text)) + openingClose
}

func memoryEntryItem(entry story.MemoryEntry) string {
	if entry.ID != 0 {
		return strconv.FormatInt(int64(entry.ID), 10)
	}
	return fmt.Sprintf("%d-%d", entry.FirstMessageID, entry.LastMessageID)
}

func storyMemoryParts(opening string, openingID ident.MessageID, entries []story.MemoryEntry, renderedEntries []string) []Part {
	if opening == "" && len(renderedEntries) == 0 {
		return nil
	}
	parts := make([]Part, 0, 1+len(renderedEntries))
	if opening != "" {
		text := storyMemoryOpen + opening
		if len(renderedEntries) == 0 {
			text += storyMemoryClose
		}
		parts = append(parts, Part{
			Kind: PartOpening,
			Item: strconv.FormatInt(int64(openingID), 10),
			Name: fmt.Sprintf("Opening Narration (#%d)", openingID),
			Text: text,
		})
	}
	for i, rendered := range renderedEntries {
		text := rendered
		if i == 0 {
			prefix := memoryEntriesOpen + memoryEntriesHead + layerSeparator
			if opening != "" {
				prefix = "\n" + prefix
			} else {
				prefix = storyMemoryOpen + prefix
			}
			text = prefix + text
		} else {
			text = layerSeparator + text
		}
		if i == len(renderedEntries)-1 {
			text += memoryEntriesClose + storyMemoryClose
		}
		parts = append(parts, Part{
			Kind: PartMemoryEntry,
			Item: memoryEntryItem(entries[i]),
			Name: fmt.Sprintf("Messages #%d–#%d", entries[i].FirstMessageID, entries[i].LastMessageID),
			Text: text,
		})
	}
	return parts
}

func combinedLayerTokens(first, second string) int {
	chars := 0
	for _, layer := range []string{first, second} {
		if layer != "" {
			chars += len(layerSeparator) + utf8.RuneCountInString(layer)
		}
	}
	return (chars + charsPerToken - 1) / charsPerToken
}

type StoryMemoryWriterInput struct {
	PreviousEntry *story.MemoryEntry
	Characters    []world.Character
	Persona       world.Persona
	StoryFrame    string
	WritingStyle  string
	StartPremise  string
	Leaving       story.LeavingMessages
}

func BuildStoryMemoryWriterPrompt(in StoryMemoryWriterInput) (system, user string) {
	pLabel := story.PersonaLabel(in.Persona.Name)
	escapedPLabel := EscapeXML(pLabel)
	ordered := inIDOrder(in.Characters)
	cast := make([]string, 0, len(ordered)+1)
	cast = append(cast, escapedPLabel)
	for _, ch := range ordered {
		cast = append(cast, EscapeXML(ch.Name))
	}
	previousEntry := noPreviousEntryLabel
	if in.PreviousEntry != nil {
		previousEntry = renderMemoryEntry(*in.PreviousEntry)
	}
	first := in.Leaving.Oldest()
	last := in.Leaving.Newest()
	vars := preset.NewVars(pLabel)
	vars.StoryFrame = in.StoryFrame
	vars.WritingStyle = in.WritingStyle
	vars = EscapeVars(vars)
	characterCards := characterCardsLayerWithPartners(in.Characters, nil, vars)
	worldGuidance := vars.Render("{{story_frame}}\n\n{{writing_style}}")
	worldGuidanceSection := ""
	if worldGuidance != "" {
		worldGuidanceSection = worldGuidance + "\n\n"
	}
	changeableCards := renderChangeableCards(in.Characters, in.Persona, pLabel)
	rows := in.Leaving.Rows()
	entries := make([]string, len(rows))
	for i, row := range rows {
		entries[i] = fmt.Sprintf("[#%d %s]\n%s", row.ID, EscapeXML(transcriptLabel(row, pLabel)), EscapeXML(strings.TrimSpace(row.Text)))
	}
	if block := RenderStartPremise(in.StartPremise); block != "" && len(entries) > 0 {
		entries[0] = block + "\n\n" + entries[0]
	}
	user = fmt.Sprintf(
		"The cast: %s. %s is the player character.\n\n"+
			"%s\n"+
			"%s"+
			"The last memory entry written before these Messages. Use it only for the story time and the place. Do not repeat it.\n\n"+
			"<PreviousEntry>\n%s\n</PreviousEntry>\n\n"+
			"These are the story Messages #%d to #%d, which leave the narrator's context now. Messages marked %s are written by the player character. Messages marked %s are written by the narrator.\n\n"+
			"<Messages>\n%s\n</Messages>\n\n"+
			"Split the Messages into scenes. A new scene starts when the place changes, when the story time jumps, or when the people who take part change. The first Messages can continue the scene of the previous entry, and the last scene can go on after #%d. Write each part as its own entry.\n\n"+
			"For each scene, write one entry with these fields:\n"+
			"- \"from\", \"to\": the numbers of its first and its last Message. The entries cover #%d to #%d in order, with no gap and no overlap.\n"+
			"- \"time\": the story time, as the day of the story and the time of day, for example \"Day 1, evening\". Count the days from the start of the story. If the Messages do not say, carry on from the previous entry.\n"+
			"- \"place\": where the scene happens.\n"+
			"- \"took_part\": the names of the people who were in the scene, or spoke in it by phone. Use only names from the cast. A character merely mentioned, remembered, discussed, or addressed while absent is NOT a participant.\n"+
			"- \"others\": the people outside the cast who took part, by the name the story uses. An empty list if none.\n"+
			"- \"what_happened\": 60 to 150 words, in the past tense. Record what happened and its outcomes without treating past states as current. Keep the exact names, numbers, sums, dates and times, the objects and where they were left, the promises, plans and appointments with their times, the reasons that people gave, and who learned which fact (who was told, who overheard, who was not there).\n\n"+
			"Also write the card changes of these Messages. The current cards, each with only the fields that can change:\n\n"+
			"<Cards>\n%s\n</Cards>\n\n"+
			"A card says who a person is and where they stand: their role, their situation, their goals, how they stand toward each person, and their secrets. Change a card only when these Messages make one of its passages no longer true, or when the author would now write a new relationship line into it if the story started today. A false change costs more than a missed one. Most Messages change no card.\n\n"+
			"Rules:\n"+
			"- Change only these fields: \"role\" (the role sentence), \"scenario\" (their situation, their past and their goals), \"secrets\" (what they hide), and \"relationship\" (their line toward one person). The look and the personality are not shown and never change.\n"+
			"- Keep each character's secrets out of \"role\", \"scenario\", and relationship lines. A secret intent or motive belongs only in \"secrets\", not in a relationship line.\n"+
			"- A card changes only from a scene that they took part in: their name is in \"took_part\" of your entry that holds the Message. What happened while they were absent does not change their card, even when it concerns them.\n"+
			"- A change is lasting. Ignore a mood, a place, clothes, a wound, an object, a plan for the next hours, and anything that may change back soon.\n"+
			"- What they did, saw, were told or learned is their memory, not their card. Change a card only when it changes who they are or where they stand. Who learned a secret does not change the card of the person who hides it.\n"+
			"- The past stays as the author wrote it. Change a goal that they reached, dropped or changed, a situation that ended, and a relationship that turned. When a relationship or outcome makes a passage in \"scenario\" or \"role\" no longer true, replace that passage too so no stale claim remains beside the new line.\n"+
			"- Replace the smallest passage that is no longer true. Copy it word for word from the current card into \"replaces\" — without field labels (\"Role:\", \"Scenario:\", \"Secrets:\") or the \"- Name: \" prefix — and write the text that takes its place in \"text\". Keep the rest of the card as it is. To remove a passage, give an empty \"text\".\n"+
			"- A relationship line is a stance: in one or two concise sentences (under 45 words total), how they feel about the person now and what they want from them, such as trust, respect, wariness, a grudge or a plan for them. The story memory keeps the events behind it: when updating an existing line, rewrite the whole line cleanly to stay under 45 words instead of appending another clause.\n"+
			"- To add a line toward a person that their card has no line for, give \"field\": \"relationship\", \"with\": the person's name, an empty \"replaces\", and the new line in \"text\". Only a relationship line can be added. To change an existing line, give \"with\" and copy the passage of that line into \"replaces\".\n"+
			"- The changes apply in order. A later change of the same passage copies the text that the earlier change wrote.\n"+
			"- \"card\" is the name of the card, from the cast. \"message\" is the number of the Message that the change comes from.\n"+
			"- If nothing lasting changed, give an empty list.\n\n"+
			"Answer with this JSON object and nothing else:\n"+
			"{\"entries\": [{\"from\": 0, \"to\": 0, \"time\": \"\", \"place\": \"\", \"took_part\": [], \"others\": [], \"what_happened\": \"\"}], \"card_changes\": [{\"card\": \"\", \"field\": \"role|scenario|secrets|relationship\", \"with\": \"\", \"replaces\": \"\", \"text\": \"\", \"message\": 0}]}",
		strings.Join(cast, ", "),
		escapedPLabel,
		characterCards,
		worldGuidanceSection,
		previousEntry,
		first,
		last,
		escapedPLabel,
		narrationLabel,
		strings.Join(entries, "\n\n"),
		last,
		first,
		last,
		changeableCards,
	)
	return memoryWriterSystem, user
}

func transcriptLabel(row story.Row, pLabel string) string {
	if story.IsNarrationKind(row.Kind) {
		return narrationLabel
	}
	return pLabel
}

func renderChangeableCards(characters []world.Character, persona world.Persona, pLabel string) string {
	ordered := inIDOrder(characters)
	blocks := make([]string, 0, len(ordered)+1)
	escapedLabel := EscapeXML(pLabel)
	resolveChar := func(with ident.CharacterID) string {
		for _, other := range characters {
			if other.ID == with {
				return other.Name
			}
		}
		return string(with)
	}
	for _, ch := range ordered {
		blocks = append(blocks, renderOneChangeableCard(
			"--- "+EscapeXML(ch.Name)+" ---",
			ch.CardSheet,
			escapedLabel,
			resolveChar,
		))
	}
	blocks = append(blocks, renderOneChangeableCard(
		"--- "+escapedLabel+" (the player character) ---",
		persona.CardSheet,
		escapedLabel,
		resolveChar,
	))
	return strings.Join(blocks, layerSeparator)
}

func renderOneChangeableCard(header string, sheet world.CardSheet, pLabel string, resolvePartner func(ident.CharacterID) string) string {
	lines := []string{header}
	description := preset.ReplaceUserPlaceholder(EscapeXML(sheet.Description), pLabel)
	if role, ok := story.RoleOfDescription(description); ok {
		lines = append(lines, "Role: "+role)
	}
	if scenario := preset.ReplaceUserPlaceholder(EscapeXML(strings.TrimSpace(sheet.Scenario)), pLabel); scenario != "" {
		lines = append(lines, "Scenario: "+scenario)
	}
	if secrets := preset.ReplaceUserPlaceholder(EscapeXML(strings.TrimSpace(sheet.Secrets)), pLabel); secrets != "" {
		lines = append(lines, "Secrets: "+secrets)
	}
	if len(sheet.Relationships) == 0 {
		lines = append(lines, "Relationships: (none)")
	} else {
		lines = append(lines, "Relationships:")
		for _, rel := range sheet.Relationships {
			var partner string
			if rel.WithPersona {
				partner = pLabel
			} else {
				partner = EscapeXML(resolvePartner(rel.With))
			}
			text := preset.ReplaceUserPlaceholder(EscapeXML(rel.Static), pLabel)
			lines = append(lines, "- "+partner+": "+text)
		}
	}
	return strings.Join(lines, "\n")
}
