package scenarios_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type callHold struct {
	started      chan struct{}
	release      chan struct{}
	once         sync.Once
	releaseOnce  sync.Once
	ignoreCancel bool
}

func newHold() *callHold {
	return &callHold{started: make(chan struct{}), release: make(chan struct{})}
}

func (h *callHold) closeRelease() {
	h.releaseOnce.Do(func() { close(h.release) })
}

func (h *callHold) wait(ctx context.Context) {
	h.once.Do(func() { close(h.started) })
	if h.ignoreCancel {
		<-h.release
		return
	}
	select {
	case <-h.release:
	case <-ctx.Done():
	}
}

type stepObserver struct {
	mu      sync.Mutex
	changed chan struct{}
	steps   []string
	late    int
}

func newStepObserver() *stepObserver { return &stepObserver{changed: make(chan struct{})} }

func (o *stepObserver) Step(action string, _ observe.Fields) {
	o.mu.Lock()
	o.steps = append(o.steps, action)
	if action == jobspec.ActLateAnswer {
		o.late++
	}
	close(o.changed)
	o.changed = make(chan struct{})
	o.mu.Unlock()
}

func (o *stepObserver) waitOne(action string) {
	for {
		o.mu.Lock()
		ch := o.changed
		count := 0
		for _, s := range o.steps {
			if s == action {
				count++
			}
		}
		o.mu.Unlock()
		if count >= 1 {
			return
		}
		<-ch
	}
}

func (o *stepObserver) waitIdle(ctx context.Context, eng jobspec.Engine, game jobspec.GameID) {
	for {
		o.mu.Lock()
		ch := o.changed
		o.mu.Unlock()
		if !eng.Status(ctx, game).Busy {
			return
		}
		<-ch
	}
}

type scriptedJobModel struct {
	base jobspec.Model

	mu          sync.Mutex
	holds       map[jobspec.Role][]*callHold
	narrReplies []struct {
		text string
		err  error
	}
	quantReplies []struct {
		res jobspec.QuantifierResult
		err error
	}
	triggerReplies []*jobspec.Fired
	draftReplies   []string
	optionsReplies [][]string
}

func (m *scriptedJobModel) hold(role jobspec.Role) *callHold {
	h := newHold()
	m.mu.Lock()
	if m.holds == nil {
		m.holds = map[jobspec.Role][]*callHold{}
	}
	m.holds[role] = append(m.holds[role], h)
	m.mu.Unlock()
	return h
}

func (m *scriptedJobModel) holdLate(role jobspec.Role) *callHold {
	h := newHold()
	h.ignoreCancel = true
	m.mu.Lock()
	if m.holds == nil {
		m.holds = map[jobspec.Role][]*callHold{}
	}
	m.holds[role] = append(m.holds[role], h)
	m.mu.Unlock()
	return h
}

func (m *scriptedJobModel) popHold(role jobspec.Role) *callHold {
	m.mu.Lock()
	defer m.mu.Unlock()
	q := m.holds[role]
	if len(q) == 0 {
		return nil
	}
	h := q[0]
	m.holds[role] = q[1:]
	return h
}

func (m *scriptedJobModel) Narrator(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	ignoreCancel := false
	if h := m.popHold(jobspec.RoleNarrator); h != nil {
		h.wait(ctx)
		ignoreCancel = h.ignoreCancel
	}
	if !ignoreCancel && ctx.Err() != nil {
		return jobspec.NarratorResult{}, ctx.Err()
	}
	m.mu.Lock()
	has := len(m.narrReplies) > 0
	var text string
	var err error
	if has {
		r := m.narrReplies[0]
		m.narrReplies = m.narrReplies[1:]
		text, err = r.text, r.err
	}
	m.mu.Unlock()
	if has {
		return jobspec.NarratorResult{Text: text}, err
	}
	return m.base.Narrator(ctx, call)
}

