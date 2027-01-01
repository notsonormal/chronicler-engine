package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
)

func withAnnScenario(personaScenario string) harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		for i := range s.Worlds[0].Characters {
			if s.Worlds[0].Characters[i].ID == "ann" {
				s.Worlds[0].Characters[i].Scenario = "Test scenario."
			}
		}
		if personaScenario != "" {
			for i := range s.Personas {
				if s.Personas[i].Key == "amy" {
					s.Personas[i].Scenario = personaScenario
				}
			}
		}
	})
}

func sceneWithChanges(tookPart []string, what string, changes ...map[string]any) mock.Reply {
	if changes == nil {
		changes = []map[string]any{}
	}
	raw, _ := json.Marshal(map[string]any{
		"entries": []map[string]any{{
			"from":          1,
			"to":            1,
			"time":          "Day 1, evening",
			"place":         "The inn",
			"took_part":     tookPart,
			"others":        []string{},
			"what_happened": what,
		}},
		"card_changes": changes,
	})
	return mock.Reply{Text: string(raw)}
}

func scenarioChange(card, replaces, text string, message ident.MessageID) map[string]any {
	return map[string]any{
		"card":     card,
		"field":    "scenario",
		"with":     "",
		"replaces": replaces,
		"text":     text,
		"message":  uint64(message),
	}
}

func relationshipChange(card, with, text string, message ident.MessageID) map[string]any {
	return map[string]any{
		"card":     card,
		"field":    "relationship",
		"with":     with,
		"replaces": "",
		"text":     text,
		"message":  uint64(message),
	}
}

