package jobsuite

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type Constructor func(jobspec.Deps) jobspec.Engine

// World is one Engine with its doubles and one open page, as `models/d1/Trace.tla` expects a
// run: two Games, a page that shows one of them, and a log that starts with `Start`.
//
// The page is the harness of the model. It names the Game that it last loaded in each request,
// names no Game after its own reset, writes the `Typing` step before a typed, `/guide`,
// `/impersonate` or `/options` Action, and keeps the Action box of each Game. A World is for one
// test goroutine at a time, in a `testing/synctest` bubble.
type World struct {
	T      testing.TB
	Eng    jobspec.Engine
	Store  *Store
	Real   *realStore
	Mem    ports.Store
	Model  *Model
	Clock  *Clock
	Memory *Memory
	Rec    *recorder
	Ledger *revision.Ledger
	Games  [2]jobspec.GameID
	Toggle [2]bool

	mu         sync.Mutex // guards pageGame and pageStale
	pageGame   jobspec.GameID
	pageStale  bool
	box        *actionBox
	closed     bool
	ctor       Constructor
	storyMem   jobspec.StoryMemory
	shippedMod func(*ports.Shipped)
}

type Option func(*World)

// The default is off, off.
func Toggles(first, second bool) Option {
	return func(w *World) { w.Toggle = [2]bool{first, second} }
}

const writeAheadHistoryLimit = 500

func withSmallHistory() Option {
	return func(w *World) {
		prev := w.shippedMod
		w.shippedMod = func(s *ports.Shipped) {
			if prev != nil {
				prev(s)
			}
			for i := range s.DefaultSettings.Connections {
				if s.DefaultSettings.Connections[i].ID == "conn-main" {
					s.DefaultSettings.Connections[i].MaxHistoryTokens = writeAheadHistoryLimit
				}
			}
		}
	}
}

func withNoOpeningText() Option {
	return func(w *World) {
		prev := w.shippedMod
		w.shippedMod = func(s *ports.Shipped) {
			if prev != nil {
				prev(s)
			}
			for i := range s.Worlds {
				if s.Worlds[i].Key != "alpha" {
					continue
				}
				for j := range s.Worlds[i].Scenarios {
					s.Worlds[i].Scenarios[j].Text = ""
				}
			}
		}
	}
}

// NewWorld builds the Engine from the ctor with the doubles, writes `Start` and loads the page
// on the first Game, which is the stored Initial Game. Call it inside a synctest bubble.
func NewWorld(t testing.TB, ctor Constructor, opts ...Option) *World {
	t.Helper()
	s := NewStore()
	w := &World{
		T: t, Store: s, Model: NewModel(), Clock: NewClock(), Memory: NewMemory(s), Rec: newRecorder(),
	}
	w.box = newActionBox(w.Rec)
	for _, o := range opts {
		o(w)
	}
	w.Games[0] = w.Store.AddGame("First", w.Toggle[0])
	w.Games[1] = w.Store.AddGame("Second", w.Toggle[1])
	w.Rec.Harness(jobspec.ActStart, fieldsOf(
		jobspec.FieldGames, []string{w.Games[0].String(), w.Games[1].String()},
		jobspec.FieldActive, w.Games[0].String(),
		jobspec.FieldToggles, []bool{w.Toggle[0], w.Toggle[1]}))
	w.ctor = ctor
	w.Eng = w.build()
	if w.Eng == nil {
		t.Fatalf("the constructor answered nil")
	}
	w.pageGame = w.Games[0]
	return w
}

