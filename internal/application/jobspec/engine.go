package jobspec

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/action"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

type GameID = ident.GameID

type MessageID = ident.MessageID

type DraftID = ident.DraftID

type RequestID = ident.RequestID

type RoomID = ident.RoomID

type Revision uint64

type RefKind int

const (
	// Refused when the named Game is not the active Game (R31).
	NamesGame RefKind = iota
	// Refused like a stale page (R31); the page sends it after its own reset or create.
	NamesNoGame
	// Acts on the active Game (R31a).
	NamesNothing
)

type GameRef struct {
	Kind RefKind
	Game GameID
}

const (
	Typed       = action.Typed
	Continue    = action.Continue
	Guide       = action.Guide
	Impersonate = action.Impersonate
	Options     = action.Options
)

type Action = action.Action

type Settings struct {
	Name                  string
	OptionsAfterNarration bool
	Perspective           string
	Tense                 string
	Nudges                story.NudgesMode
	Events                story.EventsMode
	AuthorsNote           string
	Presets               settings.ModePresetBundle
}

type Request string

const (
	RequestAction            Request = "Action"
	RequestRetry             Request = "Retry"
	RequestRetrigger         Request = "Retrigger"
	RequestTriggerEvent      Request = "TriggerEvent"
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
	ReasonBusy         Reason = "busy"
	ReasonLastChanged  Reason = "last-changed"
	ReasonConflict     Reason = "conflict"
	ReasonStaleGame    Reason = "stale-game"
	ReasonNoGame       Reason = "no-game"
	ReasonNoMessage    Reason = "no-message"
	ReasonInvalid      Reason = "invalid"
	ReasonStorageLimit Reason = "storage-limit"
	ReasonFailed       Reason = "failed"
)

type Refusal struct {
	Status        int
	Reason        Reason
	Lines         []string
	CardConflicts []CardFieldConflict
}

type PlayerFieldEdit struct {
	Field             story.CardField
	PartnerKind       story.CardTargetKind
	PartnerID         ident.CharacterID
	StartingText      string
	StartingWorldText *string
	NewText           string
}

type PlayerCardEdit struct {
	TargetKind story.CardTargetKind
	TargetID   ident.CharacterID
	Fields     []PlayerFieldEdit
}

type PlayerFieldReset struct {
	TargetKind        story.CardTargetKind
	TargetID          ident.CharacterID
	Field             story.CardField
	PartnerKind       story.CardTargetKind
	PartnerID         ident.CharacterID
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
	PartnerID   ident.CharacterID
	CurrentText string
	WorldText   string
	LastEditor  story.CardFieldEditor
}

// A refusal leaves Revision unchanged (R42, R43).
type Reply struct {
	Revision Revision
	Refusal  *Refusal
}

const (
	WordsAction            = "the Action was not sent"
	WordsRetry             = "the Retry was not started"
	WordsTriggerEvent      = "the event was not started"
	WordsDraftStart        = "the Draft was not started"
	WordsDraftShow         = "the Draft was not shown"
	WordsDraftUse          = "the Draft was not used"
	WordsChatRemove        = "the request was not removed"
	WordsEdit              = "the edit was not saved"
	WordsSaveSettings      = "the Game settings were not saved"
	WordsSavePlayerChanges = "your changes to the card were not saved"
	WordsResetPlayerField  = "the field was not reset to the World's text"
	WordsUndoCardChange    = "the Card change was not updated"
	WordsChangeRoom        = "the Room was not changed"
	WordsReset             = "the Game was not reset"
	StopNotDone            = "The Generation was not stopped."
	BusyLead               = "The Game is busy, so "
	BusyWait               = "Still thinking..."
	LastChangedLead        = "The last Message changed, so "
	LastChangedWhy         = "The page showed a Message that is no longer the last one."
	NoMessageTail          = ": The request names no Message."
	StaleLead              = "The Game is gone, so "
	StaleWhy               = "The request named a Game that does not exist."
	NoActiveGame           = "No active game"
	DraftRequestEmpty      = "The Draft was not started: The request is empty."
	DraftNoRequest         = "The Draft was not started: The chat has no request yet."
	DraftNotShown          = "The Draft was not shown: Draft not found."
	DraftNotUsed           = "The Draft was not used: Draft not found."
	DraftOldRequest        = "The Draft was not shown: Only a Draft of the last request can be shown."
	DraftAlreadySwipe      = "The Draft was not used: The Draft is already a Swipe of the Message."
	ChatRemoveNotFound     = "The request was not removed: Request not found."
	DeleteActiveLead       = `The Game "`
	DeleteActiveTail       = `" was not deleted: Cannot delete the active game.`
	DefaultAutoplayRun     = 10
)

