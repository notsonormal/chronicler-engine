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
	NewRoomJoins       string
	NewRoomDirection   string
}

// The zero value names no Region, so the added Room joins the Region of the Room that the player leaves.
type AddedRoomRegion struct {
	Outside bool
	Named   ident.RegionID
}

type Kind int

const (
	KindNarration Kind = iota
	KindImpersonate
	KindEvent
)

type Outcome struct {
	State         story.SwipeState
	Fired         *story.EventRecord
	UnknownRegion ident.RegionID
	UnknownJoin   string
	// Nudges are the Nudges that the Narration showed.
	Nudges []world.Trigger
	// Events are the Events and what only loads, each with its reasons. An event Narration
	// evaluates none.
	Events []Evaluated
}

func Keeping(state story.SwipeState) QuantifierResult {
	return QuantifierResult{Present: slices.Clone(state.CharactersPresent)}
}

func Apply(
	kind Kind,
	state story.SwipeState,
	result QuantifierResult,
	checked []story.CompletedObjective,
	eventTrigger ident.TriggerKey,
	w world.World,
	persona world.Persona,
	perspective world.Perspective,
	tense world.Tense,
	nudges story.NudgesMode,
	events story.EventsMode,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) (Outcome, error) {
	isEvent := kind == KindEvent
	state = story.CloneSwipeState(state)
	previous := slices.Clone(state.CharactersPresent)
	state.Objectives.Join(w.Objectives)
	var dueOnStart []world.Trigger
	if kind == KindNarration {
		dueOnStart = DueNudges(state, w, nudges)
		markNudgesShown(&state, dueOnStart) // before the counting below
	}
	unknownRegion, unknownJoin := moveIfNamed(&state, result, w.Map)
	if _, ok := state.Room(w.Map); !ok {
		return Outcome{}, fmt.Errorf("current_room_id '%s' not found in map or added_rooms", state.CurrentRoomID)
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
	var evaluated []Evaluated
	if !isEvent {
		var matching []world.Trigger
		matching, evaluated = evaluateTriggers(state, w, heldBackDoneBy, events)
		fired = applyMatchingTriggers(&state, w, persona, perspective, tense, dueOnStart, matching, currentMessage, keptHistoryFloor)
		if done := doneByMatched(state, matching, w); len(done) > 0 {
			advanceObjectives(&state, done, w, currentMessage, keptHistoryFloor)
		}
	}
	state.EventRecord = story.CloneEventRecord(fired)

	// Enter transitions run after Trigger evaluation so first-meeting conditions observe
	// times_met before the Character's visit increments it.
	now := state.CharactersPresent
	for _, id := range now {
		if !slices.Contains(previous, id) {
			e := state.Encounters[id]
			e.TimesMet++
			state.Encounters[id] = e
		}
	}
	return Outcome{State: state, Fired: fired, UnknownRegion: unknownRegion, UnknownJoin: unknownJoin, Nudges: dueOnStart, Events: evaluated}, nil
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

var (
	joinedIntoTheWord = regexp.MustCompile(`['\x{2019}\p{M}]`)
	separator         = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

// Quantifier outputs can name the same Room by id, plain name, or variant spelling across Messages.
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
