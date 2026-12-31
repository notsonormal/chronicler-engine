package settings_test

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func openTestStore(t *testing.T, initial settings.Settings) ports.Store {
	t.Helper()
	store, err := memstore.Open(ports.Options{
		Shipped: ports.Shipped{DefaultSettings: initial},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func defaultTestSettings() settings.Settings {
	return settings.Settings{
		Connections: []settings.Connection{
			{ID: "c1", Name: "Alpha", Provider: settings.ProviderMock, Model: "mock-model-a"},
			{ID: "c2", Name: "Beta", Provider: settings.ProviderMock, Model: "mock-model-b"},
		},
		Slots: settings.ConnectionSlots{
			Narration:  "c1",
			Quantifier: "c1",
		},
		TextCheck: settings.TextCheck{
			Mode:         settings.TextCheckDisabled,
			IgnoredWords: []string{"lore"},
		},
	}
}

func TestConnectionCRUDAndDuplicateNameRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, defaultTestSettings())
	svc := appsettings.New(store, nil)

	added, err := svc.AddConnection(ctx, appsettings.ConnectionInput{
		Name:             "  Gamma  ",
		Provider:         "openrouter",
		Model:            "openai/gpt-4o-mini",
		MaxContextTokens: "16000",
		MaxHistoryTokens: "8000",
		MaxOutputTokens:  "4000",
		CallTimeoutSecs:  "90",
		ReasoningEffort:  "low",
		ProviderOrder:    "deepinfra, , novita",
		PinProviderOrder: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if added.Name != "Gamma" || added.Provider != settings.ProviderOpenRouter ||
		added.MaxContextTokens != 16000 || added.MaxHistoryTokens != 8000 ||
		added.MaxOutputTokens != 4000 || added.CallTimeoutSecs != 90 ||
		added.ReasoningEffort != settings.EffortLow ||
		!slices.Equal(added.ProviderOrder, []string{"deepinfra", "novita"}) || !added.PinProviderOrder {
		t.Fatalf("unexpected added connection: %+v", added)
	}

	if _, err := svc.AddConnection(ctx, appsettings.ConnectionInput{
		Name: "  gamma ", Provider: "openrouter", Model: "m",
	}); !errors.Is(err, errtext.ErrDuplicateName) || !strings.Contains(err.Error(), "gamma") {
		t.Fatalf("expected duplicate error, got %v", err)
	}

	if _, err := svc.AddConnection(ctx, appsettings.ConnectionInput{
		Name: "Bad", Provider: "bogus_provider", Model: "m",
	}); !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "bogus_provider") {
		t.Fatalf("expected unknown backend error, got %v", err)
	}

	edited, err := svc.UpdateConnection(ctx, added.ID, appsettings.ConnectionInput{
		Name:     "Gamma",
		Provider: "ollama",
		Model:    "llama3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if edited.Provider != settings.ProviderOllama || edited.Model != "llama3" ||
		edited.MaxContextTokens != 0 || edited.MaxHistoryTokens != 0 ||
		edited.MaxOutputTokens != 0 || edited.CallTimeoutSecs != 0 ||
		edited.ReasoningEffort != "" || len(edited.ProviderOrder) != 0 || edited.PinProviderOrder {
		t.Fatalf("unexpected edited connection: %+v", edited)
	}

	if _, err := svc.UpdateConnection(ctx, "c2", appsettings.ConnectionInput{
		Name: "Alpha", Provider: "mock", Model: "m",
	}); !errors.Is(err, errtext.ErrDuplicateName) || strings.Contains(err.Error(), "Beta") || !strings.Contains(err.Error(), "Alpha") {
		t.Fatalf("unexpected duplicate edit error: %v", err)
	}

	cases := []struct {
		name  string
		input appsettings.ConnectionInput
		want  string
	}{
		{"context", appsettings.ConnectionInput{Name: "X", Provider: "mock", MaxContextTokens: "0"}, "Context window must be a positive whole number"},
		{"history", appsettings.ConnectionInput{Name: "X", Provider: "mock", MaxHistoryTokens: "-1"}, "History size must be a positive whole number"},
		{"output", appsettings.ConnectionInput{Name: "X", Provider: "mock", MaxOutputTokens: "abc"}, "Max output tokens must be a positive whole number"},
		{"timeout", appsettings.ConnectionInput{Name: "X", Provider: "mock", CallTimeoutSecs: "0"}, "Timeout must be a positive whole number of seconds"},
		{"effort", appsettings.ConnectionInput{Name: "X", Provider: "mock", ReasoningEffort: "turbo"}, "Reasoning effort must be one of the listed values"},
	}
	for _, tc := range cases {
		if _, err := svc.AddConnection(ctx, tc.input); !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want substring %q", tc.name, err, tc.want)
		}
	}
}

func TestSlotsAndDeleteConnectionRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, defaultTestSettings())
	svc := appsettings.New(store, nil)

	if err := svc.SetNarrator(ctx, "missing"); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing narrator, got %v", err)
	}
	if err := svc.SetQuantifier(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	cfg, err := svc.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Slots.Options, cfg.Slots.Impersonate = "c1", "c2"
	if err := store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	if err := svc.DeleteConnection(ctx, "c1"); !errors.Is(err, errtext.ErrInUse) || !strings.Contains(err.Error(), "Narrator") {
		t.Fatalf("expected narrator in-use refusal, got %v", err)
	}
	if err := svc.DeleteConnection(ctx, "c2"); !errors.Is(err, errtext.ErrInUse) || !strings.Contains(err.Error(), "Quantifier") {
		t.Fatalf("expected quantifier in-use refusal, got %v", err)
	}
	cfg, _ = svc.Get(ctx)
	if cfg.Slots.Options != "c1" || cfg.Slots.Impersonate != "c2" {
		t.Fatalf("refused delete altered optional slots: %+v", cfg.Slots)
	}

	if err := svc.SetQuantifier(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteConnection(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	cfg, _ = svc.Get(ctx)
	if len(cfg.Connections) != 1 || cfg.Slots.Impersonate != "" {
		t.Fatalf("after deleting c2: %+v", cfg)
	}
	if err := svc.DeleteConnection(ctx, "c1"); !errors.Is(err, errtext.ErrInUse) || !strings.Contains(err.Error(), "Cannot delete the last connection") {
		t.Fatalf("expected last connection refusal, got %v", err)
	}
}

func TestDeletingAConnectionThatOnlyTheObjectiveCheckUsesEmptiesItsSlot(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := appsettings.New(openTestStore(t, defaultTestSettings()), nil)

	if err := svc.SetObjectiveCheck(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteConnection(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	cfg, err := svc.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Connections) != 1 || cfg.Slots.ObjectiveCheck != "" {
		t.Fatalf("after deleting c2: %+v", cfg)
	}
	if conn, ok := cfg.SlotConnection(preset.ObjectiveCheck); !ok || conn.ID != "c1" {
		t.Fatalf("Objective check Connection = %q (%v), want c1", conn.ID, ok)
	}
}

func TestSetTextCheckModeRefusesInvalidValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, defaultTestSettings())
	svc := appsettings.New(store, nil)

	for _, mode := range []string{"spell", "grammar", "spell_grammar", "disabled"} {
		if err := svc.SetTextCheckMode(ctx, mode); err != nil {
			t.Fatalf("SetTextCheckMode(%q) failed: %v", mode, err)
		}
		cfg, _ := svc.Get(ctx)
		if string(cfg.TextCheck.Mode) != mode || !slices.Equal(cfg.TextCheck.IgnoredWords, []string{"lore"}) {
			t.Fatalf("after %q got %+v", mode, cfg.TextCheck)
		}
	}
	for _, bad := range []string{"", "off", "Disabled", "bogus"} {
		if err := svc.SetTextCheckMode(ctx, bad); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("SetTextCheckMode(%q) = %v, want ErrInvalidInput", bad, err)
		}
	}
	cfg, _ := svc.Get(ctx)
	if cfg.TextCheck.Mode != settings.TextCheckDisabled {
		t.Fatalf("invalid save altered mode: %q", cfg.TextCheck.Mode)
	}
}

func TestMissingAPIKeysAndConnectionTestService(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	initial := settings.Settings{
		Connections: []settings.Connection{
			{ID: "go", Name: "Keyless Go", Provider: settings.ProviderOpenCodeGo, Model: "m", BaseURL: "https://proxy.example/v1"},
			{ID: "mock", Name: "Local Mock", Provider: settings.ProviderMock, Model: "mock-model-a"},
		},
		Slots: settings.ConnectionSlots{Narration: "go", Quantifier: "mock"},
	}
	store := openTestStore(t, initial)
	env := func(name string) string {
		if name == "OPENROUTER_API_KEY" {
			return "env-or-key"
		}
		return ""
	}
	svc := appsettings.New(store, env)

	warnings := appsettings.MissingAPIKeys(initial, env, calls.DemoKey{})
	if len(warnings) != 1 || warnings[0].ConnectionID != "go" || !strings.Contains(warnings[0].Message, "Keyless Go") {
		t.Fatalf("warnings = %+v", warnings)
	}

	var captured settings.Connection
	var capturedKey string
	model := mock.New()
	modelCalls := 0
	factory := func(c settings.Connection) (ports.Model, error) {
		modelCalls++
		captured = c
		return modelFunc(func(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
			capturedKey = req.APIKey
			return model.Complete(ctx, req)
		}), nil
	}
	tester := appsettings.NewTestService(svc, factory, env)

	_, res, err := tester.TestSaved(ctx, "mock")
	if err != nil || res.ModelName != "mock-model-a" || res.BackendName != "Mock" {
		t.Fatalf("TestSaved = (%+v, %v)", res, err)
	}
	if rows, _ := store.ListAllLLMMessages(ctx); len(rows) != 0 {
		t.Fatalf("connection test recorded LLM messages: %+v", rows)
	}

	modelCalls = 0
	if _, err := tester.TestInput(ctx, appsettings.ConnectionInput{
		Name: "Attack", Provider: "openrouter", Model: "m", BaseURL: "https://attacker.example/v1",
	}); err == nil || !strings.Contains(err.Error(), "no API key") || modelCalls != 0 {
		t.Fatalf("expected missing key before provider call: calls=%d err=%v", modelCalls, err)
	}

	res, err = tester.TestInput(ctx, appsettings.ConnectionInput{
		Name: "Probe", Provider: "openrouter", Model: "typed-model",
		MaxOutputTokens: "4000", CallTimeoutSecs: "90", ReasoningEffort: "low",
		ProviderOrder: "deepinfra", PinProviderOrder: true,
	})
	if err != nil || res.ModelName != "typed-model" || capturedKey != "env-or-key" ||
		captured.MaxOutputTokens != 4000 || captured.CallTimeoutSecs != 90 ||
		captured.ReasoningEffort != settings.EffortLow || !slices.Equal(captured.ProviderOrder, []string{"deepinfra"}) ||
		!captured.PinProviderOrder {
		t.Fatalf("TestInput = (%+v, %v), captured=%+v key=%q", res, err, captured, capturedKey)
	}
	cfg, _ := svc.Get(ctx)
	if len(cfg.Connections) != 2 {
		t.Fatalf("TestInput mutated saved connections: %+v", cfg.Connections)
	}

	budgetTester := appsettings.NewTestService(svc, func(settings.Connection) (ports.Model, error) {
		return modelFunc(func(context.Context, ports.ModelRequest) (ports.ModelReply, error) {
			return ports.ModelReply{}, &ports.ModelError{Kind: ports.ErrBudgetSpent}
		}), nil
	}, env)
	if _, res, err := budgetTester.TestSaved(ctx, "mock"); err != nil || res.ModelName != "mock-model-a" {
		t.Fatalf("budget spent test = (%+v, %v)", res, err)
	}

	failTester := appsettings.NewTestService(svc, func(settings.Connection) (ports.Model, error) {
		return modelFunc(func(context.Context, ports.ModelRequest) (ports.ModelReply, error) {
			return ports.ModelReply{}, &ports.ModelError{Kind: ports.ErrHTTP, Status: 502, Detail: "bad gateway"}
		}), nil
	}, env)
	if _, _, err := failTester.TestSaved(ctx, "mock"); err == nil || !strings.Contains(err.Error(), "bad gateway") {
		t.Fatalf("failing test = %v", err)
	}
	if rows, _ := store.ListAllLLMMessages(ctx); len(rows) != 0 {
		t.Fatalf("failing connection test recorded LLM messages: %+v", rows)
	}

	errSvc := appsettings.New(&failingSettingsStore{Store: store, err: errors.New("settings read failed")}, env)
	errTester := appsettings.NewTestService(errSvc, factory, env)
	if _, err := errTester.TestInput(ctx, appsettings.ConnectionInput{
		ConnectionID: "mock", Name: "Local Mock", Provider: "mock", Model: "mock-model-a",
	}); err == nil || !strings.Contains(err.Error(), "settings read failed") {
		t.Fatalf("TestInput settings error = %v, want settings read failed", err)
	}
}

func TestAConnectionWithStructuredAnswersPassesItsTestOnlyWhenTheAnswerFollowsTheSchema(t *testing.T) {
	t.Parallel()
	refusal := &ports.ModelError{Kind: ports.ErrHTTP, Status: 400, Detail: "response_format is unavailable"}
	for name, tc := range map[string]struct {
		structured bool
		reply      string
		cut        bool
		err        error
		wantError  string
	}{
		"the schema held":                   {structured: true, reply: `{"word":"Yes"}`},
		"the schema was ignored":            {structured: true, reply: "Yes", wantError: "did not follow the JSON schema"},
		"other JSON":                        {structured: true, reply: `{"answer":"Yes"}`, wantError: "did not follow the JSON schema"},
		"the schema was refused":            {structured: true, err: refusal, wantError: "response_format is unavailable"},
		"the answer was cut":                {structured: true, reply: `{"wo`, cut: true, wantError: "longer than its size limit"},
		"no answer to judge":                {structured: true, err: &ports.ModelError{Kind: ports.ErrBudgetSpent}, wantError: "token budget"},
		"off, so a plain word is an answer": {reply: "Yes"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			tester := appsettings.NewTestService(nil, func(settings.Connection) (ports.Model, error) {
				return modelFunc(func(_ context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
					if req.Schema == nil {
						t.Error("the test sent no schema")
					}
					return ports.ModelReply{Text: tc.reply, StoppedAtLimit: tc.cut}, tc.err
				}), nil
			}, nil)
			_, err := tester.TestConnection(t.Context(), settings.Connection{
				ID: "c", Name: "C", Provider: settings.ProviderMock, Model: "m", StructuredAnswers: tc.structured,
			})
			if tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("error = %v, want %q", err, tc.wantError)
			}
		})
	}
}

