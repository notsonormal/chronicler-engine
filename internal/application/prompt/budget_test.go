package prompt_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func TestBudgetAllocationRules(t *testing.T) {
	t.Parallel()
	const (
		systemTokens      = 100
		tokensAfterSystem = 1000
		fixedUserTokens   = 200
		smallWindow       = 4096
	)
	full := prompt.Budget{MaxContext: 32768, MaxHistory: 100000, MaxOutput: 500}
	if got, err := full.ResponseTokens(systemTokens, tokensAfterSystem); err != nil || got != 500 {
		t.Fatalf("ResponseTokens = %d, %v", got, err)
	}
	if got := full.HistorySpace(systemTokens, fixedUserTokens); got != 32768-256-500-systemTokens-fixedUserTokens-1024 {
		t.Fatalf("large window HistorySpace = %d", got)
	}
	small := prompt.Budget{MaxContext: smallWindow, MaxHistory: 100000, MaxOutput: 500}
	if got := small.HistorySpace(systemTokens, fixedUserTokens); got != smallWindow-256-500-systemTokens-fixedUserTokens-512 {
		t.Fatalf("small window HistorySpace = %d", got)
	}
	defaultWindow := prompt.Budget{MaxContext: 32768, MaxHistory: 100000, MaxOutput: 32768}
	if got := defaultWindow.InputLimit(); got != 32768-256-32768/4 {
		t.Fatalf("default InputLimit = %d", got)
	}
	if got, err := defaultWindow.ResponseTokens(systemTokens, prompt.MemoryWriterCallTokens); err != nil || got != 32768-systemTokens-prompt.MemoryWriterCallTokens-256 {
		t.Fatalf("writer ResponseTokens = %d, %v", got, err)
	}
	largeWindow := prompt.Budget{MaxContext: 200000, MaxHistory: 100000, MaxOutput: 32768}
	if got := largeWindow.InputLimit(); got != 200000-256-32768 {
		t.Fatalf("large InputLimit = %d", got)
	}
}

func TestBudgetOverflowGuardRejectsWithoutClampingToOne(t *testing.T) {
	t.Parallel()
	var overflow *prompt.OverflowError

	b := prompt.Budget{MaxContext: 4096, MaxHistory: 4096, MaxOutput: 1000} // inputLimit = 2840
	if _, err := b.ResponseTokens(100, 3000); !errors.As(err, &overflow) {
		t.Fatalf("fixed part over inputLimit: got %v, want *OverflowError", err)
	}

	// 2. Prompt 1 token over InputLimit even though room remains for a shorter answer (999 tokens).
	if got, err := b.ResponseTokens(100, 2741); !errors.As(err, &overflow) {
		t.Fatalf("prompt 1 token over inputLimit: got (%d, %v), want *OverflowError", got, err)
	}

	// 3. Preset MaxOutput == 0 with exact window fill (system + after == MaxContext - safetyMargin).
	zeroOut := prompt.Budget{MaxContext: 4096, MaxHistory: 4096, MaxOutput: 0} // inputLimit = 3840
	if got, err := zeroOut.ResponseTokens(100, 3740); !errors.As(err, &overflow) {
		t.Fatalf("zero MaxOutput with exact window fill: got (%d, %v), want *OverflowError", got, err)
	}
	if got, err := zeroOut.ResponseTokens(100, 100); !errors.As(err, &overflow) {
		t.Fatalf("zero MaxOutput with free room: got (%d, %v), want *OverflowError", got, err)
	}

	// 4. Small context window where system + safetyMargin + minInput >= MaxContext.
	small := prompt.Budget{MaxContext: 4096, MaxHistory: 4096, MaxOutput: 500}
	largestSystem := 4096 - 256 - 512 // room == 0
	if got, err := small.ResponseTokens(largestSystem, 0); !errors.As(err, &overflow) {
		t.Fatalf("system filling small window (room=0): got (%d, %v), want *OverflowError", got, err)
	}
	if got, err := small.ResponseTokens(largestSystem+1, 0); !errors.As(err, &overflow) {
		t.Fatalf("system past small window: got (%d, %v), want *OverflowError", got, err)
	}
	tiny := prompt.Budget{MaxContext: 512, MaxHistory: 512, MaxOutput: 256}
	if got, err := tiny.ResponseTokens(10, 10); !errors.As(err, &overflow) {
		t.Fatalf("tiny window: got (%d, %v), want *OverflowError", got, err)
	}

	n := sample()
	n.Action = strings.Repeat("a", 12000) // ~3000 tokens
	if got, err := assemble(n, b); !errors.As(err, &overflow) {
		t.Fatalf("Assemble with fixed input over inputLimit: got (%d, %v), want *OverflowError", got.MaxTokens, err)
	}

	conn := settings.Connection{Provider: settings.ProviderMock, MaxContextTokens: 4096, MaxOutputTokens: 500}
	if _, err := prompt.ClampedMaxTokens(conn, strings.Repeat("s", 400), strings.Repeat("u", 4*4096)); !errors.As(err, &overflow) {
		t.Fatalf("ClampedMaxTokens overflow: got %v, want *OverflowError", err)
	}
}
