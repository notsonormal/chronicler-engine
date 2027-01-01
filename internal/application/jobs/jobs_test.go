package jobs_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

func newEngine(d jobspec.Deps) jobspec.Engine { return jobs.New(d) }

func dockOf(t *testing.T, w *jobsuite.World, game jobspec.GameID) jobspec.Dock {
	t.Helper()
	d, err := w.JobStore().Dock(t.Context(), game)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestEngine(t *testing.T) {
	t.Parallel()
	// Run Scenarios and Rapid sequentially so TLC runs one process at a time.
	t.Run("Scenarios", func(t *testing.T) { jobsuite.Run(t, newEngine, gate.TLC) })
	t.Run("Rapid", func(t *testing.T) { jobsuite.Rapid(t, newEngine, gate.TLC) })
}

func TestBlankTypedActionIsContinue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		w.Model.HoldNext(jobspec.RoleNarrator)
		r := w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Typed, Text: "   "})
		if r.Refusal != nil {
			t.Fatalf("blank typed Action refused: %+v", r.Refusal)
		}
		w.Settle()

		if _, ok := w.Eng.Pending(t.Context(), w.A()); ok {
			t.Errorf("blank typed Action must not show a pending row")
		}
		steps := w.Rec.Steps()
		last := steps[len(steps)-1]
		if last.Name != jobspec.ActSendAccept || last.Fields[jobspec.FieldKind] != string(jobspec.Continue) {
			t.Errorf("want SendAccept with kind cont, got %s %+v", last.Name, last.Fields)
		}
		w.Model.Pending(jobspec.RoleNarrator)[0].Fail(jobspec.CallOther)
		w.Settle()

		if got := w.StoryKinds(w.A()); got != "Narr" {
			t.Errorf("story kinds = %q, want Narr", got)
		}
		calls := w.Model.CallsOf(jobspec.RoleNarrator)
		if len(calls) != 1 || calls[0].Call.Kind != jobspec.CallNarration || calls[0].Call.Action.Kind != jobspec.Continue {
			t.Errorf("unexpected narrator call: %+v", calls)
		}
	})
}

func TestSharedRevisionLedger(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		w.Ledger.BumpData()
		r := w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Continue})
		w.Settle()
		if r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		if r.Revision <= 1 || jobspec.Revision(w.Ledger.Revision()) < r.Revision {
			t.Errorf("the answer carries revision %d and the shared ledger holds %d, want both above the bump of another writer", r.Revision, w.Ledger.Revision())
		}
	})
}

func TestMissingKeyLinesNameConnectionAndEnvVar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cases := []struct {
			name string
			err  *jobspec.CallError
			want string
		}{
			{
				name: "settings key",
				err:  &jobspec.CallError{Failure: jobspec.CallMissingKey, Connection: "OpenAI Main", Detail: "missing"},
				want: "No key: OpenAI Main (set in Settings).",
			},
			{
				name: "env var key",
				err:  &jobspec.CallError{Failure: jobspec.CallMissingKey, Connection: "openai", EnvVar: "OPENAI_API_KEY", Detail: "missing"},
				want: "No key: openai (export OPENAI_API_KEY).",
			},
		}
		for _, tc := range cases {
			w := jobsuite.NewWorld(t, newEngine)
			ans := jobsuite.Answer{Err: tc.err}
			w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &ans})
			w.Send(jobspec.Action{Kind: jobspec.Typed, Text: "look"})
			w.Settle()

			line, ok := w.Eng.Failure(t.Context(), w.A())
			if !ok || line.Line != tc.want {
				t.Errorf("%s: got %q (%v), want %q", tc.name, line.Line, ok, tc.want)
			}
			w.Finish()
		}
	})
}

type cutControlMemory struct {
	chunks [][]jobspec.MessageID
	err    error
}

func (m *cutControlMemory) WriteAhead(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}

func (m *cutControlMemory) Cut(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	if m.err != nil {
		return jobspec.MemoryPlan{}, m.err
	}
	if len(m.chunks) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	ids := m.chunks[0]
	m.chunks = m.chunks[1:]
	return jobspec.MemoryPlan{Due: true, Messages: ids}, nil
}

func TestMemoryBeforeCutsAndHandlesErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mem := &cutControlMemory{}
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.StoryMemory = mem
			return jobs.New(d)
		})
		defer w.Finish()

		for _, action := range []string{"step one", "step two"} {
			if r := w.Typed(action); r.Refusal != nil {
				t.Fatalf("Typed(%q) refused: %+v", action, r.Refusal)
			}
			w.Settle()
		}
		msgs, err := w.JobStore().Story(t.Context(), w.A())
		if err != nil || len(msgs) != 5 {
			t.Fatalf("story = %+v, err = %v", msgs, err)
		}
		mem.chunks = [][]jobspec.MessageID{
			{msgs[0].ID, msgs[1].ID},
			{msgs[2].ID, msgs[3].ID},
		}

		w.Model.HoldNext(jobspec.RoleStoryMemory)
		if r := w.Typed("go"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()
		if st := w.Eng.Status(t.Context(), w.A()); st.Label != jobspec.LabelMemory {
			t.Errorf("during cut: status label = %q, want %q", st.Label, jobspec.LabelMemory)
		}
		held := w.Model.Pending(jobspec.RoleStoryMemory)
		if len(held) != 1 || held[0].Call.Kind != jobspec.CallMemory || len(held[0].Call.Messages) != 2 {
			t.Fatalf("unexpected memory cut call: %+v", held)
		}
		held[0].Default()
		w.Settle()
		if st := w.Eng.Status(t.Context(), w.A()); st.State != jobspec.StatusIdle {
			t.Errorf("after cut and narration: status = %+v, want idle", st)
		}
		if got := len(w.Model.CallsOf(jobspec.RoleStoryMemory)); got != 2 {
			t.Errorf("expected 2 cut chunks, got %d", got)
		}

		mem.err = errors.New("cut unavailable")
		w.Send(jobspec.Action{Kind: jobspec.Continue})
		w.Settle()
		if line, ok := w.Eng.Failure(t.Context(), w.A()); ok {
			t.Errorf("Cut error must not write failure line, got %+v", line)
		}
		newest, err := w.Mem.NewestPerRole(t.Context())
		if err != nil {
			t.Fatalf("NewestPerRole: %v", err)
		}
		if newest[jobspec.RoleStoryMemory].Error == "" {
			t.Error("the failed cut left no failed call of the story memory writer")
		}
	})
}

type dueOnceMemory struct {
	due bool
	err error
}

func (m *dueOnceMemory) WriteAhead(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	if m.err != nil {
		return jobspec.MemoryPlan{}, m.err
	}
	if !m.due {
		return jobspec.MemoryPlan{}, nil
	}
	m.due = false
	return jobspec.MemoryPlan{Due: true, Messages: []jobspec.MessageID{1}}, nil
}

func (m *dueOnceMemory) Cut(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}

