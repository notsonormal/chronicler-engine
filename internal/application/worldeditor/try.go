package worldeditor

import (
	"context"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/objectivecheck"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// "Try it" runs the rules of a Game without a model: the author says what the AI would say. Nothing
// is stored. The Event and Nudge settings are those of a new Game.

// MaxTryNarrations is the number of Narrations after which "Try it" asks for a new start.
const MaxTryNarrations = 200

// quietNarrations is the number of Narrations without anything from the World after which a real player
// can feel stuck.
const quietNarrations = 3

// TryPlay is a start and what the author said for each Narration after it. The browser holds it.
type TryPlay struct {
	// A start is a starting scenario or an Objective. With neither, it is the default starting scenario.
	Scenario  ident.ScenarioID   `json:"scenario,omitempty"`
	Objective ident.ObjectiveKey `json:"objective,omitempty"`
	Answers   []TryAnswer        `json:"answers,omitempty"`
}

// TryAnswer is one Narration: what the player types, where the player is then, who is there, and which
// end conditions are met.
type TryAnswer struct {
	Text    string               `json:"text,omitempty"`
	Room    ident.RoomID         `json:"room,omitempty"`
	Present []ident.CharacterID  `json:"present,omitempty"`
	Done    []ident.ObjectiveKey `json:"done,omitempty"`
}

// TryHappened is an Event or a Nudge that came.
type TryHappened struct {
	Part  world.PartRef
	Name  string
	Nudge bool
	Text  string
}

// TryNamed is a part that "Try it" says something about.
type TryNamed struct {
	Part world.PartRef
	Name string
}

// TryResult is what follows from one Narration.
type TryResult struct {
	Text string
	// MovedTo is set when the player is in another Room than before.
	MovedTo *TryNamed
	Nudges  []TryHappened
	Event   *TryHappened
	Ended   []TryNamed
	Started []TryNamed
	Loaded  []TryNamed
	// Stuck is set on the Narration that makes a row of them without anything from the World.
	Stuck bool
	// State is the state of a Game after this Narration.
	State story.SwipeState
}

// TryReason is one condition, and whether it is met.
type TryReason struct {
	Met  bool
	Text string
}

// TryWaiting is an Event or a Nudge that can still come.
type TryWaiting struct {
	TryHappened
	Ready   bool
	Reasons []TryReason
}

// TryCurrent is a current Objective.
type TryCurrent struct {
	TryNamed
	Narrations int
	// DoneWhen is set when the author says whether the Objective has ended.
	DoneWhen string
}

// TryNow is where the story stands.
type TryNow struct {
	Room       TryNamed
	Objectives []TryCurrent
	// Ends are the Objectives whose end condition the author can say is met with the next Narration.
	Ends []TryCurrent
	// AllEnded says that the World has Objectives and none is left.
	AllEnded bool
	Loaded   []TryNamed
	Present  []ident.CharacterID
	Waiting  []TryWaiting
	// Later counts the Events and Nudges of Objectives that have not started.
	Later    int
	Happened []TryHappened
}

// TryPage is the screen "Try it".
type TryPage struct {
	Key     ident.WorldKey
	Name    string
	CanUndo bool
	CanRedo bool
	Tally   Tally

	// Play is what was played: an answer that could not be played is not in it.
	Play TryPlay
	// Opening is the text of the starting scenario.
	Opening string
	Started []TryNamed
	Results []TryResult
	// Stopped says why the story ends before the last answer, and Full that no more are taken.
	Stopped string
	Full    bool
	Now     TryNow

	Scenarios  []world.Scenario
	Objectives []world.Objective
	Rooms      []world.Region
	Exits      map[string]ident.RoomID
	Characters []world.Character
	// Reason is why a World has nothing to try.
	Reason string
}

// tryWorld is the World that is tried, with its cards, and who plays it.
type tryWorld struct {
	w       world.World
	persona world.Persona
}

// Try plays through a World. found is false when there is no such World.
func (r *Reader) Try(ctx context.Context, key ident.WorldKey, play TryPlay) (page TryPage, found bool, err error) {
	c, found, err := r.contents(ctx, key)
	if err != nil || !found {
		return TryPage{}, found, err
	}
	undo, redo, err := r.worlds.Steps(ctx, key)
	if err != nil {
		return TryPage{}, false, err
	}
	tried := tryWorld{w: c.World}
	tried.w.Characters = c.CharacterList()
	if personas := c.PersonaList(); len(personas) > 0 {
		tried.persona = personas[0]
	}
	page = tried.play(play)
	page.Key, page.Name, page.CanUndo, page.CanRedo, page.Tally = c.World.Key, c.World.Name, undo, redo, checked(c).Tally
	return page, true, nil
}

func (t tryWorld) play(play TryPlay) TryPage {
	w := t.w
	page := TryPage{
		Play: TryPlay{Scenario: play.Scenario, Objective: play.Objective}, Scenarios: w.Scenarios, Objectives: w.Objectives,
		Rooms: w.Map.Regions, Characters: w.Characters,
	}
	state, opening, reason := t.start(play)
	if reason != "" {
		page.Reason = reason
		return page
	}
	page.Opening = opening
	page.Started = t.objectives(nil, state.Objectives, story.ObjectiveCurrent)
	var message ident.MessageID
	quiet := 0
	for _, answer := range play.Answers {
		if len(page.Results) == MaxTryNarrations {
			break
		}
		result, next, stopped := t.narrate(state, answer, &message)
		if stopped != "" {
			page.Stopped = stopped
			break
		}
		if result.Event == nil && len(result.Nudges) == 0 && len(result.Started) == 0 && len(result.Ended) == 0 {
			quiet++
		} else {
			quiet = 0
		}
		result.Stuck = quiet == quietNarrations
		state = next
		page.Results = append(page.Results, result)
		page.Play.Answers = append(page.Play.Answers, answer)
	}
	page.Full = len(page.Results) == MaxTryNarrations
	page.Now = t.now(state)
	if room, ok := state.Room(w.Map); ok {
		page.Exits = room.Exits
	}
	return page
}

// start is the first state of the story, as a new Game has it.
func (t tryWorld) start(play TryPlay) (state story.SwipeState, opening, reason string) {
	w := t.w
	if play.Objective != "" {
		o, ok := w.Objective(play.Objective)
		if !ok {
			return story.SwipeState{}, "", "That Objective is not in this World any more."
		}
		scenario := world.Scenario{Objectives: []ident.ObjectiveKey{o.Key}}
		room := ident.RoomID("")
		if standing, found := w.ObjectiveStanding(o.Key); found {
			room, _ = w.PlaceRoom(standing.Place)
		}
		if usual, ok := w.DefaultScenario(); room == "" && ok {
			room = usual.StartingRoomID
		}
		if rooms := w.Map.Rooms(); room == "" && len(rooms) > 0 {
			room = rooms[0].ID
		}
		state = story.StartingState(&scenario, w, room)
		story.RecordObjectiveStartLoads(&state, w)
		return t.stands(state, "")
	}
	chosen := play.Scenario
	if usual, ok := w.DefaultScenario(); ok && chosen == "" {
		chosen = usual.ID
	}
	i := slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return s.ID == chosen })
	if i < 0 {
		if chosen != "" {
			return story.SwipeState{}, "", "That starting scenario is not in this World any more."
		}
		// A Game of a World without a starting scenario starts in the default Room.
		if _, ok := w.Map.Room(story.DefaultStartingRoomID()); !ok {
			return story.SwipeState{}, "", "A Game needs a starting scenario. Add one on the Edit screen."
		}
		i = 0
	}
	swipes, _ := story.NewOpening(w, t.persona, w.Perspective, w.Tense)
	return t.stands(swipes[i].State, swipes[i].Text)
}

