package prompt

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	layerSeparator          = "\n\n"
	closingLine             = "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them."
	worldLoreOpen           = "<WorldLore>"
	worldLoreClose          = "</WorldLore>"
	characterCardsOpen      = "<CharacterCards>"
	characterCardsClose     = "</CharacterCards>"
	loadedLoreOpen          = "<LoadedLore>"
	loadedLoreClose         = "</LoadedLore>"
	loadedLoreAddedHeader   = "Added to the story here:"
	loadedLorePostCutHeader = "Still active from earlier in the story:"
	objectiveOpen           = "<Objective>"
	objectiveClose          = "</Objective>"
	nudgeOpen               = "<Nudge>"
	nudgeClose              = "</Nudge>"
	eventOpen               = "<Event>"
	eventClose              = "</Event>"
	eventInstruction        = "Continue the scene naturally, incorporating the trigger event into the narrative. Do NOT repeat or contradict what was already described. Build naturally on the existing scene."
)

// Omit empty tagged blocks because the model reads them as empty instructions.
func nonBlankLayer(open, body, closing string) string {
	if strings.TrimSpace(body) == "" {
		return ""
	}
	return open + "\n" + body + "\n" + closing + "\n"
}

func RenderStartPremise(premise string) string {
	trimmed := strings.TrimSpace(premise)
	if trimmed == "" {
		return ""
	}
	return "<StartPremise>\nHow things stood when the story began. The player does not see this note.\n" + EscapeXML(trimmed) + "\n</StartPremise>"
}

func startPremiseParts(premise string) []Part {
	block := RenderStartPremise(premise)
	if block == "" {
		return nil
	}
	return []Part{{Kind: PartStartPremise, Name: "Start premise", Text: block + "\n"}}
}

func namedDescriptionLayer(tag, label, name, description string, v preset.Vars) string {
	return "<" + tag + ">\n" + label + ": " + EscapeXML(name) + "\n\n" + v.Render(EscapeXML(description)) + "\n\n</" + tag + ">\n"
}

func alwaysOnCharacterIDs(all []world.Character, lorebook world.Lorebook) map[ident.CharacterID]bool {
	ids := make(map[ident.CharacterID]bool, len(all))
	for _, ch := range all {
		if !lorebook.IsCharacterKeyed(ch.ID) {
			ids[ch.ID] = true
		}
	}
	return ids
}

func worldLoreParts(w world.World, v preset.Vars) []Part {
	alwaysOn, _ := w.Lorebook.PartitionEntries()
	if len(alwaysOn) == 0 {
		return []Part{{
			Kind: PartWorld,
			Item: string(w.Key),
			Name: "World description",
			Text: namedDescriptionLayer("WorldLore", "World", w.Name, w.Description, v),
		}}
	}
	parts := make([]Part, 0, len(alwaysOn)+1)
	parts = append(parts, Part{
		Kind: PartWorld,
		Item: string(w.Key),
		Name: "World description",
		Text: worldLoreOpen + "\nWorld: " + EscapeXML(w.Name) + "\n\n" + v.Render(EscapeXML(w.Description)),
	})
	for i, entry := range alwaysOn {
		text := layerSeparator + renderLoreEntry(entry, v)
		if i == len(alwaysOn)-1 {
			text += "\n\n" + worldLoreClose + "\n"
		}
		parts = append(parts, Part{Kind: PartWorldLore, Item: string(entry.Key), Name: entry.Name, Text: text})
	}
	return parts
}

func renderLoreEntry(entry world.LoreEntry, v preset.Vars) string {
	return "--- " + EscapeXML(entry.Name) + " ---\n" + v.Render(EscapeXML(strings.TrimSpace(entry.Text)))
}

func characterCardsLayerWithPartners(all []world.Character, visibleIDs map[ident.CharacterID]bool, v preset.Vars) string {
	return partsText(characterCardsPartsWithPartners(all, visibleIDs, v))
}

func characterCardsPartsWithPartners(all []world.Character, visibleIDs map[ident.CharacterID]bool, v preset.Vars) []Part {
	if len(all) == 0 {
		return []Part{{
			Kind: PartCharacterEmpty,
			Name: "No Characters in this World",
			Text: characterCardsOpen + "\nNo Characters in this World.\n" + characterCardsClose + "\n",
		}}
	}
	var parts []Part
	for _, c := range inIDOrder(all) {
		if visibleIDs != nil && !visibleIDs[c.ID] {
			continue
		}
		card := characterCardWithPartners(c, all, visibleIDs, v)
		if len(parts) == 0 {
			card = characterCardsOpen + "\n" + card
		} else {
			card = layerSeparator + card
		}
		parts = append(parts, Part{Kind: PartCharacter, Item: string(c.ID), Name: c.Name, Text: card})
	}
	if len(parts) == 0 {
		return nil
	}
	parts[len(parts)-1].Text += "\n" + characterCardsClose + "\n"
	return parts
}

func inIDOrder(characters []world.Character) []world.Character {
	sorted := slices.Clone(characters)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j].ID < sorted[j-1].ID; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	return sorted
}

