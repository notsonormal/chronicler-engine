package calls_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func TestRecorderLogsFailuresAndRedactsSecrets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			keySentinel   = "sk-secret-do-not-log-99999"
			storySentinel = "PRIVATE_PLAYER_STORY_SENTINEL_XYZ"
		)

		var buf bytes.Buffer
		log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		store, err := memstore.Open(ports.Options{Clock: clock{}.Now})
		if err != nil {
			t.Fatal(err)
		}
		rateErr := &ports.ModelError{
			Kind:   ports.ErrHTTP,
			Status: 429,
			Detail: "rate limited " + storySentinel,
		}
		m := mock.New().Queue("narration",
			mock.Reply{Err: &ports.ModelError{
				Kind:        ports.ErrHTTP,
				Status:      401,
				Detail:      "bad key " + keySentinel,
				RawRequest:  storySentinel,
				RawResponse: "error echoing " + keySentinel,
			}},
			mock.Reply{Err: rateErr},
			mock.Reply{Err: rateErr},
			mock.Reply{Err: rateErr},
			mock.Reply{Err: rateErr},
		)
		rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, noEnv, log)

		c := calls.Call{
			Role: failure.Narrator,
			Kind: "narration",
			Game: ident.GameID(7),
			Job:  42,
			Connection: settings.Connection{
				ID: "c1", Name: "Primary", Provider: settings.ProviderOpenRouter, Model: "test-model", APIKey: keySentinel,
			},
			MaxTokens: 100,
			Messages:  []ports.Message{{Role: ports.RoleUser, Text: storySentinel}},
		}
		if _, err := rec.Complete(context.Background(), c, nil); err == nil {
			t.Fatal("expected HTTP 401 failure")
		}
		if _, err := calls.CompleteAndRead(context.Background(), rec, c, func(calls.Answer) (string, error) { return "", nil }); err == nil {
			t.Fatal("expected HTTP 429 failure")
		}

		missingConn := settings.Connection{ID: "c2", Name: "Missing", Provider: settings.ProviderOpenRouter, Model: "m2"}
		mc := calls.Call{Role: failure.Quantifier, Kind: "quantifier", Game: ident.GameID(7), Job: 43, Connection: missingConn}
		if _, err := rec.Complete(context.Background(), mc, nil); err == nil {
			t.Fatal("expected missing key error")
		}

		out := buf.String()
		for _, want := range []string{
			`level=ERROR msg="provider call failed"`,
			"role=narrator",
			"kind=narration",
			"provider=OpenRouter",
			"model=test-model",
			"game=7",
			"job=42",
			"failure=AuthRefused",
			"status=401",
			"duration_ms=0",
			`error_line="The API key was refused. Check it in Settings."`,
			`level=WARN msg="model call failed, trying again"`,
			"failure=RateLimited",
			"status=429",
			`level=WARN msg="provider key missing"`,
			"role=quantifier",
			"kind=quantifier",
			"connection=Missing",
			"env_var=OPENROUTER_API_KEY",
			"job=43",
			`error_line="No key: Missing (export OPENROUTER_API_KEY)."`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %s in:\n%s", want, out)
			}
		}
		if strings.Contains(out, keySentinel) {
			t.Fatalf("API key sentinel leaked in logs:\n%s", out)
		}
		if strings.Contains(out, storySentinel) {
			t.Fatalf("story sentinel leaked in logs:\n%s", out)
		}
	})
}

func TestRecorderNilLoggerDoesNotPanic(t *testing.T) {
	t.Parallel()
	store, err := memstore.Open(ports.Options{Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	httpErr := &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "boom"}
	m := mock.New().Queue("narration", mock.Reply{Err: httpErr}, mock.Reply{Err: httpErr})
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, noEnv, nil)
	if _, err := rec.Complete(context.Background(), call(settings.Connection{Name: "NoKey", Provider: settings.ProviderOpenRouter}), nil); err == nil {
		t.Fatal("expected missing key error")
	}
	if _, err := calls.CompleteAndRead(context.Background(), rec, call(conn()), func(calls.Answer) (string, error) { return "", nil }); err == nil {
		t.Fatal("expected HTTP 500 error")
	}
}
