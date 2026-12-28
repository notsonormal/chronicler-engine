package jobspec

// The Observer is the hook of trace validation. A design reports to the `observe.Observer` of
// its Deps each model action that becomes visible, in the name of the action of the model
// (models/d1/JobBusy.tla) and with the parameters below. TLC then checks that the model allows
// the run in the log (models/d1/Trace.tla).
//
// # Rules of reporting
//
//   - One step for each model action, in the order of the run. A request that the model has no
//     action for (an accepted edit of an earlier or non-Narration Message, a show of a Draft, a
//     Room change, a create of a Game) reports nothing. A trace test does not make it.
//   - A step is reported while the design holds the lock of its Game, at the moment its change
//     becomes visible to the queries of Engine: after the Store committed the write of the step,
//     and before the lock is let go. A step that reads or moves the active Game (every request
//     with a GameRef, SwitchGame, ResetGame, RemoveGame) is also reported under the lock that
//     orders the active Game. So the order of the lines is the order of the run.
//   - A step that changes nothing but is a model action (Refused, StaleRefused, StopFails,
//     LateAnswer) is reported too.
//   - A Game is named by its GameID, a Job by a JobID. The design makes a JobID for each
//     accepted Job; it is any string that no other Job of the same Engine has. The model numbers
//     the Jobs itself by the order of the accepts in the log.
//   - A value is a JSON string, boolean or number. A parameter that this file lists is always
//     present, except where it says "when".
//
// # The harness lines
//
// The harness of the judge reports three steps of the page, not the engine: Start (the first
// line, with two Games), Typing and PageLoad. A page names the Game that it last loaded, and no
// Game (NamesNoGame) after its own reset. The harness writes Typing before a typed, `/guide`,
// `/impersonate` or `/options` Action, and writes none before a Continue.

