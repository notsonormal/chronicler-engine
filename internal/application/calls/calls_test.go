package calls_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

var fixedNow = time.Date(2026, 5, 17, 9, 30, 0, 0, time.UTC)

type clock struct{}

func (clock) Now() time.Time { return fixedNow }

type fakeClock struct{ start time.Time }

func newFakeClock() fakeClock { return fakeClock{start: time.Now()} }

func (c fakeClock) Now() time.Time { return fixedNow.Add(time.Since(c.start)) }

func noEnv(string) string { return "" }

func recorderWithClock(model ports.Model, env calls.Env, clk ports.Clock, log *slog.Logger) (*calls.Recorder, ports.Store) {
	store, err := memstore.Open(ports.Options{Clock: clk.Now})
	if err != nil {
		panic(err)
	}
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return calls.New(func(settings.Connection) (ports.Model, error) { return model, nil },
		store, clk, env, log), store
}

func recorderWith(model ports.Model, env calls.Env) (*calls.Recorder, ports.Store) {
	return recorderWithClock(model, env, clock{}, nil)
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
	synctest.Test(t, func(t *testing.T) {
		m := mock.New().Queue("narration",
			mock.Reply{Text: "  "},
			mock.Reply{Text: "  "},
			mock.Reply{Text: "  "},
			mock.Reply{Text: "  "},
		)
		r, store := recorderWithClock(m, noEnv, newFakeClock(), nil)
		_, err := r.Complete(context.Background(), call(conn()), nil)
		var model *ports.ModelError
		if !errors.As(err, &model) || model.Kind != ports.ErrEmpty {
			t.Fatalf("%v", err)
		}
		if len(m.Requests()) != 4 {
			t.Fatalf("attempts = %d, want 4", len(m.Requests()))
		}
		newest, _ := store.NewestPerRole(context.Background())
		row := newest[failure.Narrator]
		if !strings.HasPrefix(row.Error, "LLM Error: ") || row.DurationMS != 14_000 {
			t.Fatalf("%+v", row)
		}
	})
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

func TestPromptPartSpansSliceMessageWithImageAcrossBoundary(t *testing.T) {
	t.Parallel()
	m := mock.New()
	r, store := recorderWith(m, noEnv)
	c := call(conn())
	c.Messages = []ports.Message{
		{Role: ports.RoleSystem, Text: "System rules."},
		{Role: ports.RoleUser, Text: "Before\n![scene](data/images/pic.png)\n\nAfter"},
	}
	c.Parts = []prompt.Part{
		{Kind: prompt.PartPresetRole, Item: "sys", Name: "Role", Message: 0, Text: "System rules."},
		{Kind: prompt.PartWorld, Item: "w", Name: "World description", Message: 1, Text: "Before\n![scene](data/images/pic.png)"},
		{Kind: prompt.PartWorldLore, Item: "l", Name: "Lore", Message: 1, Text: "\n\nAfter"},
	}
	if _, err := r.Complete(context.Background(), c, nil); err != nil {
		t.Fatal(err)
	}
	all, err := store.ListAllLLMMessages(context.Background())
	if err != nil || len(all) != 1 {
		t.Fatalf("ListAllLLMMessages = (%+v, %v)", all, err)
	}
	row := all[0]
	sent := calls.SentParts(row.RawRequest)
	if len(sent) != 2 || strings.Contains(sent[1].Text, "![") {
		t.Fatalf("sent = %+v", sent)
	}
	offsets := make([]int, len(sent))
	var sliced []string
	for _, sp := range row.PromptParts {
		start := offsets[sp.MessageIndex]
		end := start + sp.Length
		if end > len(sent[sp.MessageIndex].Text) {
			t.Fatalf("span %+v overflows sent[%d] len=%d", sp, sp.MessageIndex, len(sent[sp.MessageIndex].Text))
		}
		sliced = append(sliced, sent[sp.MessageIndex].Text[start:end])
		offsets[sp.MessageIndex] = end
	}
	for i, msg := range sent {
		if offsets[i] != len(msg.Text) {
			t.Fatalf("sent[%d] offset=%d != len=%d", i, offsets[i], len(msg.Text))
		}
	}
	if sliced[0] != "System rules." || sliced[1]+sliced[2] != "Before\nAfter" {
		t.Fatalf("sliced = %q", sliced)
	}
}

func TestRedactPreservesPromptPartsWithoutPromptText(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shipped := storetest.DefaultShipped()
	shipped.DefaultSettings.StopStoringPrompts = true
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	const secret = "TOP-SECRET-PROMPT-991"
	m := mock.New().Queue("narration", mock.Reply{Text: "Reply."})
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, noEnv, nil)
	c := call(conn())
	c.Messages = []ports.Message{
		{Role: ports.RoleSystem, Text: "System " + secret},
		{Role: ports.RoleUser, Text: "User " + secret},
	}
	c.Parts = []prompt.Part{
		{Kind: prompt.PartPresetRole, Item: "sys", Name: "Role", Message: 0, Text: "System " + secret},
		{Kind: prompt.PartPlayerInput, Name: "Player Input", Message: 1, Text: "User " + secret},
	}
	if _, err := rec.Complete(ctx, c, nil); err != nil {
		t.Fatal(err)
	}
	all, err := store.ListAllLLMMessages(ctx)
	if err != nil || len(all) != 1 {
		t.Fatalf("ListAllLLMMessages = (%+v, %v)", all, err)
	}
	row := all[0]
	if len(row.RawRequest) != 0 || len(row.RawResponse) != 0 || row.ParsedText != "" {
		t.Fatalf("raw prompt/reply not redacted: %+v", row)
	}
	if len(row.PromptParts) != 2 {
		t.Fatalf("PromptParts = %+v, want 2 preserved spans", row.PromptParts)
	}
	for _, sp := range row.PromptParts {
		if strings.Contains(string(sp.Kind), secret) || strings.Contains(sp.Item, secret) || strings.Contains(sp.Name, secret) {
			t.Fatalf("PromptParts leaked prompt text: %+v", sp)
		}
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

func TestTransientFailuresRetryUpToThreeTimesAndRecordTotalDuration(t *testing.T) {
	cases := []struct {
		name string
		fail mock.Reply
	}{
		{"429", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429, Detail: "rate limited"}}},
		{"503", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 503, Detail: "unavailable"}}},
		{"err_empty", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrEmpty, FinishReason: "stop"}}},
		{"whitespace_empty", mock.Reply{Text: " \n\t "}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var buf bytes.Buffer
				log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn}))
				m := mock.New().Queue("narration", tc.fail, tc.fail, tc.fail, mock.Reply{Text: "Recovered."})
				r, store := recorderWithClock(m, noEnv, newFakeClock(), log)

				got, err := r.Complete(context.Background(), call(conn()), nil)
				if err != nil || got.Text != "Recovered." {
					t.Fatalf("Complete = (%q, %v), want Recovered.", got.Text, err)
				}
				if len(m.Requests()) != 4 {
					t.Fatalf("attempts = %d, want 4", len(m.Requests()))
				}
				all, _ := store.ListAllLLMMessages(context.Background())
				if len(all) != 1 || all[0].Error != "" || all[0].DurationMS != 14_000 {
					t.Fatalf("recorded rows = %+v, want 1 healthy row with DurationMS=14000", all)
				}
				logged := buf.String()
				if strings.Count(logged, `msg="model call failed, trying again"`) != 3 {
					t.Fatalf("expected 3 retry warnings, got:\n%s", logged)
				}
				if strings.Contains(logged, `msg="provider call failed"`) {
					t.Fatalf("unexpected error log on recovered call:\n%s", logged)
				}
			})
		})
	}
}

