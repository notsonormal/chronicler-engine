package jobs_test

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

func attachPause(p *jobsuite.AutoplayPause) jobsuite.Constructor {
	return func(d jobspec.Deps) jobspec.Engine {
		d.HoldRun = p.HoldRun
		return jobs.New(d)
	}
}

func checkObserver(t *testing.T, w *jobsuite.World, batch *tlc.Batch, name string) {
	t.Helper()
	log := w.Rec.Log()
	problems := w.Rec.Problems()
	w.Finish()
	if len(problems) > 0 {
		t.Errorf("observer problems: %s", strings.Join(problems, "; "))
	}
	batch.Add(name, log)
}

func TestStopBetweenJobsIsolatesNewerRunAndAction(t *testing.T) {
	t.Run("StoppedRunDoesNotAffectNewerRun", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			pause := &jobsuite.AutoplayPause{}
			w := jobsuite.NewWorld(t, attachPause(pause))
			defer w.Finish()

			w.Model.HoldNext(jobspec.RoleNarrator)
			two := 2
			if r := w.Autoplay(&two); r.Refusal != nil {
				t.Fatalf("run A refused: %+v", r.Refusal)
			}
			w.Settle()

			hA := pause.Hold(w.A())
			defer hA.Release()
			w.Model.Pending(jobspec.RoleNarrator)[0].Default()
			w.Settle()
			hA.WaitPaused()

			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop run A refused: %+v", r.Refusal)
			}
			hB := pause.Hold(w.A())
			defer hB.Release()
			one := 1
			if r := w.Autoplay(&one); r.Refusal != nil {
				t.Fatalf("run B refused: %+v", r.Refusal)
			}
			w.Settle()
			hB.WaitPaused()

			hA.Release()
			w.Settle()
			if st := w.Eng.Status(t.Context(), w.A()); st.State != jobspec.StatusAutoplay || st.Label != "Autoplay: cycle 1/1" {
				t.Fatalf("after stopped run A exited, status = %+v, want run B progress", st)
			}

			hB.Release()
			w.Settle()
			if got := w.Store.Peek(w.A()).Kinds(); got != "Narr Imp Narr" {
				t.Fatalf("story kinds = %q, want Narr Imp Narr", got)
			}
			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusIdle {
				t.Fatalf("status after run B = %+v, want idle", st)
			}
		})
	})

	t.Run("StoppedRunDoesNotAffectSubsequentAction", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			pause := &jobsuite.AutoplayPause{}
			w := jobsuite.NewWorld(t, attachPause(pause))
			defer w.Finish()

			w.Model.HoldNext(jobspec.RoleNarrator)
			two := 2
			if r := w.Autoplay(&two); r.Refusal != nil {
				t.Fatalf("run refused: %+v", r.Refusal)
			}
			w.Settle()

			h := pause.Hold(w.A())
			defer h.Release()
			w.Model.Pending(jobspec.RoleNarrator)[0].Default()
			w.Settle()
			h.WaitPaused()

			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			w.Model.HoldNext(jobspec.RoleNarrator)
			if r := w.Typed("look"); r.Refusal != nil {
				t.Fatalf("Action refused: %+v", r.Refusal)
			}
			w.Settle()

			h.Release()
			w.Settle()
			if st := w.Eng.Status(t.Context(), w.A()); st.State != jobspec.StatusThinking || st.Label != jobspec.LabelNarration {
				t.Fatalf("stopped run disturbed Action status: %+v", st)
			}
			w.Model.Pending(jobspec.RoleNarrator)[0].Default()
			w.Settle()
			if got := w.Store.Peek(w.A()).Kinds(); got != "Narr Imp Input Narr" {
				t.Fatalf("story kinds = %q, want Narr Imp Input Narr", got)
			}
			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusIdle {
				t.Fatalf("status after Action = %+v, want idle", st)
			}
		})
	})
}

