package scenarios_test

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/failure_display.md] SCENARIO: 25
func TestACallThatRunsPastTheCallTimeoutClampsToItsOwnLineWithTheTimesInTheDisclosure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		a.Model.Queue("narration", mock.Reply{Text: "Too late.", Delay: 181 * time.Second})
		a.Act("look")
		a.Done() // the clock is fake: the 180 seconds pass at once
		d := harness.CheckFailed(t, a.Status(), "The language model took too long to answer.",
			"LLM request timed out after 180 s (call timeout: 180 s)")
		if d.Line == failure.Of(failure.Unreachable, "").Line {
			t.Error("the line is the one of an unreachable model")
		}
		if strings.Contains(d.Outside, "180") {
			t.Errorf("the times are outside the disclosure: %s", d.Outside)
		}
	})
}
