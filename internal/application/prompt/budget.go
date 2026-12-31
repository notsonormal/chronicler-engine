package prompt

import (
	"fmt"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const (
	safetyMarginTokens      = 256
	minInputBudgetTokens    = 512
	messageOverhead         = 4
	historyReserveTokens    = 1024
	historyReservePart      = 8
	outputReserveWindowPart = 4
	charsPerToken           = 4

	// MemoryWriterCallTokens caps each Story memory writer call so it fits small context windows.
	MemoryWriterCallTokens = 4000
	StandInInputTokens     = 300
)

type Budget struct{ MaxContext, MaxHistory, MaxOutput int }

func BudgetOf(c settings.Connection) Budget {
	return Budget{c.ResolveMaxContextTokens(), c.ResolveMaxHistoryTokens(), c.ResolveMaxOutputTokens()}
}

type OverflowError struct{ Requested, Max int }

func (e *OverflowError) Error() string {
	return fmt.Sprintf("Context overflow: requested %d tokens exceeds max %d", e.Requested, e.Max)
}

func EstimateTokensFromRunes(runes int) int {
	if runes <= 0 {
		return 0
	}
	return (runes + charsPerToken - 1) / charsPerToken
}

func EstimateTokens(text string) int {
	return EstimateTokensFromRunes(utf8.RuneCountInString(text))
}

func MessageTokensFromRunes(runes int) int { return EstimateTokensFromRunes(runes) + messageOverhead }

func MessageTokens(text string) int { return EstimateTokens(text) + messageOverhead }

func (b Budget) InputLimit() int {
	available := max(b.MaxContext-safetyMarginTokens, 0)
	reserved := min(max(b.MaxOutput, 0), max(b.MaxContext, 0)/outputReserveWindowPart)
	return max(available-min(reserved, available), minInputBudgetTokens)
}

func (b Budget) HistorySpace(systemTokens, fixedUserTokens int) int {
	reserve := min(historyReserveTokens, max(b.MaxContext, 0)/historyReservePart)
	space := b.InputLimit() - systemTokens - fixedUserTokens - reserve
	return min(max(space, 0), max(b.MaxHistory, 0))
}

func (b Budget) ResponseTokens(systemTokens, tokensAfterSystem int) (int, error) {
	if systemTokens+safetyMarginTokens+minInputBudgetTokens > b.MaxContext {
		return 0, &OverflowError{
			Requested: systemTokens,
			Max:       max(b.MaxContext-(safetyMarginTokens+minInputBudgetTokens), 0),
		}
	}
	promptTokens := systemTokens + tokensAfterSystem
	limit := b.InputLimit()
	if promptTokens > limit {
		return 0, &OverflowError{Requested: promptTokens, Max: limit}
	}
	room := min(
		b.MaxContext-(promptTokens+safetyMarginTokens),
		b.MaxContext-(systemTokens+minInputBudgetTokens+safetyMarginTokens),
	)
	if room <= 0 || b.MaxOutput <= 0 {
		return 0, &OverflowError{Requested: promptTokens, Max: max(b.MaxContext-safetyMarginTokens, 0)}
	}
	return min(b.MaxOutput, room), nil
}

func ClampedMaxTokens(c settings.Connection, prompt ...string) (int, error) {
	used := 0
	for _, text := range prompt {
		used += MessageTokens(text)
	}
	most := max(c.ResolveMaxContextTokens()-safetyMarginTokens, 0)
	if used >= most {
		return 0, &OverflowError{Requested: used, Max: most}
	}
	maxOut := c.ResolveMaxOutputTokens()
	if maxOut <= 0 {
		return 0, &OverflowError{Requested: used, Max: most}
	}
	return min(most-used, maxOut), nil
}