func (m *scriptedJobModel) Quantifier(ctx context.Context, call jobspec.Call) (jobspec.QuantifierResult, error) {
	ignoreCancel := false
	if h := m.popHold(jobspec.RoleQuantifier); h != nil {
		h.wait(ctx)
		ignoreCancel = h.ignoreCancel
	}
	if !ignoreCancel && ctx.Err() != nil {
		return jobspec.QuantifierResult{}, ctx.Err()
	}
	m.mu.Lock()
	has := len(m.quantReplies) > 0
	var res jobspec.QuantifierResult
	var err error
	if has {
		r := m.quantReplies[0]
		m.quantReplies = m.quantReplies[1:]
		res, err = r.res, r.err
	}
	m.mu.Unlock()
	if has {
		return res, err
	}
	return m.base.Quantifier(ctx, call)
}

func (m *scriptedJobModel) ObjectiveCheck(ctx context.Context, call jobspec.Call) (jobspec.ObjectiveCheckResult, error) {
	if h := m.popHold(jobspec.RoleObjectiveCheck); h != nil {
		h.wait(ctx)
	}
	if ctx.Err() != nil {
		return jobspec.ObjectiveCheckResult{}, ctx.Err()
	}
	return m.base.ObjectiveCheck(ctx, call)
}

func (m *scriptedJobModel) Draft(ctx context.Context, _ jobspec.Call) (jobspec.NarratorResult, error) {
	if h := m.popHold(jobspec.RoleNarrator); h != nil {
		h.wait(ctx)
	}
	if ctx.Err() != nil {
		return jobspec.NarratorResult{}, ctx.Err()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.draftReplies) > 0 {
		out := m.draftReplies[0]
		m.draftReplies = m.draftReplies[1:]
		return jobspec.NarratorResult{Text: out}, nil
	}
	return jobspec.NarratorResult{Text: "A revised draft."}, nil
}

func (m *scriptedJobModel) Options(ctx context.Context, call jobspec.Call) (jobspec.OptionsResult, error) {
	ignoreCancel := false
	if h := m.popHold(jobspec.RoleOptions); h != nil {
		h.wait(ctx)
		ignoreCancel = h.ignoreCancel
	}
	if !ignoreCancel && ctx.Err() != nil {
		return jobspec.OptionsResult{}, ctx.Err()
	}
	m.mu.Lock()
	has := len(m.optionsReplies) > 0
	var out []string
	if has {
		out = m.optionsReplies[0]
		m.optionsReplies = m.optionsReplies[1:]
	}
	m.mu.Unlock()
	if has {
		return jobspec.OptionsResult{Items: out}, nil
	}
	return m.base.Options(ctx, call)
}

func (m *scriptedJobModel) Trigger(ctx context.Context, call jobspec.Call) (jobspec.TriggerResult, error) {
	if h := m.popHold(jobspec.RoleTrigger); h != nil {
		h.wait(ctx)
	}
	if ctx.Err() != nil {
		return jobspec.TriggerResult{}, ctx.Err()
	}
	m.mu.Lock()
	has := len(m.triggerReplies) > 0
	var out *jobspec.Fired
	if has {
		out = m.triggerReplies[0]
		m.triggerReplies = m.triggerReplies[1:]
	}
	m.mu.Unlock()
	if has {
		return jobspec.TriggerResult{Fired: out}, nil
	}
	return m.base.Trigger(ctx, call)
}

func (m *scriptedJobModel) MemoryWriter(ctx context.Context, _ jobspec.Call) (jobspec.MemoryWriteResult, error) {
	if h := m.popHold(jobspec.RoleStoryMemory); h != nil {
		h.wait(ctx)
	}
	if ctx.Err() != nil {
		return jobspec.MemoryWriteResult{}, ctx.Err()
	}
	return jobspec.MemoryWriteResult{}, nil
}

type scriptedMemory struct {
	mu         sync.Mutex
	cutDue     bool
	waDue      bool
	wroteCut   int
	wroteAhead int
}

