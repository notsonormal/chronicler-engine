package calls_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

var fixedNow = time.Date(2026, 5, 17, 9, 30, 0, 0, time.UTC)

type clock struct{}

func (clock) Now() time.Time { return fixedNow }

func noEnv(string) string { return "" }

func recorderWith(model ports.Model, env calls.Env) (*calls.Recorder, ports.Store) {
	store, err := memstore.Open(ports.Options{Clock: clock{}.Now})
	if err != nil {
		panic(err)
	}
	return calls.New(func(settings.Connection) (ports.Model, error) { return model, nil },
		store, clock{}, env, slog.New(slog.NewTextHandler(io.Discard, nil))), store
}

func conn() settings.Connection {
	return settings.Connection{ID: "c", Name: "Main", Provider: settings.ProviderMock, Model: "m"}
}

func call(c settings.Connection) calls.Call {
	return calls.Call{Role: failure.Narrator, Kind: "narration", Connection: c, MaxTokens: 100,
		Messages: []ports.Message{{Role: ports.RoleSystem, Text: "sys"}, {Role: ports.RoleUser, Text: "hi"}}}
}

func TestAKeyStoredOnTheConnectionBeatsTheEnvironment(t *testing.T) {
	t.Parallel()
	c := settings.Connection{Provider: settings.ProviderOpenRouter, APIKey: "stored"}
	if got := calls.APIKey(c, func(string) string { return "env" }); got != "stored" {
		t.Fatal(got)
	}
}

func TestTheEnvironmentKeyServesOnlyTheDefaultAddress(t *testing.T) {
	t.Parallel()
	env := func(name string) string {
		if name == "OPENROUTER_API_KEY" {
			return "env"
		}
		return ""
	}
	c := settings.Connection{Provider: settings.ProviderOpenRouter}
	if got := calls.APIKey(c, env); got != "env" {
		t.Fatalf("default address: %q", got)
	}
	c.BaseURL = "https://proxy.example/v1"
	if got := calls.APIKey(c, env); got != "" {
		t.Fatalf("another address: %q", got)
	}
}

func TestAConnectionWithNoKeyNamesItselfAndTheVariable(t *testing.T) {
	t.Parallel()
	c := settings.Connection{Name: "Main", Provider: settings.ProviderOpenRouter}
	err := calls.CheckKey(c, noEnv)
	var missing *ports.MissingKeyError
	if !errors.As(err, &missing) || missing.EnvVar != "OPENROUTER_API_KEY" || !strings.Contains(err.Error(), "export OPENROUTER_API_KEY") {
		t.Fatalf("%v", err)
	}
	if line := calls.FailureOf(err).Line; line != failure.MissingAPIKey.Line("Main (export OPENROUTER_API_KEY)") {
		t.Fatal(line)
	}
	if calls.CheckKey(settings.Connection{Provider: settings.ProviderOllama}, noEnv) != nil {
		t.Fatal("Ollama takes no key")
	}
}

func TestACallWithNoKeyIsRefusedBeforeTheModelIsCalled(t *testing.T) {
	t.Parallel()
	m := mock.New()
	r, _ := recorderWith(m, noEnv)
	_, err := r.Complete(context.Background(), call(settings.Connection{Name: "x", Provider: settings.ProviderOpenCodeGo}), nil)
	var missing *ports.MissingKeyError
	if !errors.As(err, &missing) || len(m.Requests()) != 0 {
		t.Fatalf("%v, %d requests", err, len(m.Requests()))
	}
}

func TestACallIsRecordedWithItsRequestAndAnswer(t *testing.T) {
	t.Parallel()
	m := mock.New().Queue("narration", mock.Reply{Text: "Hello there."})
	r, store := recorderWith(m, noEnv)
	got, err := r.Complete(context.Background(), call(conn()), nil)
	if err != nil || got.Text != "Hello there." {
		t.Fatalf("%q %v", got.Text, err)
	}
	newest, _ := store.NewestPerRole(context.Background())
	row := newest[failure.Narrator]
	if row.Error != "" || row.Provider != "Mock" || row.Model != "m" || row.ParsedText != "Hello there." {
		t.Fatalf("%+v", row)
	}
}

func TestAnEmptyAnswerIsAFailedCallWithARecord(t *testing.T) {
	t.Parallel()
	m := mock.New().Queue("narration", mock.Reply{Text: "  "})
	r, store := recorderWith(m, noEnv)
	_, err := r.Complete(context.Background(), call(conn()), nil)
	var model *ports.ModelError
	if !errors.As(err, &model) || model.Kind != ports.ErrEmpty {
		t.Fatalf("%v", err)
	}
	newest, _ := store.NewestPerRole(context.Background())
	if !strings.HasPrefix(newest[failure.Narrator].Error, "LLM Error: ") {
		t.Fatalf("%+v", newest[failure.Narrator])
	}
}

