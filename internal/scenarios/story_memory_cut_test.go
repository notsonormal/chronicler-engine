package scenarios_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/story_memory.md] SCENARIO: 1
func TestStoryMemoryCutWritesEntryBeforeNarrationAndShowsOpeningAndEntries(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut)
	a.Model.Queue("memory", sceneReply(memFirstEntry), sceneReply(memSecondEntry)).
		Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You wait."})

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "narration", "quantifier"}) {
		t.Fatalf("calls = %v, want [memory narration quantifier]", got)
	}
	writer := ofKind(t, calls, "memory")
	narrationPrompt := reqUserPrompt(ofKind(t, calls, "narration"))
	leaving := transcribedIDs(a, writer)
	if len(leaving) == 0 {
		t.Fatal("expected Messages to leave history")
	}
	newestLeaving := leaving[len(leaving)-1]
	left := rowByID(t, a, newestLeaving)

	rows := a.Rows()
	var firstKeptText string
	for _, r := range rows {
		if r.ID > newestLeaving && strings.Contains(narrationPrompt, r.Text) {
			firstKeptText = r.Text
			break
		}
	}
	if firstKeptText == "" {
		t.Fatalf("expected a kept Message in narrator prompt after #%d", newestLeaving)
	}
	if !strings.Contains(reqUserPrompt(writer), left.Text) {
		t.Fatalf("writer prompt missing leaving Message #%d:\n%s", newestLeaving, reqUserPrompt(writer))
	}
	blockAt := strings.Index(narrationPrompt, "<StoryMemory>")
	historyAt := strings.Index(narrationPrompt, firstKeptText)
	if blockAt < 0 || historyAt < 0 || blockAt >= historyAt {
		t.Fatalf("expected <StoryMemory> before history (blockAt=%d historyAt=%d)", blockAt, historyAt)
	}
	block, ok := betweenTags(narrationPrompt, "<StoryMemory>\n", "</StoryMemory>")
	if !ok {
		t.Fatal("expected <StoryMemory> block")
	}
	wantOpening := fmt.Sprintf("<Opening>\n%s\n</Opening>", rows[0].Text)
	if !strings.HasPrefix(block, wantOpening) {
		t.Fatalf("block must start with opening %q:\n%s", wantOpening, block)
	}
	entriesBlock, ok := betweenTags(block, "<MemoryEntries>\n", "\n</MemoryEntries>")
	if !ok || !strings.Contains(entriesBlock, memFirstEntry) {
		t.Fatalf("<MemoryEntries> missing %q:\n%s", memFirstEntry, block)
	}
	wantEntry := fmt.Sprintf("[#%d-#%d] Day 1, evening. The inn. Took part: Ann.\n%s", leaving[0], newestLeaving, memFirstEntry)
	if !strings.Contains(entriesBlock, wantEntry) {
		t.Fatalf("<MemoryEntries> missing %q:\n%s", wantEntry, block)
	}
	if strings.Contains(narrationPrompt, left.Text) {
		t.Fatalf("narrator prompt unexpectedly holds left Message #%d", newestLeaving)
	}
	if len(rows) != 1+memShapeOneCut.padding+2 {
		t.Fatalf("story row count = %d, want %d", len(rows), 1+memShapeOneCut.padding+2)
	}

	padStory(a, len(rows), memNextCutPadding)
	second := ofKind(t, callsOfAction(a, "wait"), "memory")
	prev, ok := writerPreviousEntry(second)
	wantPrefix := fmt.Sprintf("[#%d-#%d]", leaving[0], newestLeaving)
	if !ok || !strings.HasPrefix(prev, wantPrefix) || !strings.Contains(prev, memFirstEntry) {
		t.Fatalf("previous entry = (%q, %v), want prefix %q and %q", prev, ok, wantPrefix, memFirstEntry)
	}
	secondIDs := transcribedIDs(a, second)
	if len(secondIDs) == 0 || secondIDs[0] != newestLeaving+1 {
		t.Fatalf("second writer ids = %v, want start at #%d", secondIDs, newestLeaving+1)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 2
func TestStoryMemoryActionWithNoUncoveredCutReusesBlockWithoutWriterCall(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut)
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You wait."}, mock.Reply{Text: "You listen."})

	cut := callsOfAction(a, "look")
	if got := kindsOf(cut); !slices.Equal(got, []string{"memory", "narration", "quantifier"}) {
		t.Fatalf("first cut calls = %v, want [memory narration quantifier]", got)
	}
	blockOfCut, ok := narratorMemoryBlock(ofKind(t, cut, "narration"))
	if !ok || !strings.Contains(blockOfCut, memFirstEntry) {
		t.Fatalf("first cut block = (%q, %v)", blockOfCut, ok)
	}

	waitCalls := callsOfAction(a, "wait")
	if got := kindsOf(waitCalls); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("wait calls = %v, want [narration quantifier]", got)
	}
	waitBlock, ok := narratorMemoryBlock(ofKind(t, waitCalls, "narration"))
	if !ok || waitBlock != blockOfCut {
		t.Fatalf("wait block mismatch:\ngot:  %q\nwant: %q", waitBlock, blockOfCut)
	}

	listenCalls := callsOfAction(a, "listen")
	if got := kindsOf(listenCalls); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("listen calls = %v, want [narration quantifier]", got)
	}
	listenBlock, ok := narratorMemoryBlock(ofKind(t, listenCalls, "narration"))
	if !ok || listenBlock != waitBlock {
		t.Fatalf("listen block mismatch:\ngot:  %q\nwant: %q", listenBlock, waitBlock)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 3
func TestStoryMemoryLaterCutSuppliesPreviousEntryAndOnlyUncoveredMessages(t *testing.T) {
	t.Parallel()
	a, covered := storyAfterOneCut(t, func(m *mock.Model) {
		m.Queue("memory", sceneReply(memSecondEntry)).
			Queue("narration", mock.Reply{Text: "You look again."})
	})
	padStory(a, len(a.Rows()), memNextCutPadding)

	calls := callsOfAction(a, "look")
	writer := ofKind(t, calls, "memory")
	prev, ok := writerPreviousEntry(writer)
	if !ok || !strings.Contains(prev, memFirstEntry) {
		t.Fatalf("writer previous entry = (%q, %v), want %q", prev, ok, memFirstEntry)
	}
	leaving := transcribedIDs(a, writer)
	if len(leaving) == 0 || leaving[0] != covered+1 {
		t.Fatalf("leaving ids = %v, want start at #%d", leaving, covered+1)
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok {
		t.Fatal("expected <StoryMemory> block")
	}
	assertInOrder(t, block, memFirstEntry, memSecondEntry)
}

// [docs/specs/story_memory.md] SCENARIO: 4
func TestStoryMemoryWriterUsesConnectionMaxOutputTokensAndNamesGame(t *testing.T) {
	t.Parallel()
	const maxOut = 700
	if maxOut >= settings.DefaultMaxOutputTokens {
		t.Fatalf("test requires maxOut (%d) < default (%d)", maxOut, settings.DefaultMaxOutputTokens)
	}
	a := newStoryMemoryApp(t, memShapeOneCut, harness.WithConnection(func(c *settings.Connection) {
		c.MaxContextTokens = memShapeOneCut.window
		c.MaxHistoryTokens = memShapeOneCut.history
		c.MaxOutputTokens = maxOut
	}))
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "You look around."})

	capped := ofKind(t, callsOfAction(a, "look"), "memory")
	if capped.MaxTokens != maxOut {
		t.Fatalf("writer MaxTokens = %d, want %d", capped.MaxTokens, maxOut)
	}
	if capped.GameID != a.Game {
		t.Fatalf("writer GameID = %d, want %d", capped.GameID, a.Game)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 5
func TestStoryMemoryWriterUsesDefaultMaxOutputTokensWhenUnset(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut)
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "You look around."})

	writer := ofKind(t, callsOfAction(a, "look"), "memory")
	if writer.MaxTokens != settings.DefaultMaxOutputTokens {
		t.Fatalf("writer MaxTokens = %d, want default %d", writer.MaxTokens, settings.DefaultMaxOutputTokens)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 6
func TestStoryMemoryOneCutWritesAtMostOneHistorySpace(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeLong)
	a.Model.Queue("memory",
		sceneReply(memFirstEntry),
		sceneReply(memSecondEntry),
		sceneReply(memThirdEntry),
		sceneReply(memNextEntry),
	).Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You wait."})

	calls := callsOfAction(a, "look")
	rows := a.Rows()
	var given []ident.MessageID
	for _, w := range writerCallsBeforeNarration(t, calls) {
		given = append(given, transcribedIDs(a, w)...)
	}
	if len(given) == 0 {
		t.Fatal("expected writer calls before narration")
	}
	for i, id := range given {
		if rows[i].ID != id {
			t.Fatalf("writer must get oldest Messages in order: rows[%d]=#%d got #%d", i, rows[i].ID, id)
		}
	}
	cutCovers := given[len(given)-1]
	narrationPrompt := reqUserPrompt(ofKind(t, calls, "narration"))
	firstLeftOut := rowByID(t, a, cutCovers+1)
	if strings.Contains(narrationPrompt, firstLeftOut.Text) {
		t.Fatalf("narrator prompt unexpectedly holds #%d which left history", firstLeftOut.ID)
	}

	writers := writerCalls(calls)
	var covered ident.MessageID
	for _, w := range writers {
		ids := transcribedIDs(a, w)
		callTokens := 0
		for _, id := range ids {
			callTokens += cutTokensOf(rowByID(t, a, id))
			if id > covered {
				covered = id
			}
		}
		if callTokens > prompt.MemoryWriterCallTokens {
			t.Fatalf("writer call holds %d tokens > %d", callTokens, prompt.MemoryWriterCallTokens)
		}
		reqTokens := prompt.EstimateTokens(reqSystemPrompt(w)) + prompt.EstimateTokens(reqUserPrompt(w)) + w.MaxTokens
		if reqTokens > memShapeLong.window {
			t.Fatalf("writer request + max_tokens = %d exceeds window %d", reqTokens, memShapeLong.window)
		}
	}
	if covered == 0 {
		t.Fatal("expected writers to cover Messages")
	}

	second := ofKind(t, callsOfAction(a, "wait"), "memory")
	secondIDs := transcribedIDs(a, second)
	if len(secondIDs) == 0 || secondIDs[0] != covered+1 {
		t.Fatalf("second action writer starts at %v, want #%d", secondIDs, covered+1)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 7
func TestStoryMemorySplittingCutMakesSequentialWriterCallsBeforeNarration(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeSplitting)
	a.Model.Queue("memory", sceneReply(memFirstEntry), sceneReply(memSecondEntry)).
		Queue("narration", mock.Reply{Text: "You look around."})

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "memory", "narration", "quantifier"}) {
		t.Fatalf("calls = %v, want [memory memory narration quantifier]", got)
	}
	writers := writerCalls(calls)
	first := transcribedIDs(a, writers[0])
	second := transcribedIDs(a, writers[1])
	firstTokens, secondTokens := 0, 0
	for _, id := range first {
		firstTokens += cutTokensOf(rowByID(t, a, id))
	}
	for _, id := range second {
		secondTokens += cutTokensOf(rowByID(t, a, id))
	}
	if firstTokens > prompt.MemoryWriterCallTokens || secondTokens > prompt.MemoryWriterCallTokens {
		t.Fatalf("call tokens (%d, %d) exceed %d", firstTokens, secondTokens, prompt.MemoryWriterCallTokens)
	}
	if firstTokens+cutTokensOf(rowByID(t, a, second[0])) <= prompt.MemoryWriterCallTokens {
		t.Fatalf("first call was not full: %d + next <= %d", firstTokens, prompt.MemoryWriterCallTokens)
	}
	if first[len(first)-1]+1 != second[0] {
		t.Fatalf("gap between split calls: first ends #%d, second starts #%d", first[len(first)-1], second[0])
	}
	if _, hasPrev := writerPreviousEntry(writers[0]); hasPrev {
		t.Fatal("first writer call must have no previous entry")
	}
	prev, ok := writerPreviousEntry(writers[1])
	wantPrefix := fmt.Sprintf("[#%d-#%d]", first[0], first[len(first)-1])
	if !ok || !strings.HasPrefix(prev, wantPrefix) || !strings.Contains(prev, memFirstEntry) {
		t.Fatalf("second writer previous entry = (%q, %v), want prefix %q and %q", prev, ok, wantPrefix, memFirstEntry)
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok {
		t.Fatal("expected <StoryMemory> block")
	}
	assertInOrder(t, block, memFirstEntry, memSecondEntry)
}