func realShipped() ports.Shipped {
	shipped := storetest.DefaultShipped()
	for i := range shipped.Worlds {
		if shipped.Worlds[i].Key != "alpha" {
			continue
		}
		// Keep a single opening Scenario (one Swipe) and prevent background Triggers from
		// firing unless a scenario enters the vault Room.
		for _, sc := range shipped.Worlds[i].Scenarios {
			if sc.ID == shipped.Worlds[i].DefaultScenarioID {
				shipped.Worlds[i].Scenarios = []world.Scenario{sc}
				break
			}
		}
		for j := range shipped.Worlds[i].Objectives {
			shipped.Worlds[i].Objectives[j].DoneBy = ""
		}
		if len(shipped.Worlds[i].Map.Regions) > 0 {
			shipped.Worlds[i].Map.Regions[0].Rooms = append(shipped.Worlds[i].Map.Regions[0].Rooms, world.Room{
				ID:          "vault",
				Name:        "Vault",
				Description: "A locked stone vault.",
				RegionID:    shipped.Worlds[i].Map.Regions[0].ID,
			})
		}
		shipped.Worlds[i].Triggers = append(shipped.Worlds[i].Triggers, world.Trigger{
			Key:       "trig-vault",
			RoomID:    "vault",
			Repeat:    true,
			Narration: &world.TriggerNarration{Name: "Vault Door", Direction: "the door opens"},
		})
	}
	return shipped
}

func newRealWorld(t testing.TB, ctor Constructor, opts ...Option) *World {
	t.Helper()
	clock := NewClock()
	w := &World{
		T: t, Clock: clock, Rec: newRecorder(), ctor: ctor,
	}
	w.box = newActionBox(w.Rec)
	for _, o := range opts {
		o(w)
	}
	shipped := realShipped()
	if w.shippedMod != nil {
		w.shippedMod(&shipped)
	}
	mem, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	if err != nil {
		t.Fatalf("memstore.Open: %v", err)
	}
	w.Mem = mem
	names := [2]string{"First", "Second"}
	for i := range 2 {
		id, err := w.createGame(names[i], w.Toggle[i])
		if err != nil {
			t.Fatalf("games.Create(%s): %v", names[i], err)
		}
		w.Games[i] = id
	}
	if err := mem.SetInitialGame(context.Background(), w.Games[0]); err != nil {
		t.Fatalf("SetInitialGame: %v", err)
	}
	steps := jobsteps.New(mem, nil, clock, func(string) string { return "" }, nil)
	w.Real = newRealStore(steps.Store())
	w.Model = newModelWithStore(mem)
	w.storyMem = steps.StoryMemory()
	w.Rec.Harness(jobspec.ActStart, fieldsOf(
		jobspec.FieldGames, []string{w.Games[0].String(), w.Games[1].String()},
		jobspec.FieldActive, w.Games[0].String(),
		jobspec.FieldToggles, []bool{w.Toggle[0], w.Toggle[1]}))
	w.Eng = w.build()
	if w.Eng == nil {
		t.Fatalf("the constructor answered nil")
	}
	w.pageGame = w.Games[0]
	return w
}

func (w *World) createGame(displayName string, optionsAlwaysOn bool) (jobspec.GameID, error) {
	ctx := context.Background()
	cfg, err := w.Mem.Settings(ctx)
	if err != nil {
		return 0, err
	}
	wAlpha, err := w.Mem.World(ctx, "alpha")
	if err != nil {
		return 0, err
	}
	bundle, ok := cfg.PresetsOf(wAlpha.NarratorMode)
	if !ok {
		return 0, fmt.Errorf("PresetsOf(%s): missing", wAlpha.NarratorMode)
	}
	gs := story.SettingsOf(wAlpha, bundle)
	gs.OptionsAlwaysOn = optionsAlwaysOn
	return games.New(w.Mem, w.Clock, nil, nil).Create(ctx, games.CreateRequest{
		WorldKey: "alpha", PersonaKey: "hero-alpha",
		DisplayName: displayName,
		Settings:    &gs,
	})
}

func (w *World) jobStore() jobspec.Store {
	if w.Real != nil {
		return w.Real
	}
	return w.Store
}

