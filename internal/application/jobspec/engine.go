package jobspec

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/action"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// A reset makes a new Game and so a new GameID (R30).
type GameID = ident.GameID

type MessageID = ident.MessageID

type DraftID = ident.DraftID

type RequestID = ident.RequestID

type RoomID = ident.RoomID

// Revision is the one number that rises on each change that the screen can show (R41).
type Revision uint64

type RefKind int

const (
	// NamesGame: refused when the named Game is not the active Game (R31).
	NamesGame RefKind = iota
	// NamesNoGame: refused like a stale page (R31). The page sends it after its own reset or create.
	NamesNoGame
	// NamesNothing: the request acts on the active Game (R31a).
	NamesNothing
)

type GameRef struct {
	Kind RefKind
	// Set only for NamesGame.
	Game GameID
}

const (
	Typed    = action.Typed
	Continue = action.Continue
	// A blank Guide is refused with 400 (R6).
	Guide       = action.Guide
	Impersonate = action.Impersonate
	Options     = action.Options
)

type Action = action.Action

// A Job snapshots the settings at accept (R26).
type Settings struct {
	Name                  string
	OptionsAfterNarration bool
	Perspective           string
	Tense                 string
	AuthorsNote           string
	Presets               settings.ModePresetBundle
}

// The Observer reports a Request in a Refused step (R25, R26).
type Request string

const (
	RequestAction            Request = "Action"
	RequestRetry             Request = "Retry"
	RequestRetrigger         Request = "Retrigger"
	RequestRewrite           Request = "Rewrite"
	RequestAnotherDraft      Request = "AnotherDraft"
	RequestDraftShow         Request = "DraftShow"
	RequestDraftUse          Request = "DraftUse"
	RequestRewriteRemove     Request = "RewriteRemove"
	RequestEdit              Request = "Edit"
	RequestDelete            Request = "Delete"
	RequestSwipeSwitch       Request = "SwipeSwitch"
	RequestChangeRoom        Request = "ChangeRoom"
	RequestSaveGameSettings  Request = "SaveGameSettings"
	RequestSavePlayerChanges Request = "SavePlayerChanges"
	RequestResetPlayerField  Request = "ResetPlayerField"
	RequestUndoCardChange    Request = "UndoCardChange"
	RequestStartAutoplay     Request = "StartAutoplay"
	RequestStop              Request = "Stop"
	RequestReset             Request = "Reset"
)

type Reason string