// [docs/specs/story_memory.md] SCENARIO: 33
func TestStoryMemorySecondActionDuringWriteAheadLetsEntryLandOnSavedSwipe(t *testing.T) {
	t.Parallel()
	assertInputsHoldTheirSizes(t)
	a := newNearACutApp(t)
	waGate := make(chan struct{})
	narr2Gate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Text: "Mara nods slowly.", Gate: narr2Gate},
		mock.Reply{Text: "You watch the lantern."},
	).Queue("memory",
		mock.Reply{Text: sceneReply(memFirstEntry).Text, Gate: waGate},
		sceneReply(memSecondEntry),
	)

	a.Act("look")
	for a.RequestsOf("memory") == 0 {
		<-a.Model.Started()
	}
	firstMsg := a.Last()
	if firstMsg.Text != memNearACutNarration {
		t.Fatalf("first narration = %q, want %q", firstMsg.Text, memNearACutNarration)
	}

	rec := a.Post("/action", harness.Command("listen"))
	if rec.Code != 200 {
		t.Fatalf("second POST /action during write-ahead = %d %s", rec.Code, rec.Body)
	}
	for a.RequestsOf("narration") < 2 {
		<-a.Model.Started()
	}

	close(waGate)
	a.WaitForSwipeMemoryEntry(firstMsg.ID, 0, memFirstEntry)

	close(narr2Gate)
	a.Done()

	third := callsOfAction(a, inputAsLongAsStandIn())
	if got := kindsOf(third); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("third action calls = %v, want [narration quantifier]", got)
	}
	block, ok := narratorMemoryBlock(ofKind(t, third, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("third narrator <StoryMemory> missing %q: ok=%v block=%q", memFirstEntry, ok, block)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 34
func TestStoryMemoryOverlappingDelayedWriteAheadSkipsAlreadySavedEntries(t *testing.T) {
	t.Parallel()
	assertInputsHoldTheirSizes(t)
	a := newNearACutApp(t)
	waGate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Text: "Mara nods slowly."},
		mock.Reply{Text: "You watch the lantern."},
	).Queue("memory",
		mock.Reply{Text: sceneReply(memFirstEntry).Text, Gate: waGate},
		sceneReply(memSecondEntry),
	)

	a.Act("look")
	for a.RequestsOf("memory") == 0 {
		<-a.Model.Started()
	}

	rec := a.Post("/action", harness.Command(memInputLongerThanStandIn))
	if rec.Code != 200 {
		t.Fatalf("second POST /action during write-ahead = %d %s", rec.Code, rec.Body)
	}
	a.WaitForMemoryEntry(memSecondEntry)

	close(waGate)
	a.Done()

	hist, err := a.Reader.StoryHistory(t.Context(), a.Game, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist.Timeline.MemoryMarkers) != 1 {
		t.Fatalf("StoryHistory memory markers = %+v, want 1", hist.Timeline.MemoryMarkers)
	}
	markerPage := (hist.Timeline.MemoryMarkers[0].Index-1)/50 + 1
	histBody := a.Screen(fmt.Sprintf("story-history&history_page=%d", markerPage))
	if strings.Count(histBody, `class="story-history-memory-card"`) != 1 ||
		!strings.Contains(histBody, memSecondEntry) || strings.Contains(histBody, memFirstEntry) {
		t.Fatalf("story-history page %d = %s, want single entry %q without %q", markerPage, histBody, memSecondEntry, memFirstEntry)
	}
	ctxView, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatal(err)
	}
	if memSlice := sliceByKind(ctxView.Slices, views.SliceStoryMemory); memSlice.Count != 2 {
		t.Fatalf("Context StoryMemory slice count = %d, want 2 (opening + 1 entry)", memSlice.Count)
	}

	third := callsOfAction(a, inputAsLongAsStandIn())
	narrator := reqUserPrompt(ofKind(t, third, "narration"))
	if !strings.Contains(narrator, memSecondEntry) || strings.Contains(narrator, memFirstEntry) {
		t.Fatalf("third narrator prompt must contain only %q:\n%s", memSecondEntry, narrator)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 35
func TestStoryMemoryHistoryCutRebuildsPostCutLoadedLoreAndReadsAllCharactersInWriter(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Scenarios[0].Text = "You start beside Mara near the rusted gate."
		w.Scenarios[0].Characters = []ident.CharacterID{"carla"}
		w.Triggers = nil
		w.Characters = []world.Character{
			{ID: "carla", WorldKey: w.Key, CardSheet: world.CardSheet{Name: "Carla", Description: "Always active caretaker."}},
			{ID: "mara", WorldKey: w.Key, CardSheet: world.CardSheet{Name: "Mara", Description: "Gate watcher."}},
			{ID: "dorian", WorldKey: w.Key, CardSheet: world.CardSheet{Name: "Dorian", Description: "Unloaded key character."}},
		}
		w.Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "mara", Mode: world.LoadKeyed, Keys: []string{"Mara"}},
				{CharacterID: "dorian", Mode: world.LoadKeyed, Keys: []string{"Dorian"}},
			},
			Entries: []world.LoreEntry{
				{Key: "vault", Name: "Obsidian Vault", Text: "Sealed beneath the stairs.", Mode: world.LoadKeyed, Keys: []string{"vault"}},
			},
		}
	}))
	rows := a.Rows()
	firstPaddedID := rows[1].ID
	a.SaveState(func(st *story.SwipeState) {
		st.LoadedEntries.RecordIfAbsent(world.LoreEntryKey("vault"), firstPaddedID)
		st.LoadedEntries.RecordIfAbsent(world.CharacterEntryKey("dorian"), firstPaddedID)
	})
	a.Model.Queue("memory", sceneReply("Spoke at the obsidian vault.")).
		Queue("narration", mock.Reply{Text: "You look down the quiet corridor."})

	calls := callsOfAction(a, "look")

	writerPrompt := reqUserPrompt(ofKind(t, calls, "memory"))
	for _, want := range []string{"--- Carla ---", "--- Mara ---", "--- Dorian ---"} {
		if !strings.Contains(writerPrompt, want) {
			t.Fatalf("writer prompt missing %q:\n%s", want, writerPrompt)
		}
	}
	settingsForm, ok, err := a.Reader.GameSettingsForm(context.Background(), a.Game)
	if err != nil || !ok {
		t.Fatalf("GameSettingsForm = (%+v, %v, %v)", settingsForm, ok, err)
	}
	personaName := settingsForm.PersonaName
	_, cast, _ := strings.Cut(writerPrompt, "The cast: ")
	cast, _, ended := strings.Cut(cast, ". "+personaName+" is the player character.")
	if !ended {
		t.Fatalf("writer prompt has no end of the cast list:\n%s", writerPrompt)
	}
	for _, want := range []string{personaName, "Carla", "Mara", "Dorian"} {
		if !strings.Contains(cast, want) {
			t.Fatalf("writer cast %q missing %q", cast, want)
		}
	}

	narratorPrompt := reqUserPrompt(ofKind(t, calls, "narration"))
	memEnd := strings.Index(narratorPrompt, "</StoryMemory>")
	postCutMarker := "<LoadedLore>\nStill active from earlier in the story:"
	postCutStart := strings.Index(narratorPrompt, postCutMarker)
	if memEnd < 0 || postCutStart <= memEnd {
		t.Fatalf("expected post-cut <LoadedLore> after </StoryMemory> (memEnd=%d postCutStart=%d):\n%s", memEnd, postCutStart, narratorPrompt)
	}
	postCut := narratorPrompt[postCutStart:]
	if !strings.Contains(postCut, "--- Mara ---") || !strings.Contains(postCut, "--- Obsidian Vault ---\nSealed beneath the stairs.") {
		t.Fatalf("post-cut <LoadedLore> missing expected entries:\n%s", postCut)
	}
	if strings.Contains(narratorPrompt, "Unloaded key character.") {
		t.Fatalf("dropped Dorian card leaked into narrator prompt:\n%s", narratorPrompt)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 36
func TestStoryMemoryHistoryCutOverlaysCardChangeWithoutModifyingStoredCards(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut, withAnnScenario("Test scenario."))
	a.Model.Queue("memory", sceneWithChanges(
		[]string{"Ann", "Amy"},
		memFirstEntry,
		scenarioChange("Ann", "Test scenario.", "Ann guards the east vault.", 1),
	)).Queue("narration", mock.Reply{Text: "You look around."})

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "narration", "quantifier"}) {
		t.Fatalf("calls = %v, want [memory narration quantifier]", got)
	}
	narratorPrompt := reqUserPrompt(ofKind(t, calls, "narration"))
	charCards, ok := betweenTags(narratorPrompt, "<CharacterCards>\n", "\n</CharacterCards>")
	if !ok {
		t.Fatalf("missing <CharacterCards> in narrator prompt:\n%s", narratorPrompt)
	}
	if !strings.Contains(charCards, "Scenario: Ann guards the east vault.") {
		t.Fatalf("<CharacterCards> missing overlaid scenario:\n%s", charCards)
	}
	if strings.Contains(charCards, "Scenario: Test scenario.") {
		t.Fatalf("replaced passage remains in <CharacterCards>:\n%s", charCards)
	}

	charEdit := a.Get("/fragment/worlds/tower/characters/ann/edit")
	if charEdit.Code != 200 {
		t.Fatalf("stored character edit form = %d %s", charEdit.Code, charEdit.Body)
	}
	charFields, _, err := pages.FormValues(charEdit.Body.String(), "")
	if err != nil {
		t.Fatal(err)
	}
	if charFields["scenario"] != "Test scenario." || strings.Contains(charEdit.Body.String(), "Ann guards the east vault.") {
		t.Fatalf("stored character scenario = %q (%s)", charFields["scenario"], charEdit.Body)
	}
	personaEdit := a.Get("/fragment/worlds/tower/personas/amy/edit")
	if personaEdit.Code != 200 {
		t.Fatalf("stored persona edit form = %d %s", personaEdit.Code, personaEdit.Body)
	}
	personaFields, _, err := pages.FormValues(personaEdit.Body.String(), "")
	if err != nil {
		t.Fatal(err)
	}
	if personaFields["scenario"] != "Test scenario." {
		t.Fatalf("stored persona scenario = %q, want %q", personaFields["scenario"], "Test scenario.")
	}
}

