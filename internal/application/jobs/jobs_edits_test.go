package jobs_test

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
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
		st, err := w.JobStore().Story(t.Context(), g)
		if err != nil || len(st) != 3 {
			t.Fatalf("story = %+v, err = %v", st, err)
		}
		inputID := st[1].ID
		narrID := st[2].ID

		for _, blank := range []string{"", "   \t\n  "} {
			r := w.Edit(narrID, blank)
			if r.Refusal == nil || r.Refusal.Status != 400 || r.Refusal.Reason != jobspec.ReasonInvalid {
				t.Fatalf("Edit(%q) = %+v, want 400 invalid", blank, r.Refusal)
			}
		}
		if d := dockOf(t, w, g); len(d.Offered) == 0 {
			t.Fatalf("refused Edit cleared dock: %+v", d)
		}

		if r := w.Edit(inputID, "peek carefully"); r.Refusal != nil {
			t.Fatalf("Edit earlier Input refused: %+v", r.Refusal)
		}
		if d := dockOf(t, w, g); len(d.Offered) == 0 {
			t.Fatalf("editing earlier Message cleared dock: %+v", d)
		}
		if n := w.Rec.Count(jobspec.ActEditClearDock); n != 0 {
			t.Fatalf("refused or earlier-Message edits reported %d EditClearDock steps, want 0", n)
		}

		wantOptFail := &failure.Failure{Line: "Options generation failed.", Raw: "bad parse"}
		wantGameFail := &jobspec.FailureLine{Kind: jobspec.FailCall, Failure: failure.Failure{Line: "The language model could not be reached.", Raw: "down"}}
		if err := w.JobStore().Update(t.Context(), g, func(tx jobspec.Tx) error {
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

		if r := w.Delete(); r.Refusal != nil {
			t.Fatalf("Delete refused: %+v", r.Refusal)
		}
		_ = w.JobStore().Update(t.Context(), g, func(tx jobspec.Tx) error {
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
			w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(false, false), jobsuite.WithSmallHistory())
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

			if r := w.Edit(w.Last(), strings.Repeat("word ", 550)+" revised opening narration."); r.Refusal != nil {
				t.Fatalf("Edit last Narration refused: %+v", r.Refusal)
			}
			if d := dockOf(t, w, w.A()); len(d.Offered) != 0 {
				t.Fatalf("Edit last Narration did not clear offered Options: %+v", d)
			}
			if n := w.Rec.Count(jobspec.ActEditClearDock); n != 1 {
				t.Fatalf("EditClearDock count = %d, want 1", n)
			}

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

type cardChangeModel struct {
	jobspec.Model
	changes []story.NewCardChange
}

func (m *cardChangeModel) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	res, err := m.Model.MemoryWriter(ctx, call)
	if err == nil && len(m.changes) > 0 && len(call.Messages) > 0 {
		for _, ch := range m.changes {
			ch.SourceMessageID = call.Messages[0]
			res.Chunk.CardChanges = append(res.Chunk.CardChanges, ch)
		}
		m.changes = nil
	}
	return res, err
}

func TestPlayerCardEditsAndNoopSetCardChangeUndoneRevision(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mdl := &cardChangeModel{
			changes: []story.NewCardChange{
				{
					Origin:       story.OriginMemoryWriter,
					TargetKind:   story.CardCharacter,
					TargetID:     "aria",
					TargetName:   "Aria",
					Field:        story.FieldScenario,
					ReplacedText: "World scenario.",
					NewText:      "Story scenario.",
				},
				{
					Origin:       story.OriginMemoryWriter,
					TargetKind:   story.CardCharacter,
					TargetID:     "aria",
					TargetName:   "Aria",
					Field:        story.FieldSecrets,
					ReplacedText: "World secrets.",
					NewText:      "Story secrets.",
				},
			},
		}
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			mdl.Model = d.Model
			d.Model = mdl
			return jobs.New(d)
		}, jobsuite.WithSmallHistory(), jobsuite.WithShipped(func(s *ports.Shipped) {
			for i := range s.Characters {
				if s.Characters[i].WorldKey == "alpha" && s.Characters[i].ID == "aria" {
					s.Characters[i].Scenario = "World scenario."
					s.Characters[i].Secrets = "World secrets."
				}
			}
		}))
		defer w.Finish()

		g := w.A()
		ctx := t.Context()
		ref := w.Ref()

		w.Model.Next(jobspec.RoleNarrator, jobsuite.Plan{Answer: &jobsuite.Answer{Text: strings.Repeat("word ", 550)}})
		if r := w.Typed("look"); r.Refusal != nil {
			t.Fatalf("Typed refused: %+v", r.Refusal)
		}
		w.Settle()

		ccs, err := w.Mem.CardChanges(ctx, g)
		if err != nil || len(ccs) != 2 {
			t.Fatalf("CardChanges = %+v, err = %v", ccs, err)
		}
		ccID := ccs[0].ID

		rev0 := jobspec.Revision(w.Ledger.Revision())
		noopRedo := w.Eng.SetCardChangeUndone(ctx, ref, jobspec.CardChangeUndo{CardChangeID: ccID, Undone: false})
		if noopRedo.Refusal != nil || noopRedo.Revision != rev0 {
			t.Fatalf("no-op redo = %+v, want rev %d unchanged", noopRedo, rev0)
		}

		undo := w.Eng.SetCardChangeUndone(ctx, ref, jobspec.CardChangeUndo{CardChangeID: ccID, Undone: true})
		if undo.Refusal != nil || undo.Revision <= rev0 {
			t.Fatalf("undo = %+v, want rev > %d", undo, rev0)
		}
		if ccs, err := w.Mem.CardChanges(ctx, g); err != nil || len(ccs) != 2 || !ccs[0].Undone {
			t.Fatalf("after undo card changes = %+v (err=%v)", ccs, err)
		}

		noopUndo := w.Eng.SetCardChangeUndone(ctx, ref, jobspec.CardChangeUndo{CardChangeID: ccID, Undone: true})
		if noopUndo.Refusal != nil || noopUndo.Revision != undo.Revision {
			t.Fatalf("no-op undo = %+v, want rev %d unchanged", noopUndo, undo.Revision)
		}

		redo := w.Eng.SetCardChangeUndone(ctx, ref, jobspec.CardChangeUndo{CardChangeID: ccID, Undone: false})
		if redo.Refusal != nil || redo.Revision <= noopUndo.Revision {
			t.Fatalf("redo = %+v, want rev > %d", redo, noopUndo.Revision)
		}

		edit := w.Eng.SavePlayerChanges(ctx, ref, jobspec.PlayerCardEdit{
			TargetKind: story.CardCharacter,
			TargetID:   "aria",
			Fields: []jobspec.PlayerFieldEdit{{
				Field:        story.FieldPersonality,
				StartingText: "Calm and observant",
				NewText:      "Player personality.",
			}},
		})
		if edit.Refusal != nil || edit.Revision <= redo.Revision {
			t.Fatalf("SavePlayerChanges = %+v, want rev > %d", edit, redo.Revision)
		}
		if pcs, err := w.Mem.PlayerChanges(ctx, g); err != nil || len(pcs) != 1 || pcs[0].NewText != "Player personality." {
			t.Fatalf("stored player changes = %+v (err=%v)", pcs, err)
		}

		reset := w.Eng.ResetPlayerField(ctx, ref, jobspec.PlayerFieldReset{
			TargetKind:   story.CardCharacter,
			TargetID:     "aria",
			Field:        story.FieldPersonality,
			StartingText: "Player personality.",
		})
		if reset.Refusal != nil || reset.Revision <= edit.Revision {
			t.Fatalf("ResetPlayerField = %+v, want rev > %d", reset, edit.Revision)
		}
		noopReset := w.Eng.ResetPlayerField(ctx, ref, jobspec.PlayerFieldReset{
			TargetKind:   story.CardCharacter,
			TargetID:     "aria",
			Field:        story.FieldPersonality,
			StartingText: "Calm and observant",
		})
		if noopReset.Refusal != nil || noopReset.Revision != reset.Revision {
			t.Fatalf("no-op reset = %+v, want rev %d unchanged", noopReset, reset.Revision)
		}

		editAfterStory := w.Eng.SavePlayerChanges(ctx, ref, jobspec.PlayerCardEdit{
			TargetKind: story.CardCharacter,
			TargetID:   "aria",
			Fields: []jobspec.PlayerFieldEdit{{
				Field:        story.FieldScenario,
				StartingText: "Story scenario.",
				NewText:      "Player over story.",
			}},
		})
		if editAfterStory.Refusal != nil || editAfterStory.Revision <= noopReset.Revision {
			t.Fatalf("SavePlayerChanges after CardChange = %+v, want rev > %d", editAfterStory, noopReset.Revision)
		}

		staleAfterEdit := w.Eng.SavePlayerChanges(ctx, ref, jobspec.PlayerCardEdit{
			TargetKind: story.CardCharacter,
			TargetID:   "aria",
			Fields: []jobspec.PlayerFieldEdit{{
				Field:        story.FieldScenario,
				StartingText: "Story scenario.",
				NewText:      "Stale edit.",
			}},
		})
		if staleAfterEdit.Refusal == nil || staleAfterEdit.Refusal.Reason != jobspec.ReasonConflict ||
			len(staleAfterEdit.Refusal.CardConflicts) != 1 || staleAfterEdit.Refusal.CardConflicts[0].CurrentText != "Player over story." {
			t.Fatalf("stale SavePlayerChanges after PlayerChange = %+v, want conflict with Player over story.", staleAfterEdit.Refusal)
		}

		resetAfterStory := w.Eng.ResetPlayerField(ctx, ref, jobspec.PlayerFieldReset{
			TargetKind:   story.CardCharacter,
			TargetID:     "aria",
			Field:        story.FieldScenario,
			StartingText: "Player over story.",
		})
		if resetAfterStory.Refusal != nil || resetAfterStory.Revision <= editAfterStory.Revision {
			t.Fatalf("ResetPlayerField after CardChange+PlayerChange = %+v, want rev > %d", resetAfterStory, editAfterStory.Revision)
		}

		afterResetEdit := w.Eng.SavePlayerChanges(ctx, ref, jobspec.PlayerCardEdit{
			TargetKind: story.CardCharacter,
			TargetID:   "aria",
			Fields: []jobspec.PlayerFieldEdit{{
				Field:        story.FieldScenario,
				StartingText: "World scenario.",
				NewText:      "After reset.",
			}},
		})
		if afterResetEdit.Refusal != nil || afterResetEdit.Revision <= resetAfterStory.Revision {
			t.Fatalf("SavePlayerChanges after reset = %+v, want rev > %d", afterResetEdit, resetAfterStory.Revision)
		}

		directReset := w.Eng.ResetPlayerField(ctx, ref, jobspec.PlayerFieldReset{
			TargetKind:   story.CardCharacter,
			TargetID:     "aria",
			Field:        story.FieldSecrets,
			StartingText: "Story secrets.",
		})
		if directReset.Refusal != nil || directReset.Revision <= afterResetEdit.Revision {
			t.Fatalf("direct ResetPlayerField after CardChange = %+v, want rev > %d", directReset, afterResetEdit.Revision)
		}
		noopDirectReset := w.Eng.ResetPlayerField(ctx, ref, jobspec.PlayerFieldReset{
			TargetKind:   story.CardCharacter,
			TargetID:     "aria",
			Field:        story.FieldSecrets,
			StartingText: "World secrets.",
		})
		if noopDirectReset.Refusal != nil || noopDirectReset.Revision != directReset.Revision {
			t.Fatalf("no-op reset after direct CardChange reset = %+v, want rev %d unchanged", noopDirectReset, directReset.Revision)
		}
	})
}
