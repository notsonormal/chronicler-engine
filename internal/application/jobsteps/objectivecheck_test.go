package jobsteps_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

const (
	doorDone   = `[{"key": "open_door", "done": true, "quote": "The door swings open."}]`
	atEstate   = `{"characters_present":["alec"],"movement":{"destination":"estate"}}`
	stayInYard = `{"characters_present":["alec"],"movement":{"destination":null}}`
)

// checkable is a World with the Objective open_door, which the check asks about, and search,
// which waits for it.
func checkable(edits ...triggerRigOpt) []triggerRigOpt {
	base := func(data *ports.Shipped) {
		data.Worlds[0].Objectives = []world.Objective{
			{Key: "open_door", Direction: "Open the door.", DoneWhen: "The door is open."},
			{Key: "search", Direction: "Search the hall.", Needs: []ident.ObjectiveKey{"open_door"}},
		}
		data.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"open_door"}
		data.DefaultSettings.Agents = append(data.DefaultSettings.Agents,
			settings.Agent{Name: "check-agent", AgentType: "objective_check", Enabled: true})
	}
	return append([]triggerRigOpt{base}, edits...)
}

// act sends a typed Action, waits for the Job and gives the state of the last Message.
func (r *triggerRig) act() story.SwipeState {
	r.t.Helper()
	if rep := r.engine.Send(r.t.Context(), r.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Try the door."}); rep.Refusal != nil {
		r.t.Fatalf("Action refused: %+v", rep.Refusal)
	}
	r.done()
	msgs, err := r.store.Story(r.t.Context(), r.game)
	memstore.WantOK(r.t, "Story", err)
	last := msgs[len(msgs)-1]
	return last.Swipes[last.ActiveSwipeIndex].State
}

func (r *triggerRig) requestsOf(kind string) int {
	n := 0
	for _, req := range r.model.Requests() {
		if mock.KindOf(req) == kind {
			n++
		}
	}
	return n
}

// degraded reports whether the newest call of the Role failed, and whether it has any call.
func (r *triggerRig) degraded(role failure.Role) (failed, called bool) {
	r.t.Helper()
	newest, err := r.store.NewestPerRole(r.t.Context())
	memstore.WantOK(r.t, "NewestPerRole", err)
	msg, ok := newest[role]
	return ok && msg.Error != "", ok
}

func (r *triggerRig) noFailureLine() {
	r.t.Helper()
	if line, ok := r.engine.Failure(r.t.Context(), r.game); ok {
		r.t.Fatalf("failure line %q, want none", line.Line)
	}
}

func TestTheTriggerDecisionAndTheSavedStateReadTheObjectivesOfTheCheck(t *testing.T) {
	t.Parallel()
	rig := newTriggerRig(t, []world.Trigger{{
		Key: "search_starts", Objective: "search",
		Narration: &world.TriggerNarration{Name: "Search", Direction: "Dust rises."},
	}}, checkable()...)
	rig.model.Queue("narration", mock.Reply{Text: "The door swings open."}, mock.Reply{Text: "Dust rises from the floor."}).
		Queue("quantifier", mock.Reply{Text: stayInYard}, mock.Reply{Text: stayInYard}).
		Queue("objective_check", mock.Reply{Text: doorDone})

	state := rig.act()

	msgs, err := rig.store.Story(t.Context(), rig.game)
	memstore.WantOK(t, "Story", err)
	if last := msgs[len(msgs)-1]; last.Kind != story.MessageEventNarration {
		t.Fatalf("the Trigger of the Objective that the check started did not fire: last Message %v", last.Kind)
	}
	narration := msgs[len(msgs)-2].Swipes[0].State
	for _, s := range []story.SwipeState{narration, state} {
		if got := s.Objectives["open_door"]; got.Status != story.ObjectiveDone || got.Quote != "The door swings open." {
			t.Fatalf("open_door = %+v, want done with its quote", got)
		}
		if got := s.Objectives["search"]; got.Status != story.ObjectiveCurrent {
			t.Fatalf("search = %+v, want current", got)
		}
	}
	if narration.EventRecord == nil || narration.EventRecord.TriggerKey != "search_starts" {
		t.Fatalf("event record of the Narration = %+v", narration.EventRecord)
	}
}

// [docs/specs/objectives.md] SCENARIO: 12
func TestAFailedQuantifierKeepsTheAnswerOfTheObjectiveCheck(t *testing.T) {
	t.Parallel()
	rig := newTriggerRig(t, nil, checkable()...)
	rig.model.Queue("narration", mock.Reply{Text: "The door swings open."}).
		Queue("quantifier", mock.Reply{Text: "no reading"}, mock.Reply{Text: "no reading"}).
		Queue("objective_check", mock.Reply{Text: doorDone})

	state := rig.act()

	if got := state.Objectives["open_door"]; got.Status != story.ObjectiveDone || got.Quote != "The door swings open." {
		t.Fatalf("open_door = %+v, want done with its quote", got)
	}
	if failed, _ := rig.degraded(failure.Quantifier); !failed {
		t.Fatal("the Quantifier is not Degraded")
	}
	if failed, called := rig.degraded(failure.ObjectiveCheck); failed || !called {
		t.Fatalf("Objective check: failed %v, called %v, want a good call", failed, called)
	}
	rig.noFailureLine()
}

