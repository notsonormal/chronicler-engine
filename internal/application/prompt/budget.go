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

	// MemoryWriterCallTokens caps each Story memory writer call so it stays inside small windows.
	MemoryWriterCallTokens = 4000
	// StandInInputTokens is the size of the Stand-in Player Input used when planning write ahead.
	StandInInputTokens = 300
)

// Budget holds the token limits of a Connection.
type Budget struct{ MaxContext, MaxHistory, MaxOutput int }

// BudgetOf reads the limits of a Connection, applying provider defaults.
func BudgetOf(c settings.Connection) Budget {
	return Budget{c.ResolveMaxContextTokens(), c.ResolveMaxHistoryTokens(), c.ResolveMaxOutputTokens()}
}

// OverflowError reports a prompt that cannot fit the context limits of its Connection.
type OverflowError struct{ Requested, Max int }

func (e *OverflowError) Error() string {
	return fmt.Sprintf("Context overflow: requested %d tokens exceeds max %d", e.Requested, e.Max)
}

// EstimateTokens estimates token count at four runes per token, rounding up.
func EstimateTokens(text string) int {
	return (utf8.RuneCountInString(text) + charsPerToken - 1) / charsPerToken
}

// MessageTokens estimates one message's token count including chat-template overhead.
func MessageTokens(text string) int { return EstimateTokens(text) + messageOverhead }

// InputLimit returns the maximum prompt tokens reserved before cutting history.
func (b Budget) InputLimit() int {
	available := max(b.MaxContext-safetyMarginTokens, 0)
	reserved := min(max(b.MaxOutput, 0), max(b.MaxContext, 0)/outputReserveWindowPart)
	return max(available-min(reserved, available), minInputBudgetTokens)
}

// HistorySpace returns the token budget available for conversation history.
func (b Budget) HistorySpace(systemTokens, fixedUserTokens int) int {
	reserve := min(historyReserveTokens, max(b.MaxContext, 0)/historyReservePart)
	space := b.InputLimit() - systemTokens - fixedUserTokens - reserve
	return min(max(space, 0), max(b.MaxHistory, 0))
}

// ResponseTokens returns the Output token limit for a prompt, or *OverflowError when the system
// prompt cannot fit, when the assembled prompt exceeds InputLimit after cutting history, or when
// no positive output token room remains. It never clamps max_tokens up to 1.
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

// ClampedMaxTokens returns the Output token limit for a call whose whole prompt is already fixed.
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
