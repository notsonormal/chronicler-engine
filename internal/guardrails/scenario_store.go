package guardrails

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"
)

// ScenarioStoreCap records the grandfathered count of direct .Store.<ReadMethod>( calls
// in one function of internal/scenarios/*_test.go while white-box assertions are removed.
type ScenarioStoreCap struct {
	File  string
	Func  string
	Count int
}

// Setup, write, and lifecycle methods on ports.Store that scenario tests may call directly
// to seed state or manage fixtures. Every other .Store.<Method>( call is treated as a read.
var scenarioStoreAllowedWrites = map[string]bool{
	"Close":            true,
	"Update":           true,
	"CreateWorld":      true,
	"UpdateWorld":      true,
	"ImportWorld":      true,
	"DeleteWorld":      true,
	"SaveCharacter":    true,
	"DeleteCharacter":  true,
	"SavePersona":      true,
	"DeletePersona":    true,
	"SavePreset":       true,
	"DeletePreset":     true,
	"SaveSettings":     true,
	"DeleteConnection": true,
	"SetModeDefault":   true,
	"SetActiveGame":    true,
	"CreateGame":       true,
	"ResetGame":        true,
	"DeleteGame":       true,
	"RecordCall":       true,
	"PruneLLMMessages": true,
	"PurgeLLMPrompts":  true,
	"PutImage":         true,
	"DeleteImage":      true,
	"ImportGame":       true,
}

