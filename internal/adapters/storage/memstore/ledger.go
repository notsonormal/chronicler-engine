package memstore

import (
	"context"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func (s *memStore) RecordCall(_ context.Context, msg story.LLMMessage) (int64, error) {
	if err := msg.Validate(); err != nil {
		return 0, bad("%v", err)
	}
	cp := cloneLLMMessage(msg)
	var id int64
	err := s.write(func() (bool, error) {
		if cp.GameID != nil {
			if !s.games.Exists(*cp.GameID) {
				return false, fmt.Errorf("%w: game %d", errtext.ErrNotFound, *cp.GameID)
			}
		}
		addBytes := llmMessageBytes(cp)
		if err := s.checkLimitLocked(addBytes); err != nil {
			return false, err
		}
		if msg.At.IsZero() {
			cp.At = s.now()
		}
		s.nextLLMID++
		cp.ID = s.nextLLMID
		id = cp.ID
		s.llmMessages = append(s.llmMessages, cp)
		s.llmBytes += addBytes
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *memStore) LLMMessage(_ context.Context, id int64) (story.LLMMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.llmMessages {
		if m.ID == id {
			return cloneLLMMessage(m), nil
		}
	}
	return story.LLMMessage{}, fmt.Errorf("%w: llm message %d", errtext.ErrNotFound, id)
}

func (s *memStore) ListLLMMessages(_ context.Context, gameFilter *ident.GameID, limit int) ([]story.LLMMessage, error) {
	if limit <= 0 {
		limit = ports.DefaultLLMMessagesLimit
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []story.LLMMessage{}
	for i := len(s.llmMessages) - 1; i >= 0 && len(out) < limit; i-- {
		m := s.llmMessages[i]
		if gameFilter != nil && (m.GameID == nil || *m.GameID != *gameFilter) {
			continue
		}
		out = append(out, cloneLLMMessage(m))
	}
	return out, nil
}

func (s *memStore) ListAllLLMMessages(context.Context) ([]story.LLMMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]story.LLMMessage, len(s.llmMessages))
	for i, m := range s.llmMessages {
		out[i] = cloneLLMMessage(m)
	}
	return out, nil
}

func (s *memStore) NewestPerRole(context.Context) (map[failure.Role]story.LLMMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[failure.Role]story.LLMMessage{}
	for _, m := range s.llmMessages {
		out[m.Role] = cloneLLMMessage(m)
	}
	return out, nil
}

func (s *memStore) PruneLLMMessages(_ context.Context, keepPerGame int) (int, error) {
	if keepPerGame < 0 {
		return 0, fmt.Errorf("%w: keepPerGame %d", errtext.ErrInvalidInput, keepPerGame)
	}
	var deleted int
	err := s.write(func() (bool, error) {
		newestByRole := map[failure.Role]int64{}
		for _, m := range s.llmMessages {
			newestByRole[m.Role] = m.ID
		}
		type groupKey struct {
			has bool
			id  ident.GameID
		}
		seen := map[groupKey]int{}
		drop := make([]bool, len(s.llmMessages))
		for i := len(s.llmMessages) - 1; i >= 0; i-- {
			m := s.llmMessages[i]
			var gk groupKey
			if m.GameID != nil {
				gk = groupKey{has: true, id: *m.GameID}
			}
			rank := seen[gk]
			seen[gk] = rank + 1
			if rank >= keepPerGame && m.ID != newestByRole[m.Role] {
				drop[i] = true
				deleted++
			}
		}
		if deleted == 0 {
			return false, nil
		}
		kept := s.llmMessages[:0]
		for i, m := range s.llmMessages {
			if !drop[i] {
				kept = append(kept, m)
			}
		}
		clear(s.llmMessages[len(kept):])
		s.llmMessages = kept
		s.llmBytes = allLLMBytes(s.llmMessages)
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return deleted, nil
}

func (s *memStore) PurgeLLMPrompts(_ context.Context, sanitizeError func(string) string) (int, error) {
	var updated int
	err := s.write(func() (bool, error) {
		for i := range s.llmMessages {
			m := &s.llmMessages[i]
			nextErr := ports.SanitizePurgedError(m.Error, sanitizeError)
			if m.RawRequest != nil || m.RawResponse != nil || m.ParsedText != "" || nextErr != m.Error {
				m.RawRequest = nil
				m.RawResponse = nil
				m.ParsedText = ""
				m.Error = nextErr
				updated++
			}
		}
		if updated > 0 {
			s.llmBytes = allLLMBytes(s.llmMessages)
		}
		return updated > 0, nil
	})
	if err != nil {
		return 0, err
	}
	return updated, nil
}
