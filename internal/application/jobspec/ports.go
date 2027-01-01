package jobspec

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/memory"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Nil Observer uses observe.Nop; nil Ledger allocates a private one; nil StoryMemory disables memory cuts and write-ahead.
type Deps struct {
	Store       Store
	Model       Model
	Clock       Clock
	StoryMemory StoryMemory
	Ledger      *revision.Ledger
	Observer    observe.Observer
	Log         *slog.Logger
	// HoldRun is invoked under the engine lock; the returned wait function runs outside it.
	HoldRun func(game GameID) func(context.Context)
}

type Role = failure.Role

const (
	RoleNarrator       = failure.Narrator
	RoleQuantifier     = failure.Quantifier
	RoleObjectiveCheck = failure.ObjectiveCheck
	RoleOptions        = failure.Options
	RoleTrigger        = failure.Trigger
	RoleStoryMemory    = failure.StoryMemory
)

type Step string

const (
	StepWrite      Step = "Write"
	StepQuantify   Step = "Quantify"
	StepEvent      Step = "Event"
	StepOptions    Step = "Options"
	StepWriteAhead Step = "WriteAhead"
)

type FailKind string

const (
	FailCall          FailKind = "Call"
	FailEmpty         FailKind = "Empty"
	FailRoom          FailKind = "Room"
	FailSave          FailKind = "Save"
	FailMissing       FailKind = "Missing"
	FailContradiction FailKind = "Contradiction"
	FailEvent         FailKind = "Event"
	FailInternal      FailKind = "Internal"
)

type FailureLine struct {
	Kind FailKind
	failure.Failure
}

const (
	LineKeyRefused  = failure.LineAuthRefused
	LineNoCredit    = failure.LineNoCredit
	LineRateLimited = failure.LineRateLimited
	LineTimeout     = failure.LineTimedOut
	LineEventFailed = failure.LineEventFailed
	LineInternal    = failure.LineInternal
	LineMissingLead = failure.LineMissingLead
	LineNoSuchSwipe = "Swipe index out of bounds"
)

type Record = failure.Record

const (
	RecordGame       = failure.RecordGame
	RecordPersona    = failure.RecordPersona
	RecordStartState = failure.RecordStartState
	RecordSettings   = failure.RecordSettings
	RecordStory      = failure.RecordStory
	RecordSavedState = failure.RecordSavedState
	RecordWorld      = failure.RecordWorld
	RecordPreset     = failure.RecordPreset
	RecordDock       = failure.RecordDock
)

type StoryKind = story.MessageKind

const (
	KindInput       = story.MessageTypedInput
	KindImpersonate = story.MessageImpersonateInput
	KindNarration   = story.MessageNarration
	KindEvent       = story.MessageEventNarration
)

type Message struct {
	ID   MessageID
	Kind StoryKind
	// Active is 1-based.
	Swipes, Active int
	HasEvent       bool
	Chat           []RewriteRequest
}

type RewriteRequest struct {
	ID     RequestID
	Text   string
	Drafts []Draft
}

type Draft struct {
	ID   DraftID
	Text string
	Used bool
}

type Story []Message

type Fired struct {
	TriggerKey ident.TriggerKey
	Repeat     bool
	Name       string
	Text       string
	Manual     bool
}

// Skip suppresses fallback CallRecord emission when the adapter intentionally recorded no row.
// Prepared is true when Messages already passed through calls.Record.
type CallLog struct {
	Messages []story.LLMMessage
	Skip     bool
	Prepared bool
}

type CutFloor struct {
	NoCut           bool
	Message         MessageID
	UsePendingInput bool
	UseCurrent      bool
}

type WriteMeta struct {
	Guide        string
	Impersonate  string
	LLMMessageID *int64
}

// SwipeIndex is 0-based.
type MemoryTarget struct {
	Message    MessageID
	SwipeIndex int
}

