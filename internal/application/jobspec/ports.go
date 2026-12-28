package jobspec

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Deps are the ports of an Engine. A nil Observer means observe.Nop. A nil Ledger makes the engine
// create one of its own. A nil StoryMemory means no history cut and no write ahead.
type Deps struct {
	Store       Store
	Model       Model
	Clock       Clock
	StoryMemory StoryMemory
	Ledger      *revision.Ledger
	Observer    observe.Observer
	// Log receives structured Job diagnostics. Nil discards.
	Log *slog.Logger
	// HoldRun answers what an Autoplay run waits for before its next Job, nil for nothing. The
	// engine asks under its lock and waits outside it. Tests use it; nil holds no run.
	HoldRun func(game GameID) func(context.Context)
}

// Role is a kind of model call with its own health (R39).
type Role = failure.Role

// The six Roles.
const (
	RoleNarrator       = failure.Narrator
	RoleQuantifier     = failure.Quantifier
	RoleObjectiveCheck = failure.ObjectiveCheck
	RoleOptions        = failure.Options
	RoleTrigger        = failure.Trigger
	RoleStoryMemory    = failure.StoryMemory
)

// Step is a named part of a Job (R4). The names are those of the model. A Draft Job and a
// Retry have the same Steps as the Job whose work they redo.
type Step string

// The Steps. Write is the narrator call and the text save (also the Draft call).
const (
	StepWrite      Step = "Write"
	StepQuantify   Step = "Quantify"
	StepEvent      Step = "Event"
	StepOptions    Step = "Options"
	StepWriteAhead Step = "WriteAhead"
)

// FailKind groups the failures of a Job as the model does. The Observer reports it.
type FailKind string

// The failure kinds. FailCall covers an unnamed failure, a timeout and the provider causes; the
// empty answer is FailEmpty.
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

// FailureLine is the one line that tells why a Job failed, with the raw text for the disclosure
// (R34, R37). Line never holds the raw text.
type FailureLine struct {
	Kind FailKind
	failure.Failure
}

// The failure lines whose words a scenario fixes (R37), re-exported from domain/failure.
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

// Record names a stored record that a read can fail on (R9, R37).
type Record = failure.Record

// The records.
const (
	RecordGame       = failure.RecordGame
	RecordPersona    = failure.RecordPersona
	RecordStartState = failure.RecordStartState
	RecordSettings   = failure.RecordSettings
	RecordStory      = failure.RecordStory
	RecordSavedState = failure.RecordSavedState
	RecordWorld      = failure.RecordWorld
	RecordPreset     = failure.RecordPreset
	// RecordDock is the dock. A Stop that cannot read it answers 500 (R27a). It has no failure line.
	RecordDock = failure.RecordDock
)

// ---------------------------------------------------------------------------------------------
// Store
// ---------------------------------------------------------------------------------------------

// StoryKind is the kind of a Message.
type StoryKind = story.MessageKind

// The kinds of Message.
const (
	KindInput       = story.MessageTypedInput       // typed by the player (R5)
	KindImpersonate = story.MessageImpersonateInput // an Input that an Impersonate wrote (R13)
	KindNarration   = story.MessageNarration        // a Narration
	KindEvent       = story.MessageEventNarration   // an event Narration
	// Only a Message of KindImpersonate, KindNarration, opening Narration, or KindEvent has a Retry (R14).
)

// Message is a Message of a story, oldest first in a Story.
type Message struct {
	ID   MessageID
	Kind StoryKind
	// Swipes is the number of Swipes; Active the one that shows, counted from 1.
	Swipes, Active int
	// HasEvent is true when the active Swipe holds the event record of a fired Trigger: the story
	// log offers Retrigger (R17).
	HasEvent bool
	// Chat is the Rewrite chat of the Message (R21a), oldest request first.
	Chat []RewriteRequest
}

// RewriteRequest is a request of a Rewrite chat, with the Drafts that it got, oldest first.
type RewriteRequest struct {
	Text   string
	Drafts []Draft
}

// Draft is a text that becomes a Swipe when the player uses it (R21).
type Draft struct {
	ID   DraftID
	Text string
	Used bool
}

