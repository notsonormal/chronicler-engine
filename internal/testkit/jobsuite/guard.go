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

const grace = time.Second

// A hung synctest bubble cannot be cancelled, so on timeout Kill parks its goroutines and
// leaves them behind; body must not touch t once parked.
func inBubble(t *testing.T, timeout time.Duration, world *atomic.Pointer[World], body func(t *testing.T)) string {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		synctest.Test(t, body)
	}()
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
