package scenarios_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func lastSwipeCount(t *testing.T, a *harness.App) int {
	t.Helper()
	return a.Last().SwipeCount
}

func firstDraftID(t *testing.T, a *harness.App, msgID ident.MessageID) ident.DraftID {
	t.Helper()
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, msgID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rp.Requests) == 0 || rp.Requests[0].Draft == nil {
		t.Fatalf("message %d has no draft: %+v", msgID, rp)
	}
	return rp.Requests[0].Draft.ID
}

// [docs/specs/story_memory.md] SCENARIO: 28
func TestStoryMemoryDraftCallShowsRetryEntriesAndOwnSwipeEntries(t *testing.T) {
	t.Parallel()
	a := storyAfterTwoCuts(t, nil)
	lastID := a.Last().ID
	seen := len(a.Model.Requests())

	a.Model.Queue("narration", mock.Reply{Text: "Shortened narration."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Shorter"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	calls := callsSince(a, seen)
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration"}) {
		t.Fatalf("draft calls = %v, want [narration] (no writer call)", got)
	}
	draftPrompt := reqUserPrompt(calls[0])
	blockAt := strings.Index(draftPrompt, "<StoryMemory>")
	historyAt := strings.Index(draftPrompt, "<LatestMessage>")
	if blockAt < 0 || historyAt < 0 || blockAt >= historyAt {
		t.Fatalf("expected <StoryMemory> before history:\n%s", draftPrompt)
	}
	block, ok := narratorMemoryBlock(calls[0])
	if !ok {
		t.Fatal("expected <StoryMemory> block in Draft prompt")
	}
	assertInOrder(t, block, memFirstEntry, memSecondEntry)
}

// [docs/specs/story_memory.md] SCENARIO: 29
func TestStoryMemoryDraftJobWritesCutEntriesFirstAndNextActionShowsThem(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut)
	lastID := a.Last().ID
	seen := len(a.Model.Requests())

	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "Drafted scene."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Shorter"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	calls := callsSince(a, seen)
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "narration"}) {
		t.Fatalf("draft job calls = %v, want [memory narration]", got)
	}
	covered := transcribedIDs(a, calls[0])
	if len(covered) == 0 {
		t.Fatal("expected writer call to cover dropped Messages")
	}
	block, ok := narratorMemoryBlock(calls[1])
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("draft prompt missing new memory entry: ok=%v block=%q", ok, block)
	}
	if swipes := lastSwipeCount(t, a); swipes != 1 {
		t.Fatalf("last narration swipes = %d, want 1", swipes)
	}

	nextSeen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Next beat."})
	a.Run(memInputShorterThanStandIn)
	nextCalls := callsSince(a, nextSeen)
	for _, w := range writerCalls(nextCalls) {
		for _, id := range transcribedIDs(a, w) {
			if slices.Contains(covered, id) {
				t.Fatalf("next Action re-ran writer for already covered message #%d", id)
			}
		}
	}
	nextBlock, ok := narratorMemoryBlock(ofKind(t, nextCalls, "narration"))
	if !ok || !strings.Contains(nextBlock, memFirstEntry) {
		t.Fatalf("next Action missing Draft job memory entry: ok=%v block=%q", ok, nextBlock)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 30
func TestStoryMemoryDraftUseShowsSourceSwipeEntriesWithNoWriterCall(t *testing.T) {
	t.Parallel()
	a, _ := storyAfterOneCut(t, nil)
	lastID := a.Last().ID

	a.Model.Queue("narration", mock.Reply{Text: "Drafted scene."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Shorter"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	draftID := firstDraftID(t, a, lastID)

	useSeen := len(a.Model.Requests())
	if rec := a.Post("/rewrite/use", url.Values{"message": {fmt.Sprint(lastID)}, "draft": {fmt.Sprint(draftID)}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite/use = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	if got := kindsOf(callsSince(a, useSeen)); !slices.Equal(got, []string{"quantifier"}) {
		t.Fatalf("use draft calls = %v, want [quantifier]", got)
	}

	nextSeen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "After use."})
	a.Run(memInputShorterThanStandIn)
	nextCalls := callsSince(a, nextSeen)
	if len(writerCallsBeforeNarration(t, nextCalls)) != 0 {
		t.Fatalf("expected no writer call before narration: %v", kindsOf(nextCalls))
	}
	block, ok := narratorMemoryBlock(ofKind(t, nextCalls, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("next Action missing source swipe entry: ok=%v block=%q", ok, block)
	}
}

// writeAheadNarrationTokens sits between (2000 - StandInInputTokens) and 2000 so one
// write-ahead call covers the Narration itself.
const writeAheadNarrationTokens = 1800

func textOfTokens(needle string) string {
	var b strings.Builder
	for prompt.MessageTokens(b.String()) < writeAheadNarrationTokens {
		b.WriteString(needle)
	}
	return b.String()
}

// [docs/specs/story_memory.md] SCENARIO: 31
func TestStoryMemoryDraftUseDropsOwnMessageEntryAndRewritesAheadWithDraft(t *testing.T) {
	t.Parallel()
	assertInputsHoldTheirSizes(t)
	a := newStoryMemoryApp(t, memShape{window: memWideWindow, history: 2000, padding: 0})
	origNeedle := "ORIGINAL-SWIPE-NEEDLE "
	draftNeedle := "REWRITTEN-DRAFT-NEEDLE "
	longOrig := textOfTokens(origNeedle)
	longDraft := textOfTokens(draftNeedle)

	a.Model.Queue("narration", mock.Reply{Text: longOrig}).
		Queue("memory", sceneReply(memFirstEntry), sceneReply(memSecondEntry))
	firstCalls := callsOfAction(a, "look")
	if got := kindsOf(firstCalls); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("first action calls = %v, want [narration quantifier memory]", got)
	}
	lastID := a.Last().ID
	if !slices.Contains(transcribedIDs(a, ofKind(t, firstCalls, "memory")), lastID) {
		t.Fatalf("expected write-ahead entry to cover last narration #%d", lastID)
	}

	a.Model.Queue("narration", mock.Reply{Text: longDraft})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Keep length"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	draftID := firstDraftID(t, a, lastID)
	requests := a.Model.Requests()
	if got := reqUserPrompt(requests[len(requests)-1]); strings.Contains(got, memFirstEntry) {
		t.Fatalf("Draft prompt holds the entry that covers the Narration itself:\n%s", got[:min(len(got), 500)])
	}

	useSeen := len(a.Model.Requests())
	if rec := a.Post("/rewrite/use", url.Values{"message": {fmt.Sprint(lastID)}, "draft": {fmt.Sprint(draftID)}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite/use = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	useCalls := callsSince(a, useSeen)
	if got := kindsOf(useCalls); !slices.Equal(got, []string{"quantifier", "memory"}) {
		t.Fatalf("use draft calls = %v, want [quantifier memory]", got)
	}
	writerPrompt := reqUserPrompt(useCalls[1])
	if !strings.Contains(writerPrompt, draftNeedle) || strings.Contains(writerPrompt, origNeedle) {
		t.Fatalf("write-ahead writer prompt must hold Draft and not first swipe text:\n%s", writerPrompt[:min(len(writerPrompt), 500)])
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", lastID), nil); rec.Code != 200 {
		t.Fatalf("switch back to swipe 0 = %d %s", rec.Code, rec.Body)
	}
	nextSeen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Back on swipe zero."})
	a.Run(memInputShorterThanStandIn)
	nextBlock, ok := narratorMemoryBlock(ofKind(t, callsSince(a, nextSeen), "narration"))
	if !ok || !strings.Contains(nextBlock, memFirstEntry) || strings.Contains(nextBlock, memSecondEntry) {
		t.Fatalf("after switching back to swipe 0, block = (%q, %v), want only %q", nextBlock, ok, memFirstEntry)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 32
func TestStoryMemoryStopDuringDraftJobWriterKeepsEarlierCalls(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeSplitting)
	lastID := a.Last().ID
	secondGate := make(chan struct{})
	a.Model.Queue("memory",
		sceneReply(memFirstEntry),
		mock.Reply{Text: sceneReply(memSecondEntry).Text, Gate: secondGate},
	)
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Shorter"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	<-a.Model.Started()
	<-a.Model.Started()

	status := a.Status()
	if !strings.Contains(status, "Writing the story memory…") {
		t.Fatalf("status during Draft memory writer = %s", status)
	}
	panelRec := a.Get(fmt.Sprintf("/screen?parts=rewrite-panel&rewrite_message=%d", lastID))
	if panelRec.Code != 200 || !strings.Contains(panelRec.Body.String(), "rewrite-pending") {
		t.Fatalf("panel during Draft memory writer = %d %s", panelRec.Code, panelRec.Body)
	}

	stop := a.Post("/status/reset-busy", nil)
	if stop.Code != 200 || stop.Body.String() != "reset" {
		t.Fatalf("POST /status/reset-busy = %d %q", stop.Code, stop.Body)
	}
	close(secondGate)
	a.WaitFor(func() bool {
		return len(a.Model.Requests()) >= 2 && a.Get("/debug/is_busy").Body.String() == "false"
	})
	a.Done()

	if swipes := lastSwipeCount(t, a); swipes != 1 {
		t.Fatalf("last narration swipes = %d, want 1", swipes)
	}
	panelAfter := a.Get(fmt.Sprintf("/screen?parts=rewrite-panel&rewrite_message=%d", lastID)).Body.String()
	if !strings.Contains(panelAfter, "Shorter") || strings.Contains(panelAfter, `class="rewrite-draft"`) || !strings.Contains(panelAfter, "rewrite-failed") {
		t.Fatalf("panel after Stop = %s", panelAfter)
	}
	shown, ok := nextActionShows(a)
	if !ok || !strings.Contains(shown, memFirstEntry) || strings.Contains(shown, memSecondEntry) {
		t.Fatalf("next Action block = (%q, %v), want only %q", shown, ok, memFirstEntry)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 40
func TestStoryMemoryDraftUsePreservesEarlierCardChangeAndDropsOwnSceneChange(t *testing.T) {
	t.Parallel()
	assertInputsHoldTheirSizes(t)
	a := newStoryMemoryApp(t, memShape{window: memWideWindow, history: 2000, padding: 0}, withAnnScenario("Hero starts cold."))
	origNeedle := "ORIG-CARD-NEEDLE "
	draftNeedle := "DRAFT-CARD-NEEDLE "
	longFirst := textOfTokens("FIRST-SCENE-NEEDLE ")
	longOrig := textOfTokens(origNeedle)
	longDraft := textOfTokens(draftNeedle)

	a.Model.Queue("narration", mock.Reply{Text: longFirst}).
		Queue("memory", sceneWithChanges([]string{"Ann"}, memFirstEntry, scenarioChange("Ann", "Test scenario.", "Earlier scenario kept.", 1)))
	firstCalls := callsOfAction(a, "first")
	if got := kindsOf(firstCalls); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("first action calls = %v, want [narration quantifier memory]", got)
	}
	firstLastID := a.Last().ID
	if !slices.Contains(transcribedIDs(a, ofKind(t, firstCalls, "memory")), firstLastID) {
		t.Fatalf("expected scene 1 write-ahead to cover #%d", firstLastID)
	}

	// Action 2 writes a second scene covering the new last Narration (#5) with its own card change
	// anchored on scene 2's Input (secondNarrID - 1 < secondNarrID, still inside scene 2's entry).
	// Note the second message ID after Action 1 is firstLastID+2 (Input is +1, Narration is +2).
	secondNarrID := firstLastID + 2
	a.Model.Queue("narration", mock.Reply{Text: longOrig}).
		Queue("memory", sceneWithChanges([]string{"Ann"}, memSecondEntry, relationshipChange("Ann", "Amy", "Own scene bond dropped.", secondNarrID-1)))
	secondCalls := callsOfAction(a, "second")
	if got := kindsOf(secondCalls); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("second action calls = %v, want [narration quantifier memory]", got)
	}
	lastID := a.Last().ID
	if lastID != secondNarrID || !slices.Contains(transcribedIDs(a, ofKind(t, secondCalls, "memory")), lastID) {
		t.Fatalf("expected scene 2 write-ahead to cover #%d (predicted %d)", lastID, secondNarrID)
	}

	a.Model.Queue("narration", mock.Reply{Text: longDraft})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Keep length"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	draftID := firstDraftID(t, a, lastID)

	useSeen := len(a.Model.Requests())
	a.Model.Queue("memory", sceneWithChanges([]string{"Ann"}, memThirdEntry))
	if rec := a.Post("/rewrite/use", url.Values{"message": {fmt.Sprint(lastID)}, "draft": {fmt.Sprint(draftID)}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite/use = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	useCalls := callsSince(a, useSeen)
	if got := kindsOf(useCalls); !slices.Equal(got, []string{"quantifier", "memory"}) {
		t.Fatalf("use draft calls = %v, want [quantifier memory]", got)
	}
	writerPrompt := reqUserPrompt(useCalls[1])
	if !strings.Contains(writerPrompt, draftNeedle) || strings.Contains(writerPrompt, origNeedle) {
		t.Fatalf("write-ahead writer prompt must hold Draft and not original swipe:\n%s", writerPrompt[:min(len(writerPrompt), 500)])
	}
	card, err := a.Reader.GameCharacterCard(t.Context(), a.Game, story.CardCharacter, "ann")
	if err != nil {
		t.Fatal(err)
	}
	var scenarioOK bool
	for _, f := range card.Fields {
		if f.Field == story.FieldScenario && f.EffectiveText == "Earlier scenario kept." &&
			len(f.AppliedStoryChanges) == 1 && f.AppliedStoryChanges[0].NewText == "Earlier scenario kept." {
			scenarioOK = true
		}
	}
	if !scenarioOK {
		t.Fatalf("expected Earlier scenario kept. applied on Ann, got %+v", card.Fields)
	}
	for _, r := range card.Relationships {
		if r.PartnerKind == story.CardPersona || len(r.AppliedStoryChanges) > 0 {
			t.Fatalf("expected dropped own-scene relationship change, got %+v", r)
		}
	}
	if hist := a.Screen("story-history&history_page=1"); !strings.Contains(hist, "Earlier scenario kept.") || strings.Contains(hist, "Own scene bond dropped.") {
		t.Fatalf("story-history = %s", hist)
	}
}

func rewritePanelDoesNotShowPendingDuringActionMemoryWriter(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeNearACut)
	lastID := a.Last().ID
	a.Model.Queue("narration", mock.Reply{Text: "Drafted line."})
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"Shorter"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	// Drain Model.Started from earlier Rewrite before starting an Action that hits memoryBefore.
	for len(a.Model.Started()) > 0 {
		<-a.Model.Started()
	}
	memGate := make(chan struct{})
	a.Model.Queue("memory", mock.Reply{Text: sceneReply(memFirstEntry).Text, Gate: memGate}).
		Queue("narration", mock.Reply{Text: "Next beat."})
	if rec := a.Post("/action", url.Values{"command": {strings.Repeat("word ", 1200)}}); rec.Code != 200 {
		t.Fatalf("POST /action = %d %s", rec.Code, rec.Body)
	}
	<-a.Model.Started()

	status := a.Status()
	if !strings.Contains(status, "Writing the story memory…") {
		t.Fatalf("status during Action memory writer = %s", status)
	}
	panelRec := a.Get(fmt.Sprintf("/screen?parts=rewrite-panel&rewrite_message=%d", lastID))
	if panelRec.Code != 200 {
		t.Fatalf("panel during Action memory writer = %d %s", panelRec.Code, panelRec.Body)
	}
	body := panelRec.Body.String()
	if strings.Contains(body, "rewrite-pending") || strings.Contains(body, "Writing a Draft…") {
		t.Fatalf("RewritePanel must not render pending draft during non-Draft memory writer: %s", body)
	}

	close(memGate)
	a.Done()
}
