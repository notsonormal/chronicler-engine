package jobs_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

type readErrModel struct {
	jobspec.Model
	err error
}

func (m readErrModel) Options(context.Context, jobspec.Call) (jobspec.OptionsResult, error) {
	return jobspec.OptionsResult{}, m.err
}

func TestOptionsTailAndConcurrentActionsTraceValid(t *testing.T) {
	t.Parallel()
	batch := &tlc.Batch{}

	t.Run("TailAfterSendFreesAndSecondActionDropsLateOptions", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false))
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("tail-second-action", log)
			}()

			w.Model.HoldNext(jobspec.RoleOptions)
			if r := w.Typed("look"); r.Refusal != nil {
				t.Fatalf("first Action refused: %+v", r.Refusal)
			}
			w.Settle()

			st := w.Eng.Status(t.Context(), w.A())
			if st.SendHeld || !st.Busy || st.Step != jobspec.StepOptions {
				t.Fatalf("during Options tail status = %+v, want Busy && !SendHeld && StepOptions", st)
			}
			firstOpts := w.Model.Pending(jobspec.RoleOptions)[0]

			w.Model.Next(jobspec.RoleOptions, jobsuite.Plan{Answer: &jobsuite.Answer{Options: []string{"B1", "B2"}}})
			if r := w.Typed("listen"); r.Refusal != nil {
				t.Fatalf("second Action refused during Options tail: %+v", r.Refusal)
			}
			w.Settle()
			if d := dockOf(t, w, w.A()); strings.Join(d.Offered, ",") != "B1,B2" {
				t.Fatalf("dock after second Action = %+v, want B1,B2", d)
			}

			firstOpts.Answer(jobsuite.Answer{Options: []string{"A1"}})
			w.Settle()
			if d := dockOf(t, w, w.A()); strings.Join(d.Offered, ",") != "B1,B2" || d.Failure != nil {
				t.Fatalf("late Options overwrote newer dock: %+v", d)
			}
		})
	})

	t.Run("StopDuringOptionsTail", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false))
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("tail-stop", log)
			}()

			w.Model.HoldNext(jobspec.RoleOptions)
			if r := w.Typed("look"); r.Refusal != nil {
				t.Fatalf("Action refused: %+v", r.Refusal)
			}
			w.Settle()
			held := w.Model.Pending(jobspec.RoleOptions)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop during Options tail refused: %+v", r.Refusal)
			}
			held.Answer(jobsuite.Answer{Options: []string{"Late"}})
			w.Settle()
			if d := dockOf(t, w, w.A()); len(d.Offered) != 0 || d.Failure != nil {
				t.Fatalf("late Options after Stop wrote dock: %+v", d)
			}
		})
	})

	t.Run("OptionsMissingSettingsReportsActOptionsMissing", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			readErr := &jobspec.ReadError{Record: jobspec.RecordSettings, Err: errors.New("options slot missing conn_x")}
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				d.Model = readErrModel{Model: d.Model, err: readErr}
				return jobs.New(d)
			})
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("options-missing", log)
			}()

			if err := w.JobStore().Update(t.Context(), w.A(), func(tx jobspec.Tx) error {
				return tx.SetDock(t.Context(), w.A(), jobspec.Dock{Offered: []string{"Keep A", "Keep B"}})
			}); err != nil {
				t.Fatal(err)
			}
			if r := w.Options(); r.Refusal != nil {
				t.Fatalf("/options refused: %+v", r.Refusal)
			}
			w.Settle()

			line, ok := w.Eng.Failure(t.Context(), w.A())
			if !ok || line.Line != "The data for this request is missing: the settings." || !strings.Contains(line.Raw, "conn_x") {
				t.Fatalf("missing settings line = %+v (%v)", line, ok)
			}
			if d := dockOf(t, w, w.A()); len(d.Offered) != 2 || d.Failure != nil {
				t.Fatalf("dangling settings changed dock: %+v", d)
			}
			newest, err := w.Mem.NewestPerRole(t.Context())
			if err != nil {
				t.Fatalf("NewestPerRole: %v", err)
			}
			if newest[jobspec.RoleOptions].Error != "" {
				t.Fatal("dangling settings recorded a failed Options call")
			}
		})
	})

	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		refused, err := batch.Check("options-tail")
		if err != nil {
			t.Fatalf("TLC could not check logs: %v", err)
		}
		t.Logf("TLC checked %d logs, refused %d", batch.Len(), len(refused))
		for _, r := range refused {
			t.Errorf("TLC REFUSED %s", r)
		}
	})
}

type blankStoryStore struct {
	jobspec.Store
	hasText bool
}

func (s blankStoryStore) StoryHasText(context.Context, jobspec.GameID) (bool, error) {
	return s.hasText, nil
}

