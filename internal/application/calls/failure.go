package calls

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// FailureOf is the failure line of an error from a model call or from the assembly of its
// prompt (`GenerationFailure::from_engine_error`). The raw text is the error's own text.
func FailureOf(err error) failure.Failure {
	var missing *ports.MissingKeyError
	if errors.As(err, &missing) {
		named := missing.Connection + " (set in Settings)"
		if missing.EnvVar != "" {
			named = missing.Connection + " (export " + missing.EnvVar + ")"
		}
		return failure.Named(failure.MissingAPIKey, named, missing.Detail)
	}
	return failure.Of(kindOf(err), err.Error())
}

type safeSummary interface {
	SafeSummary() string
}

var knownParseFormats = map[string]bool{
	"valid JSON":                      true,
	"choices[0].message.content":      true,
	"a room report":                   true,
	"a JSON list of objective checks": true,
	"options as `<Option>` tags, a numbered list or `Option N:` lines": true,
}

var knownRecordNames = map[string]bool{
	string(failure.RecordGame):       true,
	string(failure.RecordCharacter):  true,
	string(failure.RecordPersona):    true,
	string(failure.RecordStory):      true,
	string(failure.RecordStartState): true,
	string(failure.RecordSavedState): true,
	string(failure.RecordWorld):      true,
	string(failure.RecordSettings):   true,
	string(failure.RecordPreset):     true,
	string(failure.RecordDock):       true,
}

// SafeError returns a non-empty failure summary for err that omits raw provider response bodies,
// transport error details, and parsed-answer excerpts that could echo prompt or reply text.
func SafeError(err error) string {
	if err == nil {
		return ""
	}
	var missing *ports.MissingKeyError
	if errors.As(err, &missing) {
		return "Missing API key"
	}
	var overflow *prompt.OverflowError
	if errors.As(err, &overflow) {
		return fmt.Sprintf("Context overflow: requested %d tokens exceeds max %d", overflow.Requested, overflow.Max)
	}
	var model *ports.ModelError
	if errors.As(err, &model) {
		switch model.Kind {
		case ports.ErrHTTP:
			if model.Status > 0 {
				return fmt.Sprintf("LLM API returned HTTP %d", model.Status)
			}
			return "LLM API returned an error"
		case ports.ErrNetwork:
			return "LLM network error"
		case ports.ErrTimeout:
			return fmt.Sprintf("LLM request timed out after %d s (call timeout: %d s)", model.ElapsedSecs, model.TimeoutSecs)
		case ports.ErrEmpty:
			return "LLM returned an empty response"
		case ports.ErrBudgetSpent:
			return "LLM returned no answer after spending its whole token budget"
		case ports.ErrParse:
			if knownParseFormats[model.ExpectedFormat] {
				return "Failed to parse LLM response as " + model.ExpectedFormat
			}
			return "Failed to parse LLM response"
		case ports.ErrTooLong:
			return "LLM answer is longer than its size limit (finish_reason: length)"
		default:
			return "LLM call failed"
		}
	}
	var summary safeSummary
	if errors.As(err, &summary) {
		if s := summary.SafeSummary(); s != "" {
			return s
		}
	}
	switch {
	case errors.Is(err, context.Canceled):
		return "Request canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "Request timed out"
	default:
		return "LLM call failed"
	}
}