func (w *World) failStore(op Op, opts ...FaultOpt) *Fault {
	if w.Real != nil {
		return w.Real.Fail(op, opts...)
	}
	return w.Store.Fail(op, opts...)
}

func (w *World) build() jobspec.Engine {
	w.Ledger = revision.New(nil)
	mem := w.storyMem
	if mem == nil {
		mem = w.Memory
	}
	return w.ctor(jobspec.Deps{
		Store:       w.jobStore(),
		Model:       w.Model,
		Clock:       w.Clock,
		StoryMemory: mem,
		Ledger:      w.Ledger,
		Observer:    w.box,
	})
}

// Restart ends the Engine and builds a new one over the same Store, as a new server process does.
// Call it when no Job runs.
func (w *World) Restart() {
	w.Eng.Close()
	w.Settle()
	w.Eng = w.build()
	if w.Eng == nil {
		w.T.Fatalf("the constructor answered nil")
	}
}

func (w *World) A() jobspec.GameID { return w.Games[0] }

func (w *World) B() jobspec.GameID { return w.Games[1] }

func (w *World) PageGame() jobspec.GameID {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pageGame
}

// Settle waits until no goroutine of the engine can go on: every one waits on a held model
// call, a Clock wait, or nothing. The effects of the requests so far are then all visible.
func (w *World) Settle() { synctest.Wait() }

func (w *World) Load() {
	w.T.Helper()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Rec.Harness(jobspec.ActPageLoad, fieldsOf())
	active, ok, _ := w.jobStore().Initial(context.Background())
	if !ok {
		w.pageGame, w.pageStale = 0, true
		return
	}
	w.pageGame, w.pageStale = active, false
}

func (w *World) ref() jobspec.GameRef {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pageStale {
		return jobspec.GameRef{Kind: jobspec.NamesNoGame}
	}
	return jobspec.GameRef{Kind: jobspec.NamesGame, Game: w.pageGame}
}

func (w *World) Ref() jobspec.GameRef { return w.ref() }

func (w *World) Last() jobspec.MessageID {
	if w.Mem != nil {
		msgs, err := w.Mem.Story(context.Background(), w.PageGame())
		if err != nil || len(msgs) == 0 {
			return 0
		}
		return msgs[len(msgs)-1].ID
	}
	snap := w.Store.Peek(w.PageGame())
	if snap == nil {
		return 0
	}
	return snap.Last().ID
}

func (w *World) typing(text string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pageStale {
		return
	}
	if w.Mem != nil {
		if _, err := w.Mem.Game(context.Background(), w.pageGame); err != nil {
			return
		}
	} else if w.Store.Peek(w.pageGame) == nil {
		return
	}
	w.box.typed(w.pageGame, text)
	w.Rec.Harness(jobspec.ActTyping, fieldsOf(jobspec.FieldGame, w.pageGame.String()))
}

func (w *World) Send(a jobspec.Action) jobspec.Reply {
	w.T.Helper()
	if a.Kind != jobspec.Continue {
		w.typing(boxText(a))
	}
	return w.Eng.Send(context.Background(), w.ref(), a)
}

// An `/options` or `/impersonate` Action is the command word, so the box is not empty (R28; the model sends a Continue only from an empty box).
func boxText(a jobspec.Action) string {
	switch a.Kind {
	case jobspec.Options:
		return "/options"
	case jobspec.Impersonate:
		return "/impersonate"
	case jobspec.Guide:
		return "/guide " + a.Text
	case jobspec.Typed, jobspec.Continue:
	}
	return a.Text
}

func (w *World) Typed(text string) jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Typed, Text: text})
}

func (w *World) Continue() jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Continue})
}

func (w *World) Guide(text string) jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Guide, Text: text})
}

func (w *World) Impersonate() jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Impersonate})
}

func (w *World) Options() jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Options})
}

func (w *World) Retry() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Retry(context.Background(), w.ref(), w.Last())
}

func (w *World) Retrigger() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Retrigger(context.Background(), w.ref(), w.Last())
}

