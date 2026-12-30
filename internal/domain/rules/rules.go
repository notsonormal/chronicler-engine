// Package rules holds the Game rules: what a Quantifier reading does to the state of a
// Game, including movement, added Rooms, Characters present, Trigger evaluation,
// encounter tracking and player Room choices.
package rules

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type QuantifierResult struct {
	Present            []ident.CharacterID
	Destination        string
	NewRoomDescription string
	NewRoomRegion      AddedRoomRegion
	NewRoomJoins       string // empty for a Room that stands on its own
	NewRoomDirection   string
}

// The zero value names no Region, so the added Room joins the Region of the Room that the player leaves.
type AddedRoomRegion struct {
	Outside bool
	Named   ident.RegionID
}

// Kind identifies which generation produced the QuantifierResult so Objective counting and
// completion match the generation rules.
type Kind int

const (
	KindNarration Kind = iota
	KindImpersonate
	KindEvent
)

type Outcome struct {
	State story.SwipeState
	// Fired is nil for event Narrations and when only load-only Triggers matched.
	Fired         *story.EventRecord
	UnknownRegion ident.RegionID
	UnknownJoin   string
}

func Keeping(state story.SwipeState) QuantifierResult {
	return QuantifierResult{Present: slices.Clone(state.CharactersPresent)}
}

const addedRoomFallbackDescription = "A place you have never seen before."

// checked are the Objectives that the Objective check found done; they end together with those
// of the event Trigger, before the Triggers read the Objectives. An event Narration moves the
// player but fires no Trigger; eventTrigger is read for no other kind.
func Apply(
	kind Kind,
	state story.SwipeState,
	result QuantifierResult,
	checked []story.CompletedObjective,
	eventTrigger ident.TriggerKey,
	w world.World,
	personaName string,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) (Outcome, error) {
	isEvent := kind == KindEvent
	state = story.CloneSwipeState(state)
	previous := slices.Clone(state.CharactersPresent)
	state.Objectives.Join(w.Objectives)
	var dueOnStart []world.Trigger
	if kind == KindNarration {
		dueOnStart = DueNudges(state, w)
		markNudgesShown(&state, dueOnStart) // before the counting below
	}
	unknownRegion, unknownJoin := moveIfNamed(&state, result, w.Map)
	if err := checkConsistent(state, w); err != nil {
		return Outcome{}, err
	}
	state.CharactersPresent = []ident.CharacterID{}
	for _, id := range result.Present {
		if _, known := w.Character(id); known && !slices.Contains(state.CharactersPresent, id) {
			state.CharactersPresent = append(state.CharactersPresent, id)
		}
	}
	if kind == KindNarration {
		state.NarrationCount++
		state.Objectives.CountNarration()
	}
	// Order matters: count, end the Objectives of the event Narration, Triggers (holding back
	// the done_by Triggers of the new Objectives), then end by the Triggers that matched.
	done := slices.Clone(checked)
	if isEvent {
		done = append(done, doneBy(state, eventTrigger, w)...)
	}
	heldBackDoneBy := advanceObjectives(&state, done, w, currentMessage, keptHistoryFloor)
	var fired *story.EventRecord
	if !isEvent {
		matching := evaluateTriggers(state, w, heldBackDoneBy)
		fired = applyMatchingTriggers(&state, w, personaName, dueOnStart, matching, currentMessage, keptHistoryFloor)
		if done := doneByMatched(state, matching, w); len(done) > 0 {
			advanceObjectives(&state, done, w, currentMessage, keptHistoryFloor)
		}
	}
	state.EventRecord = story.CloneEventRecord(fired)

	// Enter/leave transitions run after Trigger evaluation so first-meeting conditions observe
	// times_met before the Character's visit increments it.
	now := state.CharactersPresent
	for _, id := range now {
		if !slices.Contains(previous, id) {
			e := state.Encounters[id]
			e.CurrentlyMeeting = true
			e.TimesMet++
			state.Encounters[id] = e
		}
	}
	for _, id := range previous {
		if !slices.Contains(now, id) {
			e := state.Encounters[id]
			e.CurrentlyMeeting = false
			state.Encounters[id] = e
		}
	}
	if err := checkConsistent(state, w); err != nil {
		return Outcome{}, err
	}
	return Outcome{State: state, Fired: fired, UnknownRegion: unknownRegion, UnknownJoin: unknownJoin}, nil
}

