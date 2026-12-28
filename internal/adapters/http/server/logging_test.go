package server_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

type syncLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type panicNarratorModel struct {
	jobspec.Model
	arm sync.Mutex
	on  bool
}

func (m *panicNarratorModel) set(on bool) {
	m.arm.Lock()
	m.on = on
	m.arm.Unlock()
}

func (m *panicNarratorModel) Narrator(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	m.arm.Lock()
	shouldPanic := m.on
	m.arm.Unlock()
	if shouldPanic {
		panic("boom in narrator")
	}
	return m.Model.Narrator(ctx, call)
}

type panickingActiveGames struct {
	server.Games
}

func (panickingActiveGames) Active(context.Context) (ident.GameID, bool) {
	panic("boom in http handler")
}

func TestPrivacyAndFailureCauseLogging(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			keySentinel   = "sk-secret-do-not-log-99999"
			storySentinel = "PRIVATE_PLAYER_STORY_SENTINEL_XYZ"
		)

		var buf syncLogBuffer
		log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		var panicWrap *panicNarratorModel

		a := harness.New(t,
			harness.WithLog(log),
			harness.WithSeed(func(s *ports.Shipped) {
				s.DefaultSettings.Connections = []settings.Connection{
					{
						ID: "openrouter", Name: "OpenRouterMain",
						Provider: settings.ProviderOpenRouter, Model: "or-model",
						APIKey: keySentinel, MaxContextTokens: 8192, MaxOutputTokens: 1024,
					},
				}
				s.DefaultSettings.Slots = settings.ConnectionSlots{
					Narration:  "openrouter",
					Quantifier: "openrouter",
				}
			}),
			harness.WithWrapJobModel(func(base jobspec.Model) jobspec.Model {
				panicWrap = &panicNarratorModel{Model: base}
				return panicWrap
			}),
		)

		// Normal 200 and 404 must not emit refusal or internal error logs.
		if rec := a.Get("/changes"); rec.Code != http.StatusOK {
			t.Fatalf("GET /changes = %d", rec.Code)
		}
		if rec := a.Get("/assets/missing.js"); rec.Code != http.StatusNotFound {
			t.Fatalf("GET /assets/missing.js = %d", rec.Code)
		}

		// 1. Failing provider calls: HTTP 401 (with key sentinel in raw detail) and HTTP 429.
		a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{
			Kind:        ports.ErrHTTP,
			Status:      401,
			Detail:      "unauthorized key=" + keySentinel,
			RawRequest:  storySentinel,
			RawResponse: keySentinel,
		}})
		a.Act(storySentinel)
		a.Done()

		rateReply := mock.Reply{Err: &ports.ModelError{
			Kind:   ports.ErrHTTP,
			Status: 429,
			Detail: "too many requests for " + storySentinel,
		}}
		a.Model.Queue("narration", rateReply, rateReply, rateReply, rateReply)
		a.Act(storySentinel)
		a.Done()

		// 2. Job panic.
		panicWrap.set(true)
		a.Act(storySentinel)
		a.Done()
		panicWrap.set(false)

		// 3. HTTP 409 refusal with private action text and stale game header.
		staleRec := a.Post("/action", harness.Command(storySentinel), "X-Chronicler-Game", "999")
		if staleRec.Code != http.StatusConflict {
			t.Fatalf("stale POST /action = %d, want 409", staleRec.Code)
		}

		// 4. Missing API key on the Connection.
		cfg, err := a.Store.Settings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		cfg.Connections[0].APIKey = ""
		if err := a.Store.SaveSettings(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
		a.Act(storySentinel)
		a.Done()

		// 5. HTTP 500 internal error during placeholder expansion with private action text.
		a.Faults.Fail("Persona", errors.New("persona store unavailable"))
		errRec := a.Post("/action", harness.Command("{{user}} "+storySentinel))
		if errRec.Code != http.StatusInternalServerError {
			t.Fatalf("faulted POST /action = %d, want 500", errRec.Code)
		}

		out := buf.String()
		for _, want := range []string{
			`level=ERROR msg="provider call failed"`,
			"role=narrator",
			"kind=narration",
			"provider=OpenRouter",
			"model=or-model",
			"game=" + a.Game.String(),
			"job=",
			"failure=AuthRefused",
			"status=401",
			`error_line="The API key was refused. Check it in Settings."`,
			`level=WARN msg="model call failed, trying again"`,
			"failure=RateLimited",
			"status=429",
			`level=WARN msg="provider key missing"`,
			"connection=OpenRouterMain",
			"env_var=OPENROUTER_API_KEY",
			`level=ERROR msg="job failed"`,
			`level=ERROR msg="job panicked"`,
			`panic="boom in narrator"`,
			`level=DEBUG msg="http request refused"`,
			`route="POST /action"`,
			"status=409",
			"reason=stale-game",
			`level=ERROR msg="http internal error"`,
			"status=500",
			"persona store unavailable",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %s in:\n%s", want, out)
			}
		}
		if strings.Contains(out, "GET /changes") || strings.Contains(out, "missing.js") {
			t.Errorf("unexpected log for normal 200 or 404:\n%s", out)
		}
		if strings.Contains(out, keySentinel) {
			t.Fatalf("API key sentinel leaked in logs:\n%s", out)
		}
		if strings.Contains(out, storySentinel) {
			t.Fatalf("player story sentinel leaked in logs:\n%s", out)
		}
	})
}

func TestHTTPPanicRecoveryMiddleware(t *testing.T) {
	t.Parallel()
	var buf syncLogBuffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h := server.New(server.Deps{
		Ledger: revision.New(nil),
		Games:  panickingActiveGames{},
		Log:    log,
	})
	req := httptest.NewRequest(http.MethodGet, "/debug/state", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", rec.Code, rec.Body.String())
	}
	out := buf.String()
	for _, want := range []string{
		`level=ERROR msg="http panic"`,
		"method=GET",
		`route="GET /debug/state"`,
		`panic="boom in http handler"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in:\n%s", want, out)
		}
	}
}
