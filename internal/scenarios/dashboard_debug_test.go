package scenarios_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func debugStateJSON(t *testing.T, a *harness.App) map[string]any {
	t.Helper()
	rec := a.Get("/debug/state")
	if rec.Code != 200 {
		t.Fatalf("GET /debug/state = %d: %s", rec.Code, rec.Body)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode /debug/state: %v (%s)", err, rec.Body)
	}
	return out
}

// [docs/specs/dashboard.md] SCENARIO: 6
func TestDebugStateNamesAStepOnlyWhileAJobRuns(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	idle := debugStateJSON(t, a)
	if idle["generation_status"] != "Idle" || idle["step"] != nil {
		t.Fatalf("idle state: %+v", idle)
	}

	release := a.Held("look", mock.Reply{Text: "You look around."})
	busy := debugStateJSON(t, a)
	if busy["generation_status"] != "Busy" || busy["step"] != "Narrating" {
		t.Fatalf("busy state: %+v", busy)
	}
	release()
	a.Done()

	a.Model.Queue("narration", mock.Reply{Err: errors.New("connection refused")})
	a.Run("fail")
	failed := debugStateJSON(t, a)
	failedMap, _ := failed["generation_status"].(map[string]any)
	failedBody, _ := failedMap["Failed"].(map[string]any)
	if failedBody == nil || failedBody["kind"] != "Unreachable" || failed["step"] != nil {
		t.Fatalf("failed state: %+v", failed)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 7
func TestDebugStateAnswers500OnStorageFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("Story", errors.New("story table unreadable"))
	rec := a.Get("/debug/state")
	if rec.Code != 500 {
		t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body)
	}
}
