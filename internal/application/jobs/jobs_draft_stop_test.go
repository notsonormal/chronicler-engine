package jobs_test

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

type splitCutMemory struct {
	jobspec.StoryMemory
	remaining int
}

func (m *splitCutMemory) Cut(_ context.Context, _ jobspec.Call, _ jobspec.Story) (jobspec.MemoryPlan, error) {
	if m.remaining <= 0 {
		return jobspec.MemoryPlan{}, nil
	}
	m.remaining--
	return jobspec.MemoryPlan{Due: true, Messages: []jobspec.MessageID{1}}, nil
}

type countingSaveMemStore struct {
	jobspec.Store
	saves *atomic.Int32
}

func (s countingSaveMemStore) Update(ctx context.Context, id jobspec.GameID, fn func(jobspec.Tx) error) error {
	return s.Store.Update(ctx, id, func(tx jobspec.Tx) error {
		return fn(countingSaveMemTx{Tx: tx, saves: s.saves})
	})
}

type countingSaveMemTx struct {
	jobspec.Tx
	saves *atomic.Int32
}

func (t countingSaveMemTx) SaveMemory(ctx context.Context, id jobspec.GameID, chunk jobspec.MemoryChunk) error {
	if err := t.Tx.SaveMemory(ctx, id, chunk); err != nil {
		return err
	}
	t.saves.Add(1)
	return nil
}

func lastDraftID(t *testing.T, w *jobsuite.World) jobspec.DraftID {
	t.Helper()
	msgs, err := w.JobStore().Story(t.Context(), w.A())
	if err != nil || len(msgs) == 0 {
		t.Fatalf("Story failed: %+v, %v", msgs, err)
	}
	last := msgs[len(msgs)-1]
	if len(last.Chat) == 0 || len(last.Chat[len(last.Chat)-1].Drafts) == 0 {
		t.Fatalf("last message has no draft: %+v", last)
	}
	ds := last.Chat[len(last.Chat)-1].Drafts
	return ds[len(ds)-1].ID
}

func chatAt(t *testing.T, w *jobsuite.World, msgID jobspec.MessageID, swipeIdx int) []story.RewriteRequest {
	t.Helper()
	rec, err := w.Mem.GameFileRecords(t.Context(), w.A())
	if err != nil {
		t.Fatalf("GameFileRecords failed: %v", err)
	}
	for _, rc := range rec.RewriteChats {
		if rc.MessageID == msgID && rc.SwipeIndex == swipeIdx {
			return rc.Requests
		}
	}
	return nil
}

