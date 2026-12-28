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
	loadedLoreAddedHeader   = "Added to the story here:"
	loadedLorePostCutHeader = "Still active from earlier in the story:"
)

// nonBlankLayer returns an empty string for a blank body because an empty tagged block reads
// to the model as an empty instruction.
func nonBlankLayer(open, body, closing string) string {
	if strings.TrimSpace(body) == "" {
		return ""
	}
	return open + "\n" + body + "\n" + closing + "\n"
}

// RenderStartPremise renders a Scenario's Start premise block, or returns "" when blank.
func RenderStartPremise(premise string) string {
	trimmed := strings.TrimSpace(premise)
	if trimmed == "" {
		return ""
	}
	return "<StartPremise>\nHow things stood when the story began. The player does not see this note.\n" + trimmed + "\n</StartPremise>"
}

func startPremiseLayer(premise string) string {
	block := RenderStartPremise(premise)
	if block == "" {
		return ""
	}
	return block + "\n"
}

func namedDescriptionLayer(tag, label, name, description string, v preset.Vars) string {
	return "<" + tag + ">\n" + label + ": " + name + "\n\n" + v.Render(description) + "\n\n</" + tag + ">\n"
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

func worldLoreLayer(w world.World, v preset.Vars) string {
	alwaysOn, _ := w.Lorebook.PartitionEntries()
	if len(alwaysOn) == 0 {
		return namedDescriptionLayer("WorldLore", "World", w.Name, w.Description, v)
	}
	rendered := make([]string, len(alwaysOn))
	for i, entry := range alwaysOn {
		rendered[i] = renderLoreEntry(entry, v)
	}
	return "<WorldLore>\nWorld: " + w.Name + "\n\n" + v.Render(w.Description) + "\n\n" +
		strings.Join(rendered, layerSeparator) + "\n\n</WorldLore>\n"
}

func renderLoreEntry(entry world.LoreEntry, v preset.Vars) string {
	return "--- " + entry.Name + " ---\n" + v.Render(strings.TrimSpace(entry.Text))
}

func characterCardsLayerWithPartners(all []world.Character, visibleIDs map[ident.CharacterID]bool, v preset.Vars) string {
	if len(all) == 0 {
		return "<CharacterCards>\nNo Characters in this World.\n</CharacterCards>\n"
	}
	var cards []string
	for _, c := range inIDOrder(all) {
		if visibleIDs != nil && !visibleIDs[c.ID] {
			continue
		}
		cards = append(cards, characterCardWithPartners(c, all, visibleIDs, v))
	}
	if len(cards) == 0 {
		return ""
	}
	return "<CharacterCards>\n" + strings.Join(cards, layerSeparator) + "\n</CharacterCards>\n"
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
		"--- " + c.Name + " ---",
		"Description: " + v.Render(c.Description),
		"Personality: " + v.Render(c.Personality),
	}
	if scenario := v.Render(strings.TrimSpace(c.Scenario)); scenario != "" {
		lines = append(lines, "Scenario: "+scenario)
	}
	if secrets := v.Render(strings.TrimSpace(c.Secrets)); secrets != "" {
		lines = append(lines, "Secrets (dramatic irony): "+secrets)
	}
	var visibleRels []world.Relationship
	for _, rel := range c.Relationships {
		// Hide only lines toward an unloaded World Character; Persona relationships stay visible.
		if visiblePartnerIDs == nil || visiblePartnerIDs[rel.With] || !hasCharacterID(all, rel.With) {
			visibleRels = append(visibleRels, rel)
		}
	}
	if len(visibleRels) > 0 {
		block := "Relationships:"
		for _, rel := range visibleRels {
			partner := string(rel.With)
			for _, other := range all {
				if other.ID == rel.With {
					partner = other.Name
					break
				}
			}
			block += "\n- " + partner + ": " + v.Render(rel.Static)
		}
		lines = append(lines, block)
	}
	if example := v.Render(strings.TrimSpace(c.ExampleDialogue)); example != "" {
		lines = append(lines, "Example dialogue (an example of her voice, not an event of the story):\n"+example)
	}
	return strings.Join(lines, "\n")
}

func renderLoadedLoreBlock(
	w world.World,
	all []world.Character,
	keys []world.LoadedEntryKey,
	visiblePartnerIDs map[ident.CharacterID]bool,
	header string,
	v preset.Vars,
) string {
	sorted := dedupeAndSortKeys(keys)
	var sections []string
	for _, key := range sorted {
		if section, ok := renderSingleLoadedEntry(w, all, key, visiblePartnerIDs, v); ok {
			sections = append(sections, section)
		}
	}
	if len(sections) == 0 {
		return ""
	}
	return "<LoadedLore>\n" + header + "\n" + strings.Join(sections, layerSeparator) + "\n</LoadedLore>\n"
}

