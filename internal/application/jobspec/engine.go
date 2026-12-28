package jobspec

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/action"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// GameID names a Game. The Store makes it. A reset makes a new Game and so a new GameID (R30).
type GameID = ident.GameID

// MessageID names a Message of a story.
type MessageID = ident.MessageID

// DraftID names a Draft of a Rewrite chat.
type DraftID = ident.DraftID

// RequestID names a player request in a Rewrite chat.
type RequestID = ident.RequestID

// RoomID names a Room of a World.
type RoomID = ident.RoomID

// Revision is the one number that rises on each change that the screen can show (R41).
type Revision uint64

// RefKind says how a request names its Game.
type RefKind int

const (
	// NamesGame: the request carries the Game that its page shows. The request is refused when
	// that Game is not the active Game (R31).
	NamesGame RefKind = iota
	// NamesNoGame: the request carries a header that names no Game. It is refused like a stale
	// page (R31). The page sends it after its own reset or create.
	NamesNoGame
	// NamesNothing: the request carries no Game name and acts on the active Game (R31a).
	NamesNothing
)

// GameRef is the Game that a Game-bound request names (R31, R31a, R31b).
type GameRef struct {
	Kind RefKind
	// Game is the Game of the page, for NamesGame.
	Game GameID
}

// The kinds of an Action: what the player sent (R1).
const (
	// Typed is free text. It saves an Input with its Narration (R5).
	Typed = action.Typed
	// Continue is an empty Action: it adds a Narration and no Input (R5).
	Continue = action.Continue
	// Guide is a `/guide` Action. A blank one is refused with 400 (R6).
	Guide = action.Guide
	// Impersonate is an `/impersonate` Action: the narrator writes the Input (R13).
	Impersonate = action.Impersonate
	// Options is an `/options` Action: it replaces the offered set (R18).
	Options = action.Options
)

// Action is what the player submits. Text is empty for a Continue.
type Action = action.Action

// Settings are the Game settings that a Save writes (R26) and that a Job snapshots at accept.
type Settings struct {
	Name string
	// OptionsAfterNarration is the toggle "Generate options after each narration" (R4, R19).
	OptionsAfterNarration bool
	Perspective           string
	Tense                 string
	AuthorsNote           string
	Presets               settings.ModePresetBundle
}

// Request names a request for a refusal (R25, R26). The Observer reports it in a Refused step.
type Request string

// The requests. Each acts on the Game that its GameRef names.
const (
	RequestAction           Request = "Action" // an Action of any kind
	RequestRetry            Request = "Retry"
	RequestRetrigger        Request = "Retrigger"
	RequestRewrite          Request = "Rewrite"
	RequestAnotherDraft     Request = "AnotherDraft"
	RequestDraftShow        Request = "DraftShow"
	RequestDraftUse         Request = "DraftUse"
	RequestRewriteRemove    Request = "RewriteRemove"
	RequestRewriteClear     Request = "RewriteClear"
	RequestEdit             Request = "Edit"
	RequestDelete           Request = "Delete" // a delete of a Message
	RequestSwipeSwitch      Request = "SwipeSwitch"
	RequestChangeRoom       Request = "ChangeRoom"
	RequestSaveGameSettings Request = "SaveGameSettings"
	RequestStartAutoplay    Request = "StartAutoplay"
	RequestStop             Request = "Stop"
	RequestReset            Request = "Reset"
)

// Reason is the cause of a refusal. The status code and the lines follow from it.
type Reason string

const (
	// ReasonBusy: 409, the busy refusal of R25. Two lines: BusyLead, the words of the request
	// and ".", then BusyWait.
	ReasonBusy Reason = "busy"
	// ReasonLastChanged: 409, the request names a Message that is not the last (R25a).
	ReasonLastChanged Reason = "last-changed"
	// ReasonStaleGame: 409, the request names a Game that is not the active Game (R31).
	ReasonStaleGame Reason = "stale-game"
	// ReasonNoGame: 400 with the body NoActiveGame (R31b).
	ReasonNoGame Reason = "no-game"
	// ReasonNoMessage: 400, the request names no Message (R25a).
	ReasonNoMessage Reason = "no-message"
	// ReasonInvalid: 400, any other check that fails (R5a, R6, R17, R18, R20b, R23, R26).
	ReasonInvalid Reason = "invalid"
	// ReasonFailed: 500, the request failed with its failure line (R27a, R37).
	ReasonFailed Reason = "failed"
)

// Refusal is a request that did not start. It writes nothing of the story. Lines is the body,
// first line first (R25: two lines for a 409).
type Refusal struct {
	Status int
	Reason Reason
	Lines  []string
}

// Reply is the answer of a request. Refusal is nil when the request is accepted. The revision is
// that of the engine after the write of the request, or the current one for a refusal, which does
// not move it (R42, R43).
type Reply struct {
	Revision Revision
	Refusal  *Refusal
}

