package llm_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func demoTestPolicy() settings.DemoPolicy {
	return settings.DemoPolicy{
		Enabled: true,
		LockedConnection: settings.Connection{
			ID:       "demo",
			Name:     "Demo (DeepSeek V4.1 Flash)",
			Provider: settings.ProviderOpenRouter,
			Model:    "deepseek/deepseek-v4.1-flash",
		},
		ProviderLabel: "OpenRouter",
		TermsURL:      "https://openrouter.ai/terms",
	}
}

func TestClientBlocksRedirectsAndDisallowedDemoTargets(t *testing.T) {
	t.Parallel()

	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(stubAnswer))
	}))
	defer target.Close()

	var redirectorHits atomic.Int32
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectorHits.Add(1)
		http.Redirect(w, r, target.URL+"/chat/completions", http.StatusTemporaryRedirect)
	}))
	defer redirector.Close()

	policy := demoTestPolicy()
	client := llm.NewWithOptions(
		redirector.Client(),
		llm.WithBlockRedirects(),
		llm.WithDemoPolicy(policy),
		llm.WithLockedBaseURLOverride(redirector.URL),
	)

	_, err := client.Complete(context.Background(), ports.ModelRequest{
		Connection: policy.LockedConnection,
		APIKey:     "demo-secret-key",
		MaxTokens:  32,
		Messages:   []ports.Message{{Role: ports.RoleUser, Text: "hello"}},
	})
	if err == nil {
		t.Fatal("expected redirect to be rejected")
	}
	if !strings.Contains(err.Error(), llm.ErrRedirectsDisabled.Error()) {
		t.Fatalf("expected %q in error, got %v", llm.ErrRedirectsDisabled.Error(), err)
	}
	if redirectorHits.Load() != 1 {
		t.Fatalf("redirector hits = %d, want 1", redirectorHits.Load())
	}
	if targetHits.Load() != 0 {
		t.Fatalf("redirect target received %d request(s), want 0", targetHits.Load())
	}

	// Visitor connection with local/private URL must fail before any network dial.
	_, err = client.Complete(context.Background(), ports.ModelRequest{
		Connection: settings.Connection{
			ID:       "visitor-1",
			Name:     "Visitor",
			Provider: settings.ProviderOpenRouter,
			Model:    "openai/gpt-4o-mini",
			APIKey:   "visitor-key",
			BaseURL:  target.URL,
		},
		APIKey:    "visitor-key",
		MaxTokens: 32,
		Messages:  []ports.Message{{Role: ports.RoleUser, Text: "hello"}},
	})
	if err == nil {
		t.Fatal("expected non-standard visitor URL to be rejected")
	}
	if targetHits.Load() != 0 {
		t.Fatalf("disallowed target received %d request(s), want 0", targetHits.Load())
	}
}
