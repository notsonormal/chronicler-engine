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

// MaxTrySteps is the number of Narrations after which "Try it" asks for a new start.
const MaxTrySteps = 200

// quietSteps is the number of Narrations without anything from the World after which a real player
// can feel stuck.
const quietSteps = 3

// TryWay is a start and what the author said for each Narration after it. The browser holds it.
type TryWay struct {
	// A start is a starting scenario or an Objective. With neither, it is the default starting scenario.
	Scenario  ident.ScenarioID   `json:"scenario,omitempty"`
	Objective ident.ObjectiveKey `json:"objective,omitempty"`
	Steps     []TryStep          `json:"steps,omitempty"`
}

// TryStep is one Narration: what the player types, where the player is then, who is there, and which
// end conditions are met.
type TryStep struct {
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

// TryNamed is a part that the run says something about.
type TryNamed struct {
	Part world.PartRef
	Name string
}

// TryTurn is what follows from one step.
type TryTurn struct {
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

// TryNow is where the run stands.
type TryNow struct {
	Room       TryNamed
	Objectives []TryCurrent
	// Ends are the Objectives whose end condition the author can say is met with the next step.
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

	// Way is what was played: a step that could not be played is not in it.
	Way TryWay
	// Opening is the text of the starting scenario.
	Opening string
	Started []TryNamed
	Turns   []TryTurn
	// Stopped says why the run ends before the last step, and Full that no more steps are taken.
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

// tryRun is a run of a World: the World with its cards, and who plays it.
type tryRun struct {
	w       world.World
	persona world.Persona
}

// Try plays a way through a World. found is false when there is no such World.
func (r *Reader) Try(ctx context.Context, key ident.WorldKey, way TryWay) (page TryPage, found bool, err error) {
	c, found, err := r.contents(ctx, key)
	if err != nil || !found {
		return TryPage{}, found, err
	}
	undo, redo, err := r.worlds.Steps(ctx, key)
	if err != nil {
		return TryPage{}, false, err
	}
	run := tryRun{w: c.World}
	run.w.Characters = c.CharacterList()
	if personas := c.PersonaList(); len(personas) > 0 {
		run.persona = personas[0]
	}
	page = run.play(way)
	page.Key, page.Name, page.CanUndo, page.CanRedo, page.Tally = c.World.Key, c.World.Name, undo, redo, checked(c).Tally
	return page, true, nil
}

func (t tryRun) play(way TryWay) TryPage {
	w := t.w
	page := TryPage{
		Way: TryWay{Scenario: way.Scenario, Objective: way.Objective}, Scenarios: w.Scenarios, Objectives: w.Objectives,
		Rooms: w.Map.Regions, Characters: w.Characters,
	}
	state, opening, reason := t.start(way)
	if reason != "" {
		page.Reason = reason
		return page
	}
	page.Opening = opening
	page.Started = t.objectives(nil, state.Objectives, story.ObjectiveCurrent)
	var message ident.MessageID
	quiet := 0
	for _, step := range way.Steps {
		if len(page.Turns) == MaxTrySteps {
			break
		}
		turn, next, stopped := t.step(state, step, &message)
		if stopped != "" {
			page.Stopped = stopped
			break
		}
		if turn.Event == nil && len(turn.Nudges) == 0 && len(turn.Started) == 0 && len(turn.Ended) == 0 {
			quiet++
		} else {
			quiet = 0
		}
		turn.Stuck = quiet == quietSteps
		state = next
		page.Turns = append(page.Turns, turn)
		page.Way.Steps = append(page.Way.Steps, step)
	}
	page.Full = len(page.Turns) == MaxTrySteps
	page.Now = t.now(state)
	if room, ok := state.Room(w.Map); ok {
		page.Exits = room.Exits
	}
	return page
}

// start is the first state of the run, as a new Game has it.
func (t tryRun) start(way TryWay) (state story.SwipeState, opening, reason string) {
	w := t.w
	if way.Objective != "" {
		o, ok := w.Objective(way.Objective)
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
	chosen := way.Scenario
	if chosen == "" {
		usual, ok := w.DefaultScenario()
		if !ok {
			return story.SwipeState{}, "", "A Game needs a starting scenario. Add one on the Edit screen."
		}
		chosen = usual.ID
	}
	i := slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return s.ID == chosen })
	if i < 0 {
		return story.SwipeState{}, "", "That starting scenario is not in this World any more."
	}
	swipes, _ := story.NewOpening(w, t.persona, w.Perspective, w.Tense)
	return t.stands(swipes[i].State, swipes[i].Text)
}

func (t tryRun) stands(state story.SwipeState, opening string) (story.SwipeState, string, string) {
	if _, ok := state.Room(t.w.Map); !ok {
		return story.SwipeState{}, "", "The start is in a Room that is not on the map."
	}
	return state, opening, ""
}

// step is what a Game does with one typed message: the message, the Narration, and the scene of an
// Event when one comes.
func (t tryRun) step(state story.SwipeState, step TryStep, message *ident.MessageID) (turn TryTurn, next story.SwipeState, stopped string) {
	w := t.w
	if _, ok := w.Map.Room(step.Room); !ok {
		return turn, state, "A step goes to a Room that is not on the map any more."
	}
	for _, key := range step.Done {
		if _, ok := w.Objective(key); !ok {
			return turn, state, "A step ends an Objective that is not in this World any more."
		}
	}
	before := story.CloneSwipeState(state)
	before.Objectives.Join(w.Objectives)
	state = story.CloneSwipeState(state)
	state.EventRecord = nil
	if step.Text != "" {
		*message++
		state.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, step.Text, *message)
	}
	var done []story.CompletedObjective
	for _, o := range objectivecheck.Askable(w.Objectives, state.Objectives) {
		if slices.Contains(step.Done, o.Key) {
			done = append(done, story.CompletedObjective{Key: o.Key})
		}
	}
	*message++
	answer := rules.QuantifierResult{Destination: string(step.Room), Present: step.Present}
	outcome, err := t.apply(rules.KindNarration, state, answer, done, "", *message)
	if err != nil {
		return turn, state, "The rules cannot take this step: " + err.Error()
	}
	next = outcome.State
	for _, tr := range outcome.Nudges {
		turn.Nudges = append(turn.Nudges, t.happened(tr))
	}
	if record := outcome.Fired; record != nil {
		came := t.happened(t.trigger(record.TriggerKey))
		came.Text = record.Direction
		turn.Event = &came
		*message++
		scene := story.CloneSwipeState(next)
		scene.EventRecord, scene.PlayerChosenRoom = nil, false
		// The words of the scene are the narrator's, so they load nothing here.
		rules.ApplyEventNarration(&scene, record, w, "", *message, 0)
		after, err := t.apply(rules.KindEvent, scene, rules.Keeping(scene), nil, record.TriggerKey, *message)
		if err != nil {
			return turn, state, "The rules cannot take this step: " + err.Error()
		}
		next = after.State
	}
	turn.Text, turn.State = step.Text, next
	if next.CurrentRoomID != before.CurrentRoomID {
		turn.MovedTo = &TryNamed{Part: world.PartRef{Kind: world.PartRoom, Key: string(next.CurrentRoomID)}, Name: w.PlaceName(string(next.CurrentRoomID))}
	}
	turn.Ended = t.objectives(before.Objectives, next.Objectives, story.ObjectiveDone)
	turn.Started = t.objectives(before.Objectives, next.Objectives, story.ObjectiveCurrent)
	turn.Loaded = t.loaded(before.LoadedEntries, next.LoadedEntries)
	return turn, next, ""
}

func (t tryRun) apply(kind rules.Kind, state story.SwipeState, answer rules.QuantifierResult,
	done []story.CompletedObjective, event ident.TriggerKey, message ident.MessageID,
) (rules.Outcome, error) {
	return rules.Apply(kind, state, answer, done, event, t.w, t.persona, t.w.Perspective, t.w.Tense,
		story.NudgesNormal, story.EventsNormal, message, 0)
}

// objectives are those that have the status after a step and had not before it.
func (t tryRun) objectives(before, after story.ObjectiveProgress, status story.ObjectiveStatus) []TryNamed {
	var out []TryNamed
	for _, o := range t.w.Objectives {
		if after[o.Key].Status == status && before[o.Key].Status != status {
			out = append(out, TryNamed{Part: world.PartRef{Kind: world.PartObjective, Key: string(o.Key)}, Name: o.DisplayName()})
		}
	}
	return out
}

// loaded are the entries that after holds and before does not.
func (t tryRun) loaded(before, after story.LoadedEntries) []TryNamed {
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

func (t tryRun) trigger(key ident.TriggerKey) world.Trigger {
	i := slices.IndexFunc(t.w.Triggers, func(tr world.Trigger) bool { return tr.Key == key })
	return t.w.Triggers[i]
}

func (t tryRun) happened(tr world.Trigger) TryHappened {
	return TryHappened{
		Part: world.PartRef{Kind: world.PartTrigger, Key: string(tr.Key)}, Name: tr.DisplayName(),
		Nudge: tr.Nudge != "", Text: tr.Text(),
	}
}
