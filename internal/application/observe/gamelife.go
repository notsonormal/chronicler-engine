package observe

// Step names matching the actions of models/game_life/GameLife.tla and models/game_life/Trace.tla.
// ActStart and shared field keys (FieldGames, FieldActive, FieldExists, FieldBusy, FieldGame,
// FieldInto, FieldRev) live in observe.go.
const (
	// ActCreate: game (GameID), rev.
	ActCreate = "Create"
	// ActSwitch: game (GameID), rev.
	ActSwitch = "Switch"
	// ActSwitchSame: game (GameID), rev.
	ActSwitchSame = "SwitchSame"
	// ActDelete: game (GameID), rev.
	ActDelete = "Delete"
	// ActDeleteActiveRefused: game (GameID), rev.
	ActDeleteActiveRefused = "DeleteActiveRefused"
	// ActDeleteUnknown: game (GameID), rev.
	ActDeleteUnknown = "DeleteUnknown"
	// ActReset: game (old GameID), into (new GameID), rev.
	ActReset = "Reset"
	// ActJobStart: game (GameID), rev.
	ActJobStart = "JobStart"
	// ActJobReleaseSend: game (GameID), rev.
	ActJobReleaseSend = "JobReleaseSend"
	// ActJobCommit: game (GameID), rev.
	ActJobCommit = "JobCommit"
	// ActDropLate: game (GameID), rev.
	ActDropLate = "DropLate"
	// ActSaveSettings: game (GameID), rev.
	ActSaveSettings = "SaveSettings"
	// ActSaveSettingsRefused: game (GameID), rev.
	ActSaveSettingsRefused = "SaveSettingsRefused"
	// ActStop: game (GameID), rev.
	ActStop = "Stop"
)

// Field keys specific to Model 3 (models/game_life/GameLife.tla).
const (
	FieldSendHeld = "sendHeld"
)