func TestRetryAfterOverridesBackoffAndIsCappedAtThirtySeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := mock.New().Queue("narration",
			mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429, RetryAfter: 5 * time.Second}},
			mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 503, RetryAfter: 90 * time.Second}},
			mock.Reply{Text: "Done."},
		)
		r, store := recorderWithClock(m, noEnv, newFakeClock(), nil)
		got, err := r.Complete(context.Background(), call(conn()), nil)
		if err != nil || got.Text != "Done." {
			t.Fatalf("Complete = (%q, %v)", got.Text, err)
		}
		all, _ := store.ListAllLLMMessages(context.Background())
		if len(all) != 1 || all[0].DurationMS != 35_000 {
			t.Fatalf("recorded rows = %+v, want DurationMS=35000", all)
		}
	})
}

func TestNonTransientFailuresAndTimeoutsAreNotRetried(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply mock.Reply
		kind  ports.ModelErrorKind
	}{
		{"401", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 401}}, ports.ErrHTTP},
		{"500", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500}}, ports.ErrHTTP},
		{"plain_error_is_network_not_timeout", mock.Reply{Err: errors.New("upstream failed")}, ports.ErrNetwork},
		{"network", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrNetwork, URL: "http://x", Detail: "down"}}, ports.ErrNetwork},
		{"timeout", mock.Reply{Text: "late", Delay: time.Hour}, ports.ErrTimeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m := mock.New().Queue("narration", tc.reply, mock.Reply{Text: "should not run"})
				r, _ := recorderWithClock(m, noEnv, newFakeClock(), nil)
				c := conn()
				c.CallTimeoutSecs = 10
				_, err := r.Complete(context.Background(), call(c), nil)
				var model *ports.ModelError
				if !errors.As(err, &model) || model.Kind != tc.kind {
					t.Fatalf("got %v, want kind %v", err, tc.kind)
				}
				if len(m.Requests()) != 1 {
					t.Fatalf("attempts = %d, want 1", len(m.Requests()))
				}
			})
		})
	}
}

