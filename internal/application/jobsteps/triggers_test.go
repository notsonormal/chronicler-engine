package jobsteps_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type triggerObs struct {
	mu      sync.Mutex
	changed chan struct{}
}

func newTriggerObs() *triggerObs { return &triggerObs{changed: make(chan struct{})} }

func (o *triggerObs) Step(string, observe.Fields) {
	o.mu.Lock()
	close(o.changed)
	o.changed = make(chan struct{})
	o.mu.Unlock()
}

func (o *triggerObs) next() <-chan struct{} {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.changed
}

type triggerRig struct {
	t      *testing.T
	store  ports.Store
	bridge *jobsteps.Steps
	engine jobspec.Engine
	model  *mock.Model
	reader *views.Reader
	game   ident.GameID
	obs    *triggerObs
}

type triggerRigOpt func(*ports.Shipped)

func newTriggerRig(t *testing.T, triggers []world.Trigger, opts ...triggerRigOpt) *triggerRig {
	t.Helper()
	data := storetest.DefaultShipped()
	data.Worlds[0].Map.Regions[0].Rooms = append(data.Worlds[0].Map.Regions[0].Rooms, world.Room{
		ID: "estate", Name: "Blackwood Estate", Description: "A stone estate.",
	})
	data.Worlds[0].Triggers = triggers
	data.Worlds[0].Lorebook.Entries = append(data.Worlds[0].Lorebook.Entries, world.LoreEntry{
		Key: "bell_lore", Name: "Bell Lore", Text: "The bronze bell wakes the dungeon.", Mode: world.LoadKeyed, Keys: []string{"bronze bell"},
	})
	data.Characters = []world.Character{
		{ID: "alec", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Alec", Description: "Watchman."}},
	}
	data.Worlds[0].Scenarios = []world.Scenario{
		{ID: "s1", Name: "Yard", StartingRoomID: "yard", Text: "Opening yard.", Characters: []ident.CharacterID{"alec"}},
	}
	data.Worlds[0].DefaultScenarioID = "s1"
	for i := range data.Personas {
		if data.Personas[i].Key == "hero-alpha" {
			data.Personas[i].Name = "Leon"
		}
	}
	data.DefaultSettings.Agents = []settings.Agent{
		{Name: "quantifier-agent", AgentType: "quantifier", Enabled: true},
		{Name: "options-agent", AgentType: "options", Enabled: false},
	}
	for _, opt := range opts {
		opt(&data)
	}
	clk := fixedClock{}
	store, err := memstore.Open(ports.Options{Shipped: data, Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	model := mock.New()
	models := func(settings.Connection) (ports.Model, error) { return model, nil }
	env := func(string) string { return "test-key" }
	obs := newTriggerObs()
	bridge := jobsteps.New(store, models, clk, env, slog.New(slog.NewTextHandler(io.Discard, nil)))
	engine := jobs.New(jobspec.Deps{
		Store: bridge.Store(), Model: bridge.Model(), Clock: clk,
		StoryMemory: bridge.StoryMemory(), Ledger: revision.New(nil), Observer: obs,
	})
	t.Cleanup(engine.Close)
	gid, err := games.New(store, clk, engine, nil).Create(t.Context(), games.CreateRequest{
		WorldKey: "alpha", PersonaKey: "hero-alpha",
	})
	if err != nil {
		t.Fatal(err)
	}
	return &triggerRig{
		t: t, store: store, bridge: bridge, engine: engine, model: model,
		reader: views.NewReader(store, catalogue.NewWorlds(store), engine), game: gid, obs: obs,
	}
}

func (r *triggerRig) ref() jobspec.GameRef {
	return jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.game}
}

func (r *triggerRig) done() {
	ctx := context.Background()
	jid := r.game
	for {
		ch := r.obs.next()
		if !r.engine.Status(ctx, jid).Busy {
			return
		}
		<-ch
	}
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC) }

func TestTriggerFiresInActionJobLoadsLoreAndFailedEventKeepsTriggerUnfired(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rig := newTriggerRig(t, []world.Trigger{
		{
			Key:    "hold_bell",
			Repeat: true,
			Loads:  world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}},
		},
		{
			Key:       "first_omen",
			Repeat:    false,
			Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}},
			Narration: &world.TriggerNarration{Name: "Omen", Direction: "A warning reaches {{user}}."},
		},
	})

	rig.model.Queue("narration",
		mock.Reply{Text: "Main scene text."},
		mock.Reply{Err: errors.New("backend down")},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
	)
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Look around."}); rep.Refusal != nil {
		t.Fatalf("Action refused: %+v", rep.Refusal)
	}
	rig.done()

	msgs, err := rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story", err)
	if len(msgs) != 3 || msgs[2].Kind != story.MessageNarration {
		t.Fatalf("expected [opening, input, narration], got %d msgs (last %v)", len(msgs), msgs[len(msgs)-1].Kind)
	}
	mainState := msgs[2].Swipes[0].State
	if mainState.EventRecord == nil || mainState.EventRecord.TriggerKey != "first_omen" {
		t.Fatalf("failed event dropped EventRecord: %+v", mainState.EventRecord)
	}
	if slices.Contains(mainState.FiredTriggers, "first_omen") {
		t.Fatalf("failed event marked one-shot trigger fired: %v", mainState.FiredTriggers)
	}
	dbg, err := rig.reader.DebugState(ctx, rig.game)
	storetest.WantOK(t, "DebugState", err)
	rawHeld, err := json.Marshal(dbg.HeldByRepeatingTriggers)
	storetest.WantOK(t, "Marshal held", err)
	if string(rawHeld) != `[{"lore":"bell_lore"}]` {
		t.Fatalf("HeldByRepeatingTriggers JSON = %s, want [{\"lore\":\"bell_lore\"}]", rawHeld)
	}

	rig.model.Queue("narration", mock.Reply{Text: "Event recovered."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":"estate"}}`})
	if rep := rig.engine.Retrigger(ctx, rig.ref(), msgs[2].ID); rep.Refusal != nil {
		t.Fatalf("Retrigger refused: %+v", rep.Refusal)
	}
	rig.done()

	reqs := rig.model.Requests()
	retriggerReq := reqs[len(reqs)-2]
	joined := ""
	for _, part := range retriggerReq.Messages {
		joined += part.Text
	}
	if !strings.Contains(joined, "The bronze bell wakes the dungeon.") || !strings.Contains(joined, "A warning reaches Leon") {
		t.Fatalf("retrigger prompt missing loaded lore or rendered {{user}}")
	}
	msgs, err = rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story after retrigger", err)
	if len(msgs) != 4 || msgs[3].Kind != story.MessageEventNarration {
		t.Fatalf("expected 4 msgs ending in event_narration, got %d (%v)", len(msgs), msgs[len(msgs)-1].Kind)
	}
	if before, after := msgs[2].Swipes[0].State.CurrentRoomID, msgs[3].Swipes[0].State.CurrentRoomID; before == "estate" || after != "estate" {
		t.Fatalf("retrigger left the player in %q after %q, want the reported estate", after, before)
	}
	if !slices.Contains(msgs[3].Swipes[0].State.FiredTriggers, "first_omen") {
		t.Fatalf("event narration did not mark first_omen fired: %v", msgs[3].Swipes[0].State.FiredTriggers)
	}
}

func TestTriggerRuleCheckLeavesRoleTriggerHealthUntouchedWhenNoEventRuns(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rig := newTriggerRig(t, []world.Trigger{{
		Key:       "never",
		RoomID:    "nonexistent",
		Narration: &world.TriggerNarration{Name: "Never", Direction: "Never."},
	}})
	rig.model.Queue("narration", mock.Reply{Text: "Quiet hall."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Wait."}); rep.Refusal != nil {
		t.Fatalf("Action refused: %+v", rep.Refusal)
	}
	rig.done()

	newest, err := rig.store.NewestPerRole(ctx)
	storetest.WantOK(t, "NewestPerRole", err)
	if _, hasTrigger := newest[failure.Trigger]; hasTrigger {
		t.Fatalf("rule check recorded a RoleTrigger call when no event ran: %+v", newest[failure.Trigger])
	}
}

func TestChangeRoomRunsNoModelCallAndCarriesIntoRetryQuantifier(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rig := newTriggerRig(t, []world.Trigger{{
		Key:       "estate_only",
		RoomID:    "estate",
		Narration: &world.TriggerNarration{Name: "Estate", Direction: "Should not fire on manual room change."},
	}})
	msgs, err := rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story", err)
	openID := msgs[0].ID

	if rep := rig.engine.ChangeRoom(ctx, rig.ref(), openID, rules.RoomChoice{ExistingRoomID: "estate"}); rep.Refusal != nil {
		t.Fatalf("ChangeRoom refused: %+v", rep.Refusal)
	}
	if len(rig.model.Requests()) != 0 {
		t.Fatalf("ChangeRoom triggered %d model calls", len(rig.model.Requests()))
	}
	rig.model.Queue("narration", mock.Reply{Text: "New opening."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	if rep := rig.engine.Retry(ctx, rig.ref(), openID); rep.Refusal != nil {
		t.Fatalf("Retry refused: %+v", rep.Refusal)
	}
	rig.done()

	reqs := rig.model.Requests()
	if len(reqs) < 2 {
		t.Fatalf("expected narration + quantifier calls, got %d", len(reqs))
	}
	qUser := reqs[1].Messages[len(reqs[1].Messages)-1].Text
	if !strings.Contains(qUser, "Blackwood Estate") {
		t.Fatalf("Quantifier prompt did not carry player-chosen Room:\n%s", qUser)
	}
}

func TestHistoryCutReanchorsTriggeredAndObjectiveEntriesAndClearsCutFloors(t *testing.T) {
	t.Parallel()
	cutOpts := func(quantifierEnabled bool) triggerRigOpt {
		return func(data *ports.Shipped) {
			for i := range data.DefaultSettings.Connections {
				data.DefaultSettings.Connections[i].MaxContextTokens = 4096
				data.DefaultSettings.Connections[i].MaxHistoryTokens = 120
				data.DefaultSettings.Connections[i].MaxOutputTokens = 128
			}
			for i := range data.DefaultSettings.Agents {
				if data.DefaultSettings.Agents[i].AgentType == "quantifier" {
					data.DefaultSettings.Agents[i].Enabled = quantifierEnabled
				}
			}
			data.Worlds[0].Lorebook.Entries = append(data.Worlds[0].Lorebook.Entries,
				world.LoreEntry{Key: "key_lore", Name: "Key Lore", Text: "The amber key opens the vault.", Mode: world.LoadKeyed, Keys: []string{"amber key"}},
				world.LoreEntry{Key: "rep_lore", Name: "Rep Lore", Text: "A steady watchman's horn.", Mode: world.LoadKeyed, Keys: []string{"watchman horn"}},
			)
			data.Worlds[0].Objectives = []world.Objective{
				{Key: "obj1", Direction: "Search the yard.", DoneBy: "search_ends"},
				{Key: "obj2", Direction: "Find the amber key.", Needs: []ident.ObjectiveKey{"obj1"}},
			}
			data.Worlds[0].Scenarios[0].Text = strings.Repeat("stone ", 100)
			data.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"obj1"}
		}
	}
	triggers := []world.Trigger{
		{Key: "load_bell", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}}},
		{Key: "hold_rep", Repeat: true, Loads: world.TriggerLoads{Lore: []ident.LoreKey{"rep_lore"}}},
		{Key: "search_ends", Objective: "obj1"},
	}

	seedCutHistory := func(t *testing.T, ctx context.Context, rig *triggerRig) ident.MessageID {
		t.Helper()
		msgs, err := rig.store.Story(ctx, rig.game)
		storetest.WantOK(t, "Story", err)
		openID := msgs[0].ID
		storetest.WantOK(t, "seed history", rig.store.Update(ctx, rig.game, func(tx ports.GameTx) error {
			st := story.CloneSwipeState(msgs[0].Swipes[0].State)
			st.LoadedEntries.Lore["bell_lore"] = openID
			st.LoadedEntries.Lore["key_lore"] = openID
			st.LoadedEntries.Lore["rep_lore"] = openID
			st.HeldByRepeatingTriggers = []world.LoadedEntryKey{world.LoreEntryKey("rep_lore")}
			_, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: strings.Repeat("lantern ", 100), State: st},
			})
			return e
		}))
		return openID
	}

	t.Run("reanchors_behind_cut_on_action", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		rig := newTriggerRig(t, triggers, cutOpts(true))
		openID := seedCutHistory(t, ctx, rig)

		rig.model.Queue("narration", mock.Reply{Text: "A faint chime drifts past."}).
			Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
		if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Listen closely."}); rep.Refusal != nil {
			t.Fatalf("Action refused: %+v", rep.Refusal)
		}
		rig.done()

		msgs, err := rig.store.Story(ctx, rig.game)
		storetest.WantOK(t, "Story after cut", err)
		last := msgs[len(msgs)-1]
		st := last.Swipes[0].State
		if got, ok := st.LoadedEntries.Get(world.LoreEntryKey("bell_lore")); !ok || got != last.ID || got <= openID {
			t.Fatalf("Trigger-loaded bell_lore anchor = (%v, %v), want %d (> %d)", got, ok, last.ID, openID)
		}
		if got, ok := st.LoadedEntries.Get(world.LoreEntryKey("key_lore")); !ok || got != last.ID || got <= openID {
			t.Fatalf("Objective-loaded key_lore anchor = (%v, %v), want %d (> %d)", got, ok, last.ID, openID)
		}
		if got, ok := st.LoadedEntries.Get(world.LoreEntryKey("rep_lore")); !ok || got != openID {
			t.Fatalf("Held repeating rep_lore anchor = (%v, %v), want unchanged %d", got, ok, openID)
		}
	})

	t.Run("no_cut_floor_leak_on_failed_quantifier", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		rig := newTriggerRig(t, triggers, cutOpts(true))
		seedCutHistory(t, ctx, rig)

		rig.model.Queue("narration", mock.Reply{Text: "Wind across the wall."}).
			Queue("quantifier", mock.Reply{Err: errors.New("q1")}, mock.Reply{Err: errors.New("q2")})
		if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Look up."}); rep.Refusal != nil {
			t.Fatalf("Action refused: %+v", rep.Refusal)
		}
		rig.done()
		if st := rig.engine.Status(ctx, rig.game); st.Busy || st.State != jobspec.StatusIdle {
			t.Fatalf("status after failed quantifier = %+v, want idle", st)
		}
	})

	t.Run("no_cut_floor_leak_on_disabled_quantifier", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		rig := newTriggerRig(t, triggers, cutOpts(false))
		seedCutHistory(t, ctx, rig)

		rig.model.Queue("narration", mock.Reply{Text: "Silence returns."})
		if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Rest."}); rep.Refusal != nil {
			t.Fatalf("Action refused: %+v", rep.Refusal)
		}
		rig.done()
		if st := rig.engine.Status(ctx, rig.game); st.Busy || st.State != jobspec.StatusIdle {
			t.Fatalf("status after disabled quantifier = %+v, want idle", st)
		}
	})

	t.Run("reanchors_pre_cut_entry_on_manual_event", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		manualTriggers := []world.Trigger{{
			Key:       "manual_bell",
			RoomID:    "yard",
			Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}},
			Narration: &world.TriggerNarration{Name: "Manual Bell", Direction: "Sound the distant chime."},
		}}
		rig := newTriggerRig(t, manualTriggers, cutOpts(true))
		updateGamePace(t, rig, story.NudgesNormal, story.EventsManual)
		openID := seedCutHistory(t, ctx, rig)
		msgs, err := rig.store.Story(ctx, rig.game)
		storetest.WantOK(t, "Story before manual event", err)
		lastID := msgs[len(msgs)-1].ID

		rig.model.Queue("narration", mock.Reply{Text: "A soft echo drifts across the yard."}).
			Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
		if rep := rig.engine.TriggerEvent(ctx, rig.ref(), lastID, "manual_bell"); rep.Refusal != nil {
			t.Fatalf("TriggerEvent refused: %+v", rep.Refusal)
		}
		rig.done()

		msgs, err = rig.store.Story(ctx, rig.game)
		storetest.WantOK(t, "Story after manual event", err)
		evMsg := msgs[len(msgs)-1]
		if evMsg.Kind != story.MessageEventNarration {
			t.Fatalf("last kind = %v, want event narration", evMsg.Kind)
		}
		st := evMsg.Swipes[evMsg.ActiveSwipeIndex].State
		if got, ok := st.LoadedEntries.Get(world.LoreEntryKey("bell_lore")); !ok || got != evMsg.ID || got <= openID {
			t.Fatalf("manual event pre-cut bell_lore anchor = (%v, %v), want %d (> %d)", got, ok, evMsg.ID, openID)
		}
	})
}

