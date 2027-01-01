package server

import (
	"net/http"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type RouteScope string

const (
	ScopeGameBound RouteScope = "GameBound"
	ScopeGlobal    RouteScope = "Global"
)

type RouteInfo struct {
	Method  string
	Pattern string
	Scope   RouteScope
	Reason  string
	Words   httpkit.Words
}

type routeEntry struct {
	RouteInfo
	staticOnly    bool
	dialog        bool
	gameHandler   func(w http.ResponseWriter, r *http.Request, game ident.GameID)
	globalHandler http.Handler
}

func (r RouteInfo) alternateMethod() (string, bool) {
	if r.Words.Noun == "" {
		return "", false
	}
	if r.Method == http.MethodGet {
		return http.MethodPost, true
	}
	return http.MethodGet, true
}

func Routes(demoMode bool) []RouteInfo {
	table := (&server{Deps: Deps{DemoMode: demoMode}, assets: newAssetServer(nil, nil, nil)}).routeTable()
	routes := make([]RouteInfo, 0, len(table))
	for _, entry := range table {
		routes = append(routes, entry.RouteInfo)
	}
	return routes
}

var (
	actionWords            = httpkit.Words{Noun: "Action", Predicate: "was not sent"}
	autoplayWords          = httpkit.Words{Noun: "Autoplay run", Predicate: "did not start"}
	retryWords             = httpkit.Words{Noun: "Retry", Predicate: "was not started"}
	retriggerWords         = httpkit.Words{Noun: "Retrigger", Predicate: "was not started"}
	triggerEventWords      = httpkit.Words{Noun: "event", Predicate: "was not started"}
	roomWords              = httpkit.Words{Noun: "Room", Predicate: "was not changed"}
	switchSwipeWords       = httpkit.Words{Noun: "swipe", Predicate: "was not switched"}
	editWords              = httpkit.Words{Noun: "edit", Predicate: "was not saved"}
	deleteWords            = httpkit.Words{Noun: "Message", Predicate: "was not deleted"}
	rewriteWords           = httpkit.Words{Noun: "Draft", Predicate: "was not started"}
	showDraftWords         = httpkit.Words{Noun: "Draft", Predicate: "was not shown"}
	useDraftWords          = httpkit.Words{Noun: "Draft", Predicate: "was not used"}
	chatRemoveWords        = httpkit.Words{Noun: "request", Predicate: "was not removed"}
	stopWords              = httpkit.Words{Noun: "Generation", Predicate: "was not stopped"}
	busyWords              = httpkit.Words{Noun: "busy state", Predicate: "was not read"}
	debugStateWords        = httpkit.Words{Noun: "debug state", Predicate: "was not read"}
	gameWords              = httpkit.Words{Noun: "Game", Predicate: "was not started"}
	switchGameWords        = httpkit.Words{Noun: "Game", Predicate: "was not switched"}
	deleteGameWords        = httpkit.Words{Noun: "Game", Predicate: "was not deleted"}
	resetGameWords         = httpkit.Words{Noun: "Game", Predicate: "was not reset"}
	saveGameSettingsWords  = httpkit.Words{Noun: "Game settings", Predicate: "were not saved"}
	exportGameWords        = httpkit.Words{Noun: "Game", Predicate: "was not exported"}
	importGameWords        = httpkit.Words{Noun: "Game", Predicate: "was not imported"}
	savePlayerChangesWords = httpkit.Words{Noun: "card changes", Predicate: "were not saved"}
	resetPlayerFieldWords  = httpkit.Words{Noun: "field", Predicate: "was not reset to the World's text"}
	undoCardChangeWords    = httpkit.Words{Noun: "story card change", Predicate: "was not updated"}
	formWords              = httpkit.Words{Noun: "form", Predicate: "was not opened"}
	addConnWords           = httpkit.Words{Noun: "Connection", Predicate: "was not saved"}
	editConnWords          = httpkit.Words{Noun: "Connection", Predicate: "was not saved"}
	testConnWords          = httpkit.Words{Noun: "Connection", Predicate: "was not tested"}
	deleteConnWords        = httpkit.Words{Noun: "Connection", Predicate: "was not deleted"}
	setNarratorWords       = httpkit.Words{Noun: "Narrator", Predicate: "was not changed"}
	setQuantifierWords     = httpkit.Words{Noun: "Quantifier", Predicate: "was not changed"}
	setObjectiveCheckWords = httpkit.Words{Noun: "Objective check", Predicate: "was not changed"}
	textCheckWords         = httpkit.Words{Noun: "text-check setting", Predicate: "was not saved"}
	promptStorageWords     = httpkit.Words{Noun: "prompt-storage setting", Predicate: "was not saved"}
	purgePromptsWords      = httpkit.Words{Noun: "stored prompts", Predicate: "were not deleted"}
	savePresetWords        = httpkit.Words{Noun: "preset", Predicate: "was not saved"}
	deletePresetWords      = httpkit.Words{Noun: "preset", Predicate: "was not deleted"}
	duplicatePresetWords   = httpkit.Words{Noun: "preset", Predicate: "was not duplicated"}
	modeDefaultPresetWords = httpkit.Words{Noun: "preset", Predicate: "was not made Mode default"}
	createScenarioWords    = httpkit.Words{Noun: "starting scenario", Predicate: "was not added"}
	saveScenarioWords      = httpkit.Words{Noun: "starting scenario", Predicate: "was not saved"}
	deleteScenarioWords    = httpkit.Words{Noun: "starting scenario", Predicate: "was not deleted"}
	createRoomWords        = httpkit.Words{Noun: "Room", Predicate: "was not added"}
	saveRoomWords          = httpkit.Words{Noun: "Room", Predicate: "was not saved"}
	deleteRoomWords        = httpkit.Words{Noun: "Room", Predicate: "was not deleted"}
	createRegionWords      = httpkit.Words{Noun: "Region", Predicate: "was not added"}
	saveRegionWords        = httpkit.Words{Noun: "Region", Predicate: "was not saved"}
	deleteRegionWords      = httpkit.Words{Noun: "Region", Predicate: "was not deleted"}
	createLoreWords        = httpkit.Words{Noun: "Lore entry", Predicate: "was not added"}
	saveLoreWords          = httpkit.Words{Noun: "Lore entry", Predicate: "was not saved"}
	deleteLoreWords        = httpkit.Words{Noun: "Lore entry", Predicate: "was not deleted"}
	restoreWords           = httpkit.Words{Noun: "version", Predicate: "was not restored"}
	createWorldWords       = httpkit.Words{Noun: "World", Predicate: "was not created"}
	saveWorldWords         = httpkit.Words{Noun: "World", Predicate: "was not saved"}
	deleteWorldWords       = httpkit.Words{Noun: "World", Predicate: "was not deleted"}
	exportWorldWords       = httpkit.Words{Noun: "World", Predicate: "was not exported"}
	importWorldWords       = httpkit.Words{Noun: "World", Predicate: "was not imported"}
	createEventWords       = httpkit.Words{Noun: "Event", Predicate: "was not created"}
	createNudgeWords       = httpkit.Words{Noun: "Nudge", Predicate: "was not created"}
	saveEventWords         = httpkit.Words{Noun: "Event or Nudge", Predicate: "was not saved"}
	deleteEventWords       = httpkit.Words{Noun: "Event or Nudge", Predicate: "was not deleted"}
	moveEventWords         = httpkit.Words{Noun: "Event or Nudge", Predicate: "was not moved"}
	createObjectiveWords   = httpkit.Words{Noun: "Objective", Predicate: "was not added"}
	saveObjectiveWords     = httpkit.Words{Noun: "Objective", Predicate: "was not saved"}
	deleteObjectiveWords   = httpkit.Words{Noun: "Objective", Predicate: "was not deleted"}
	redoWorldWords         = httpkit.Words{Noun: "last change", Predicate: "was not made again"}
	tryWorldWords          = httpkit.Words{Noun: "run", Predicate: "was not played"}
	undoWorldWords         = httpkit.Words{Noun: "last change", Predicate: "was not undone"}
	createCharacterWords   = httpkit.Words{Noun: "Character", Predicate: "was not created"}
	saveCharacterWords     = httpkit.Words{Noun: "Character", Predicate: "was not saved"}
	deleteCharacterWords   = httpkit.Words{Noun: "Character", Predicate: "was not deleted"}
	copyCharacterWords     = httpkit.Words{Noun: "Character", Predicate: "was not copied"}
	createPersonaWords     = httpkit.Words{Noun: "Persona", Predicate: "was not created"}
	savePersonaWords       = httpkit.Words{Noun: "Persona", Predicate: "was not saved"}
	deletePersonaWords     = httpkit.Words{Noun: "Persona", Predicate: "was not deleted"}
	copyPersonaWords       = httpkit.Words{Noun: "Persona", Predicate: "was not copied"}
)

func (s *server) routeTable() []routeEntry {
	gameRoute := func(method, pattern string, words httpkit.Words, h func(http.ResponseWriter, *http.Request, ident.GameID)) routeEntry {
		return routeEntry{
			RouteInfo:   RouteInfo{Method: method, Pattern: pattern, Scope: ScopeGameBound, Words: words},
			gameHandler: h,
		}
	}
	globalFunc := func(method, pattern, reason string, h http.HandlerFunc, words ...httpkit.Words) routeEntry {
		var w httpkit.Words
		if len(words) > 0 {
			w = words[0]
		}
		return routeEntry{
			RouteInfo:     RouteInfo{Method: method, Pattern: pattern, Scope: ScopeGlobal, Reason: reason, Words: w},
			globalHandler: h,
		}
	}
	dialogFunc := func(method, pattern, reason string, h http.HandlerFunc, words httpkit.Words) routeEntry {
		entry := globalFunc(method, pattern, reason, h, words)
		entry.dialog = true
		return entry
	}

	routes := append([]routeEntry{}, s.assets.routes()...)
	routes = append(routes,
		globalFunc("GET", "/images/{hash}", "serves content-addressed uploaded portrait images regardless of active Game", s.image),

		gameRoute("POST", "/action", actionWords, s.action),
		gameRoute("POST", "/action/check", actionWords, s.actionCheck),
		gameRoute("POST", "/autoplay", autoplayWords, s.autoplay),
		gameRoute("POST", "/swipe/new", retryWords, s.retry),
		gameRoute("POST", "/retrigger", retriggerWords, s.retrigger),
		gameRoute("POST", "/events/trigger", triggerEventWords, s.triggerEvent),
		gameRoute("POST", "/message/{id}/swipe/{index}", switchSwipeWords, s.switchSwipe),
		gameRoute("POST", "/message/{id}/room", roomWords, s.setRoom),
		gameRoute("POST", "/history/delete", deleteWords, s.deleteHistory),
		gameRoute("POST", "/history/{id}", editWords, s.editHistory),
		gameRoute("POST", "/rewrite", rewriteWords, s.rewrite),
		gameRoute("POST", "/rewrite/new-draft", rewriteWords, s.newDraft),
		gameRoute("POST", "/rewrite/show", showDraftWords, s.showDraft),
		gameRoute("POST", "/rewrite/use", useDraftWords, s.useDraft),
		gameRoute("POST", "/rewrite/remove", chatRemoveWords, s.removeRequest),
		gameRoute("POST", "/reset", resetGameWords, s.resetGame),
		gameRoute("POST", "/status/reset-busy", stopWords, s.reset),
		gameRoute("GET", "/fragment/message/{id}/room", formWords, s.roomForm),
		gameRoute("GET", "/fragment/game/characters/{id}/view", formWords, s.gameCharacterPreview),
		gameRoute("GET", "/fragment/game/persona", formWords, s.gamePersonaForm),
		gameRoute("GET", "/fragment/game/characters/{id}", formWords, s.gameCharacterForm),
		gameRoute("POST", "/game/characters/save", savePlayerChangesWords, s.saveGameCharacterChanges),
		gameRoute("POST", "/game/characters/reset", resetPlayerFieldWords, s.resetGameCharacterField),
		gameRoute("POST", "/game/characters/card-change", undoCardChangeWords, s.setGameCardChangeUndone),

		dialogFunc("POST", "/games", "creates a new Game and works with or without an active Game", s.createGame, gameWords),
		dialogFunc("POST", "/games/import", "imports a Game file zip as a new Game with or without an active Game", s.importGame, importGameWords),
		globalFunc("POST", "/games/{id}/switch", "sets the stored initial Game pointer and responds with X-Game for the requesting tab", s.switchGame, switchGameWords),
		globalFunc("POST", "/games/{id}/delete", "deletes a Game by id unless it is open in the requesting tab", s.deleteGame, deleteGameWords),
		globalFunc("POST", "/games/{id}/settings", "saves Game settings for any saved Game including non-active ones", s.saveGameSettings, saveGameSettingsWords),
		globalFunc("GET", "/games/{id}/export", "exports a Game, its story, state, presets, Persona, World, and images as a zip Game file", s.exportGame, exportGameWords),
		globalFunc("GET", "/fragment/games/new", "opens the New Game dialog and works with or without an active Game", s.newGameForm, formWords),
		globalFunc("GET", "/fragment/games/import", "opens the Import Game dialog with or without an active Game", s.importGameForm, formWords),
		globalFunc("GET", "/fragment/games/{id}/settings", "opens the Game settings dialog for any saved Game", s.gameSettingsForm, formWords),
		globalFunc("GET", "/fragment/connections/new", "opens the Add Connection dialog without an active Game", s.newConnectionForm, formWords),
		globalFunc("GET", "/fragment/connections/{id}/edit", "opens the Edit Connection dialog for an engine-wide Connection", s.editConnectionForm, formWords),
		globalFunc("POST", "/connections/add", "creates an engine-wide Connection", s.addConnection, addConnWords),
		globalFunc("POST", "/connections/{id}/edit", "updates an engine-wide Connection", s.editConnection, editConnWords),
		globalFunc("POST", "/connections/test", "tests unsaved Connection form inputs without saving", s.testFormConnection, testConnWords),
		globalFunc("POST", "/connections/{id}/test", "tests a saved Connection without recording an LLM message", s.testSavedConnection, testConnWords),
		globalFunc("POST", "/connections/{id}/delete", "deletes an unused engine-wide Connection", s.deleteConnection, deleteConnWords),
		globalFunc("POST", "/connections/set-narrator", "assigns the engine-wide Narration Connection slot", s.setNarrator, setNarratorWords),
		globalFunc("POST", "/connections/set-quantifier", "assigns the engine-wide Quantifier Connection slot", s.setQuantifier, setQuantifierWords),
		globalFunc("POST", "/connections/set-objective-check", "assigns or empties the engine-wide Objective check Connection slot", s.setObjectiveCheck, setObjectiveCheckWords),
		globalFunc("POST", "/settings/text-check", "updates the engine-wide Text Check mode", s.saveTextCheck, textCheckWords),
		globalFunc("GET", "/fragment/settings/prompt-storage/enable", "opens the Stop storing prompts confirmation dialog", s.enablePromptStorageForm, formWords),
		globalFunc("GET", "/fragment/settings/prompt-storage/purge", "opens the Delete stored prompts confirmation dialog", s.purgePromptStorageForm, formWords),
		globalFunc("POST", "/settings/prompt-storage", "updates the engine-wide Stop storing prompts setting", s.savePromptStorage, promptStorageWords),
		globalFunc("POST", "/settings/prompt-storage/purge", "deletes stored prompts and replies from existing LLM messages", s.purgeStoredPrompts, purgePromptsWords),
		globalFunc("GET", "/fragment/prompt-presets/new", "opens the Add Prompt Preset dialog for an engine-wide preset", s.newPresetForm, formWords),
		globalFunc("GET", "/fragment/prompt-presets/{id}/edit", "opens the Edit Prompt Preset dialog for an engine-wide custom preset", s.editPresetForm, formWords),
		globalFunc("GET", "/fragment/prompt-presets/{id}/view", "opens the read-only View Prompt Preset dialog for an engine-wide preset", s.viewPresetForm, formWords),
		globalFunc("POST", "/prompt-presets", "creates an engine-wide custom prompt preset", s.createPreset, savePresetWords),
		globalFunc("POST", "/prompt-presets/{id}", "updates an engine-wide custom prompt preset", s.updatePreset, savePresetWords),
		globalFunc("POST", "/prompt-presets/{id}/mode-default", "assigns an engine-wide prompt preset as a Mode default", s.setPresetModeDefault, modeDefaultPresetWords),
		globalFunc("POST", "/prompt-presets/{id}/delete", "deletes an unused engine-wide custom prompt preset", s.deletePreset, deletePresetWords),
		globalFunc("POST", "/prompt-presets/{id}/duplicate", "duplicates an engine-wide prompt preset", s.duplicatePreset, duplicatePresetWords),
		globalFunc("POST", "/quick-setup", "makes a playable World from the Quick setup form", s.quickSetup, createWorldWords),
		globalFunc("GET", "/fragment/worlds/import", "opens the Import World dialog without an active Game", s.importWorldForm, formWords),
		globalFunc("GET", "/worlds/{key}/export", "exports a World, its Characters, its World Personas, and its images as a zip World file", s.exportWorld, exportWorldWords),
		globalFunc("POST", "/worlds/import", "imports a World file zip independent of the active Game", s.importWorld, importWorldWords),
		globalFunc("POST", "/worlds/{key}/delete", "deletes an unused World template independent of the active Game", s.deleteWorld, deleteWorldWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/events/new", "opens the + Event dialog independent of the active Game", s.newTriggerDialog(world.TriggerEvent), formWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/nudges/new", "opens the + Nudge dialog independent of the active Game", s.newTriggerDialog(world.TriggerNudge), formWords),
		globalFunc("POST", "/worlds/{world_key}/events", "adds an Event to a World independent of the active Game", s.addPart(world.PartTrigger, createEventWords, s.addEvent), createEventWords),
		globalFunc("POST", "/worlds/{world_key}/nudges", "adds a Nudge to a World independent of the active Game", s.addPart(world.PartTrigger, createNudgeWords, s.addNudge), createNudgeWords),
		globalFunc("POST", "/worlds/{world_key}/events/{key}", "saves the posted fields of an Event or a Nudge independent of the active Game", s.editPart(saveEventWords, s.saveTrigger), saveEventWords),
		globalFunc("POST", "/worlds/{world_key}/events/{key}/delete", "deletes an Event or a Nudge independent of the active Game", s.deletePart(deleteEventWords, triggerName, s.removeTrigger), deleteEventWords),
		globalFunc("POST", "/worlds/{world_key}/events/{key}/move", "moves an Event or a Nudge up or down in the order of the World", s.moveTrigger, moveEventWords),
		globalFunc("POST", "/worlds/{world_key}/try", "plays the rules of a World one Narration further without a model, and changes nothing", s.tryWorld, tryWorldWords),
		globalFunc("POST", "/worlds/{world_key}/undo", "takes back the last edit of a World independent of the active Game", s.undoWorld, undoWorldWords),
		globalFunc("POST", "/worlds/{world_key}/redo", "makes the last undone edit of a World again independent of the active Game", s.redoWorld, redoWorldWords),
		globalFunc("POST", "/worlds/{world_key}/settings", "saves the posted fields of the World settings independent of the active Game", s.saveWorldSettings, saveWorldWords),
		globalFunc("POST", "/worlds/{world_key}/settings/room-image", "saves the Default Room Image of a World independent of the active Game", s.saveRoomImage, saveWorldWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/objectives/new", "opens the New Objective dialog independent of the active Game", s.newObjectiveForm, formWords),
		globalFunc("POST", "/worlds/{world_key}/objectives", "adds an Objective to a World independent of the active Game", s.createObjective, createObjectiveWords),
		globalFunc("POST", "/worlds/{world_key}/objectives/{objective_key}", "changes the posted fields of an Objective independent of the active Game", s.updateObjective, saveObjectiveWords),
		globalFunc("POST", "/worlds/{world_key}/objectives/{objective_key}/delete", "deletes an Objective from a World independent of the active Game", s.deleteObjective, deleteObjectiveWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/scenarios/new", "opens the + Starting scenario dialog independent of the active Game", s.newPartForm(world.PartScenario), formWords),
		globalFunc("POST", "/worlds/{world_key}/scenarios", "adds a starting scenario to a World independent of the active Game", s.addPart(world.PartScenario, createScenarioWords, s.addScenario), createScenarioWords),
		globalFunc("POST", "/worlds/{world_key}/scenarios/{key}", "saves the posted fields of a starting scenario independent of the active Game", s.editPart(saveScenarioWords, s.saveScenario), saveScenarioWords),
		globalFunc("POST", "/worlds/{world_key}/scenarios/{key}/delete", "deletes a starting scenario independent of the active Game", s.deletePart(deleteScenarioWords, scenarioName, s.removeScenario), deleteScenarioWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/lore/new", "opens the + Lore entry dialog independent of the active Game", s.newPartForm(world.PartLoreEntry), formWords),
		globalFunc("POST", "/worlds/{world_key}/lore", "adds a Lore entry to a World independent of the active Game", s.addPart(world.PartLoreEntry, createLoreWords, s.addLoreEntry), createLoreWords),
		globalFunc("POST", "/worlds/{world_key}/lore/{key}", "saves the posted fields of a Lore entry independent of the active Game", s.editPart(saveLoreWords, s.saveLoreEntry), saveLoreWords),
		globalFunc("POST", "/worlds/{world_key}/lore/{key}/delete", "deletes a Lore entry independent of the active Game", s.deletePart(deleteLoreWords, loreName, s.removeLoreEntry), deleteLoreWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/characters/new", "opens the + Character dialog independent of the active Game", s.newPartForm(world.PartCharacter), formWords),
		globalFunc("POST", "/worlds/{world_key}/characters", "adds a Character to a World independent of the active Game", s.addPart(world.PartCharacter, createCharacterWords, s.addCharacter), createCharacterWords),
		globalFunc("POST", "/worlds/{world_key}/characters/{key}", "saves the posted fields of a Character independent of the active Game", s.editPart(saveCharacterWords, s.saveCharacter), saveCharacterWords),
		globalFunc("POST", "/worlds/{world_key}/characters/{key}/images", "saves a portrait of a Character independent of the active Game", s.editImages(saveCharacterWords, s.saveCharacterImages), saveCharacterWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/characters/{key}/delete", "opens the Character delete confirmation dialog independent of the active Game", s.deleteCharacterConfirm, formWords),
		globalFunc("POST", "/worlds/{world_key}/characters/{key}/delete", "deletes a Character card independent of the active Game", s.deleteCharacter, deleteCharacterWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/characters/{key}/copy", "opens the Copy Character dialog independent of the active Game", s.copyCharacterForm, formWords),
		globalFunc("POST", "/worlds/{world_key}/characters/{key}/copy", "copies a Character card into another World independent of the active Game", s.copyCharacter, copyCharacterWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/personas/new", "opens the + World Persona dialog independent of the active Game", s.newPartForm(world.PartPersona), formWords),
		globalFunc("POST", "/worlds/{world_key}/personas", "adds a World Persona to a World independent of the active Game", s.addPart(world.PartPersona, createPersonaWords, s.addPersona), createPersonaWords),
		globalFunc("POST", "/worlds/{world_key}/personas/{key}", "saves the posted fields of a World Persona independent of the active Game", s.editPart(savePersonaWords, s.savePersona), savePersonaWords),
		globalFunc("POST", "/worlds/{world_key}/personas/{key}/images", "saves a portrait of a World Persona independent of the active Game", s.editImages(savePersonaWords, s.savePersonaImages), savePersonaWords),
		globalFunc("POST", "/worlds/{world_key}/personas/{key}/delete", "deletes an unused World Persona card independent of the active Game", s.deleteWorldPersona, deletePersonaWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/rooms/new", "opens the New Room dialog independent of the active Game", s.newPartForm(world.PartRoom), formWords),
		globalFunc("POST", "/worlds/{world_key}/rooms", "adds a Room to a World independent of the active Game", s.addPart(world.PartRoom, createRoomWords, s.addRoom), createRoomWords),
		globalFunc("POST", "/worlds/{world_key}/rooms/{key}", "saves the posted fields of a Room independent of the active Game", s.editPart(saveRoomWords, s.saveRoom), saveRoomWords),
		globalFunc("POST", "/worlds/{world_key}/rooms/{key}/delete", "deletes a Room independent of the active Game", s.deletePart(deleteRoomWords, roomName, s.removeRoom), deleteRoomWords),
		globalFunc("POST", "/worlds/{world_key}/rooms/{key}/image", "saves the image of a Room independent of the active Game", s.saveImageOfRoom, saveRoomWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/regions/new", "opens the New Region dialog independent of the active Game", s.newPartForm(world.PartRegion), formWords),
		globalFunc("POST", "/worlds/{world_key}/regions", "adds a Region to a World independent of the active Game", s.addPart(world.PartRegion, createRegionWords, s.addRegion), createRegionWords),
		globalFunc("POST", "/worlds/{world_key}/regions/{key}", "saves the posted fields of a Region independent of the active Game", s.editPart(saveRegionWords, s.saveRegion), saveRegionWords),
		globalFunc("POST", "/worlds/{world_key}/regions/{key}/delete", "deletes a Region independent of the active Game", s.deletePart(deleteRegionWords, regionName, s.removeRegion), deleteRegionWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/versions", "opens the list of the versions of a World independent of the active Game", s.versionList, formWords),
		globalFunc("POST", "/worlds/{world_key}/versions/{number}/restore", "restores a version of a World independent of the active Game", s.restoreVersion, restoreWords),
		globalFunc("GET", "/fragment/personas/new", "opens the New Free Persona dialog independent of the active Game", s.newFreePersonaForm, formWords),
		globalFunc("POST", "/personas", "creates a Free Persona card independent of the active Game", s.createFreePersona, createPersonaWords),
		globalFunc("GET", "/fragment/personas/{key}/edit", "opens the Edit Free Persona dialog independent of the active Game", s.editFreePersonaForm, formWords),
		globalFunc("POST", "/personas/{key}", "updates a Free Persona card independent of the active Game", s.updateFreePersona, savePersonaWords),
		globalFunc("POST", "/personas/{key}/delete", "deletes an unused Free Persona card independent of the active Game", s.deleteFreePersona, deletePersonaWords),
		globalFunc("GET", "/fragment/worlds/{world_key}/personas/{key}/copy", "opens the Copy World Persona dialog independent of the active Game", s.copyWorldPersonaForm, formWords),
		globalFunc("GET", "/fragment/personas/{key}/copy", "opens the Copy Free Persona dialog independent of the active Game", s.copyFreePersonaForm, formWords),
		globalFunc("POST", "/worlds/{world_key}/personas/{key}/copy", "copies a World Persona card into another World or Free Personas independent of the active Game", s.copyWorldPersona, copyPersonaWords),
		globalFunc("POST", "/personas/{key}/copy", "copies a Free Persona card into a World independent of the active Game", s.copyFreePersona, copyPersonaWords),
		globalFunc("GET", "/fragment/llm-messages/{id}", "opens the read-only LLM message record dialog across Games", s.llmMessageRecord, formWords),
		globalFunc("GET", "/changes", "reads the engine-wide server id and revision counter", s.changes),
		globalFunc("GET", "/screen", "reads the named Game (via game query or X-Chronicler-Game) or the initial Game when none is named", s.screen),
	)
	if !s.DemoMode {
		routes = append(routes,
			gameRoute("GET", "/debug/is_busy", busyWords, s.isBusy),
			gameRoute("GET", "/debug/state", debugStateWords, s.debugState),
			globalFunc("GET", "/debug/backend", "reads the current Narration Connection backend and model", s.debugBackend),
		)
	}
	return routes
}