// Story is the Messages of a Game, oldest first. The first is the opening Narration (R5a).
type Story []Message

// Fired is the stored record of a fired Trigger, from which an event Narration is written.
type Fired struct{ Text string }

// CallLog holds the LLM call rows recorded during one Model call. Skip is true when the
// adapter intentionally recorded no row (for example, a disabled agent, missing API key, or
// pure-rule Trigger check), so Store.RecordCall writes no fallback row.
type CallLog struct {
	Messages []story.LLMMessage
	Skip     bool
}

// CutFloor records the lowest Message ID still kept in the prompt so Trigger loads anchored to
// dropped Messages re-anchor on the new Message.
type CutFloor struct {
	NoCut           bool
	Message         MessageID
	UsePendingInput bool
	UseCurrent      bool
}

// WriteMeta carries one-shot /guide or /impersonate direction from Model.Narrator to Tx.SaveText.
type WriteMeta struct {
	Guide       string
	Impersonate string
}

// MemoryTarget names the Message and 0-based Swipe index where a write-ahead or Draft chunk lands.
type MemoryTarget struct {
	Message    MessageID
	SwipeIndex int
}

// MemoryChunk holds the entries and card changes produced by one Story Memory writer call.
// LandAt is set for write-ahead and Draft chunks persisted directly on an existing Swipe, and nil
// for before-narration cuts staged onto the new Message or Swipe of the Job.
type MemoryChunk struct {
	Entries     []story.NewMemoryEntry
	CardChanges []story.NewCardChange
	LandAt      *MemoryTarget
}

// NarratorResult is the answer of Model.Narrator or Model.Draft together with per-call metadata
// forwarded to Store writes and RecordCall.
type NarratorResult struct {
	Text     string
	Meta     WriteMeta
	CutFloor CutFloor
	// World is an opaque snapshot loaded by the Model adapter and passed back to Tx writes so
	// Store.Update never reads outside its transaction.
	World any
	Log   CallLog
}

// QuantifierResult is what the Quantifier said: where the player is and who is present (R4).
// A result can come with an error: a failed Quantifier answers the fallback reading, which keeps
// the Characters present and moves nobody, so the Job still applies the Game rules.
type QuantifierResult struct {
	Room    RoomID
	Present []string
	// State is an opaque adapter snapshot (full reading, World, persona name) carried to Trigger
	// and SaveQuantifierResult. It is nil when the Quantifier gave no reading at all.
	State any
	// Done are the Objectives that the Objective check of the same Step found done. The engine
	// sets it before Model.Trigger and Tx.SaveQuantifierResult, so that both apply the Game
	// rules to the same Objectives.
	Done []story.CompletedObjective
	Log  CallLog
}

// ObjectiveCheckResult is what the Objective check said: which of the asked Objectives have
// happened. With nothing to ask it makes no call, and Log.Skip is true.
type ObjectiveCheckResult struct {
	Done []story.CompletedObjective
	Log  CallLog
}

// OptionsResult is the answer of Model.Options together with its recorded call rows.
type OptionsResult struct {
	Items []string
	Log   CallLog
}

// TriggerResult is the answer of Model.Trigger together with its recorded call rows.
type TriggerResult struct {
	Fired *Fired
	Log   CallLog
}

// MemoryWriteResult is the answer of Model.MemoryWriter together with its recorded call rows.
type MemoryWriteResult struct {
	Chunk MemoryChunk
	Log   CallLog
}

// StoryEntry is a Message of a text save (R5, R13): the Input and the Narration of a typed Action,
// the Narration alone of a Continue, a `/guide` Action or an Autoplay Narration, the Input of kind
// KindImpersonate of an Impersonate Job.
type StoryEntry struct {
	Kind StoryKind
	Text string
}

// Game is the record of a Game.
type Game struct {
	ID GameID
	// Failure is the failure line, nil when none (R34).
	Failure *FailureLine
}

// ErrContradiction is what SaveQuantifierResult answers for a state update that contradicts the World (R9).
var ErrContradiction = errors.New("the state update contradicts the World")

// ErrNoRoom is what Read(RecordStartState) answers for a Room that does not exist (R8).
var ErrNoRoom = errors.New("the Room does not exist")

