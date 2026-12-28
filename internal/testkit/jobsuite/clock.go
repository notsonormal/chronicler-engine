package jobsuite

import (
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// Clock is a manual clock: time moves only when a test calls Advance.
type Clock struct {
	gate
	mu  sync.Mutex
	now time.Time
}

var _ jobspec.Clock = (*Clock)(nil)

// NewClock starts at a fixed date.
func NewClock() *Clock {
	return &Clock{now: time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)}
}

// Now is the time of the clock.
func (c *Clock) Now() time.Time {
	c.Pass()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}
