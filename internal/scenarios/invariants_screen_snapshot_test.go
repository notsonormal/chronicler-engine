package scenarios_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type countingEngine struct {
	jobspec.Engine
	snapshots     atomic.Int64
	perPart       atomic.Int64
	mu            sync.Mutex
	afterSnapshot func()
}

func (e *countingEngine) setAfterSnapshot(fn func()) {
	e.mu.Lock()
	e.afterSnapshot = fn
	e.mu.Unlock()
}

func (e *countingEngine) Snapshot(ctx context.Context, id jobspec.GameID) jobspec.GameSnapshot {
	e.snapshots.Add(1)
	snap := e.Engine.Snapshot(ctx, id)
	e.mu.Lock()
	fn := e.afterSnapshot
	e.afterSnapshot = nil
	e.mu.Unlock()
	if fn != nil {
		fn()
	}
	return snap
}

func (e *countingEngine) Status(ctx context.Context, id jobspec.GameID) jobspec.Status {
	e.perPart.Add(1)
	return e.Engine.Status(ctx, id)
}

func (e *countingEngine) Failure(ctx context.Context, id jobspec.GameID) (jobspec.FailureLine, bool) {
	e.perPart.Add(1)
	return e.Engine.Failure(ctx, id)
}

func (e *countingEngine) Pending(ctx context.Context, id jobspec.GameID) (string, bool) {
	e.perPart.Add(1)
	return e.Engine.Pending(ctx, id)
}

type storyHookStore struct {
	ports.Store
	mu   sync.Mutex
	hook func()
}

func (s *storyHookStore) setHook(fn func()) {
	s.mu.Lock()
	s.hook = fn
	s.mu.Unlock()
}

func (s *storyHookStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	msgs, err := s.Store.Story(ctx, id)
	s.runHook()
	return msgs, err
}

func (s *storyHookStore) StoryWindow(ctx context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	win, err := s.Store.StoryWindow(ctx, id, query)
	s.runHook()
	return win, err
}

func (s *storyHookStore) runHook() {
	s.mu.Lock()
	fn := s.hook
	s.hook = nil
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
}

type snapNotify struct {
	mu      sync.Mutex
	changed chan struct{}
}

func newSnapNotify() *snapNotify { return &snapNotify{changed: make(chan struct{})} }

func (n *snapNotify) Step(string, observe.Fields) {
	n.mu.Lock()
	close(n.changed)
	n.changed = make(chan struct{})
	n.mu.Unlock()
}