func (w *World) Rewrite(request string) jobspec.Reply {
	w.T.Helper()
	return w.Eng.Rewrite(context.Background(), w.ref(), w.Last(), request)
}

func (w *World) AnotherDraft() jobspec.Reply {
	w.T.Helper()
	return w.Eng.AnotherDraft(context.Background(), w.ref(), w.Last())
}

func (w *World) DraftShow(d jobspec.DraftID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.DraftShow(context.Background(), w.ref(), w.Last(), d)
}

func (w *World) DraftUse(d jobspec.DraftID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.DraftUse(context.Background(), w.ref(), w.Last(), d)
}

func (w *World) RemoveRequest(id jobspec.RequestID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.RemoveChatRequest(context.Background(), w.ref(), w.Last(), id)
}

func (w *World) Edit(m jobspec.MessageID, text string) jobspec.Reply {
	w.T.Helper()
	return w.Eng.Edit(context.Background(), w.ref(), m, text)
}

func (w *World) Delete() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Delete(context.Background(), w.ref(), w.Last())
}

func (w *World) SwitchSwipe(n int) jobspec.Reply {
	w.T.Helper()
	return w.Eng.SwitchSwipe(context.Background(), w.ref(), w.Last(), n)
}

func (w *World) ChangeRoom(room jobspec.RoomID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.ChangeRoom(context.Background(), w.ref(), w.Last(), rules.RoomChoice{ExistingRoomID: room})
}

func (w *World) Save(displayName string, optionsAfterNarration bool) jobspec.Reply {
	w.T.Helper()
	chosen := story.GameSettings{OptionsAlwaysOn: optionsAfterNarration}
	if w.Mem != nil {
		if g, err := w.Mem.Game(context.Background(), w.PageGame()); err == nil {
			chosen = g.Settings
			chosen.OptionsAlwaysOn = optionsAfterNarration
		}
	}
	return w.Eng.SaveGameSettings(context.Background(), w.PageGame(), displayName, chosen)
}

func (w *World) Autoplay(cycles *int) jobspec.Reply {
	w.T.Helper()
	return w.Eng.StartAutoplay(context.Background(), w.ref(), cycles)
}

func (w *World) Stop() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Stop(context.Background(), w.ref())
}

// The page is stale until its next Load.
func (w *World) Reset() jobspec.Reply {
	w.T.Helper()
	r, _ := w.Eng.Reset(context.Background(), w.ref())
	if r.Refusal == nil {
		w.mu.Lock()
		w.pageStale = true
		w.mu.Unlock()
	}
	return r
}

// This page goes on showing its Game.
func (w *World) SwitchGame(g jobspec.GameID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.SwitchGame(context.Background(), g)
}

func (w *World) RemoveGame(g jobspec.GameID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.RemoveGame(context.Background(), w.ref(), g)
}

// Finish ends the Engine: it calls Close, and answers the model calls that still wait when Close
// does not come back. Call it when the scenario is done and its log is taken.
func (w *World) Finish() {
	if w.closed {
		return
	}
	w.closed = true
	if w.Mem != nil {
		defer func() { _ = w.Mem.Close() }()
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Eng.Close()
	}()
	for range 50 {
		synctest.Wait()
		select {
		case <-done:
			return
		default:
		}
		for _, h := range w.Model.Pending("") {
			h.Default()
		}
		w.Clock.Advance(1 << 40)
	}
	w.T.Errorf("Close did not come back after the held model calls were answered")
}

func fieldsOf(kv ...any) map[string]any {
	out := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		out[fmt.Sprint(kv[i])] = kv[i+1]
	}
	return out
}

func (w *World) Kill() {
	if w.Real != nil {
		w.Real.Kill()
	}
	if w.Store != nil {
		w.Store.Kill()
	}
	w.Model.Kill()
	w.Clock.Kill()
	w.Rec.Kill()
}