var scenarioStoreBaselineCaps = []ScenarioStoreCap{
	{File: "internal/scenarios/actions_s3_test.go", Func: "TestBareImpersonateWritesImpersonateInputWithoutDirection", Count: 1},
	{File: "internal/scenarios/actions_s3_test.go", Func: "TestGuideAndImpersonateExpandUserAndImpersonateFiltersOtherVariables", Count: 2},
	{File: "internal/scenarios/autoplay_more_test.go", Func: "TestAutoplayGameSettingsSaveRefusedBeforePresetChecks", Count: 1},
	{File: "internal/scenarios/autoplay_more_test.go", Func: "TestAutoplayGamesFragmentMarksHeldGame", Count: 2},
	{File: "internal/scenarios/autoplay_test.go", Func: "TestAutoplayAndActiveJobRefuseGameSettingsSaveUntilAvailable", Count: 5},
	{File: "internal/scenarios/autoplay_test.go", Func: "autoplayStoryAfterOpening", Count: 1},
	{File: "internal/scenarios/changes_test.go", Func: "savesOf", Count: 1},
	{File: "internal/scenarios/characters_test.go", Func: "TestCreatingACharacterRefusesBlankNamesBadDuplicateAndDeletedSeedKeysAndDuplicateNames", Count: 1},
	{File: "internal/scenarios/characters_test.go", Func: "TestDeletingACharacterWorksWithActiveGamesLeavesRefsIntactAndBlocksKeyReuse", Count: 2},
	{File: "internal/scenarios/characters_test.go", Func: "TestEditingACharacterSavesUpdatesKeepsKeyAndPreservesMissingRelationships", Count: 1},
	{File: "internal/scenarios/characters_test.go", Func: "TestRefusedPortraitTypeOrSizeAndFailedSaveStoreNothing", Count: 1},
	{File: "internal/scenarios/characters_test.go", Func: "requireChar", Count: 1},
	{File: "internal/scenarios/context_sent_test.go", Func: "TestPromptPartSpansSliceAllFiveSwipeWritingCallsWithImage", Count: 2},
	{File: "internal/scenarios/context_sent_test.go", Func: "TestRetrySwitchSwipeAndUseDraftLinkEachSwipeToItsOwnCall", Count: 2},
	{File: "internal/scenarios/context_sent_test.go", Func: "TestScreenContextSentPartScopesPerTabAndRendersAllModes", Count: 1},
	{File: "internal/scenarios/context_test.go", Func: "TestContextMarksEngineCardChangesPlayerChangesAndObjectiveMaterial", Count: 1},
	{File: "internal/scenarios/context_test.go", Func: "TestContextNotInPromptListsAllFiveKindsWithReasons", Count: 1},
	{File: "internal/scenarios/context_test.go", Func: "TestContextShowsStandInAsYourNextActionAfterNarrationAndOmitsItAfterInput", Count: 1},
	{File: "internal/scenarios/failure_display_health_test.go", Func: "TestPruningKeepsEachRolesNewestCallRowSoARareRoleStaysVisible", Count: 1},
	{File: "internal/scenarios/failure_display_reads_test.go", Func: "TestFailureLineFromEarlierJobsTailShowsAfterNewerJobEnds", Count: 1},
	{File: "internal/scenarios/failure_display_retry_test.go", Func: "TestTransientFailuresRetryUpToThreeTimesAndSucceed", Count: 1},
	{File: "internal/scenarios/failures_test.go", Func: "<top>", Count: 1},
	{File: "internal/scenarios/failures_test.go", Func: "TestEveryFailedStoreAndModelCallIsTold", Count: 1},
	{File: "internal/scenarios/failures_test.go", Func: "offerManualEvent", Count: 1},
	{File: "internal/scenarios/full_app_test.go", Func: "newFullApp", Count: 1},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestBusyGameRefusesCardRoutesWithRouteWords", Count: 1},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestConcurrentEditConflictRerendersCurrentTextBesideDraft", Count: 2},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestGameCharacterPreviewShowsOverlaidPublicFieldsAndOmitsSpoilers", Count: 1},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestOpeningGameCharacterOrPersonaOmitsIdentityAndShowsWaitingStoryChanges", Count: 1},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestResettingFieldFollowsWorldAndCoversStoryChanges", Count: 2},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestSavingGameCharacterChangesStoresChangedFieldsOnlyAndIsolatesGames", Count: 1},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestUndoingAndRedoingStoryCardChangePersistsAcrossRewrite", Count: 1},
	{File: "internal/scenarios/game_characters_test.go", Func: "TestWorldChangedAndSkippedStoryChangeNoticesShowOnCard", Count: 2},
	{File: "internal/scenarios/games_create_test.go", Func: "TestACreateWithABlankDisplayNameGetsTheNameGeneratedFromTheStableName", Count: 1},
	{File: "internal/scenarios/games_create_test.go", Func: "TestAPersonaOfAnotherWorldIsRefusedWhileAFreePersonaPlaysInAnyWorld", Count: 1},
	{File: "internal/scenarios/games_export_import_test.go", Func: "TestGameExportReturnsZipWithNoSecretsOrLLMMessages", Count: 1},
	{File: "internal/scenarios/games_export_import_test.go", Func: "TestGameImportDeduplicatesIdenticalAndCopiesDifferingWithoutOverwrite", Count: 9},
	{File: "internal/scenarios/games_export_import_test.go", Func: "TestGameImportHostileFilesAnswer400Or413AndChangeNothing", Count: 10},
	{File: "internal/scenarios/games_export_import_test.go", Func: "TestGameImportOnFreshInstallPreservesAllStateAndSendsIdenticalPrompt", Count: 6},
	{File: "internal/scenarios/games_helpers_test.go", Func: "rowsOf", Count: 1},
	{File: "internal/scenarios/games_life_test.go", Func: "TestAPresetOfAnotherTypeIsRefusedForANewGameAndForASave", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestAnotherTabCanDeleteStoredInitialGameAndUnnamedScreenFallsBack", Count: 1},
	{File: "internal/scenarios/games_life_test.go", Func: "TestAuthorsNoteAppearsAfterTheSceneAndBeforeWritingStyle", Count: 1},
	{File: "internal/scenarios/games_life_test.go", Func: "TestBlankAuthorsNoteOmitsBlockFromNarratorAndOptions", Count: 1},
	{File: "internal/scenarios/games_life_test.go", Func: "TestCreateWithDisplayNameAndGameSettingsPersistsAllValues", Count: 1},
	{File: "internal/scenarios/games_life_test.go", Func: "TestDebugSectionOfGameSettingsSavesAllowRoomChangeOnAndOff", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestDeleteNonActiveGameSucceeds", Count: 1},
	{File: "internal/scenarios/games_life_test.go", Func: "TestGameSettingsFormSavesNudgesAndEventsDefaultsAndRejectsUnknown", Count: 1},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveGameSettingsKeepsDeletedPresetOnlyWhileModeStays", Count: 4},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveGameSettingsRejectsInvalidValuesWith400AndReason", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveGameSettingsStorageFailureAnswers500AndKeepsSettings", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveGameSettingsStoresFormValuesAndAuthorsNoteVerbatim", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveGameSettingsUpdatesDisplayNameAndAllSettings", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveGameSettingsWithBlankDisplayNameIsRefusedAndWritesNothing", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveGameSettingsWithDisallowedPresetIsRefusedNamingPreset", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveSettingsValidatesPresetsInsideWriteHoldAcrossConcurrentModeSwitch", Count: 2},
	{File: "internal/scenarios/games_life_test.go", Func: "TestSaveWithoutTheObjectiveCheckPresetKeepsTheGamesOne", Count: 3},
	{File: "internal/scenarios/invariants_d1_tlc_test.go", Func: "TestProductionD1Trace", Count: 3},
	{File: "internal/scenarios/invariants_player_card_changes_test.go", Func: "TestPlayerCardChangeResetAndStoryConflictsAndDeletedCharacter", Count: 2},
	{File: "internal/scenarios/invariants_player_card_changes_test.go", Func: "TestPlayerCardChangeRetryCreatesNewStoryChangeAfterCut", Count: 3},
	{File: "internal/scenarios/invariants_quantifier_fallback_test.go", Func: "TestDisabledQuantifierStillFiresRegionTriggerAndCountsObjectiveNarrationsWithoutMovingHealth", Count: 1},
	{File: "internal/scenarios/invariants_quantifier_fallback_test.go", Func: "TestFailedQuantifierStillFiresRegionTriggerAndCountsObjectiveNarrations", Count: 1},
	{File: "internal/scenarios/invariants_quantifier_fallback_test.go", Func: "TestQuantifierPromptWithNoRoomStillFiresRegionTriggerAndCountsObjectiveNarrationsWithoutMovingHealth", Count: 1},
	{File: "internal/scenarios/invariants_screen_snapshot_test.go", Func: "(*storyHookStore).Story", Count: 1},
	{File: "internal/scenarios/invariants_screen_snapshot_test.go", Func: "(*storyHookStore).StoryWindow", Count: 1},
	{File: "internal/scenarios/invariants_screen_tlc_test.go", Func: "(*observedStore).Story", Count: 1},
	{File: "internal/scenarios/invariants_screen_tlc_test.go", Func: "(*observedStore).StoryWindow", Count: 1},
	{File: "internal/scenarios/invariants_swipes_rapid_test.go", Func: "TestRapidSwipeAndStoryEditSequenceInvariants", Count: 8},
	{File: "internal/scenarios/narrator_mode_test.go", Func: "TestImpersonateSteeringAvailableInInteractiveFictionGame", Count: 1},
	{File: "internal/scenarios/options_always_on_test.go", Func: "TestSaveSwitchingNarratorModeLeavesOfferedSetAlone", Count: 1},
	{File: "internal/scenarios/options_always_on_test.go", Func: "TestTurningOffAlwaysOnInGameSettingsStopsOptionsCallAfterNarration", Count: 1},
	{File: "internal/scenarios/options_always_on_test.go", Func: "TestTurningOnAlwaysOnInGameSettingsGeneratesOptionsAfterNextNarration", Count: 1},
	{File: "internal/scenarios/options_helpers_test.go", Func: "currentDock", Count: 1},
	{File: "internal/scenarios/personas_test.go", Func: "TestCreatingPersonaRefusesBlankNameBadDuplicateAndDeletedSeedKeysAndSamePlaceNames", Count: 1},
	{File: "internal/scenarios/personas_test.go", Func: "TestDeletingUnusedWorldOrFreePersonaRemovesItAndBlocksKeyReuse", Count: 1},
	{File: "internal/scenarios/personas_test.go", Func: "TestEditingPersonaSavesUpdatesKeepsKeyRefusesDuplicateAndReachesGameCalls", Count: 2},
	{File: "internal/scenarios/personas_test.go", Func: "TestPersonaRefusedFileTypeOrSizeAndFailedSaveStoreNothing", Count: 1},
	{File: "internal/scenarios/personas_test.go", Func: "TestPersonaUploadIsDeletedWithLastCardThatNamesIt", Count: 1},
	{File: "internal/scenarios/personas_test.go", Func: "requirePersona", Count: 1},
	{File: "internal/scenarios/prompt_presets_more_test.go", Func: "TestPromptPresetsRejectsUnknownOrNonSystemResponseLength", Count: 2},
	{File: "internal/scenarios/prompt_presets_more_test.go", Func: "TestPromptPresetsResponseLengthRendersIntoNarratorPromptOnlyWithPlaceholder", Count: 1},
	{File: "internal/scenarios/prompt_presets_more_test.go", Func: "TestPromptPresetsUsedByThisGameBadgeTracksActiveGame", Count: 1},
	{File: "internal/scenarios/prompt_presets_test.go", Func: "TestPromptPresetsDeletePresetUsedByGamesAnswers400WithExactCount", Count: 1},
	{File: "internal/scenarios/reset_test.go", Func: "TestResetKeepsDisplayNameAndGameSettings", Count: 1},
	{File: "internal/scenarios/reset_test.go", Func: "TestResetKeepsPlayerChanges", Count: 1},
	{File: "internal/scenarios/reset_test.go", Func: "TestResetKeepsPresetNotInStorage", Count: 2},
	{File: "internal/scenarios/reset_test.go", Func: "TestResettingOneTabLeavesAnotherTabIntactAndOldGameGone", Count: 2},
	{File: "internal/scenarios/rewrite_test.go", Func: "TestRewriteDraftPromptMatchesRetryHistoryAndEndsWithRewriteBlock", Count: 1},
	{File: "internal/scenarios/rewrite_test.go", Func: "TestRewriteOpeningReadsNewAuthorsNoteAndShowsOpeningOnce", Count: 1},
	{File: "internal/scenarios/rewrite_test.go", Func: "rewriteChatOf", Count: 1},
	{File: "internal/scenarios/rewrite_test.go", Func: "storedMessage", Count: 1},
	{File: "internal/scenarios/room_test.go", Func: "TestAllowChangingRoomDecidesLastMessageRoomButton", Count: 2},
	{File: "internal/scenarios/room_test.go", Func: "TestPlayerChosenRoomOnOpeningCarriesIntoRetry", Count: 1},
	{File: "internal/scenarios/room_test.go", Func: "enableRoomChange", Count: 1},
	{File: "internal/scenarios/screen_busy_test.go", Func: "TestACheckThatRunsBeforeTheBusyRefusalAnswersOnABusyGame", Count: 1},
	{File: "internal/scenarios/screen_busy_test.go", Func: "TestADraftJobRefusesAnActionAndASettingsSave", Count: 1},
	{File: "internal/scenarios/screen_protocol_test.go", Func: "TestLastMessageRoutesRefuseOlderAndDeletedMessage", Count: 2},
	{File: "internal/scenarios/screen_protocol_test.go", Func: "TestRequestWithoutHeaderOrWithActiveGameActsOnActiveGame", Count: 2},
	{File: "internal/scenarios/screen_protocol_test.go", Func: "TestStampOfAnswerIsStampAfterItsWrite", Count: 1},
	{File: "internal/scenarios/screen_test.go", Func: "TestScreenCarriesRevisionOfChangesAndWriteMovesIt", Count: 1},
	{File: "internal/scenarios/screen_test.go", Func: "TestStoryTokenMissesOnStoryChangesStateTransitionsSwitchesAndRestarts", Count: 2},
	{File: "internal/scenarios/screen_test.go", Func: "TestTwoTabsPlayIndependentlyThroughNamedRequests", Count: 2},
	{File: "internal/scenarios/settings_connections_test.go", Func: "TestPassingConnectionTestReportsTimeAndRecordsNothing", Count: 1},
	{File: "internal/scenarios/settings_prompt_storage_test.go", Func: "TestForcedPromptStorageOffDisablesSwitchRefusesEnableAndAllowsPurge", Count: 2},
	{File: "internal/scenarios/settings_prompt_storage_test.go", Func: "TestPurgeStoredPromptsEndpointClearsExistingPrompts", Count: 1},
	{File: "internal/scenarios/settings_prompt_storage_test.go", Func: "TestTurningStopStoringPromptsOnWithPurgeClearsStoredPromptsAndSanitizesErrors", Count: 2},
	{File: "internal/scenarios/settings_prompt_storage_test.go", Func: "TestTurningStopStoringPromptsOnWithoutPurgeKeepsExistingPrompts", Count: 1},
	{File: "internal/scenarios/story_editor_test.go", Func: "keepWorld", Count: 1},
	{File: "internal/scenarios/story_history_test.go", Func: "TestStoryHistoryDividerMatchesNarratorCutAndHandlesUnconfigured", Count: 6},
	{File: "internal/scenarios/story_history_test.go", Func: "TestStoryHistoryDoesNotCallFullStoryRead", Count: 6},
	{File: "internal/scenarios/story_history_test.go", Func: "TestStoryHistoryHandlesDeletedWorldRoomDeletedCharacterAndFailedQuantifier", Count: 1},
	{File: "internal/scenarios/story_history_test.go", Func: "TestStoryHistoryPage1ShowsTimelineStateHeaderAndActiveSwipes", Count: 1},
	{File: "internal/scenarios/story_history_test.go", Func: "TestStoryHistoryPersistsHistoryCutOnStoryMemoryWrite", Count: 1},
	{File: "internal/scenarios/story_log_edits_test.go", Func: "TestNarrationInputAndOpeningRetryShowNoImage", Count: 1},
	{File: "internal/scenarios/story_log_test.go", Func: "seedInterleavedStory", Count: 1},
	{File: "internal/scenarios/story_memory_cards_test.go", Func: "TestStoryMemoryHistoryCutOverlaysCardChangeWithoutModifyingStoredCards", Count: 2},
	{File: "internal/scenarios/story_memory_cards_test.go", Func: "TestStoryMemoryHistoryCutRebuildsPostCutLoadedLoreAndReadsAllCharactersInWriter", Count: 2},
	{File: "internal/scenarios/story_memory_cards_test.go", Func: "TestStoryMemoryOverlappingDelayedWriteAheadSkipsAlreadySavedEntries", Count: 1},
	{File: "internal/scenarios/story_memory_cards_test.go", Func: "TestStoryMemoryPersonaRelationshipReachesNarrationImpersonateAndOptions", Count: 2},
	{File: "internal/scenarios/story_memory_cards_test.go", Func: "memoryEntriesOfSwipe", Count: 1},
	{File: "internal/scenarios/story_memory_cards_test.go", Func: "waitForMemoryEntry", Count: 1},
	{File: "internal/scenarios/story_memory_rewrite_test.go", Func: "TestStoryMemoryDraftUsePreservesEarlierCardChangeAndDropsOwnSceneChange", Count: 1},
	{File: "internal/scenarios/story_memory_rewrite_test.go", Func: "firstDraftID", Count: 1},
	{File: "internal/scenarios/story_memory_rewrite_test.go", Func: "lastSwipeCount", Count: 1},
	{File: "internal/scenarios/swipe_new_more_test.go", Func: "TestEventRetryRunsQuantifierThatMovesPlayerThenRunsOptionsWhenOn", Count: 1},
	{File: "internal/scenarios/swipe_new_more_test.go", Func: "TestReImpersonateRedoUsesImpersonatePresetCurrentContent", Count: 1},
	{File: "internal/scenarios/swipe_new_more_test.go", Func: "TestReImpersonateRetryPreservesStoredInputs", Count: 1},
	{File: "internal/scenarios/swipe_new_more_test.go", Func: "TestRetryOfBareImpersonateInputRuns", Count: 1},
	{File: "internal/scenarios/triggers_pace_scenarios_test.go", Func: "setGamePace", Count: 1},
	{File: "internal/scenarios/triggers_scenarios_test.go", Func: "TestFailedEventTextSaveMovesNoRoleHealth", Count: 1},
	{File: "internal/scenarios/worlds_export_import_test.go", Func: "TestWorldImportCollidingOrReservedKeyCreatesCopy", Count: 3},
	{File: "internal/scenarios/worlds_export_import_test.go", Func: "TestWorldImportHostileFilesAnswer400Or413AndChangeNothing", Count: 6},
	{File: "internal/scenarios/worlds_export_import_test.go", Func: "TestWorldImportStoresWorldCharactersPersonasAndImagesAtomically", Count: 2},
	{File: "internal/scenarios/worlds_test.go", Func: "TestWorldDeleteRemovesUnusedAndIgnoresUnknown", Count: 1},
	{File: "internal/scenarios/worlds_test.go", Func: "TestWorldSaveInvalidModePerspectiveOrTenseAnswers400", Count: 1},
	{File: "internal/scenarios/worlds_test.go", Func: "storedWorld", Count: 1},
}