func TestConnectionTestTimeoutUsesSynctest(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		store := openTestStore(t, defaultTestSettings())
		svc := appsettings.New(store, nil)
		tester := appsettings.NewTestService(svc, func(settings.Connection) (ports.Model, error) {
			return modelFunc(func(ctx context.Context, _ ports.ModelRequest) (ports.ModelReply, error) {
				<-ctx.Done()
				return ports.ModelReply{}, ctx.Err()
			}), nil
		}, nil)
		start := time.Now()
		_, err := tester.TestConnection(context.Background(), settings.Connection{
			ID: "slow", Name: "Slow", Provider: settings.ProviderMock, Model: "m", CallTimeoutSecs: 15,
		})
		var modelErr *ports.ModelError
		if !errors.As(err, &modelErr) || modelErr.Kind != ports.ErrTimeout || modelErr.TimeoutSecs != 15 {
			t.Fatalf("expected timeout ModelError, got %v", err)
		}
		if time.Since(start) != 15*time.Second {
			t.Fatalf("elapsed = %v, want 15s", time.Since(start))
		}
	})
}

type modelFunc func(context.Context, ports.ModelRequest) (ports.ModelReply, error)

func (f modelFunc) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	return f(ctx, req)
}

type failingSettingsStore struct {
	ports.Store
	err error
}