func TestImagesNeverReachTheModel(t *testing.T) {
	t.Parallel()
	m := mock.New()
	r, _ := recorderWith(m, noEnv)
	c := call(conn())
	c.Messages = []ports.Message{{Role: ports.RoleUser, Text: "a ![x](data/images/x.png)\nb"}}
	if _, err := r.Complete(context.Background(), c, nil); err != nil {
		t.Fatal(err)
	}
	if got := m.Requests()[0].Messages[0].Text; strings.Contains(got, "![") {
		t.Fatal(got)
	}
}

func TestACallThatRunsPastItsTimeoutFailsAsATimeoutWithoutWaiting(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		m := mock.New().Queue("narration", mock.Reply{Text: "late", Delay: time.Hour})
		r, _ := recorderWith(m, noEnv)
		c := conn()
		c.CallTimeoutSecs = 30
		_, err := r.Complete(context.Background(), call(c), nil)
		var model *ports.ModelError
		if !errors.As(err, &model) || model.Kind != ports.ErrTimeout || model.TimeoutSecs != 30 {
			t.Fatalf("%v", err)
		}
		if line := calls.FailureOf(err).Line; line != failure.TimedOut.Line("") {
			t.Fatal(line)
		}
	})
}

func TestAStopEndsTheCallWithTheContextErrorAndNotATimeout(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		m := mock.New().Queue("narration", mock.Reply{Text: "late", Delay: time.Hour})
		r, _ := recorderWith(m, noEnv)
		ctx, cancel := context.WithCancel(context.Background())
		go func() { time.Sleep(time.Second); cancel() }()
		_, err := r.Complete(ctx, call(conn()), nil)
		var model *ports.ModelError
		if errors.As(err, &model) && model.Kind == ports.ErrTimeout {
			t.Fatalf("a stop is not a timeout: %v", err)
		}
	})
}

func TestCompleteAndReadTriesAgainOnceAndThenFails(t *testing.T) {
	t.Parallel()
	m := mock.New().Queue("narration", mock.Reply{Text: "bad"}, mock.Reply{Text: "good"})
	r, _ := recorderWith(m, noEnv)
	read := func(a calls.Answer) (string, error) {
		if a.Text != "good" {
			return "", &ports.ModelError{Kind: ports.ErrParse, ExpectedFormat: "good"}
		}
		return a.Text, nil
	}
	got, err := calls.CompleteAndRead(context.Background(), r, call(conn()), read)
	if err != nil || got != "good" || len(m.Requests()) != 2 {
		t.Fatalf("%q %v %d", got, err, len(m.Requests()))
	}
	m2 := mock.New().Queue("narration", mock.Reply{Text: "bad"}, mock.Reply{Text: "bad"}, mock.Reply{Text: "good"})
	r2, _ := recorderWith(m2, noEnv)
	if _, err := calls.CompleteAndRead(context.Background(), r2, call(conn()), read); err == nil || len(m2.Requests()) != calls.Tries {
		t.Fatalf("%v %d", err, len(m2.Requests()))
	}
}

func TestEachModelFailureHasItsOwnLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		err  error
		want failure.Kind
	}{
		{&ports.ModelError{Kind: ports.ErrHTTP, Status: 401}, failure.AuthRefused},
		{&ports.ModelError{Kind: ports.ErrHTTP, Status: 403}, failure.AuthRefused},
		{&ports.ModelError{Kind: ports.ErrHTTP, Status: 402}, failure.NoCredit},
		{&ports.ModelError{Kind: ports.ErrHTTP, Status: 429}, failure.RateLimited},
		{&ports.ModelError{Kind: ports.ErrHTTP, Status: 500}, failure.Unreachable},
		{&ports.ModelError{Kind: ports.ErrNetwork}, failure.Unreachable},
		{&ports.ModelError{Kind: ports.ErrTimeout}, failure.TimedOut},
		{&ports.ModelError{Kind: ports.ErrEmpty}, failure.EmptyText},
		{&ports.ModelError{Kind: ports.ErrParse}, failure.UnreadableAnswer},
		{&ports.ModelError{Kind: ports.ErrBudgetSpent}, failure.TokenBudgetSpent},
		{errors.New("other"), failure.Other},
	} {
		if got := calls.FailureOf(tc.err); got != failure.Of(tc.want, tc.err.Error()) {
			t.Errorf("%v: %+v", tc.err, got)
		}
	}
}