func TestEventNarrationIncludesKeyedTriggerCharacterAfterHistoryAndUsesGameVars(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rig := newTriggerRig(t, []world.Trigger{{
		Key:         "meet_sera",
		CharacterID: "sera",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
		Narration: &world.TriggerNarration{
			Name:      "Sera Arrives",
			Direction: "{{user}} ({{persona_description}}) in {{narrative_perspective}}/{{narrative_tense}} meets Sera.",
		},
	}}, func(data *ports.Shipped) {
		data.Characters = append(data.Characters, world.Character{
			ID:        "sera",
			WorldKey:  "alpha",
			CardSheet: world.CardSheet{Name: "Sera", Description: "Courier with a sealed satchel."},
		})
		data.Worlds[0].Lorebook.CharacterModes = append(data.Worlds[0].Lorebook.CharacterModes, world.CharacterLoadRule{
			CharacterID: "sera", Mode: world.LoadKeyed, Keys: []string{"Sera"},
		})
		for i := range data.Personas {
			if data.Personas[i].Key == "hero-alpha" {
				data.Personas[i].Description = "a keen envoy"
			}
		}
		data.Worlds[0].Perspective = world.PerspectiveSecond
		data.Worlds[0].Tense = world.TensePresent
	})

	rig.model.Queue("narration",
		mock.Reply{Text: "Alec checks the latch."},
		mock.Reply{Text: "Sera steps into the yard."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["alec","sera"],"movement":{"destination":null}}`},
	)
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Look toward the gate."}); rep.Refusal != nil {
		t.Fatalf("Action refused: %+v", rep.Refusal)
	}
	rig.done()

	reqs := rig.model.Requests()
	if len(reqs) != 4 {
		t.Fatalf("requests = %d, want 4", len(reqs))
	}
	mainNarr, eventNarr := reqs[0], reqs[2]
	if mainNarr.Messages[0].Text != eventNarr.Messages[0].Text || mainNarr.Messages[1].Text != eventNarr.Messages[1].Text {
		t.Fatalf("event Narration altered messages before <ConversationHistory>")
	}
	last := eventNarr.Messages[len(eventNarr.Messages)-1].Text
	if strings.Contains(last, "<PlayerInput>") || strings.Contains(last, "Previous narration:") {
		t.Fatalf("event Narration leaked <PlayerInput> or Previous narration:\n%s", last)
	}
	if !strings.Contains(last, "<LoadedLore>") || !strings.Contains(last, "Courier with a sealed satchel.") {
		t.Fatalf("event Narration omitted keyed Trigger Character card:\n%s", last)
	}
	wantDir := "Trigger direction: Leon (a keen envoy) in second/present meets Sera."
	if !strings.Contains(last, "<Event>\n"+wantDir) {
		t.Fatalf("event Narration missing rendered Trigger direction %q:\n%s", wantDir, last)
	}
}

func updateGamePace(t *testing.T, rig *triggerRig, nudges story.NudgesMode, events story.EventsMode) {
	t.Helper()
	ctx := t.Context()
	g, err := rig.store.Game(ctx, rig.game)
	storetest.WantOK(t, "Game", err)
	g.Settings.Nudges = nudges
	g.Settings.Events = events
	if rep := rig.engine.SaveGameSettings(ctx, rig.game, g.DisplayName, g.Settings); rep.Refusal != nil {
		t.Fatalf("SaveGameSettings(%s, %s) refused: %+v", nudges, events, rep.Refusal)
	}
}

func readyKeys(t *testing.T, rig *triggerRig) []ident.TriggerKey {
	t.Helper()
	ctx := t.Context()
	g, err := rig.store.Game(ctx, rig.game)
	storetest.WantOK(t, "Game", err)
	w, err := rig.store.World(ctx, g.WorldKey)
	storetest.WantOK(t, "World", err)
	msgs, err := rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story", err)
	last := msgs[len(msgs)-1]
	state := last.Swipes[last.ActiveSwipeIndex].State
	ready := rules.ReadyEvents(state, w, g.Settings)
	keys := make([]ident.TriggerKey, len(ready))
	for i, tr := range ready {
		keys[i] = tr.Key
	}
	return keys
}

func TestNudgesModesInNarratorPrompt(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	afterTwo := 2
	everyTwo := 2
	rig := newTriggerRig(t, []world.Trigger{
		{Key: "n_once", Objective: "obj1", After: &afterTwo, Nudge: "Notice the keyhole."},
		{Key: "n_rep", Objective: "obj1", After: &afterTwo, Every: &everyTwo, Nudge: "The clock ticks."},
	}, func(data *ports.Shipped) {
		data.Worlds[0].Objectives = []world.Objective{{Key: "obj1", Direction: "Stay."}}
		data.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"obj1"}
	})

	updateGamePace(t, rig, story.NudgesOff, story.EventsNormal)
	for i := range 3 {
		rig.model.Queue("narration", mock.Reply{Text: "Scene."}).
			Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
		if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Continue}); rep.Refusal != nil {
			t.Fatalf("Continue %d refused: %+v", i, rep.Refusal)
		}
		rig.done()
	}
	for i, req := range rig.model.Requests() {
		if i%2 == 0 {
			for _, m := range req.Messages {
				if strings.Contains(m.Text, "Notice the keyhole.") || strings.Contains(m.Text, "The clock ticks.") {
					t.Fatalf("req %d leaked nudge while Nudges=off:\n%s", i, m.Text)
				}
			}
		}
	}

	rig2 := newTriggerRig(t, []world.Trigger{
		{Key: "n_once", Objective: "obj1", After: &afterTwo, Nudge: "Notice the keyhole."},
		{Key: "n_rep", Objective: "obj1", After: &afterTwo, Every: &everyTwo, Nudge: "The clock ticks."},
	}, func(data *ports.Shipped) {
		data.Worlds[0].Objectives = []world.Objective{{Key: "obj1", Direction: "Stay."}}
		data.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"obj1"}
	})
	updateGamePace(t, rig2, story.NudgesInstant, story.EventsNormal)
	for i := range 3 {
		rig2.model.Queue("narration", mock.Reply{Text: "Scene."}).
			Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
		if rep := rig2.engine.Send(ctx, rig2.ref(), jobspec.Action{Kind: jobspec.Continue}); rep.Refusal != nil {
			t.Fatalf("Continue %d refused: %+v", i, rep.Refusal)
		}
		rig2.done()
	}
	var narrTexts []string
	for i, req := range rig2.model.Requests() {
		if i%2 == 0 {
			var sb strings.Builder
			for _, m := range req.Messages {
				sb.WriteString(m.Text)
			}
			narrTexts = append(narrTexts, sb.String())
		}
	}
	if len(narrTexts) != 3 {
		t.Fatalf("narrator calls = %d, want 3", len(narrTexts))
	}
	if !strings.Contains(narrTexts[0], "Notice the keyhole.") || !strings.Contains(narrTexts[0], "The clock ticks.") {
		t.Fatalf("turn 0 with instant missing nudges:\n%s", narrTexts[0])
	}
	if strings.Contains(narrTexts[1], "Notice the keyhole.") || strings.Contains(narrTexts[1], "The clock ticks.") {
		t.Fatalf("turn 1 showed one-shot or off-cadence repeating nudge:\n%s", narrTexts[1])
	}
	if strings.Contains(narrTexts[2], "Notice the keyhole.") || !strings.Contains(narrTexts[2], "The clock ticks.") {
		t.Fatalf("turn 2 did not repeat n_rep on every=2:\n%s", narrTexts[2])
	}
}

func TestManualEventsLifecycleTwoBackToBackRefusalsFailureAndSwitchToNormal(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	afterThree := 3
	rig := newTriggerRig(t, []world.Trigger{
		{
			Key:       "ev_first",
			Objective: "obj1",
			After:     &afterThree,
			RoomID:    "yard",
			Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}},
			Narration: &world.TriggerNarration{Name: "Bell Tolls", Direction: "{{user}} hears the first bell."},
		},
		{
			Key:       "ev_second",
			RoomID:    "yard",
			Narration: &world.TriggerNarration{Name: "Gate Creaks", Direction: "{{user}} hears the gate."},
		},
		{
			Key:       "ev_estate",
			RoomID:    "estate",
			Narration: &world.TriggerNarration{Name: "Estate Wind", Direction: "Cold wind at the estate."},
		},
	}, func(data *ports.Shipped) {
		data.Worlds[0].Lorebook.Entries = append(data.Worlds[0].Lorebook.Entries, world.LoreEntry{
			Key: "obj2_lore", Name: "Obj2 Lore", Text: "Hidden cellar door.", Mode: world.LoadKeyed, Keys: []string{"cellar door"},
		})
		data.Worlds[0].Objectives = []world.Objective{
			{Key: "obj1", Direction: "Wait in the yard.", DoneBy: "ev_first"},
			{Key: "obj2", Direction: "Open the cellar door.", Needs: []ident.ObjectiveKey{"obj1"}},
		}
		data.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"obj1"}
	})
	updateGamePace(t, rig, story.NudgesNormal, story.EventsManual)

	rig.model.Queue("narration", mock.Reply{Text: "Quiet yard."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Continue}); rep.Refusal != nil {
		t.Fatalf("Continue refused: %+v", rep.Refusal)
	}
	rig.done()
	if got := readyKeys(t, rig); !slices.Equal(got, []ident.TriggerKey{"ev_first", "ev_second"}) {
		t.Fatalf("ready events = %v, want [ev_first ev_second]", got)
	}

	msgs, err := rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story", err)
	lastID := msgs[len(msgs)-1].ID
	if rep := rig.engine.ChangeRoom(ctx, rig.ref(), lastID, rules.RoomChoice{ExistingRoomID: "estate"}); rep.Refusal != nil {
		t.Fatalf("ChangeRoom refused: %+v", rep.Refusal)
	}
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), lastID, "ev_first"); rep.Refusal == nil || rep.Refusal.Status != 400 {
		t.Fatalf("TriggerEvent after leaving room = %+v, want 400 refusal", rep.Refusal)
	}
	if got := readyKeys(t, rig); !slices.Equal(got, []ident.TriggerKey{"ev_estate"}) {
		t.Fatalf("ready in estate = %v, want [ev_estate]", got)
	}

	if rep := rig.engine.ChangeRoom(ctx, rig.ref(), lastID, rules.RoomChoice{ExistingRoomID: "yard"}); rep.Refusal != nil {
		t.Fatalf("ChangeRoom back refused: %+v", rep.Refusal)
	}

	rig.model.Queue("narration", mock.Reply{Err: errors.New("backend down")})
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), lastID, "ev_first"); rep.Refusal != nil {
		t.Fatalf("TriggerEvent accept refused: %+v", rep.Refusal)
	}
	rig.done()
	if fl, has := rig.engine.Failure(ctx, rig.game); !has || fl.Line != failure.LineEventFailed {
		t.Fatalf("failure after failed event = (%+v, %v), want %q", fl, has, failure.LineEventFailed)
	}
	if got := readyKeys(t, rig); !slices.Equal(got, []ident.TriggerKey{"ev_first", "ev_second"}) {
		t.Fatalf("ready after failed event = %v, want [ev_first ev_second]", got)
	}

	rig.model.Queue("narration", mock.Reply{Text: "The bronze bell tolls."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), lastID, "ev_first"); rep.Refusal != nil {
		t.Fatalf("TriggerEvent ev_first refused: %+v", rep.Refusal)
	}
	rig.done()

	reqs := rig.model.Requests()
	evPrompt := ""
	for _, m := range reqs[len(reqs)-2].Messages {
		evPrompt += m.Text
	}
	if !strings.Contains(evPrompt, "The bronze bell wakes the dungeon.") || !strings.Contains(evPrompt, "Trigger direction: Leon hears the first bell.") {
		t.Fatalf("manual event prompt missing loaded lore or direction:\n%s", evPrompt)
	}
	msgs, err = rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story after ev_first", err)
	ev1Msg := msgs[len(msgs)-1]
	if ev1Msg.Kind != story.MessageEventNarration {
		t.Fatalf("last kind = %v, want event_narration", ev1Msg.Kind)
	}
	ev1State := ev1Msg.Swipes[0].State
	if !slices.Contains(ev1State.FiredTriggers, "ev_first") {
		t.Fatalf("ev_first not marked fired: %v", ev1State.FiredTriggers)
	}
	if ev1State.Objectives["obj1"].Status != story.ObjectiveDone || ev1State.Objectives["obj2"].Status != story.ObjectiveCurrent {
		t.Fatalf("objectives after done_by = %+v", ev1State.Objectives)
	}
	if _, hasObj2Lore := ev1State.LoadedEntries.Lore["obj2_lore"]; !hasObj2Lore {
		t.Fatalf("obj2 start material not loaded: %+v", ev1State.LoadedEntries)
	}
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), lastID, "ev_second"); rep.Refusal == nil || rep.Refusal.Reason != jobspec.ReasonLastChanged {
		t.Fatalf("stale lastID = %+v, want last-changed", rep.Refusal)
	}
	if got := readyKeys(t, rig); !slices.Equal(got, []ident.TriggerKey{"ev_second"}) {
		t.Fatalf("ready after ev_first = %v, want [ev_second]", got)
	}

	rig.model.Queue("narration", mock.Reply{Text: "The iron gate creaks."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), ev1Msg.ID, "ev_second"); rep.Refusal != nil {
		t.Fatalf("second manual event refused: %+v", rep.Refusal)
	}
	rig.done()
	if got := readyKeys(t, rig); len(got) != 0 {
		t.Fatalf("ready after both fired = %v, want none", got)
	}

	updateGamePace(t, rig, story.NudgesNormal, story.EventsNormal)
	msgs, err = rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story before switch", err)
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), msgs[len(msgs)-1].ID, "ev_estate"); rep.Refusal == nil || rep.Refusal.Status != 400 {
		t.Fatalf("TriggerEvent in Normal mode = %+v, want 400", rep.Refusal)
	}
	rig.model.Queue("narration",
		mock.Reply{Text: "Walking to the estate."},
		mock.Reply{Text: "Cold wind sweeps the estate."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":"estate"}}`},
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
	)
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Continue}); rep.Refusal != nil {
		t.Fatalf("Continue after switch to Normal refused: %+v", rep.Refusal)
	}
	rig.done()
	msgs, err = rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story after switch", err)
	lastMsg := msgs[len(msgs)-1]
	if lastMsg.Kind != story.MessageEventNarration || lastMsg.Swipes[0].EventRecord == nil || lastMsg.Swipes[0].EventRecord.TriggerKey != "ev_estate" {
		t.Fatalf("expected ev_estate event narration after switching to Normal, got kind=%v rec=%+v", lastMsg.Kind, lastMsg.Swipes[0].EventRecord)
	}
}