func TestDraftStopAtEachModelCallTraceValid(t *testing.T) {
	t.Parallel()
	batch := &tlc.Batch{}

	t.Run("StopDuringDraftMemoryWriterFirstCall", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			splitMem := &splitCutMemory{remaining: 1}
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				splitMem.StoryMemory = d.StoryMemory
				d.StoryMemory = splitMem
				return jobs.New(d)
			})
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-stop-mem-1", log)
			}()

			w.Model.HoldNext(jobspec.RoleStoryMemory)
			if r := w.Rewrite("Shorter"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()

			st := w.Eng.Status(t.Context(), w.A())
			if st.State != jobspec.StatusThinking || st.Label != jobspec.LabelMemory || !st.Draft {
				t.Fatalf("during Draft memory writer status = %+v, want Thinking %q with Draft=true", st, jobspec.LabelMemory)
			}
			held := w.Model.Pending(jobspec.RoleStoryMemory)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Default()
			w.Settle()

			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusIdle {
				t.Fatalf("after Stop status = %+v, want idle", st)
			}
			msgs, _ := w.JobStore().Story(t.Context(), w.A())
			last := msgs[len(msgs)-1]
			if last.Swipes != 1 || len(last.Chat) != 1 || len(last.Chat[0].Drafts) != 0 {
				t.Fatalf("after Stop at memory call 1: last = %+v", last)
			}
		})
	})

	t.Run("StopDuringDraftMemoryWriterSecondCall", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			splitMem := &splitCutMemory{remaining: 2}
			var memSaves atomic.Int32
			w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
				d.Store = countingSaveMemStore{Store: d.Store, saves: &memSaves}
				splitMem.StoryMemory = d.StoryMemory
				d.StoryMemory = splitMem
				return jobs.New(d)
			})
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-stop-mem-2", log)
			}()

			w.Model.Next(jobspec.RoleStoryMemory, jobsuite.Plan{Answer: &jobsuite.Answer{}})
			w.Model.HoldNext(jobspec.RoleStoryMemory)
			if r := w.Rewrite("Shorter"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()

			if got := memSaves.Load(); got != 1 {
				t.Fatalf("first writer call did not save before second call held: SaveMemory=%d", got)
			}
			held := w.Model.Pending(jobspec.RoleStoryMemory)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Default()
			w.Settle()

			if got := memSaves.Load(); got != 1 {
				t.Fatalf("late second writer call wrote memory: SaveMemory=%d, want 1", got)
			}
			msgs, _ := w.JobStore().Story(t.Context(), w.A())
			last := msgs[len(msgs)-1]
			if last.Swipes != 1 || len(last.Chat) != 1 || len(last.Chat[0].Drafts) != 0 {
				t.Fatalf("after Stop at memory call 2: last = %+v", last)
			}
		})
	})

	t.Run("StopDuringDraftCall", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine)
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-stop-call", log)
			}()

			w.Model.HoldNext(jobsuite.RoleDraft)
			if r := w.Rewrite("Shorter"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()

			st := w.Eng.Status(t.Context(), w.A())
			if st.State != jobspec.StatusThinking || st.Label != jobspec.LabelDraft {
				t.Fatalf("during Draft call status = %+v, want Thinking %q", st, jobspec.LabelDraft)
			}
			held := w.Model.Pending(jobsuite.RoleDraft)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Text("Late draft text.")
			w.Settle()

			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusIdle {
				t.Fatalf("after Stop status = %+v, want idle", st)
			}
			msgs, _ := w.JobStore().Story(t.Context(), w.A())
			last := msgs[len(msgs)-1]
			if last.Swipes != 1 || len(last.Chat) != 1 || len(last.Chat[0].Drafts) != 0 {
				t.Fatalf("late Draft answer wrote into chat or story: %+v", last)
			}
		})
	})

	t.Run("StopDuringDraftUseQuantifier", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine)
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-use-stop-quantifier", log)
			}()

			if r := w.Rewrite("Shorter"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()
			draftID := lastDraftID(t, w)
			w.Model.HoldNext(jobspec.RoleQuantifier)
			if r := w.DraftUse(draftID); r.Refusal != nil {
				t.Fatalf("DraftUse refused: %+v", r.Refusal)
			}
			w.Settle()

			held := w.Model.Pending(jobspec.RoleQuantifier)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Default()
			w.Settle()

			msgs, _ := w.JobStore().Story(t.Context(), w.A())
			last := msgs[len(msgs)-1]
			oldChat := chatAt(t, w, last.ID, 0)
			if last.Swipes != 2 || last.Active != 2 || len(last.Chat) != 0 || len(oldChat) != 1 || len(oldChat[0].Drafts) != 1 || !oldChat[0].Drafts[0].Used {
				t.Fatalf("Stop during DraftUse quantifier must keep swipe, empty new chat and used mark on old swipe: last=%+v oldChat=%+v", last, oldChat)
			}
		})
	})

	t.Run("StopDuringDraftUseEvent", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine)
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-use-stop-event", log)
			}()

			if r := w.Rewrite("Shorter"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()
			w.FireTrigger()
			w.Model.HoldNext(jobspec.RoleNarrator)
			if r := w.DraftUse(lastDraftID(t, w)); r.Refusal != nil {
				t.Fatalf("DraftUse refused: %+v", r.Refusal)
			}
			w.Settle()

			held := w.Model.Pending(jobspec.RoleNarrator)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Text("Late event text.")
			w.Settle()

			msgs, _ := w.JobStore().Story(t.Context(), w.A())
			oldChat := chatAt(t, w, msgs[0].ID, 0)
			if len(msgs) != 1 || msgs[0].Swipes != 2 || msgs[0].Active != 2 || len(msgs[0].Chat) != 0 ||
				len(oldChat) != 1 || len(oldChat[0].Drafts) != 1 || !oldChat[0].Drafts[0].Used {
				t.Fatalf("Stop during DraftUse event changed story unexpectedly: %+v oldChat=%+v", msgs, oldChat)
			}
		})
	})

	t.Run("StopDuringDraftUseOptions", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine, jobsuite.Toggles(true, false))
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-use-stop-options", log)
			}()

			if r := w.Rewrite("Shorter"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()
			w.Model.HoldNext(jobspec.RoleOptions)
			if r := w.DraftUse(lastDraftID(t, w)); r.Refusal != nil {
				t.Fatalf("DraftUse refused: %+v", r.Refusal)
			}
			w.Settle()

			held := w.Model.Pending(jobspec.RoleOptions)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Answer(jobsuite.Answer{Options: []string{"Late option"}})
			w.Settle()

			if d := dockOf(t, w, w.A()); len(d.Offered) != 0 {
				t.Fatalf("late Options after Stop wrote dock: %+v", d)
			}
		})
	})

	t.Run("StopDuringDraftUseWriteAheadOnTypedInput", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine, jobsuite.WithSmallHistory())
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-use-stop-wa-input", log)
			}()

			w.Typed("I walk north.")
			w.Settle()
			if r := w.Delete(); r.Refusal != nil {
				t.Fatalf("Delete refused: %+v", r.Refusal)
			}
			w.Model.Next(jobsuite.RoleDraft, jobsuite.Plan{Answer: &jobsuite.Answer{Text: strings.Repeat("word ", 550)}})
			if r := w.Rewrite("More fear"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()
			w.Model.HoldNext(jobspec.RoleStoryMemory)
			if r := w.DraftUse(lastDraftID(t, w)); r.Refusal != nil {
				t.Fatalf("DraftUse refused: %+v", r.Refusal)
			}
			w.Settle()

			st := w.Eng.Status(t.Context(), w.A())
			if !st.SendHeld || !st.Busy || st.Step != jobspec.StepWriteAhead || st.Label != jobspec.LabelMemory {
				t.Fatalf("during typed Input DraftUse write-ahead status = %+v", st)
			}
			held := w.Model.Pending(jobspec.RoleStoryMemory)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Default()
			w.Settle()

			msgs, _ := w.JobStore().Story(t.Context(), w.A())
			last := msgs[len(msgs)-1]
			oldChat := chatAt(t, w, last.ID, 0)
			if last.Swipes != 2 || last.Active != 2 || len(last.Chat) != 0 || len(oldChat) != 1 || len(oldChat[0].Drafts) != 1 || !oldChat[0].Drafts[0].Used {
				t.Fatalf("Stop during typed Input write-ahead lost swipe, empty chat or used mark: last=%+v oldChat=%+v", last, oldChat)
			}
		})
	})

	t.Run("StopDuringDraftUseWriteAheadOnNarration", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := jobsuite.NewWorld(t, newEngine, jobsuite.WithSmallHistory())
			defer func() {
				log := w.Rec.Log()
				problems := w.Rec.Problems()
				w.Finish()
				if len(problems) > 0 {
					t.Errorf("observer problems: %s", strings.Join(problems, "; "))
				}
				batch.Add("draft-use-stop-wa-narr", log)
			}()

			w.Model.Next(jobsuite.RoleDraft, jobsuite.Plan{Answer: &jobsuite.Answer{Text: strings.Repeat("word ", 550)}})
			if r := w.Rewrite("Shorter"); r.Refusal != nil {
				t.Fatalf("Rewrite refused: %+v", r.Refusal)
			}
			w.Settle()
			w.Model.HoldNext(jobspec.RoleStoryMemory)
			if r := w.DraftUse(lastDraftID(t, w)); r.Refusal != nil {
				t.Fatalf("DraftUse refused: %+v", r.Refusal)
			}
			w.Settle()

			st := w.Eng.Status(t.Context(), w.A())
			if st.SendHeld || !st.Busy || st.Step != jobspec.StepWriteAhead || st.Label != jobspec.LabelMemory {
				t.Fatalf("during Narration DraftUse write-ahead status = %+v", st)
			}
			held := w.Model.Pending(jobspec.RoleStoryMemory)[0]
			if r := w.Stop(); r.Refusal != nil {
				t.Fatalf("Stop refused: %+v", r.Refusal)
			}
			held.Default()
			w.Settle()

			if st := w.Eng.Status(t.Context(), w.A()); st.Busy || st.State != jobspec.StatusIdle {
				t.Fatalf("after Stop status = %+v, want idle", st)
			}
		})
	})

	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		refused, err := batch.Check("draft-stop")
		if err != nil {
			t.Fatalf("TLC could not check logs: %v", err)
		}
		t.Logf("TLC checked %d logs, refused %d", batch.Len(), len(refused))
		for _, r := range refused {
			t.Errorf("TLC REFUSED %s", r)
		}
	})
}
