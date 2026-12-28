package bootstrap

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
)

// releaseWait is how long a release waits for its held call. It is as long as a browser
// test waits for a check, so a release of a call that never comes fails with this reason.
const releaseWait = 5 * time.Second

// mockControl is the test control of an engine that runs a mock script. It listens on a
// loopback port of its own, so the engine's own HTTP server has no route for tests.
//
//	POST /release?kind=narration     lets the oldest held reply of that kind answer
type mockControl struct {
	model  *mock.Model
	server *http.Server
}

func startMockControl(model *mock.Model, log *slog.Logger) (*mockControl, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	c := &mockControl{model: model}
	routes := http.NewServeMux()
	routes.HandleFunc("POST /release", c.release)
	c.server = &http.Server{Handler: routes, ReadHeaderTimeout: 10 * time.Second}
	log.Info("mock control", "addr", listener.Addr().String())
	go func() { _ = c.server.Serve(listener) }()
	return c, nil
}

// Close stops the listener and ends the requests that wait on it.
func (c *mockControl) Close() error { return c.server.Close() }

func (c *mockControl) release(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		http.Error(w, "release needs a kind", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), releaseWait)
	defer cancel()
	if err := c.model.Release(ctx, kind); err != nil {
		http.Error(w, err.Error(), http.StatusGatewayTimeout)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
