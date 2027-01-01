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

type AutoplayPause struct {
	mu    sync.Mutex
	armed map[jobspec.GameID]*pauseState
}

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

type PauseHandle struct {
	state *pauseState
}

func (h *PauseHandle) WaitPaused() { <-h.state.paused }

func (h *PauseHandle) Release() {
	h.state.release()
}

func (p *AutoplayPause) cancel(game jobspec.GameID) {
	p.mu.Lock()
	st := p.armed[game]
	delete(p.armed, game)
	p.mu.Unlock()
	if st != nil {
		st.release()
	}
}