// [docs/specs/story_memory.md] SCENARIO: 8
func TestStoryMemoryPartialSplitFailureKeepsEarlierEntriesAndRetriesLaterMessages(t *testing.T) {
	t.Parallel()
	failErr := errors.New("writer down")
	a := newStoryMemoryApp(t, memShapeSplitting)
	a.Model.Queue("memory",
		sceneReply(memFirstEntry),
		mock.Reply{Err: failErr},
		mock.Reply{Err: failErr},
		mock.Reply{Err: failErr},
		mock.Reply{Err: failErr},
		sceneReply(memSecondEntry),
	).Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "You wait."})

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "memory", "memory", "narration", "quantifier", "memory", "memory"}) {
		t.Fatalf("calls = %v", got)
	}
	failedCall := transcribedIDs(a, writerCalls(calls)[1])
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("narrator block missing first entry: ok=%v block=%q", ok, block)
	}
	if last := a.Last(); last.Text != "You look around." {
		t.Fatalf("last saved message = %q, want %q", last.Text, "You look around.")
	}
	assertMemoryFailureBanner(t, a)

	nextWriters := writerCalls(callsOfAction(a, "wait"))
	if len(nextWriters) == 0 {
		t.Fatal("expected writer call on next action")
	}
	prev, ok := writerPreviousEntry(nextWriters[0])
	if !ok || !strings.Contains(prev, memFirstEntry) {
		t.Fatalf("next writer previous entry = (%q, %v), want %q", prev, ok, memFirstEntry)
	}
	retried := transcribedIDs(a, nextWriters[0])
	if len(retried) == 0 || retried[0] != failedCall[0] {
		t.Fatalf("next writer starts at %v, want #%d", retried, failedCall[0])
	}
	for _, id := range failedCall {
		if !slices.Contains(retried, id) {
			t.Fatalf("retried call %v missing failed id #%d", retried, id)
		}
	}
}