// Check order follows R25: form, missing ID, run budget, Game (R31), busy state (R25, R26),
// last Message (R25a), then request-specific checks.
type Engine interface {
	// Accepted while a tail runs; refused while a Job holds Send or a run holds the Game.
	Send(ctx context.Context, game GameRef, action Action) Reply
	Retry(ctx context.Context, game GameRef, last MessageID) Reply
	Retrigger(ctx context.Context, game GameRef, last MessageID) Reply
	TriggerEvent(ctx context.Context, game GameRef, last MessageID, trigger ident.TriggerKey) Reply
	Rewrite(ctx context.Context, game GameRef, last MessageID, request string) Reply
	AnotherDraft(ctx context.Context, game GameRef, last MessageID) Reply
	// Refused for a Draft of an earlier request (R20b).
	DraftShow(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// On a typed Input, starts a Job only for due write-ahead; on other Messages, starts at Quantify (R21, G35).
	DraftUse(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// Truncates the active Swipe's chat from request onward (Clear chat passes the first request) without changing Swipes (R21b).
	RemoveChatRequest(ctx context.Context, game GameRef, last MessageID, request RequestID) Reply
	Edit(ctx context.Context, game GameRef, message MessageID, text string) Reply
	Delete(ctx context.Context, game GameRef, last MessageID) Reply
	SwitchSwipe(ctx context.Context, game GameRef, last MessageID, swipe int) Reply
	ChangeRoom(ctx context.Context, game GameRef, last MessageID, choice rules.RoomChoice) Reply
	// Accepted while a tail runs (R26).
	SaveGameSettings(ctx context.Context, game GameID, displayName string, chosen story.GameSettings) Reply
	SavePlayerChanges(ctx context.Context, game GameRef, edit PlayerCardEdit) Reply
	ResetPlayerField(ctx context.Context, game GameRef, reset PlayerFieldReset) Reply
	SetCardChangeUndone(ctx context.Context, game GameRef, undo CardChangeUndo) Reply
	// nil cycles defaults to DefaultAutoplayRun; a budget outside 1..100 answers 400 before the busy check (R23).
	StartAutoplay(ctx context.Context, game GameRef, cycles *int) Reply
	// Never refused as busy; ends every Job and run on the target Game immediately (R27, R27a, R29).
	Stop(ctx context.Context, game GameRef) Reply
	// Sets the stored initial Game only when the reset Game was initial or none was set (R30).
	Reset(ctx context.Context, game GameRef) (Reply, GameID)
	HoldGameCreate(create func() (GameID, error)) (GameID, error)
	// Updates the stored initial Game pointer without stopping running Jobs (R23c, R30).
	SwitchGame(ctx context.Context, game GameID) Reply
	// Refused if game is open in requester; otherwise stops its Job or run and deletes it (R23c, R26, R30).
	RemoveGame(ctx context.Context, requester GameRef, game GameID) Reply

	// With no Game it is Ready.
	Status(ctx context.Context, game GameID) Status
	Failure(ctx context.Context, game GameID) (FailureLine, bool)
	Pending(ctx context.Context, game GameID) (string, bool)
	Snapshot(ctx context.Context, game GameID) GameSnapshot
	Close()
}

type StatusState string

const (
	StatusIdle     StatusState = "idle"
	StatusThinking StatusState = "thinking"
	StatusAutoplay StatusState = "autoplay"
	StatusFailed   StatusState = "failed"
)

type LastJobEnd string

const (
	LastJobEndNone    LastJobEnd = ""
	LastJobEndDone    LastJobEnd = "done"
	LastJobEndFailed  LastJobEnd = "failed"
	LastJobEndStopped LastJobEnd = "stopped"
)

const (
	LabelReady         = "Ready"
	LabelNarration     = "Generating narration…"
	LabelImpersonate   = "Writing an Impersonate Input…"
	LabelQuantifier    = "Quantifying…"
	LabelEvent         = "Generating event…"
	LabelOptions       = "Generating options…"
	LabelDraft         = "Writing a Draft…"
	LabelMemory        = "Writing the story memory…"
	AutoplayLeadFormat = "Autoplay: cycle %d/%d"
)

type Status struct {
	State      StatusState
	Label      string
	Step       Step
	LastJobEnd LastJobEnd
	// True while a Job (including tail) or run holds the Game, even between run Jobs (R32a).
	Busy bool
	// True from Job accept until Send frees (before tail steps finish), and throughout a run (R24).
	SendHeld bool
	// True while a Draft Job holds the Game, including during its story memory step.
	Draft bool
}

type Dock = story.Dock

// PendingAfterID is the highest MessageID in the story when the pending Job was accepted.
type GameSnapshot struct {
	Status         Status
	Failure        FailureLine
	HasFailure     bool
	Pending        string
	HasPending     bool
	PendingAfterID MessageID
}
