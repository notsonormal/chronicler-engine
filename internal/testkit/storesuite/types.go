package storesuite

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// Scenario is one named contract check covering one or more spec requirements.
type scenario struct {
	Name   string
	Covers string
	Run    func(t *testing.T, design memstore.Design)
}

// Group collects related contract scenarios under a reporting group name.
type group struct {
	Name      string
	Scenarios []scenario
}

// forEachBackend runs fn as a subtest for both Memory and SQLite backends.
func forEachBackend(t *testing.T, design memstore.Design, fn func(t *testing.T, env *memstore.Env, b memstore.Backend)) {
	t.Helper()
	forEachBackendWith(t, design, memstore.DefaultShipped(), fn)
}

// forEachBackendWith is forEachBackend with other shipped data.
func forEachBackendWith(t *testing.T, design memstore.Design, shipped ports.Shipped, fn func(t *testing.T, env *memstore.Env, b memstore.Backend)) {
	t.Helper()
	for _, b := range memstore.BothBackends() {
		t.Run(b.Name, func(t *testing.T) {
			fn(t, memstore.OpenEnv(t.Context(), t, design, b, shipped), b)
		})
	}
}
