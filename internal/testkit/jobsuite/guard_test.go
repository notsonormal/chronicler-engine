package jobsuite

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// spinner accepts a request and then loops on the Store for ever.
type spinner struct {
	jobspec.Engine
	deps jobspec.Deps
}

func (s spinner) Send(ctx context.Context, ref jobspec.GameRef, _ jobspec.Action) jobspec.Reply {
	go func() {
		for {
			_ = s.deps.Store.Update(context.WithoutCancel(ctx), ref.Game, func(jobspec.Tx) error { return errors.New("again") })
		}
	}()
	return jobspec.Reply{}
}

// deadlocker takes its own lock twice when a Game's status is asked.
type deadlocker struct {
	jobspec.Engine
	mu sync.Mutex
}

func (d *deadlocker) Status(context.Context, jobspec.GameID) jobspec.Status {
	d.mu.Lock()
	d.mu.Lock()
	return jobspec.Status{}
}

func TestAHungDesignFailsOnlyItsScenario(t *testing.T) {
	t.Parallel()
	for name, ctor := range map[string]Constructor{
		"a spin on the Store": func(d jobspec.Deps) jobspec.Engine { return spinner{Engine: newRefuseStub(d), deps: d} },
		"a lock taken twice":  func(d jobspec.Deps) jobspec.Engine { return &deadlocker{Engine: newRefuseStub(d)} },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var world atomic.Pointer[World]
			start := time.Now()
			report := inBubble(t, 300*time.Millisecond, &world, func(t *testing.T) {
				w := NewWorld(t, ctor)
				world.Store(w)
				w.Typed("go north")
				w.Settle()
				w.Eng.Status(context.Background(), w.A())
				w.Settle()
			})
			if !strings.HasPrefix(report, "hung: ") || !strings.Contains(report, "Typing") {
				t.Errorf("want a report of a hang that names the last step, got %q", report)
			}
			if took := time.Since(start); took > 5*time.Second {
				t.Errorf("the hang took %s to report", took)
			}
			// the next bubble is not touched by the hung one
			if report := inBubble(t, 5*time.Second, &world, func(t *testing.T) {
				w := NewWorld(t, newRefuseStub)
				w.Typed("go north")
				w.Settle()
			}); report != "" {
				t.Errorf("a scenario after a hang: %s", report)
			}
		})
	}
}