func TestAutoplayWithEventsManualCompletesCyclesWhileEventsWait(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rig := newTriggerRig(t, []world.Trigger{{
		Key:       "waiting_ev",
		RoomID:    "yard",
		Narration: &world.TriggerNarration{Name: "Waiting", Direction: "Should wait."},
	}})
	updateGamePace(t, rig, story.NudgesNormal, story.EventsManual)

	rig.model.Queue("narration",
		mock.Reply{Text: "Step 1."},
		mock.Reply{Text: "Cycle 1 narration."},
		mock.Reply{Text: "Step 2."},
		mock.Reply{Text: "Cycle 2 narration."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
	)
	cycles := 2
	if rep := rig.engine.StartAutoplay(ctx, rig.ref(), &cycles); rep.Refusal != nil {
		t.Fatalf("StartAutoplay refused: %+v", rep.Refusal)
	}
	rig.done()

	msgs, err := rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story after Autoplay", err)
	for _, m := range msgs {
		if m.Kind == story.MessageEventNarration {
			t.Fatalf("Autoplay with Events=Manual unexpectedly fired event narration: %+v", m)
		}
	}
	if len(msgs) != 5 {
		t.Fatalf("expected 5 messages (opening + 2*(impersonate+narration)), got %d", len(msgs))
	}
	if got := readyKeys(t, rig); !slices.Equal(got, []ident.TriggerKey{"waiting_ev"}) {
		t.Fatalf("ready events after Autoplay = %v, want [waiting_ev]", got)
	}
}

func TestManualEventRefusedAfterTypedInputAndRetryKeepsLoadedEntries(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rig := newTriggerRig(t, []world.Trigger{{
		Key:       "ev_yard",
		RoomID:    "yard",
		Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"bell_lore"}},
		Narration: &world.TriggerNarration{Name: "Bell", Direction: "Bell rings for {{user}}."},
	}})
	updateGamePace(t, rig, story.NudgesNormal, story.EventsManual)

	msgs, err := rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story", err)
	st := msgs[0].Swipes[0].State
	var inputID ident.MessageID
	storetest.WantOK(t, "SaveText input", rig.store.Update(ctx, rig.game, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageTypedInput,
			Swipe: story.NewSwipe{Text: "Wait.", State: st},
		})
		if e == nil {
			inputID = ids[0]
		}
		return e
	}))
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), inputID, "ev_yard"); rep.Refusal == nil || rep.Refusal.Status != 400 || !strings.Contains(rep.Refusal.Lines[0], "typed Input") {
		t.Fatalf("TriggerEvent after typed Input = %+v, want 400 typed Input refusal", rep.Refusal)
	}

	if rep := rig.engine.Delete(ctx, rig.ref(), inputID); rep.Refusal != nil {
		t.Fatalf("Delete input refused: %+v", rep.Refusal)
	}
	rig.model.Queue("narration",
		mock.Reply{Text: "First bell."},
		mock.Reply{Text: "Retried bell."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
	)
	if rep := rig.engine.TriggerEvent(ctx, rig.ref(), msgs[0].ID, "ev_yard"); rep.Refusal != nil {
		t.Fatalf("TriggerEvent refused: %+v", rep.Refusal)
	}
	rig.done()

	msgs, err = rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story after event", err)
	evMsg := msgs[len(msgs)-1]
	if rep := rig.engine.Retry(ctx, rig.ref(), evMsg.ID); rep.Refusal != nil {
		t.Fatalf("Retry event refused: %+v", rep.Refusal)
	}
	rig.done()

	reqs := rig.model.Requests()
	retryPrompt := ""
	for _, m := range reqs[len(reqs)-2].Messages {
		retryPrompt += m.Text
	}
	if !strings.Contains(retryPrompt, "The bronze bell wakes the dungeon.") || !strings.Contains(retryPrompt, "Bell rings for Leon.") {
		t.Fatalf("Retry of manual event missing loaded lore or direction:\n%s", retryPrompt)
	}
}

