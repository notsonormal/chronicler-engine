package storesuite

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type scenario struct {
	Name string
	Run  func(t *testing.T, design storetest.Design)
}

type group struct {
	Name      string
	Scenarios []scenario
}

func forEachBackend(t *testing.T, design storetest.Design, fn func(t *testing.T, env *storetest.Env, b storetest.Backend)) {
	t.Helper()
	forEachBackendWith(t, design, storetest.DefaultShipped(), fn)
}

func forEachBackendWith(t *testing.T, design storetest.Design, shipped ports.Shipped, fn func(t *testing.T, env *storetest.Env, b storetest.Backend)) {
	t.Helper()
	for _, b := range storetest.BothBackends() {
		t.Run(b.Name, func(t *testing.T) {
			fn(t, storetest.OpenEnv(t.Context(), t, design, b, shipped), b)
		})
	}
}
