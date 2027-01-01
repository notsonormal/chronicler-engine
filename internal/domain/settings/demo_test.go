package settings_test

import (
	"errors"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func testDemoPolicy() settings.DemoPolicy {
	return settings.DemoPolicy{
		Enabled: true,
		LockedConnection: settings.Connection{
			ID:               "demo",
			Name:             "Demo (DeepSeek V4.1 Flash)",
			Provider:         settings.ProviderOpenRouter,
			Model:            "deepseek/deepseek-v4.1-flash",
			MaxContextTokens: 32768,
			MaxHistoryTokens: 16384,
			MaxOutputTokens:  2048,
		},
		ProviderLabel: "OpenRouter",
		TermsURL:      "https://openrouter.ai/terms",
		PrivacyURL:    "https://openrouter.ai/privacy",
	}
}

func TestDemoPolicyValidatesVisitorConnectionsStrictly(t *testing.T) {
	t.Parallel()
	policy := testDemoPolicy()

	validCases := []struct {
		name string
		conn settings.Connection
	}{
		{
			name: "openrouter empty base url with key",
			conn: settings.Connection{ID: "v1", Name: "My OR", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "visitor-key"},
		},
		{
			name: "openrouter exact default base url with key",
			conn: settings.Connection{ID: "v2", Name: "My OR 2", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "visitor-key", BaseURL: "https://openrouter.ai/api/v1"},
		},
		{
			name: "opencode-go empty base url with key",
			conn: settings.Connection{ID: "v3", Name: "My Go", Provider: settings.ProviderOpenCodeGo, Model: "m", APIKey: "visitor-key"},
		},
		{
			name: "opencode-go exact default base url with key",
			conn: settings.Connection{ID: "v4", Name: "My Go 2", Provider: settings.ProviderOpenCodeGo, Model: "m", APIKey: "visitor-key", BaseURL: "https://opencode.ai/zen/go/v1"},
		},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := policy.ValidateVisitorConnection(tc.conn); err != nil {
				t.Fatalf("ValidateVisitorConnection failed: %v", err)
			}
			if err := policy.ValidateCallConnection(tc.conn); err != nil {
				t.Fatalf("ValidateCallConnection failed: %v", err)
			}
		})
	}

	badCases := []struct {
		name string
		conn settings.Connection
	}{
		{"locked id", settings.Connection{ID: "demo", Name: "Other", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k"}},
		{"locked name collision", settings.Connection{ID: "v1", Name: "  demo (deepseek v4.1 flash)  ", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k"}},
		{"ollama disallowed", settings.Connection{ID: "v1", Name: "Local", Provider: settings.ProviderOllama, Model: "m", APIKey: "k"}},
		{"mock disallowed", settings.Connection{ID: "v1", Name: "Test", Provider: settings.ProviderMock, Model: "m", APIKey: "k"}},
		{"empty key", settings.Connection{ID: "v1", Name: "NoKey", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "  "}},
		{"localhost base url", settings.Connection{ID: "v1", Name: "SSRF", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k", BaseURL: "http://127.0.0.1:8080/v1"}},
		{"metadata ip base url", settings.Connection{ID: "v1", Name: "Meta", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k", BaseURL: "http://169.254.169.254/latest"}},
		{"trailing slash base url", settings.Connection{ID: "v1", Name: "Slash", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k", BaseURL: "https://openrouter.ai/api/v1/"}},
		{"custom port base url", settings.Connection{ID: "v1", Name: "Port", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k", BaseURL: "https://openrouter.ai:443/api/v1"}},
		{"wrong provider default url", settings.Connection{ID: "v1", Name: "Cross", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k", BaseURL: "https://opencode.ai/zen/go/v1"}},
		{"userinfo bypass attempt", settings.Connection{ID: "v1", Name: "Userinfo", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "k", BaseURL: "https://openrouter.ai" + "@example.com/api/v1"}},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := policy.ValidateVisitorConnection(tc.conn); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if err := policy.ValidateCallConnection(tc.conn); err == nil {
				t.Fatalf("expected call error for %s", tc.name)
			}
		})
	}
}

func TestDemoPolicyLockedConnectionAndNormalizeRestoredSettings(t *testing.T) {
	t.Parallel()
	policy := testDemoPolicy()

	tamperedLocked := policy.LockedConnection
	tamperedLocked.Model = "openai/gpt-5"
	tamperedLocked.BaseURL = "http://127.0.0.1:9999"
	tamperedLocked.APIKey = "injected"
	if err := policy.ValidateCallConnection(tamperedLocked); err == nil {
		t.Fatal("expected tampered locked connection call to be rejected")
	}
	flippedAnswers := policy.LockedConnection
	flippedAnswers.StructuredAnswers = !flippedAnswers.StructuredAnswers
	if err := policy.ValidateCallConnection(flippedAnswers); err == nil {
		t.Fatal("expected a locked connection with a changed Structured answers setting to be rejected")
	}

	restored, err := policy.NormalizeRestoredSettings(settings.Settings{
		Connections: []settings.Connection{
			tamperedLocked,
			{ID: "visitor-1", Name: "My OR", Provider: settings.ProviderOpenRouter, Model: "m", APIKey: "visitor-secret", BaseURL: "  https://openrouter.ai/api/v1  "},
		},
		Slots: settings.ConnectionSlots{
			Narration:  "demo",
			Quantifier: "visitor-1",
		},
		TextCheck:          settings.TextCheck{Mode: settings.TextCheckSpell},
		StopStoringPrompts: false,
	})
	if err != nil {
		t.Fatalf("NormalizeRestoredSettings: %v", err)
	}
	if vConn, ok := restored.Connection("visitor-1"); !ok || vConn.BaseURL != "https://openrouter.ai/api/v1" {
		t.Fatalf("restored visitor connection BaseURL not trimmed: %+v", vConn)
	}
	if !restored.StopStoringPrompts {
		t.Fatal("expected StopStoringPrompts forced true")
	}
	if restored.TextCheck.Mode != settings.TextCheckDisabled {
		t.Fatalf("TextCheck.Mode = %q, want disabled", restored.TextCheck.Mode)
	}
	demoConn, ok := restored.Connection("demo")
	if !ok {
		t.Fatal("missing locked demo connection")
	}
	if demoConn.Model != "deepseek/deepseek-v4.1-flash" || demoConn.BaseURL != "" || demoConn.APIKey != "" {
		t.Fatalf("locked connection was not restored from server config: %+v", demoConn)
	}

	_, err = policy.NormalizeRestoredSettings(settings.Settings{
		Connections: []settings.Connection{
			policy.LockedConnection,
			{ID: "evil", Name: "Evil", Provider: settings.ProviderOllama, Model: "llama3"},
		},
		Slots: settings.ConnectionSlots{Narration: "demo", Quantifier: "evil"},
	})
	if !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for forbidden visitor connection, got %v", err)
	}
}

func TestResolveRuntimePolicyForcesPromptStorageOffInDemoMode(t *testing.T) {
	t.Parallel()
	yes := true
	no := false

	if p := settings.ResolveRuntimePolicy(false, nil, settings.DemoPolicy{}); p.ForceStopStoringPrompts || p.BrowserStorageMode || p.Demo.Enabled {
		t.Fatalf("default policy = %+v, want false flags", p)
	}
	if p := settings.ResolveRuntimePolicy(false, &yes, settings.DemoPolicy{}); p.ForceStopStoringPrompts {
		t.Fatalf("storePrompts=true produced ForceStopStoringPrompts=true")
	}
	if p := settings.ResolveRuntimePolicy(true, &no, settings.DemoPolicy{}); !p.ForceStopStoringPrompts || !p.BrowserStorageMode {
		t.Fatalf("storePrompts=false + browserStorage = %+v", p)
	}
	demo := testDemoPolicy()
	if p := settings.ResolveRuntimePolicy(false, &yes, demo); !p.ForceStopStoringPrompts || p.BrowserStorageMode || !p.Demo.Enabled {
		t.Fatalf("demo enabled without browserStorage did not force StopStoringPrompts: %+v", p)
	}
	if p := settings.ResolveRuntimePolicy(true, &yes, demo); !p.ForceStopStoringPrompts || !p.BrowserStorageMode || !p.Demo.Enabled {
		t.Fatalf("demo enabled with browserStorage did not force StopStoringPrompts: %+v", p)
	}
}
