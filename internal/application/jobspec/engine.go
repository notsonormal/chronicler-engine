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
	NamesGame RefKind = iota
	// Refused as stale; sent by a page that holds no Game.
	NamesNoGame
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
	AuthorsNote           string
	Presets               settings.ModePresetBundle
}

type Request string

const (
	RequestAction           Request = "Action"
	RequestRetry            Request = "Retry"
	RequestRetrigger        Request = "Retrigger"
	RequestRewrite          Request = "Rewrite"
	RequestAnotherDraft     Request = "AnotherDraft"
	RequestDraftShow        Request = "DraftShow"
	RequestDraftUse         Request = "DraftUse"
	RequestRewriteRemove    Request = "RewriteRemove"
	RequestEdit             Request = "Edit"
	RequestDelete           Request = "Delete"
	RequestSwipeSwitch      Request = "SwipeSwitch"
	RequestChangeRoom       Request = "ChangeRoom"
	RequestSaveGameSettings Request = "SaveGameSettings"
	RequestStartAutoplay    Request = "StartAutoplay"
	RequestStop             Request = "Stop"
	RequestReset            Request = "Reset"
)

type Reason string

const (
	ReasonBusy         Reason = "busy"
	ReasonLastChanged  Reason = "last-changed"
	ReasonStaleGame    Reason = "stale-game"
	ReasonNoGame       Reason = "no-game"
	ReasonNoMessage    Reason = "no-message"
	ReasonInvalid      Reason = "invalid"
	ReasonStorageLimit Reason = "storage-limit"
	ReasonFailed       Reason = "failed"
)

type Refusal struct {
	Status int
	Reason Reason
	Lines  []string
}

type Reply struct {
	Revision Revision
	Refusal  *Refusal
}

const (
	WordsAction        = "the Action was not sent"
	WordsRetry         = "the Retry was not started"
	WordsDraftStart    = "the Draft was not started"
	WordsDraftShow     = "the Draft was not shown"
	WordsDraftUse      = "the Draft was not used"
	WordsChatRemove    = "the request was not removed"
	WordsEdit          = "the edit was not saved"
	WordsSaveSettings  = "the Game settings were not saved"
	WordsChangeRoom    = "the Room was not changed"
	WordsReset         = "the Game was not reset"
	StopNotDone        = "The Generation was not stopped."
	BusyLead           = "The Game is busy, so "
	BusyWait           = "Still thinking..."
	LastChangedLead    = "The last Message changed, so "
	LastChangedWhy     = "The page showed a Message that is no longer the last one."
	NoMessageTail      = ": The request names no Message."
	StaleLead          = "The Game is gone, so "
	StaleWhy           = "The request named a Game that does not exist."
	NoActiveGame       = "No active game"
	DraftRequestEmpty  = "The Draft was not started: The request is empty."
	DraftNoRequest     = "The Draft was not started: The chat has no request yet."
	DraftNotShown      = "The Draft was not shown: Draft not found."
	DraftNotUsed       = "The Draft was not used: Draft not found."
	DraftOldRequest    = "The Draft was not shown: Only a Draft of the last request can be shown."
	DraftAlreadySwipe  = "The Draft was not used: The Draft is already a Swipe of the Message."
	ChatRemoveNotFound = "The request was not removed: Request not found."
	DeleteActiveLead   = `The Game "`
	DeleteActiveTail   = `" was not deleted: Cannot delete the active game.`
	DefaultAutoplayRun = 10
)

type Engine interface {
	Send(ctx context.Context, game GameRef, action Action) Reply
	Retry(ctx context.Context, game GameRef, last MessageID) Reply
	Retrigger(ctx context.Context, game GameRef, last MessageID) Reply
	Rewrite(ctx context.Context, game GameRef, last MessageID, request string) Reply
	AnotherDraft(ctx context.Context, game GameRef, last MessageID) Reply
	DraftShow(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	DraftUse(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	RemoveChatRequest(ctx context.Context, game GameRef, last MessageID, request RequestID) Reply
	Edit(ctx context.Context, game GameRef, message MessageID, text string) Reply
	Delete(ctx context.Context, game GameRef, last MessageID) Reply
	SwitchSwipe(ctx context.Context, game GameRef, last MessageID, swipe int) Reply
	ChangeRoom(ctx context.Context, game GameRef, last MessageID, choice rules.RoomChoice) Reply
	SaveGameSettings(ctx context.Context, game GameID, displayName string, chosen story.GameSettings) Reply
	// A nil cycles uses DefaultAutoplayRun.
	StartAutoplay(ctx context.Context, game GameRef, cycles *int) Reply
	Stop(ctx context.Context, game GameRef) Reply
	Reset(ctx context.Context, game GameRef) (Reply, GameID)
	HoldGameCreate(create func() (GameID, error)) (GameID, error)
	SwitchGame(ctx context.Context, game GameID) Reply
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
	State StatusState
	Label string
	Step  Step
	// True while a Job or run holds the Game, including during tails and between Autoplay Jobs.
	Busy bool
	// True from Job accept until Send frees, and throughout an Autoplay run.
	SendHeld bool
	// True while a Draft Job holds the Game, including its story memory step.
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