// [docs/specs/story_memory.md] SCENARIO: 9
func TestStoryMemoryHistoryInsideSpaceMakesNoWriterCallAndShowsNoBlock(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeFitting)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: memNextNarr})

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("calls = %v, want [narration quantifier]", got)
	}
	if strings.Contains(reqUserPrompt(ofKind(t, calls, "narration")), "<StoryMemory>") {
		t.Fatal("narrator prompt unexpectedly holds <StoryMemory>")
	}
	if block, ok := nextActionShows(a); ok {
		t.Fatalf("next action unexpectedly shows <StoryMemory>: %q", block)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 10
func TestStoryMemoryWriterFailedOnceRetriesWithSamePrompt(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut)
	a.Model.Queue("memory", mock.Reply{Err: errors.New("transient error")}, sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "You look around."})

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "memory", "narration", "quantifier"}) {
		t.Fatalf("calls = %v, want [memory memory narration quantifier]", got)
	}
	tries := writerCalls(calls)
	if reqSystemPrompt(tries[0]) != reqSystemPrompt(tries[1]) || reqUserPrompt(tries[0]) != reqUserPrompt(tries[1]) {
		t.Fatal("retry prompt differs from first attempt")
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("narrator block = (%q, %v), want %q", block, ok, memFirstEntry)
	}
	if banner := a.Screen("failure-banner"); strings.Contains(banner, "Story memory") {
		t.Fatalf("failure-banner unexpectedly names Story memory: %s", banner)
	}
}