func (s *scriptedMemory) WriteAheadDue(_ context.Context, _ jobspec.GameID, st jobspec.Story, _ int, _ int, _ jobspec.Settings) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.waDue && len(st) > 0, nil
}

func (s *scriptedMemory) Cut(_ context.Context, _ jobspec.Call, st jobspec.Story) (jobspec.MemoryPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.cutDue || len(st) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	s.cutDue = false
	s.wroteCut++
	return jobspec.MemoryPlan{Due: true, Messages: []jobspec.MessageID{st[0].ID}, Text: "Memory of opening."}, nil
}

func (s *scriptedMemory) WriteAhead(_ context.Context, _ jobspec.Call, st jobspec.Story) (jobspec.MemoryPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.waDue || len(st) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	s.waDue = false
	s.wroteAhead++
	return jobspec.MemoryPlan{Due: true, Messages: []jobspec.MessageID{st[0].ID}, Text: "Write-ahead memory."}, nil
}

type dashRig struct {
	t       *testing.T
	handler http.Handler
	store   ports.Store
	games   *games.Service
	engine  jobspec.Engine
	mock    *mock.Model
	model   *scriptedJobModel
	memory  *scriptedMemory
	obs     *stepObserver
	game    ident.GameID
	jid     jobspec.GameID
}

func newDashRig(t *testing.T, opts ...func(*ports.Shipped)) *dashRig {
	t.Helper()
	shipped := harness.SampleShipped()
	for _, fn := range opts {
		fn(&shipped)
	}
	clock := harness.NewClock()
	ledger := revision.New(nil)
	store, err := memstore.Open(ports.Options{
		Shipped:       shipped,
		OnCommit:      ledger.BumpData,
		OnStoryCommit: ledger.BumpStory,
		Clock:         clock.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	mdl := mock.New()
	var sModel *scriptedJobModel
	sMem := &scriptedMemory{}
	obs := newStepObserver()
	wired, err := wiring.Wire(store, wiring.Deps{
		Ledger:      ledger,
		Clock:       clock,
		Models:      func(settings.Connection) (ports.Model, error) { return mdl, nil },
		Observer:    obs,
		StoryMemory: sMem,
		WrapJobModel: func(base jobspec.Model) jobspec.Model {
			sModel = &scriptedJobModel{base: base}
			return sModel
		},
		Assets:   fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		DataDirs: []string{t.TempDir()},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(wired.Engine.Close)
	gid, err := wired.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	return &dashRig{
		t: t, handler: wired.Handler, store: store, games: wired.Games, engine: wired.Engine,
		mock: mdl, model: sModel, memory: sMem, obs: obs,
		game: gid, jid: gid,
	}
}

func (r *dashRig) get(path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

func (r *dashRig) screen(parts string) string {
	r.t.Helper()
	rec := r.get("/screen?parts=" + parts)
	if rec.Code != 200 {
		r.t.Fatalf("GET /screen?parts=%s = %d: %s", parts, rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func (r *dashRig) post(path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

func (r *dashRig) act(command string) {
	r.t.Helper()
	rec := r.post("/action", url.Values{"command": {command}})
	if rec.Code != 200 {
		r.t.Fatalf("POST /action %q = %d: %s", command, rec.Code, rec.Body)
	}
}

func (r *dashRig) stop() {
	r.t.Helper()
	rec := r.post("/status/reset-busy", nil)
	if rec.Code != 200 || rec.Body.String() != "reset" {
		r.t.Fatalf("stop = %d %q", rec.Code, rec.Body)
	}
}

func (r *dashRig) story() []story.Message {
	r.t.Helper()
	msgs, err := r.store.Story(context.Background(), r.game)
	if err != nil {
		r.t.Fatal(err)
	}
	return msgs
}

func (r *dashRig) enableOptionsAlwaysOn() {
	r.t.Helper()
	err := r.store.Update(context.Background(), r.game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.OptionsAlwaysOn = true
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	})
	if err != nil {
		r.t.Fatal(err)
	}
}
