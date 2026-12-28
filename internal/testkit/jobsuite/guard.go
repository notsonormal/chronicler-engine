package jobsuite

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// The longest that one scenario, or one run of the random test, may take on the clock of the
// machine. A scenario takes a few milliseconds: the time in a bubble is the manual Clock. The
// variables JOBSUITE_SCENARIO_TIMEOUT and JOBSUITE_RUN_TIMEOUT (a Go duration) change them.
const (
	defaultScenarioTimeout = 20 * time.Second
	defaultRunTimeout      = 10 * time.Second
)

func timeoutFrom(env string, def time.Duration) time.Duration {
	if v := os.Getenv(env); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return def
}

// grace is how long a hung bubble gets, after it was killed, to end on its own.
const grace = time.Second

// inBubble runs body in a new `testing/synctest` bubble and waits for it on the clock of the
// machine. It answers "" when the body ended, else the report of a hang: the bubble can be ended
// by no one, so it is killed (the doubles park every later call of the design, see
// World.Kill) and left behind, and the caller goes on. The body sets world as soon as it
// has a World.
//
// A hung bubble that is left behind must not touch t again: it is blocked in the Engine or in
// the doubles, and the Kill keeps it there.
func inBubble(t *testing.T, timeout time.Duration, world *atomic.Pointer[World], body func(t *testing.T)) string {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		synctest.Test(t, body)
	}()
	// A context deadline is the wall clock: the check runs outside every bubble.
	late, stop := context.WithTimeout(context.WithoutCancel(t.Context()), timeout)
	defer stop()
	select {
	case <-done:
		return ""
	case <-late.Done():
	}
	report := fmt.Sprintf("hung: the scenario did not end within %s", timeout)
	if w := world.Load(); w != nil {
		report += "; " + lastStep(w)
		w.Kill()
	}
	over, stopGrace := context.WithTimeout(context.WithoutCancel(t.Context()), grace)
	defer stopGrace()
	select {
	case <-done:
	case <-over.Done():
	}
	return report
}

// lastStep names the last step that the Engine reported to the Observer.
func lastStep(w *World) string {
	steps := w.Rec.Steps()
	if len(steps) == 0 {
		return "the Engine reported no step"
	}
	st := steps[len(steps)-1]
	var fields []string
	for k, v := range st.Fields {
		fields = append(fields, fmt.Sprintf("%s=%v", k, v))
	}
	sort.Strings(fields)
	return fmt.Sprintf("last Observer step (%d so far): %s {%s}", len(steps), st.Name, strings.Join(fields, ", "))
}