func TestCallTimeoutAppliesPerAttemptAcrossRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := mock.New().Queue("narration",
			mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429}, Delay: 10 * time.Second},
			mock.Reply{Text: "Second attempt ok.", Delay: 20 * time.Second},
		)
		r, store := recorderWithClock(m, noEnv, newFakeClock(), nil)
		c := conn()
		c.CallTimeoutSecs = 25
		got, err := r.Complete(context.Background(), call(c), nil)
		if err != nil || got.Text != "Second attempt ok." {
			t.Fatalf("Complete = (%q, %v)", got.Text, err)
		}
		all, _ := store.ListAllLLMMessages(context.Background())
		if len(all) != 1 || all[0].DurationMS != 32_000 {
			t.Fatalf("recorded rows = %+v, want DurationMS=32000", all)
		}
	})
}

func TestCancelDuringRetryWaitStopsImmediatelyWithoutRetrying(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := mock.New().Queue("narration",
			mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429}},
			mock.Reply{Text: "Should never run."},
		)
		r, store := recorderWithClock(m, noEnv, newFakeClock(), nil)
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(500 * time.Millisecond)
			cancel()
		}()
		_, err := r.Complete(ctx, call(conn()), nil)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if len(m.Requests()) != 1 {
			t.Fatalf("attempts = %d, want 1", len(m.Requests()))
		}
		all, _ := store.ListAllLLMMessages(context.Background())
		if len(all) != 1 || all[0].DurationMS != 500 {
			t.Fatalf("recorded rows = %+v, want DurationMS=500", all)
		}
	})
}

func TestCompleteAndReadDoesNotDoubleRetryTransientErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rateErr := &ports.ModelError{Kind: ports.ErrHTTP, Status: 429}
		m := mock.New().Queue("narration",
			mock.Reply{Err: rateErr},
			mock.Reply{Err: rateErr},
			mock.Reply{Err: rateErr},
			mock.Reply{Err: rateErr},
			mock.Reply{Text: "fifth should not run"},
		)
		r, store := recorderWithClock(m, noEnv, newFakeClock(), nil)
		_, err := calls.CompleteAndRead(context.Background(), r, call(conn()), func(a calls.Answer) (string, error) {
			return a.Text, nil
		})
		var model *ports.ModelError
		if !errors.As(err, &model) || model.Status != 429 {
			t.Fatalf("got %v, want 429", err)
		}
		if len(m.Requests()) != 4 {
			t.Fatalf("attempts = %d, want 4 (no double retry)", len(m.Requests()))
		}
		all, _ := store.ListAllLLMMessages(context.Background())
		if len(all) != 1 || all[0].DurationMS != 14_000 {
			t.Fatalf("recorded rows = %+v, want 1 row with DurationMS=14000", all)
		}
	})
}

