package scenarios_test

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func newNearACutApp(t *testing.T) *harness.App {
	t.Helper()
	return newStoryMemoryApp(t, memShapeNearACut)
}

func assertInputsHoldTheirSizes(t *testing.T) {
	t.Helper()
	if got := prompt.MessageTokens(memInputShorterThanStandIn); got >= prompt.StandInInputTokens {
		t.Fatalf("shorter input tokens = %d, want < %d", got, prompt.StandInInputTokens)
	}
	if got := prompt.MessageTokens(memInputLongerThanStandIn); got <= prompt.StandInInputTokens {
		t.Fatalf("longer input tokens = %d, want > %d", got, prompt.StandInInputTokens)
	}
}

func inputAsLongAsStandIn() string {
	runes := []rune(memInputLongerThanStandIn)
	return string(runes[:prompt.StandInInputTokens*4])
}

func lookWritesAhead(t *testing.T, a *harness.App) []ident.MessageID {
	t.Helper()
	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("calls = %v, want [narration quantifier memory]", got)
	}
	return transcribedIDs(a, ofKind(t, calls, "memory"))
}

func editHistorySpace(t *testing.T, a *harness.App, tokens int) {
	t.Helper()
	form := url.Values{
		"conn_name":               {"c1"},
		"conn_provider":           {"mock"},
		"conn_model":              {"m"},
		"conn_max_context_tokens": {strconv.Itoa(memWideWindow)},
		"conn_max_history_tokens": {strconv.Itoa(tokens)},
	}
	if rec := a.Post("/connections/c1/edit", form); rec.Code != 200 {
		t.Fatalf("POST /connections/c1/edit = %d %s", rec.Code, rec.Body)
	}
}

var buttonTagRe = regexp.MustCompile(`<button\b[^>]*>`)

func storyChangingEditDeleteRetryControls(storyLog string) map[string][]string {
	found := map[string][]string{
		"Edit":   nil,
		"Delete": nil,
		"Retry":  nil,
	}
	for _, tag := range buttonTagRe.FindAllString(storyLog, -1) {
		switch {
		case strings.Contains(tag, "edit-btn"):
			found["Edit"] = append(found["Edit"], tag)
		case strings.Contains(tag, "delete-btn"):
			found["Delete"] = append(found["Delete"], tag)
		case strings.Contains(tag, "swipe-btn") && strings.Contains(tag, `aria-label="Retry"`):
			found["Retry"] = append(found["Retry"], tag)
		}
	}
	return found
}

func assertStoryMemoryControls(t *testing.T, storyLog string, disabled bool, label string) {
	t.Helper()
	controls := storyChangingEditDeleteRetryControls(storyLog)
	for _, kind := range []string{"Edit", "Delete", "Retry"} {
		tags := controls[kind]
		if len(tags) == 0 {
			t.Fatalf("%s: story-log missing %s control:\n%s", label, kind, storyLog)
		}
		for _, tag := range tags {
			if strings.Contains(tag, " disabled") != disabled {
				t.Fatalf("%s: %s disabled=%v, want %v: %s", label, kind, strings.Contains(tag, " disabled"), disabled, tag)
			}
		}
	}
}

// [docs/specs/story_memory.md] SCENARIO: 18
func TestStoryMemoryWriteAheadWritesBeforeCutAndNextActionSkipsWriter(t *testing.T) {
	t.Parallel()
	assertInputsHoldTheirSizes(t)
	a := newNearACutApp(t)
	a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}, mock.Reply{Text: "Mara nods slowly."}).
		Queue("memory", sceneReply(memFirstEntry))

	written := lookWritesAhead(t, a)
	rows := a.Rows()
	if len(written) == 0 {
		t.Fatal("expected write-ahead writer to cover Messages")
	}
	for i, id := range written {
		if rows[i].ID != id {
			t.Fatalf("write-ahead writer must hold oldest Messages in order: rows[%d]=#%d got #%d", i, rows[i].ID, id)
		}
	}

	calls := callsOfAction(a, inputAsLongAsStandIn())
	if before := writerCallsBeforeNarration(t, calls); len(before) != 0 {
		t.Fatalf("expected no writer call before narration, got %v", kindsOf(calls))
	}
	narrator := ofKind(t, calls, "narration")
	block, ok := narratorMemoryBlock(narrator)
	if !ok {
		t.Fatal("expected <StoryMemory> block")
	}
	entries, ok := betweenTags(block, "<MemoryEntries>\n", "\n</MemoryEntries>")
	if !ok || !strings.Contains(entries, memFirstEntry) {
		t.Fatalf("<MemoryEntries> missing %q:\n%s", memFirstEntry, block)
	}
	history := afterMemoryBlock(narrator)
	for _, id := range written {
		if strings.Contains(history, rowByID(t, a, id).Text) {
			t.Fatalf("history unexpectedly holds covered Message #%d", id)
		}
	}
}

