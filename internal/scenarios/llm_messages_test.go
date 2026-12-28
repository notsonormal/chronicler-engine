package scenarios_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/export"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const (
	systemMarker      = "SYSTEM-PROMPT-MARKER"
	userMarker        = "USER-PROMPT-MARKER"
	responseMarker    = "PARSED-RESPONSE-MARKER"
	rawRequestMarker  = "RAW-REQUEST-MARKER"
	rawResponseMarker = "RAW-RESPONSE-MARKER"
	failureMarker     = "FAILURE-TEXT-MARKER"
)

func fullAttempt(offsetSecs int64) story.LLMMessage {
	return story.LLMMessage{
		Role:        failure.Narrator,
		Kind:        story.CallNarration,
		Provider:    "Mock",
		Model:       "mock-model",
		RawRequest:  []byte(fmt.Sprintf(`{"request":%q,"messages":[{"role":"system","content":%q},{"role":"user","content":%q}]}`, rawRequestMarker, systemMarker, userMarker)),
		RawResponse: []byte(fmt.Sprintf(`{"response":%q}`, rawResponseMarker)),
		ParsedText:  responseMarker,
		At:          harness.Now.Add(time.Duration(offsetSecs) * time.Second),
	}
}

func activeAttempt(gid ident.GameID, offsetSecs int64) story.LLMMessage {
	m := fullAttempt(offsetSecs)
	m.GameID = &gid
	return m
}

func failedAttempt(offsetSecs int64) story.LLMMessage {
	m := fullAttempt(offsetSecs)
	m.ParsedText = ""
	m.RawResponse = nil
	m.Error = failureMarker
	return m
}

func activeFailedAttempt(gid ident.GameID, offsetSecs int64) story.LLMMessage {
	m := failedAttempt(offsetSecs)
	m.GameID = &gid
	return m
}

func seedCalls(t *testing.T, a *harness.App, msgs ...story.LLMMessage) []int64 {
	t.Helper()
	ctx := context.Background()
	ids := make([]int64, len(msgs))
	for i, m := range msgs {
		id, err := a.Store.RecordCall(ctx, m)
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = id
	}
	return ids
}

func cardOf(id int64) string { return fmt.Sprintf(`id="llm-msg-%d"`, id) }

func selectedGameFilterValue(html string) string {
	marker := `id="llm-messages-game-filter"`
	_, rest, ok := strings.Cut(html, marker)
	if !ok {
		return ""
	}
	body, _, ok := strings.Cut(rest, "</select>")
	if !ok {
		return ""
	}
	for part := range strings.SplitSeq(body, "<option ") {
		if strings.Contains(part, " selected") {
			if _, after, ok := strings.Cut(part, `value="`); ok {
				val, _, _ := strings.Cut(after, `"`)
				return val
			}
		}
	}
	return ""
}

