// Package shippeddata loads the shipped data folder for tests, adding a mock
// Connection where a test needs one.
package shippeddata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func mockConnectionsJSON(apiKey string) string {
	conn := settings.Connection{
		ID: "mock", Name: "Mock", Provider: settings.ProviderMock, Model: "mock-1", APIKey: apiKey,
		MaxContextTokens: 32768, ReasoningEffort: settings.EffortLow, StructuredAnswers: true,
	}
	raw, err := json.MarshalIndent(map[string]any{
		"connections":              []settings.Connection{conn},
		"narration_connection_id":  "mock",
		"quantifier_connection_id": "mock",
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(raw) + "\n"
}

// WithMockConnection fills a mock Connection, and its slots, when shipped holds none.
func WithMockConnection(shipped ports.Shipped) ports.Shipped {
	if len(shipped.DefaultSettings.Connections) > 0 {
		return shipped
	}
	shipped.DefaultSettings.Connections = []settings.Connection{{
		ID: "mock", Name: "Mock", Provider: settings.ProviderMock, Model: "mock-1",
		MaxContextTokens: 32768, ReasoningEffort: settings.EffortLow, StructuredAnswers: true,
	}}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{Narration: "mock", Quantifier: "mock"}
	return shipped
}

// LoadShipped loads a data folder with a mock Connection.
func LoadShipped(t testing.TB, dir string) ports.Shipped {
	t.Helper()
	shipped, err := datafiles.LoadShipped(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	return WithMockConnection(shipped)
}

// LoadShippedDirs loads data folders with a mock Connection in the first.
func LoadShippedDirs(t testing.TB, dirs []string) ports.Shipped {
	t.Helper()
	shipped, err := datafiles.LoadShippedDirs(dirs)
	if err != nil {
		t.Fatal(err)
	}
	return WithMockConnection(shipped)
}

// WriteMockConnections writes connections.json with a mock Connection.
func WriteMockConnections(t testing.TB, dir, apiKey string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "connections.json"), []byte(mockConnectionsJSON(apiKey)), 0o600); err != nil {
		t.Fatal(err)
	}
}
