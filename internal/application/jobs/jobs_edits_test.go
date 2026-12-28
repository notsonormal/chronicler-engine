package jobs_test

import (
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

func TestEditRefusesBlankAndClearsDockOnlyOnLastNarration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false))
		defer w.Finish()

		w.Typed("look")
		w.Settle()
		g := w.A()
		st, err := w.Store.Story(t.Context(), g)
		if err != nil || len(st) != 3 {
			t.Fatalf("story = %+v, err = %v", st, err)
		}
		inputID := st[1].ID
		narrID := st[2].ID

		// Blank or whitespace-only edit is refused with 400 and leaves dock and text untouched.
		for _, blank := range []string{"", "   \t\n  "} {
			r := w.Edit(narrID, blank)
			if r.Refusal == nil || r.Refusal.Status != 400 || r.Refusal.Reason != jobspec.ReasonInvalid {
				t.Fatalf("Edit(%q) = %+v, want 400 invalid", blank, r.Refusal)
			}
		}
		if d := dockOf(t, w, g); len(d.Offered) == 0 {
			t.Fatalf("refused Edit cleared dock: %+v", d)
		}

		// Editing an earlier Message keeps offered Options intact.
		if r := w.Edit(inputID, "peek carefully"); r.Refusal != nil {
			t.Fatalf("Edit earlier Input refused: %+v", r.Refusal)
		}
		if d := dockOf(t, w, g); len(d.Offered) == 0 {
			t.Fatalf("editing earlier Message cleared dock: %+v", d)
		}
		if n := w.Rec.Count(jobspec.ActEditClearDock); n != 0 {
			t.Fatalf("refused or earlier-Message edits reported %d EditClearDock steps, want 0", n)
		}

		// Editing the last Narration clears offered Options while keeping Options failure and Game failure line.
		wantOptFail := &failure.Failure{Line: "Options generation failed.", Raw: "bad parse"}
		wantGameFail := &jobspec.FailureLine{Kind: jobspec.FailCall, Failure: failure.Failure{Line: "The language model could not be reached.", Raw: "down"}}
		if err := w.Store.Update(t.Context(), g, func(tx jobspec.Tx) error {
			if err := tx.SetDock(t.Context(), g, jobspec.Dock{Offered: []string{"old"}, Failure: wantOptFail}); err != nil {
				return err
			}
			return tx.SetFailure(t.Context(), g, wantGameFail)
		}); err != nil {
			t.Fatal(err)
		}
		if r := w.Edit(narrID, "A revised narration."); r.Refusal != nil {
			t.Fatalf("Edit last Narration refused: %+v", r.Refusal)
		}
		if d := dockOf(t, w, g); len(d.Offered) != 0 || d.Failure == nil || d.Failure.Line != wantOptFail.Line {
			t.Fatalf("editing last Narration did not preserve Options failure while clearing offered: %+v", d)
		}
		if f, ok := w.Eng.Failure(t.Context(), g); !ok || f.Line != wantGameFail.Line {
			t.Fatalf("editing last Narration did not preserve Game failure line: %+v (%v)", f, ok)
		}
		if n := w.Rec.Count(jobspec.ActEditClearDock); n != 1 {
			t.Fatalf("editing last Narration reported %d EditClearDock steps, want 1", n)
		}

		// Editing the last Message when it is a typed Input keeps offered Options.
		if r := w.Delete(); r.Refusal != nil {
			t.Fatalf("Delete refused: %+v", r.Refusal)
		}
		_ = w.Store.Update(t.Context(), g, func(tx jobspec.Tx) error {
			return tx.SetDock(t.Context(), g, jobspec.Dock{Offered: []string{"opt"}})
		})
		if r := w.Edit(inputID, "still looking"); r.Refusal != nil {
			t.Fatalf("Edit last Input refused: %+v", r.Refusal)
		}
		if d := dockOf(t, w, g); len(d.Offered) != 1 {
			t.Fatalf("editing last Input cleared dock: %+v", d)
		}
		if n := w.Rec.Count(jobspec.ActEditClearDock); n != 1 {
			t.Fatalf("editing last Input reported %d EditClearDock steps, want 1", n)
		}
	})
}

func TestEditLastNarrationClearsDockBeforeAutoplayTraceValid(t *testing.T) {
	t.Parallel()
	batch := &tlc.Batch{}

	t.Run("OptionsThenEditThenAutoplayWithWriteAhead", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(false, false))
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("edit-clear-dock-autoplay", log)
			}()

			if r := w.Options(); r.Refusal != nil {
				t.Fatalf("/options refused: %+v", r.Refusal)
			}
			w.Settle()
			if d := dockOf(t, w, w.A()); len(d.Offered) == 0 {
				t.Fatalf("expected offered Options before Edit, got %+v", d)
			}

			if r := w.Edit(w.Last(), "A revised opening narration."); r.Refusal != nil {
				t.Fatalf("Edit last Narration refused: %+v", r.Refusal)
			}
			if d := dockOf(t, w, w.A()); len(d.Offered) != 0 {
				t.Fatalf("Edit last Narration did not clear offered Options: %+v", d)
			}
			if n := w.Rec.Count(jobspec.ActEditClearDock); n != 1 {
				t.Fatalf("EditClearDock count = %d, want 1", n)
			}

			w.Memory.WriteAheadAt = 1
			cycles := 1
			if r := w.Autoplay(&cycles); r.Refusal != nil {
				t.Fatalf("StartAutoplay refused: %+v", r.Refusal)
			}
			w.Settle()

			calls := w.Model.CallsOf(jobspec.RoleNarrator)
			if len(calls) == 0 || calls[0].Call.Kind != jobspec.CallImpersonate {
				t.Fatalf("first autoplay narrator call = %+v, want CallImpersonate after dock cleared by Edit", calls)
			}
			if n := w.Rec.Count(jobspec.ActWriteAheadDone); n == 0 {
				t.Fatalf("expected WriteAheadDone during autoplay run after Edit")
			}
		})
	})

	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		refused, err := batch.Check("edit-clear-dock")
		if err != nil {
			t.Fatalf("TLC could not check logs: %v", err)
		}
		t.Logf("TLC checked %d logs, refused %d", batch.Len(), len(refused))
		for _, r := range refused {
			t.Errorf("TLC REFUSED %s", r)
		}
	})
}

func TestGuideBlankRefusalUsesSpecText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := jobsuite.NewWorld(t, newEngine)
		defer w.Finish()

		r := w.Eng.Send(t.Context(), w.Ref(), jobspec.Action{Kind: jobspec.Guide, Text: "   "})
		if r.Refusal == nil || r.Refusal.Status != 400 || !strings.Contains(strings.Join(r.Refusal.Lines, " "), "Enter a direction after /guide") {
			t.Fatalf("blank /guide refusal = %+v", r.Refusal)
		}
	})
}