// [docs/specs/llm_messages.md] SCENARIO: 1
func TestAFailedNarrationAttemptRecordsAndRendersFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "configured_failure"}})
	a.Run("look")

	calls := a.Calls()
	if len(calls) != 1 || calls[0].Role != failure.Narrator || calls[0].Kind != story.CallNarration ||
		!strings.Contains(calls[0].Error, "configured_failure") || !strings.Contains(string(calls[0].RawRequest), `"messages"`) ||
		len(calls[0].RawResponse) != 0 || calls[0].ParsedText != "" {
		t.Fatalf("recorded call = %+v", calls)
	}

	panel := a.Screen("llm-messages")
	for _, want := range []string{
		`<span class="llm-message-agent">Narrator</span>`,
		`<span class="llm-message-kind">Narration</span>`,
		`Mock / m`,
		`configured_failure`,
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("panel lacks %q: %s", want, panel)
		}
	}

	rec := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", calls[0].ID))
	if rec.Code != 200 {
		t.Fatalf("record = %d %s", rec.Code, rec.Body)
	}
	record := rec.Body.String()
	for _, want := range []string{"Narrator (Narration)", "configured_failure", "Raw Request JSON"} {
		if !strings.Contains(record, want) {
			t.Errorf("record lacks %q: %s", want, record)
		}
	}
	if strings.Contains(record, "Raw Response JSON") {
		t.Errorf("failed record should omit empty Raw Response JSON: %s", record)
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 2
func TestALaterSuccessfulAttemptDoesNotOverwriteAnEarlierFailedAttempt(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "configured_failure"}},
		mock.Reply{Text: "You listen."},
	)
	a.Run("look")
	a.Run("listen")

	narrators := a.CallsOf(failure.Narrator)
	if len(narrators) != 2 || narrators[0].Error == "" || narrators[1].Error != "" {
		t.Fatalf("narrator calls = %+v", narrators)
	}
	panel := a.Screen("llm-messages")
	if !strings.Contains(panel, "configured_failure") {
		t.Errorf("panel lost failed attempt error: %s", panel)
	}
	record := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", narrators[1].ID)).Body.String()
	if !strings.Contains(record, "You listen.") {
		t.Errorf("second record lacks narration: %s", record)
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 3
func TestTheLLMMessagesListSendsAHeaderForEachAttempt(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	mem := activeAttempt(a.Game, -1)
	mem.Role = failure.StoryMemory
	mem.Kind = story.CallStoryMemory
	ids := seedCalls(t, a, activeAttempt(a.Game, -10), activeFailedAttempt(a.Game, -5), mem)

	panel := a.Screen("llm-messages")
	if strings.Contains(panel, "llm-messages-panel") {
		t.Errorf("fragment repeats root class: %s", panel)
	}
	for _, id := range ids {
		if !strings.Contains(panel, cardOf(id)) {
			t.Errorf("missing card %d: %s", id, panel)
		}
		openAttr := fmt.Sprintf(`hx-get="/fragment/llm-messages/%d" hx-target="#edit-dialog-body" hx-swap="innerHTML"`, id)
		if !strings.Contains(panel, openAttr) {
			t.Errorf("missing Open control for %d: %s", id, panel)
		}
	}
	for _, want := range []string{
		`<span class="llm-message-agent">Narrator</span>`,
		`Mock / mock-model`,
		`llm-message-error`,
		`<span class="llm-message-agent">Story memory</span>`,
		`Open the record of Story memory at`,
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("panel lacks %q: %s", want, panel)
		}
	}
	if strings.Contains(panel, ">memory<") || strings.Contains(panel, "of memory") {
		t.Errorf("stored name 'memory' leaked into panel: %s", panel)
	}
	for _, forbidden := range []string{systemMarker, userMarker, responseMarker, rawRequestMarker, rawResponseMarker, "Raw Request JSON", "<details"} {
		if strings.Contains(panel, forbidden) {
			t.Errorf("panel leaks record content %q: %s", forbidden, panel)
		}
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 4
func TestTheRecordRouteAnswersTheFullRecordAsAReadOnlyDialog(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	mem := fullAttempt(-1)
	mem.Role = failure.StoryMemory
	mem.Kind = story.CallStoryMemory
	ids := seedCalls(t, a, fullAttempt(-10), failedAttempt(-5), mem)

	memRec := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", ids[2]))
	if memRec.Code != 200 || !strings.Contains(memRec.Body.String(), `<h2 id="edit-dialog-title">Story memory`) {
		t.Fatalf("memory record title: %d %s", memRec.Code, memRec.Body)
	}

	rec := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", ids[0]))
	if rec.Code != 200 {
		t.Fatalf("record = %d %s", rec.Code, rec.Body)
	}
	record := rec.Body.String()
	for _, want := range []string{
		"data-dialog-form", `<h2 id="edit-dialog-title">Narrator (Narration)`, "data-close-dialog",
		systemMarker, userMarker, responseMarker, rawRequestMarker, rawResponseMarker, "Mock / mock-model",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("record lacks %q: %s", want, record)
		}
	}
	for _, forbidden := range []string{"<form", "<input", "<textarea"} {
		if strings.Contains(record, forbidden) {
			t.Errorf("record is not read-only (%q): %s", forbidden, record)
		}
	}

	failed := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", ids[1]))
	if failed.Code != 200 || !strings.Contains(failed.Body.String(), failureMarker) || strings.Contains(failed.Body.String(), responseMarker) {
		t.Fatalf("failed record = %d %s", failed.Code, failed.Body)
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 5
func TestTheRecordRouteShowsTheMessagesOfTheRequestPayloadWithTheirRoles(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	attempt := fullAttempt(-10)
	attempt.RawRequest = []byte(`{"messages":[
		{"role":"system","content":"MSG-ONE"},
		{"role":"user","content":"MSG-TWO"},
		{"role":"assistant","content":"MSG-THREE"},
		{"role":"user","content":"MSG-FOUR"}]}`)
	ids := seedCalls(t, a, attempt)

	record := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", ids[0])).Body.String()
	sysIdx := strings.Index(record, "<summary>System</summary>")
	userIdx := strings.Index(record, "<summary>User</summary>")
	asstIdx := strings.Index(record, "<summary>Assistant</summary>")
	if sysIdx < 0 || userIdx < 0 || asstIdx < 0 || sysIdx >= userIdx || userIdx >= asstIdx {
		t.Fatalf("role labels out of order: %s", record)
	}
	prev := -1
	for _, msg := range []string{"MSG-ONE", "MSG-TWO", "MSG-THREE", "MSG-FOUR"} {
		pos := strings.Index(record, msg)
		if pos <= prev {
			t.Fatalf("payload message %q out of order: %s", msg, record)
		}
		prev = pos
	}
	if !strings.Contains(record, "Raw Request JSON") {
		t.Errorf("missing Raw Request JSON: %s", record)
	}
}

// PARTIAL: POST /games/:id/delete comes in a later slice; exercises Store.DeleteGame and
// GET /screen?parts=llm-messages&llm_game=all.
// [docs/specs/llm_messages.md] SCENARIO: 6
func TestADeleteOfAGameRemovesItsAttemptsAndKeepsTheAttemptsOfOtherGames(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Game
	second, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = second // second is active; first is inactive
	ids := seedCalls(t, a, activeAttempt(first, -10), activeAttempt(second, -5))

	if err := a.Store.DeleteGame(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	panel := a.Get("/screen?parts=llm-messages&llm_game=all").Body.String()
	if !strings.Contains(panel, cardOf(ids[1])) || strings.Contains(panel, cardOf(ids[0])) {
		t.Fatalf("after DeleteGame: %s", panel)
	}
}

// PARTIAL: POST /reset comes in a later slice; exercises Store.ResetGame and
// GET /screen?parts=llm-messages.
// [docs/specs/llm_messages.md] SCENARIO: 7
func TestAResetKeepsTheAttemptsOfTheOldGameAndGivesThemToTheNewGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Game
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	before := a.Calls()
	if len(before) == 0 {
		t.Fatal("expected recorded calls from action")
	}

	nextID, err := a.Store.ResetGame(context.Background(), first, "reset-game")
	if err != nil || nextID == first {
		t.Fatalf("ResetGame = (%d, %v)", nextID, err)
	}
	a.Game = nextID
	panel := a.Screen("llm-messages")
	for _, c := range before {
		if !strings.Contains(panel, cardOf(c.ID)) {
			t.Errorf("reset lost attempt %d: %s", c.ID, panel)
		}
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 8
func TestTheLLMMessagesListShowsOnlyThe50NewestAttempts(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	attempts := make([]story.LLMMessage, 60)
	for i := range attempts {
		attempts[i] = activeAttempt(a.Game, int64(i-60))
	}
	ids := seedCalls(t, a, attempts...)

	panel := a.Screen("llm-messages")
	for _, id := range ids[10:] {
		if !strings.Contains(panel, cardOf(id)) {
			t.Errorf("missing newest attempt %d", id)
		}
	}
	for _, id := range ids[:10] {
		if strings.Contains(panel, cardOf(id)) {
			t.Errorf("oldest attempt %d should not be shown", id)
		}
	}
}

// PARTIAL: Narration, Quantifier, Impersonate, and Options run through POST /action; Event,
// Story memory, and Rewrite Jobs come in later slices and are seeded via Store.RecordCall.
// [docs/specs/llm_messages.md] SCENARIO: 9
func TestEveryModelCallRecordsItsCallKindAndShowsItOnItsRow(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look."}, mock.Reply{Text: "I greet them."})
	a.Model.Queue("options", mock.Reply{Text: "<Suggestion>Ask Katryn</Suggestion>"})
	a.Run("look")
	a.Run("/impersonate greet")
	a.Run("/options")

	gid := a.Game
	seedCalls(t, a,
		story.LLMMessage{GameID: &gid, Role: failure.Trigger, Kind: story.CallEvent, Provider: "Mock", Model: "m", At: harness.Now},
		story.LLMMessage{GameID: &gid, Role: failure.StoryMemory, Kind: story.CallStoryMemory, Provider: "Mock", Model: "m", At: harness.Now},
		story.LLMMessage{GameID: &gid, Role: failure.Narrator, Kind: story.CallRewrite, Provider: "Mock", Model: "m", At: harness.Now},
		story.LLMMessage{GameID: &gid, Role: failure.ObjectiveCheck, Kind: story.CallObjectiveCheck, Provider: "Mock", Model: "m", At: harness.Now},
	)

	var gotKinds []story.CallKind
	for _, c := range a.Calls() {
		gotKinds = append(gotKinds, c.Kind)
	}
	for _, want := range []story.CallKind{
		story.CallNarration, story.CallQuantifier, story.CallImpersonate,
		story.CallEvent, story.CallOptions, story.CallStoryMemory, story.CallRewrite, story.CallObjectiveCheck,
	} {
		if !containsCallKind(gotKinds, want) {
			t.Fatalf("missing recorded call kind %q in %v", want, gotKinds)
		}
	}

	panel := a.Screen("llm-messages")
	for _, label := range []string{"Narration", "Quantifier", "Impersonate", "Event", "Options", "Story memory", "Rewrite", "Objective check"} {
		want := `<span class="llm-message-kind">` + label + `</span>`
		if !strings.Contains(panel, want) {
			t.Errorf("panel missing %s: %s", want, panel)
		}
	}
}

func containsCallKind(list []story.CallKind, target story.CallKind) bool {
	for _, k := range list {
		if k == target {
			return true
		}
	}
	return false
}

// [docs/specs/llm_messages.md] SCENARIO: 10
func TestTheLLMMessagesListDefaultsToTheActiveGameAndFiltersByGameOrAllGames(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	other := a.Game
	active, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = active

	orphan := fullAttempt(-10)
	orphan.Kind = story.CallQuantifier
	ids := seedCalls(t, a, activeAttempt(active, -30), activeAttempt(other, -20), orphan)
	activeMsg, otherMsg, deletedMsg := ids[0], ids[1], ids[2]

	def := a.Screen("llm-messages")
	if got := selectedGameFilterValue(def); got != active.String() {
		t.Errorf("default selected = %q, want %q", got, active.String())
	}
	if !strings.Contains(def, cardOf(activeMsg)) || strings.Contains(def, cardOf(otherMsg)) || strings.Contains(def, cardOf(deletedMsg)) {
		t.Errorf("default filter rows: %s", def)
	}

	otherBody := a.Get("/screen?parts=llm-messages&llm_game=" + other.String()).Body.String()
	if got := selectedGameFilterValue(otherBody); got != other.String() {
		t.Errorf("other selected = %q, want %q", got, other.String())
	}
	if strings.Contains(otherBody, cardOf(activeMsg)) || !strings.Contains(otherBody, cardOf(otherMsg)) || strings.Contains(otherBody, cardOf(deletedMsg)) {
		t.Errorf("other filter rows: %s", otherBody)
	}

	allBody := a.Get("/screen?parts=llm-messages&llm_game=all").Body.String()
	if got := selectedGameFilterValue(allBody); got != "all" {
		t.Errorf("all selected = %q, want all", got)
	}
	if !strings.Contains(allBody, cardOf(activeMsg)) || !strings.Contains(allBody, cardOf(otherMsg)) || !strings.Contains(allBody, cardOf(deletedMsg)) {
		t.Errorf("all filter rows: %s", allBody)
	}

	unknownBody := a.Get("/screen?parts=llm-messages&llm_game=999999").Body.String()
	if got := selectedGameFilterValue(unknownBody); got != active.String() {
		t.Errorf("unknown fallback selected = %q, want %q", got, active.String())
	}
	if !strings.Contains(unknownBody, cardOf(activeMsg)) || strings.Contains(unknownBody, cardOf(otherMsg)) || strings.Contains(unknownBody, cardOf(deletedMsg)) {
		t.Errorf("unknown fallback rows: %s", unknownBody)
	}

	noGame := harness.New(t, harness.NoGame())
	noGameIDs := seedCalls(t, noGame, orphan)
	for _, uri := range []string{"/screen?parts=llm-messages", "/screen?parts=llm-messages&llm_game=999999"} {
		body := noGame.Get(uri).Body.String()
		if got := selectedGameFilterValue(body); got != "all" {
			t.Errorf("%s with no active Game selected = %q, want all", uri, got)
		}
		if !strings.Contains(body, cardOf(noGameIDs[0])) {
			t.Errorf("%s missing orphan message: %s", uri, body)
		}
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 11
func TestAnInvalidLLMGameQueryAnswers400AndRendersNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, val := range []string{"0", "-1", "two", ""} {
		rec := a.Get("/screen?parts=llm-messages&llm_game=" + val)
		body := rec.Body.String()
		if rec.Code != 400 || !strings.Contains(body, "llm_game") || strings.Contains(body, "<template") {
			t.Errorf("llm_game=%q: %d %s", val, rec.Code, body)
		}
	}
}

// PARTIAL: keyed Lorebook and Triggers come in later slices; records Narration and Event rows
// with unprompted entries via Store.RecordCall and checks llm-messages, record dialog,
// failure-banner, and settings.
// [docs/specs/llm_messages.md] SCENARIO: 12
func TestNarrationAndEventShowNonErrorUnpromptedBadgeAndKeepRoleHealthHealthy(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gid := a.Game
	ids := seedCalls(t, a,
		story.LLMMessage{
			GameID: &gid, Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m",
			ParsedText:        "Katryn whispers about Octal.",
			At:                harness.Now,
			UnpromptedEntries: []string{`{"kind":"character","key":"octal","name":"Octal <script>alert(1)</script>"}`},
		},
		story.LLMMessage{
			GameID: &gid, Role: failure.Trigger, Kind: story.CallEvent, Provider: "Mock", Model: "m",
			ParsedText:        "The seal cracks inside the vault.",
			At:                harness.Now,
			UnpromptedEntries: []string{`{"kind":"lore","key":"vault","name":"Obsidian Vault"}`},
		},
	)

	panel := a.Screen("llm-messages")
	if !strings.Contains(panel, `<span class="llm-message-unprompted">UNPROMPTED: 1</span>`) {
		t.Errorf("panel missing unprompted badge: %s", panel)
	}
	if !strings.Contains(panel, "Octal &lt;script&gt;alert(1)&lt;/script&gt;") || !strings.Contains(panel, "Obsidian Vault") {
		t.Errorf("panel missing escaped unprompted entry names: %s", panel)
	}
	if strings.Contains(panel, "<script>alert(1)</script>") {
		t.Errorf("panel failed to escape script tag: %s", panel)
	}
	if strings.Contains(panel, "llm-message-error") || strings.Contains(panel, ">ERROR<") {
		t.Errorf("unprompted badge must not mark rows as errors: %s", panel)
	}

	narrRec := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", ids[0])).Body.String()
	if !strings.Contains(narrRec, "UNPROMPTED: 1") || !strings.Contains(narrRec, "Octal &lt;script&gt;alert(1)&lt;/script&gt;") ||
		!strings.Contains(narrRec, "(octal)") || strings.Contains(narrRec, "<script>alert(1)</script>") ||
		strings.Contains(narrRec, "llm-message-failure") {
		t.Errorf("narration unprompted record: %s", narrRec)
	}

	eventRec := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", ids[1])).Body.String()
	if !strings.Contains(eventRec, "UNPROMPTED: 1") || !strings.Contains(eventRec, "Obsidian Vault") ||
		!strings.Contains(eventRec, "(vault)") || strings.Contains(eventRec, "llm-message-failure") {
		t.Errorf("event unprompted record: %s", eventRec)
	}

	if banner := a.Screen("failure-banner"); strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(banner, `<template data-part="failure-banner">`), `</template>`)) != "" {
		t.Errorf("failure-banner not empty: %s", banner)
	}
	settings := a.Screen("settings")
	if !strings.Contains(settings, "role-health healthy") || strings.Contains(settings, "role-health degraded") {
		t.Errorf("settings role health not healthy: %s", settings)
	}
}

// PARTIAL: Impersonate, Quantifier, and Options run through POST /action; Rewrite and Story
// memory come in later slices and are seeded via Store.RecordCall.
// [docs/specs/llm_messages.md] SCENARIO: 13
func TestNonNarrationCallsRecordNoUnpromptedEntries(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "I glance at Katryn beside the vault."})
	a.Model.Queue("options", mock.Reply{Text: "<Suggestion>Ask Katryn</Suggestion>"})
	a.Run("/impersonate hello")
	a.Run("/options")

	gid := a.Game
	seedCalls(t, a,
		story.LLMMessage{GameID: &gid, Role: failure.Narrator, Kind: story.CallRewrite, Provider: "Mock", Model: "m", ParsedText: "Draft naming Katryn", At: harness.Now},
		story.LLMMessage{GameID: &gid, Role: failure.StoryMemory, Kind: story.CallStoryMemory, Provider: "Mock", Model: "m", ParsedText: "Katryn saw the vault", At: harness.Now},
	)

	calls := a.Calls()
	var seenKinds []story.CallKind
	for _, c := range calls {
		seenKinds = append(seenKinds, c.Kind)
		if len(c.UnpromptedEntries) != 0 {
			t.Fatalf("non-narration call %s recorded unprompted entries: %+v", c.Kind, c.UnpromptedEntries)
		}
		detail := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", c.ID)).Body.String()
		if strings.Contains(detail, "UNPROMPTED:") {
			t.Errorf("non-narration record %d shows UNPROMPTED: %s", c.ID, detail)
		}
	}
	for _, want := range []story.CallKind{story.CallImpersonate, story.CallQuantifier, story.CallOptions, story.CallRewrite, story.CallStoryMemory} {
		if !containsCallKind(seenKinds, want) {
			t.Fatalf("missing call kind %q in %v", want, seenKinds)
		}
	}
	panel := a.Screen("llm-messages")
	if strings.Contains(panel, "UNPROMPTED:") || strings.Contains(panel, "llm-message-unprompted") {
		t.Errorf("panel shows unprompted badge on non-narration calls: %s", panel)
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 14
func TestARecordedLLMMessageStoresTotalDurationIncludingRetryWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		rate := mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429, Detail: "rate limited"}}
		a.Model.Queue("narration", rate, rate, mock.Reply{Text: "Third attempt succeeds."})
		a.Run("look")

		narrators := a.CallsOf(failure.Narrator)
		if len(narrators) != 1 || narrators[0].Error != "" || narrators[0].DurationMS != 6_000 {
			t.Fatalf("recorded Narrator calls = %+v, want 1 call with DurationMS=6000", narrators)
		}

		records, err := a.Store.GameRecords(context.Background(), a.Game)
		if err != nil {
			t.Fatalf("GameRecords: %v", err)
		}
		exp, err := export.Build(records, harness.Now)
		if err != nil {
			t.Fatalf("export.Build: %v", err)
		}
		var exportedNarr *export.LLMMessage
		for i := range exp.LLMMessages {
			if exp.LLMMessages[i].ID == narrators[0].ID {
				exportedNarr = &exp.LLMMessages[i]
				break
			}
		}
		if exportedNarr == nil || exportedNarr.DurationMS != 6_000 {
			t.Fatalf("exported LLM message = %+v, want DurationMS=6000", exportedNarr)
		}
	})
}
