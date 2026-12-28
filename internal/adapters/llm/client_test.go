package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func TestNewConfiguresSharedPooledTransportWithDialTimeout(t *testing.T) {
	t.Parallel()
	c := New(nil)
	if c.http == nil {
		t.Fatal("expected non-nil http.Client")
	}
	if c.http.Timeout != 0 {
		t.Fatalf("http.Client.Timeout = %v, want 0 so context governs CallTimeoutSecs", c.http.Timeout)
	}
	tr, ok := c.http.Transport.(*http.Transport)
	if !ok || tr == nil {
		t.Fatalf("Transport = %T, want non-nil *http.Transport", c.http.Transport)
	}
	if tr.DialContext == nil {
		t.Fatal("expected explicit DialContext connect timeout")
	}
}

func TestClientReusesSingleConnectionAcrossCalls(t *testing.T) {
	t.Parallel()
	var remoteAddrs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remoteAddrs = append(remoteAddrs, r.RemoteAddr)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`))
	}))
	t.Cleanup(srv.Close)

	client := New(nil)
	req := ports.ModelRequest{
		Connection: settings.Connection{Provider: settings.ProviderOllama, Model: "llama3", BaseURL: srv.URL},
		MaxTokens:  16,
		Messages:   []ports.Message{{Role: ports.RoleUser, Text: "ping"}},
	}
	for range 2 {
		if _, err := client.Complete(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	}
	if len(remoteAddrs) != 2 || remoteAddrs[0] != remoteAddrs[1] {
		t.Fatalf("expected pooled keep-alive reuse, remote addrs = %v", remoteAddrs)
	}
}