func (t tryWorld) stands(state story.SwipeState, opening string) (story.SwipeState, string, string) {
	if _, ok := state.Room(t.w.Map); !ok {
		return story.SwipeState{}, "", "The start is in a Room that is not on the map."
	}
	return state, opening, ""
}

// narrate is what a Game does with one typed message: the message, the Narration, and the scene of an
// Event when one comes.
func (t tryWorld) narrate(state story.SwipeState, answer TryAnswer, message *ident.MessageID) (result TryResult, next story.SwipeState, stopped string) {
	w := t.w
	if _, ok := w.Map.Room(answer.Room); !ok {
		return result, state, "One of your answers goes to a Room that is not on the map any more."
	}
	for _, key := range answer.Done {
		if _, ok := w.Objective(key); !ok {
			return result, state, "One of your answers ends an Objective that is not in this World any more."
		}
	}
	before := story.CloneSwipeState(state)
	before.Objectives.Join(w.Objectives)
	state = story.CloneSwipeState(state)
	state.EventRecord = nil
	if answer.Text != "" {
		*message++
		state.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, answer.Text, *message)
	}
	var done []story.CompletedObjective
	for _, o := range objectivecheck.Askable(w.Objectives, state.Objectives) {
		if slices.Contains(answer.Done, o.Key) {
			done = append(done, story.CompletedObjective{Key: o.Key})
		}
	}
	*message++
	quantified := rules.QuantifierResult{Destination: string(answer.Room), Present: answer.Present}
	outcome, err := t.apply(rules.KindNarration, state, quantified, done, "", *message)
	if err != nil {
		return result, state, "The rules cannot play this Narration: " + err.Error()
	}
	next = outcome.State
	for _, tr := range outcome.Nudges {
		result.Nudges = append(result.Nudges, t.happened(tr))
	}
	if record := outcome.Fired; record != nil {
		came := t.happened(t.trigger(record.TriggerKey))
		came.Text = record.Direction
		result.Event = &came
		*message++
		scene := story.CloneSwipeState(next)
		scene.EventRecord, scene.PlayerChosenRoom = nil, false
		// The words of the scene are the narrator's, so they load nothing here.
		rules.ApplyEventNarration(&scene, record, w, "", *message, 0)
		after, err := t.apply(rules.KindEvent, scene, rules.Keeping(scene), nil, record.TriggerKey, *message)
		if err != nil {
			return result, state, "The rules cannot play this Narration: " + err.Error()
		}
		next = after.State
	}
	result.Text, result.State = answer.Text, next
	if next.CurrentRoomID != before.CurrentRoomID {
		result.MovedTo = &TryNamed{Part: world.PartRef{Kind: world.PartRoom, Key: string(next.CurrentRoomID)}, Name: w.PlaceName(string(next.CurrentRoomID))}
	}
	result.Ended = t.objectives(before.Objectives, next.Objectives, story.ObjectiveDone)
	result.Started = t.objectives(before.Objectives, next.Objectives, story.ObjectiveCurrent)
	result.Loaded = t.loaded(before.LoadedEntries, next.LoadedEntries)
	return result, next, ""
}

