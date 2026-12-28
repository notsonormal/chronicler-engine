package ports

import (
	"context"
	"fmt"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

type ChatRole string

const (
	RoleSystem    ChatRole = "system"
	RoleUser      ChatRole = "user"
	RoleAssistant ChatRole = "assistant"
)

type Message struct {
	Role ChatRole
	Text string
}

// Nil fields mean the provider did not report that count.
type TokenUsage struct {
	Prompt     *int64
	Completion *int64
	Reasoning  *int64
	Cached     *int64
}

// String formats completion and reasoning counts as a suffix for log and failure lines.
func (u TokenUsage) String() string {
	switch {
	case u.Completion != nil && u.Reasoning != nil:
		return fmt.Sprintf(" (%d completion tokens, %d of them reasoning)", *u.Completion, *u.Reasoning)
	case u.Completion != nil:
		return fmt.Sprintf(" (%d completion tokens)", *u.Completion)
	default:
		return ""
	}
}

type ModelRequest struct {
	Connection  settings.Connection
	APIKey      string
	Messages    []Message
	MaxTokens   int
	Temperature *float64
	TopP        *float64
	// Custom holds extra sampler parameters written before engine-owned keys.
	Custom map[string]any
	// GameID identifies the Game for providers that group calls by Game session. Zero means no Game.
	GameID ident.GameID
	// Purpose names the Role or probe kind (for example "narrator", "quantifier", "connection_test").
	Purpose string
}

type ModelReply struct {
	// Text is the content of the answer, cleaned when wrapped with workarounds.
	Text           string
	StoppedAtLimit bool
	Usage          TokenUsage
	RawRequest     string
	RawResponse    string
	Backend, Model string
}

type Model interface {
	Complete(ctx context.Context, req ModelRequest) (ModelReply, error)
}

type ModelErrorKind int

const (
	// ErrHTTP is a non-2xx answer, or an error object in a 200 answer.
	ErrHTTP ModelErrorKind = iota + 1
	ErrNetwork
	ErrTimeout
	ErrEmpty
	ErrBudgetSpent
	ErrParse
	// ErrTooLong is an answer that the provider cut at the output limit: a cut text is
	// never an answer.
	ErrTooLong
)

// Error() text is shown directly as the raw text of the failure disclosure.
type ModelError struct {
	Kind                     ModelErrorKind
	Status                   int
	Detail                   string
	URL                      string
	TimeoutSecs, ElapsedSecs int
	RetryAfter               time.Duration
	FinishReason             string
	ExpectedFormat           string
	RawRequest, RawResponse  string
}

func (e *ModelError) Error() string {
	switch e.Kind {
	case ErrHTTP:
		return fmt.Sprintf("LLM API returned HTTP %d: %s", e.Status, e.Detail)
	case ErrNetwork:
		return fmt.Sprintf("LLM network error contacting %s: %s", e.URL, e.Detail)
	case ErrTimeout:
		return fmt.Sprintf("LLM request timed out after %d s (call timeout: %d s)", e.ElapsedSecs, e.TimeoutSecs)
	case ErrEmpty:
		if e.FinishReason != "" {
			return "LLM returned an empty response (finish_reason: " + e.FinishReason + ")"
		}
		return "LLM returned an empty response"
	case ErrBudgetSpent:
		return "LLM returned no answer after spending its whole token budget" + e.Detail
	case ErrParse:
		return "Failed to parse LLM response as " + e.ExpectedFormat + ": " + e.Detail
	case ErrTooLong:
		return "LLM answer is longer than its size limit (finish_reason: length)"
	}
	return "LLM call failed: " + e.Detail
}

type MissingKeyError struct {
	Connection string
	// EnvVar is the variable that would serve, empty when the address is not the default.
	EnvVar string
	Detail string
}

func (e *MissingKeyError) Error() string { return e.Detail }