func characterCardWithPartners(
	c world.Character,
	all []world.Character,
	visiblePartnerIDs map[ident.CharacterID]bool,
	v preset.Vars,
) string {
	lines := []string{
		"--- " + EscapeXML(c.Name) + " ---",
		"Description: " + v.Render(EscapeXML(c.Description)),
		"Personality: " + v.Render(EscapeXML(c.Personality)),
	}
	if scenario := v.Render(EscapeXML(strings.TrimSpace(c.Scenario))); scenario != "" {
		lines = append(lines, "Scenario: "+scenario)
	}
	if secrets := v.Render(EscapeXML(strings.TrimSpace(c.Secrets))); secrets != "" {
		lines = append(lines, "Secrets (dramatic irony): "+secrets)
	}
	var visibleRels []world.Relationship
	for _, rel := range c.Relationships {
		// Hide only lines toward an unloaded World Character; Persona relationships stay visible.
		if rel.WithPersona || visiblePartnerIDs == nil || visiblePartnerIDs[rel.With] || !hasCharacterID(all, rel.With) {
			visibleRels = append(visibleRels, rel)
		}
	}
	if len(visibleRels) > 0 {
		block := "Relationships:"
		for _, rel := range visibleRels {
			var partner string
			if rel.WithPersona {
				partner = v.User
			} else {
				partner = EscapeXML(string(rel.With))
				for _, other := range all {
					if other.ID == rel.With {
						partner = EscapeXML(other.Name)
						break
					}
				}
			}
			block += "\n- " + partner + ": " + v.Render(EscapeXML(rel.Static))
		}
		lines = append(lines, block)
	}
	if example := v.Render(EscapeXML(strings.TrimSpace(c.ExampleDialogue))); example != "" {
		lines = append(lines, "Example dialogue (an example of her voice, not an event of the story):\n"+example)
	}
	return strings.Join(lines, "\n")
}

