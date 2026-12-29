package views_test

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

type clock struct{}

func (clock) Now() time.Time { return memstore.Now }

type stubEngine struct {
	jobspec.Engine
	pending string
	hasPend bool
	status  map[jobspec.GameID]jobspec.Status
}

func (e *stubEngine) Pending(context.Context, jobspec.GameID) (string, bool) {
	return e.pending, e.hasPend
}

func (e *stubEngine) Status(_ context.Context, id jobspec.GameID) jobspec.Status {
	if st, ok := e.status[id]; ok {
		return st
	}
	return jobspec.Status{State: jobspec.StatusFailed, Label: "The data for this request is missing: the game."}
}

func (e *stubEngine) Failure(context.Context, jobspec.GameID) (jobspec.FailureLine, bool) {
	return jobspec.FailureLine{}, false
}

func (e *stubEngine) Snapshot(ctx context.Context, id jobspec.GameID) jobspec.GameSnapshot {
	pending, hasPending := e.Pending(ctx, id)
	return jobspec.GameSnapshot{
		Status:     e.Status(ctx, id),
		Pending:    pending,
		HasPending: hasPending,
	}
}

type fixture struct {
	reader *views.Reader
	engine *stubEngine
	store  ports.Store
	game   ident.GameID
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{Shipped: memstore.SampleShipped(), Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {State: jobspec.StatusIdle, Label: jobspec.LabelReady},
	}}
	return fixture{views.NewReader(store, eng), eng, store, id}
}

func TestHeaderNamesTheGameOrWhyItCannot(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	if got := f.reader.Header(ctx, nil).Line; got != "No active game" {
		t.Error(got)
	}
	if got := f.reader.Header(ctx, &f.game).Line; got != "The Tower — 17 May 2026 (1)" {
		t.Error(got)
	}
	missing := ident.GameID(99)
	if got := f.reader.Header(ctx, &missing).Line; got != "Unknown" {
		t.Error(got)
	}
}

func TestStoryLogOfTheOpening(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	log, err := f.reader.StoryLog(context.Background(), f.game)
	if err != nil {
		t.Fatal(err)
	}
	if log.WorldDescription != "A tall tower, Amy." || log.Pending != nil {
		t.Fatalf("%+v", log)
	}
	if len(log.Entries) != 1 {
		t.Fatalf("%d entries", len(log.Entries))
	}
	e := log.Entries[0]
	if e.LogType != "narration" || !e.ShowsImages || e.Time != "09:30" || e.RoomHeader != "Roof" {
		t.Fatalf("%+v", e)
	}
	if e.SwipeCount != 1 || e.ActiveSwipeIndex != 0 || e.Controls == nil ||
		e.Controls.CanDelete || !e.Controls.CanRetry || !e.Controls.ShowsSwipeArrows ||
		e.Controls.HasPrevious || e.Controls.HasNext {
		t.Fatalf("opening controls = %+v", e.Controls)
	}
}