func TestEventsInstantInActionJob(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	afterFive := 5
	rig := newTriggerRig(t, []world.Trigger{{
		Key:       "ev_delayed",
		Objective: "obj1",
		After:     &afterFive,
		RoomID:    "yard",
		Narration: &world.TriggerNarration{Name: "Early Bell", Direction: "Bell rings early."},
	}}, func(data *ports.Shipped) {
		data.Worlds[0].Objectives = []world.Objective{{Key: "obj1", Direction: "Stay."}}
		data.Worlds[0].Scenarios[0].Objectives = []ident.ObjectiveKey{"obj1"}
	})
	updateGamePace(t, rig, story.NudgesNormal, story.EventsInstant)

	rig.model.Queue("narration",
		mock.Reply{Text: "First scene."},
		mock.Reply{Text: "Early event."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
	)
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Continue}); rep.Refusal != nil {
		t.Fatalf("Continue refused: %+v", rep.Refusal)
	}
	rig.done()

	msgs, err := rig.store.Story(ctx, rig.game)
	storetest.WantOK(t, "Story", err)
	last := msgs[len(msgs)-1]
	if last.Kind != story.MessageEventNarration || last.Swipes[0].EventRecord == nil || last.Swipes[0].EventRecord.TriggerKey != "ev_delayed" {
		t.Fatalf("EventsInstant did not fire ev_delayed on first narration: kind=%v rec=%+v", last.Kind, last.Swipes[0].EventRecord)
	}
}

