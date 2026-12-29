package quantifier

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type Input struct {
	Preset  preset.Preset
	World   world.World // must include its Characters and map
	Persona world.Persona
	// Room and Present are the state before the Narration.
	Room       world.Room
	Present    []world.Character
	AddedRooms []world.Room
	// Recent are the last Messages before the Narration, oldest first.
	Recent       []story.Row
	Latest       string
	StartPremise string
}

func inIDOrder(characters []world.Character) []world.Character {
	return slices.SortedFunc(slices.Values(characters), func(a, b world.Character) int { return cmp.Compare(a.ID, b.ID) })
}

var compassOrder = []string{"north", "south", "east", "west", "up", "down"}

func exitList(exits map[string]ident.RoomID) string {
	rank := func(direction string) int {
		if i := slices.Index(compassOrder, direction); i >= 0 {
			return i
		}
		return len(compassOrder)
	}
	directions := slices.SortedFunc(maps.Keys(exits), func(a, b string) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a, b))
	})
	for i, direction := range directions {
		directions[i] = direction + ": " + string(exits[direction])
	}
	return strings.Join(directions, ", ")
}

func (in Input) Prompt() (system, user string) {
	vars := preset.NewVars(in.Persona.Name)
	vars.PersonaDescription = in.Persona.Description
	vars.PersonaPersonality = in.Persona.Personality
	vars.PersonaBackground = in.Persona.Scenario

	var s strings.Builder
	s.WriteString(vars.Render(in.Preset.AssembledText(nil)))
	if s.Len() > 0 {
		s.WriteString("\n\n")
	}
	s.WriteString("<AvailableCharacterIds>\n")
	for _, c := range inIDOrder(in.World.Characters) {
		s.WriteString("  <Character id=\"" + string(c.ID) + "\" name=\"" + c.Name + "\"")
		if tags := in.World.Lorebook.CharacterTags(c.ID, c.Name); len(tags) > 0 {
			s.WriteString(" tags=\"" + strings.Join(tags, ", ") + "\"")
		}
		s.WriteString("/>\n")
	}
	s.WriteString("</AvailableCharacterIds>\n\n")
	if len(in.World.Map.Regions) > 0 {
		s.WriteString("<AvailableRegions>\n")
		for _, region := range in.World.Map.Regions {
			s.WriteString("  <Region id=\"" + string(region.ID) + "\" name=\"" + region.Name + "\"/>\n")
		}
		s.WriteString("</AvailableRegions>\n\n")
	}
	s.WriteString("<AvailableRooms>\n")
	rooms := in.World.Map.Rooms()
	added := slices.SortedFunc(slices.Values(in.AddedRooms), func(a, b world.Room) int { return cmp.Compare(a.ID, b.ID) })
	for _, room := range append(rooms, added...) {
		s.WriteString("  <Room id=\"" + string(room.ID) + "\" name=\"" + room.Name + "\"")
		if room.RegionID != "" {
			s.WriteString(" region=\"" + string(room.RegionID) + "\"")
		}
		if len(room.Exits) > 0 {
			s.WriteString(" exits=\"" + exitList(room.Exits) + "\"")
		}
		s.WriteString("/>\n")
	}
	s.WriteString("</AvailableRooms>\n")
	var u strings.Builder
	u.WriteString(in.roomContext(vars))
	u.WriteString("<LatestMessage>\n  " + in.Latest + "\n</LatestMessage>\n\n")
	u.WriteString("Base your decision on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>.\n")
	return s.String(), u.String()
}

func (in Input) roomContext(vars preset.Vars) string {
	var b strings.Builder
	b.WriteString("<CurrentRoom>\n  <Name>" + in.Room.Name + "</Name>\n")
	if strings.TrimSpace(in.Room.Description) != "" {
		b.WriteString("  <Description>" + in.Room.Description + "</Description>\n")
	}
	if in.Room.NavigationDescription != "" {
		b.WriteString("  <Navigation>" + in.Room.NavigationDescription + "</Navigation>\n")
	}
	b.WriteString("</CurrentRoom>\n\n")
	if len(in.Present) > 0 {
		b.WriteString("<PreviousCharactersPresent>\n")
		for _, c := range inIDOrder(in.Present) {
			b.WriteString("  <Character id=\"" + string(c.ID) + "\" name=\"" + c.Name + "\">" + vars.Render(c.Description) + "</Character>\n")
		}
		b.WriteString("</PreviousCharactersPresent>\n\n")
	}
	if block := prompt.RenderStartPremise(in.StartPremise); block != "" {
		b.WriteString(block + "\n\n")
	}
	if len(in.Recent) > 0 {
		b.WriteString("<RecentHistory>\n")
		for _, row := range in.Recent {
			label := in.Persona.Name
			if story.IsNarrationKind(row.Kind) {
				label = "Narrator"
			}
			if label == "" {
				b.WriteString("  <Entry>" + row.Text + "</Entry>\n")
			} else {
				b.WriteString("  <Entry sender=\"" + label + "\">" + row.Text + "</Entry>\n")
			}
		}
		b.WriteString("</RecentHistory>\n\n")
	}
	return b.String()
}

func (in Input) Messages() []ports.Message {
	system, user := in.Prompt()
	return []ports.Message{{Role: ports.RoleSystem, Text: system}, {Role: ports.RoleUser, Text: user}}
}
