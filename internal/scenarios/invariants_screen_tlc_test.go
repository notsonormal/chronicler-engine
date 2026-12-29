package scenarios_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type observedStore struct {
	ports.Store
	mu          sync.Mutex
	failCreate  error
	pauseMu     sync.Mutex
	storyPaused chan struct{}
	storyGo     chan struct{}
	ledger      *revision.Ledger
}

func (s *observedStore) armStoryPause() (paused <-chan struct{}, release func()) {
	p := make(chan struct{})
	g := make(chan struct{})
	s.pauseMu.Lock()
	s.storyPaused, s.storyGo = p, g
	s.pauseMu.Unlock()
	return p, func() { close(g) }
}

func (s *observedStore) CreateGame(ctx context.Context, ng story.NewGame) (ident.GameID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failCreate != nil {
		return 0, s.failCreate
	}
	id, err := s.Store.CreateGame(ctx, ng)
	if err == nil {
		s.ledger.Commit(observe.ActGameCreate, observe.Fields{
			observe.FieldGame:  id.String(),
			observe.FieldBumps: 1,
		})
	}
	return id, err
}

func (s *observedStore) Update(ctx context.Context, id ident.GameID, fn func(ports.GameTx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.Store.Update(ctx, id, fn)
	if err == nil {
		s.ledger.Commit(observe.ActCommitData, observe.Fields{
			observe.FieldGame:  id.String(),
			observe.FieldBumps: 1,
		})
	}
	return err
}

func (s *observedStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	s.pauseMu.Lock()
	paused, goCh := s.storyPaused, s.storyGo
	s.storyPaused, s.storyGo = nil, nil
	s.pauseMu.Unlock()
	if paused != nil {
		close(paused)
		<-goCh
	}
	return s.Store.Story(ctx, id)
}

type jobNotify struct {
	mu      sync.Mutex
	changed chan struct{}
	late    int
}

func newJobNotify() *jobNotify { return &jobNotify{changed: make(chan struct{})} }

func (n *jobNotify) Step(action string, _ observe.Fields) {
	n.mu.Lock()
	if action == jobspec.ActLateAnswer {
		n.late++
	}
	close(n.changed)
	n.changed = make(chan struct{})
	n.mu.Unlock()
}

func (n *jobNotify) waitIdle(ctx context.Context, eng jobspec.Engine, game jobspec.GameID) {
	for {
		n.mu.Lock()
		ch := n.changed
		n.mu.Unlock()
		if !eng.Status(ctx, game).Busy {
			return
		}
		<-ch
	}
}

func (n *jobNotify) waitLate(want int) {
	for {
		n.mu.Lock()
		ch, late := n.changed, n.late
		n.mu.Unlock()
		if late >= want {
			return
		}
		<-ch
	}
}

type rig struct {
	handler http.Handler
	ledger  *revision.Ledger
	store   *observedStore
	games   *games.Service
	engine  jobspec.Engine
	model   *mock.Model
	notify  *jobNotify
	log     *tlc.Log
	buf     *bytes.Buffer
}

func newRig(t *testing.T, buf *bytes.Buffer, withGame bool) *rig {
	t.Helper()
	log := tlc.NewLog(buf)
	ledger := revision.New(nil)
	raw, err := memstore.Open(ports.Options{
		Shipped: harness.SampleShipped(),
		Clock:   func() time.Time { return harness.Now },
	})
	if err != nil {
		t.Fatal(err)
	}
	store := &observedStore{Store: raw, ledger: ledger}
	svc := games.New(store, harness.NewClock(), nil, nil)
	if withGame {
		if _, err := svc.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
			t.Fatal(err)
		}
		log.Step(observe.ActStart, observe.Fields{
			observe.FieldGames:  []string{"1", "2"},
			observe.FieldActive: "1",
			observe.FieldExists: []bool{true, false},
			observe.FieldBusy:   []bool{false, false},
		})
	} else {
		log.Step(observe.ActStart, observe.Fields{
			observe.FieldGames:  []string{"1", "2"},
			observe.FieldActive: "",
			observe.FieldExists: []bool{false, false},
			observe.FieldBusy:   []bool{false, false},
		})
	}
	// The log starts at revision 0, after the first Game.
	ledger = revision.New(log)
	store.ledger = ledger
	mdl := mock.New()
	notify := newJobNotify()
	wired, err := wiring.Wire(store, wiring.Deps{
		Ledger:      ledger,
		Clock:       harness.NewClock(),
		Models:      func(settings.Connection) (ports.Model, error) { return mdl, nil },
		StoryMemory: harness.NoMemory{},
		Observer:    notify,
		Assets:      fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		DataDirs:    []string{t.TempDir()},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(wired.Engine.Close)
	return &rig{handler: wired.Handler, ledger: ledger, store: store, games: wired.Games, engine: wired.Engine, model: mdl, notify: notify, log: log, buf: buf}
}

func (r *rig) get(path string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

func (r *rig) post(path string, form url.Values, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

type fataler interface {
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

func changesRev(tb fataler, r *rig) uint32 {
	if h, ok := tb.(interface{ Helper() }); ok {
		h.Helper()
	}
	rec := r.get("/changes")
	if rec.Code != 200 {
		tb.Fatalf("GET /changes: %d %s", rec.Code, rec.Body)
	}
	var out struct {
		Revision uint32 `json:"revision"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		tb.Fatal(err)
	}
	return out.Revision
}

func createForm(tb fataler, r *rig, worldKey string) url.Values {
	if h, ok := tb.(interface{ Helper() }); ok {
		h.Helper()
	}
	ctx := context.Background()
	w, err := r.store.World(ctx, "tower")
	if err != nil {
		tb.Fatal(err)
	}
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		tb.Fatal(err)
	}
	bundle, _ := cfg.PresetsOf(w.NarratorMode)
	chosen := story.SettingsOf(w, bundle)
	return url.Values{
		"world_key":             {worldKey},
		"persona_key":           {"amy"},
		"narrator_mode":         {string(chosen.NarratorMode)},
		"narrative_perspective": {string(chosen.Perspective)},
		"narrative_tense":       {string(chosen.Tense)},
		"system_preset_id":      {string(chosen.Presets.System)},
		"quantifier_preset_id":  {string(chosen.Presets.Quantifier)},
		"impersonate_preset_id": {string(chosen.Presets.Impersonate)},
		"options_preset_id":     {string(chosen.Presets.Options)},
	}
}

func TestLiveScreenSyncTrace(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	r := newRig(t, &buf, true)

	// Initial reads leave revision at 0.
	if rev := changesRev(t, r); rev != 0 {
		t.Fatalf("initial rev = %d, want 0", rev)
	}
	if rec := r.get("/screen?parts=header,status-display"); rec.Code != 200 || rec.Header().Get(httpkit.GameAnswerHeader) != "1" {
		t.Fatalf("initial screen: %d %v", rec.Code, rec.Header())
	}
	if rec := r.get("/screen?parts=nonsense"); rec.Code != 400 {
		t.Fatalf("bad query status = %d, want 400", rec.Code)
	}

	// Stale X-Chronicler-Game refusals do not advance revision or mutate state.
	for _, call := range []func() *httptest.ResponseRecorder{
		func() *httptest.ResponseRecorder { return r.get("/debug/is_busy", httpkit.GameRequestHeader, "2") },
		func() *httptest.ResponseRecorder {
			return r.post("/action", url.Values{"command": {"look"}}, httpkit.GameRequestHeader, "2")
		},
		func() *httptest.ResponseRecorder {
			return r.post("/action", url.Values{"command": {"look"}}, httpkit.GameRequestHeader, " ")
		},
		func() *httptest.ResponseRecorder {
			return r.post("/status/reset-busy", nil, httpkit.GameRequestHeader, "2")
		},
	} {
		if rec := call(); rec.Code != 409 {
			t.Fatalf("stale request status = %d, want 409: %s", rec.Code, rec.Body)
		}
	}
	if rev := changesRev(t, r); rev != 0 {
		t.Fatalf("rev moved after stale refusals: %d", rev)
	}

	// Rejected dialog save leaves revision unchanged.
	if rec := r.post("/games", createForm(t, r, "missing")); rec.Code != 400 {
		t.Fatalf("invalid POST /games status = %d, want 400", rec.Code)
	}
	if rev := changesRev(t, r); rev != 0 {
		t.Fatalf("rev moved after rejected POST /games: %d", rev)
	}

	// Committed dialog save creates Game 2 and advances revision; GET /screen shows it.
	createRec := r.post("/games", createForm(t, r, "tower"))
	if createRec.Code != 200 {
		t.Fatalf("POST /games failed: %d %s", createRec.Code, createRec.Body)
	}
	afterCreate := changesRev(t, r)
	if afterCreate == 0 {
		t.Fatal("POST /games did not advance revision")
	}
	if rec := r.get("/screen?parts=header"); rec.Code != 200 || rec.Header().Get(httpkit.GameAnswerHeader) != "2" {
		t.Fatalf("screen after create: %d game=%q", rec.Code, rec.Header().Get(httpkit.GameAnswerHeader))
	}

	// Concurrent bump while GET /screen is paused after reading its stamp.
	paused, releasePause := r.store.armStoryPause()
	beforePause := r.ledger.Stamp()
	screenDone := make(chan *httptest.ResponseRecorder, 1)
	go func() { screenDone <- r.get("/screen?parts=story-log") }()
	<-paused
	r.ledger.Commit(observe.ActCommitData, observe.Fields{
		observe.FieldGame:  "2",
		observe.FieldBumps: 1,
	})
	releasePause()
	pausedRec := <-screenDone
	if got := pausedRec.Header().Get(httpkit.RevisionHeader); got != beforePause {
		t.Fatalf("paused screen stamp = %q, want earlier %q", got, beforePause)
	}

	// Busy start, busy refusal, and busy end via Job completion.
	gate1 := make(chan struct{})
	r.model.Queue("narration", mock.Reply{Text: "First reply.", Gate: gate1})
	if rec := r.post("/action", url.Values{"command": {"look"}}); rec.Code != 200 {
		t.Fatalf("POST /action failed: %d %s", rec.Code, rec.Body)
	}
	<-r.model.Started()
	revBusy := changesRev(t, r)
	if rec := r.post("/action", url.Values{"command": {"again"}}); rec.Code != 409 {
		t.Fatalf("busy POST /action status = %d, want 409", rec.Code)
	}
	if rev := changesRev(t, r); rev != revBusy {
		t.Fatalf("busy refusal changed rev: %d -> %d", revBusy, rev)
	}
	close(gate1)
	r.notify.waitIdle(context.Background(), r.engine, 2)
	if rev := changesRev(t, r); rev <= revBusy {
		t.Fatalf("busy end did not advance rev: %d -> %d", revBusy, rev)
	}

	// Busy start and Stop via POST /status/reset-busy.
	gate2, started2 := make(chan struct{}), make(chan struct{})
	r.model.Queue("narration", mock.Reply{Text: "Stopped reply.", Gate: gate2, Started: started2})
	if rec := r.post("/action", url.Values{"command": {"wait"}}); rec.Code != 200 {
		t.Fatalf("second POST /action failed: %d %s", rec.Code, rec.Body)
	}
	<-started2
	if rec := r.post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("Stop failed: %d %s", rec.Code, rec.Body)
	}
	close(gate2)
	r.notify.waitLate(1)

	// Run 2: no active Game, X-Game is empty, failed store write leaves rev at 0.
	r2 := newRig(t, &buf, false)
	if rec := r2.get("/screen?parts=header,status-display"); rec.Code != 200 || rec.Header().Get(httpkit.GameAnswerHeader) != "" {
		t.Fatalf("no-game screen: %d game=%q", rec.Code, rec.Header().Get(httpkit.GameAnswerHeader))
	}
	r2.store.failCreate = errors.New("disk full")
	if rec := r2.post("/games", createForm(t, r2, "tower")); rec.Code != 500 {
		t.Fatalf("failing POST /games status = %d, want 500", rec.Code)
	}
	if rev := changesRev(t, r2); rev != 0 {
		t.Fatalf("failing POST /games moved rev to %d", rev)
	}

	if err := r.log.Err(); err != nil {
		t.Fatal(err)
	}
	if err := r2.log.Err(); err != nil {
		t.Fatal(err)
	}
	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		if err := tlc.CheckLog("screen", "live", buf.Bytes()); err != nil {
			t.Fatal(err)
		}
	})
}
