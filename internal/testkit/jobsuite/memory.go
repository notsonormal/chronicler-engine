package jobsuite

import (
	"context"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// Default story-memory thresholds for the test double.
const (
	DefaultHistoryWindow = 24
	DefaultMemoryChunk   = 8
	DefaultWriteAheadAt  = 8
)

// Memory is the test implementation of jobspec.StoryMemory backed by a Store's per-Game covered
// count. Tests may override its thresholds or inject errors.
type Memory struct {
	store         *Store
	HistoryWindow int
	MemoryChunk   int
	WriteAheadAt  int
	WriteAheadErr error
	CutErr        error
}

var _ jobspec.StoryMemory = (*Memory)(nil)

// NewMemory returns a Memory double bound to s with the default thresholds.
func NewMemory(s *Store) *Memory {
	return &Memory{
		store:         s,
		HistoryWindow: DefaultHistoryWindow,
		MemoryChunk:   DefaultMemoryChunk,
		WriteAheadAt:  DefaultWriteAheadAt,
	}
}

// WriteAheadDue reports whether a write ahead is due after adding added Messages with the first
// changed Message at index firstChanged.
func (m *Memory) WriteAheadDue(ctx context.Context, game jobspec.GameID, story jobspec.Story, added, firstChanged int, _ jobspec.Settings) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if m.WriteAheadErr != nil {
		return false, m.WriteAheadErr
	}
	covered := m.store.memCovered(game)
	if covered < 0 || len(story) == 0 {
		return false, nil
	}
	if firstChanged < 0 {
		firstChanged = len(story)
	}
	from := min(max(covered, 0), min(firstChanged, len(story)))
	if len(story)+added-from < m.WriteAheadAt {
		return false, nil
	}
	return true, nil
}

// WriteAhead reports the next chunk of Messages due for write ahead during StepWriteAhead.
func (m *Memory) WriteAhead(ctx context.Context, call jobspec.Call, story jobspec.Story) (jobspec.MemoryPlan, error) {
	if err := ctx.Err(); err != nil {
		return jobspec.MemoryPlan{}, err
	}
	if m.WriteAheadErr != nil {
		return jobspec.MemoryPlan{}, m.WriteAheadErr
	}
	covered := m.store.memCovered(call.Game)
	if covered < 0 || len(story) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	from := min(max(covered, 0), len(story))
	if from >= len(story) || len(story)-from < m.WriteAheadAt {
		return jobspec.MemoryPlan{}, nil
	}
	plan := planFor(story[from:])
	plan.Due = true
	return plan, nil
}

// Cut reports the next chunk of Messages that must be summarized before a narrator or Draft call.
func (m *Memory) Cut(ctx context.Context, call jobspec.Call, story jobspec.Story) (jobspec.MemoryPlan, error) {
	if err := ctx.Err(); err != nil {
		return jobspec.MemoryPlan{}, err
	}
	if m.CutErr != nil {
		return jobspec.MemoryPlan{}, m.CutErr
	}
	covered := m.store.memCovered(call.Game)
	if covered < 0 || len(story) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	from := min(max(covered, 0), len(story))
	to := min(len(story)-m.HistoryWindow, from+m.MemoryChunk)
	if to <= from {
		return jobspec.MemoryPlan{}, nil
	}
	plan := planFor(story[from:to])
	plan.Due = true
	return plan, nil
}

func planFor(msgs []jobspec.Message) jobspec.MemoryPlan {
	if len(msgs) == 0 {
		return jobspec.MemoryPlan{}
	}
	ids := make([]jobspec.MessageID, len(msgs))
	parts := make([]string, len(msgs))
	for i, m := range msgs {
		ids[i] = m.ID
		parts[i] = strconv.FormatInt(int64(m.ID), 10)
	}
	return jobspec.MemoryPlan{
		Due:      true,
		Messages: ids,
		Text:     strings.Join(parts, " "),
	}
}