// ErrNoOptionsAgent is what Model.Options answers when no enabled Options Agent is configured.
var ErrNoOptionsAgent = errors.New("no Options Agent is registered")

// ErrNotFound reports that the named Game does not exist in storage.
var ErrNotFound = errors.New("not found")

// InvalidError is a value of a request that cannot be saved. Why is the text for the player.
type InvalidError struct{ Why string }

func (e *InvalidError) Error() string { return e.Why }

// CallRecord is the record of one model call, failed or not (R39).
type CallRecord struct {
	Game       GameID
	JobID      uint64
	Role       Role
	Connection string
	Model      string
	// Error is empty for a call that answered.
	Error string
	At    time.Time
	// Log carries the LLM call rows returned by the Model adapter.
	Log CallLog
}

// Reader reads the records of a Game. A read that fails answers *ReadError (R9, R37), or
// ErrNoRoom from Read(RecordStartState), the Room of the start state not being in the World (R8).
type Reader interface {
	Game(ctx context.Context, id GameID) (Game, error)
	Settings(ctx context.Context, id GameID) (Settings, error)
	Story(ctx context.Context, id GameID) (Story, error)
	Dock(ctx context.Context, id GameID) (Dock, error)
	// Read reads a record whose content is the prompt's and not the busy state's: the Persona,
	// the start state, the saved state, the World or the preset. A design needs only to know
	// whether the read worked. The content is out of the spec.
	Read(ctx context.Context, id GameID, record Record) error
}

// Tx is a Game inside one Update. A write of a Tx is a change of the Game that a model action
// makes. The Store commits all of them or none.
type Tx interface {
	Reader
	// SetFailure writes the failure line, or clears it with nil (R34, R35).
	SetFailure(ctx context.Context, id GameID, line *FailureLine) error
	// SaveText adds the Messages of a text save, in this order, each with one Swipe, not
	// analysed, and returns their IDs. A Narration among them also empties the dock (R5, R19).
	SaveText(ctx context.Context, id GameID, meta WriteMeta, staged []MemoryChunk, worldSnap any, messages ...StoryEntry) ([]MessageID, error)
	// AddSwipe adds a Swipe to the Message and makes it the active one; it is not analysed. It
	// empties the dock when the Message is a Narration or an event Narration (R14, R19).
	AddSwipe(ctx context.Context, id GameID, message MessageID, staged []MemoryChunk, worldSnap any, text string) error
	// AddEvent adds an event Narration after the last Message and empties the dock (R4, R17).
	AddEvent(ctx context.Context, id GameID, worldSnap any, text string) error
	// SaveQuantifierResult stores the result of the Quantifier on the active Swipe, with the event
	// record of a Trigger that fired. It answers ErrContradiction when the result contradicts
	// the World (R9).
	SaveQuantifierResult(ctx context.Context, id GameID, message MessageID, result QuantifierResult, fired *Fired, cutFloor CutFloor) error
	// SetDock replaces the dock: the offered set and the Options failure (R19).
	SetDock(ctx context.Context, id GameID, dock Dock) error
	// SwitchSwipe makes the Swipe the active one (R19, R35).
	SwitchSwipe(ctx context.Context, id GameID, message MessageID, swipe int) error
	// DeleteLast deletes the last Message and its chat; the one before gives its chat back (R21a).
	DeleteLast(ctx context.Context, id GameID) error
	// ShowDraft selects a Draft of the last Rewrite request on the Message (R20b).
	ShowDraft(ctx context.Context, id GameID, message MessageID, draft DraftID) error
	// DraftUse adds the Draft as a Swipe, makes it the active one and marks it used. A
	// Narration or an event Narration empties the dock (R21).
	DraftUse(ctx context.Context, id GameID, message MessageID, draft DraftID, worldSnap any) error
	// AddChatRequest adds a request to the chat of the Message; StoreDraft adds a Draft to its last
	// request (R20).
	AddChatRequest(ctx context.Context, id GameID, message MessageID, text string) error
	StoreDraft(ctx context.Context, id GameID, message MessageID, text string) (DraftID, error)
	// SaveMemory writes the entries of the story memory of a write ahead or Draft cut (R4, R20).
	SaveMemory(ctx context.Context, id GameID, text string, chunk MemoryChunk) error
	// Edit writes the text of a Message (R26).
	Edit(ctx context.Context, id GameID, message MessageID, text string) error
}