func TestReadyEventSuccessAndErrors(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped := storetest.DefaultShipped()
	for i := range shipped.Worlds {
		if shipped.Worlds[i].Key == "alpha" {
			shipped.Worlds[i].Triggers = append(shipped.Worlds[i].Triggers, world.Trigger{
				Key:       "manual_bell",
				RoomID:    "yard",
				Narration: &world.TriggerNarration{Name: "Bell", Direction: "{{user}} hears the bell."},
			})
		}
	}
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	storetest.WantOK(t, "Open", err)
	t.Cleanup(func() { _ = st.Close() })

	gs := storetest.SampleGameSettings()
	gs.Events = story.EventsManual
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1", Settings: gs,
	})
	storetest.WantOK(t, "CreateGame", err)
	msgs, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story", err)
	msgID := msgs[len(msgs)-1].ID

	steps := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return mock.New(), nil }, clock, func(string) string { return "" }, nil)
	jstore := steps.Store()

	fired, err := jstore.ReadyEvent(ctx, gid, msgID, "manual_bell")
	storetest.WantOK(t, "ReadyEvent", err)
	if !fired.Manual || fired.TriggerKey != "manual_bell" || fired.Name != "Bell" || !strings.Contains(fired.Text, "hears the bell") {
		t.Fatalf("ReadyEvent fired = %+v", fired)
	}

	var inv *jobspec.InvalidError
	if _, err := jstore.ReadyEvent(ctx, gid, msgID, "unknown_trigger"); !errors.As(err, &inv) {
		t.Fatalf("ReadyEvent(unknown) = %v, want InvalidError", err)
	}
	if _, err := jstore.ReadyEvent(ctx, gid, msgID+1, "manual_bell"); !errors.As(err, &inv) {
		t.Fatalf("ReadyEvent(wrong msg) = %v, want InvalidError", err)
	}

	boom := errors.New("boom")
	for _, method := range []string{"Game", "World", "Persona", "StoryWindow", "CardChanges", "PlayerChanges"} {
		faulty := &faultStore{Store: st, failMethod: method, err: boom}
		if _, err := jobsteps.New(faulty, nil, clock, nil, nil).Store().ReadyEvent(ctx, gid, msgID, "manual_bell"); err == nil {
			t.Fatalf("ReadyEvent(%s err) = nil, want error", method)
		}
	}
}

