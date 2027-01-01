package jobs_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

type syncLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestEngineLogsLifecycleFailuresStopPanicAndRedactsActionText(t *testing.T) {
	const storySentinel = "PRIVATE_PLAYER_STORY_SENTINEL_XYZ"

	synctest.Test(t, func(t *testing.T) {
		var buf syncLogBuffer
		log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.Log = log
			return jobs.New(d)
		})
		defer w.Finish()

		qFail := jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther, Detail: storySentinel}}
		w.Model.Next(jobspec.RoleQuantifier, jobsuite.Plan{Answer: &qFail})
		w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: storySentinel})
		w.Settle()

		nFail := jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallRateLimited, Status: 429, Detail: storySentinel}}
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &nFail})
		w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: storySentinel})
		w.Settle()

		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Hold: true, IgnoreCancel: true})
		w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: storySentinel})
		w.Settle()
		w.Eng.Stop(t.Context(), w.Ref())
		w.Settle()
		w.Model.Pending(jobspec.RoleNarrator)[0].Answer(jobsuite.Answer{Text: "late"})
		w.Settle()

		boom := jobsuite.Boom()
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &boom})
		w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: storySentinel})
		w.Settle()

		out := buf.String()
		for _, want := range []string{
			`level=DEBUG msg="job started"`,
			`level=DEBUG msg="job finished"`,
			`level=WARN msg="job step failed"`,
			"step=Quantify",
			`level=ERROR msg="job failed"`,
			"step=Write",
			"failure=Call",
			`level=INFO msg="job stopped"`,
			"count=1 reason=stop",
			`level=DEBUG msg="late job answer dropped"`,
			`level=ERROR msg="job panicked"`,
			`panic="boom in the model call"`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %s in:\n%s", want, out)
			}
		}
		if strings.Contains(out, storySentinel) {
			t.Fatalf("player action text or raw error detail leaked in job logs:\n%s", out)
		}
	})
}

// The two calls of the Quantify Step log the same message, so the Role tells them apart.
func TestAFailedCallOfTheQuantifyStepIsLoggedWithItsRole(t *testing.T) {
	t.Parallel()
	for _, role := range []jobspec.Role{jobspec.RoleQuantifier, jobspec.RoleObjectiveCheck} {
		t.Run(string(role), func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				w, buf := loggedWorld(t)
				defer w.Finish()
				fail := jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallTimedOut}}
				w.Model.Next(role, jobsuite.Plan{Answer: &fail})

				w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: "go"})
				w.Settle()

				var warned []string
				for line := range strings.Lines(buf.String()) {
					if strings.Contains(line, `msg="job step failed"`) {
						warned = append(warned, line)
					}
				}
				if len(warned) != 1 || !strings.Contains(warned[0], fmt.Sprintf(" role=%s ", role)) {
					t.Errorf("warnings = %q, want one of the Role %s", warned, role)
				}
			})
		})
	}
}

// The check runs on a goroutine of its own, so the stack of the Job does not reach the place where
// it panicked.
func TestTheLogOfAPanicInTheObjectiveCheckHoldsTheStackOfItsPlace(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w, buf := loggedWorld(t)
		defer w.Finish()
		boom := jobsuite.Boom()
		w.Model.Next(jobspec.RoleObjectiveCheck, jobsuite.Plan{Answer: &boom})

		w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: "go"})
		w.Settle()

		out := buf.String()
		for _, want := range []string{`panic="boom in the model call"`, "stack=", "(*Model).ObjectiveCheck"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %s in:\n%s", want, out)
			}
		}
	})
}

func TestTheLogOfTwoPanicsHoldsAlsoThatOfTheObjectiveCheck(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w, buf := loggedWorld(t)
		defer w.Finish()
		check := jobsuite.Answer{Panic: "boom of the check"}
		boom := jobsuite.Boom()
		w.Model.Next(jobspec.RoleObjectiveCheck, jobsuite.Plan{Answer: &check})
		w.Model.Next(jobspec.RoleQuantifier, jobsuite.Plan{Answer: &boom})

		w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: "go"})
		w.Settle()

		out := buf.String()
		for _, want := range []string{`panic="boom in the model call"`, `panic="boom of the check"`} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %s in:\n%s", want, out)
			}
		}
	})
}

func TestSaveOptionsFailureLogsOnlyWhenSetDockFails(t *testing.T) {
	t.Parallel()
	t.Run("SetDock succeeds", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			w, buf := loggedWorld(t, jobsuite.Toggles(true, false))
			defer w.Finish()

			w.Model.Next(jobspec.RoleOptions, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallTimedOut}}})
			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Typed refused: %+v", r.Refusal)
			}
			w.Settle()
			if warnCount := strings.Count(buf.String(), `msg="job step failed"`); warnCount != 1 {
				t.Fatalf("expected 1 warning when SetDock succeeds, got %d:\n%s", warnCount, buf.String())
			}
		})
	})
	t.Run("SetDock fails", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			w, buf := loggedWorld(t, jobsuite.Toggles(true, false))
			defer w.Finish()

			w.Model.Next(jobspec.RoleOptions, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallTimedOut}}})
			w.Store.Fail(jobsuite.OpSetDock, jobsuite.Once())
			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Typed refused: %+v", r.Refusal)
			}
			w.Settle()
			if warnCount := strings.Count(buf.String(), `msg="job step failed"`); warnCount != 2 {
				t.Fatalf("expected 2 warnings when SetDock also fails, got %d:\n%s", warnCount, buf.String())
			}
		})
	})
}

func loggedWorld(t *testing.T, opts ...jobsuite.Option) (*jobsuite.World, *syncLogBuffer) {
	t.Helper()
	buf := &syncLogBuffer{}
	log := slog.New(slog.NewTextHandler(buf, nil))
	return jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
		d.Log = log
		return jobs.New(d)
	}, opts...), buf
}