// Store holds the Games. Its methods are safe for concurrent use.
//
// One Update is one atomic commit of one Game. A design makes one Update for the change of
// Game state that one model action makes, so that "stores both or neither" (R5) and the writes
// that the spec says happen in one step stand together. A design does not call the Store from
// inside a callback except through its Tx. A callback that returns an error rolls the Update back.
type Store interface {
	Reader
	Update(ctx context.Context, id GameID, fn func(Tx) error) error
	// SetRoom moves the active Swipe of the last Message to a Room that the player chose (R25). It
	// answers *InvalidError for a choice that the rules refuse.
	SetRoom(ctx context.Context, id GameID, choice rules.RoomChoice) error
	// SaveSettings writes the Display name and the settings of a stored Game (R26). It answers
	// *InvalidError for a Game that is not stored and for a preset that the Game cannot use.
	SaveSettings(ctx context.Context, id GameID, displayName string, chosen story.GameSettings) error
	// RecordCall stores a call record. A failure of it never changes a failure line (R39).
	RecordCall(ctx context.Context, call CallRecord) error

	// Active is the active Game, false when there is none (R31b).
	Active(ctx context.Context) (GameID, bool, error)
	// SetActive makes a stored Game the active Game.
	SetActive(ctx context.Context, id GameID) error
	// Reset replaces the Game by a new one that keeps its settings, with the opening Narration
	// only and no chat, and makes it the active Game (R21a, R30). It answers the new GameID.
	Reset(ctx context.Context, id GameID) (GameID, error)
	// Delete removes a stored Game with its records.
	Delete(ctx context.Context, id GameID) error
	// StoryHasText reports whether any active Swipe in the Game's story holds non-blank text (R18).
	StoryHasText(ctx context.Context, id GameID) (bool, error)
	// CheckStartState checks the start state of the last Message (validating its Room when
	// validateRoom is true) and returns an opaque World snapshot for subsequent Tx writes.
	CheckStartState(ctx context.Context, id GameID, validateRoom bool) (any, error)
	// CheckActiveRoom checks that the last Message's active Swipe names a Room in worldSnap
	// (loading the World when worldSnap is nil) without re-reading the Game record.
	CheckActiveRoom(ctx context.Context, id GameID, worldSnap any) error
}

// ---------------------------------------------------------------------------------------------
// StoryMemory
// ---------------------------------------------------------------------------------------------

// MemoryPlan answers a story-memory query (section 5a, Q1 and Q2). Due says that a write ahead
// must run after the Job or that a cut must run before the call. Messages and Text name the
// Messages that the story memory writer covers right now; Messages may be empty at accept time
// when only Messages about to be saved cross the threshold.
type MemoryPlan struct {
	Due      bool
	Messages []MessageID
	Text     string
	// State is opaque adapter state (pinned cut, remaining chunks) carried across calls in one Job.
	State any
	// Writer is the opaque adapter plan passed to Model.MemoryWriter for this chunk.
	Writer any
}

// StoryMemory decides when the history must be cut before a call and when a write ahead is due
// after a Job (section 5a, Q1 and Q2). The engine holds no thresholds and keeps no covered count.
type StoryMemory interface {
	// WriteAheadDue reports whether a write ahead is due for a story that will hold added more
	// Messages, with the first changed Message at index firstChanged (equal to len(story) when
	// Messages are appended).
	WriteAheadDue(ctx context.Context, game GameID, story Story, added, firstChanged int, settings Settings) (bool, error)
	// WriteAhead reports the next chunk of Messages to write into the story memory during StepWriteAhead.
	WriteAhead(ctx context.Context, call Call, story Story) (MemoryPlan, error)
	// Cut reports the next chunk of Messages that must be written into the story memory before a
	// narrator or Draft call.
	Cut(ctx context.Context, call Call, story Story) (MemoryPlan, error)
}

// ---------------------------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------------------------

// CallKind names the purpose of a model call (section 5a, Q3).
type CallKind string

