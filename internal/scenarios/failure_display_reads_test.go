package scenarios_test

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/failure_display.md] SCENARIO: 13
func TestAnUnreadableGameWhileTheJobChoosesAHookPresetEndsTheJobWithAFailureLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look around."})
	a.Faults.Fail("Game", errors.New("the game row is unreadable"))
	release()
	a.Done()
	a.Faults.Heal("Game")
	harness.CheckFailed(t, a.Status(), "The data for this request is missing: the game.", "the game row is unreadable")
	if n := a.RequestsOf("quantifier"); n != 0 {
		t.Errorf("the Quantifier was asked %d times", n)
	}
	rows := a.Rows()
	if a.Narrations() != 2 || rows[len(rows)-1].Text != "You look around." {
		t.Errorf("the Narration is not beside the opening: %+v", rows)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 14
func TestAReadThatFailsInAJobShowsTheMissingDataLineWithTheNameOfItsRecord(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name               string
		call               string
		method             string
		pass               int
		record             string
		narrations, inputs int
	}{
		// The first two reads of the story behind the call are for the start state.
		{"the story entries, after the Narration call", "narration", "Story", 2, "the story", 2, 1},
		{"the Swipe state of the start, after the Narration call", "narration", "Story", 0, "the start state", 1, 0},
		{"the Swipe state of the saved text, after the analysis call", "quantifier", "TxStory", 0, "the saved state", 2, 1},
		{"the World, at the first step", "", "World", 0, "the world", 1, 0},
		{"the Story memory entries, before the Narration call", "", "MemoryEntries", 0, "the story", 1, 0},
	}
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			fail := func() { a.Faults.FailAfter(tc.method, tc.pass, errors.New("the read is refused")) }
			if tc.call == "" {
				fail()
				a.Act("look")
			} else {
				gate, started := make(chan struct{}), make(chan struct{})
				reply := mock.Reply{Text: "You look around."}
				if tc.call == "quantifier" {
					reply = mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`}
				}
				reply.Gate, reply.Started = gate, started
				a.Model.Queue(tc.call, reply)
				a.Act("look")
				<-started
				fail()
				close(gate)
			}
			a.Done()
			a.Faults.Heal(tc.method)
			d := harness.CheckFailed(t, a.Status(), "The data for this request is missing: "+tc.record+".", "the read is refused")
			if d.Line == failure.Of(failure.SaveFailed, "").Line {
				t.Error("a failed read shows the save-failed line")
			}
			if a.Narrations() != tc.narrations || a.Inputs() != tc.inputs {
				t.Errorf("the story log: %+v", a.Rows())
			}
		})
	}
}

// [docs/specs/failure_display.md] SCENARIO: 15
func TestAStartStateThatCannotBeReadFailsTheRequestWithTheMissingDataLine(t *testing.T) {
	t.Parallel()
	for _, uri := range []string{"/action", "/swipe/new", "/retrigger"} {
		t.Run(uri, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			a.Model.Queue("narration", mock.Reply{Text: "You look around."})
			a.Run("look")
			last := putLastEventRecord(t, a, &story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "A warning."})
			form := msgForm(last.ID)
			if uri == "/action" {
				form = harness.Command("look")
			}
			before, calls := a.Rows(), len(a.Model.Requests())

			a.Faults.Fail("Story", errors.New("the start state is unreadable"))
			rec := a.Post(uri, form)
			line := "The data for this request is missing: the start state."
			if lines := errorLines(t, rec.Body.String()); rec.Code != 500 || len(lines) != 2 || lines[1] != line {
				t.Fatalf("%d %q", rec.Code, lines)
			}
			if strings.Contains(rec.Body.String(), "the start state is unreadable") {
				t.Errorf("the storage error is in the answer: %s", rec.Body)
			}
			a.Faults.Heal("Story")
			harness.CheckFailed(t, a.Status(), line, "the start state is unreadable")
			if after := a.Rows(); !reflect.DeepEqual(after, before) {
				t.Errorf("the story log changed:\nbefore %+v\nafter  %+v", before, after)
			}
			if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
				t.Errorf("the Game is busy: %s", got)
			}
			if len(a.Model.Requests()) != calls {
				t.Error("a request that cannot run reached the model")
			}
		})
	}
}

// [docs/specs/failure_display.md] SCENARIO: 16
func TestAMissingPresetOfTheNarratorOrOfAHookShowsTheMissingDataLineThatNamesIt(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name       string
		opt        harness.Option
		narrations int
	}{
		{"the Narrator's", harness.WithPresetsOfNovel("preset_that_is_gone", "quantifier_default"), 1},
		{"the Quantifier's", harness.WithPresetsOfNovel("system_default", "preset_that_is_gone"), 2},
	}
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t, tc.opt)
			a.Model.Queue("narration", mock.Reply{Text: "You look around.", MayStay: tc.narrations == 1})
			a.Run("look")
			d := harness.ReadDisclosure(a.Status())
			if d.Line != "The data for this request is missing: the preset preset_that_is_gone." {
				t.Errorf("the line is %q", d.Line)
			}
			if !strings.Contains(d.Raw, "preset_that_is_gone") || strings.Contains(d.Outside, d.Raw) {
				t.Errorf("the raw text %q is not only in the disclosure: %s", d.Raw, d.Outside)
			}
			if a.Narrations() != tc.narrations {
				t.Errorf("the story log: %+v", a.Rows())
			}
			if n := a.RequestsOf("quantifier"); n != 0 {
				t.Errorf("the Quantifier was asked %d times", n)
			}
		})
	}
}

// [docs/specs/failure_display.md] SCENARIO: 17
func TestAFailedStateUpdateShowsTheContradictionLineAndKeepsTheText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("SaveSwipeState", errors.New("the state row is refused"))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	d := harness.CheckFailed(t, a.Status(), "The text was saved, but the game state could not be updated.", "the state row is refused")
	if d.Line == failure.Of(failure.SaveFailed, "").Line {
		t.Error("the line is the save-failed line")
	}
	rows := a.Rows()
	if rows[len(rows)-1].Text != "You look around." || a.Narrations() != 2 {
		t.Errorf("the story log: %+v", rows)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 18
func TestAFailureLineThatCannotBeSavedLeavesTheGameIdleWithNoFailureLine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log strings.Builder
		a := harness.New(t, harness.WithLog(slog.New(slog.NewTextHandler(&log, nil))))
		rate := httpFailure(429, "slow down")
		release := a.Held("look", rate)
		a.Model.Queue("narration", rate, rate, rate)
		a.Faults.Fail("SetFailure", errors.New("the failure line is refused"))
		release()
		a.Done()
		body := a.Status()
		if !strings.Contains(body, `data-status="idle"`) || strings.Contains(body, `data-status="failed"`) ||
			strings.Contains(body, "error-disclosure") || !strings.Contains(body, `data-last-job-end="failed"`) {
			t.Errorf("the status is not Ready with data-last-job-end=failed: %s", body)
		}
		if a.Inputs() != 0 || a.Narrations() != 1 {
			t.Errorf("the story log: %+v", a.Rows())
		}
		if !strings.Contains(log.String(), "the failure line is refused") {
			t.Errorf("the log does not say why the failure line is missing: %s", log.String())
		}
	})
}

// [docs/specs/failure_display.md] SCENARIO: 19
func TestAJobPanicSavesTheInternalErrorLineFreesTheGameAndStoresNothingOfTheJob(t *testing.T) {
	t.Parallel()

	t.Run("action", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Model.Queue("narration", mock.Reply{Panic: "the narrator blew up"})
		a.Run("look")
		d := harness.CheckFailed(t, a.Status(), "The engine failed with an internal error.", "the narrator blew up")
		if strings.Contains(d.Line, "look") {
			t.Errorf("the line names the Action: %q", d.Line)
		}
		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Errorf("the Game is busy: %s", got)
		}
		if a.Inputs() != 0 || a.Narrations() != 1 {
			t.Errorf("the story log: %+v", a.Rows())
		}
	})

	t.Run("autoplay", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Model.Queue("narration",
			mock.Reply{Text: "I check the lock."},
			mock.Reply{Text: "The lock is rusted shut."},
			mock.Reply{Panic: "autoplay narrator blew up"},
		)
		if rec := a.Post("/autoplay", url.Values{"cycles": {"2"}}); rec.Code != 200 {
			t.Fatalf("POST /autoplay = %d %s", rec.Code, rec.Body)
		}
		a.Done()
		harness.CheckFailed(t, a.Status(), "The engine failed with an internal error.", "autoplay narrator blew up")
		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Errorf("the Game is busy: %s", got)
		}
		rows := a.Rows()
		if len(rows) != 3 || rows[1].Text != "I check the lock." || rows[2].Text != "The lock is rusted shut." {
			t.Errorf("the story log kept messages from the panicked Job: %+v", rows)
		}
	})
}

// [docs/specs/failure_display.md] SCENARIO: 27
func TestAPanicAfterTheTextSaveKeepsTheSavedTextAndSavesTheInternalErrorLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around the roof."})
	a.Model.Queue("quantifier", mock.Reply{Panic: "the quantifier blew up"})
	a.Run("look")
	d := harness.CheckFailed(t, a.Status(), "The engine failed with an internal error.", "the quantifier blew up")
	if strings.Contains(d.Line, "look") {
		t.Errorf("the line names the Action: %q", d.Line)
	}
	if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
		t.Errorf("the Game is busy: %s", got)
	}
	rows := a.Rows()
	if a.Inputs() != 1 || a.Narrations() != 2 || rows[len(rows)-1].Text != "You look around the roof." {
		t.Errorf("the story log did not keep the Input and Narration: %+v", rows)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 26
func TestFailureLineFromEarlierJobsTailShowsAfterNewerJobEnds(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].OptionsAlwaysOn = true
	}))
	optGate := make(chan struct{})
	narrGate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: "First."},
		mock.Reply{Gate: narrGate, Text: "Second."},
	)
	a.Model.Queue("options",
		mock.Reply{Gate: optGate, Panic: "the first Options call panics"},
		mock.Reply{Text: "<Option>Step forward</Option>"},
	)

	a.Act("first")
	for a.RequestsOf("options") < 1 {
		<-a.Model.Started()
	}
	if rec := a.Post("/action", harness.Command("listen")); rec.Code != 200 {
		t.Fatalf("second POST /action = %d %s", rec.Code, rec.Body)
	}
	for a.RequestsOf("narration") < 2 {
		<-a.Model.Started()
	}

	close(optGate)
	a.WaitFor(func() bool {
		g, err := a.Store.Game(context.Background(), a.Game)
		return err == nil && g.Failure != nil
	})
	if st := a.Status(); !strings.Contains(st, "Generating narration…") {
		t.Fatalf("while second Job runs, status = %s, want Generating narration…", st)
	}

	close(narrGate)
	a.Done()

	harness.CheckFailed(t, a.Status(), "The engine failed with an internal error.", "the first Options call panics")
	rows := a.Rows()
	if len(rows) != 5 || rows[1].Text != "first" || rows[2].Text != "First." ||
		rows[3].Text != "listen" || rows[4].Text != "Second." {
		t.Fatalf("story rows = %+v", rows)
	}
}