func assertJobContinuesAfterWriterFailsTwice(t *testing.T, a *harness.App, calls []ports.ModelRequest, wantNarration string) []ident.MessageID {
	t.Helper()
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "memory", "narration", "quantifier", "memory", "memory"}) {
		t.Fatalf("calls = %v, want [memory memory narration quantifier memory memory]", got)
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("narrator block = (%q, %v), want %q", block, ok, memFirstEntry)
	}
	if last := a.Last(); last.Text != wantNarration {
		t.Fatalf("last message = %q, want %q", last.Text, wantNarration)
	}
	return transcribedIDs(a, ofKind(t, calls, "memory"))
}

// [docs/specs/story_memory.md] SCENARIO: 11
func TestStoryMemoryWriterFailedTwiceKeepsEarlierEntriesAndRetriesMissedMessages(t *testing.T) {
	t.Parallel()
	failErr := errors.New("writer down")
	a, _ := storyAfterOneCut(t, func(m *mock.Model) {
		m.Queue("memory",
			mock.Reply{Err: failErr},
			mock.Reply{Err: failErr},
			mock.Reply{Err: failErr},
			mock.Reply{Err: failErr},
			sceneReply(memThirdEntry),
		).Queue("narration", mock.Reply{Text: "You look again."}, mock.Reply{Text: "You wait."})
	})
	padStory(a, len(a.Rows()), memNextCutPadding)

	calls := callsOfAction(a, "look")
	missed := assertJobContinuesAfterWriterFailsTwice(t, a, calls, "You look again.")
	assertMemoryFailureBanner(t, a)

	retry := ofKind(t, callsOfAction(a, "wait"), "memory")
	prev, ok := writerPreviousEntry(retry)
	if !ok || !strings.Contains(prev, memFirstEntry) {
		t.Fatalf("retry previous entry = (%q, %v), want %q", prev, ok, memFirstEntry)
	}
	retried := transcribedIDs(a, retry)
	for _, id := range missed {
		if !slices.Contains(retried, id) {
			t.Fatalf("retried call %v missing missed id #%d", retried, id)
		}
	}
}