// [docs/specs/story_memory.md] SCENARIO: 19
func TestStoryMemoryWriteAheadShowsLineEnablesSendAndDisablesEdits(t *testing.T) {
	t.Parallel()
	a := newNearACutApp(t)
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}).
		Queue("memory", mock.Reply{Text: sceneReply(memFirstEntry).Text, Gate: gate})

	a.Act("look")
	for a.RequestsOf("memory") == 0 {
		<-a.Model.Started()
	}

	log := a.Screen("story-log")
	if !strings.Contains(log, memNearACutNarration) {
		t.Fatalf("story-log missing narration:\n%s", log)
	}
	last := a.Last()
	if last.Text != memNearACutNarration {
		t.Fatalf("saved narration = %q, want %q", last.Text, memNearACutNarration)
	}
	if strings.Contains(log, "story-memory-line") || strings.Contains(log, "Writing the story memory…") {
		t.Fatalf("story-log must not show duplicate story-memory-line:\n%s", log)
	}
	assertStoryMemoryControls(t, log, true, "during write-ahead")

	send := a.Screen("send-control")
	more := a.Screen("more-actions-control")
	if !strings.Contains(send, `id="submit-btn"`) || strings.Contains(send, " disabled") ||
		strings.Contains(send, "Generating") || strings.Contains(send, "icon-spin") ||
		!strings.Contains(send, `id="stop-btn"`) ||
		!strings.Contains(more, `id="more-actions-btn"`) || strings.Contains(more, " disabled") {
		t.Fatalf("send/more controls during write-ahead:\nsend=%s\nmore=%s", send, more)
	}
	if st := a.Status(); !strings.Contains(st, "Writing the story memory…") {
		t.Fatalf("status during write-ahead = %s", st)
	}
	if code := postOnLastMessage(a, "/swipe/new"); code != 409 {
		t.Fatalf("POST /swipe/new during write-ahead = %d, want 409", code)
	}

	close(gate)
	a.Done()

	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Fatalf("status after write-ahead = %s", st)
	}
	afterLog := a.Screen("story-log")
	if strings.Contains(afterLog, "story-memory-line") {
		t.Fatalf("story-log still holds story-memory-line:\n%s", afterLog)
	}
	assertStoryMemoryControls(t, afterLog, false, "after write-ahead")
	afterSend := a.Screen("send-control")
	if !strings.Contains(afterSend, `id="submit-btn"`) || strings.Contains(afterSend, " disabled") || strings.Contains(afterSend, "stop-btn") {
		t.Fatalf("send-control after write-ahead: %s", afterSend)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 20
func TestStoryMemoryInputLongerThanStandInWritesRestBeforeNarration(t *testing.T) {
	t.Parallel()
	assertInputsHoldTheirSizes(t)
	a := newNearACutApp(t)
	a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}, mock.Reply{Text: "The caravan master scowls."}).
		Queue("memory", sceneReply(memFirstEntry), sceneReply(memSecondEntry))

	written := lookWritesAhead(t, a)
	covered := written[len(written)-1]

	calls := callsOfAction(a, memInputLongerThanStandIn)
	writers := writerCallsBeforeNarration(t, calls)
	if len(writers) != 1 {
		t.Fatalf("writers before narration = %d, want 1", len(writers))
	}
	rest := transcribedIDs(a, writers[0])
	if len(rest) == 0 || rest[0] != covered+1 {
		t.Fatalf("writer starts at %v, want #%d", rest, covered+1)
	}
	history := afterMemoryBlock(ofKind(t, calls, "narration"))
	for _, id := range rest {
		if strings.Contains(history, rowByID(t, a, id).Text) {
			t.Fatalf("history unexpectedly holds leaving Message #%d", id)
		}
	}
	prev, ok := writerPreviousEntry(writers[0])
	if !ok || !strings.Contains(prev, memFirstEntry) {
		t.Fatalf("writer previous entry = (%q, %v), want %q", prev, ok, memFirstEntry)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 21
func TestStoryMemoryWidenedAndNarrowedHistoryControlsVisibilityOfWrittenAheadEntry(t *testing.T) {
	t.Parallel()
	a := newNearACutApp(t)
	a.Model.Queue("narration",
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Text: "You wait."},
		mock.Reply{Text: "Mara nods slowly."},
	).Queue("memory", sceneReply(memFirstEntry))

	covered := lookWritesAhead(t, a)
	editHistorySpace(t, a, 2*memNearACutHistoryTokens)

	widened := callsOfAction(a, "wait")
	if got := kindsOf(widened); !slices.Equal(got, []string{"narration", "quantifier"}) {
		t.Fatalf("widened calls = %v, want [narration quantifier]", got)
	}
	widenedNarrator := ofKind(t, widened, "narration")
	if strings.Contains(reqUserPrompt(widenedNarrator), memFirstEntry) {
		t.Fatalf("widened prompt unexpectedly holds %q", memFirstEntry)
	}
	if block, ok := narratorMemoryBlock(widenedNarrator); ok {
		t.Fatalf("widened prompt unexpectedly holds <StoryMemory>: %q", block)
	}

	editHistorySpace(t, a, memNearACutHistoryTokens)
	narrowed := callsOfAction(a, memInputShorterThanStandIn)
	block, ok := narratorMemoryBlock(ofKind(t, narrowed, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("narrowed prompt missing %q: ok=%v block=%q", memFirstEntry, ok, block)
	}
	lastCovered := rowByID(t, a, covered[len(covered)-1]).Text
	history := ofKind(t, narrowed, "narration").Messages
	if !slices.ContainsFunc(history, func(m ports.Message) bool { return strings.Contains(m.Text, lastCovered) }) {
		t.Fatalf("narrowed history dropped the last covered Message %q", lastCovered)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 22
func TestStoryMemoryRetryHidesWriteAheadOfRetriedNarrationAndWritesAheadAgain(t *testing.T) {
	t.Parallel()
	a := newNearACutApp(t)
	a.Model.Queue("narration",
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Text: memNearACutNarration},
		mock.Reply{Text: "Mara nods slowly."},
	).Queue("memory", sceneReply(memFirstEntry), sceneReply(memSecondEntry))

	written := lookWritesAhead(t, a)
	seen := len(a.Model.Requests())

	if code := postOnLastMessage(a, "/swipe/new"); code != 200 {
		t.Fatalf("POST /swipe/new = %d, want 200", code)
	}
	a.Done()

	retry := callsSince(a, seen)
	if got := kindsOf(retry); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("retry calls = %v, want [narration quantifier memory]", got)
	}
	if strings.Contains(reqUserPrompt(ofKind(t, retry, "narration")), memFirstEntry) {
		t.Fatalf("retry narrator prompt unexpectedly holds first swipe write-ahead %q", memFirstEntry)
	}
	if got := transcribedIDs(a, ofKind(t, retry, "memory")); !slices.Equal(got, written) {
		t.Fatalf("retry write-ahead ids = %v, want %v", got, written)
	}

	msgID, index := switchTarget(t, a.Screen("story-log"))
	if index != 0 {
		t.Fatalf("switch index = %d, want 0", index)
	}
	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/%d", msgID, index), nil); rec.Code != 200 {
		t.Fatalf("swipe switch = %d %s", rec.Code, rec.Body)
	}

	next := callsOfAction(a, memInputShorterThanStandIn)
	block, ok := narratorMemoryBlock(ofKind(t, next, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("next action missing first swipe entry %q: ok=%v block=%q", memFirstEntry, ok, block)
	}
	assertBlockLacks(t, block, memSecondEntry)
}

// [docs/specs/story_memory.md] SCENARIO: 23
func TestStoryMemoryWriteAheadFailedTwiceKeepsNarrationAndRetriesNextAction(t *testing.T) {
	t.Parallel()
	failErr := errors.New("writer down")
	a := newNearACutApp(t)
	a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}, mock.Reply{Text: "Mara nods slowly."}).
		Queue("memory", mock.Reply{Err: failErr}, mock.Reply{Err: failErr}, sceneReply(memFirstEntry))

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier", "memory", "memory"}) {
		t.Fatalf("calls = %v, want [narration quantifier memory memory]", got)
	}
	if last := a.Last(); last.Text != memNearACutNarration {
		t.Fatalf("last message = %q, want %q", last.Text, memNearACutNarration)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Fatalf("status = %s, want idle", st)
	}
	assertMemoryFailureBanner(t, a)
	failed := transcribedIDs(a, ofKind(t, calls, "memory"))

	next := callsOfAction(a, memInputShorterThanStandIn)
	writers := writerCallsBeforeNarration(t, next)
	if len(writers) != 1 {
		t.Fatalf("writers before narration = %d, want 1", len(writers))
	}
	if ids := transcribedIDs(a, writers[0]); len(ids) == 0 || ids[0] != failed[0] {
		t.Fatalf("next writer starts at %v, want #%d", ids, failed[0])
	}

	t.Run("a split write ahead keeps the entry of its first call", func(t *testing.T) {
		t.Parallel()
		a := newNearACutApp(t)
		long := strings.Repeat("stone ", 3300)
		a.Model.Queue("narration", mock.Reply{Text: long}, mock.Reply{Text: "Mara nods slowly."}).
			Queue("memory", sceneReply(memFirstEntry), mock.Reply{Err: failErr}, mock.Reply{Err: failErr}, sceneReply(memSecondEntry))

		calls := callsOfAction(a, "look")
		if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier", "memory", "memory", "memory"}) {
			t.Fatalf("calls = %v, want one writer call that answers and one that fails twice", got)
		}
		if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
			t.Fatalf("status = %s, want idle", st)
		}
		failed := transcribedIDs(a, calls[len(calls)-1])

		writers := writerCallsBeforeNarration(t, callsOfAction(a, memInputShorterThanStandIn))
		if len(writers) == 0 {
			t.Fatal("no writer call before the narrator")
		}
		if prev, ok := writerPreviousEntry(writers[0]); !ok || !strings.Contains(prev, memFirstEntry) {
			t.Fatalf("previous entry = (%q, %v), want %q", prev, ok, memFirstEntry)
		}
		if ids := transcribedIDs(a, writers[0]); len(ids) == 0 || ids[0] != failed[0] {
			t.Fatalf("next writer starts at %v, want #%d", ids, failed[0])
		}
	})
}

