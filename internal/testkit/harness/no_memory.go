package harness

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// NoMemory is a jobspec.StoryMemory that cuts no history and writes nothing ahead.
type NoMemory struct{}

func (NoMemory) WriteAheadDue(context.Context, jobspec.GameID, jobspec.Story, int, int, jobspec.Settings) (bool, error) {
	return false, nil
}

func (NoMemory) WriteAhead(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}

func (NoMemory) Cut(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}