func TestAutoplayTraceValid(t *testing.T) {
	t.Parallel()
	batch := &tlc.Batch{}

	t.Run("MultiCyclePauseAndRefusal", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			pause := &jobsuite.AutoplayPause{}
			w := jobsuite.NewWorld(t, attachPause(pause))
			defer checkObserver(t, w, batch, "autoplay-multicycle-pause-refusal")

			w.Model.HoldNext(jobspec.RoleNarrator)
			two := 2
			if r := w.Autoplay(&two); r.Refusal != nil {
				t.Fatalf("Autoplay refused: %+v", r.Refusal)
			}
			w.Settle()

			h := pause.Hold(w.A())
			defer h.Release()
			w.Model.Pending(jobspec.RoleNarrator)[0].Default()
			w.Settle()
			h.WaitPaused()
			if st := w.Eng.Status(t.Context(), w.A()); st.State != jobspec.StatusAutoplay || st.Label != "Autoplay: cycle 1/2" {
				t.Fatalf("status between Jobs = %+v", st)
			}
			if r := w.Typed("blocked"); r.Refusal == nil || r.Refusal.Status != 409 {
				t.Fatalf("concurrent Action while held = %+v, want 409", r.Refusal)
			}
			if r := w.Save("Blocked", false); r.Refusal == nil || r.Refusal.Status != 409 {
				t.Fatalf("concurrent Save while held = %+v, want 409", r.Refusal)
			}

			h.Release()
			w.Settle()
			if got := w.Store.Peek(w.A()).Kinds(); got != "Narr Imp Narr Imp Narr" {
				t.Fatalf("story kinds = %q, want Narr Imp Narr Imp Narr", got)
			}
			if w.Rec.Count(jobspec.ActRunRelease) != 1 {
				t.Fatalf("expected 1 RunRelease, got %d", w.Rec.Count(jobspec.ActRunRelease))
			}
		})
	})

	t.Run("StopDuringLiveJob", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine)
			defer checkObserver(t, w, batch, "autoplay-stop-live")

			w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Hold: true, IgnoreCancel: true})
			two := 2
			if r := w.Autoplay(&two); r.Refusal != nil {
				t.Fatalf("Autoplay refused: %+v", r.Refusal)
			}
			w.Settle()
			held := w.Model.Pending(jobspec.RoleNarrator)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Default()
			w.Settle()
			if got := w.Store.Peek(w.A()).Kinds(); got != "Narr" {
				t.Fatalf("story kinds after live Stop = %q, want Narr", got)
			}
			if w.Rec.Count(jobspec.ActLateAnswer) != 1 {
				t.Fatalf("expected 1 LateAnswer, got %d", w.Rec.Count(jobspec.ActLateAnswer))
			}
		})
	})

	t.Run("StopBetweenJobs", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			pause := &jobsuite.AutoplayPause{}
			w := jobsuite.NewWorld(t, attachPause(pause))
			defer checkObserver(t, w, batch, "autoplay-stop-between")

			w.Model.HoldNext(jobspec.RoleNarrator)
			two := 2
			if r := w.Autoplay(&two); r.Refusal != nil {
				t.Fatalf("Autoplay refused: %+v", r.Refusal)
			}
			w.Settle()
			h := pause.Hold(w.A())
			defer h.Release()
			w.Model.Pending(jobspec.RoleNarrator)[0].Default()
			w.Settle()
			h.WaitPaused()
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			h.Release()
			w.Settle()
			if got := w.Store.Peek(w.A()).Kinds(); got != "Narr Imp" {
				t.Fatalf("story kinds after Stop between Jobs = %q, want Narr Imp", got)
			}
			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusIdle {
				t.Fatalf("status after Stop = %+v, want idle", st)
			}
		})
	})

	t.Run("JobFailureEndsRun", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine)
			defer checkObserver(t, w, batch, "autoplay-job-failure")

			w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{})
			w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallRateLimited, Detail: "429"}}})
			three := 3
			if r := w.Autoplay(&three); r.Refusal != nil {
				t.Fatalf("Autoplay refused: %+v", r.Refusal)
			}
			w.Settle()
			if got := w.Store.Peek(w.A()).Kinds(); got != "Narr Imp" {
				t.Fatalf("story kinds = %q, want Narr Imp", got)
			}
			if line, ok := w.Eng.Failure(t.Context(), w.A()); !ok || line.Line != jobspec.LineRateLimited {
				t.Fatalf("failure line = %+v (%v), want %q", line, ok, jobspec.LineRateLimited)
			}
			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusFailed {
				t.Fatalf("status after Job failure = %+v, want failed and idle", st)
			}
		})
	})

	t.Run("AcceptTimeReadFaultEndsRun", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			pause := &jobsuite.AutoplayPause{}
			w := jobsuite.NewWorld(t, attachPause(pause))
			defer checkObserver(t, w, batch, "autoplay-accept-read-fault")

			w.Model.HoldNext(jobspec.RoleNarrator)
			two := 2
			if r := w.Autoplay(&two); r.Refusal != nil {
				t.Fatalf("Autoplay refused: %+v", r.Refusal)
			}
			w.Settle()
			h := pause.Hold(w.A())
			defer h.Release()
			w.Model.Pending(jobspec.RoleNarrator)[0].Default()
			w.Settle()
			h.WaitPaused()

			w.Store.Fail(jobsuite.ReadOp(jobspec.RecordStory), jobsuite.Once())
			h.Release()
			w.Settle()
			if w.Rec.Count(jobspec.ActRunAcceptFails) != 1 {
				t.Fatalf("expected 1 RunAcceptFails, got %d", w.Rec.Count(jobspec.ActRunAcceptFails))
			}
			if line, ok := w.Eng.Failure(t.Context(), w.A()); !ok || !strings.Contains(line.Line, "the story") {
				t.Fatalf("failure line = %+v (%v), want missing story line", line, ok)
			}
			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusFailed {
				t.Fatalf("status after RunAcceptFails = %+v, want failed and idle", st)
			}
		})
	})

	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		refused, err := batch.Check("autoplay")
		if err != nil {
			t.Fatalf("TLC could not check logs: %v", err)
		}
		t.Logf("TLC checked %d logs, refused %d", batch.Len(), len(refused))
		for _, r := range refused {
			t.Errorf("TLC REFUSED %s", r)
		}
	})
}

