package jobs_test

import (
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

type lifeStep struct {
	name   string
	fields observe.Fields
}

type lifeStepRecorder struct {
	mu    sync.Mutex
	steps []lifeStep
}

func (r *lifeStepRecorder) Step(name string, fields observe.Fields) {
	cp := observe.Fields{}
	for k, v := range fields {
		cp[k] = v
	}
	r.mu.Lock()
	r.steps = append(r.steps, lifeStep{name: name, fields: cp})
	r.mu.Unlock()
}

func (r *lifeStepRecorder) names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.steps))
	for i, s := range r.steps {
		out[i] = s.name
	}
	return out
}

func (r *lifeStepRecorder) snapshot() []lifeStep {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.steps)
}

func TestDraftUseEmitsGameLifeJobStartWhenStartingJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var eng *jobs.Engine
		w := jobsuite.NewWorld(t, func(d jobspec.Deps) jobspec.Engine {
			eng = jobs.New(d)
			return eng
		})
		defer w.Finish()

		life := &lifeStepRecorder{}
		eng.SetGameLifeObserver(life)

		g := w.A()
		st, err := w.Store.Story(t.Context(), g)
		if err != nil || len(st) == 0 {
			t.Fatalf("story = %+v, err = %v", st, err)
		}
		var draftID jobspec.DraftID
		if err := w.Store.Update(t.Context(), g, func(tx jobspec.Tx) error {
			if err := tx.AddChatRequest(t.Context(), g, st[len(st)-1].ID, "shorter"); err != nil {
				return err
			}
			var serr error
			draftID, serr = tx.StoreDraft(t.Context(), g, st[len(st)-1].ID, "A shorter opening.")
			return serr
		}); err != nil {
			t.Fatal(err)
		}

		if r := w.Eng.DraftUse(t.Context(), w.Ref(), st[len(st)-1].ID, draftID); r.Refusal != nil {
			t.Fatalf("DraftUse refused: %+v", r.Refusal)
		}
		w.Settle()

		got := life.names()
		want := []string{observe.ActJobStart, observe.ActJobCommit}
		if !slices.Equal(got, want) {
			t.Fatalf("game life steps = %v, want %v", got, want)
		}
	})
}

func TestHoldGameCreateSerializesAndResetReportsReplacement(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := jobsuite.NewStore()
	first := store.AddGame("First", false)
	eng := jobs.New(jobspec.Deps{
		Store:       store,
		Model:       jobsuite.NewModel(),
		Clock:       jobsuite.NewClock(),
		StoryMemory: jobsuite.NewMemory(store),
	})
	defer eng.Close()

	life := &lifeStepRecorder{}
	eng.SetGameLifeObserver(life)

	// SwitchGame must block while HoldGameCreate holds the engine lock, and Create must report first.
	entered := make(chan struct{})
	release := make(chan struct{})
	createdDone := make(chan jobspec.GameID, 1)
	go func() {
		id, err := eng.HoldGameCreate(func() (jobspec.GameID, error) {
			close(entered)
			<-release
			created := store.AddGame("Second", false)
			return created, store.SetActive(ctx, created)
		})
		if err != nil {
			t.Errorf("HoldGameCreate: %v", err)
		}
		createdDone <- id
	}()
	<-entered

	switched := make(chan jobspec.Reply, 1)
	go func() {
		switched <- eng.SwitchGame(ctx, first)
	}()

	select {
	case rep := <-switched:
		close(release)
		t.Fatalf("SwitchGame ran before HoldGameCreate released: %+v", rep)
	default:
	}

	close(release)
	created := <-createdDone
	if rep := <-switched; rep.Refusal != nil {
		t.Fatalf("SwitchGame refused: %+v", rep.Refusal)
	}

	// Reset returns the replacement ID of first directly from inside the engine lock.
	rep, into := eng.Reset(ctx, jobspec.GameRef{Kind: jobspec.NamesGame, Game: first})
	if rep.Refusal != nil || into == 0 || into == first || into == created {
		t.Fatalf("Reset = (%+v, %d), first=%d created=%d", rep.Refusal, into, first, created)
	}

	got := life.snapshot()
	wantNames := []string{observe.ActCreate, observe.ActSwitch, observe.ActReset}
	if !slices.Equal(life.names(), wantNames) {
		t.Fatalf("game life steps = %v, want %v", life.names(), wantNames)
	}
	if got[0].fields[observe.FieldGame] != created.String() {
		t.Errorf("Create game = %v, want %q", got[0].fields[observe.FieldGame], created.String())
	}
	if got[2].fields[observe.FieldInto] != into.String() {
		t.Errorf("Reset into = %v, want %q", got[2].fields[observe.FieldInto], into.String())
	}
}
