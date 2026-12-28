package jobsuite

import (
	"os"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

func groups() []group {
	return append(sendGroups(), flowGroups()...)
}

// Run is the suite: every scenario against the Engine that newEngine makes, then TLC on the logs.
// The subtest names are `Scenarios/<group>/<name>_<requirements>`; a failure of TLC is reported
// on the test `TLC`, one line `TLC REFUSED <name>` for each refused log. requireTLC is
// `gate.TLC`: the caller passes it, so that the test names its gate in its own body, where the
// gate finds it. It skips the subtest `TLC` when TLC is off.
func Run(t *testing.T, newEngine Constructor, requireTLC func(testing.TB)) {
	t.Helper()
	runSuite(t, newEngine, os.Getenv("JOBSUITE_ONLY"), timeoutFrom("JOBSUITE_SCENARIO_TIMEOUT", defaultScenarioTimeout), requireTLC)
}

// runSuite is Run with its two settings: only runs the scenarios whose name contains it, and
// timeout is the longest that one scenario may take.
func runSuite(t *testing.T, newEngine Constructor, only string, timeout time.Duration, requireTLC func(testing.TB)) {
	t.Helper()
	batch := &tlc.Batch{}
	t.Run("Scenarios", func(t *testing.T) {
		for _, g := range groups() {
			t.Run(g.Name, func(t *testing.T) {
				for _, sc := range g.Scenarios {
					if !strings.Contains(g.Name+"/"+sc.Name, only) {
						continue
					}
					t.Run(sc.Name+"_"+strings.ReplaceAll(sc.Covers, ", ", "_"), func(t *testing.T) {
						runScenario(t, newEngine, batch, g.Name+"/"+sc.Name, sc, timeout)
					})
				}
			})
		}
	})
	t.Run("TLC", func(t *testing.T) { checkLogs(t, requireTLC, batch, "suite") })
}

func checkLogs(t *testing.T, requireTLC func(testing.TB), batch *tlc.Batch, tag string) {
	t.Helper()
	requireTLC(t)
	refused, err := batch.Check(tag)
	if err != nil {
		t.Fatalf("TLC could not check the logs: %v", err)
	}
	t.Logf("TLC checked %d logs, refused %d", batch.Len(), len(refused))
	for _, r := range refused {
		t.Errorf("TLC REFUSED %s", r)
	}
}

func runScenario(t *testing.T, ctor Constructor, batch *tlc.Batch, name string, sc scenario, timeout time.Duration) {
	var log []byte
	var problems []string
	var world atomic.Pointer[World]
	hung := inBubble(t, timeout, &world, func(t *testing.T) {
		w := NewWorld(t, ctor, sc.Opts...)
		world.Store(w)
		c := &check{World: w, T: t}
		// synctest.Test ends the calling test when the test inside it failed, so the log is taken
		// in a defer: it runs then too.
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("a panic in the scenario or the Engine: %v\n%s", r, debug.Stack())
			}
			log = w.Rec.Log()
			problems = w.Rec.Problems()
			w.Finish()
		}()
		sc.Run(c)
		w.Settle()
	})
	if hung != "" {
		t.Error(hung)
		return
	}
	for _, p := range problems {
		t.Errorf("the Observer contract: %s", p)
	}
	if !sc.Untraced && log != nil {
		batch.Add(name, log)
	}
}
