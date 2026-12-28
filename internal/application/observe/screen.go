package observe

// Step names matching the actions of models/screen/ScreenSync.tla and models/screen/Trace.tla.
// ActStart and shared field keys (FieldGames, FieldActive, FieldExists, FieldBusy, FieldGame,
// FieldInto, FieldRev) live in observe.go.
const (
	// ActCommitData: game (GameID or "" for global/unspecified), bumps (1 or 2).
	ActCommitData = "CommitData"
	// ActGameCreate: game (GameID), bumps (1 or 2).
	ActGameCreate = "GameCreate"
	// ActGameSwitch: game (GameID), bumps (1 or 2).
	ActGameSwitch = "GameSwitch"
	// ActGameSwitchSame: game (GameID). No-op switch to the already-active Game.
	ActGameSwitchSame = "GameSwitchSame"
	// ActGameDelete: game (GameID), bumps (1 or 2).
	ActGameDelete = "GameDelete"
	// ActGameReset: game (GameID), into (GameID), bumps (1 or 2).
	ActGameReset = "GameReset"
	// ActBusyStart: game (GameID), bumps (1 or 2), optional pending (bool).
	ActBusyStart = "BusyStart"
	// ActPendingClear: game (GameID), bumps (1 or 2).
	ActPendingClear = "PendingClear"
	// ActBusyEnd: game (GameID), bumps (1 or 2).
	ActBusyEnd = "BusyEnd"

	// ActBump: rev (new revision after Ledger.Bump).
	ActBump = "Bump"
	// ActChanges: rev (revision returned by GET /changes).
	ActChanges = "Changes"
	// ActScreenBegin: req (request id), rev (stamp revision read before active Game and data).
	ActScreenBegin = "ScreenBegin"
	// ActScreenSnapshot: req (request id), game (active GameID or ""), dataVer (state version),
	// busy (live busy flag), pending (live pending typed Input flag).
	ActScreenSnapshot = "ScreenSnapshot"
	// ActScreenRespond: req (request id), stamp (X-Revision revision), game (X-Game or ""),
	// dataVer (state version rendered), busy (snapshot busy flag), pending (snapshot pending flag).
	ActScreenRespond = "ScreenRespond"
	// ActScreenFail: req (request id or "" for pre-stamp 400), status (HTTP status), rev.
	ActScreenFail = "ScreenFail"
	// ActStaleRefused: game (named X-Chronicler-Game header), rev.
	ActStaleRefused = "StaleRefused"
	// ActWriteRejected: status (HTTP status), rev.
	ActWriteRejected = "WriteRejected"
	// ActPostStamp: rev (X-Revision revision on a POST answer), dialog (true for dialog save 2xx).
	ActPostStamp = "PostStamp"
)

// Field keys specific to Model 2 (models/screen/ScreenSync.tla).
const (
	FieldBumps   = "bumps"
	FieldDataVer = "dataVer"
	FieldReq     = "req"
	FieldStamp   = "stamp"
	FieldStatus  = "status"
	FieldDialog  = "dialog"
	FieldPending = "pending"
)
