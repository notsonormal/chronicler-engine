package jobsteps_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type scriptedPortsModel struct {
	inner *mock.Model

	mu      sync.Mutex
	errBy   map[string]error
	gate    <-chan struct{}
	started chan struct{}
}

func newScriptedPortsModel() *scriptedPortsModel {
	return &scriptedPortsModel{
		inner: mock.New(),
		errBy: map[string]error{},
	}
}

func (m *scriptedPortsModel) setErr(kind string, err error) {
	m.mu.Lock()
	if err == nil {
		delete(m.errBy, kind)
	} else {
		m.errBy[kind] = err
	}
	m.mu.Unlock()
}

func (m *scriptedPortsModel) armGate() (started <-chan struct{}, release func()) {
	gate := make(chan struct{})
	ch := make(chan struct{}, 1)
	m.mu.Lock()
	m.gate = gate
	m.started = ch
	m.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			m.mu.Lock()
			if m.gate == gate {
				m.gate = nil
				m.started = nil
			}
			m.mu.Unlock()
			close(gate)
		})
	}
}

func (m *scriptedPortsModel) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	kind := mock.KindOf(req)
	m.mu.Lock()
	err := m.errBy[kind]
	gate := m.gate
	started := m.started
	m.mu.Unlock()

	if kind == "narration" && gate != nil {
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-gate:
		case <-ctx.Done():
			return ports.ModelReply{}, ctx.Err()
		}
	}
	if err != nil {
		return ports.ModelReply{}, err
	}
	return m.inner.Complete(ctx, req)
}

type concurrencyGuardModel struct {
	inner jobspec.Model

	mu     sync.Mutex
	cond   *sync.Cond
	active map[jobspec.GameID]int
	// quantifying and checking count those calls among active: one of each may run together.
	quantifying map[jobspec.GameID]int
	checking    map[jobspec.GameID]int
	violation   string
}

func newConcurrencyGuardModel(inner jobspec.Model) *concurrencyGuardModel {
	m := &concurrencyGuardModel{
		inner: inner, active: map[jobspec.GameID]int{},
		quantifying: map[jobspec.GameID]int{}, checking: map[jobspec.GameID]int{},
	}
	m.cond = sync.NewCond(&m.mu)
	return m
}

func (m *concurrencyGuardModel) enter(game jobspec.GameID, kind map[jobspec.GameID]int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.active[game]++
	if kind != nil {
		kind[game]++
	}
	if m.active[game]-min(m.quantifying[game], m.checking[game], 1) > 1 && m.violation == "" {
		m.violation = "two model calls ran concurrently for game " + game.String()
	}
}

func (m *concurrencyGuardModel) leave(game jobspec.GameID, kind map[jobspec.GameID]int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.active[game]--
	if kind != nil {
		kind[game]--
	}
	if m.active[game] == 0 {
		delete(m.active, game)
		m.cond.Broadcast()
	}
}

func (m *concurrencyGuardModel) waitIdle(game jobspec.GameID) {
	m.mu.Lock()
	for m.active[game] > 0 {
		m.cond.Wait()
	}
	m.mu.Unlock()
}

func (m *concurrencyGuardModel) err() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.violation
}

func (m *concurrencyGuardModel) Narrator(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	m.enter(call.Game, nil)
	defer m.leave(call.Game, nil)
	return m.inner.Narrator(ctx, call)
}

func (m *concurrencyGuardModel) Draft(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	m.enter(call.Game, nil)
	defer m.leave(call.Game, nil)
	return m.inner.Draft(ctx, call)
}

func (m *concurrencyGuardModel) Quantifier(ctx context.Context, call jobspec.Call) (jobspec.QuantifierResult, error) {
	m.enter(call.Game, m.quantifying)
	defer m.leave(call.Game, m.quantifying)
	return m.inner.Quantifier(ctx, call)
}

func (m *concurrencyGuardModel) ObjectiveCheck(ctx context.Context, call jobspec.Call) (jobspec.ObjectiveCheckResult, error) {
	m.enter(call.Game, m.checking)
	defer m.leave(call.Game, m.checking)
	return m.inner.ObjectiveCheck(ctx, call)
}

func (m *concurrencyGuardModel) Options(ctx context.Context, call jobspec.Call) (jobspec.OptionsResult, error) {
	m.enter(call.Game, nil)
	defer m.leave(call.Game, nil)
	return m.inner.Options(ctx, call)
}

func (m *concurrencyGuardModel) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	m.enter(call.Game, nil)
	defer m.leave(call.Game, nil)
	return m.inner.MemoryWriter(ctx, call)
}

type stepNotifier struct {
	mu sync.Mutex
	ch chan struct{}
}

func newStepNotifier() *stepNotifier { return &stepNotifier{ch: make(chan struct{})} }