func TestDraftUseOnTypedInputRunsWriteAheadAndKeepsLine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine, jobsuite.WithSmallHistory())
		defer w.Finish()

		g := w.A()
		if r := w.Typed("go"); r.Refusal != nil {
			t.Fatalf("Send: %+v", r.Refusal)
		}
		w.Settle()
		if r := w.Delete(); r.Refusal != nil {
			t.Fatalf("Delete: %+v", r.Refusal)
		}
		w.Model.Next(jobsuite.RoleDraft, jobsuite.Plan{Answer: &jobsuite.Answer{Text: strings.Repeat("word ", 550)}})
		if r := w.Rewrite("tighter"); r.Refusal != nil {
			t.Fatalf("Rewrite: %+v", r.Refusal)
		}
		w.Settle()
		draft := w.LastMessage(g).Chat[0].Drafts[0].ID

		f := w.FailStore(jobsuite.ReadOp(jobspec.RecordGame), jobsuite.Once())
		if r := w.Options(); r.Refusal == nil || r.Refusal.Status != 500 || f.Hits() == 0 {
			t.Fatalf("expected 500 accept read failure, got %+v (hits %d)", r.Refusal, f.Hits())
		}
		wantLine, ok := w.Eng.Failure(t.Context(), g)
		if !ok {
			t.Fatalf("expected failure line before DraftUse")
		}

		w.Model.HoldNext(jobspec.RoleStoryMemory)
		if r := w.DraftUse(draft); r.Refusal != nil {
			t.Fatalf("DraftUse refused: %+v", r.Refusal)
		}
		w.Settle()

		st := w.Eng.Status(t.Context(), g)
		if st.Step != jobspec.StepWriteAhead || !st.Busy || !st.SendHeld || st.Label != jobspec.LabelMemory {
			t.Fatalf("DraftUse on typed Input must hold Send in WriteAhead, got %+v", st)
		}
		if r := w.Typed("blocked"); r.Refusal == nil || r.Refusal.Status != 409 {
			t.Errorf("Send during write ahead must be 409, got %+v", r.Refusal)
		}

		w.Model.Pending(jobspec.RoleStoryMemory)[0].Default()
		w.Settle()

		if gotLine, ok := w.Eng.Failure(t.Context(), g); !ok || gotLine.Line != wantLine.Line {
			t.Errorf("failure line changed: got %q (%v), want %q", gotLine.Line, ok, wantLine.Line)
		}
		if st := w.Eng.Status(t.Context(), g); st.Busy || st.SendHeld {
			t.Errorf("Game remained busy after write ahead: %+v", st)
		}
	})
}

func TestWriteAheadErrorDegradesMemoryWithNoFailureLine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mem := &dueOnceMemory{err: errors.New("policy offline")}
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.StoryMemory = mem
			return jobs.New(d)
		})
		defer w.Finish()

		g := w.A()
		if r := w.Typed("look"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()

		if got := w.StoryKinds(g); got != "Narr Input Narr" {
			t.Errorf("story kinds = %q, want Narr Input Narr", got)
		}
		if st := w.Eng.Status(t.Context(), g); st.State != jobspec.StatusIdle {
			t.Errorf("status = %+v, want idle", st)
		}
		if line, ok := w.Eng.Failure(t.Context(), g); ok {
			t.Errorf("unexpected failure line: %+v", line)
		}
		newest, err := w.Mem.NewestPerRole(t.Context())
		if err != nil {
			t.Fatalf("NewestPerRole: %v", err)
		}
		if newest[jobspec.RoleStoryMemory].Error == "" {
			t.Error("the failed policy left no failed call of the story memory writer")
		}
	})
}

func TestTypedCallsAndSettingsSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false), jobsuite.WithSmallHistory())
		defer w.Finish()

		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Text: strings.Repeat("word ", 550)}})
		w.Model.HoldNext(jobspec.RoleOptions)
		if r := w.Typed("open"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()

		if r := w.Save("Updated", false); r.Refusal != nil {
			t.Fatalf("Save refused: %+v", r.Refusal)
		}
		w.Model.Pending(jobspec.RoleOptions)[0].Default()
		w.Settle()

		for _, c := range w.Model.Calls() {
			if c.Call.Settings.Name != "First" || !c.Call.Settings.OptionsAfterNarration {
				t.Errorf("call %s got mutated settings %+v, want snapshot First/true", c.Role, c.Call.Settings)
			}
			if c.Call.Kind == "" {
				t.Errorf("call %s has empty CallKind", c.Role)
			}
		}

		lastID := w.Last()
		if r := w.Rewrite("make it darker"); r.Refusal != nil {
			t.Fatalf("Rewrite refused: %+v", r.Refusal)
		}
		w.Settle()
		draftCalls := w.Model.CallsOf(jobsuite.RoleDraft)
		if len(draftCalls) != 1 {
			t.Fatalf("got %d draft calls, want 1", len(draftCalls))
		}
		dc := draftCalls[0].Call
		if dc.Kind != jobspec.CallDraft || dc.Message != lastID || dc.DraftRequest != "make it darker" || dc.Settings.Name != "Updated" {
			t.Errorf("unexpected Draft call: %+v", dc)
		}
		if !strings.Contains(w.LastMessage(w.A()).Chat[0].Text, "darker") {
			t.Errorf("rewrite request not stored")
		}
	})
}

