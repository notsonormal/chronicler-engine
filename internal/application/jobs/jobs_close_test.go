package jobs_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

type trackingStore struct {
	jobspec.Store
	closedCalls atomic.Int64
	isClosed    atomic.Bool
	onStory     func(context.Context) error
}

func (s *trackingStore) note(ctx context.Context) {
	if s.isClosed.Load() || (ctx != nil && ctx.Err() != nil) {
		s.closedCalls.Add(1)
	}
}

func (s *trackingStore) Game(ctx context.Context, id jobspec.GameID) (jobspec.Game, error) {
	s.note(ctx)
	return s.Store.Game(ctx, id)
}

func (s *trackingStore) Settings(ctx context.Context, id jobspec.GameID) (jobspec.Settings, error) {
	s.note(ctx)
	return s.Store.Settings(ctx, id)
}

func (s *trackingStore) Story(ctx context.Context, id jobspec.GameID) (jobspec.Story, error) {
	s.note(ctx)
	if s.onStory != nil {
		if err := s.onStory(ctx); err != nil {
			return nil, err
		}
	}
	return s.Store.Story(ctx, id)
}

func (s *trackingStore) Dock(ctx context.Context, id jobspec.GameID) (jobspec.Dock, error) {
	s.note(ctx)
	return s.Store.Dock(ctx, id)
}

func (s *trackingStore) Read(ctx context.Context, id jobspec.GameID, rec jobspec.Record) error {
	s.note(ctx)
	return s.Store.Read(ctx, id, rec)
}

func (s *trackingStore) Update(ctx context.Context, id jobspec.GameID, fn func(jobspec.Tx) error) error {
	s.note(ctx)
	return s.Store.Update(ctx, id, fn)
}

func (s *trackingStore) RecordCall(ctx context.Context, call jobspec.CallRecord) (int64, error) {
	s.note(ctx)
	return s.Store.RecordCall(ctx, call)
}

func (s *trackingStore) Exists(ctx context.Context, id jobspec.GameID) (bool, error) {
	s.note(ctx)
	return s.Store.Exists(ctx, id)
}

func (s *trackingStore) Initial(ctx context.Context) (jobspec.GameID, bool, error) {
	s.note(ctx)
	return s.Store.Initial(ctx)
}

func (s *trackingStore) CheckStartState(ctx context.Context, id jobspec.GameID, validateRoom bool) (any, error) {
	s.note(ctx)
	return s.Store.CheckStartState(ctx, id, validateRoom)
}

func (s *trackingStore) CheckActiveRoom(ctx context.Context, id jobspec.GameID, worldSnap any) error {
	s.note(ctx)
	return s.Store.CheckActiveRoom(ctx, id, worldSnap)
}

type blockingModel struct {
	jobspec.Model
	narrator func(context.Context, jobspec.Call) (jobspec.NarratorResult, error)
	memWrite func(context.Context, jobspec.Call) (jobspec.MemoryWriteResult, error)
}

func (m *blockingModel) Narrator(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	if m.narrator != nil {
		return m.narrator(ctx, call)
	}
	return m.Model.Narrator(ctx, call)
}

func (m *blockingModel) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	if m.memWrite != nil {
		return m.memWrite(ctx, call)
	}
	return m.Model.MemoryWriter(ctx, call)
}

type blockingMemory struct {
	cut        func(context.Context) (jobspec.MemoryPlan, error)
	writeAhead func(context.Context) (jobspec.MemoryPlan, error)
	waDue      bool
}

func (m *blockingMemory) WriteAheadDue(context.Context, jobspec.GameID, jobspec.Story, int, int, jobspec.Settings) (bool, error) {
	return m.waDue, nil
}

func (m *blockingMemory) WriteAhead(ctx context.Context, _ jobspec.Call, _ jobspec.Story) (jobspec.MemoryPlan, error) {
	if m.writeAhead != nil {
		return m.writeAhead(ctx)
	}
	return jobspec.MemoryPlan{}, nil
}

func (m *blockingMemory) Cut(ctx context.Context, _ jobspec.Call, _ jobspec.Story) (jobspec.MemoryPlan, error) {
	if m.cut != nil {
		return m.cut(ctx)
	}
	return jobspec.MemoryPlan{}, nil
}

