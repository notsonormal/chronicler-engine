package scenarios_test

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func TestAQuantifierWithoutItsPresetFailsTheJobAndMarksNothingDone(t *testing.T) {
	t.Parallel()
	var log strings.Builder // read after Done, when the Job writes no more
	a := harness.New(t, objectiveSeed(unlockDoor(), nil),
		harness.WithPresetsOfNovel("system_default", "preset_that_is_gone"),
		harness.WithLog(slog.New(slog.NewTextHandler(&log, nil))))
	a.Model.Queue("narration", mock.Reply{Text: "The key turns and the iron door swings open."}).
		Queue("objective_check", mock.Reply{Text: `[{"key": "unlock_door", "done": true}]`})

	a.Run("turn the key")

	line := harness.ReadDisclosure(a.Status()).Line
	if line != "The data for this request is missing: the preset preset_that_is_gone." {
		t.Errorf("the line is %q", line)
	}
	if n := a.RequestsOf("objective_check"); n != 1 {
		t.Errorf("the Objective check was asked %d times, want once", n)
	}
	assertObjectives(t, readObjDebug(t, a), "unlock_door current 0")
	// The record that cannot be read is no failed call, so only the failure of the Job is logged.
	if out := log.String(); !strings.Contains(out, `msg="job failed"`) || strings.Contains(out, `msg="job step failed"`) {
		t.Errorf("the log:\n%s", out)
	}
}

func TestAQuantifierWithoutItsConnectionFailsTheJobAndMarksNothingDone(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(unlockDoor(), nil))
	a.Model.Queue("objective_check", mock.Reply{Text: `[{"key": "unlock_door", "done": true}]`})
	release := a.Held("turn the key", mock.Reply{Text: "The key turns and the iron door swings open."})
	// The Connection goes after the narrator call. The check keeps the one that it had: without
	// one of its own it takes the Quantifier's.
	a.Faults.EditSettings(func(s *settings.Settings) {
		s.Slots.ObjectiveCheck, s.Slots.Quantifier = s.Slots.Quantifier, "conn-gone"
	})
	release()
	a.Done()

	if line := harness.ReadDisclosure(a.Status()).Line; line != "The data for this request is missing: the settings." {
		t.Errorf("the line is %q", line)
	}
	if n := a.RequestsOf("objective_check"); n != 1 {
		t.Errorf("the Objective check was asked %d times, want once", n)
	}
	assertObjectives(t, readObjDebug(t, a), "unlock_door current 0")
}

func TestAnObjectiveCheckThatCannotReadItsConnectionLetsTheJobGoOn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(unlockDoor(), nil))
	a.Faults.EditSettings(func(s *settings.Settings) { s.Slots.ObjectiveCheck = "conn-gone" })
	a.Model.Queue("narration", mock.Reply{Text: "The key turns and the iron door swings open."}).
		Queue("quantifier", objReport())

	a.Run("turn the key")

	if n := a.RequestsOf("objective_check"); n != 0 {
		t.Errorf("the Objective check was asked %d times, want none", n)
	}
	if line := harness.ReadDisclosure(a.Status()).Line; line != "" {
		t.Errorf("failure line %q, want none", line)
	}
	assertObjectives(t, readObjDebug(t, a), "unlock_door current 1")
}