// [docs/specs/story_memory.md] SCENARIO: 24
func TestStoryMemoryImpersonateWritesAheadForAnsweringNarration(t *testing.T) {
	t.Parallel()
	a := newNearACutApp(t)
	a.Model.Queue("narration", mock.Reply{Text: memInputLongerThanStandIn}, mock.Reply{Text: "The room falls silent."}).
		Queue("memory", sceneReply(memFirstEntry))

	calls := callsOfAction(a, "/impersonate")
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("impersonate calls = %v, want [narration quantifier memory]", got)
	}

	next := callsOfAction(a, "")
	if before := writerCallsBeforeNarration(t, next); len(before) != 0 {
		t.Fatalf("continue unexpectedly ran writer before narration: %v", kindsOf(next))
	}
	block, ok := narratorMemoryBlock(ofKind(t, next, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("continue narrator block = (%q, %v), want %q", block, ok, memFirstEntry)
	}
}

// [docs/specs/story_memory.md] SCENARIO: 26
func TestStoryMemoryWriteAheadSaveFailureKeepsNarrationWithEmptyBanner(t *testing.T) {
	t.Parallel()
	a := newNearACutApp(t)
	a.Model.Queue("narration", mock.Reply{Text: memNearACutNarration}, mock.Reply{Text: "Mara nods slowly."}).
		Queue("memory", sceneReply(memFirstEntry), sceneReply(memFirstEntry))
	a.Faults.Fail("SaveMemoryEntries", errors.New("the memory entry save failed"))

	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"narration", "quantifier", "memory"}) {
		t.Fatalf("calls = %v, want [narration quantifier memory]", got)
	}
	if last := a.Last(); last.Text != memNearACutNarration {
		t.Fatalf("last message = %q, want %q", last.Text, memNearACutNarration)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Fatalf("status = %s, want idle", st)
	}
	banner := a.Screen("failure-banner")
	if harness.BannerLines(banner) != 0 || strings.Contains(banner, "failed") {
		t.Fatalf("failure-banner must be empty: %s", banner)
	}
	unsaved := transcribedIDs(a, ofKind(t, calls, "memory"))
	a.Faults.Heal("SaveMemoryEntries")

	next := callsOfAction(a, memInputShorterThanStandIn)
	writers := writerCallsBeforeNarration(t, next)
	if len(writers) != 1 {
		t.Fatalf("writers before narration = %d, want 1", len(writers))
	}
	if ids := transcribedIDs(a, writers[0]); len(ids) == 0 || ids[0] != unsaved[0] {
		t.Fatalf("next writer starts at %v, want #%d", ids, unsaved[0])
	}
}