// The fixed words of the refusals. A design builds a line from these and the words of the
// request. For a request that the table of R25 does not list (Retrigger, StartAutoplay, Delete,
// SwipeSwitch) the words are the design's: one sentence "the <thing> was not <done>".
const (
	WordsAction        = "the Action was not sent"
	WordsRetry         = "the Retry was not started"
	WordsDraftStart    = "the Draft was not started" // a Rewrite request, Another Draft
	WordsDraftShow     = "the Draft was not shown"
	WordsDraftUse      = "the Draft was not used"
	WordsChatRemove    = "the request was not removed"
	WordsChatClear     = "the chat was not cleared"
	WordsEdit          = "the edit was not saved"
	WordsSaveSettings  = "the Game settings were not saved"
	WordsChangeRoom    = "the Room was not changed"
	WordsReset         = "the Game was not reset"
	StopNotDone        = "The Generation was not stopped." // first line of the 500 of R27a
	BusyLead           = "The Game is busy, so "           // then the words, then "."
	BusyWait           = "Still thinking..."               // second line of a busy refusal
	LastChangedLead    = "The last Message changed, so "   // then the words, then "."
	LastChangedWhy     = "The page showed a Message that is no longer the last one."
	NoMessageTail      = ": The request names no Message." // after the words of the request
	StaleLead          = "The active Game changed, so "    // then the words, then "."
	StaleWhy           = "The request named a Game that is no longer active."
	NoActiveGame       = "No active game"
	DraftRequestEmpty  = "The Draft was not started: The request is empty."
	DraftNoRequest     = "The Draft was not started: The chat has no request yet."
	DraftNotShown      = "The Draft was not shown: Draft not found."
	DraftNotUsed       = "The Draft was not used: Draft not found."
	DraftOldRequest    = "The Draft was not shown: Only a Draft of the last request can be shown."
	DraftAlreadySwipe  = "The Draft was not used: The Draft is already a Swipe of the Message."
	ChatRemoveNotFound = "The request was not removed: Request not found."
	ChatClearEmpty     = "The chat was not cleared: The chat has no request yet."
	DeleteActiveLead   = `The Game "` // then the Display name, then DeleteActiveTail
	DeleteActiveTail   = `" was not deleted: Cannot delete the active game.`
	DefaultAutoplayRun = 10 // the Budget when `cycles` is missing (R23)
)

