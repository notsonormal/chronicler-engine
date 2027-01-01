package jobsuite

import (
	"sync"
	"sync/atomic"
)

// gate stops a hung design from spinning after a timeout. A leaked goroutine cannot be
// terminated, so Kill parks every later wrapper or double call forever to keep the hung
// bubble idle and blocked.
type gate struct{ dead atomic.Bool }

func (g *gate) Pass() {
	if g.dead.Load() {
		park()
	}
}

func (g *gate) Kill() { g.dead.Store(true) }

// A sync.Mutex wait is not durably blocking in testing/synctest, so parked goroutines do
// not trigger a bubble deadlock.
var parked sync.Mutex

func init() { parked.Lock() }

func park() { parked.Lock() }
