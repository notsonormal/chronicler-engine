package harness

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

type NoMemory struct{}

func (NoMemory) WriteAhead(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}

func (NoMemory) Cut(context.Context, jobspec.Call, jobspec.Story) (jobspec.MemoryPlan, error) {
	return jobspec.MemoryPlan{}, nil
}
