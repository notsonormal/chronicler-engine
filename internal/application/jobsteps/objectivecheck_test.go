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
	keyless = withCheckConnection(func(c *settings.Connection) {
		c.Provider, c.APIKey, c.BaseURL = settings.ProviderOpenRouter, "", "http://check.invalid"
	})
	noRoom = withCheckConnection(func(c *settings.Connection) { c.MaxContextTokens, c.MaxOutputTokens = 64, 32 })
)

var gone = jobspec.Settings{Presets: settings.ModePresetBundle{ObjectiveCheck: "preset-gone"}}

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

	_, err := rig.bridge.Store().RecordCall(t.Context(), jobspec.CallRecord{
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

func TestObjectiveCheckInterpolatesPersonaAtFirstKeptCutNotFirstUncovered(t *testing.T) {
	t.Parallel()
	const (
		worldDesc = "WORLD-DESC-BEFORE-CUT"
		storyDesc = "STORY-DESC-AFTER-CUT"
	)
	rig := newTriggerRig(t, nil,
		withCheckConnection(func(c *settings.Connection) {
			c.MaxContextTokens = 8192
			c.MaxHistoryTokens = 2000
			c.MaxOutputTokens = 200
		}),
		func(data *ports.Shipped) {
			data.Personas[0].Scenario = worldDesc
			data.Worlds[0].Objectives = []world.Objective{
				{Key: "open_door", Direction: "Open the door.", DoneWhen: "The door is open for {{persona_background}}."},
			}
			data.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"open_door"}
			data.DefaultSettings.Agents = append(data.DefaultSettings.Agents,
				settings.Agent{Name: "check-agent", AgentType: "objective_check", Enabled: true})
		},
	)
	ctx := t.Context()

	// Seed Messages 2 and 3, a MemoryEntry covering 1..3 (so FirstUncovered is after Message 3),
	// and a CardChange at SourceMessageID = 2 (so FirstUncovered would apply it, whereas
	// ReserveCutWithin keeps Messages 1..3 in History space so firstKept is Message 1 and
	// must NOT apply the CardChange).
	if err := rig.store.Update(ctx, rig.game, func(tx ports.GameTx) error {
		msgs, err := tx.Story()
		if err != nil {
			return err
		}
		st := msgs[0].Swipes[0].State
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Step two.", State: st}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Step three.", State: st}},
		)
		if err != nil {
			return err
		}
		if _, err := tx.SaveMemoryEntries(ids[1], 0, []story.NewMemoryEntry{{
			FirstMessageID: msgs[0].ID,
			LastMessageID:  ids[1],
			StoryTime:      "Noon",
			Place:          "Yard",
			TookPart:       []string{"Hero"},
			WhatHappened:   "Walked in the yard.",
		}}); err != nil {
			return err
		}
		_, err = tx.SaveCardChanges(ids[1], 0, []story.NewCardChange{{
			SourceMessageID: ids[0],
			TargetKind:      story.CardPersona,
			TargetName:      "Hero",
			Field:           story.FieldScenario,
			ReplacedText:    worldDesc,
			NewText:         storyDesc,
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	rig.model.Queue("objective_check", mock.Reply{Text: doorDone})
	msgs, err := rig.store.Story(ctx, rig.game)
	memstore.WantOK(t, "Story", err)
	snap, err := rig.bridge.Store().Settings(ctx, rig.game)
	memstore.WantOK(t, "Settings", err)
	got, err := rig.bridge.Model().ObjectiveCheck(ctx, jobspec.Call{
		Game: rig.game, JobID: 1, Kind: jobspec.CallObjectiveCheck, Message: msgs[len(msgs)-1].ID, Settings: snap,
	})
	if err != nil || got.Log.Skip {
		t.Fatalf("ObjectiveCheck = (%+v, %v), want active call", got, err)
	}

	sent := slices.DeleteFunc(rig.model.Requests(), func(r ports.ModelRequest) bool { return mock.KindOf(r) != "objective_check" })
	if len(sent) != 1 {
		t.Fatalf("%d Objective check calls, want 1", len(sent))
	}
	var joined strings.Builder
	for _, m := range sent[0].Messages {
		joined.WriteString(m.Text)
		joined.WriteByte('\n')
	}
	promptText := joined.String()
	if !strings.Contains(promptText, "<Persona>") || !strings.Contains(promptText, worldDesc) {
		t.Fatalf("expected <Persona> and <ObjectiveCheck> to use %q when firstKept keeps SourceMessageID:\n%s", worldDesc, promptText)
	}
	if strings.Contains(promptText, storyDesc) {
		t.Fatalf("ObjectiveCheck leaked post-cut Persona change %q from FirstUncovered:\n%s", storyDesc, promptText)
	}
	if !strings.Contains(promptText, "The door is open for "+worldDesc+".") {
		t.Fatalf("ObjectiveCheck question did not interpolate %q at firstKept:\n%s", worldDesc, promptText)
	}
}