type cutOnlyMemory struct {
	inner jobspec.StoryMemory
}

func (m cutOnlyMemory) WriteAhead(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}

func (m cutOnlyMemory) Cut(ctx context.Context, call jobspec.Call, story jobspec.Story) (jobspec.MemoryPlan, error) {
	return m.inner.Cut(ctx, call, story)
}

func TestWriteMemorySkipsOuterRetryOnTransientCallError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			d.StoryMemory = cutOnlyMemory{inner: d.StoryMemory}
			return jobs.New(d)
		}, jobsuite.WithSmallHistory())
		defer w.Finish()

		if r := w.Edit(w.Last(), strings.Repeat("word ", 550)); r.Refusal != nil {
			t.Fatalf("Edit refused: %+v", r.Refusal)
		}

		w.Model.Next(jobspec.RoleStoryMemory, jobsuite.Plan{
			Answer: &jobsuite.Answer{Err: &jobspec.CallError{
				Failure: jobspec.CallRateLimited, Status: 429, Transient: true, Detail: "rate limited",
			}},
		})
		if r := w.Typed("go"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()
		if got := len(w.Model.CallsOf(jobspec.RoleStoryMemory)); got != 1 {
			t.Fatalf("transient MemoryWriter calls = %d, want 1 (no outer retry)", got)
		}

		bad := jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{
			Failure: jobspec.CallUnreadable, Detail: "bad json",
		}}}
		w.Model.Next(jobspec.RoleStoryMemory, bad)
		w.Model.Next(jobspec.RoleStoryMemory, bad)
		if r := w.Typed("go again"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()
		calls := w.Model.CallsOf(jobspec.RoleStoryMemory)
		if len(calls) != 3 {
			t.Fatalf("total MemoryWriter calls = %d, want 3 (1 transient + 2 non-transient)", len(calls))
		}
		if calls[1].Call.FinalAttempt || !calls[2].Call.FinalAttempt {
			t.Fatalf("FinalAttempt flags on non-transient retries = (%v, %v), want (false, true)",
				calls[1].Call.FinalAttempt, calls[2].Call.FinalAttempt)
		}
	})
}