// Engine is what a person does and sees. A design implements it. Each method that returns a Reply
// is one request. Where a method says "reports", the Observer step is named in observer.go.
//
// The order of the checks is the one of R25: the form first; a request that names no Message (or
// no Draft) answers 400; the Budget of a run; then the Game of the request (R31), the busy state (R25,
// R26), the last Message (R25a), and last the checks that the request has of its own, such as the
// Display name of a Save.
type Engine interface {
	// Send sends an Action (R1, R3, R5, R6, R13, R18, R24, R26). A refusal reports Refused or
	// StaleRefused. An accept reports SendAccept, or Accept500 when a record cannot be read (R37).
	// It is accepted while a tail runs, and refused while a Job holds Send or a run holds the Game.
	Send(ctx context.Context, game GameRef, action Action) Reply
	// Retry redoes the last Message as a new Swipe (R14, R15, R16). It reports RetryAccept.
	Retry(ctx context.Context, game GameRef, last MessageID) Reply
	// Retrigger writes the event Narration of the last Narration again (R17). It reports
	// RetriggerAccept.
	Retrigger(ctx context.Context, game GameRef, last MessageID) Reply
	// Rewrite starts a Draft Job with a request of the player (R1, R20, R20b). It reports
	// DraftAccept with again false.
	Rewrite(ctx context.Context, game GameRef, last MessageID, request string) Reply
	// AnotherDraft starts a Draft Job for the last request of the chat (R20, R20b). It reports
	// DraftAccept with again true.
	AnotherDraft(ctx context.Context, game GameRef, last MessageID) Reply
	// DraftShow shows a Draft of the last request (R20b). Accepted when idle; it changes nothing the
	// model holds, so it reports nothing. A refusal reports as any other.
	DraftShow(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// DraftUse makes the Draft a Swipe at once. On a typed Input it starts no generation, and
	// starts a Job only when its write ahead may run (R21, G35). On any other Message it starts a
	// Job at Quantify. It reports UseAccept, or UseAcceptFails when it fails before its save.
	DraftUse(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// RemoveChatRequest removes requestID and every later request of the active Swipe's chat
	// on the last Message. It changes no Swipe and starts no Job (R21b).
	RemoveChatRequest(ctx context.Context, game GameRef, last MessageID, request RequestID) Reply
	// ClearChat removes every request of the active Swipe's chat on the last Message through
	// RemoveChatRequest from the first request. It changes no Swipe and starts no Job (R21b).
	ClearChat(ctx context.Context, game GameRef, last MessageID) Reply
	// Edit saves new text of a Message (R26). Not a model action: it reports nothing when accepted.
	Edit(ctx context.Context, game GameRef, message MessageID, text string) Reply
	// Delete deletes the last Message, with the Rewrite chats of all its Swipes (R5a, R19,
	// R21a, R35). It reports RemoveLastMessage.
	Delete(ctx context.Context, game GameRef, last MessageID) Reply
	// SwitchSwipe makes another Swipe of the last Message the active one (R19, R35). It reports
	// SwipeSwitch.
	SwitchSwipe(ctx context.Context, game GameRef, last MessageID, swipe int) Reply
	// ChangeRoom moves the last Message to a Room that the player chose (R25). Not a model action:
	// it reports nothing when accepted.
	ChangeRoom(ctx context.Context, game GameRef, last MessageID, choice rules.RoomChoice) Reply
	// SaveGameSettings saves the settings of a stored Game, the active one or another (R26).
	// Accepted while a tail runs. It reports SaveGameSettings.
	SaveGameSettings(ctx context.Context, game GameID, displayName string, chosen story.GameSettings) Reply
	// StartAutoplay starts a run of cycles Cycles; nil means DefaultAutoplayRun. A Budget outside
	// 1 to 100 answers 400 before the busy check (R23). It reports StartRun.
	StartAutoplay(ctx context.Context, game GameRef, cycles *int) Reply
	// Stop ends every Job and the run of the active Game at once (R27, R27a, R29). It reports Stop,
	// or StopFails when it cannot read the dock. It is never refused as busy.
	Stop(ctx context.Context, game GameRef) Reply
	// Reset makes a new Game of the Game (R21a, R29, R30) and answers its ID, 0 on a refusal. The
	// new Game is the active Game. It reports ResetGame.
	Reset(ctx context.Context, game GameRef) (Reply, GameID)
	// HoldGameCreate runs the create of a Game with no other request between its steps.
	HoldGameCreate(create func() (GameID, error)) (GameID, error)
	// SwitchGame makes another stored Game the active Game. A Job goes on (R23c, R30). It reports
	// SwitchGame.
	SwitchGame(ctx context.Context, game GameID) Reply
	// RemoveGame deletes a stored Game that is not active; a Job or run of it ends (R23c, R26,
	// R30). It reports RemoveGame.
	RemoveGame(ctx context.Context, game GameID) Reply

	// Status is the status display of the Game (R7, R32, R36). With no active Game it is Ready.
	Status(ctx context.Context, game GameID) Status
	// Failure is the failure line of the Game, false when it has none (R34). It is stored even
	// while the status display still shows a Step (R36).
	Failure(ctx context.Context, game GameID) (FailureLine, bool)
	// Pending is the typed Input of the pending row, false when there is none (R5).
	Pending(ctx context.Context, game GameID) (string, bool)
	// Snapshot returns the Game's Status, Failure, and Pending state from one consistent
	// read under the engine lock so live state and stored failure match one instant.
	Snapshot(ctx context.Context, game GameID) GameSnapshot
	// Close ends the background work of the engine, for a shutdown or the end of a test. It is
	// not a model action: it reports nothing and writes nothing.
	Close()
}

// StatusState is the state of the status display. The four words are exact (R7).
type StatusState string

// The states of the status display.
const (
	StatusIdle     StatusState = "idle"
	StatusThinking StatusState = "thinking"
	StatusAutoplay StatusState = "autoplay"
	StatusFailed   StatusState = "failed"
)

// The labels of R7. An Autoplay label is AutoplayLead, then the Step label when a Job runs.
const (
	LabelReady         = "Ready"
	LabelNarration     = "Generating narration…"
	LabelImpersonate   = "Writing an Impersonate Input…"
	LabelQuantifier    = "Quantifying…"
	LabelEvent         = "Generating event…"
	LabelOptions       = "Generating options…"
	LabelDraft         = "Writing a Draft…"
	LabelMemory        = "Writing the story memory…"
	AutoplayLeadFormat = "Autoplay: cycle %d/%d" // the Cycle in progress from 1, the Budget
)

// Status is what the status display and the controls show (R7, R24, R32, R32a, R33).
type Status struct {
	State StatusState
	// Label is the Step label, the Autoplay progress, the failure line or LabelReady.
	Label string
	// Step is the Step of the Job that holds the Game, empty when none runs.
	Step Step
	// Busy is true while a Job or a run holds the Game, also during a tail and between two Jobs
	// of a run (R32a).
	Busy bool
	// SendHeld is true from the accept of a Job until it frees Send, and during a run (R24).
	SendHeld bool
	// Draft is true while a Draft Job holds the Game, including during its story memory step.
	Draft bool
}

// Dock is the persisted dock of a Game (R19). Offered is empty when no set is offered.
// Failure is the Options failure shown in place of the strip.
type Dock = story.Dock

// GameSnapshot captures live and stored Engine state for one Game in a single read.
// HasPending is true only when Status.Busy is true and Status.State is Thinking or Autoplay.
// PendingAfterID is the highest MessageID in the story when the pending Job was accepted.
type GameSnapshot struct {
	Status         Status
	Failure        FailureLine
	HasFailure     bool
	Pending        string
	HasPending     bool
	PendingAfterID MessageID
}