func TestSafeErrorOmitsEchoedPromptAndIsIdempotent(t *testing.T) {
	t.Parallel()
	const sentinel = "SECRET-PROMPT-ECHO-991"
	errs := []error{
		&ports.ModelError{Kind: ports.ErrHTTP, Status: 400, Detail: "invalid request near " + sentinel},
		&ports.ModelError{Kind: ports.ErrHTTP, Status: 200, Detail: "model refused " + sentinel},
		&ports.ModelError{Kind: ports.ErrNetwork, URL: "https://api.example/v1/" + sentinel, Detail: "dial failed " + sentinel},
		&ports.ModelError{Kind: ports.ErrTimeout, ElapsedSecs: 12, TimeoutSecs: 30},
		&ports.ModelError{Kind: ports.ErrEmpty, FinishReason: sentinel},
		&ports.ModelError{Kind: ports.ErrBudgetSpent, Detail: " (" + sentinel + ")"},
		&ports.ModelError{Kind: ports.ErrParse, ExpectedFormat: "a room report", Detail: "got " + sentinel},
		&ports.ModelError{Kind: ports.ErrTooLong},
		&ports.MissingKeyError{Connection: "c", EnvVar: "K", Detail: sentinel},
		&prompt.OverflowError{Requested: 9000, Max: 8192},
		context.Canceled,
		context.DeadlineExceeded,
		&jobspec.CallError{Failure: jobspec.CallRateLimited, Status: 429, Detail: sentinel},
		&jobspec.ReadError{Record: failure.RecordWorld, Err: errors.New(sentinel)},
		errors.New("unexpected " + sentinel),
	}
	for _, err := range errs {
		safe := calls.SafeError(err)
		if safe == "" {
			t.Fatalf("SafeError(%T) returned empty", err)
		}
		if strings.Contains(safe, sentinel) {
			t.Fatalf("SafeError(%T) leaked sentinel: %q", err, safe)
		}
		if again := calls.SafeErrorText("LLM Error: " + safe); again != safe {
			t.Fatalf("SafeErrorText(LLM Error: %q) = %q, want %q", safe, again, safe)
		}
		if again := calls.SafeErrorText(safe); again != safe {
			t.Fatalf("SafeErrorText(%q) = %q, want %q", safe, again, safe)
		}
	}
	if got := calls.SafeErrorText("LLM Error: LLM API returned HTTP 422: you sent " + sentinel); got != "LLM API returned HTTP 422" {
		t.Fatalf("SafeErrorText(HTTP 422) = %q", got)
	}
	if got := calls.SafeErrorText("LLM Error: Failed to parse LLM response as a room report: " + sentinel); got != "Failed to parse LLM response as a room report" {
		t.Fatalf("SafeErrorText(parse) = %q", got)
	}
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{raw: "LLM Error: context canceled", want: "Request canceled"},
		{raw: "context canceled", want: "Request canceled"},
		{raw: `LLM Error: Post "https://api.example/` + sentinel + `": context canceled`, want: "Request canceled"},
		{raw: "LLM Error: context deadline exceeded", want: "Request timed out"},
		{raw: "context deadline exceeded", want: "Request timed out"},
		{raw: `LLM Error: Post "https://api.example/` + sentinel + `": context deadline exceeded`, want: "Request timed out"},
	} {
		if got := calls.SafeErrorText(tc.raw); got != tc.want {
			t.Errorf("SafeErrorText(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestRecordOmitsPromptsAndRedactsErrorsWhenSettingIsOn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shipped := storetest.DefaultShipped()
	shipped.DefaultSettings.StopStoringPrompts = true
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	const promptSentinel = "PROMPT-SENTINEL-ABC"
	const replySentinel = "REPLY-SENTINEL-XYZ"
	m := mock.New().Queue("narration",
		mock.Reply{Text: replySentinel},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 400, Detail: "bad prompt: " + promptSentinel, RawRequest: promptSentinel, RawResponse: replySentinel}},
	)
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, noEnv, nil)

	c := call(conn())
	c.Messages = []ports.Message{{Role: ports.RoleUser, Text: promptSentinel}}
	ans, err := rec.Complete(ctx, c, nil)
	if err != nil || ans.Text != replySentinel {
		t.Fatalf("first call = (%q, %v)", ans.Text, err)
	}
	if _, err := rec.Complete(ctx, c, nil); err == nil {
		t.Fatal("expected second call to fail")
	}

	if _, err := calls.Record(ctx, store, story.LLMMessage{
		Role:           failure.Options,
		Kind:           story.CallOptions,
		ConnectionName: "Main",
		Provider:       "Mock",
		Model:          "m",
		RawRequest:     []byte(promptSentinel),
		RawResponse:    []byte(replySentinel),
		ParsedText:     replySentinel,
		Error:          "LLM Error: LLM API returned HTTP 400: " + promptSentinel,
	}, nil, false); err != nil {
		t.Fatal(err)
	}

	all, err := store.ListAllLLMMessages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("len = %d, want 3", len(all))
	}
	for i, row := range all {
		if len(row.RawRequest) != 0 || len(row.RawResponse) != 0 || row.ParsedText != "" {
			t.Fatalf("row %d retained prompt/reply: %+v", i, row)
		}
		if strings.Contains(row.Error, promptSentinel) || strings.Contains(row.Error, replySentinel) {
			t.Fatalf("row %d leaked sentinel in Error: %q", i, row.Error)
		}
		if row.At.IsZero() || row.Role == "" || row.Kind == "" || row.ConnectionName == "" || row.Model == "" {
			t.Fatalf("row %d lost metadata: %+v", i, row)
		}
	}
	if all[1].Error != "LLM API returned HTTP 400" || all[2].Error != "LLM API returned HTTP 400" {
		t.Fatalf("errors = [%q, %q], want LLM API returned HTTP 400", all[1].Error, all[2].Error)
	}
}