func TestTriggerEventTraceValid(t *testing.T) {
	t.Parallel()
	batch := &tlc.Batch{}

	t.Run("ManualEvents", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine, jobsuite.WithShipped(func(s *ports.Shipped) {
				for i := range s.Worlds {
					if s.Worlds[i].Key != "alpha" {
						continue
					}
					s.Worlds[i].Triggers = append(s.Worlds[i].Triggers,
						world.Trigger{
							Key:       "ev_a",
							RoomID:    "vault",
							Narration: &world.TriggerNarration{Name: "Event A", Direction: "first event"},
						},
						world.Trigger{
							Key:       "ev_b",
							RoomID:    "vault",
							Narration: &world.TriggerNarration{Name: "Event B", Direction: "second event"},
						},
					)
				}
			}))
			defer checkObserver(t, w, batch, "trigger-event")

			ctx := t.Context()
			gRec, err := w.Mem.Game(ctx, w.A())
			if err != nil {
				t.Fatalf("Game: %v", err)
			}
			gRec.Settings.Events = story.EventsManual
			if rep := w.Eng.SaveGameSettings(ctx, w.A(), gRec.DisplayName, gRec.Settings); rep.Refusal != nil {
				t.Fatalf("SaveGameSettings refused: %+v", rep.Refusal)
			}

			if rep := w.Eng.TriggerEvent(ctx, w.Ref(), w.Last(), ""); rep.Refusal == nil || rep.Refusal.Status != 400 {
				t.Fatalf("empty trigger = %+v, want 400", rep.Refusal)
			}
			if rep := w.Eng.TriggerEvent(ctx, w.Ref(), 0, "ev_a"); rep.Refusal == nil || rep.Refusal.Status != 400 || rep.Refusal.Reason != jobspec.ReasonNoMessage {
				t.Fatalf("zero message = %+v, want 400 no-message", rep.Refusal)
			}
			if rep := w.Typed("step forward"); rep.Refusal != nil {
				t.Fatalf("Typed refused: %+v", rep.Refusal)
			}
			w.Settle()
			if rep := w.Delete(); rep.Refusal != nil {
				t.Fatalf("Delete refused: %+v", rep.Refusal)
			}
			if rep := w.Eng.TriggerEvent(ctx, w.Ref(), w.Last()-1, "ev_a"); rep.Refusal == nil || rep.Refusal.Status != 409 || rep.Refusal.Reason != jobspec.ReasonLastChanged {
				t.Fatalf("stale last = %+v, want 409 last-changed", rep.Refusal)
			}
			if rep := w.Eng.TriggerEvent(ctx, w.Ref(), w.Last(), "ev_a"); rep.Refusal == nil || rep.Refusal.Status != 400 {
				t.Fatalf("after typed input = %+v, want 400", rep.Refusal)
			}

			w.FireTrigger()
			if rep := w.Continue(); rep.Refusal != nil {
				t.Fatalf("Continue refused: %+v", rep.Refusal)
			}
			w.Settle()
			w.FireTrigger()
			if rep := w.Eng.TriggerEvent(ctx, w.Ref(), w.Last(), "ev_a"); rep.Refusal != nil {
				t.Fatalf("first TriggerEvent refused: %+v", rep.Refusal)
			}
			w.Settle()
			if rep := w.Eng.TriggerEvent(ctx, w.Ref(), w.Last(), "ev_b"); rep.Refusal != nil {
				t.Fatalf("second TriggerEvent after event_narration refused: %+v", rep.Refusal)
			}
			w.Settle()
			if got := w.StoryKinds(w.A()); got != "Narr Input Narr Event Event" {
				t.Fatalf("story kinds = %q, want Narr Input Narr Event Event", got)
			}
		})
	})

	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		refused, err := batch.Check("trigger-event")
		if err != nil {
			t.Fatalf("TLC could not check logs: %v", err)
		}
		for _, r := range refused {
			t.Errorf("TLC REFUSED %s", r)
		}
	})
}

func TestLastJobEndMarksAndClears(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false))
		defer w.Finish()
		ctx := t.Context()

		if got := w.Eng.Status(ctx, w.A()).LastJobEnd; got != jobspec.LastJobEndNone {
			t.Fatalf("initial LastJobEnd = %q, want empty", got)
		}

		w.Model.HoldNext(jobspec.RoleOptions)
		if r := w.Typed("first"); r.Refusal != nil {
			t.Fatalf("first Send refused: %+v", r.Refusal)
		}
		w.Settle()

		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther, Detail: "boom"}}})
		if r := w.Typed("second"); r.Refusal != nil {
			t.Fatalf("second Send refused: %+v", r.Refusal)
		}
		w.Settle()
		if got := w.Eng.Status(ctx, w.A()).LastJobEnd; got != jobspec.LastJobEndFailed {
			t.Fatalf("after second job failed = %q, want failed", got)
		}

		w.Model.Pending(jobspec.RoleOptions)[0].Default()
		w.Settle()
		if got := w.Eng.Status(ctx, w.A()).LastJobEnd; got != jobspec.LastJobEndFailed {
			t.Fatalf("superseded tail overwrote failed = %q, want failed", got)
		}

		if r := w.Stop(); r.Refusal != nil {
			t.Fatalf("Stop idle refused: %+v", r.Refusal)
		}
		if got := w.Eng.Status(ctx, w.A()).LastJobEnd; got != jobspec.LastJobEndNone {
			t.Fatalf("after idle Stop = %q, want empty", got)
		}

		w.Model.Next(jobspec.RoleOptions, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther, Detail: "options down"}}})
		if r := w.Send(jobspec.Action{Kind: jobspec.Options}); r.Refusal != nil {
			t.Fatalf("/options Send refused: %+v", r.Refusal)
		}
		w.Settle()
		if st := w.Eng.Status(ctx, w.A()); st.State != jobspec.StatusIdle || st.LastJobEnd != jobspec.LastJobEndFailed {
			t.Fatalf("after failed /options = %+v, want idle with LastJobEnd=failed", st)
		}

		if r := w.Send(jobspec.Action{Kind: jobspec.Options}); r.Refusal != nil {
			t.Fatalf("/options Send refused: %+v", r.Refusal)
		}
		w.Settle()
		if st := w.Eng.Status(ctx, w.A()); st.State != jobspec.StatusIdle || st.LastJobEnd != jobspec.LastJobEndDone {
			t.Fatalf("after succeeding /options = %+v, want idle with LastJobEnd=done", st)
		}

		w.Model.HoldNext(jobspec.RoleNarrator)
		if r := w.Typed("held"); r.Refusal != nil {
			t.Fatalf("held Send refused: %+v", r.Refusal)
		}
		w.Settle()
		held := w.Model.Pending(jobspec.RoleNarrator)[0]
		if r := w.Stop(); r.Refusal != nil {
			t.Fatalf("Stop busy refused: %+v", r.Refusal)
		}
		held.Default()
		w.Settle()
		if got := w.Eng.Status(ctx, w.A()).LastJobEnd; got != jobspec.LastJobEndStopped {
			t.Fatalf("after busy Stop = %q, want stopped", got)
		}

		w.FailStore(jobsuite.OpSetFailure)
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther, Detail: "narrator down"}}})
		if r := w.Typed("unsaved line"); r.Refusal != nil {
			t.Fatalf("unsaved line Send refused: %+v", r.Refusal)
		}
		w.Settle()
		if st := w.Eng.Status(ctx, w.A()); st.State != jobspec.StatusIdle || st.LastJobEnd != jobspec.LastJobEndFailed {
			t.Fatalf("after unsaved failure line = %+v, want idle with LastJobEnd=failed", st)
		}
	})
}

