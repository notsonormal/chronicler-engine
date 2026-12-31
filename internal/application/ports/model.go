package ports

import (
	"context"
	"encoding/json"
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

type TokenUsage struct {
	Prompt     *int64
	Completion *int64
	Reasoning  *int64
	Cached     *int64
}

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

type AnswerSchema struct {
	Name   string
	Schema json.RawMessage
}

type ModelRequest struct {
	Connection  settings.Connection
	APIKey      string
	Messages    []Message
	MaxTokens   int
	Temperature *float64
	TopP        *float64
	// Engine-owned keys overwrite conflicting entries in Custom.
	Custom map[string]any
	// Schema is sent only when the Connection has structured answers on.
	Schema  *AnswerSchema
	GameID  ident.GameID
	Purpose string
}

type ModelReply struct {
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
	// Includes HTTP 200 responses whose JSON body contains an error object.
	ErrHTTP ModelErrorKind = iota + 1
	ErrNetwork
	ErrTimeout
	ErrEmpty
	ErrBudgetSpent
	ErrParse
	ErrTooLong
)

const (
	ParseFormatValidJSON       = "valid JSON"
	ParseFormatChoiceContent   = "choices[0].message.content"
	ParseFormatRoomReport      = "a room report"
	ParseFormatObjectiveChecks = "a JSON list of objective checks"
	ParseFormatOptions         = "options as `<Option>` tags, a numbered list or `Option N:` lines"
	ParseFormatMemoryEntries   = "memory entries"
	ParseFormatSceneStarts     = "scene starts that are Messages of the call, in story order"
	ParseFormatCardChanges     = "card changes"
)

var knownParseFormats = []string{
	ParseFormatValidJSON,
	ParseFormatChoiceContent,
	ParseFormatRoomReport,
	ParseFormatObjectiveChecks,
	ParseFormatOptions,
	ParseFormatMemoryEntries,
	ParseFormatSceneStarts,
	ParseFormatCardChanges,
}

func KnownParseFormats() []string {
	out := make([]string, len(knownParseFormats))
	copy(out, knownParseFormats)
	return out
}

func IsKnownParseFormat(format string) bool {
	for _, known := range knownParseFormats {
		if known == format {
			return true
		}
	}
	return false
}

// Error() is displayed directly in the player-facing failure disclosure.
type ModelError struct {
	Kind                     ModelErrorKind
	Status                   int
	DemoLimit                bool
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
	EnvVar     string
	Detail     string
}

func (e *MissingKeyError) Error() string { return e.Detail }
