package jobsuite

import (
	"context"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

type pauseState struct {
	pausedOnce  sync.Once
	paused      chan struct{}
	releaseOnce sync.Once
	released    chan struct{}
}

func newPauseState() *pauseState {
	return &pauseState{
		paused:   make(chan struct{}),
		released: make(chan struct{}),
	}
}

func (s *pauseState) markPaused() {
	s.pausedOnce.Do(func() { close(s.paused) })
}

func (s *pauseState) release() {
	s.releaseOnce.Do(func() { close(s.released) })
}

func (s *pauseState) wait(ctx context.Context) {
	s.markPaused()
	select {
	case <-s.released:
	case <-ctx.Done():
	}
}

// AutoplayPause lets tests hold an Autoplay run before its next Job deterministically.
// A run of a Game with no armed hold goes on at once. The zero value holds nothing.
type AutoplayPause struct {
	mu    sync.Mutex
	armed map[jobspec.GameID]*pauseState
}

// Hold arms a single-shot hold for game before its next Autoplay Job is accepted.
// A second Hold for the same Game is allowed only after the first hold has fired.
func (p *AutoplayPause) Hold(game jobspec.GameID) *PauseHandle {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.armed[game]; exists {
		panic("jobsuite: AutoplayPause already holds an unfired pause for game " + game.String())
	}
	st := newPauseState()
	if p.armed == nil {
		p.armed = map[jobspec.GameID]*pauseState{}
	}
	p.armed[game] = st
	return &PauseHandle{state: st}
}

// HoldRun is the jobspec.Deps.HoldRun of the engine under test. It takes the armed hold of the Game.
func (p *AutoplayPause) HoldRun(game jobspec.GameID) func(context.Context) {
	p.mu.Lock()
	defer p.mu.Unlock()
	st := p.armed[game]
	if st == nil {
		return nil
	}
	delete(p.armed, game)
	return st.wait
}

// PauseHandle controls one armed Autoplay pause point.
type PauseHandle struct {
	state *pauseState
}

// WaitPaused waits until the Autoplay run reaches the pause point.
func (h *PauseHandle) WaitPaused() { <-h.state.paused }

// Release lets the paused Autoplay run continue. Calling Release more than once is safe.
func (h *PauseHandle) Release() {
	h.state.release()
}