func TestRecordOmitsPromptsAndRedactsErrorsWhenForcedEvenIfSettingIsOff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shipped := storetest.DefaultShipped()
	shipped.DefaultSettings.StopStoringPrompts = false
	store, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	const promptSentinel = "FORCED-PROMPT-SENTINEL"
	const replySentinel = "FORCED-REPLY-SENTINEL"
	m := mock.New().Queue("narration",
		mock.Reply{Text: replySentinel},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 400, Detail: "bad prompt: " + promptSentinel, RawRequest: promptSentinel, RawResponse: replySentinel}},
	)
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, clock{}, noEnv, nil).
		WithForceStopStoringPrompts(true)

	c := call(conn())
	c.Messages = []ports.Message{{Role: ports.RoleUser, Text: promptSentinel}}
	ans, err := rec.Complete(ctx, c, nil)
	if err != nil || ans.Text != replySentinel {
		t.Fatalf("first call = (%q, %v)", ans.Text, err)
	}
	if _, err := rec.Complete(ctx, c, nil); err == nil {
		t.Fatal("expected second call to fail")
	}

	if _, err := calls.Record(ctx, store, story.LLMMessage{
		Role:           failure.Options,
		Kind:           story.CallOptions,
		ConnectionName: "Main",
		Provider:       "Mock",
		Model:          "m",
		RawRequest:     []byte(promptSentinel),
		RawResponse:    []byte(replySentinel),
		ParsedText:     replySentinel,
		Error:          "LLM Error: LLM API returned HTTP 400: " + promptSentinel,
	}, nil, true); err != nil {
		t.Fatal(err)
	}

	all, err := store.ListAllLLMMessages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("len = %d, want 3", len(all))
	}
	for i, row := range all {
		if len(row.RawRequest) != 0 || len(row.RawResponse) != 0 || row.ParsedText != "" {
			t.Fatalf("row %d retained prompt/reply: %+v", i, row)
		}
		if strings.Contains(row.Error, promptSentinel) || strings.Contains(row.Error, replySentinel) {
			t.Fatalf("row %d leaked sentinel in Error: %q", i, row.Error)
		}
	}
	if all[1].Error != "LLM API returned HTTP 400" || all[2].Error != "LLM API returned HTTP 400" {
		t.Fatalf("errors = [%q, %q], want LLM API returned HTTP 400", all[1].Error, all[2].Error)
	}
}

func TestSafeErrorCoversAllRecordsAndKnownParseFormats(t *testing.T) {
	t.Parallel()
	for _, rec := range failure.AllRecords {
		want := "Cannot read " + string(rec)
		if got := calls.SafeError(&jobspec.ReadError{Record: rec, Err: errors.New("SECRET")}); got != want {
			t.Errorf("SafeError(ReadError{%q}) = %q, want %q", rec, got, want)
		}
		if got := calls.SafeErrorText(want); got != want {
			t.Errorf("SafeErrorText(%q) = %q, want %q", want, got, want)
		}
	}
	for _, format := range ports.KnownParseFormats() {
		want := "Failed to parse LLM response as " + format
		if got := calls.SafeError(&ports.ModelError{Kind: ports.ErrParse, ExpectedFormat: format, Detail: "SECRET"}); got != want {
			t.Errorf("SafeError(ModelError{%q}) = %q, want %q", format, got, want)
		}
		if got := calls.SafeErrorText(want + ": SECRET"); got != want {
			t.Errorf("SafeErrorText(%q) = %q, want %q", format, got, want)
		}
	}
}