func TestStoryLogOpeningRetryHidesImagesAndControlsFollowLastMessage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{Shipped: memstore.SampleShipped(), Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {State: jobspec.StatusThinking, Busy: true, SendHeld: true},
	}}
	reader := views.NewReader(store, eng)
	msgs, err := store.Story(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(ctx, id, func(tx ports.GameTx) error {
		_, err := tx.AddSwipe(msgs[0].ID, story.NewSwipe{Text: "Retried opening", State: msgs[0].Swipes[0].State})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	log, err := reader.StoryLog(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !log.IsBusy || len(log.Entries) != 1 {
		t.Fatalf("log = %+v", log)
	}
	e := log.Entries[0]
	if e.ShowsImages {
		t.Error("retried opening swipe must not show images")
	}
	if e.SwipeCount != 2 || e.ActiveSwipeIndex != 1 || e.Controls == nil ||
		!e.Controls.HasPrevious || e.Controls.PreviousSwipe != 0 || e.Controls.HasNext || !e.Controls.CanRetry {
		t.Fatalf("controls = %+v", e.Controls)
	}
}

func TestStoryLogShowsThePendingRowWhileAJobHoldsTheGame(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.engine.pending, f.engine.hasPend = "open the door", true
	log, err := f.reader.StoryLog(context.Background(), f.game)
	if err != nil {
		t.Fatal(err)
	}
	if log.Pending == nil || log.Pending.Text != "open the door" {
		t.Fatalf("%+v", log)
	}
	f.engine.pending, f.engine.hasPend = "", false
	log, err = f.reader.StoryLog(context.Background(), f.game)
	if err != nil {
		t.Fatal(err)
	}
	if log.Pending != nil {
		t.Fatalf("%+v", log)
	}
}

func TestStoryLogOfAnUnknownGameIsEmpty(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	log, err := f.reader.StoryLog(context.Background(), 99)
	if err != nil || len(log.Entries) != 0 {
		t.Fatalf("%+v %v", log, err)
	}
}

func TestSidebarHasTheRoomImageOrTheWorldDefaultAndPresentCharactersWithImages(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	sidebar, err := f.reader.Sidebar(context.Background(), f.game)
	if err != nil {
		t.Fatal(err)
	}
	if sidebar.RoomName != "Roof" || sidebar.RoomImage != "data/images/tower.png" {
		t.Fatalf("%+v", sidebar)
	}
	if len(sidebar.Characters) != 1 || sidebar.Characters[0].Name != "Ann" || sidebar.Characters[0].Image != "data/images/ann.png" {
		t.Fatalf("%+v", sidebar.Characters)
	}
}

func TestStatusAndSendModeFollowTheBusyState(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	if s := f.reader.Status(ctx, f.game); s.Kind != views.Idle {
		t.Fatalf("%+v", s)
	}
	if f.reader.SendMode(ctx, f.game) != views.SendIdle {
		t.Fatal("send mode idle")
	}
	f.engine.status[f.game] = jobspec.Status{
		State: jobspec.StatusThinking, Label: jobspec.LabelQuantifier, Busy: true, SendHeld: true,
	}
	if s := f.reader.Status(ctx, f.game); s.Kind != views.Thinking || s.Label != "Quantifying…" {
		t.Fatalf("%+v", s)
	}
	if f.reader.SendMode(ctx, f.game) != views.SendStop {
		t.Fatal("send mode stop")
	}
	if s := f.reader.Status(ctx, 99); s.Kind != views.Failed || s.Failure.Line != "The data for this request is missing: the game." {
		t.Fatalf("an unknown Game: %+v", s)
	}
}

func TestControlsAndStatusReflectBusyAndAutoplayStates(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	jid := f.game

	if f.reader.MoreActionsDisabled(ctx, f.game) || f.reader.AutoplayStartDisabled(ctx, f.game) || f.reader.AutoplayStopShown(ctx, f.game) {
		t.Fatal("idle controls should be enabled without autoplay stop")
	}

	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusThinking, Step: jobspec.StepWrite, Label: jobspec.LabelMemory, Busy: true, SendHeld: true,
	}
	if !f.reader.MoreActionsDisabled(ctx, f.game) || !f.reader.AutoplayStartDisabled(ctx, f.game) || f.reader.AutoplayStopShown(ctx, f.game) {
		t.Fatal("before-narrator memory step should disable more-actions and autoplay-start")
	}
	log, err := f.reader.StoryLog(ctx, f.game)
	if err != nil || !log.WritesMemory {
		t.Fatalf("expected WritesMemory=true during memory step: %+v err=%v", log, err)
	}

	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusThinking, Step: jobspec.StepWriteAhead, Label: jobspec.LabelMemory, Busy: true, SendHeld: false,
	}
	log, err = f.reader.StoryLog(ctx, f.game)
	if err != nil || !log.WritesMemory {
		t.Fatalf("expected WritesMemory=true during write-ahead step: %+v err=%v", log, err)
	}

	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusThinking, Step: jobspec.StepOptions, Label: jobspec.LabelOptions, Busy: true, SendHeld: false,
	}
	if f.reader.SendMode(ctx, f.game) != views.SendBoth || f.reader.MoreActionsDisabled(ctx, f.game) || !f.reader.AutoplayStartDisabled(ctx, f.game) {
		t.Fatal("tail step should enable send and more-actions while keeping autoplay-start disabled")
	}

	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusAutoplay, Step: jobspec.StepWrite, Label: "Autoplay: cycle 1/2 " + jobspec.LabelNarration, Busy: true, SendHeld: true,
	}
	if s := f.reader.Status(ctx, f.game); s.Kind != views.Autoplay {
		t.Fatalf("expected Autoplay status kind, got %+v", s)
	}
	if f.reader.SendMode(ctx, f.game) != views.SendAutoplay || !f.reader.AutoplayStopShown(ctx, f.game) {
		t.Fatal("autoplay state should disable send and show autoplay stop")
	}
}