// The kinds of model call.
const (
	CallNarration   CallKind = "narration"
	CallImpersonate CallKind = "impersonate"
	CallEvent       CallKind = "event"
	CallRetry       CallKind = "retry"
	CallRetrigger   CallKind = "retrigger"
	CallDraft       CallKind = "draft"
	CallQuantifier  CallKind = "quantifier"
	// CallObjectiveCheck follows each saved Narration, beside CallQuantifier.
	CallObjectiveCheck CallKind = "objective_check"
	CallTrigger        CallKind = "trigger"
	CallOptions        CallKind = "options"
	CallMemory         CallKind = "memory"
)

// Call is one call to the model. The Model adapter builds the prompt from these fields and reads
// whatever else it needs from the Store; the engine never builds prompt text (R37, section 7).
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
	// Reading is what the analysis of the Step gave, carried into Model.Trigger.
	Reading QuantifierResult
	// CutFloor is the prompt cut floor carried into Model.Trigger.
	CutFloor CutFloor
	// MemoryState is opaque adapter state carried between StoryMemory calls and Model.Narrator/Draft.
	MemoryState any
	// Writer is the opaque adapter plan carried from MemoryPlan into Model.MemoryWriter.
	Writer any
	// StagedMemory carries before-narration memory chunks already produced in this Job.
	StagedMemory []MemoryChunk
	// FinalAttempt is true on the last retry attempt of Model.MemoryWriter (R39).
	FinalAttempt bool
}

// Model makes the calls of the Roles. A call ends when its context ends. A failure is a
// *CallError. The Narrator is the call of a Narration, of an Impersonate Input, of an event
// Narration, and, with the same method, of a Retry; the Draft call writes a Draft.
type Model interface {
	Narrator(ctx context.Context, call Call) (NarratorResult, error)
	Draft(ctx context.Context, call Call) (NarratorResult, error)
	// Quantifier and ObjectiveCheck run at the same time, so an implementation must allow it.
	Quantifier(ctx context.Context, call Call) (QuantifierResult, error)
	// ObjectiveCheck asks which Objectives the story shows as happened. An error marks none done.
	ObjectiveCheck(ctx context.Context, call Call) (ObjectiveCheckResult, error)
	Options(ctx context.Context, call Call) (OptionsResult, error)
	// Trigger answers the event record of a Trigger that fires, nil when none does.
	Trigger(ctx context.Context, call Call) (TriggerResult, error)
	MemoryWriter(ctx context.Context, call Call) (MemoryWriteResult, error)
}

// CallFailure says how a model call failed (R37).
type CallFailure string

// The kinds of a failed call.
const (
	CallKeyRefused    CallFailure = "key-refused"     // 401 or 403
	CallNoCredit      CallFailure = "no-credit"       // 402
	CallRateLimited   CallFailure = "rate-limited"    // 429
	CallTimedOut      CallFailure = "timed-out"       // ran past the timeout
	CallEmpty         CallFailure = "empty"           // the answer is empty
	CallUnreadable    CallFailure = "unreadable"      // the answer is not readable
	CallBudgetSpent   CallFailure = "budget-spent"    // no answer, all tokens spent
	CallPromptTooLong CallFailure = "prompt-too-long" // the prompt is too long for the connection
	CallTooLong       CallFailure = "too-long"        // the answer was cut at the output limit
	CallMissingKey    CallFailure = "missing-key"     // the Connection has no API key
	CallOther         CallFailure = "other"           // an unnamed failure
)

// CallError is a failed model call. Detail is its text, which the player reads in the disclosure.
// Connection and EnvVar name the Connection of a CallMissingKey error (section 5a, Q7).
type CallError struct {
	Failure    CallFailure
	Status     int
	Transient  bool
	Detail     string
	Connection string
	EnvVar     string
}

func (e *CallError) Error() string { return e.Detail }

// ReadError is a read that failed. Record is the record that the failure line names (R9, R37).
type ReadError struct {
	Record Record
	Err    error
}

func (e *ReadError) Error() string {
	return "cannot read the " + string(e.Record) + ": " + e.Err.Error()
}
func (e *ReadError) Unwrap() error { return e.Err }

// Clock is the time of the engine.
type Clock interface {
	Now() time.Time
}
