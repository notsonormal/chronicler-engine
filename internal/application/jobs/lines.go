package jobs

import (
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const (
	optionsFailed       = "Options generation failed."
	optionsLimitReached = "Options generation failed: answer limit reached."
	optionsUnavailable  = "Options agent is not available."
	guideBlank          = "Enter a direction after /guide"
	unknownKind         = "The Action has an unknown kind."
	storyEmpty          = "The story has no text yet."
	noScene             = "No scene to generate options for yet."
	inputNoRetry        = "Only a Message that the model wrote has a Retry."
	lastIsInput         = "The last Message is a typed Input."
	lastIsEvent         = "The last Message is an event Narration."
	noEventRecord       = "The Game has no event record."
	noTrigger           = "No event was named."
	noDraft             = "The request names no Draft."
	noRequest           = "No request id was given."
	msgNotFound         = "Message not found."
	editEmpty           = "Message text cannot be empty."
	keepOpening         = "The story keeps its last message"
	emptyName           = "The Display name cannot be empty"
	badBudget           = "The number of cycles must be a whole number from 1 to 100."
)

var requestWords = map[jobspec.Request]string{
	jobspec.RequestAction:            jobspec.WordsAction,
	jobspec.RequestRetry:             jobspec.WordsRetry,
	jobspec.RequestRetrigger:         "the Retrigger was not started",
	jobspec.RequestTriggerEvent:      jobspec.WordsTriggerEvent,
	jobspec.RequestRewrite:           jobspec.WordsDraftStart,
	jobspec.RequestAnotherDraft:      jobspec.WordsDraftStart,
	jobspec.RequestDraftShow:         jobspec.WordsDraftShow,
	jobspec.RequestDraftUse:          jobspec.WordsDraftUse,
	jobspec.RequestRewriteRemove:     jobspec.WordsChatRemove,
	jobspec.RequestEdit:              jobspec.WordsEdit,
	jobspec.RequestDelete:            "the Message was not deleted",
	jobspec.RequestSwipeSwitch:       "the swipe was not switched",
	jobspec.RequestChangeRoom:        jobspec.WordsChangeRoom,
	jobspec.RequestSaveGameSettings:  jobspec.WordsSaveSettings,
	jobspec.RequestSavePlayerChanges: jobspec.WordsSavePlayerChanges,
	jobspec.RequestResetPlayerField:  jobspec.WordsResetPlayerField,
	jobspec.RequestUndoCardChange:    jobspec.WordsUndoCardChange,
	jobspec.RequestStartAutoplay:     "the Autoplay run did not start",
	jobspec.RequestStop:              "the Generation was not stopped",
	jobspec.RequestReset:             jobspec.WordsReset,
}

func words(r jobspec.Request) string {
	if w, ok := requestWords[r]; ok {
		return w
	}
	return "the request was not done"
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func lineFor(kind jobspec.FailKind, text, details string) *jobspec.FailureLine {
	return &jobspec.FailureLine{Kind: kind, Failure: failure.Failure{Line: text, Raw: details}}
}

func missingLine(rec jobspec.Record, details string) *jobspec.FailureLine {
	return lineFor(jobspec.FailMissing, failure.LineMissingLead+"the "+string(rec)+".", details)
}

func missingFrom(err error, def jobspec.Record) *jobspec.FailureLine {
	if errors.Is(err, settings.ErrNoConnection) {
		return lineFor(jobspec.FailMissing, failure.LineNoConnection, errText(err))
	}
	var re *jobspec.ReadError
	if errors.As(err, &re) && re.Record != "" {
		def = re.Record
	}
	return missingLine(def, errText(err))
}

func startStateLine(err error) *jobspec.FailureLine {
	if errors.Is(err, jobspec.ErrNoRoom) {
		if room, _, ok := strings.Cut(err.Error(), ": "); ok && room != "" {
			return lineFor(jobspec.FailRoom, failure.InvalidRoom.Line(room), errText(err))
		}
		return lineFor(jobspec.FailRoom, failure.LineStartStateRoom, errText(err))
	}
	return missingFrom(err, jobspec.RecordStartState)
}

func saveLine(err error) *jobspec.FailureLine {
	return lineFor(jobspec.FailSave, failure.LineSaveFailed, errText(err))
}

func readingLine(err error) *jobspec.FailureLine {
	if errors.Is(err, jobspec.ErrContradiction) {
		return lineFor(jobspec.FailContradiction, failure.LineContradiction, errText(err))
	}
	return missingFrom(err, jobspec.RecordSavedState)
}

func internalLine(p any) *jobspec.FailureLine {
	return lineFor(jobspec.FailInternal, failure.LineInternal, fmt.Sprint(p))
}

func emptyAnswer() error {
	return &jobspec.CallError{Failure: jobspec.CallEmpty, Detail: "LLM error: LLM returned an empty response"}
}

func missingKeyLine(ce *jobspec.CallError) string {
	if ce.Connection == "" {
		return failure.LineMissingKey
	}
	if ce.EnvVar != "" {
		return fmt.Sprintf("No key: %s (export %s).", ce.Connection, ce.EnvVar)
	}
	return fmt.Sprintf("No key: %s (set in Settings).", ce.Connection)
}

var callFailureText = map[jobspec.CallFailure]string{
	jobspec.CallKeyRefused:       failure.LineAuthRefused,
	jobspec.CallNoCredit:         failure.LineNoCredit,
	jobspec.CallDemoLimitReached: failure.LineDemoLimitReached,
	jobspec.CallRateLimited:      failure.LineRateLimited,
	jobspec.CallTimedOut:         failure.LineTimedOut,
	jobspec.CallUnreadable:       failure.LineUnreadable,
	jobspec.CallBudgetSpent:      failure.LineTokenBudget,
	jobspec.CallPromptTooLong:    failure.LinePromptTooLong,
}

var callStatusText = map[int]string{
	401: failure.LineAuthRefused,
	402: failure.LineNoCredit,
	403: failure.LineAuthRefused,
	429: failure.LineRateLimited,
}

func optionsFailureLine(err error) *failure.Failure {
	if errors.Is(err, jobspec.ErrNoOptionsAgent) {
		return &failure.Failure{Line: optionsUnavailable, Raw: errText(err)}
	}
	var ce *jobspec.CallError
	if errors.As(err, &ce) && ce.Failure == jobspec.CallTooLong {
		return &failure.Failure{Line: optionsLimitReached, Raw: errText(err)}
	}
	if errors.As(err, &ce) && ce.Failure == jobspec.CallDemoLimitReached {
		return &failure.Failure{Line: failure.LineDemoLimitReached, Raw: errText(err)}
	}
	return &failure.Failure{Line: optionsFailed, Raw: errText(err)}
}

// Raw error text goes only into Raw, never into Line (R37).
func stepLine(err error) *jobspec.FailureLine {
	var unread *jobspec.ReadError
	if errors.As(err, &unread) {
		return missingFrom(err, unread.Record)
	}
	var ce *jobspec.CallError
	if !errors.As(err, &ce) {
		return lineFor(jobspec.FailCall, failure.LineUnreachable, errText(err))
	}
	if ce.Failure == jobspec.CallEmpty {
		return lineFor(jobspec.FailEmpty, failure.LineEmptyText, errText(err))
	}
	if ce.Failure == jobspec.CallMissingKey {
		return lineFor(jobspec.FailCall, missingKeyLine(ce), errText(err))
	}
	if text, ok := callFailureText[ce.Failure]; ok {
		return lineFor(jobspec.FailCall, text, errText(err))
	}
	if text, ok := callStatusText[ce.Status]; ok {
		return lineFor(jobspec.FailCall, text, errText(err))
	}
	return lineFor(jobspec.FailCall, failure.LineUnreachable, errText(err))
}