func TestAddEventManualTriggerLoadsAndNoopSaveSwipeState(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)
	w := alphaWorld(t, env)
	w.Lorebook.Entries = append(w.Lorebook.Entries, world.LoreEntry{
		Key: "vault_lore", Name: "Vault", Text: "Deep vault.", Mode: world.LoadKeyed, Keys: []string{"vault"},
	})
	w.Triggers = append(w.Triggers, world.Trigger{
		Key:   "manual_vault",
		Loads: world.TriggerLoads{Lore: []ident.LoreKey{"vault_lore"}},
	})

	fired := &jobspec.Fired{TriggerKey: "manual_vault", Repeat: true, Name: "Vault", Text: "Open the vault.", Manual: true}
	storetest.WantOK(t, "AddEvent(manual)", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddEvent(ctx, env.gameID, &w, fired, "A quiet beat.", nil, jobspec.CutFloor{NoCut: true})
	}))
	st := activeState(t, env)
	if _, ok := st.LoadedEntries.Lore["vault_lore"]; !ok {
		t.Fatalf("vault_lore not loaded by manual AddEvent: %+v", st.LoadedEntries.Lore)
	}

	// Non-matching AddEvent with pre-existing lore does not call SaveSwipeState redundantly.
	storetest.WantOK(t, "AddEvent(noop)", newSteps(env, &faultStore{
		Store: env.store, failMethod: "SaveSwipeState", err: errors.New("unexpected SaveSwipeState"),
	}, env.clock, nil).Store().Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddEvent(ctx, env.gameID, &w, nil, "Nothing matches here.", nil, jobspec.CutFloor{NoCut: true})
	}))
}
