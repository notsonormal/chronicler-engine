// Package failure holds the failure line of a Game: what the status display shows when a
// Job ends badly, and the Roles whose calls the failure banner tracks.
package failure

import "strings"

// Failure is stored as JSON in `games.failure`.
type Failure struct {
	// Line is the one clamped line of the status display.
	Line string `json:"line"`
	// Raw is the text of the Details disclosure.
	Raw string `json:"raw"`
}

// Each Kind has its own line, so the player reads what to do and not a stack of text.
type Kind int

const (
	Unreachable Kind = iota
	TimedOut
	AuthRefused // 401, 403
	NoCredit    // 402
	RateLimited // 429
	PromptTooLong
	UnreadableAnswer
	TokenBudgetSpent
	EmptyText
	SaveFailed
	InvalidRoom
	MissingData
	Contradiction
	MissingAPIKey
	DemoLimitReached
	Other
)

const (
	LineUnreachable      = "The language model could not be reached."
	LineTimedOut         = "The language model took too long to answer."
	LineAuthRefused      = "The API key was refused. Check it in Settings."
	LineNoCredit         = "The provider reports no credit left."
	LineRateLimited      = "Too many requests. Wait a moment and try again."
	LinePromptTooLong    = "The story was too long for the language model."
	LineUnreadable       = "The language model's answer could not be read."
	LineTokenBudget      = "The model spent its whole token budget on reasoning and wrote no answer."
	LineEmptyText        = "The language model gave an empty answer."
	LineSaveFailed       = "The new text could not be saved."
	LineContradiction    = "The text was saved, but the game state could not be updated."
	LineEventFailed      = "The event narration failed."
	LineInternal         = "The engine failed with an internal error."
	LineMissingLead      = "The data for this request is missing: "
	LineMissingKey       = "The Narrator connection has no API key. Add the key to that connection in Settings."
	LineStartStateRoom   = "The start state names a Room that is not in the World."
	LineDemoLimitReached = "Today's demo budget has been used up. Add your own API key in Settings to keep playing, or come back tomorrow."
)

func (k Kind) Line(named string) string {
	named = strings.TrimRight(named, ".")
	switch k {
	case Unreachable:
		return LineUnreachable
	case TimedOut:
		return LineTimedOut
	case AuthRefused:
		return LineAuthRefused
	case NoCredit:
		return LineNoCredit
	case RateLimited:
		return LineRateLimited
	case PromptTooLong:
		return LinePromptTooLong
	case UnreadableAnswer:
		return LineUnreadable
	case TokenBudgetSpent:
		return LineTokenBudget
	case EmptyText:
		return LineEmptyText
	case SaveFailed:
		return LineSaveFailed
	case InvalidRoom:
		return "The room " + named + " is not on the map."
	case MissingData:
		return LineMissingLead + named + "."
	case Contradiction:
		return LineContradiction
	case MissingAPIKey:
		return "No key: " + named + "."
	case DemoLimitReached:
		return LineDemoLimitReached
	case Other:
	}
	return LineInternal
}

func (k Kind) String() string {
	switch k {
	case Unreachable:
		return "Unreachable"
	case TimedOut:
		return "TimedOut"
	case AuthRefused:
		return "AuthRefused"
	case NoCredit:
		return "NoCredit"
	case RateLimited:
		return "RateLimited"
	case PromptTooLong:
		return "PromptTooLong"
	case UnreadableAnswer:
		return "UnreadableAnswer"
	case TokenBudgetSpent:
		return "TokenBudgetSpent"
	case EmptyText:
		return "EmptyText"
	case SaveFailed:
		return "SaveFailed"
	case InvalidRoom:
		return "InvalidRoom"
	case MissingData:
		return "MissingData"
	case Contradiction:
		return "Contradiction"
	case MissingAPIKey:
		return "MissingApiKey"
	case DemoLimitReached:
		return "DemoLimitReached"
	case Other:
		return "Other"
	default:
		return "Other"
	}
}

func ClassifyLine(line string) (kindName, named string) {
	if line == LineEventFailed {
		return "EventNarrationFailed", ""
	}
	if line == LineMissingKey {
		return MissingAPIKey.String(), ""
	}
	if line == LineStartStateRoom {
		return InvalidRoom.String(), ""
	}
	for _, k := range []Kind{
		Unreachable, TimedOut, AuthRefused, NoCredit, RateLimited,
		PromptTooLong, UnreadableAnswer, TokenBudgetSpent, EmptyText,
		SaveFailed, Contradiction, DemoLimitReached, Other,
	} {
		if line == k.Line("") {
			return k.String(), ""
		}
	}
	if rest, ok := strings.CutPrefix(line, "The room "); ok {
		if subj, ok := strings.CutSuffix(rest, " is not on the map."); ok {
			return InvalidRoom.String(), subj
		}
	}
	if rest, ok := strings.CutPrefix(line, "The data for this request is missing: "); ok {
		return MissingData.String(), strings.TrimSuffix(rest, ".")
	}
	if rest, ok := strings.CutPrefix(line, "No key: "); ok {
		named := strings.TrimSuffix(rest, ".")
		if trimmed, ok := strings.CutSuffix(named, " (set in Settings)"); ok {
			named = trimmed
		} else if strings.HasSuffix(named, ")") {
			if idx := strings.LastIndex(named, " (export "); idx >= 0 {
				named = named[:idx]
			}
		}
		return MissingAPIKey.String(), named
	}
	return Other.String(), ""
}

func Of(kind Kind, raw string) Failure { return Named(kind, "", raw) }

func Named(kind Kind, named, raw string) Failure {
	return Failure{Line: kind.Line(named), Raw: raw}
}

type Record string

const (
	RecordGame       Record = "game"
	RecordCharacter  Record = "character"
	RecordPersona    Record = "persona"
	RecordStory      Record = "story"
	RecordStartState Record = "start state"
	RecordSavedState Record = "saved state"
	RecordWorld      Record = "world"
	RecordSettings   Record = "settings"
	RecordPreset     Record = "preset"
	RecordDock       Record = "dock"
)

var AllRecords = []Record{
	RecordGame,
	RecordCharacter,
	RecordPersona,
	RecordStory,
	RecordStartState,
	RecordSavedState,
	RecordWorld,
	RecordSettings,
	RecordPreset,
	RecordDock,
}

func IsKnownRecordName(name string) bool {
	for _, r := range AllRecords {
		if string(r) == name {
			return true
		}
	}
	return false
}