func (n *stepNotifier) Step(string, observe.Fields) {
	n.mu.Lock()
	close(n.ch)
	n.ch = make(chan struct{})
	n.mu.Unlock()
}

func (n *stepNotifier) waitCh() <-chan struct{} {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.ch
}

type autoplayEnv struct {
	store    ports.Store
	model    *scriptedPortsModel
	guard    *concurrencyGuardModel
	pause    *jobsuite.AutoplayPause
	obs      *stepNotifier
	eng      jobspec.Engine
	g1, g2   ident.GameID
	spareSeq int
}

func newAutoplayEnv(rt fataler, optsOn bool) *autoplayEnv {
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Scenarios[0].StartingRoomID = "yard"
	shipped.DefaultSettings.Connections = []settings.Connection{{
		ID: "conn-main", Name: "Main", Provider: settings.ProviderMock, Model: "mock-1",
		MaxContextTokens: 16384, MaxHistoryTokens: 8192,
	}}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{
		Narration: "conn-main", Impersonate: "conn-main", Quantifier: "conn-main", Options: "conn-main",
	}
	shipped.DefaultSettings.Agents = []settings.Agent{
		{Name: "quantifier", AgentType: "quantifier", Enabled: true},
		{Name: "options", AgentType: "options", Enabled: optsOn},
	}
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	if err != nil {
		rt.Fatal(err)
	}
	ctx := context.Background()
	gs := storetest.SampleGameSettings()
	// The model counts no event Narration, and the World of the fixtures has one that can come.
	gs.Events = story.EventsManual
	gs.OptionsAlwaysOn = optsOn
	g1, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "ap-g1", DisplayName: "AP G1", Settings: gs,
	})
	if err != nil {
		rt.Fatal(err)
	}
	g2, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "ap-g2", DisplayName: "AP G2", Settings: gs,
	})
	if err != nil {
		rt.Fatal(err)
	}
	if err := st.SetInitialGame(ctx, g1); err != nil {
		rt.Fatal(err)
	}
	m := newScriptedPortsModel()
	b := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clock, func(string) string { return "" }, nil)
	guard := newConcurrencyGuardModel(b.Model())
	pause := &jobsuite.AutoplayPause{}
	obs := newStepNotifier()
	eng := jobs.New(jobspec.Deps{HoldRun: pause.HoldRun, Store: b.Store(), Model: guard, Clock: clock, Observer: obs})
	return &autoplayEnv{store: st, model: m, guard: guard, pause: pause, obs: obs, eng: eng, g1: g1, g2: g2}
}

func (e *autoplayEnv) ensureOtherGame(rt fataler, active ident.GameID, optsOn bool) ident.GameID {
	ctx := context.Background()
	other := e.g2
	if active == e.g2 {
		other = e.g1
	}
	if _, err := e.store.Game(ctx, other); err == nil {
		return other
	}
	gs := storetest.SampleGameSettings()
	// The model counts no event Narration, and the World of the fixtures has one that can come.
	gs.Events = story.EventsManual
	gs.OptionsAlwaysOn = optsOn
	e.spareSeq++
	recreated, err := e.store.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: fmt.Sprintf("ap-spare-%d", e.spareSeq), DisplayName: "AP Spare", Settings: gs,
	})
	if err != nil {
		rt.Fatal(err)
	}
	if err := e.store.SetInitialGame(ctx, active); err != nil {
		rt.Fatal(err)
	}
	if active == e.g2 {
		e.g1 = recreated
	} else {
		e.g2 = recreated
	}
	return recreated
}

func (e *autoplayEnv) waitIdle(gid ident.GameID) {
	ctx := context.Background()
	jid := gid
	for {
		ch := e.obs.waitCh()
		if !e.eng.Status(ctx, jid).Busy {
			e.guard.waitIdle(jid)
			return
		}
		<-ch
	}
}

func countCycleEndings(msgs []story.Message) int {
	n := 0
	for _, m := range msgs {
		if m.Kind == story.MessageNarration || m.Kind == story.MessageEventNarration {
			n++
		}
	}
	return n
}