// Nil LandAt stages the chunk onto the Job's new Message or Swipe; non-nil writes directly to that Swipe.
type MemoryChunk struct {
	Entries     []story.NewMemoryEntry
	CardChanges []story.NewCardChange
	HistoryCuts []story.NewHistoryCutRecord
	LandAt      *MemoryTarget
}

type NarratorResult struct {
	Text     string
	Meta     WriteMeta
	CutFloor CutFloor
	// World is a snapshot carried from Model to Tx writes so Store.Update avoids extra reads.
	World *world.World
	Log   CallLog
}

type QuantifierState struct {
	Result      rules.QuantifierResult
	World       world.World
	Persona     world.Persona
	Perspective world.Perspective
	Tense       world.Tense
	Nudges      story.NudgesMode
	Events      story.EventsMode
}

// On call failure, Model.Quantifier still returns a fallback reading so SaveQuantifierResult runs.
type QuantifierResult struct {
	Room    RoomID
	Present []string
	// Adapter state for SaveQuantifierResult; nil when no reading succeeded.
	State *QuantifierState
	// Populated by the engine from ObjectiveCheckResult before calling SaveQuantifierResult.
	Done []story.CompletedObjective
	Log  CallLog
}

type ObjectiveCheckResult struct {
	Done []story.CompletedObjective
	Log  CallLog
}

type OptionsResult struct {
	Items []string
	Log   CallLog
}

type MemoryWriteResult struct {
	Chunk MemoryChunk
	Log   CallLog
}

type StoryEntry struct {
	Kind StoryKind
	Text string
}

type Game struct {
	ID      GameID
	Failure *FailureLine
}

var ErrContradiction = errors.New("the state update contradicts the World")

var ErrNoRoom = errors.New("the Room does not exist")

var ErrNoOptionsAgent = errors.New("no Options Agent is registered")

var ErrNotFound = errors.New("not found")

type InvalidError struct{ Why string }

func (e *InvalidError) Error() string { return e.Why }

type ConflictError struct {
	Why       string
	Conflicts []CardFieldConflict
}

func (e *ConflictError) Error() string { return e.Why }

type CallRecord struct {
	Game       GameID
	JobID      uint64
	Role       Role
	Connection string
	Model      string
	Error      string
	Err        error
	At         time.Time
	Log        CallLog
}

// Reader methods return *ReadError on read failure, or ErrNoRoom when RecordStartState names a missing Room.
type Reader interface {
	Game(ctx context.Context, id GameID) (Game, error)
	Settings(ctx context.Context, id GameID) (Settings, error)
	Story(ctx context.Context, id GameID) (Story, error)
	Dock(ctx context.Context, id GameID) (Dock, error)
	Read(ctx context.Context, id GameID, record Record) error
}

type Tx interface {
	Reader
	SetFailure(ctx context.Context, id GameID, line *FailureLine) error
	// A Narration entry also clears the dock.
	SaveText(ctx context.Context, id GameID, meta WriteMeta, staged []MemoryChunk, worldSnap *world.World, messages ...StoryEntry) ([]MessageID, error)
	// Clears the dock when the Message is a Narration or event Narration.
	AddSwipe(ctx context.Context, id GameID, message MessageID, staged []MemoryChunk, worldSnap *world.World, text string, llmMessageID *int64, cutFloor CutFloor) error
	// Clears the dock.
	AddEvent(ctx context.Context, id GameID, worldSnap *world.World, fired *Fired, text string, llmMessageID *int64, cutFloor CutFloor) error
	// Applies the Quantifier and Objective check outcome, returning any Trigger that fired, or ErrContradiction.
	SaveQuantifierResult(ctx context.Context, id GameID, message MessageID, result QuantifierResult, allowEvent bool, cutFloor CutFloor) (*Fired, error)
	SetDock(ctx context.Context, id GameID, dock Dock) error
	SwitchSwipe(ctx context.Context, id GameID, message MessageID, swipe int) error
	DeleteLast(ctx context.Context, id GameID) error
	ShowDraft(ctx context.Context, id GameID, message MessageID, draft DraftID) error
	RemoveChatRequest(ctx context.Context, id GameID, message MessageID, request RequestID) error
	// Clears the dock when the Message is a Narration or event Narration.
	DraftUse(ctx context.Context, id GameID, message MessageID, draft DraftID, worldSnap *world.World) error
	AddChatRequest(ctx context.Context, id GameID, message MessageID, text string) error
	StoreDraft(ctx context.Context, id GameID, message MessageID, text string, llmMessageID *int64) (DraftID, error)
	SaveMemory(ctx context.Context, id GameID, chunk MemoryChunk) error
	Edit(ctx context.Context, id GameID, message MessageID, text string) error
}

