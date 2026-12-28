package prompt

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	objectiveStartedHeader = "Background material for this part of the story " +
		"(it has not happened unless the story shows it):"
	objectivePostCutHeader = "Still active from earlier in the story " +
		"(background material; it has not happened unless the story shows it):"
)

// objectivePlacements are the blocks that say where each Objective started and ended, placed like
// the Lore that loads in the story, so the text above a block never changes.
type objectivePlacements struct {
	atOpening []string
	postCut   []string
	// perKept holds the blocks after each kept Message.
	perKept  []string
	prompted []world.LoadedEntryKey
}

// objectiveStream collects the placements of one rendering of a prompt.
type objectiveStream struct {
	world    world.World
	vars     preset.Vars
	keptRows []HistoryMessage
	keptFrom int
	// ends and starts hold the blocks after each kept Message.
	ends, starts [][]string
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
		ends: make([][]string, len(keptRows)), starts: make([][]string, len(keptRows)),
	}
	for _, o := range r.n.World.Objectives {
		if state, ok := r.n.ObjectiveProgress[o.Key]; ok {
			s.place(o, state)
		}
	}
	s.out.perKept = make([]string, len(keptRows))
	for i := range keptRows {
		s.out.perKept[i] = strings.Join(slices.Concat(s.ends[i], s.starts[i]), "\n")
	}
	return s.out
}

func (s *objectiveStream) place(o world.Objective, state story.ObjectiveState) {
	endAt, ended := -1, false
	if state.Ended() && state.EndedAt != nil {
		endAt, ended = s.anchor(*state.EndedAt)
	}
	if state.StartedAt != nil {
		if pos, ok := s.anchor(*state.StartedAt); ok {
			s.starts[pos] = append(s.starts[pos], s.started(o, objectiveStartedHeader))
			// An end at the same Message follows its start, so the material comes before the
			// status.
			if ended && endAt == pos {
				s.starts[pos] = append(s.starts[pos], objectiveEndedBlock(o.Key, state.Status))
				return
			}
		} else if len(s.keptRows) == 0 || *state.StartedAt < s.keptRows[0].ID {
			switch {
			case s.keptFrom == 0:
				s.out.atOpening = append(s.out.atOpening, s.started(o, objectiveStartedHeader))
			case state.Status == story.ObjectiveCurrent && s.hasKeyedMaterial(o):
				s.out.postCut = append(s.out.postCut, s.started(o, objectivePostCutHeader))
			}
		}
	}
	if ended {
		s.ends[endAt] = append(s.ends[endAt], objectiveEndedBlock(o.Key, state.Status))
	}
}

// anchor is the position of the kept Message after which a block of the Message at belongs. It
// reports false for a Message before the kept history.
func (s *objectiveStream) anchor(at ident.MessageID) (int, bool) {
	if len(s.keptRows) == 0 || at < s.keptRows[0].ID {
		return 0, false
	}
	pos := slices.IndexFunc(s.keptRows, func(row HistoryMessage) bool { return row.ID >= at })
	return pos, pos >= 0
}

// started renders the block of an Objective that became current, with the keyed Lore of its
// material.
func (s *objectiveStream) started(o world.Objective, header string) string {
	var sections []string
	var seen []ident.LoreKey
	for _, key := range o.Material {
		entry, ok := s.world.Lorebook.Entry(key)
		if !ok || !s.world.Lorebook.IsKeyedEntry(world.LoreEntryKey(key)) || slices.Contains(seen, key) {
			continue
		}
		seen = append(seen, key)
		sections = append(sections, renderLoreEntry(entry, s.vars))
		s.out.prompted = append(s.out.prompted, world.LoreEntryKey(key))
	}
	block := "<ObjectiveStarted>\nObjective: " + string(o.Key) + "\n"
	if len(sections) > 0 {
		block += header + "\n" + strings.Join(sections, layerSeparator) + "\n"
	}
	return block + "</ObjectiveStarted>\n"
}

func (s *objectiveStream) hasKeyedMaterial(o world.Objective) bool {
	return slices.ContainsFunc(o.Material, func(key ident.LoreKey) bool {
		return s.world.Lorebook.IsKeyedEntry(world.LoreEntryKey(key))
	})
}

func objectiveEndedBlock(key ident.ObjectiveKey, status story.ObjectiveStatus) string {
	return "<ObjectiveEnded>\nObjective: " + string(key) + "\nStatus: " + string(status) + "\n</ObjectiveEnded>\n"
}