// [docs/specs/story_memory.md] SCENARIO: 12
func TestStoryMemoryWriterCutOffAtOutputLimitTwiceKeepsEarlierEntries(t *testing.T) {
	t.Parallel()
	const cutOff = `{"entries": [{"from": 1, "to": 1, "time": "Day 2, mor`
	a, _ := storyAfterOneCut(t, func(m *mock.Model) {
		m.Queue("memory",
			mock.Reply{Text: cutOff, Cut: true},
			mock.Reply{Text: cutOff, Cut: true},
			mock.Reply{Text: cutOff, Cut: true},
			mock.Reply{Text: cutOff, Cut: true},
			sceneReply(memNextEntry),
		).Queue("narration", mock.Reply{Text: "You look again."}, mock.Reply{Text: memNextNarr})
	})
	padStory(a, len(a.Rows()), memNextCutPadding)

	calls := callsOfAction(a, "look")
	assertJobContinuesAfterWriterFailsTwice(t, a, calls, "You look again.")
	assertMemoryFailureBanner(t, a)

	shown, ok := nextActionShows(a)
	if !ok || !strings.Contains(shown, memFirstEntry) {
		t.Fatalf("next action block = (%q, %v), want %q", shown, ok, memFirstEntry)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 13
func TestStoryMemoryImpersonateShowsStoryMemory(t *testing.T) {
	t.Parallel()
	a, _ := storyAfterOneCut(t, func(m *mock.Model) {
		m.Queue("narration", mock.Reply{Text: "I wave to Ann."})
	})

	calls := callsOfAction(a, "/impersonate I wave")
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("impersonate calls = %v, want [narration quantifier]", got)
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("impersonate block = (%q, %v), want %q", block, ok, memFirstEntry)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 14
func TestStoryMemoryRetryShowsEntriesBeforeLastMessage(t *testing.T) {
	t.Parallel()
	a := storyAfterTwoCuts(t, func(m *mock.Model) {
		m.Queue("memory", sceneReply(memThirdEntry)).
			Queue("narration", mock.Reply{Text: "You wait, and wait."})
	})
	seen := len(a.Model.Requests())

	if code := postOnLastMessage(a, "/swipe/new"); code != 200 {
		t.Fatalf("POST /swipe/new = %d, want 200", code)
	}
	a.Done()

	calls := callsSince(a, seen)
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "narration", "quantifier"}) {
		t.Fatalf("retry calls = %v, want [memory narration quantifier]", got)
	}
	prev, ok := writerPreviousEntry(ofKind(t, calls, "memory"))
	if !ok || !strings.Contains(prev, memFirstEntry) || strings.Contains(prev, memSecondEntry) {
		t.Fatalf("retry writer previous entry = (%q, %v), want only %q", prev, ok, memFirstEntry)
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok {
		t.Fatal("expected <StoryMemory> block on retry")
	}
	assertInOrder(t, block, memFirstEntry, memThirdEntry)
	assertBlockLacks(t, block, memSecondEntry)
}

// [docs/specs/story_memory.md] SCENARIO: 15
func TestStoryMemorySwipeSwitchRestoresChosenSwipeEntries(t *testing.T) {
	t.Parallel()
	a := storyAfterTwoCuts(t, func(m *mock.Model) {
		m.Queue("memory", sceneReply(memThirdEntry), sceneReply(memNextEntry)).
			Queue("narration", mock.Reply{Text: "You wait, and wait."}, mock.Reply{Text: memNextNarr})
	})
	if code := postOnLastMessage(a, "/swipe/new"); code != 200 {
		t.Fatalf("POST /swipe/new = %d, want 200", code)
	}
	a.Done()

	msgID, index := switchTarget(t, a.Screen("story-log"))
	if index != 0 {
		t.Fatalf("switch index = %d, want 0", index)
	}
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/%d", msgID, index), nil); rec.Code != 200 {
		t.Fatalf("swipe switch = %d %s", rec.Code, rec.Body)
	}

	shown, ok := nextActionShows(a)
	if !ok {
		t.Fatal("expected <StoryMemory> block after swipe switch")
	}
	assertInOrder(t, shown, memFirstEntry, memSecondEntry)
	assertBlockLacks(t, shown, memThirdEntry)
}

// [docs/specs/story_memory.md] SCENARIO: 16
func TestStoryMemoryDeleteLastMessageRestoresOlderEntries(t *testing.T) {
	t.Parallel()
	a := storyAfterTwoCuts(t, func(m *mock.Model) {
		m.Queue("memory", sceneReply(memNextEntry)).
			Queue("narration", mock.Reply{Text: memNextNarr})
	})

	if code := postOnLastMessage(a, "/history/delete"); code != 200 {
		t.Fatalf("POST /history/delete = %d, want 200", code)
	}

	shown, ok := nextActionShows(a)
	if !ok || !strings.Contains(shown, memFirstEntry) {
		t.Fatalf("next action block = (%q, %v), want %q", shown, ok, memFirstEntry)
	}
	assertBlockLacks(t, shown, memSecondEntry)
}

// [docs/specs/story_memory.md] SCENARIO: 27
func TestStoryMemoryOpeningNarrationStripsImagesInWriterAndOpeningBlock(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Scenarios[0].Text = "You wake by the gate.\n\n![The gate](data/images/test/gate.png)\n\nThe smith waves."
	}))
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "You look around."})

	calls := callsOfAction(a, "look")
	writerPrompt := reqUserPrompt(ofKind(t, calls, "memory"))
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok {
		t.Fatal("expected <StoryMemory> block")
	}
	opening, ok := betweenTags(block, "<Opening>", "</Opening>")
	if !ok {
		t.Fatalf("expected <Opening> in block:\n%s", block)
	}
	for _, check := range []struct {
		place string
		text  string
	}{
		{"writer prompt", writerPrompt},
		{"<Opening>", opening},
	} {
		assertInOrder(t, check.text, "You wake by the gate.", "The smith waves.")
		if strings.Contains(check.text, "![") {
			t.Fatalf("%s unexpectedly holds image syntax:\n%s", check.place, check.text)
		}
	}
}