type holdStoryStore struct {
	jobspec.Store
	arm     *atomic.Bool
	entered *atomic.Bool
	free    chan struct{}
}

func (h holdStoryStore) Story(ctx context.Context, g jobspec.GameID) (jobspec.Story, error) {
	s, err := h.Store.Story(ctx, g)
	if h.arm.CompareAndSwap(true, false) {
		h.entered.Store(true)
		<-h.free
	}
	return s, err
}

func TestStopWhileAutoplayRunReadsNextJobCancelsStart(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		arm, entered, free := &atomic.Bool{}, &atomic.Bool{}, make(chan struct{})
		freed := false
		releaseFree := func() {
			if !freed {
				freed = true
				close(free)
			}
		}
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.Store = holdStoryStore{d.Store, arm, entered, free}
			d.StoryMemory = nil
			return jobs.New(d)
		}, jobsuite.Toggles(false, false))
		defer func() {
			releaseFree()
			w.Finish()
		}()

		n := 3
		w.Model.HoldNext(jobspec.RoleQuantifier)
		if r := w.Autoplay(&n); r.Refusal != nil {
			t.Fatalf("Autoplay refused: %+v", r.Refusal)
		}
		w.Settle()
		h := w.Model.Pending(jobspec.RoleQuantifier)[0]
		arm.Store(true)
		h.Default()
		w.Settle()
		if !entered.Load() {
			t.Fatal("the run never read its next Job")
		}
		done := make(chan jobspec.Reply, 1)
		go func() { done <- w.Stop() }()
		w.Settle()
		calls := len(w.Model.Calls())
		releaseFree()
		w.Settle()
		<-done
		if st := w.Eng.Status(t.Context(), w.A()); st.Busy {
			t.Errorf("busy after Stop: %+v", st)
		}
		if got := len(w.Model.Calls()); got != calls {
			t.Fatalf("%d model calls after Stop", got-calls)
		}
	})
}