// [docs/specs/objectives.md] SCENARIO: 13
func TestAFailedObjectiveCheckIsRetriedOnceAndKeepsTheAnswerOfTheQuantifier(t *testing.T) {
	t.Parallel()
	bad := []struct {
		name  string
		reply mock.Reply
	}{
		{"an unusable answer", mock.Reply{Text: "The door is open, I think."}},
		// The list is whole and valid: only the cut itself refuses it.
		{"a cut answer", mock.Reply{Text: doorDone, Cut: true}},
		{"a failed call", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500}}},
		{"an item without a key", mock.Reply{Text: `[{"done": true}]`}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rig := newTriggerRig(t, nil, checkable()...)
			rig.model.Queue("narration", mock.Reply{Text: "The door swings open."}).
				Queue("quantifier", mock.Reply{Text: atEstate}).
				Queue("objective_check", tc.reply, tc.reply, mock.Reply{Text: doorDone})

			state := rig.act()

			if got := rig.requestsOf("objective_check"); got != 2 {
				t.Fatalf("%d Objective check calls, want 2", got)
			}
			if got := state.Objectives["open_door"].Status; got != story.ObjectiveCurrent {
				t.Fatalf("open_door = %v, want current", got)
			}
			if state.CurrentRoomID != "estate" {
				t.Fatalf("room = %q, want the Quantifier's estate", state.CurrentRoomID)
			}
			if failed, _ := rig.degraded(failure.ObjectiveCheck); !failed {
				t.Fatal("the Objective check is not Degraded")
			}
			if failed, _ := rig.degraded(failure.Quantifier); failed {
				t.Fatal("the Quantifier is Degraded")
			}
			rig.noFailureLine()
		})
		t.Run(tc.name+" and then a good one", func(t *testing.T) {
			t.Parallel()
			rig := newTriggerRig(t, nil, checkable()...)
			rig.model.Queue("narration", mock.Reply{Text: "The door swings open."}).
				Queue("quantifier", mock.Reply{Text: stayInYard}).
				Queue("objective_check", tc.reply, mock.Reply{Text: doorDone})

			state := rig.act()

			if got := state.Objectives["open_door"].Status; got != story.ObjectiveDone {
				t.Fatalf("open_door = %v, want done", got)
			}
			if failed, _ := rig.degraded(failure.ObjectiveCheck); failed {
				t.Fatal("the Objective check is Degraded")
			}
		})
	}
}

// withCheckConnection gives the Objective check its own Connection.
func withCheckConnection(edit func(*settings.Connection)) triggerRigOpt {
	return func(data *ports.Shipped) {
		conn := data.DefaultSettings.Connections[0]
		conn.ID, conn.Name = "conn-check", "Check"
		edit(&conn)
		data.DefaultSettings.Connections = append(data.DefaultSettings.Connections, conn)
		data.DefaultSettings.Slots.ObjectiveCheck = conn.ID
	}
}

var (
	// keyless needs an API key that no one set, at an address of its own.
	keyless = withCheckConnection(func(c *settings.Connection) {
		c.Provider, c.APIKey, c.BaseURL = settings.ProviderOpenRouter, "", "http://check.invalid"
	})
	// noRoom leaves no room for an answer.
	noRoom = withCheckConnection(func(c *settings.Connection) { c.MaxContextTokens, c.MaxOutputTokens = 64, 32 })
)

var gone = jobspec.Settings{Presets: settings.ModePresetBundle{ObjectiveCheck: "preset-gone"}}

// check calls the Objective check of the adapter for the opening Narration.
func (r *triggerRig) check(snapshot jobspec.Settings) (jobspec.ObjectiveCheckResult, error) {
	r.t.Helper()
	msgs, err := r.store.Story(r.t.Context(), r.game)
	memstore.WantOK(r.t, "Story", err)
	return r.bridge.Model().ObjectiveCheck(r.t.Context(), jobspec.Call{
		Game: r.game, JobID: 1, Kind: jobspec.CallObjectiveCheck, Message: msgs[0].ID, Settings: snapshot,
	})
}