func renderSingleLoadedEntry(
	w world.World,
	all []world.Character,
	key world.LoadedEntryKey,
	visiblePartnerIDs map[ident.CharacterID]bool,
	v preset.Vars,
) (string, bool) {
	if !w.Lorebook.IsKeyedEntry(key) {
		return "", false
	}
	if key.Kind == world.EntryCharacter {
		ch, ok := findCharacter(all, key.CharacterID)
		if !ok {
			return "", false
		}
		return characterCardWithPartners(ch, all, visiblePartnerIDs, v), true
	}
	entry, ok := w.Lorebook.Entry(key.LoreKey)
	if !ok {
		return "", false
	}
	return renderLoreEntry(entry, v), true
}

func dedupeAndSortKeys(keys []world.LoadedEntryKey) []world.LoadedEntryKey {
	if len(keys) == 0 {
		return nil
	}
	sorted := slices.Clone(keys)
	slices.SortFunc(sorted, world.LoadedEntryKey.Compare)
	return slices.Compact(sorted)
}

func personaExtras(p world.Persona, v preset.Vars) []string {
	var extras []string
	if secrets := v.Render(strings.TrimSpace(p.Secrets)); secrets != "" {
		extras = append(extras, "Secrets (dramatic irony): "+secrets)
	}
	if len(p.Relationships) > 0 {
		block := "Relationships:"
		for _, rel := range p.Relationships {
			block += "\n- " + string(rel.With) + ": " + v.Render(rel.Static)
		}
		extras = append(extras, block)
	}
	if example := v.Render(strings.TrimSpace(p.ExampleDialogue)); example != "" {
		extras = append(extras, "Example dialogue (an example of "+p.Name+"'s voice, not an event of the story):\n"+example)
	}
	return extras
}

func personaLayer(p world.Persona, v preset.Vars) string {
	sections := []string{
		"Name: " + p.Name,
		"Description: " + v.Render(p.Description),
		"Personality: " + v.Render(p.Personality),
		"Background: " + v.Render(p.Scenario),
	}
	sections = append(sections, personaExtras(p, v)...)
	return "<Persona>\n" + strings.Join(sections, layerSeparator) + "\n</Persona>\n"
}

func personaExtrasLayer(p world.Persona, v preset.Vars) string {
	extras := personaExtras(p, v)
	if len(extras) == 0 {
		return ""
	}
	return "<Persona>\n" + strings.Join(extras, layerSeparator) + "\n</Persona>\n"
}

func gameStateLayer(room world.Room, v preset.Vars) string {
	if strings.TrimSpace(room.Description) == "" {
		return "<GameState>\nCurrent Room: " + room.Name + "\n</GameState>\n"
	}
	return namedDescriptionLayer("GameState", "Current Room", room.Name, room.Description, v)
}

func charactersPresentLayer(present []world.Character) string {
	names := make([]string, 0, len(present))
	for _, c := range inIDOrder(present) {
		names = append(names, c.Name)
	}
	body := "nobody"
	if len(names) > 0 {
		body = strings.Join(names, ", ")
	}
	return "<CharactersPresent>" + body + "</CharactersPresent>\n"
}

func authorsNoteLayer(note string, v preset.Vars) string {
	return nonBlankLayer("<AuthorsNote>", strings.TrimSpace(v.Render(note)), "</AuthorsNote>")
}

const objectiveLeadIn = "Where the author wants the story to go next. It has not happened unless the story above shows it.\n"

// objectiveLayer renders the directions of the current Objectives. A direction is data of the
// World's author, so it renders template variables and is not sanitized.
func objectiveLayer(objectives []world.Objective, v preset.Vars) string {
	var directions []string
	for _, o := range objectives {
		if direction := strings.TrimSpace(v.Render(o.Direction)); direction != "" {
			directions = append(directions, direction)
		}
	}
	if len(directions) == 0 {
		return ""
	}
	return "<Objective>\n" + objectiveLeadIn + strings.Join(directions, "\n\n") + "\n</Objective>\n"
}

const nudgeLeadIn = "The narrator may let the Characters or the world bring this up, and the player may decline it.\n"

// nudgeLayer renders the due nudge texts. A nudge is author data from a World Trigger, so it
// renders template variables and is not sanitized.
func nudgeLayer(nudges []string, v preset.Vars) string {
	var bodies []string
	for _, nudge := range nudges {
		if body := strings.TrimSpace(v.Render(nudge)); body != "" {
			bodies = append(bodies, body)
		}
	}
	if len(bodies) == 0 {
		return ""
	}
	return "<Nudge>\n" + nudgeLeadIn + strings.Join(bodies, "\n\n") + "\n</Nudge>\n"
}

func playerInputLayer(text string) string {
	return nonBlankLayer("<PlayerInput>", SanitizeForPrompt(text), "</PlayerInput>")
}

func guideLayer(guide string) string {
	body := strings.TrimSpace(guide)
	if body == "" {
		return ""
	}
	return "<Guide>\nTake the following into special consideration for your next message: " + body + "\n</Guide>\n"
}

func optionsDirectionLayer(direction string) string {
	body := strings.TrimSpace(SanitizeForPrompt(strings.TrimSpace(direction)))
	if body == "" {
		return ""
	}
	return "<Direction>\nTake the following into special consideration for these options: " + body + "\n</Direction>\n"
}