func TestCloseCancelsInFlightWorkWithNoPostCloseStoreCalls(t *testing.T) {
	t.Run("narrator_in_flight", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			base := jobsuite.NewStore()
			g := base.AddGame("First", false)
			ts := &trackingStore{Store: base}
			entered := make(chan struct{})
			mdl := &blockingModel{
				Model: jobsuite.NewModel(),
				narrator: func(ctx context.Context, _ jobspec.Call) (jobspec.NarratorResult, error) {
					close(entered)
					<-ctx.Done()
					return jobspec.NarratorResult{}, ctx.Err()
				},
			}
			eng := jobs.New(jobspec.Deps{Store: ts, Model: mdl, Clock: jobsuite.NewClock()})
			if r := eng.Send(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: g}, jobspec.Action{Kind: jobspec.Typed, Text: "look"}); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			<-entered
			eng.Close()
			ts.isClosed.Store(true)
			synctest.Wait()
			if got := ts.closedCalls.Load(); got != 0 {
				t.Fatalf("store calls after Close = %d, want 0", got)
			}
		})
	})

	t.Run("write_ahead_and_retry_loop", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			base := jobsuite.NewStore()
			g := base.AddGame("First", false)
			ts := &trackingStore{Store: base}
			entered := make(chan struct{})
			var attempts atomic.Int64
			mdl := &blockingModel{
				Model: jobsuite.NewModel(),
				memWrite: func(ctx context.Context, _ jobspec.Call) (jobspec.MemoryWriteResult, error) {
					attempts.Add(1)
					close(entered)
					<-ctx.Done()
					return jobspec.MemoryWriteResult{}, ctx.Err()
				},
			}
			mem := &blockingMemory{
				waDue: true,
				writeAhead: func(context.Context) (jobspec.MemoryPlan, error) {
					return jobspec.MemoryPlan{Due: true, Messages: []jobspec.MessageID{1}, Text: "1"}, nil
				},
			}
			eng := jobs.New(jobspec.Deps{Store: ts, Model: mdl, Clock: jobsuite.NewClock(), StoryMemory: mem})
			if r := eng.Send(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: g}, jobspec.Action{Kind: jobspec.Typed, Text: "wait"}); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			<-entered
			eng.Close()
			ts.isClosed.Store(true)
			synctest.Wait()
			if got := attempts.Load(); got != 1 {
				t.Fatalf("MemoryWriter attempts = %d, want 1 (no retry after Close)", got)
			}
			if got := ts.closedCalls.Load(); got != 0 {
				t.Fatalf("store calls after Close = %d, want 0", got)
			}
		})
	})

	t.Run("memory_cut_error_after_close_skips_narrator", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			base := jobsuite.NewStore()
			g := base.AddGame("First", false)
			ts := &trackingStore{Store: base}
			entered := make(chan struct{})
			var narratorCalls atomic.Int64
			mdl := &blockingModel{
				Model: jobsuite.NewModel(),
				narrator: func(context.Context, jobspec.Call) (jobspec.NarratorResult, error) {
					narratorCalls.Add(1)
					return jobspec.NarratorResult{Text: "should not run"}, nil
				},
			}
			mem := &blockingMemory{
				cut: func(ctx context.Context) (jobspec.MemoryPlan, error) {
					close(entered)
					<-ctx.Done()
					return jobspec.MemoryPlan{}, errors.New("cut cancelled")
				},
			}
			eng := jobs.New(jobspec.Deps{Store: ts, Model: mdl, Clock: jobsuite.NewClock(), StoryMemory: mem})
			if r := eng.Send(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: g}, jobspec.Action{Kind: jobspec.Typed, Text: "look"}); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			<-entered
			eng.Close()
			ts.isClosed.Store(true)
			synctest.Wait()
			if got := narratorCalls.Load(); got != 0 {
				t.Fatalf("Narrator called %d times after Close during Cut", got)
			}
			if got := ts.closedCalls.Load(); got != 0 {
				t.Fatalf("store calls after Close = %d, want 0", got)
			}
		})
	})

	t.Run("autoplay_read_run_plan_cancels_on_close", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			base := jobsuite.NewStore()
			g := base.AddGame("First", false)
			entered := make(chan struct{})
			var seen int
			ts := &trackingStore{
				Store: base,
				onStory: func(ctx context.Context) error {
					seen++
					if seen == 1 {
						return nil
					}
					close(entered)
					<-ctx.Done()
					return ctx.Err()
				},
			}
			eng := jobs.New(jobspec.Deps{Store: ts, Model: jobsuite.NewModel(), Clock: jobsuite.NewClock()})
			one := 1
			if r := eng.StartAutoplay(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: g}, &one); r.Refusal != nil {
				t.Fatalf("StartAutoplay refused: %+v", r.Refusal)
			}
			<-entered
			eng.Close()
			ts.isClosed.Store(true)
			synctest.Wait()
			if got := ts.closedCalls.Load(); got != 0 {
				t.Fatalf("store calls after Close = %d, want 0", got)
			}
		})
	})
}

func TestSnapshotClearsPendingOnGameReadError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		base := jobsuite.NewStore()
		g := base.AddGame("First", false)
		mdl := &blockingModel{
			Model: jobsuite.NewModel(),
			narrator: func(ctx context.Context, _ jobspec.Call) (jobspec.NarratorResult, error) {
				<-ctx.Done()
				return jobspec.NarratorResult{}, ctx.Err()
			},
		}
		eng := jobs.New(jobspec.Deps{Store: base, Model: mdl, Clock: jobsuite.NewClock()})
		defer eng.Close()

		if r := eng.Send(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: g}, jobspec.Action{Kind: jobspec.Typed, Text: "look"}); r.Refusal != nil {
			t.Fatalf("Send refused: %+v", r.Refusal)
		}
		synctest.Wait()

		okSnap := eng.Snapshot(context.Background(), g)
		if !okSnap.HasPending || okSnap.Pending != "look" || okSnap.Status.State != jobspec.StatusThinking {
			t.Fatalf("busy snapshot = %+v, want Thinking with pending 'look'", okSnap)
		}

		base.Fail(jobsuite.ReadOp(jobspec.RecordGame), jobsuite.Once())
		errSnap := eng.Snapshot(context.Background(), g)
		if errSnap.Status.State != jobspec.StatusFailed || errSnap.HasPending {
			t.Fatalf("failed-read snapshot = %+v, want StatusFailed with HasPending=false", errSnap)
		}
	})
}
