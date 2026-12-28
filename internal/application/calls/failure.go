package calls

import (
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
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