func TestWithNothingToAskTheObjectiveCheckReadsNothingThatCouldFailIt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		opts []triggerRigOpt
	}{
		{"no Objective to ask about", checkable(keyless, func(data *ports.Shipped) {
			data.Worlds[0].Objectives = []world.Objective{{Key: "open_door", Direction: "Open the door."}}
		})},
		{"the Agent is off", checkable(keyless, func(data *ports.Shipped) {
			data.DefaultSettings.Agents = slices.DeleteFunc(data.DefaultSettings.Agents,
				func(a settings.Agent) bool { return a.AgentType == "objective_check" })
		})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rig := newTriggerRig(t, nil, tc.opts...)

			got, err := rig.check(gone)

			if err != nil || !got.Log.Skip || got.Done != nil {
				t.Fatalf("ObjectiveCheck = (%+v, %v), want a skip", got, err)
			}
			if n := len(rig.model.Requests()); n != 0 {
				t.Fatalf("%d model calls", n)
			}
		})
	}
}

func TestAnObjectiveCheckThatCannotAskMarksNothingDoneAndTheJobGoesOn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		opts []triggerRigOpt
	}{
		{"no API key", checkable(keyless)},
		{"no room for an answer", checkable(noRoom)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rig := newTriggerRig(t, nil, tc.opts...)
			rig.model.Queue("narration", mock.Reply{Text: "The door swings open."}).
				Queue("quantifier", mock.Reply{Text: atEstate})

			state := rig.act()

			if n := rig.requestsOf("objective_check"); n != 0 {
				t.Fatalf("%d Objective check calls reached the model", n)
			}
			if got := state.Objectives["open_door"].Status; got != story.ObjectiveCurrent {
				t.Fatalf("open_door = %v, want current", got)
			}
			if state.CurrentRoomID != "estate" {
				t.Fatalf("room = %q, want the Quantifier's estate", state.CurrentRoomID)
			}
			// Neither one reached a model, so the health of the Role does not move.
			if _, called := rig.degraded(failure.ObjectiveCheck); called {
				t.Fatal("the Objective check has a call record")
			}
			rig.noFailureLine()
		})
	}
}

func TestAnObjectiveCheckWithoutItsPresetNamesIt(t *testing.T) {
	t.Parallel()
	rig := newTriggerRig(t, nil, checkable()...)

	got, err := rig.check(gone)

	if err == nil || !strings.Contains(err.Error(), "preset-gone") || !got.Log.Skip || got.Done != nil {
		t.Fatalf("ObjectiveCheck = (%+v, %v), want a skip that names the preset", got, err)
	}
}

func TestACallRecordWithoutARowOfItsOwnTakesTheKindOfTheObjectiveCheck(t *testing.T) {
	t.Parallel()
	rig := newTriggerRig(t, nil, checkable()...)

	err := rig.bridge.Store().RecordCall(t.Context(), jobspec.CallRecord{
		Game: rig.game, JobID: 1, Role: jobspec.RoleObjectiveCheck, Error: "the call was refused",
	})

	memstore.WantOK(t, "RecordCall", err)
	newest, err := rig.store.NewestPerRole(t.Context())
	memstore.WantOK(t, "NewestPerRole", err)
	if got := newest[failure.ObjectiveCheck]; got.Kind != story.CallObjectiveCheck || got.Error != "the call was refused" {
		t.Fatalf("the record is %+v, want the kind objective_check with its error", got)
	}
}

func TestTheObjectiveCheckSendsTheSamplersOfItsPresetAndTheRoomThatIsLeft(t *testing.T) {
	t.Parallel()
	temperature, topP := 0.25, 0.75
	// The context holds less than the prompt and the longest answer together.
	const longest = 1900
	rig := newTriggerRig(t, nil, checkable(
		withCheckConnection(func(c *settings.Connection) { c.MaxContextTokens, c.MaxOutputTokens = 2000, longest }),
		func(data *ports.Shipped) {
			for i := range data.Presets {
				if data.Presets[i].Type == preset.ObjectiveCheck {
					data.Presets[i].Parameters = preset.GenerationParameters{
						Temperature: &temperature, TopP: &topP, Custom: map[string]any{"top_k": float64(40)},
					}
				}
			}
		})...)
	rig.model.Queue("narration", mock.Reply{Text: "The door swings open."}).
		Queue("quantifier", mock.Reply{Text: stayInYard})

	rig.act()

	sent := slices.DeleteFunc(rig.model.Requests(), func(r ports.ModelRequest) bool { return mock.KindOf(r) != "objective_check" })
	if len(sent) != 1 {
		t.Fatalf("%d Objective check calls, want 1", len(sent))
	}
	req := sent[0]
	if req.Temperature == nil || *req.Temperature != temperature || req.TopP == nil || *req.TopP != topP ||
		req.Custom["top_k"] != float64(40) {
		t.Errorf("samplers: temperature %v, top_p %v, custom %v", req.Temperature, req.TopP, req.Custom)
	}
	if req.MaxTokens <= 0 || req.MaxTokens >= longest {
		t.Errorf("max tokens %d, want what the prompt leaves of the %d of the Connection", req.MaxTokens, longest)
	}
}