// Store methods are safe for concurrent use; Update callbacks must touch the Store only through Tx.
type Store interface {
	Reader
	Update(ctx context.Context, id GameID, fn func(Tx) error) error
	// Returns *InvalidError.
	SetRoom(ctx context.Context, id GameID, choice rules.RoomChoice) error
	// Returns *InvalidError if the Game is missing or a preset is disallowed.
	SaveSettings(ctx context.Context, id GameID, displayName string, chosen story.GameSettings) error
	// Returns *InvalidError or *ConflictError.
	SavePlayerChanges(ctx context.Context, id GameID, edit PlayerCardEdit) (bool, error)
	// Returns *InvalidError or *ConflictError.
	ResetPlayerField(ctx context.Context, id GameID, reset PlayerFieldReset) (bool, error)
	// Returns *InvalidError or *ConflictError.
	SetCardChangeUndone(ctx context.Context, id GameID, undo CardChangeUndo) (bool, error)
	RecordCall(ctx context.Context, call CallRecord) (int64, error)

	Exists(ctx context.Context, id GameID) (bool, error)
	Initial(ctx context.Context) (GameID, bool, error)
	SetInitial(ctx context.Context, id GameID) error
	// Replaces the Game with a fresh copy and updates the stored initial Game if it pointed to id or was unset.
	Reset(ctx context.Context, id GameID) (GameID, error)
	Delete(ctx context.Context, id GameID) error
	StoryHasText(ctx context.Context, id GameID) (bool, error)
	CheckStartState(ctx context.Context, id GameID, validateRoom bool) (*world.World, error)
	CheckActiveRoom(ctx context.Context, id GameID, worldSnap *world.World) error
	// Returns *InvalidError when trigger is not ready under the Game's settings and state.
	ReadyEvent(ctx context.Context, id GameID, message MessageID, trigger ident.TriggerKey) (*Fired, error)
}

// MemoryState is an adapter-owned state carried between StoryMemory steps.
type MemoryState interface {
	LeavingChunks() []story.LeavingMessages
}

type MemoryWriterPlan struct {
	Input     memory.Input
	Conn      settings.Connection
	LandAt    *MemoryTarget
	Narration prompt.Narration
	Budget    prompt.Budget
}

type MemoryPlan struct {
	Due      bool
	Messages []MessageID
	State    MemoryState
	Writer   *MemoryWriterPlan
}

type StoryMemory interface {
	WriteAhead(ctx context.Context, call Call, story Story) (MemoryPlan, error)
	Cut(ctx context.Context, call Call, story Story) (MemoryPlan, error)
}

type CallKind string

const (
	CallNarration      CallKind = "narration"
	CallImpersonate    CallKind = "impersonate"
	CallEvent          CallKind = "event"
	CallRetry          CallKind = "retry"
	CallRetrigger      CallKind = "retrigger"
	CallDraft          CallKind = "draft"
	CallQuantifier     CallKind = "quantifier"
	CallObjectiveCheck CallKind = "objective_check"
	CallOptions        CallKind = "options"
	CallMemory         CallKind = "memory"
)