// The names of the steps. Each is a model action of JobBusy.tla.
const (
	// ActStart (harness): games, a list of two GameIDs; active, one of them; toggles, a list of
	// two booleans, the OptionsAfterNarration of each Game.
	ActStart = "Start"
	// ActTyping (harness): game. The player typed text in the Action box of the page.
	ActTyping = "Typing"
	// ActPageLoad (harness): none. The page loads the active Game.
	ActPageLoad = "PageLoad"

	// ActStaleRefused: game, the Game that the request named, empty for a header with no Game.
	// A request was refused with 409 "The active Game changed" (R31).
	ActStaleRefused = "StaleRefused"
	// ActRefused: game, request (a Request). A request was refused as busy with 409 (R25). A
	// RequestAction or RequestSaveGameSettings is refused only while Send is held (R26), any other
	// request while the Game is busy. A refusal of another kind (400, R25a) writes nothing and is
	// not a model action: it reports nothing.
	ActRefused = "Refused"
	// ActSendAccept: game, kind (the kind of the Action), job, writeAhead. An Action started a Job (R1,
	// R3). writeAhead says that the Job runs a write ahead after its Steps when it ends with no
	// failure line (R4, R12). A Continue is a Job with no Input (R5).
	ActSendAccept = "SendAccept"
	// ActAccept500: game. An accept failed because a record could not be read: no Job, the
	// failure line is the missing-data line, the box keeps its text (R37, last paragraph).
	ActAccept500 = "Accept500"
	// ActRetryAccept: game, job, writeAhead (R14). A Retry of the last Message started a Job.
	ActRetryAccept = "RetryAccept"
	// ActRetriggerAccept: game, job, writeAhead (R17).
	ActRetriggerAccept = "RetriggerAccept"
	// ActDraftAccept: game, job, again. A Rewrite request (again false) or Another Draft (again
	// true) started a Draft Job (R20). Its Steps are Write only.
	ActDraftAccept = "DraftAccept"
	// ActUseAccept: game, and when the last Message is not a typed Input or a write ahead may run:
	// job, writeAhead. The use of a Draft made a Swipe at once (R21, G35). On a typed Input it
	// starts no generation, keeps the failure line, and has a Job only when its write ahead may
	// run.
	ActUseAccept = "UseAccept"
	// ActUseAcceptFails: game, kind, one of FailRoom, FailMissing or FailInternal. The use of a
	// Draft failed before its save: no Swipe, the Draft unused, a failure line (R21).
	ActUseAcceptFails = "UseAcceptFails"
	// ActSwipeSwitch: game, swipe, offersRetrigger. A swipe switch (R19, R35). swipe is the
	// 1-based number of the Swipe that became active. offersRetrigger is true when the story log
	// offers Retrigger on the Message after the switch (HasEvent).
	ActSwipeSwitch = "SwipeSwitch"
	// ActRemoveLastMessage: game, offersRetrigger, as for ActSwipeSwitch, for the Message that
	// is last after the delete (R5a, R21a, R35).
	ActRemoveLastMessage = "RemoveLastMessage"
	// ActEditClearDock: game. An Edit of the last Narration or event Narration cleared the offered
	// Options while leaving any Options failure and the failure line alone.
	ActEditClearDock = "EditClearDock"
	// ActSaveGameSettings: game, toggle, the OptionsAfterNarration that was saved (R26).
	ActSaveGameSettings = "SaveGameSettings"
	// ActStartRun: game, budget (R23). The Game is held by a run from now.
	ActStartRun = "StartRun"
	// ActStop: game, the active Game (R27). Every Job and the run of the Game end at once.
	// A Job that a Stop ended reports ActLateAnswer once when its model call returns.
	ActStop = "Stop"
	// ActStopFails: game. A Stop that could not read the dock answered 500 (R27a).
	ActStopFails = "StopFails"
	// ActSwitchGame: game, the Game that became the active Game (R23c).
	ActSwitchGame = "SwitchGame"
	// ActResetGame: game, the Game that was reset; into, the GameID of the new Game, which is the
	// active Game (R29, R30). The Jobs and the run of the old Game end, as for a Stop.
	ActResetGame = "ResetGame"
	// ActRemoveGame: game, the Game that was deleted (R30). Its Jobs and its run end.
	ActRemoveGame = "RemoveGame"

	// ActWriteOk: job. The Write Step answered and its text is saved: the Input and the
	// Narration of a typed Action, the Narration of a Continue, the Input of an Impersonate
	// Job, the new Swipe of a Retry, or the Draft of a Draft Job (the Job then ends) (R4, R5).
	ActWriteOk = "WriteOk"
	// ActWriteFails: job, kind, lineSaved. The Write Step failed, or the engine panicked in it,
	// with kind one of FailCall, FailEmpty, FailRoom, FailSave, FailMissing or FailInternal
	// (R8, R40). Nothing of the Job is stored. The Job ends.
	ActWriteFails = "WriteFails"
	// ActQuantifyOk: job, fires, degraded, checkFailed. The Quantifier Step saved its reading.
	// fires: a Trigger fired and the Step Event follows. degraded: the Quantifier failed or was
	// unusable and the prior set stays (R10). checkFailed: the Objective check of the Step
	// failed, so it marked no Objective done.
	ActQuantifyOk = "QuantifyOk"
	// ActQuantifyFails: job, kind, lineSaved. The state update contradicts the World
	// (FailContradiction) or a read fails (FailMissing) after the text save (R9). The text stays.
	// The tail still runs.
	ActQuantifyFails = "QuantifyFails"
	// ActEventOk: job. The event Narration is saved as a new Message, or as a new Swipe when a
	// Retry redoes an event Narration (R4, R14, R17).
	ActEventOk = "EventOk"
	// ActEventFails: job, lineSaved. The event call or its save failed: the Narration stays, no
	// Message is added (R11).
	ActEventFails = "EventFails"
	// ActOptionsDone: job, ok, lineSaved. The Options Step ended. ok is false for a failure or
	// a missing Options Agent. It is reported when the call ends, also when the dock drops the
	// answer as late (R19a).
	ActOptionsDone = "OptionsDone"
	// ActOptionsMissing: job, lineSaved. An `/options` Job could not read the settings (R18).
	ActOptionsMissing = "OptionsMissing"
	// ActWriteAheadDone: job, ok, lineSaved. The write ahead ended; ok is false when the story
	// memory writer failed on both tries (R39). It writes no failure line.
	ActWriteAheadDone = "WriteAheadDone"
	// ActPanic: job, lineSaved. The engine panicked in the Step Quantify, Event, Options or
	// WriteAhead (R40). A panic in the Step Write is ActWriteFails with FailInternal.
	ActPanic = "Panic"
	// ActLateAnswer: job. A Job that a Stop, a reset or a delete ended is done with the model:
	// its answer came late, or its call was cancelled. It changed nothing (R29). Reported once
	// for each ended Job.
	ActLateAnswer = "LateAnswer"

	// ActRunNext: game, job, writeAhead. The run accepted its next Job: a Continue, the first
	// offered Option as an Action, or an Impersonate (R23).
	ActRunNext = "RunNext"
	// ActRunAcceptFails: game. The accept of the run could not read a record: the run ends with
	// the missing-data line (R23a).
	ActRunAcceptFails = "RunAcceptFails"
	// ActRunRelease: game. The Budget is spent and the run let go of the Game (R23).
	ActRunRelease = "RunRelease"
)

// The keys of the fields of a step.
const (
	FieldGame            = "game"
	FieldJob             = "job"
	FieldKind            = "kind"
	FieldRequest         = "request"
	FieldWriteAhead      = "writeAhead"
	FieldAgain           = "again"
	FieldFires           = "fires"
	FieldDegraded        = "degraded"
	FieldCheckFailed     = "checkFailed"
	FieldOK              = "ok"
	FieldOffersRetrigger = "offersRetrigger"
	// FieldSwipe is the 1-based number of the active Swipe after a swipe switch.
	FieldSwipe  = "swipe"
	FieldToggle = "toggle"
	FieldBudget = "budget"
	FieldInto   = "into"
	// FieldLineSaved is false when the step ended a Job with a failure and the failure line
	// could not be saved (R38). It is true, or missing, otherwise.
	FieldLineSaved = "lineSaved"
	// The fields of the harness line ActStart.
	FieldGames   = "games"
	FieldActive  = "active"
	FieldToggles = "toggles"
)