// [docs/specs/story_memory.md] SCENARIO: 18
func TestStoryMemoryIsWrittenForTheCutThatTheCurrentObjectiveMoves(t *testing.T) {
	t.Parallel()
	kinds := func(padding int, direction string, memory ...mock.Reply) []string {
		a := newStoryMemoryApp(t, memShape{window: 8192, padding: padding}, harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].Objectives = []world.Objective{{Key: "long", Direction: direction}}
		}))
		a.Model.Queue("memory", memory...)
		return kindsOf(callsOfAction(a, "I wait."))
	}
	long := strings.Repeat("road ", 2000)

	for _, c := range []struct {
		name    string
		padding int
		want    []string
	}{
		{"written ahead", 60, []string{"narration", "quantifier", "memory"}},
		{"before the Narration", 100, []string{"memory", "narration", "quantifier", "memory"}},
	} {
		if got := kinds(c.padding, "Go."); slices.Contains(got, "memory") {
			t.Errorf("%s: calls with a short direction = %v", c.name, got)
		}
		replies := []mock.Reply{sceneReply(memFirstEntry), sceneReply(memSecondEntry)}[:strings.Count(strings.Join(c.want, " "), "memory")]
		if got := kinds(c.padding, long, replies...); !slices.Equal(got, c.want) {
			t.Errorf("%s: calls with a long direction = %v, want %v", c.name, got, c.want)
		}
	}
}