type scriptedMemory struct {
	plans []jobspec.MemoryPlan
}

func (m *scriptedMemory) WriteAhead(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}

func (m *scriptedMemory) Cut(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	if len(m.plans) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	p := m.plans[0]
	m.plans = m.plans[1:]
	return p, nil
}

type landingChunkModel struct {
	jobspec.Model
	landAt *jobspec.MemoryTarget
}

func (m *landingChunkModel) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	res, err := m.Model.MemoryWriter(ctx, call)
	res.Chunk.LandAt = m.landAt
	return res, err
}

func TestRunMemoryLoopDueAndLandingBehaviour(t *testing.T) {
	t.Parallel()
	t.Run("not due with messages skips memory writer", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			mem := &scriptedMemory{plans: []jobspec.MemoryPlan{{Due: false, Messages: []jobspec.MessageID{1}}}}
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				d.StoryMemory = mem
				return jobs.New(d)
			})
			defer w.Finish()

			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			w.Settle()
			if got := len(w.Model.CallsOf(jobspec.RoleStoryMemory)); got != 0 {
				t.Fatalf("MemoryWriter calls = %d, want 0 when Due=false", got)
			}
		})
	})

	t.Run("due with empty messages skips memory writer", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			mem := &scriptedMemory{plans: []jobspec.MemoryPlan{{Due: true, Messages: nil}}}
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				d.StoryMemory = mem
				return jobs.New(d)
			})
			defer w.Finish()

			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			w.Settle()
			if got := len(w.Model.CallsOf(jobspec.RoleStoryMemory)); got != 0 {
				t.Fatalf("MemoryWriter calls = %d, want 0 when Messages empty", got)
			}
		})
	})

	t.Run("landed chunk is not staged onto narrator call", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			mem := &scriptedMemory{plans: []jobspec.MemoryPlan{{Due: true, Messages: []jobspec.MessageID{1}}}}
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				d.Model = &landingChunkModel{Model: d.Model, landAt: &jobspec.MemoryTarget{Message: 1, SwipeIndex: 0}}
				d.StoryMemory = mem
				return jobs.New(d)
			})
			defer w.Finish()

			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			w.Settle()
			if got := len(w.Model.CallsOf(jobspec.RoleStoryMemory)); got != 1 {
				t.Fatalf("MemoryWriter calls = %d, want 1", got)
			}
			narr := w.Model.CallsOf(jobspec.RoleNarrator)
			if len(narr) != 1 || len(narr[0].Call.StagedMemory) != 0 {
				t.Fatalf("Narrator StagedMemory = %+v, want empty when LandAt is set", narr)
			}
		})
	})

	t.Run("unlanded chunk is staged onto narrator call", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			mem := &scriptedMemory{plans: []jobspec.MemoryPlan{{Due: true, Messages: []jobspec.MessageID{1}}}}
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				d.Model = &landingChunkModel{Model: d.Model, landAt: nil}
				d.StoryMemory = mem
				return jobs.New(d)
			})
			defer w.Finish()

			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			w.Settle()
			narr := w.Model.CallsOf(jobspec.RoleNarrator)
			if len(narr) != 1 || len(narr[0].Call.StagedMemory) != 1 {
				t.Fatalf("Narrator StagedMemory len = %d, want 1", len(narr[0].Call.StagedMemory))
			}
		})
	})
}