func renderLoadedLoreParts(
	w world.World,
	all []world.Character,
	keys []world.LoadedEntryKey,
	visiblePartnerIDs map[ident.CharacterID]bool,
	header string,
	v preset.Vars,
) []Part {
	sorted := dedupeAndSortKeys(keys)
	var parts []Part
	for _, key := range sorted {
		part, ok := renderSingleLoadedEntry(w, all, key, visiblePartnerIDs, v)
		if !ok {
			continue
		}
		if len(parts) == 0 {
			part.Text = loadedLoreOpen + "\n" + header + "\n" + part.Text
		} else {
			part.Text = layerSeparator + part.Text
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return nil
	}
	parts[len(parts)-1].Text += "\n" + loadedLoreClose + "\n"
	return parts
}

func renderSingleLoadedEntry(
	w world.World,
	all []world.Character,
	key world.LoadedEntryKey,
	visiblePartnerIDs map[ident.CharacterID]bool,
	v preset.Vars,
) (Part, bool) {
	if !w.Lorebook.IsKeyedEntry(key) {
		return Part{}, false
	}
	if key.Kind == world.EntryCharacter {
		ch, ok := findCharacter(all, key.CharacterID)
		if !ok {
			return Part{}, false
		}
		return Part{
			Kind: PartLoadedCharacter,
			Item: string(ch.ID),
			Name: ch.Name,
			Text: characterCardWithPartners(ch, all, visiblePartnerIDs, v),
		}, true
	}
	entry, ok := w.Lorebook.Entry(key.LoreKey)
	if !ok {
		return Part{}, false
	}
	return Part{
		Kind: PartLoadedLore,
		Item: string(entry.Key),
		Name: entry.Name,
		Text: renderLoreEntry(entry, v),
	}, true
}

func dedupeAndSortKeys(keys []world.LoadedEntryKey) []world.LoadedEntryKey {
	if len(keys) == 0 {
		return nil
	}
	sorted := slices.Clone(keys)
	slices.SortFunc(sorted, world.LoadedEntryKey.Compare)
	return slices.Compact(sorted)
}

func personaExtras(p world.Persona, all []world.Character, v preset.Vars) []string {
	var extras []string
	if secrets := v.Render(EscapeXML(strings.TrimSpace(p.Secrets))); secrets != "" {
		extras = append(extras, "Secrets (dramatic irony): "+secrets)
	}
	if len(p.Relationships) > 0 {
		block := "Relationships:"
		for _, rel := range p.Relationships {
			partner := string(rel.With)
			for _, other := range all {
				if other.ID == rel.With {
					partner = other.Name
					break
				}
			}
			block += "\n- " + EscapeXML(partner) + ": " + v.Render(EscapeXML(rel.Static))
		}
		extras = append(extras, block)
	}
	if example := v.Render(EscapeXML(strings.TrimSpace(p.ExampleDialogue))); example != "" {
		extras = append(extras, "Example dialogue (an example of "+EscapeXML(p.Name)+"'s voice, not an event of the story):\n"+example)
	}
	return extras
}

func personaParts(p world.Persona, all []world.Character, v preset.Vars) []Part {
	sections := []string{
		"Name: " + EscapeXML(p.Name),
		"Description: " + v.Render(EscapeXML(p.Description)),
		"Personality: " + v.Render(EscapeXML(p.Personality)),
		"Background: " + v.Render(EscapeXML(p.Scenario)),
	}
	sections = append(sections, personaExtras(p, all, v)...)
	return []Part{{
		Kind: PartPersona,
		Item: string(p.Key),
		Name: p.Name,
		Text: "<Persona>\n" + strings.Join(sections, layerSeparator) + "\n</Persona>\n",
	}}
}

func personaExtrasParts(p world.Persona, all []world.Character, v preset.Vars) []Part {
	extras := personaExtras(p, all, v)
	if len(extras) == 0 {
		return nil
	}
	return []Part{{
		Kind: PartPersona,
		Item: string(p.Key),
		Name: p.Name,
		Text: "<Persona>\n" + strings.Join(extras, layerSeparator) + "\n</Persona>\n",
	}}
}

func gameStateParts(room world.Room, v preset.Vars) []Part {
	text := ""
	if strings.TrimSpace(v.Render(EscapeXML(room.Description))) == "" {
		text = "<GameState>\nCurrent Room: " + EscapeXML(room.Name) + "\n</GameState>\n"
	} else {
		text = namedDescriptionLayer("GameState", "Current Room", room.Name, room.Description, v)
	}
	return []Part{{Kind: PartGameState, Item: string(room.ID), Name: "Room: " + room.Name, Text: text}}
}

func charactersPresentParts(present []world.Character) []Part {
	names := make([]string, 0, len(present))
	for _, c := range inIDOrder(present) {
		names = append(names, EscapeXML(c.Name))
	}
	body := "nobody"
	if len(names) > 0 {
		body = strings.Join(names, ", ")
	}
	return []Part{{Kind: PartCharactersPresent, Name: "Characters present", Text: "<CharactersPresent>" + body + "</CharactersPresent>\n"}}
}

func authorsNoteParts(note string, v preset.Vars) []Part {
	text := nonBlankLayer("<AuthorsNote>", strings.TrimSpace(v.Render(EscapeXML(note))), "</AuthorsNote>")
	if text == "" {
		return nil
	}
	return []Part{{Kind: PartAuthorsNote, Name: "Author's Note", Text: text}}
}

const objectiveLeadIn = "Where the author wants the story to go next. It has not happened unless the story above shows it.\n"

func objectiveParts(objectives []world.Objective, v preset.Vars) []Part {
	var parts []Part
	for _, o := range objectives {
		direction := strings.TrimSpace(v.Render(EscapeXML(o.Direction)))
		if direction == "" {
			continue
		}
		if len(parts) == 0 {
			direction = objectiveOpen + "\n" + objectiveLeadIn + direction
		} else {
			direction = layerSeparator + direction
		}
		parts = append(parts, Part{Kind: PartObjective, Item: string(o.Key), Name: string(o.Key), Text: direction})
	}
	if len(parts) == 0 {
		return nil
	}
	parts[len(parts)-1].Text += "\n" + objectiveClose + "\n"
	return parts
}

const nudgeLeadIn = "The narrator may let the Characters or the world bring this up, and the player may decline it.\n"

func nudgeParts(nudges []string, v preset.Vars) []Part {
	var parts []Part
	for _, nudge := range nudges {
		body := strings.TrimSpace(v.Render(EscapeXML(nudge)))
		if body == "" {
			continue
		}
		if len(parts) == 0 {
			body = nudgeOpen + "\n" + nudgeLeadIn + body
		} else {
			body = layerSeparator + body
		}
		parts = append(parts, Part{Kind: PartNudge, Name: "Trigger nudge", Text: body})
	}
	if len(parts) == 0 {
		return nil
	}
	parts[len(parts)-1].Text += "\n" + nudgeClose + "\n"
	return parts
}

func playerInputParts(text string) []Part {
	s := nonBlankLayer("<PlayerInput>", EscapeXML(SanitizeForPrompt(text)), "</PlayerInput>")
	if s == "" {
		return nil
	}
	return []Part{{Kind: PartPlayerInput, Name: "Player Input", Text: s}}
}

func eventParts(direction string) []Part {
	body := "Trigger direction: " + strings.TrimSpace(EscapeXML(direction)) + layerSeparator + eventInstruction
	return []Part{{
		Kind: PartEvent,
		Name: "Trigger event",
		Text: eventOpen + "\n" + body + "\n" + eventClose + "\n",
	}}
}

func guideParts(guide string) []Part {
	body := strings.TrimSpace(guide)
	if body == "" {
		return nil
	}
	return []Part{{
		Kind: PartGuide,
		Name: "Guided Generation",
		Text: "<Guide>\nTake the following into special consideration for your next message: " + EscapeXML(body) + "\n</Guide>\n",
	}}
}

func optionsDirectionParts(direction string) []Part {
	body := strings.TrimSpace(SanitizeForPrompt(strings.TrimSpace(direction)))
	if body == "" {
		return nil
	}
	return []Part{{
		Kind: PartOptionsDirection,
		Name: "Options direction",
		Text: "<Direction>\nTake the following into special consideration for these options: " + EscapeXML(body) + "\n</Direction>\n",
	}}
}