// [docs/specs/story_memory.md] SCENARIO: 47
func TestStoryMemoryFirstCutPassesStartPremiseAndKeepsPremiseKeyedEntries(t *testing.T) {
	t.Parallel()
	a := newStoryMemoryApp(t, memShapeOneCut, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Characters = append(w.Characters, world.Character{
			ID:        "katryn",
			CardSheet: world.CardSheet{Name: "Katryn", Description: "A cool broker."},
		})
		w.Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "katryn", Mode: world.LoadKeyed, Keys: []string{"Katryn"}},
			},
			Entries: []world.LoreEntry{
				{Key: "sigil", Name: "Silver Sigil", Text: "Mark of the guild.", Mode: world.LoadKeyed, Keys: []string{"sigil"}},
			},
		}
		w.Scenarios[0].Text = "Morning breaks over the quiet square."
		w.Scenarios[0].StartPremise = "The player met Katryn and saw the sigil before today."
	}))
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "You look around the empty square."})

	calls := callsOfAction(a, "look")
	writerPrompt := reqUserPrompt(ofKind(t, calls, "memory"))
	if !strings.Contains(writerPrompt, "<StartPremise>\nHow things stood when the story began. The player does not see this note.\nThe player met Katryn and saw the sigil before today.\n</StartPremise>") {
		t.Fatalf("first memory cut writer prompt missing <StartPremise>:\n%s", writerPrompt)
	}

	narrPrompt := reqUserPrompt(ofKind(t, calls, "narration"))
	premPos := strings.Index(narrPrompt, "<StartPremise>")
	memPos := strings.Index(narrPrompt, "<StoryMemory>")
	lorePos := strings.Index(narrPrompt, "<LoadedLore>")
	if premPos < 0 || memPos < 0 || lorePos < 0 || premPos >= memPos || memPos >= lorePos {
		t.Fatalf("post-cut narrator prompt out of order:\n%s", narrPrompt)
	}
	if !strings.Contains(narrPrompt, "--- Katryn ---") || !strings.Contains(narrPrompt, "--- Silver Sigil ---") {
		t.Fatalf("post-cut narrator prompt dropped StartPremise keyed entries:\n%s", narrPrompt)
	}
}