type cutFloorModel struct {
	jobspec.Model
	floor jobspec.CutFloor
}

func (m *cutFloorModel) Narrator(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	res, err := m.Model.Narrator(ctx, call)
	res.CutFloor = m.floor
	return res, err
}

type cutFloorSpyStore struct {
	jobspec.Store
	savedIDs   []jobspec.MessageID
	savedFloor *jobspec.CutFloor
}

func (s *cutFloorSpyStore) Update(ctx context.Context, id jobspec.GameID, fn func(jobspec.Tx) error) error {
	return s.Store.Update(ctx, id, func(tx jobspec.Tx) error {
		return fn(&cutFloorSpyTx{Tx: tx, spy: s})
	})
}

type cutFloorSpyTx struct {
	jobspec.Tx
	spy *cutFloorSpyStore
}

func (t *cutFloorSpyTx) SaveText(ctx context.Context, id jobspec.GameID, meta jobspec.WriteMeta, staged []jobspec.MemoryChunk, w *world.World, entries ...jobspec.StoryEntry) ([]jobspec.MessageID, error) {
	ids, err := t.Tx.SaveText(ctx, id, meta, staged, w, entries...)
	if err == nil {
		t.spy.savedIDs = append([]jobspec.MessageID(nil), ids...)
	}
	return ids, err
}

func (t *cutFloorSpyTx) SaveQuantifierResult(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, res jobspec.QuantifierResult, allowEvent bool, cf jobspec.CutFloor) (*jobspec.Fired, error) {
	cp := cf
	t.spy.savedFloor = &cp
	return t.Tx.SaveQuantifierResult(ctx, id, message, res, allowEvent, cf)
}

func TestStepWriteCutFloorPendingInputResolution(t *testing.T) {
	t.Parallel()
	t.Run("UsePendingInput resolves to saved input message ID", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var spy *cutFloorSpyStore
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				spy = &cutFloorSpyStore{Store: d.Store}
				d.Store = spy
				d.Model = &cutFloorModel{Model: d.Model, floor: jobspec.CutFloor{UsePendingInput: true}}
				return jobs.New(d)
			})
			defer w.Finish()

			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			w.Settle()
			if len(spy.savedIDs) != 2 || spy.savedFloor == nil {
				t.Fatalf("savedIDs=%v savedFloor=%+v", spy.savedIDs, spy.savedFloor)
			}
			if spy.savedFloor.UsePendingInput || spy.savedFloor.Message != spy.savedIDs[0] {
				t.Fatalf("SaveQuantifierResult CutFloor = %+v, want {Message: %d, UsePendingInput: false}", *spy.savedFloor, spy.savedIDs[0])
			}
		})
	})

	t.Run("NoCut is preserved rather than overwritten by input ID", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var spy *cutFloorSpyStore
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				spy = &cutFloorSpyStore{Store: d.Store}
				d.Store = spy
				d.Model = &cutFloorModel{Model: d.Model, floor: jobspec.CutFloor{NoCut: true}}
				return jobs.New(d)
			})
			defer w.Finish()

			if r := w.Typed("go"); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			w.Settle()
			if spy.savedFloor == nil || !spy.savedFloor.NoCut || spy.savedFloor.Message != 0 {
				t.Fatalf("SaveQuantifierResult CutFloor = %+v, want {NoCut: true}", spy.savedFloor)
			}
		})
	})
}

