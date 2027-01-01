package world

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// WithoutSpoilers gives what a person may read of a World before playing it. It copies only what
// is safe to read, so a field is hidden until it is added here.
//
// A starting scenario is hidden when one of its starting Objectives needs another Objective. A
// Keyed Character is hidden unless a starting scenario that is not hidden has the Character
// present. Personalities, secrets and the rest of the story are always hidden.
func (c Contents) WithoutSpoilers() Contents {
	out := Contents{
		World: World{WorldMeta: WorldMeta{
			Key: c.World.Key, Name: c.World.Name, Description: c.World.Description,
		}},
		Characters: map[ident.CharacterID]CardSheet{},
		Personas:   map[ident.PersonaKey]CardSheet{},
	}
	present := map[ident.CharacterID]bool{}
	for _, scenario := range c.World.Scenarios {
		if c.World.startsLater(scenario) {
			continue
		}
		out.World.Scenarios = append(out.World.Scenarios, Scenario{
			ID: scenario.ID, Name: scenario.Name, Description: scenario.Description, Text: scenario.Text,
			Characters: slices.Clone(scenario.Characters),
		})
		for _, id := range scenario.Characters {
			present[id] = true
		}
	}
	for id, sheet := range c.Characters {
		if present[id] || !c.World.Lorebook.IsCharacterKeyed(id) {
			out.Characters[id] = sheet.withoutSpoilers()
		}
	}
	for key, sheet := range c.Personas {
		out.Personas[key] = sheet.withoutSpoilers()
	}
	return out
}

// startsLater reports whether the starting scenario starts in the middle of the story.
func (w World) startsLater(scenario Scenario) bool {
	return slices.ContainsFunc(scenario.Objectives, func(key ident.ObjectiveKey) bool {
		objective, ok := w.Objective(key)
		return ok && len(objective.Needs) > 0
	})
}

func (s CardSheet) withoutSpoilers() CardSheet {
	return CardSheet{Name: s.Name, Description: s.Description, ProfileImage: s.ProfileImage, HeadshotImage: s.HeadshotImage}
}