func TestOptionsDockShowsOptionsOnlyWhenSendIsFreeAndKeepsFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{Shipped: memstore.SampleShipped(), Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	eng := &stubEngine{status: map[jobspec.GameID]jobspec.Status{
		id: {State: jobspec.StatusIdle, SendHeld: false},
	}}
	reader := views.NewReader(store, eng)

	if err := store.Update(ctx, id, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{
			Offered: []string{"Look around", "Wait"},
			Failure: &failure.Failure{Line: "Options failed", Raw: "bad output"},
		})
	}); err != nil {
		t.Fatal(err)
	}
	dock, err := reader.OptionsDock(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(dock.Options) != 2 || dock.Failure == nil || dock.Failure.Line != "Options failed" {
		t.Fatalf("idle dock = %+v", dock)
	}
	eng.status[id] = jobspec.Status{State: jobspec.StatusThinking, Busy: true, SendHeld: true}
	dock, err = reader.OptionsDock(ctx, id)
	if err != nil {
		t.Fatalf("busy dock error = %v", err)
	}
	if len(dock.Options) != 0 || dock.Failure == nil || dock.Failure.Line != "Options failed" {
		t.Fatalf("busy dock = %+v, want no Options and the stored failure", dock)
	}
}

func TestDebugStateReportsIdleBusyAndFailed(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	jid := f.game

	dbg, err := f.reader.DebugState(ctx, f.game)
	if err != nil {
		t.Fatal(err)
	}
	if dbg.GenerationStatus.State != "Idle" || dbg.Step != nil || dbg.CurrentRoomID != "roof" {
		t.Fatalf("idle debug state: %+v", dbg)
	}

	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusThinking, Step: jobspec.StepWrite, Label: jobspec.LabelNarration, Busy: true, SendHeld: true,
	}
	dbg, err = f.reader.DebugState(ctx, f.game)
	if err != nil {
		t.Fatal(err)
	}
	if dbg.GenerationStatus.State != "Busy" || dbg.Step == nil || *dbg.Step != "Narrating" {
		t.Fatalf("busy debug state: %+v", dbg)
	}

	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusFailed, Label: failure.UnreadableAnswer.Line(""),
	}
	dbg, err = f.reader.DebugState(ctx, f.game)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(dbg)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	failedMap, _ := parsed["generation_status"].(map[string]any)
	failedBody, _ := failedMap["Failed"].(map[string]any)
	if failedBody["kind"] != "UnreadableAnswer" || parsed["step"] != nil {
		t.Fatalf("failed debug state json: %s", raw)
	}
}