type Call struct {
	Game         GameID
	JobID        uint64
	Kind         CallKind
	Action       Action
	Message      MessageID
	MessageKind  StoryKind
	DraftRequest string
	Fired        *Fired
	Messages     []MessageID
	Settings     Settings
	MemoryState  MemoryState
	Writer       *MemoryWriterPlan
	StagedMemory []MemoryChunk
	FinalAttempt bool
}

// Model errors must be *CallError (or ErrNoRoom from Narrator and Draft).
type Model interface {
	Narrator(ctx context.Context, call Call) (NarratorResult, error)
	Draft(ctx context.Context, call Call) (NarratorResult, error)
	// Quantifier and ObjectiveCheck run concurrently, so implementations must be safe for parallel calls.
	Quantifier(ctx context.Context, call Call) (QuantifierResult, error)
	ObjectiveCheck(ctx context.Context, call Call) (ObjectiveCheckResult, error)
	Options(ctx context.Context, call Call) (OptionsResult, error)
	MemoryWriter(ctx context.Context, call Call) (MemoryWriteResult, error)
}

type CallFailure string

const (
	CallKeyRefused       CallFailure = "key-refused"
	CallNoCredit         CallFailure = "no-credit"
	CallDemoLimitReached CallFailure = "demo-limit-reached"
	CallRateLimited      CallFailure = "rate-limited"
	CallTimedOut         CallFailure = "timed-out"
	CallEmpty            CallFailure = "empty"
	CallUnreadable       CallFailure = "unreadable"
	CallBudgetSpent      CallFailure = "budget-spent"
	CallPromptTooLong    CallFailure = "prompt-too-long"
	CallTooLong          CallFailure = "too-long"
	CallMissingKey       CallFailure = "missing-key"
	CallOther            CallFailure = "other"
)

type CallError struct {
	Failure    CallFailure
	Status     int
	Transient  bool
	Detail     string
	Connection string
	EnvVar     string
}

func (e *CallError) Error() string { return e.Detail }

func (e *CallError) SafeSummary() string {
	switch e.Failure {
	case CallKeyRefused:
		if e.Status > 0 {
			return fmt.Sprintf("LLM API returned HTTP %d", e.Status)
		}
		return "LLM API key was refused"
	case CallNoCredit:
		return "LLM API returned HTTP 402"
	case CallDemoLimitReached:
		return failure.LineDemoLimitReached
	case CallRateLimited:
		return "LLM API returned HTTP 429"
	case CallTimedOut:
		return "LLM request timed out"
	case CallEmpty:
		return "LLM returned an empty response"
	case CallUnreadable:
		return "Failed to parse LLM response"
	case CallBudgetSpent:
		return "LLM returned no answer after spending its whole token budget"
	case CallPromptTooLong:
		return "Context overflow: prompt too long"
	case CallTooLong:
		return "LLM answer is longer than its size limit (finish_reason: length)"
	case CallMissingKey:
		return "Missing API key"
	case CallOther:
		if e.Status > 0 {
			return fmt.Sprintf("LLM API returned HTTP %d", e.Status)
		}
		return "LLM call failed"
	default:
		return "LLM call failed"
	}
}

type ReadError struct {
	Record Record
	Err    error
}

func (e *ReadError) Error() string {
	return "cannot read the " + string(e.Record) + ": " + e.Err.Error()
}
func (e *ReadError) Unwrap() error { return e.Err }

func (e *ReadError) SafeSummary() string {
	if e.Record == "" {
		return "Cannot read stored data"
	}
	return "Cannot read " + string(e.Record)
}

type Clock interface {
	Now() time.Time
}

// MissingFailure maps a missing data record or Connection to its player-facing failure line.
func MissingFailure(err error, def Record) failure.Failure {
	if errors.Is(err, settings.ErrNoConnection) {
		return failure.Failure{Line: failure.LineNoConnection, Raw: err.Error()}
	}
	var re *ReadError
	if errors.As(err, &re) && re.Record != "" {
		def = re.Record
	}
	return failure.Failure{Line: failure.LineMissingLead + "the " + string(def) + ".", Raw: err.Error()}
}