func (t tryWorld) apply(kind rules.Kind, state story.SwipeState, answer rules.QuantifierResult,
	done []story.CompletedObjective, event ident.TriggerKey, message ident.MessageID,
) (rules.Outcome, error) {
	return rules.Apply(kind, state, answer, done, event, t.w, t.persona, t.w.Perspective, t.w.Tense,
		story.NudgesNormal, story.EventsNormal, message, 0)
}

// objectives are those that have the status after a Narration and had not before it.
func (t tryWorld) objectives(before, after story.ObjectiveProgress, status story.ObjectiveStatus) []TryNamed {
	var out []TryNamed
	for _, o := range t.w.Objectives {
		if after[o.Key].Status == status && before[o.Key].Status != status {
			out = append(out, TryNamed{Part: world.PartRef{Kind: world.PartObjective, Key: string(o.Key)}, Name: o.DisplayName()})
		}
	}
	return out
}

// loaded are the entries that after holds and before does not.
func (t tryWorld) loaded(before, after story.LoadedEntries) []TryNamed {
	var out []TryNamed
	for _, card := range t.w.Characters {
		_, was := before.Characters[card.ID]
		if _, is := after.Characters[card.ID]; is && !was {
			out = append(out, TryNamed{Part: world.PartRef{Kind: world.PartCharacter, Key: string(card.ID)}, Name: card.Name})
		}
	}
	for _, entry := range t.w.Lorebook.Entries {
		_, was := before.Lore[entry.Key]
		if _, is := after.Lore[entry.Key]; is && !was {
			out = append(out, TryNamed{Part: world.PartRef{Kind: world.PartLoreEntry, Key: string(entry.Key)}, Name: entry.Name})
		}
	}
	return out
}

func (t tryWorld) trigger(key ident.TriggerKey) world.Trigger {
	i := slices.IndexFunc(t.w.Triggers, func(tr world.Trigger) bool { return tr.Key == key })
	return t.w.Triggers[i]
}

func (t tryWorld) happened(tr world.Trigger) TryHappened {
	return TryHappened{
		Part: world.PartRef{Kind: world.PartTrigger, Key: string(tr.Key)}, Name: tr.DisplayName(),
		Nudge: tr.Nudge != "", Text: tr.Text(),
	}
}