// SafeErrorText strips any raw provider body, transport detail, or parsed-answer excerpt from a
// previously formatted error string while preserving known safe failure summaries.
func SafeErrorText(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, "LLM Error: ")
	s = strings.TrimPrefix(s, "LLM error: ")
	switch {
	case strings.HasPrefix(s, "LLM API returned HTTP "):
		rest := strings.TrimPrefix(s, "LLM API returned HTTP ")
		digits, _, _ := strings.Cut(rest, ":")
		digits = strings.TrimSpace(digits)
		if code, err := strconv.Atoi(digits); err == nil && code > 0 {
			return fmt.Sprintf("LLM API returned HTTP %d", code)
		}
		return "LLM API returned an error"
	case s == "LLM API returned an error":
		return s
	case strings.HasPrefix(s, "LLM network error"):
		return "LLM network error"
	case strings.HasPrefix(s, "LLM request timed out after "):
		var elapsed, limit int
		if n, err := fmt.Sscanf(s, "LLM request timed out after %d s (call timeout: %d s)", &elapsed, &limit); err == nil && n == 2 {
			return fmt.Sprintf("LLM request timed out after %d s (call timeout: %d s)", elapsed, limit)
		}
		return "LLM request timed out"
	case s == "LLM request timed out":
		return s
	case strings.HasPrefix(s, "LLM returned an empty response"):
		return "LLM returned an empty response"
	case strings.HasPrefix(s, "LLM returned no answer after spending its whole token budget"):
		return "LLM returned no answer after spending its whole token budget"
	case strings.HasPrefix(s, "Failed to parse LLM response as "):
		rest := strings.TrimPrefix(s, "Failed to parse LLM response as ")
		for format := range knownParseFormats {
			if rest == format || strings.HasPrefix(rest, format+": ") {
				return "Failed to parse LLM response as " + format
			}
		}
		return "Failed to parse LLM response"
	case s == "Failed to parse LLM response":
		return s
	case strings.HasPrefix(s, "LLM answer is longer than its size limit"):
		return "LLM answer is longer than its size limit (finish_reason: length)"
	case strings.HasPrefix(s, "Context overflow: requested "):
		var req, limit int
		if n, err := fmt.Sscanf(s, "Context overflow: requested %d tokens exceeds max %d", &req, &limit); err == nil && n == 2 {
			return fmt.Sprintf("Context overflow: requested %d tokens exceeds max %d", req, limit)
		}
		return "Context overflow: prompt too long"
	case s == "Context overflow: prompt too long":
		return s
	case s == "Missing API key" || s == "LLM API key was refused":
		return s
	case s == "Request canceled" || s == "Request timed out":
		return s
	case strings.HasPrefix(s, "Cannot read "):
		rec := strings.TrimPrefix(s, "Cannot read ")
		if knownRecordNames[rec] {
			return s
		}
		return "Cannot read stored data"
	case s == "Cannot read stored data":
		return s
	default:
		return "LLM call failed"
	}
}

// RedactMessage strips prompt, reply, and raw error details from msg while preserving call metadata.
func RedactMessage(msg story.LLMMessage, callErr error) story.LLMMessage {
	msg.RawRequest = nil
	msg.RawResponse = nil
	msg.ParsedText = ""
	if msg.Error != "" {
		if callErr != nil {
			msg.Error = SafeError(callErr)
		} else {
			msg.Error = SafeErrorText(msg.Error)
		}
	} else if callErr != nil {
		msg.Error = SafeError(callErr)
	}
	return msg
}

func kindOf(err error) failure.Kind {
	var overflow *prompt.OverflowError
	if errors.As(err, &overflow) {
		return failure.PromptTooLong
	}
	var model *ports.ModelError
	if !errors.As(err, &model) {
		return failure.Other
	}
	switch model.Kind {
	case ports.ErrHTTP:
		switch model.Status {
		case 401, 403:
			return failure.AuthRefused
		case 402:
			return failure.NoCredit
		case 429:
			return failure.RateLimited
		}
		return failure.Unreachable
	case ports.ErrTimeout:
		return failure.TimedOut
	case ports.ErrNetwork:
		return failure.Unreachable
	case ports.ErrEmpty:
		return failure.EmptyText
	case ports.ErrParse:
		return failure.UnreadableAnswer
	case ports.ErrBudgetSpent:
		return failure.TokenBudgetSpent
	case ports.ErrTooLong:
		return failure.Other
	}
	return failure.Other
}