func CheckScenarioStoreBaseline(files []GoFile) ([]string, error) {
	return CheckScenarioStoreReads(files, scenarioStoreBaselineCaps)
}

type scenarioStoreKey struct {
	file string
	fn   string
}

type scenarioReadSite struct {
	counts  int
	methods []string
}

func CheckScenarioStoreReads(files []GoFile, caps []ScenarioStoreCap) ([]string, error) {
	capMap := make(map[scenarioStoreKey]int, len(caps))
	var problems []string
	for _, entry := range caps {
		key := scenarioStoreKey{file: entry.File, fn: entry.Func}
		if _, dup := capMap[key]; dup {
			problems = append(problems, fmt.Sprintf("duplicate scenario store allowlist entry for %s (%s)", entry.File, entry.Func))
			continue
		}
		if entry.Count <= 0 {
			problems = append(problems, fmt.Sprintf("scenario store allowlist entry %s (%s) must have positive count, got %d", entry.File, entry.Func, entry.Count))
			continue
		}
		capMap[key] = entry.Count
	}

	actual := map[scenarioStoreKey]*scenarioReadSite{}
	for _, f := range files {
		if !isScenarioTestFile(f.Path) {
			continue
		}
		_, parsed, err := parseSource(f.Path, f.Source)
		if err != nil {
			return nil, err
		}
		for _, decl := range parsed.Decls {
			fnName := "<top>"
			var root ast.Node = decl
			if fn, ok := decl.(*ast.FuncDecl); ok {
				if fn.Body == nil {
					continue
				}
				fnName = scenarioFuncName(fn)
				root = fn.Body
			}
			ast.Inspect(root, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				outer, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok {
					return true
				}
				inner, ok := ast.Unparen(outer.X).(*ast.SelectorExpr)
				if !ok || inner.Sel.Name != "Store" {
					return true
				}
				method := outer.Sel.Name
				if scenarioStoreAllowedWrites[method] {
					return true
				}
				key := scenarioStoreKey{file: f.Path, fn: fnName}
				site := actual[key]
				if site == nil {
					site = &scenarioReadSite{}
					actual[key] = site
				}
				site.counts++
				if !slices.Contains(site.methods, method) {
					site.methods = append(site.methods, method)
				}
				return true
			})
		}
	}

	keys := make([]scenarioStoreKey, 0, len(actual))
	for key := range actual {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b scenarioStoreKey) int {
		if a.file != b.file {
			return strings.Compare(a.file, b.file)
		}
		return strings.Compare(a.fn, b.fn)
	})
	for _, key := range keys {
		site := actual[key]
		limit := capMap[key]
		if site.counts <= limit {
			continue
		}
		if limit == 0 {
			problems = append(problems, fmt.Sprintf("%s (%s): %d direct .Store read call(s) (%s): assert on HTTP responses, a.Reader, or a.Model.Requests() instead",
				key.file, key.fn, site.counts, strings.Join(site.methods, ", ")))
		} else {
			problems = append(problems, fmt.Sprintf("%s (%s): %d direct .Store read call(s) exceeds grandfathered cap %d (%s): do not add new white-box store reads",
				key.file, key.fn, site.counts, limit, strings.Join(site.methods, ", ")))
		}
	}

	for _, entry := range caps {
		key := scenarioStoreKey{file: entry.File, fn: entry.Func}
		got := 0
		if site := actual[key]; site != nil {
			got = site.counts
		}
		if got < entry.Count {
			problems = append(problems, fmt.Sprintf("scenario store allowlist entry %s (%s) has cap %d, actual %d: lower or remove the stale entry",
				entry.File, entry.Func, entry.Count, got))
		}
	}

	slices.Sort(problems)
	return problems, nil
}

func isScenarioTestFile(path string) bool {
	rest, ok := strings.CutPrefix(path, scenariosDir)
	return ok && !strings.Contains(rest, "/") && strings.HasSuffix(rest, "_test.go")
}

func scenarioFuncName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	return exprString(fn.Recv.List[0].Type) + "." + fn.Name.Name
}

func exprString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return "(*" + exprString(t.X) + ")"
	case *ast.Ident:
		return t.Name
	default:
		return "<recv>"
	}
}
