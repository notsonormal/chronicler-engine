package scenarios_test

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/actions.md] SCENARIO: 25
func TestADelayedModelAnswerDoesNotLeaveTheGameBusy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		a.Model.Queue("narration", mock.Reply{Text: "You look around.", Delay: 200 * time.Millisecond})
		rec := a.Post("/action", harness.Command("look around"))
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		synctest.Wait()
		// The call is still waiting for the model: the Game is busy, with the status that says so.
		if got := a.Get("/debug/is_busy").Body.String(); got != "true" {
			t.Fatalf("the Game is not busy during the call: %q", got)
		}
		if body := a.Status(); !strings.Contains(body, `data-status="thinking"`) {
			t.Fatalf("the status is not Generating during the call: %s", body)
		}
		done := make(chan struct{})
		go func() {
			a.Done()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("the Game was still busy after 2 s")
		}
		requireIdle(t, a)
		requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration)
	})
}