func (n *snapNotify) waitIdle(ctx context.Context, eng jobspec.Engine, game ident.GameID) {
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

// [docs/specs/screen.md] SCENARIO: 30
func TestScreenRendersOneConsistentEngineSnapshotAcrossTransition(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		reply     mock.Reply
		wantAfter string
	}{
		{
			name:      "busy_pending_to_idle",
			reply:     mock.Reply{Text: "You look around."},
			wantAfter: jobspec.LabelReady,
		},
		{
			name:      "busy_pending_to_failed",
			reply:     mock.Reply{Err: &jobspec.CallError{Failure: jobspec.CallTimedOut, Detail: "timed out"}},
			wantAfter: `data-status="failed"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			raw, err := memstore.Open(ports.Options{
				Shipped: harness.SampleShipped(),
				Clock:   func() time.Time { return harness.Now },
			})
			if err != nil {
				t.Fatal(err)
			}
			hookStore := &storyHookStore{Store: raw}
			gameID, err := games.New(hookStore, harness.NewClock(), nil, nil).Create(ctx, games.CreateRequest{
				WorldKey: "tower", PersonaKey: "amy",
			})
			if err != nil {
				t.Fatal(err)
			}
			mdl := mock.New()
			ledger := revision.New(nil)
			notify := newSnapNotify()
			wired, err := wiring.Wire(hookStore, wiring.Deps{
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
			defer wired.Engine.Close()

			counting := &countingEngine{Engine: wired.Engine}
			renderer, err := render.New()
			if err != nil {
				t.Fatal(err)
			}
			handler := server.New(server.Deps{
				Ledger:   ledger,
				Games:    wired.Games,
				Engine:   counting,
				Reader:   views.NewReader(hookStore, catalogue.NewWorlds(hookStore, storetest.NewClock(storetest.Now)), counting),
				Renderer: renderer,
				Assets:   fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
				DataDirs: []string{t.TempDir()},
			})
			gate := make(chan struct{})
			reply := tc.reply
			reply.Gate = gate
			mdl.Queue("narration", reply)

			req := httptest.NewRequest(http.MethodPost, "/action", strings.NewReader(url.Values{"command": {"look around"}}.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("POST /action = %d %s", rec.Code, rec.Body)
			}
			<-mdl.Started()

			hookStore.setHook(func() {
				close(gate)
				notify.waitIdle(ctx, wired.Engine, gameID)
			})

			counting.snapshots.Store(0)
			counting.perPart.Store(0)
			screenReq := httptest.NewRequest(http.MethodGet, "/screen?parts=story-log,status-display,send-control,options-dock,more-actions-control,autoplay-start-control,autoplay-controls", nil)
			screenRec := httptest.NewRecorder()
			handler.ServeHTTP(screenRec, screenReq)
			if screenRec.Code != http.StatusOK {
				t.Fatalf("GET /screen = %d %s", screenRec.Code, screenRec.Body)
			}
			if got := screenRec.Header().Get("X-Revision"); got == "" {
				t.Fatal("missing X-Revision header")
			}
			if got := counting.snapshots.Load(); got != 1 {
				t.Fatalf("Snapshot calls = %d, want 1", got)
			}
			if got := counting.perPart.Load(); got != 0 {
				t.Fatalf("per-part engine calls = %d, want 0", got)
			}
			body := screenRec.Body.String()
			if !strings.Contains(body, `data-pending="input"`) {
				t.Fatalf("missing pending row in body:\n%s", body)
			}
			if !strings.Contains(body, jobspec.LabelNarration) || !strings.Contains(body, `id="stop-btn"`) {
				t.Fatalf("mid-request transition leaked idle/failed status into pending response:\n%s", body)
			}
			if strings.Contains(body, jobspec.LabelReady) || strings.Contains(body, `id="submit-btn"`) {
				t.Fatalf("response mixed pending row with idle controls:\n%s", body)
			}

			nextReq := httptest.NewRequest(http.MethodGet, "/screen?parts=story-log,status-display,send-control", nil)
			nextRec := httptest.NewRecorder()
			handler.ServeHTTP(nextRec, nextReq)
			nextBody := nextRec.Body.String()
			if strings.Contains(nextBody, `data-pending="input"`) {
				t.Fatalf("follow-up screen still showed pending row:\n%s", nextBody)
			}
			if !strings.Contains(nextBody, `id="submit-btn"`) {
				t.Fatalf("follow-up screen missing submit button:\n%s", nextBody)
			}
			if !strings.Contains(nextBody, tc.wantAfter) {
				t.Fatalf("follow-up screen missing %q:\n%s", tc.wantAfter, nextBody)
			}
		})
	}

	t.Run("save_text_between_snapshot_and_story_log", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()
		raw, err := memstore.Open(ports.Options{
			Shipped: harness.SampleShipped(),
			Clock:   func() time.Time { return harness.Now },
		})
		if err != nil {
			t.Fatal(err)
		}
		gameID, err := games.New(raw, harness.NewClock(), nil, nil).Create(ctx, games.CreateRequest{
			WorldKey: "tower", PersonaKey: "amy",
		})
		if err != nil {
			t.Fatal(err)
		}
		mdl := mock.New()
		ledger := revision.New(nil)
		notify := newSnapNotify()
		wired, err := wiring.Wire(raw, wiring.Deps{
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
		defer wired.Engine.Close()

		counting := &countingEngine{Engine: wired.Engine}
		renderer, err := render.New()
		if err != nil {
			t.Fatal(err)
		}
		handler := server.New(server.Deps{
			Ledger:   ledger,
			Games:    wired.Games,
			Engine:   counting,
			Reader:   views.NewReader(raw, catalogue.NewWorlds(raw, storetest.NewClock(storetest.Now)), counting),
			Renderer: renderer,
			Assets:   fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
			DataDirs: []string{t.TempDir()},
		})
		gate := make(chan struct{})
		mdl.Queue("narration", mock.Reply{Text: "You look around.", Gate: gate})

		req := httptest.NewRequest(http.MethodPost, "/action", strings.NewReader(url.Values{"command": {"look around"}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /action = %d %s", rec.Code, rec.Body)
		}
		<-mdl.Started()

		counting.setAfterSnapshot(func() {
			close(gate)
			notify.waitIdle(ctx, wired.Engine, gameID)
		})

		counting.snapshots.Store(0)
		counting.perPart.Store(0)
		screenReq := httptest.NewRequest(http.MethodGet, "/screen?parts=story-log,status-display,send-control", nil)
		screenRec := httptest.NewRecorder()
		handler.ServeHTTP(screenRec, screenReq)
		if screenRec.Code != http.StatusOK {
			t.Fatalf("GET /screen = %d %s", screenRec.Code, screenRec.Body)
		}
		if got := counting.snapshots.Load(); got != 1 {
			t.Fatalf("Snapshot calls = %d, want 1", got)
		}
		if got := counting.perPart.Load(); got != 0 {
			t.Fatalf("per-part engine calls = %d, want 0", got)
		}
		body := screenRec.Body.String()
		if strings.Contains(body, `data-pending="input"`) {
			t.Fatalf("stale pending row duplicated saved Input:\n%s", body)
		}
		if got := strings.Count(body, `class="log-entry input"`); got != 1 {
			t.Fatalf("rendered input rows = %d, want 1:\n%s", got, body)
		}
		if !strings.Contains(body, `data-raw-text="look around"`) {
			t.Fatalf("missing saved typed Input in body:\n%s", body)
		}
	})
}