func TestOptionsErrorsUnavailableAndLimitReached(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.Store = blankStoryStore{Store: d.Store, hasText: false}
			return jobs.New(d)
		})
		defer w.Finish()

		r := w.Options()
		if r.Refusal == nil || r.Refusal.Status != 400 || !strings.Contains(strings.Join(r.Refusal.Lines, " "), "No scene to generate options for yet") {
			t.Fatalf("blank story /options = %+v", r.Refusal)
		}
	})

	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.Model = readErrModel{Model: d.Model, err: jobspec.ErrNoOptionsAgent}
			return jobs.New(d)
		})
		defer w.Finish()

		if r := w.Options(); r.Refusal != nil {
			t.Fatalf("/options refused: %+v", r.Refusal)
		}
		w.Settle()
		if d := dockOf(t, w, w.A()); d.Failure == nil || d.Failure.Line != "Options agent is not available." {
			t.Fatalf("unavailable dock = %+v", d)
		}
	})

	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		w.Model.Next(jobspec.RoleOptions, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallTooLong, Detail: "finish_reason: length"}}})
		if r := w.Options(); r.Refusal != nil {
			t.Fatalf("/options refused: %+v", r.Refusal)
		}
		w.Settle()
		if d := dockOf(t, w, w.A()); d.Failure == nil || d.Failure.Line != "Options generation failed: answer limit reached." {
			t.Fatalf("limit-reached dock = %+v", d)
		}
	})
}

func TestLateOptionsDroppedWhileNewerJobReads(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false))
		defer w.Finish()
		w.Model.HoldNext(jobspec.RoleOptions)
		if r := w.Typed("look"); r.Refusal != nil {
			t.Fatalf("first Action refused: %+v", r.Refusal)
		}
		w.Settle()
		old := w.Model.Pending(jobspec.RoleOptions)[0]
		w.Model.HoldNext(jobspec.RoleQuantifier)
		if r := w.Typed("listen"); r.Refusal != nil {
			t.Fatalf("second Action refused: %+v", r.Refusal)
		}
		w.Settle()
		old.Answer(jobsuite.Answer{Options: []string{"A1"}})
		w.Settle()
		if d := dockOf(t, w, w.A()); len(d.Offered) != 0 {
			t.Fatalf("the dock offers the old set %v beside the newer Narration", d.Offered)
		}
	})
}

func TestWriteAheadSkippedAfterFailedJobWithOptions(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false), jobsuite.WithSmallHistory())
		defer w.Finish()
		if r := w.Edit(w.Last(), strings.Repeat("word ", 200)); r.Refusal != nil {
			t.Fatalf("Edit refused: %+v", r.Refusal)
		}
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Text: strings.Repeat("word ", 250)}})
		if r := w.Typed("look"); r.Refusal != nil {
			t.Fatalf("first Action refused: %+v", r.Refusal)
		}
		w.Settle()
		before := len(w.Model.CallsOf(jobspec.RoleStoryMemory))
		if before == 0 {
			t.Fatal("a write ahead was not due")
		}
		w.FireTrigger()
		bad := jobsuite.Fail(jobspec.CallOther)
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{})
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &bad})
		if r := w.Typed("listen"); r.Refusal != nil {
			t.Fatalf("second Action refused: %+v", r.Refusal)
		}
		w.Settle()
		if w.Eng.Status(t.Context(), w.A()).State != jobspec.StatusFailed {
			t.Fatal("the Job did not fail")
		}
		if n := len(w.Model.CallsOf(jobspec.RoleStoryMemory)); n != before {
			t.Fatalf("%d memory calls after a failed Job", n-before)
		}
	})
}

func TestRetryOpeningNarrationRunsOptionsAfterNarration(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false))
		defer w.Finish()

		if r := w.Eng.Retry(t.Context(), w.Ref(), w.Last()); r.Refusal != nil {
			t.Fatalf("Retry opening refused: %+v", r.Refusal)
		}
		w.Settle()
		if got := len(w.Model.CallsOf(jobspec.RoleOptions)); got != 1 {
			t.Fatalf("Options calls after opening retry = %d, want 1", got)
		}
		if d := dockOf(t, w, w.A()); len(d.Offered) == 0 {
			t.Fatalf("dock Offered empty after opening retry with OptionsAfterNarration")
		}
	})
}

func TestStepOptionsWithoutMemoryEndsWithoutWriteAhead(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.StoryMemory = nil
			return jobs.New(d)
		}, jobsuite.Toggles(true, false))
		defer w.Finish()

		if r := w.Typed("go"); r.Refusal != nil {
			t.Fatalf("Typed refused: %+v", r.Refusal)
		}
		w.Settle()
		for _, st := range w.Rec.Steps() {
			if st.Name == jobspec.ActWriteAheadDone {
				t.Fatalf("unexpected ActWriteAheadDone when memory is nil: %+v", st)
			}
		}
	})
}