func TestRoleHealthAllAndConnectionsDegradedScope(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()

	// Fresh state: no calls recorded for any Role.
	all, err := f.reader.RoleHealthAll(ctx)
	if err != nil || len(all) != len(failure.AllRoles) {
		t.Fatalf("RoleHealthAll = (%+v, %v)", all, err)
	}
	for _, h := range all {
		if h.HasCalls || h.LastError != "" {
			t.Fatalf("expected no calls yet: %+v", h)
		}
	}
	degraded := func() bool {
		panel, err := f.reader.Settings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		// The Roles with a row on the Connections sub-tab.
		var rows []string
		for _, r := range panel.Roles {
			rows = append(rows, r.Role)
		}
		if want := []string{"narrator", "quantifier", "objective_check"}; !slices.Equal(rows, want) {
			t.Fatalf("Role rows = %v, want %v", rows, want)
		}
		return panel.Degraded
	}
	if degraded() {
		t.Fatal("fresh state should not mark Connections degraded")
	}

	// Trigger failure raises banner but leaves Connections marker clean.
	if _, err := f.store.RecordCall(ctx, story.LLMMessage{
		Role: failure.Trigger, Kind: story.CallEvent, Provider: "Mock", Model: "m1", Error: "boom",
	}); err != nil {
		t.Fatal(err)
	}
	if degraded() {
		t.Fatal("Trigger failure must not mark Connections sub-tab degraded")
	}
	if banner, err := f.reader.FailureBanner(ctx); err != nil || len(banner) == 0 {
		t.Fatalf("expected failure banner for Trigger: %+v %v", banner, err)
	}

	// Narrator failure marks Connections degraded and formats summary.
	if _, err := f.store.RecordCall(ctx, story.LLMMessage{
		Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m2", Error: "timeout",
	}); err != nil {
		t.Fatal(err)
	}
	all, _ = f.reader.RoleHealthAll(ctx)
	if !degraded() {
		t.Fatal("Narrator failure must mark Connections sub-tab degraded")
	}
	if summary := all[0].Summary(); summary == "" || all[0].BackendModel != "Mock m2" || !all[0].HasCalls {
		t.Fatalf("unexpected narrator health: %+v summary=%q", all[0], summary)
	}
	provider, model := f.reader.NarratorBackend(ctx)
	if provider == "" || model == "" {
		t.Fatalf("NarratorBackend = (%q, %q)", provider, model)
	}
}

func TestRewritePanelPendingRequiresDraftJob(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	msgs, err := f.store.Story(ctx, f.game)
	if err != nil {
		t.Fatal(err)
	}
	lastID := msgs[len(msgs)-1].ID
	if err := f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		_, err := tx.AddChatRequest(lastID, "Shorter")
		return err
	}); err != nil {
		t.Fatal(err)
	}

	jid := f.game
	// Non-Draft Job (Action/Retry/Impersonate) paused in StepWrite with LabelMemory must not show Writing.
	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusThinking, Step: jobspec.StepWrite, Label: jobspec.LabelMemory, Busy: true, SendHeld: true, Draft: false,
	}
	panel, err := f.reader.RewritePanel(ctx, f.game, lastID)
	if err != nil {
		t.Fatal(err)
	}
	if len(panel.Requests) != 1 || panel.Requests[0].Writing || !panel.Requests[0].NoDraft {
		t.Fatalf("non-draft memory step RewritePanel = %+v, want Writing=false NoDraft=true", panel.Requests)
	}

	// Draft Job paused in StepWrite with LabelMemory must show Writing.
	f.engine.status[jid] = jobspec.Status{
		State: jobspec.StatusThinking, Step: jobspec.StepWrite, Label: jobspec.LabelMemory, Busy: true, SendHeld: true, Draft: true,
	}
	panel, err = f.reader.RewritePanel(ctx, f.game, lastID)
	if err != nil {
		t.Fatal(err)
	}
	if len(panel.Requests) != 1 || !panel.Requests[0].Writing || panel.Requests[0].NoDraft {
		t.Fatalf("draft memory step RewritePanel = %+v, want Writing=true NoDraft=false", panel.Requests)
	}
}

// A Game that the database conversion left at an Objective that its World lacks holds none of
// the World's Objectives.
func TestDebugStateShowsAnObjectiveThatTheStateLacksAsWaiting(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped := memstore.SampleShipped()
	shipped.Worlds[0].Objectives = []world.Objective{{Key: "climb", Direction: "Climb."}}
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	memstore.WantOK(t, "open", err)
	id, err := games.New(store, clock{}, nil, nil).Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	memstore.WantOK(t, "create", err)
	state := memstore.SampleSwipeState("roof")
	state.Objectives = story.ObjectiveProgress{"gone": {Status: story.ObjectiveCurrent}}
	memstore.WantOK(t, "write", store.Update(ctx, id, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Wind.", State: state}})
		return err
	}))

	dbg, err := views.NewReader(store, &stubEngine{}).DebugState(ctx, id)
	memstore.WantOK(t, "debug state", err)

	if want := []views.DebugObjective{{Key: "climb", State: "waiting"}}; !reflect.DeepEqual(dbg.Objectives, want) {
		t.Errorf("objectives = %+v", dbg.Objectives)
	}
}