func TestRapidAutoplayLifecycle(t *testing.T) {
	t.Parallel()
	gate.FullRapid(t)
	var totalSteps int
	rapid.Check(t, func(rt *rapid.T) {
		optsOn := rapid.Bool().Draw(rt, "optsOn")
		env := newAutoplayEnv(rt, optsOn)
		defer func() {
			env.eng.Close()
			_ = env.store.Close()
		}()
		ctx := context.Background()
		steps := rapid.IntRange(4, 10).Draw(rt, "steps")
		active := env.g1
		for range steps {
			activeJID := active
			ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: activeJID}
			op := rapid.SampledFrom([]string{
				"complete", "stop_paused", "stop_live", "narrator_fail",
				"quant_and_opts_fail", "reset", "switch_and_delete", "concurrent_runs",
			}).Draw(rt, "op")

			beforeMsgs, err := env.store.Story(ctx, active)
			if err != nil {
				rt.Fatal(err)
			}
			beforeCycles := countCycleEndings(beforeMsgs)
			budget := rapid.IntRange(1, 3).Draw(rt, "budget")

			switch op {
			case "complete":
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					rt.Fatalf("StartAutoplay refused: %+v", r.Refusal)
				}
				env.waitIdle(active)
				afterMsgs, err := env.store.Story(ctx, active)
				if err != nil {
					rt.Fatal(err)
				}
				added := countCycleEndings(afterMsgs) - beforeCycles
				if added != budget {
					rt.Fatalf("run cycle endings = %d, want exact budget %d", added, budget)
				}
				if st := env.eng.Status(ctx, activeJID); st.Busy || st.State != jobspec.StatusIdle {
					rt.Fatalf("after clean completion status = %+v, want idle with no failure line", st)
				}

			case "stop_paused":
				h := env.pause.Hold(activeJID)
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					h.Release()
					rt.Fatalf("StartAutoplay refused: %+v", r.Refusal)
				}
				h.WaitPaused()
				if r := env.eng.Send(ctx, ref, jobspec.Action{Kind: jobspec.Typed, Text: "blocked"}); r.Refusal == nil || r.Refusal.Status != 409 {
					h.Release()
					rt.Fatalf("Action while paused = %+v, want 409", r.Refusal)
				}
				if r := env.eng.Stop(ctx, ref); r.Refusal != nil {
					h.Release()
					rt.Fatalf("Stop while paused refused: %+v", r.Refusal)
				}
				h.Release()
				env.waitIdle(active)
				if st := env.eng.Status(ctx, activeJID); st.Busy || st.State != jobspec.StatusIdle {
					rt.Fatalf("after stop_paused status = %+v, want idle", st)
				}

			case "stop_live":
				started, release := env.model.armGate()
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					release()
					rt.Fatalf("StartAutoplay refused: %+v", r.Refusal)
				}
				<-started
				if r := env.eng.Stop(ctx, ref); r.Refusal != nil {
					release()
					rt.Fatalf("Stop while live refused: %+v", r.Refusal)
				}
				release()
				env.waitIdle(active)
				if st := env.eng.Status(ctx, activeJID); st.Busy || st.State != jobspec.StatusIdle {
					rt.Fatalf("after stop_live status = %+v, want idle", st)
				}

			case "narrator_fail":
				env.model.setErr("narration", errors.New("boom"))
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					env.model.setErr("narration", nil)
					rt.Fatalf("StartAutoplay refused: %+v", r.Refusal)
				}
				env.waitIdle(active)
				env.model.setErr("narration", nil)
				if st := env.eng.Status(ctx, activeJID); st.Busy || st.State != jobspec.StatusFailed {
					rt.Fatalf("after narrator_fail status = %+v, want failed and not busy", st)
				}

			case "quant_and_opts_fail":
				env.model.setErr("quantifier", errors.New("quant fail"))
				if optsOn {
					env.model.setErr("options", errors.New("opts fail"))
				}
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					env.model.setErr("quantifier", nil)
					env.model.setErr("options", nil)
					rt.Fatalf("StartAutoplay refused: %+v", r.Refusal)
				}
				env.waitIdle(active)
				env.model.setErr("quantifier", nil)
				env.model.setErr("options", nil)
				afterMsgs, err := env.store.Story(ctx, active)
				if err != nil {
					rt.Fatal(err)
				}
				if added := countCycleEndings(afterMsgs) - beforeCycles; added != budget {
					rt.Fatalf("quant_and_opts_fail cycle endings = %d, want exact budget %d", added, budget)
				}
				if st := env.eng.Status(ctx, activeJID); st.Busy || st.State != jobspec.StatusIdle {
					rt.Fatalf("after quant_and_opts_fail status = %+v, want idle", st)
				}

			case "reset":
				started, release := env.model.armGate()
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					release()
					rt.Fatalf("StartAutoplay refused: %+v", r.Refusal)
				}
				<-started
				res, newGID := env.eng.Reset(ctx, ref)
				release()
				if res.Refusal != nil {
					rt.Fatalf("Reset refused: %+v", res.Refusal)
				}
				active = newGID
				env.guard.waitIdle(activeJID)
				env.waitIdle(active)
				if st := env.eng.Status(ctx, newGID); st.Busy || st.State != jobspec.StatusIdle {
					rt.Fatalf("after reset status = %+v, want idle", st)
				}

			case "switch_and_delete":
				other := env.ensureOtherGame(rt, active, optsOn)
				started, release := env.model.armGate()
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					release()
					rt.Fatalf("StartAutoplay refused: %+v", r.Refusal)
				}
				<-started
				if r := env.eng.SwitchGame(ctx, other); r.Refusal != nil {
					release()
					rt.Fatalf("SwitchGame refused: %+v", r.Refusal)
				}
				if st := env.eng.Status(ctx, other); st.Busy {
					release()
					rt.Fatalf("Autoplay on %d leaked busy state to active Game %d", active, other)
				}
				if r := env.eng.RemoveGame(ctx, jobspec.GameRef{Kind: jobspec.NamesGame, Game: other}, activeJID); r.Refusal != nil {
					release()
					rt.Fatalf("RemoveGame refused: %+v", r.Refusal)
				}
				release()
				env.waitIdle(active)
				if st := env.eng.Status(ctx, activeJID); st.Busy || st.State == jobspec.StatusAutoplay {
					rt.Fatalf("deleted Game retained run hold: %+v", st)
				}
				active = other

			case "concurrent_runs":
				other := env.ensureOtherGame(rt, active, optsOn)
				otherJID := other
				otherRef := jobspec.GameRef{Kind: jobspec.NamesGame, Game: otherJID}
				otherBeforeMsgs, err := env.store.Story(ctx, other)
				if err != nil {
					rt.Fatal(err)
				}
				otherBeforeCycles := countCycleEndings(otherBeforeMsgs)
				budgetOther := rapid.IntRange(1, 3).Draw(rt, "budgetOther")

				h1 := env.pause.Hold(activeJID)
				if r := env.eng.StartAutoplay(ctx, ref, &budget); r.Refusal != nil {
					h1.Release()
					rt.Fatalf("StartAutoplay(active) refused: %+v", r.Refusal)
				}
				h1.WaitPaused()
				if r := env.eng.SwitchGame(ctx, otherJID); r.Refusal != nil {
					h1.Release()
					env.waitIdle(active)
					rt.Fatalf("SwitchGame(other) refused: %+v", r.Refusal)
				}
				h2 := env.pause.Hold(otherJID)
				if r := env.eng.StartAutoplay(ctx, otherRef, &budgetOther); r.Refusal != nil {
					h1.Release()
					h2.Release()
					env.waitIdle(active)
					rt.Fatalf("StartAutoplay(other) refused: %+v", r.Refusal)
				}
				h2.WaitPaused()
				if r := env.eng.SwitchGame(ctx, activeJID); r.Refusal != nil {
					h1.Release()
					h2.Release()
					env.waitIdle(active)
					env.waitIdle(other)
					rt.Fatalf("SwitchGame(active) refused: %+v", r.Refusal)
				}
				if st := env.eng.Status(ctx, activeJID); st.State != jobspec.StatusAutoplay {
					h1.Release()
					h2.Release()
					env.waitIdle(active)
					env.waitIdle(other)
					rt.Fatalf("active status during concurrent Autoplay = %+v, want autoplay", st)
				}
				if st := env.eng.Status(ctx, otherJID); st.State != jobspec.StatusAutoplay {
					h1.Release()
					h2.Release()
					env.waitIdle(active)
					env.waitIdle(other)
					rt.Fatalf("other status during concurrent Autoplay = %+v, want autoplay", st)
				}
				h1.Release()
				h2.Release()
				env.waitIdle(active)
				env.waitIdle(other)

				afterActive, err := env.store.Story(ctx, active)
				if err != nil {
					rt.Fatal(err)
				}
				if added := countCycleEndings(afterActive) - beforeCycles; added != budget {
					rt.Fatalf("concurrent active cycle endings = %d, want exact budget %d", added, budget)
				}
				afterOther, err := env.store.Story(ctx, other)
				if err != nil {
					rt.Fatal(err)
				}
				if added := countCycleEndings(afterOther) - otherBeforeCycles; added != budgetOther {
					rt.Fatalf("concurrent other cycle endings = %d, want exact budget %d", added, budgetOther)
				}
				if st := env.eng.Status(ctx, activeJID); st.Busy || st.State != jobspec.StatusIdle {
					rt.Fatalf("after concurrent_runs active status = %+v, want idle", st)
				}
				if st := env.eng.Status(ctx, otherJID); st.Busy || st.State != jobspec.StatusIdle {
					rt.Fatalf("after concurrent_runs other status = %+v, want idle", st)
				}
			}

			if viol := env.guard.err(); viol != "" {
				rt.Fatal(viol)
			}
			totalSteps++
		}
	})
	if totalSteps == 0 {
		t.Fatal("rapid autoplay lifecycle ran 0 steps")
	}
}
