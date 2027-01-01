package jobsuite

import (
	"sync"
	"sync/atomic"
)

// Gate lets a wrapper or double stop answering. A design that hangs (it spins on the Store, or
// waits on its own lock) leaves a goroutine that no test can end. Kill parks every later call
// of the design on the wrapper or double for good, so that the goroutine stops using the
// processor, and the scenario that waits for it stays blocked.
type gate struct{ dead atomic.Bool }

// Pass is called at the start of each call that the design makes on the wrapper or double.
func (g *gate) Pass() {
	if g.dead.Load() {
		park()
	}
}

func (g *gate) Kill() { g.dead.Store(true) }

// parked is locked for good. A wait on a mutex is not a durable block of a `testing/synctest`
// bubble: a bubble of parked goroutines is not reported as a deadlock.
var parked sync.Mutex

func init() { parked.Lock() }

func park() { parked.Lock() }
