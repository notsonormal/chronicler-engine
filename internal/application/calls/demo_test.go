package calls_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func testDemoKey(key string) calls.DemoKey {
	return calls.DemoKey{
		Policy: settings.DemoPolicy{
			Enabled: true,
			LockedConnection: settings.Connection{
				ID:       "demo",
				Name:     "Demo (DeepSeek V4.1 Flash)",
				Provider: settings.ProviderOpenRouter,
				Model:    "deepseek/deepseek-v4.1-flash",
			},
			ProviderLabel: "OpenRouter",
			TermsURL:      "https://openrouter.ai/terms",
		},
		APIKey: func() string { return key },
	}
}

func TestDemoKeyIsolationAndLimitClassification(t *testing.T) {
	t.Parallel()
	const (
		demoSecret    = "demo-secret-value-123"
		envSecret     = "env-secret-value-456"
		visitorSecret = "visitor-secret-value-789"
	)

	demo := testDemoKey(demoSecret)
	env := func(name string) string {
		if name == "OPENROUTER_API_KEY" || name == "OPENCODE_GO_API_KEY" || name == "CHRONICLER_DEMO_API_KEY" {
			return envSecret
		}
		return ""
	}

	// Visitor connection without its own key returns MissingKeyError without env var, never falls back to env or demo key.
	keylessVisitor := settings.Connection{ID: "v1", Name: "Visitor", Provider: settings.ProviderOpenRouter, Model: "m"}
	_, keylessErr := calls.ResolveKey(keylessVisitor, env, demo)
	var missingErr *ports.MissingKeyError
	if !errors.As(keylessErr, &missingErr) || missingErr.EnvVar != "" || strings.Contains(missingErr.Error(), "OPENROUTER_API_KEY") {
		t.Fatalf("keyless visitor ResolveKey = %v, want MissingKeyError without env var", keylessErr)
	}
	if line := calls.FailureOf(keylessErr).Line; line != "No key: Visitor (set in Settings)." {
		t.Fatalf("keyless visitor FailureOf line = %q", line)
	}
	// Disallowed provider on visitor connection still returns ErrInvalidInput.
	badProviderVisitor := settings.Connection{ID: "v-bad", Name: "Local", Provider: settings.ProviderOllama, Model: "m"}
	if _, err := calls.ResolveKey(badProviderVisitor, env, demo); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("ollama visitor ResolveKey = %v, want ErrInvalidInput", err)
	}

	// Locked demo connection receives only the demo key, never a connection-embedded key.
	locked := demo.Policy.LockedConnection
	gotKey, err := calls.ResolveKey(locked, env, demo)
	if err != nil || gotKey != demoSecret {
		t.Fatalf("locked ResolveKey = (%q, %v), want (%q, nil)", gotKey, err, demoSecret)
	}

	// Visitor connection with its own key receives only its own key.
	ownVisitor := settings.Connection{ID: "v2", Name: "Visitor Own", Provider: settings.ProviderOpenCodeGo, Model: "m", APIKey: visitorSecret}
	gotVisitorKey, err := calls.ResolveKey(ownVisitor, env, demo)
	if err != nil || gotVisitorKey != visitorSecret {
		t.Fatalf("visitor ResolveKey = (%q, %v), want (%q, nil)", gotVisitorKey, err, visitorSecret)
	}

	// 402 / 403 / 200 key-limit errors on locked demo connection yield DemoLimitReached;
	// non-budget limits (Rate limit exceeded, Context limit exceeded) do not.
	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	store, err := memstore.Open(ports.Options{Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	m := mock.New().Queue("narration",
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 403, Detail: `{"error":{"message":"Key limit exceeded"}}`}},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 402, Detail: `{"error":{"message":"Insufficient credits"}}`}},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 200, Detail: `Key limit exceeded`}},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 200, Detail: `Rate limit exceeded`}},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 200, Detail: `Context limit exceeded`}},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 402, Detail: `{"error":{"message":"Insufficient credits"}}`}},
	)
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, env, log).
		WithForceStopStoringPrompts(true).
		WithDemo(demo)

	for _, name := range []string{"403 key limit", "402 credits", "200 key limit"} {
		_, lockedErr := rec.Complete(context.Background(), call(locked), nil)
		if got := calls.FailureOf(lockedErr).Line; got != failure.LineDemoLimitReached {
			t.Fatalf("%s line = %q, want %q", name, got, failure.LineDemoLimitReached)
		}
		if safe := calls.SafeError(lockedErr); safe != failure.LineDemoLimitReached {
			t.Fatalf("%s SafeError = %q, want %q", name, safe, failure.LineDemoLimitReached)
		}
	}

	for _, tc := range []struct {
		name   string
		detail string
	}{
		{"200 rate limit", "Rate limit exceeded"},
		{"200 context limit", "Context limit exceeded"},
	} {
		_, err := rec.Complete(context.Background(), call(locked), nil)
		if got := calls.FailureOf(err).Line; got == failure.LineDemoLimitReached {
			t.Fatalf("%s misclassified as DemoLimitReached: %q", tc.name, got)
		}
		if calls.IsDemoLimitError(&ports.ModelError{Kind: ports.ErrHTTP, Status: 200, Detail: tc.detail}) {
			t.Fatalf("%s IsDemoLimitError = true, want false", tc.name)
		}
	}

	_, visitorErr := rec.Complete(context.Background(), call(ownVisitor), nil)
	if got := calls.FailureOf(visitorErr).Line; got != failure.LineNoCredit {
		t.Fatalf("visitor 402 line = %q, want %q", got, failure.LineNoCredit)
	}

	// Keyless visitor call logs via logMissingKey, not logCallFailure.
	var keyLogBuf bytes.Buffer
	keyLog := slog.New(slog.NewTextHandler(&keyLogBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	keyRec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, env, keyLog).
		WithForceStopStoringPrompts(true).
		WithDemo(demo)
	if _, err := keyRec.Complete(context.Background(), call(keylessVisitor), nil); err == nil {
		t.Fatal("expected keyless visitor Complete error")
	}
	if !strings.Contains(keyLogBuf.String(), "provider key missing") || strings.Contains(keyLogBuf.String(), "provider call failed") {
		t.Fatalf("unexpected keyless log output: %s", keyLogBuf.String())
	}

	if strings.Contains(logBuf.String(), demoSecret) || strings.Contains(logBuf.String(), visitorSecret) || strings.Contains(logBuf.String(), envSecret) {
		t.Fatalf("secret leaked in logs: %s", logBuf.String())
	}
}

func TestCompleteAndReadFailsFastOnLockedDemoLimit(t *testing.T) {
	t.Parallel()
	demo := testDemoKey("demo-secret")
	locked := demo.Policy.LockedConnection
	store, err := memstore.Open(ports.Options{Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	m := mock.New().Queue("narration",
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 403, Detail: `{"error":{"message":"Key limit exceeded"}}`}},
		mock.Reply{Text: "Should never be reached on try 2"},
	)
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, noEnv, nil).
		WithForceStopStoringPrompts(true).
		WithDemo(demo)

	_, callErr := calls.CompleteAndRead(context.Background(), rec, call(locked), func(a calls.Answer) (string, error) {
		return a.Text, nil
	})
	if got := calls.FailureOf(callErr).Line; got != failure.LineDemoLimitReached {
		t.Fatalf("FailureOf line = %q, want %q", got, failure.LineDemoLimitReached)
	}
	if got := len(m.Requests()); got != 1 {
		t.Fatalf("CompleteAndRead made %d requests on locked demo 403 limit, want 1", got)
	}
}