const (
	// ReasonBusy: 409 (R25). Two lines: BusyLead, the words of the request and ".", then
	// BusyWait.
	ReasonBusy Reason = "busy"
	// ReasonLastChanged: 409, the request names a Message that is not the last (R25a).
	ReasonLastChanged Reason = "last-changed"
	// ReasonConflict: 409, a card edit conflicted with concurrent World or story edits.
	ReasonConflict Reason = "conflict"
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

// Writes nothing of the story. Lines is the body, first line first (R25: two lines for a 409).
type Refusal struct {
	Status        int
	Reason        Reason
	Lines         []string
	CardConflicts []CardFieldConflict
}

type PlayerFieldEdit struct {
	Field             story.CardField
	PartnerKind       story.CardTargetKind
	PartnerID         string
	StartingText      string
	StartingWorldText *string
	NewText           string
}

type PlayerCardEdit struct {
	TargetKind story.CardTargetKind
	TargetID   string
	Fields     []PlayerFieldEdit
}

type PlayerFieldReset struct {
	TargetKind        story.CardTargetKind
	TargetID          string
	Field             story.CardField
	PartnerKind       story.CardTargetKind
	PartnerID         string
	StartingText      string
	StartingWorldText *string
}

type CardChangeUndo struct {
	CardChangeID ident.CardChangeID
	Undone       bool
	StartingText *string
}

type CardFieldConflict struct {
	Field       story.CardField
	PartnerKind story.CardTargetKind
	PartnerID   string
	CurrentText string
	WorldText   string
	LastEditor  story.CardFieldEditor
}

// Refusal is nil when the request is accepted. The revision is that of the engine after the write
// of the request, or the current one for a refusal, which does not move it (R42, R43).
type Reply struct {
	Revision Revision
	Refusal  *Refusal
}

// A design builds a refusal line from these words and the words of the request. For a request
// that the table of R25 does not list (Retrigger, StartAutoplay, Delete, SwipeSwitch) the words
// are the design's: one sentence "the <thing> was not <done>".
const (
	WordsAction            = "the Action was not sent"
	WordsRetry             = "the Retry was not started"
	WordsDraftStart        = "the Draft was not started" // a Rewrite request, Another Draft
	WordsDraftShow         = "the Draft was not shown"
	WordsDraftUse          = "the Draft was not used"
	WordsChatRemove        = "the request was not removed"
	WordsEdit              = "the edit was not saved"
	WordsSaveSettings      = "the Game settings were not saved"
	WordsSavePlayerChanges = "the card changes were not saved"
	WordsResetPlayerField  = "the field was not reset to the World's text"
	WordsUndoCardChange    = "the story card change was not updated"
	WordsChangeRoom        = "the Room was not changed"
	WordsReset             = "the Game was not reset"
	StopNotDone            = "The Generation was not stopped."
	BusyLead               = "The Game is busy, so "         // then the words, then "."
	BusyWait               = "Still thinking..."             // second line of a busy refusal
	LastChangedLead        = "The last Message changed, so " // then the words, then "."
	LastChangedWhy         = "The page showed a Message that is no longer the last one."
	NoMessageTail          = ": The request names no Message." // after the words of the request
	StaleLead              = "The Game is gone, so "           // then the words, then "."
	StaleWhy               = "The request named a Game that does not exist."
	NoActiveGame           = "No active game"
	DraftRequestEmpty      = "The Draft was not started: The request is empty."
	DraftNoRequest         = "The Draft was not started: The chat has no request yet."
	DraftNotShown          = "The Draft was not shown: Draft not found."
	DraftNotUsed           = "The Draft was not used: Draft not found."
	DraftOldRequest        = "The Draft was not shown: Only a Draft of the last request can be shown."
	DraftAlreadySwipe      = "The Draft was not used: The Draft is already a Swipe of the Message."
	ChatRemoveNotFound     = "The request was not removed: Request not found."
	DeleteActiveLead       = `The Game "` // then the Display name, then DeleteActiveTail
	DeleteActiveTail       = `" was not deleted: Cannot delete the active game.`
	DefaultAutoplayRun     = 10
)

// Each method that returns a Reply is one request. Where a method says "reports", the Observer
// step is named in observer.go.
//
// The order of the checks is the one of R25: the form first; a request that names no Message (or
// no Draft) answers 400; the Budget of a run; then the Game of the request (R31), the busy state (R25,
// R26), the last Message (R25a), and last the checks that the request has of its own, such as the
// Display name of a Save.
type Engine interface {
	// A refusal reports Refused or StaleRefused. An accept reports SendAccept, or Accept500 when a
	// record cannot be read (R37). It is accepted while a tail runs, and refused while a Job holds
	// Send or a run holds the Game.
	Send(ctx context.Context, game GameRef, action Action) Reply
	// Adds a Swipe to the last Message (R14, R15, R16). It reports RetryAccept.
	Retry(ctx context.Context, game GameRef, last MessageID) Reply
	// Writes the event Narration of the last Narration again (R17). It reports RetriggerAccept.
	Retrigger(ctx context.Context, game GameRef, last MessageID) Reply
	// Starts a Draft Job (R1, R20, R20b). It reports DraftAccept with again false.
	Rewrite(ctx context.Context, game GameRef, last MessageID, request string) Reply
	// Starts a Draft Job for the last request of the chat (R20, R20b). It reports DraftAccept with
	// again true.
	AnotherDraft(ctx context.Context, game GameRef, last MessageID) Reply
	// Refused for a Draft of an earlier request (R20b). Accepted when idle; it changes nothing the
	// model holds, so it reports nothing. A refusal reports as any other.
	DraftShow(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// Makes the Draft a Swipe at once. On a typed Input it starts no generation, and starts a Job
	// only when its write ahead may run (R21, G35). On any other Message it starts a Job at
	// Quantify. It reports UseAccept, or UseAcceptFails when it fails before its save.
	DraftUse(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// Removes the named request and every later request of the active Swipe's chat on the last
	// Message. Clear chat names the first request. It changes no Swipe and starts no Job (R21b).
	RemoveChatRequest(ctx context.Context, game GameRef, last MessageID, request RequestID) Reply
	// Not a model action: it reports nothing when accepted.
	Edit(ctx context.Context, game GameRef, message MessageID, text string) Reply
	// Deletes the last Message, with the Rewrite chats of all its Swipes (R5a, R19, R21a, R35).
	// It reports RemoveLastMessage.
	Delete(ctx context.Context, game GameRef, last MessageID) Reply
	// Reports SwipeSwitch (R19, R35).
	SwitchSwipe(ctx context.Context, game GameRef, last MessageID, swipe int) Reply
	// Not a model action: it reports nothing when accepted.
	ChangeRoom(ctx context.Context, game GameRef, last MessageID, choice rules.RoomChoice) Reply
	// Accepted while a tail runs (R26). It reports SaveGameSettings.
	SaveGameSettings(ctx context.Context, game GameID, displayName string, chosen story.GameSettings) Reply
	// Not a model action: accepted while idle, refused while busy or on conflict.
	SavePlayerChanges(ctx context.Context, game GameRef, edit PlayerCardEdit) Reply
	// Resets one card field (or relationship) to follow the World's text.
	ResetPlayerField(ctx context.Context, game GameRef, reset PlayerFieldReset) Reply
	// Marks or unmarks a story Card change as undone.
	SetCardChangeUndone(ctx context.Context, game GameRef, undo CardChangeUndo) Reply
	// nil cycles means DefaultAutoplayRun. A Budget outside 1 to 100 answers 400 before the busy
	// check (R23). It reports StartRun.
	StartAutoplay(ctx context.Context, game GameRef, cycles *int) Reply
	// Ends every Job and the run of the named or initial Game at once (R27, R27a, R29). It
	// reports Stop, or StopFails when it cannot read the dock. It is never refused as busy.
	Stop(ctx context.Context, game GameRef) Reply
	// Makes a new Game of the named or initial Game (R21a, R29, R30) and answers its ID, 0 on
	// a refusal. Sets the stored initial Game only when the reset Game was initial or none was
	// set. It reports ResetGame.
	Reset(ctx context.Context, game GameRef) (Reply, GameID)
	// Runs the create with no other request between its steps.
	HoldGameCreate(create func() (GameID, error)) (GameID, error)
	// Updates the stored initial Game pointer to game. Running Jobs continue (R23c, R30). It
	// reports SwitchGame.
	SwitchGame(ctx context.Context, game GameID) Reply
	// Deletes a stored Game unless it is open in requester; a Job or run of it ends (R23c, R26,
	// R30). It reports RemoveGame.
	RemoveGame(ctx context.Context, requester GameRef, game GameID) Reply

	// With no Game it is Ready.
	Status(ctx context.Context, game GameID) Status
	// Stored even while the status display still shows a Step (R36).
	Failure(ctx context.Context, game GameID) (FailureLine, bool)
	Pending(ctx context.Context, game GameID) (string, bool)
	// One consistent read under the engine lock, so live state and stored failure match one instant.
	Snapshot(ctx context.Context, game GameID) GameSnapshot
	// Ends the background work of the engine without reporting or writing anything.
	Close()
}

// The four words are exact (R7).
type StatusState string

const (
	StatusIdle     StatusState = "idle"
	StatusThinking StatusState = "thinking"
	StatusAutoplay StatusState = "autoplay"
	StatusFailed   StatusState = "failed"
)

// An Autoplay label is AutoplayLeadFormat, then the Step label when a Job runs (R7).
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

type Status struct {
	State StatusState
	// The Step label, the Autoplay progress, the failure line or LabelReady.
	Label string
	// Empty when no Job holds the Game.
	Step Step
	// Busy is true while a Job or a run holds the Game, also during a tail and between two Jobs
	// of a run (R32a).
	Busy bool
	// SendHeld is true from the accept of a Job until it frees Send, and during a run (R24).
	SendHeld bool
	// Draft is true while a Draft Job holds the Game, including during its story memory step.
	Draft bool
}

// Offered is empty when no set is offered. Failure is the Options failure shown in place of the
// strip (R19).
type Dock = story.Dock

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
