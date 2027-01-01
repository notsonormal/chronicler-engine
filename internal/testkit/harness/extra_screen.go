package harness

import (
	"context"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

type StoryHookStore struct {
	ports.Store
	mu   sync.Mutex
	hook func()
}

func (s *StoryHookStore) SetHook(fn func()) {
	s.mu.Lock()
	s.hook = fn
	s.mu.Unlock()
}

func (s *StoryHookStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	msgs, err := s.Store.Story(ctx, id)
	s.runHook()
	return msgs, err
}

func (s *StoryHookStore) StoryWindow(ctx context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	win, err := s.Store.StoryWindow(ctx, id, query)
	s.runHook()
	return win, err
}

func (s *StoryHookStore) runHook() {
	s.mu.Lock()
	fn := s.hook
	s.hook = nil
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
}

type StoryPauseStore struct {
	ports.Store
	pauseMu     sync.Mutex
	storyPaused chan struct{}
	storyGo     chan struct{}
}

func (s *StoryPauseStore) ArmStoryPause() (paused <-chan struct{}, release func()) {
	p := make(chan struct{})
	g := make(chan struct{})
	s.pauseMu.Lock()
	s.storyPaused, s.storyGo = p, g
	s.pauseMu.Unlock()
	return p, func() { close(g) }
}

func (s *StoryPauseStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	s.waitStoryPause()
	return s.Store.Story(ctx, id)
}

func (s *StoryPauseStore) StoryWindow(ctx context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	s.waitStoryPause()
	return s.Store.StoryWindow(ctx, id, query)
}

func (s *StoryPauseStore) waitStoryPause() {
	s.pauseMu.Lock()
	paused, goCh := s.storyPaused, s.storyGo
	s.storyPaused, s.storyGo = nil, nil
	s.pauseMu.Unlock()
	if paused != nil {
		close(paused)
		<-goCh
	}
}