func (f *failingSettingsStore) Settings(context.Context) (settings.Settings, error) {
	return settings.Settings{}, f.err
}

var _ ident.ConnectionID

type interruptedStore struct {
	ports.Store
	once      sync.Once
	interrupt func()
}

func (s *interruptedStore) Settings(ctx context.Context) (settings.Settings, error) {
	cfg, err := s.Store.Settings(ctx)
	s.once.Do(s.interrupt)
	return cfg, err
}

func TestAPresetMadeTheDefaultWhileAConnectionIsAddedIsKept(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	inner, err := memstore.Open(ports.Options{Shipped: storetest.DefaultShipped()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inner.Close() })
	custom := preset.Preset{ID: "mine", Name: "Mine", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}}
	if err := inner.SavePreset(ctx, custom); err != nil {
		t.Fatal(err)
	}

	store := &interruptedStore{Store: inner}
	svc := appsettings.New(store, nil)
	made := make(chan error, 1)
	store.interrupt = func() {
		go func() { made <- svc.SetModeDefault(ctx, world.ModeNovel, custom.ID) }()
		// Let the other goroutine run until it has to wait, or ends because nothing makes it wait.
		for range 10_000 {
			runtime.Gosched()
		}
	}
	if _, err := svc.AddConnection(ctx, appsettings.ConnectionInput{Name: "New", Provider: "mock", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	if err := <-made; err != nil {
		t.Fatal(err)
	}
	cfg, err := inner.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.ModeDefaults[world.ModeNovel].System; got != custom.ID {
		t.Errorf("the default System preset = %q, want %q", got, custom.ID)
	}
	if !slices.ContainsFunc(cfg.Connections, func(c settings.Connection) bool { return c.Name == "New" }) {
		t.Errorf("the new Connection is lost: %+v", cfg.Connections)
	}
}

func TestForcedStopStoringPromptsRefusesEnablingStorageAndAllowsPurge(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, defaultTestSettings())
	if _, err := store.RecordCall(ctx, story.LLMMessage{
		Role:       failure.Narrator,
		Kind:       story.CallNarration,
		Provider:   "Mock",
		Model:      "m",
		RawRequest: []byte(`{"prompt":"secret"}`),
		ParsedText: "secret",
		At:         time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	svc := appsettings.New(store, nil).WithForceStopStoringPrompts(true)
	if _, err := svc.SetPromptStorage(ctx, false, false); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("SetPromptStorage(false, false) = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.SetPromptStorage(ctx, true, false); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("SetPromptStorage(true, false) = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.SetPromptStorage(ctx, true, true); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("SetPromptStorage(true, true) = %v, want ErrInvalidInput", err)
	}
	cfg, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.StopStoringPrompts {
		t.Fatal("DB StopStoringPrompts mutated to true when forced off")
	}
	purged, err := svc.PurgeStoredPrompts(ctx)
	if err != nil || purged != 1 {
		t.Fatalf("PurgeStoredPrompts = (%d, %v), want (1, nil)", purged, err)
	}
}

func TestConnectionTestRedactsLockedDemoAPIKeyOnNonLimitErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const demoSecret = "sk-demo-secret-echoed-by-upstream"
	demo := calls.DemoKey{
		Policy: settings.DemoPolicy{
			Enabled: true,
			LockedConnection: settings.Connection{
				ID: "demo", Name: "Demo", Provider: settings.ProviderOpenRouter, Model: "m",
			},
			ProviderLabel: "OpenRouter",
			TermsURL:      "https://openrouter.ai/terms",
			PrivacyURL:    "https://openrouter.ai/privacy",
		},
		APIKey: func() string { return demoSecret },
	}
	store := openTestStore(t, settings.Settings{
		Connections: []settings.Connection{demo.Policy.LockedConnection},
		Slots:       settings.ConnectionSlots{Narration: "demo", Quantifier: "demo"},
	})
	svc := appsettings.New(store, nil)

	httpTester := appsettings.NewTestService(svc, func(settings.Connection) (ports.Model, error) {
		return modelFunc(func(context.Context, ports.ModelRequest) (ports.ModelReply, error) {
			return ports.ModelReply{}, &ports.ModelError{
				Kind:        ports.ErrHTTP,
				Status:      500,
				Detail:      "upstream echoed Authorization: Bearer " + demoSecret,
				RawRequest:  demoSecret,
				RawResponse: demoSecret,
			}
		}), nil
	}, nil).WithDemo(demo)

	_, _, err := httpTester.TestSaved(ctx, "demo")
	if err == nil {
		t.Fatal("expected error from HTTP 500")
	}
	if strings.Contains(err.Error(), demoSecret) {
		t.Fatalf("locked demo error leaked API key: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in error detail, got %v", err)
	}
	if safe := calls.SafeError(err); safe != "LLM API returned HTTP 500" {
		t.Fatalf("SafeError = %q, want %q", safe, "LLM API returned HTTP 500")
	}
}

func TestBrowserStorageModeRefusesEnablingTextCheck(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, defaultTestSettings())
	svc := appsettings.New(store, nil).WithBrowserStorageMode(true)

	for _, mode := range []string{"spell", "grammar", "spell_grammar"} {
		if err := svc.SetTextCheckMode(ctx, mode); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("SetTextCheckMode(%q) = %v, want ErrInvalidInput", mode, err)
		}
	}
	if err := svc.SetTextCheckMode(ctx, "disabled"); err != nil {
		t.Fatalf("SetTextCheckMode(disabled) = %v, want nil", err)
	}
	cfg, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TextCheck.Mode != settings.TextCheckDisabled {
		t.Fatalf("TextCheck.Mode = %q, want disabled", cfg.TextCheck.Mode)
	}
}
