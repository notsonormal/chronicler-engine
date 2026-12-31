package scenarios_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	pendingRe    = regexp.MustCompile(`(?s)<div class="log-entry input" data-pending="input">(.*?)<span class="text">(.*?)</span></div>`)
	entryClassRe = regexp.MustCompile(`<div class="log-entry ([a-z]+)[ "]`)
)

func classes(log string) []string {
	var out []string
	for _, m := range entryClassRe.FindAllStringSubmatch(log, -1) {
		out = append(out, m[1])
	}
	return out
}

// [docs/specs/dashboard.md] SCENARIO: 19
func TestWhileAJobHasNotSavedItsTypedActionTheStoryLogEndsWithAPendingInputRow(t *testing.T) {
	t.Parallel()
	t.Run("a typed Action", pendingRowUntilTheSave)
	t.Run("no typed Action", noPendingRowWithoutAnAction)
	t.Run("impersonate", noPendingRowForImpersonate)
	t.Run("options", noPendingRowForOptions)
	t.Run("a stop", pendingRowEndsWithAStop)
}

func pendingRowUntilTheSave(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look around."})
	log := a.Screen("story-log")
	pending := pendingRe.FindStringSubmatch(log)
	if pending == nil || strings.TrimSpace(pending[2]) != "look" || !strings.Contains(pending[1], `class="action-btn edit-btn"`) ||
		!regexp.MustCompile(`<button class="action-btn edit-btn"[^>]*aria-label="Edit" disabled>`).MatchString(pending[1]) ||
		strings.Contains(pending[0], "data-id") {
		t.Fatalf("the pending row: %q in %s", pending, log)
	}
	if got := classes(log); got[len(got)-1] != "input" || strings.LastIndex(log, "data-pending") < strings.LastIndex(log, `class="log-entry`) {
		t.Fatalf("the story log does not end with the pending row: %v", got)
	}
	if a.Inputs() != 0 {
		t.Fatalf("the story holds a saved Input: %+v", a.Rows())
	}

	gate := make(chan struct{})
	quantifying := make(chan struct{})
	a.Model.Queue("quantifier", mock.Reply{Text: "{}", Gate: gate, Started: quantifying})
	release()
	<-quantifying
	log = a.Screen("story-log")
	if strings.Contains(log, "data-pending") {
		t.Errorf("a pending row stays after the save: %s", log)
	}
	got := classes(log)
	if len(got) < 3 || got[len(got)-2] != "input" || got[len(got)-1] != "narration" ||
		!strings.Contains(log, "look") || !strings.Contains(log, "You look around.") {
		t.Errorf("the saved Input and its Narration: %v in %s", got, log)
	}
	close(gate)
	a.Done()
}

func noPendingRowWithoutAnAction(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.AppendInput("look")
	release := a.Held("", mock.Reply{Text: "You look around."})
	if log := a.Screen("story-log"); strings.Contains(log, "data-pending") {
		t.Errorf("a pending row for a Job with no Action: %s", log)
	}
	release()
	a.Done()

}

func noPendingRowForImpersonate(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("/impersonate", mock.Reply{Text: "I check the lock."})
	if log := a.Screen("story-log"); strings.Contains(log, "data-pending") {
		t.Errorf("a pending row for /impersonate: %s", log)
	}
	release()
	a.Done()
}

func noPendingRowForOptions(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.AppendInput("look")
	gate, started := make(chan struct{}), make(chan struct{})
	a.Model.Queue("options", mock.Reply{Text: "{}", Gate: gate, Started: started})
	a.Act("/options")
	<-started
	if log := a.Screen("story-log"); strings.Contains(log, "data-pending") {
		t.Errorf("a pending row for /options: %s", log)
	}
	close(gate)
	a.Done()
}

func pendingRowEndsWithAStop(t *testing.T) {
	t.Parallel()
	b := harness.New(t)
	release := b.Held("look", mock.Reply{Text: "You look around."})
	if !strings.Contains(b.Screen("story-log"), "data-pending") {
		t.Fatal("no pending row before the stop")
	}
	if rec := b.Post("/status/reset-busy", harness.Command("")); rec.Body.String() != "reset" {
		t.Fatalf("the stop answered %q", rec.Body)
	}
	if log := b.Screen("story-log"); strings.Contains(log, "data-pending") {
		t.Errorf("a pending row after the stop: %s", log)
	}
	release()
	b.WaitLate(1)
	if b.Inputs() != 0 {
		t.Errorf("the stopped Job saved its Action: %+v", b.Rows())
	}
}