func TestStepQuantifyDisallowsEventOnDraftUseTypedInput(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		if r := w.Typed("look"); r.Refusal != nil {
			t.Fatalf("Typed refused: %+v", r.Refusal)
		}
		w.Settle()
		if r := w.Eng.Delete(t.Context(), w.Ref(), w.Last()); r.Refusal != nil {
			t.Fatalf("Delete refused: %+v", r.Refusal)
		}
		if r := w.Eng.Rewrite(t.Context(), w.Ref(), w.Last(), "tighter"); r.Refusal != nil {
			t.Fatalf("Rewrite refused: %+v", r.Refusal)
		}
		w.Settle()
		draft := w.LastMessage(w.A()).Chat[0].Drafts[0].ID

		w.FireTrigger()
		if r := w.Eng.DraftUse(t.Context(), w.Ref(), w.Last(), draft); r.Refusal != nil {
			t.Fatalf("DraftUse refused: %+v", r.Refusal)
		}
		w.Settle()
		if got := w.StoryKinds(w.A()); got != "Narr Input" {
			t.Fatalf("story kinds = %q, want no event fired on DraftUse(TypedInput)", got)
		}
	})
}

func TestStepEventUsesCallEventVsCallRetrigger(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		w.FireTrigger()
		if r := w.Typed("listen"); r.Refusal != nil {
			t.Fatalf("Typed refused: %+v", r.Refusal)
		}
		w.Settle()
		if r := w.Eng.Delete(t.Context(), w.Ref(), w.Last()); r.Refusal != nil {
			t.Fatalf("Delete event refused: %+v", r.Refusal)
		}
		if r := w.Eng.Retrigger(t.Context(), w.Ref(), w.Last()); r.Refusal != nil {
			t.Fatalf("Retrigger refused: %+v", r.Refusal)
		}
		w.Settle()

		calls := w.Model.CallsOf(jobspec.RoleNarrator)
		if len(calls) != 3 {
			t.Fatalf("narrator calls = %d, want 3 (typed, event, retrigger)", len(calls))
		}
		if calls[1].Call.Kind != jobspec.CallEvent {
			t.Errorf("event call kind = %q, want %q", calls[1].Call.Kind, jobspec.CallEvent)
		}
		if calls[2].Call.Kind != jobspec.CallRetrigger {
			t.Errorf("retrigger call kind = %q, want %q", calls[2].Call.Kind, jobspec.CallRetrigger)
		}
	})
}

func TestSaveFailureRecordsLineSavedFlag(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther}}})
		if r := w.Typed("saved"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()

		w.FailStore(jobsuite.OpSetFailure, jobsuite.Once())
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther}}})
		if r := w.Typed("unsaved"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()

		var flags []bool
		for _, st := range w.Rec.Steps() {
			if st.Name == jobspec.ActWriteFails {
				v, _ := st.Fields[jobspec.FieldLineSaved].(bool)
				flags = append(flags, v)
			}
		}
		if len(flags) != 2 || !flags[0] || flags[1] {
			t.Fatalf("ActWriteFails FieldLineSaved flags = %v, want [true false]", flags)
		}
	})
}

func TestPanickedReportsWriteFailsOnlyForStepWrite(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		boom := jobsuite.Boom()
		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &boom})
		if r := w.Typed("panic write"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()

		w.Model.Next(jobspec.RoleQuantifier, jobsuite.Plan{Answer: &boom})
		if r := w.Typed("panic quantify"); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		w.Settle()

		var writeFails, panics int
		for _, st := range w.Rec.Steps() {
			switch st.Name {
			case jobspec.ActWriteFails:
				if st.Fields[jobspec.FieldKind] == string(jobspec.FailInternal) {
					writeFails++
				}
			case jobspec.ActPanic:
				panics++
			}
		}
		if writeFails != 1 || panics != 1 {
			t.Fatalf("writeFails(internal)=%d panics=%d, want 1 and 1", writeFails, panics)
		}
	})
}