func moveIfNamed(state *story.SwipeState, r QuantifierResult, m world.Map) (unknownRegion ident.RegionID, unknownJoin string) {
	destination := strings.TrimSpace(r.Destination)
	if destination == "" {
		return "", ""
	}
	before := state.CurrentRoomID
	id, found := roomNamed(*state, m, destination)
	road := story.OnTheRoad()
	switch {
	case found:
	case nameKey(destination) == nameKey(road.Name):
		state.AddedRooms[road.ID] = road
		id = road.ID
	default:
		description := strings.TrimSpace(r.NewRoomDescription)
		if description == "" {
			description = addedRoomFallbackDescription
		}
		region := currentRegion(*state, m)
		switch named := r.NewRoomRegion.Named; {
		case r.NewRoomRegion.Outside:
			region = ""
		case m.HasRegion(named):
			region = named
		case named != "":
			unknownRegion = named
		}
		joins, exists := roomNamed(*state, m, strings.TrimSpace(r.NewRoomJoins))
		if !exists {
			unknownJoin = strings.TrimSpace(r.NewRoomJoins)
		}
		id = addRoom(state, m, story.AddedRoom{
			Name: destination, Description: description, RegionID: region,
			Joins: joins, Direction: strings.TrimSpace(r.NewRoomDirection),
		})
	}
	state.CurrentRoomID = id
	if id != before {
		state.PlayerChosenRoom = false
	}
	return unknownRegion, unknownJoin
}

func currentRegion(state story.SwipeState, m world.Map) ident.RegionID {
	room, _ := state.Room(m)
	return room.RegionID
}

func checkConsistent(state story.SwipeState, w world.World) error {
	if _, ok := state.Room(w.Map); !ok {
		return fmt.Errorf("current_room_id '%s' not found in map or added_rooms", state.CurrentRoomID)
	}
	for _, id := range state.CharactersPresent {
		if _, ok := w.Character(id); !ok {
			return fmt.Errorf("characters_present contains Character '%s' which is not in the characters map", id)
		}
	}
	for _, id := range sortedKeys(state.Encounters) {
		if _, ok := w.Character(id); !ok {
			return fmt.Errorf("encounters references unknown Character '%s'", id)
		}
	}
	return nil
}

func sortedKeys[V any](m map[ident.CharacterID]V) []ident.CharacterID {
	keys := make([]ident.CharacterID, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

var (
	joinedIntoTheWord = regexp.MustCompile(`['\x{2019}\p{M}]`)
	separator         = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

// nameKey is the spelling-independent form of a Room name: the Quantifier writes a Room id
// or a plain name, and a later Narration can spell the same place another way.
func nameKey(name string) string {
	joined := joinedIntoTheWord.ReplaceAllString(strings.ToLower(name), "")
	var words []string
	for _, word := range separator.Split(joined, -1) {
		if word != "" {
			words = append(words, word)
		}
	}
	if len(words) > 1 && words[0] == "the" {
		words = words[1:]
	}
	return strings.Join(words, " ")
}

func roomNamed(state story.SwipeState, m world.Map, destination string) (ident.RoomID, bool) {
	exact := ident.RoomID(destination)
	if _, ok := m.Room(exact); ok {
		return exact, true
	}
	if _, ok := state.AddedRooms[exact]; ok {
		return exact, true
	}
	key := nameKey(destination)
	if key == "" {
		return "", false
	}
	spellsTheSame := func(id ident.RoomID, name string) bool {
		return nameKey(name) == key || nameKey(string(id)) == key
	}
	for _, room := range m.Rooms() {
		if spellsTheSame(room.ID, room.Name) {
			return room.ID, true
		}
	}
	ids := make([]string, 0, len(state.AddedRooms))
	for id := range state.AddedRooms {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		if room := state.AddedRooms[ident.RoomID(id)]; spellsTheSame(room.ID, room.Name) {
			return room.ID, true
		}
	}
	return "", false
}

func addRoom(state *story.SwipeState, m world.Map, room story.AddedRoom) ident.RoomID {
	slug := strings.ReplaceAll(nameKey(room.Name), " ", "_")
	if slug == "" {
		slug = "room"
	}
	base := "added_" + slug
	id := ident.RoomID(base)
	for n := 2; roomExists(*state, m, id); n++ {
		id = ident.RoomID(fmt.Sprintf("%s_%d", base, n))
	}
	room.ID = id
	state.AddedRooms[id] = room
	return id
}

func roomExists(state story.SwipeState, m world.Map, id ident.RoomID) bool {
	if _, inMap := m.Room(id); inMap {
		return true
	}
	_, added := state.AddedRooms[id]
	return added
}
