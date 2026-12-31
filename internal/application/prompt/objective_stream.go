package prompt

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	objectiveStartedOpen   = "<ObjectiveStarted>"
	objectiveStartedClose  = "</ObjectiveStarted>"
	objectiveEndedOpen     = "<ObjectiveEnded>"
	objectiveEndedClose    = "</ObjectiveEnded>"
	objectiveStartedHeader = "Background material for this part of the story " +
		"(it has not happened unless the story shows it):"
	objectivePostCutHeader = "Still active from earlier in the story " +
		"(background material; it has not happened unless the story shows it):"
)

// Objective blocks anchor in the history stream like loaded Lore to keep the earlier prefix stable.
type objectivePlacements struct {
	atOpening [][]Part
	postCut   [][]Part
	perKept   [][]Part
	prompted  []world.LoadedEntryKey
}

type objectiveStream struct {
	world        world.World
	vars         preset.Vars
	keptRows     []HistoryMessage
	keptFrom     int
	ends, starts [][][]Part
	out          objectivePlacements
}

func (r *renderer) placeObjectives(vars preset.Vars, keptFrom int) objectivePlacements {
	if r.speaksForPlayer() {
		return objectivePlacements{}
	}
	keptFrom = min(keptFrom, len(r.n.History))
	keptRows := r.n.History[keptFrom:]
	s := objectiveStream{
		world: r.n.World, vars: vars, keptRows: keptRows, keptFrom: keptFrom,
		ends: make([][][]Part, len(keptRows)), starts: make([][][]Part, len(keptRows)),
	}
	for _, o := range r.n.World.Objectives {
		if state, ok := r.n.ObjectiveProgress[o.Key]; ok {
			s.place(o, state)
		}
	}
	s.out.perKept = make([][]Part, len(keptRows))
	for i := range keptRows {
		s.out.perKept[i] = joinObjectiveBlocks(s.ends[i], s.starts[i])
	}
	return s.out
}

func joinObjectiveBlocks(ends, starts [][]Part) []Part {
	if len(ends) == 0 && len(starts) == 0 {
		return nil
	}
	var out []Part
	appendBlock := func(block []Part) {
		if len(block) == 0 {
			return
		}
		if len(out) > 0 {
			out[len(out)-1].Text += "\n"
		}
		out = append(out, block...)
	}
	for _, b := range ends {
		appendBlock(b)
	}
	for _, b := range starts {
		appendBlock(b)
	}
	return out
}

func (s *objectiveStream) place(o world.Objective, state story.ObjectiveState) {
	endAt, ended := -1, false
	if state.Ended() && state.EndedAt != nil {
		endAt, ended = s.anchor(*state.EndedAt)
	}
	if state.StartedAt != nil {
		if pos, ok := s.anchor(*state.StartedAt); ok {
			s.starts[pos] = append(s.starts[pos], s.startedParts(o, objectiveStartedHeader))
			// An end at the same Message follows its start, so the material comes before the
			// status.
			if ended && endAt == pos {
				s.starts[pos] = append(s.starts[pos], objectiveEndedParts(o.Key, state.Status))
				return
			}
		} else if len(s.keptRows) == 0 || *state.StartedAt < s.keptRows[0].ID {
			switch {
			case s.keptFrom == 0:
				s.out.atOpening = append(s.out.atOpening, s.startedParts(o, objectiveStartedHeader))
			case state.Status == story.ObjectiveCurrent && s.hasKeyedMaterial(o):
				s.out.postCut = append(s.out.postCut, s.startedParts(o, objectivePostCutHeader))
			}
		}
	}
	if ended {
		s.ends[endAt] = append(s.ends[endAt], objectiveEndedParts(o.Key, state.Status))
	}
}

func (s *objectiveStream) anchor(at ident.MessageID) (int, bool) {
	if len(s.keptRows) == 0 || at < s.keptRows[0].ID {
		return 0, false
	}
	pos := slices.IndexFunc(s.keptRows, func(row HistoryMessage) bool { return row.ID >= at })
	return pos, pos >= 0
}

func (s *objectiveStream) startedParts(o world.Objective, header string) []Part {
	type matSection struct {
		key  ident.LoreKey
		name string
		text string
	}
	var sections []matSection
	var seen []ident.LoreKey
	for _, key := range o.Material {
		entry, ok := s.world.Lorebook.Entry(key)
		if !ok || !s.world.Lorebook.IsKeyedEntry(world.LoreEntryKey(key)) || slices.Contains(seen, key) {
			continue
		}
		seen = append(seen, key)
		sections = append(sections, matSection{key: key, name: entry.Name, text: renderLoreEntry(entry, s.vars)})
		s.out.prompted = append(s.out.prompted, world.LoreEntryKey(key))
	}
	head := objectiveStartedOpen + "\nObjective: " + EscapeXML(string(o.Key)) + "\n"
	startedName := string(o.Key) + " (started)"
	if len(sections) == 0 {
		return []Part{{Kind: PartObjectiveStarted, Item: string(o.Key), Name: startedName, Text: head + objectiveStartedClose + "\n"}}
	}
	parts := make([]Part, 0, 1+len(sections))
	parts = append(parts, Part{Kind: PartObjectiveStarted, Item: string(o.Key), Name: startedName, Text: head + header + "\n"})
	for i, sec := range sections {
		text := sec.text
		if i > 0 {
			text = layerSeparator + text
		}
		if i == len(sections)-1 {
			text += "\n" + objectiveStartedClose + "\n"
		}
		parts = append(parts, Part{Kind: PartObjectiveLore, Item: string(sec.key), Name: sec.name, Text: text})
	}
	return parts
}

func (s *objectiveStream) hasKeyedMaterial(o world.Objective) bool {
	return slices.ContainsFunc(o.Material, func(key ident.LoreKey) bool {
		return s.world.Lorebook.IsKeyedEntry(world.LoreEntryKey(key))
	})
}

func objectiveEndedParts(key ident.ObjectiveKey, status story.ObjectiveStatus) []Part {
	return []Part{{
		Kind: PartObjectiveEnded,
		Item: string(key),
		Name: string(key) + " (ended)",
		Text: objectiveEndedOpen + "\nObjective: " + EscapeXML(string(key)) + "\nStatus: " + EscapeXML(string(status)) + "\n" + objectiveEndedClose + "\n",
	}}
}
