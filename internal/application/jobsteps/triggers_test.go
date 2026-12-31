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