// [docs/specs/story_memory.md] SCENARIO: 37
func TestStoryMemoryWriteAheadCardChangeWaitsForCutInNarrationAndImpersonate(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeNearACut, harness.WithSeed(func(s *ports.Shipped) {
		for i := range s.Personas {
			if s.Personas[i].Key == "amy" {
				s.Personas[i].Scenario = "Test scenario."
			}
		}
		for i := range s.Presets {
			if s.Presets[i].ID == "impersonate_default" {
				s.Presets[i].Instructions = "Backstory: {{persona_background}}"
			}
		}
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Text: "Still before the cut."},
		mock.Reply{Text: "Speaking in character before the cut."},
		mock.Reply{Text: "Now past the cut."},
		mock.Reply{Text: "Speaking in character past the cut."},
	).Queue("memory",
		sceneWithChanges([]string{"Amy"}, memFirstEntry, scenarioChange("Amy", "Test scenario.", "Amy carries the forged ledger.", 1)),
		sceneReply(memSecondEntry),
		sceneReply(memThirdEntry),
		sceneReply(memNextEntry),
		sceneReply(memNextEntry),
	)

	first := callsOfAction(a, "look")
	if got := kindsOf(first); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("first calls = %v, want [narration quantifier memory]", got)
	}

	shortNarr := reqUserPrompt(ofKind(t, callsOfAction(a, "glance at the door"), "narration"))
	if !strings.Contains(shortNarr, "Background: Test scenario.") || strings.Contains(shortNarr, "forged ledger") {
		t.Fatalf("shorter narration must hold back write-ahead persona change:\n%s", shortNarr)
	}
	shortImp := reqSystemPrompt(ofKind(t, callsOfAction(a, "/impersonate"), "narration"))
	if !strings.Contains(shortImp, "Test scenario.") || strings.Contains(shortImp, "forged ledger") {
		t.Fatalf("shorter impersonate must hold back write-ahead persona change:\n%s", shortImp)
	}

	editHistorySpace(t, a, 600)
	cutNarr := reqUserPrompt(ofKind(t, callsOfAction(a, "check the lock"), "narration"))
	if !strings.Contains(cutNarr, "Background: Amy carries the forged ledger.") {
		t.Fatalf("post-cut narration missing held-back persona scenario:\n%s", cutNarr)
	}
	cutImp := reqSystemPrompt(ofKind(t, callsOfAction(a, "/impersonate"), "narration"))
	if !strings.Contains(cutImp, "forged ledger") {
		t.Fatalf("post-cut impersonate system prompt missing updated background:\n%s", cutImp)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 38
func TestStoryMemoryPersonaRelationshipReachesNarrationImpersonateAndOptions(t *testing.T) {
	t.Parallel()
	const relLine = "Amy trusts Ann with the key."
	const wantRel = "Relationships:\n- Ann: " + relLine

	a := newStoryMemoryApp(t, memShapeOneCut)
	a.Model.Queue("memory", sceneWithChanges(
		[]string{"Ann", "Amy"},
		memFirstEntry,
		relationshipChange("Amy", "Ann", relLine, 1),
	)).Queue("narration",
		mock.Reply{Text: "You look around."},
		mock.Reply{Text: "You check the ledger."},
		mock.Reply{Text: "I glance at Ann."},
		mock.Reply{Text: "A fresh game opens."},
	).Queue("options", mock.Reply{Text: "<Option>Ask carefully</Option><Option>Wait</Option><Option>Leave</Option>"})

	callsOfAction(a, "look")

	narrCalls := callsOfAction(a, memInputShorterThanStandIn)
	if got := kindsOf(narrCalls); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("narration calls = %v, want [narration quantifier]", got)
	}
	assertPersonaRel := func(label, prompt string) {
		t.Helper()
		personaBlock, ok := betweenTags(prompt, "<Persona>\n", "\n</Persona>")
		if !ok || !strings.Contains(personaBlock, wantRel) {
			t.Fatalf("%s prompt missing Persona relationship inside <Persona> (ok=%v):\n%s", label, ok, prompt)
		}
	}
	assertPersonaRel("narration", reqUserPrompt(ofKind(t, narrCalls, "narration")))

	impCalls := callsOfAction(a, "/impersonate")
	assertPersonaRel("impersonate", reqUserPrompt(ofKind(t, impCalls, "narration")))

	optCalls := callsOfAction(a, "/options")
	assertPersonaRel("options", reqUserPrompt(ofKind(t, optCalls, "options")))

	personaEdit := a.Get("/fragment/worlds/tower/personas/amy/edit")
	if personaEdit.Code != 200 || strings.Contains(personaEdit.Body.String(), relLine) {
		t.Fatalf("shared Persona form mutated: %d %s", personaEdit.Code, personaEdit.Body)
	}

	if rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy")); rec.Code != 200 {
		t.Fatalf("POST /games = %d %s", rec.Code, rec.Body)
	}
	a.Game = initialGame(t, a)
	newCard, err := a.Reader.GameCharacterCard(context.Background(), a.Game, story.CardPersona, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(newCard.Relationships) != 0 {
		t.Fatalf("new Game Persona inherited relationships: %+v", newCard.Relationships)
	}
	newCalls := callsOfAction(a, "look")
	newPrompt := reqUserPrompt(ofKind(t, newCalls, "narration"))
	personaBlock, hasPersona := betweenTags(newPrompt, "<Persona>\n", "\n</Persona>")
	if !hasPersona {
		t.Fatalf("new Game narration missing <Persona>:\n%s", newPrompt)
	}
	if strings.Contains(personaBlock, "Relationships:") || strings.Contains(personaBlock, relLine) {
		t.Fatalf("new Game inherited Game 1 Persona relationships:\n%s", personaBlock)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 39
func TestStoryMemoryRetrySwipeSwitchAndDeleteFollowSwipeCardChanges(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut, withAnnScenario(""))
	a.Model.Queue("memory", sceneWithChanges(
		[]string{"Ann"},
		memFirstEntry,
		scenarioChange("Ann", "Test scenario.", "First cut scenario.", 1),
	)).Queue("narration", mock.Reply{Text: "You look around."})

	cut1Calls := callsOfAction(a, "look")
	cut1IDs := transcribedIDs(a, ofKind(t, cut1Calls, "memory"))
	cut2Msg := cut1IDs[len(cut1IDs)-1] + 1

	padStory(a, len(a.Rows()), memNextCutPadding)
	a.Model.Queue("memory",
		sceneWithChanges([]string{"Ann"}, memSecondEntry, scenarioChange("Ann", "First cut scenario.", "Second cut swipe zero.", cut2Msg)),
		sceneWithChanges([]string{"Ann"}, memThirdEntry, scenarioChange("Ann", "First cut scenario.", "Second cut swipe one.", cut2Msg)),
		sceneReply(memNextEntry),
	).Queue("narration",
		mock.Reply{Text: "You wait."},
		mock.Reply{Text: "You wait again."},
		mock.Reply{Text: memNextNarr},
		mock.Reply{Text: "After delete."},
	)

	callsOfAction(a, "wait")

	seen := len(a.Model.Requests())
	if code := postOnLastMessage(a, "/swipe/new"); code != 200 {
		t.Fatalf("POST /swipe/new = %d, want 200", code)
	}
	a.Done()
	retryPrompt := reqUserPrompt(ofKind(t, callsSince(a, seen), "narration"))
	if !strings.Contains(retryPrompt, "Scenario: Second cut swipe one.") || strings.Contains(retryPrompt, "Second cut swipe zero.") {
		t.Fatalf("retry prompt did not replace swipe 0 card change:\n%s", retryPrompt)
	}

	msgID, idx := switchTarget(t, a.Screen("story-log"))
	if idx != 0 {
		t.Fatalf("switch index = %d, want 0", idx)
	}
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/%d", msgID, idx), nil); rec.Code != 200 {
		t.Fatalf("swipe switch = %d %s", rec.Code, rec.Body)
	}
	afterSwitch := callsOfAction(a, memInputShorterThanStandIn)
	if got := kindsOf(afterSwitch); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("after switch calls = %v, want [narration quantifier]", got)
	}
	switchPrompt := reqUserPrompt(ofKind(t, afterSwitch, "narration"))
	if !strings.Contains(switchPrompt, "Scenario: Second cut swipe zero.") {
		t.Fatalf("swipe switch did not restore swipe 0 card change:\n%s", switchPrompt)
	}

	for range 4 {
		if code := postOnLastMessage(a, "/history/delete"); code != 200 {
			t.Fatalf("POST /history/delete = %d, want 200", code)
		}
	}
	afterDelete := callsOfAction(a, "step back")
	deletePrompt := reqUserPrompt(ofKind(t, afterDelete, "narration"))
	if !strings.Contains(deletePrompt, "Scenario: First cut scenario.") || strings.Contains(deletePrompt, "Second cut") {
		t.Fatalf("after delete prompt did not restore first cut change:\n%s", deletePrompt)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 41
func TestStoryMemorySplitCutChainsCardChangesIntoSecondWriterCall(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeSplitting, withAnnScenario(""))
	a.Model.Queue("memory",
		sceneWithChanges([]string{"Ann"}, memFirstEntry, scenarioChange("Ann", "Test scenario.", "Mid-cut scenario from call 1.", 1)),
		sceneReply(memSecondEntry),
	).Queue("narration", mock.Reply{Text: "You look around."})

	calls := callsOfAction(a, "look")
	writers := writerCalls(calls)
	if len(writers) != 2 {
		t.Fatalf("writers = %d, want 2 (%v)", len(writers), kindsOf(calls))
	}
	secondWriter := reqUserPrompt(writers[1])
	charCards, ok := betweenTags(secondWriter, "<CharacterCards>\n", "\n</CharacterCards>")
	if !ok || !strings.Contains(charCards, "Scenario: Mid-cut scenario from call 1.") || strings.Contains(charCards, "Scenario: Test scenario.") {
		t.Fatalf("second writer <CharacterCards> missing chained change:\n%s", charCards)
	}
	cardsBlock, ok := betweenTags(secondWriter, "<Cards>\n", "\n</Cards>")
	if !ok || !strings.Contains(cardsBlock, "Scenario: Mid-cut scenario from call 1.") || strings.Contains(cardsBlock, "Scenario: Test scenario.") {
		t.Fatalf("second writer <Cards> missing chained change:\n%s", cardsBlock)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 42
func TestStoryMemoryTry2CardRefusalKeepsEntriesAndAbsentCharacterChangeDrops(t *testing.T) {
	t.Parallel()
	absentApp := newStoryMemoryApp(t, memShapeOneCut, withAnnScenario(""))
	absentApp.Model.Queue("memory", sceneWithChanges(
		[]string{"Amy"},
		memFirstEntry,
		scenarioChange("Ann", "Test scenario.", "Should drop silently.", 1),
	)).Queue("narration", mock.Reply{Text: "You look around."})

	absentCalls := callsOfAction(absentApp, "look")
	if got := kindsOf(absentCalls); !slices.Equal(got, []string{"memory", "narration", "quantifier"}) {
		t.Fatalf("absent character calls = %v, want [memory narration quantifier]", got)
	}
	absentNarr := reqUserPrompt(ofKind(t, absentCalls, "narration"))
	if !strings.Contains(absentNarr, "Scenario: Test scenario.") || !strings.Contains(absentNarr, memFirstEntry) {
		t.Fatalf("absent character cut did not keep entry and unchanged card:\n%s", absentNarr)
	}

	invalidReply := sceneWithChanges(
		[]string{"Ann"},
		memFirstEntry,
		scenarioChange("Ann", "passage missing from card", "Should fail.", 1),
	)
	refusedApp := newStoryMemoryApp(t, memShapeOneCut, withAnnScenario(""))
	refusedApp.Model.Queue("memory", invalidReply, invalidReply).
		Queue("narration", mock.Reply{Text: "You look around."})

	refusedCalls := callsOfAction(refusedApp, "look")
	if got := len(writerCalls(refusedCalls)); got != 2 {
		t.Fatalf("writer tries = %d, want 2 (%v)", got, kindsOf(refusedCalls))
	}
	refusedNarr := reqUserPrompt(ofKind(t, refusedCalls, "narration"))
	if !strings.Contains(refusedNarr, memFirstEntry) {
		t.Fatalf("valid memory entry lost on try-2 card refusal:\n%s", refusedNarr)
	}
	if !strings.Contains(refusedNarr, "Scenario: Test scenario.") {
		t.Fatalf("cards mutated after try-2 card refusal:\n%s", refusedNarr)
	}

	banner := refusedApp.Screen("failure-banner")
	if !strings.Contains(banner, "Story memory") || !strings.Contains(banner, "degraded") {
		t.Fatalf("failure-banner missing degraded Story memory role:\n%s", banner)
	}
	var storyMemCalls int
	var hasRefusalRecord bool
	for _, row := range refusedApp.CallsOf(failure.StoryMemory) {
		storyMemCalls++
		record := refusedApp.Get(fmt.Sprintf("/fragment/llm-messages/%d", row.ID))
		if record.Code != 200 {
			t.Fatalf("GET /fragment/llm-messages/%d = %d %s", row.ID, record.Code, record.Body)
		}
		if body := record.Body.String(); strings.Contains(body, "Story memory") && strings.Contains(body, "card changes") {
			hasRefusalRecord = true
		}
	}
	if storyMemCalls != 2 || !hasRefusalRecord {
		t.Fatalf("llm-messages missing try-2 card-change refusal record (calls=%d, found=%v)", storyMemCalls, hasRefusalRecord)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 43
func TestStoryMemoryDelayedWriteAheadSkipsDuplicateChangesAndAuthorEditConflictStaysSafe(t *testing.T) {
	t.Parallel()
	assertInputsHoldTheirSizes(t)
	a := newStoryMemoryApp(t, memShapeNearACut, withAnnScenario(""))
	waGate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Text: "Mara nods."},
		mock.Reply{Text: "Next Message."},
	).Queue("memory",
		mock.Reply{Text: sceneWithChanges([]string{"Ann"}, memFirstEntry, relationshipChange("Ann", "Amy", "Late duplicate write ahead.", 1)).Text, Gate: waGate},
		sceneWithChanges([]string{"Ann"}, memSecondEntry, relationshipChange("Ann", "Amy", "Saved by second job.", 1)),
	)

	openingID := a.Rows()[0].ID
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveCardChanges(openingID, 0, []story.NewCardChange{{
			Origin:          story.OriginMemoryWriter,
			SourceMessageID: openingID,
			TargetKind:      story.CardCharacter,
			TargetID:        "ann",
			TargetName:      "Ann",
			Field:           story.FieldScenario,
			ReplacedText:    "passage removed by author",
			NewText:         "stale",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	a.Act("look")
	for a.RequestsOf("memory") == 0 {
		<-a.Model.Started()
	}

	rec := a.Post("/action", harness.Command(memInputLongerThanStandIn))
	if rec.Code != 200 {
		t.Fatalf("second POST /action = %d %s", rec.Code, rec.Body)
	}
	a.WaitForMemoryEntry(memSecondEntry)

	close(waGate)
	a.Done()

	third := callsOfAction(a, "nod cleanly")
	prompt := reqUserPrompt(ofKind(t, third, "narration"))
	if strings.Contains(prompt, "stale") {
		t.Fatalf("stale scenario change leaked into prompt:\n%s", prompt)
	}
	if !strings.Contains(prompt, "Scenario: Test scenario.") {
		t.Fatalf("author scenario missing:\n%s", prompt)
	}
	const wantRel = "- Amy: Saved by second job."
	if got := strings.Count(prompt, wantRel); got != 1 {
		t.Fatalf("count(%q) = %d, want 1:\n%s", wantRel, got, prompt)
	}
	if strings.Contains(prompt, "Late duplicate write ahead.") {
		t.Fatalf("delayed write-ahead card change was not skipped:\n%s", prompt)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 44
func TestStoryMemoryImpersonateJobHoldsSendDuringWriteAhead(t *testing.T) {
	t.Parallel()
	a := newNearACutApp(t)
	waGate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Text: memInputLongerThanStandIn},
		mock.Reply{Text: "The room falls silent."},
	).Queue("memory", mock.Reply{Text: sceneReply(memFirstEntry).Text, Gate: waGate})

	a.Act("/impersonate")
	for a.RequestsOf("memory") == 0 {
		<-a.Model.Started()
	}

	refused := a.Post("/action", harness.Command("look"))
	if refused.Code != 409 {
		t.Fatalf("POST /action during Impersonate write-ahead = %d %s, want 409", refused.Code, refused.Body)
	}
	if !strings.Contains(refused.Body.String(), "Still thinking") {
		t.Fatalf("409 body missing %q: %s", "Still thinking", refused.Body)
	}
	if st := a.Status(); !strings.Contains(st, "Writing the story memory…") {
		t.Fatalf("status during Impersonate write-ahead = %s", st)
	}

	close(waGate)
	a.Done()

	accepted := a.Post("/action", harness.Command("look"))
	if accepted.Code != 200 {
		t.Fatalf("POST /action after Impersonate Job ended = %d %s, want 200", accepted.Code, accepted.Body)
	}
	a.Done()
}
