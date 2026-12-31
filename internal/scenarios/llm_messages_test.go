package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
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
		`<span class="llm-message-error">ERROR</span>`,
		`<span class="llm-message-agent">Story memory</span>`,
		`Open the record of Story memory at`,
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("panel lacks %q: %s", want, panel)
		}
	}
	if times := regexp.MustCompile(`<span class="llm-message-time">[^<\s][^<]*</span>`).FindAllString(panel, -1); len(times) != len(ids) {
		t.Errorf("headers with a time = %d, want %d: %s", len(times), len(ids), panel)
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

// [docs/specs/llm_messages.md] SCENARIO: 6
func TestADeleteOfAGameRemovesItsAttemptsAndKeepsTheAttemptsOfOtherGames(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Game
	second, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = second
	ids := seedCalls(t, a, activeAttempt(first, -10), activeAttempt(second, -5))

	if err := a.Store.DeleteGame(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	panel := a.Get("/screen?parts=llm-messages&llm_game=all").Body.String()
	if !strings.Contains(panel, cardOf(ids[1])) || strings.Contains(panel, cardOf(ids[0])) {
		t.Fatalf("after DeleteGame: %s", panel)
	}
}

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

// [docs/specs/llm_messages.md] SCENARIO: 9
func TestEveryModelCallRecordsItsCallKindAndShowsItOnItsRow(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look."}, mock.Reply{Text: "I greet them."})
	a.Model.Queue("options", mock.Reply{Text: "<Option>Ask Katryn</Option>"})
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

	named := a.Get("/screen?parts=llm-messages&game=" + other.String()).Body.String()
	if got := selectedGameFilterValue(named); got != other.String() {
		t.Errorf("named Game selected = %q, want %q", got, other.String())
	}
	gone := a.Get("/screen?parts=llm-messages&game=999999").Body.String()
	if got := selectedGameFilterValue(gone); got != "all" {
		t.Errorf("gone Game selected = %q, want all", got)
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

// [docs/specs/llm_messages.md] SCENARIO: 13
func TestNonNarrationCallsRecordNoUnpromptedEntries(t *testing.T) {
	t.Parallel()
	const names = "Katryn waits by the vault."
	a := newStoryMemoryApp(t, memShapeCutAndWriteAhead, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Characters = append(w.Characters, world.Character{ID: "katryn", WorldKey: w.Key, CardSheet: world.CardSheet{Name: "Katryn"}})
		w.Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{{CharacterID: "katryn", Mode: world.LoadKeyed, Keys: []string{"Katryn"}}},
			Entries: []world.LoreEntry{
				{Key: "vault", Name: "Vault", Text: "Hidden beneath the chapel.", Mode: world.LoadKeyed, Keys: []string{"vault"}},
				{Key: "cipher", Name: "Cipher", Text: "Used once.", Mode: world.LoadKeyed, Keys: []string{"cipher"}},
			},
		}
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You find a cipher."}, mock.Reply{Text: names}, mock.Reply{Text: names})
	a.Model.Queue("memory", sceneReply(names))
	a.Model.Queue("options", mock.Reply{Text: "<Option>" + names + "</Option>"})
	a.Model.Queue("quantifier", mock.Reply{Text: names}, mock.Reply{Text: names})

	// The Impersonate Input comes last: its text loads the entries that it names.
	a.Run("look")
	a.Run("/options")
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(a.Last().ID)}, "request": {"Shorter."}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	a.Run("/impersonate hello")

	named := map[story.CallKind]bool{}
	for _, c := range a.Calls() {
		if c.Kind == story.CallNarration {
			if len(c.UnpromptedEntries) != 1 || !strings.Contains(c.UnpromptedEntries[0], `"cipher"`) {
				t.Errorf("the Narration recorded %q, want the cipher", c.UnpromptedEntries)
			}
			continue
		}
		if strings.Contains(string(c.RawResponse)+c.ParsedText, "Katryn") {
			named[c.Kind] = true
		}
		if len(c.UnpromptedEntries) != 0 {
			t.Errorf("the %s call recorded unprompted entries: %q", c.Kind, c.UnpromptedEntries)
		}
		if detail := a.Get(fmt.Sprintf("/fragment/llm-messages/%d", c.ID)).Body.String(); strings.Contains(detail, "UNPROMPTED:") {
			t.Errorf("the record of the %s call shows the badge: %s", c.Kind, detail)
		}
	}
	for _, want := range []story.CallKind{story.CallImpersonate, story.CallQuantifier, story.CallOptions, story.CallRewrite, story.CallStoryMemory} {
		if !named[want] {
			t.Errorf("no %s call has an answer that names Katryn", want)
		}
	}
	if got := strings.Count(a.Screen("llm-messages"), "UNPROMPTED:"); got != 1 {
		t.Errorf("the panel shows %d badges, want only the one of the Narration", got)
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 14
func TestStopStoringPromptsOmitsRequestAndReplyOnEveryCallKind(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("bell_event", "character_1", "Bell Event", "PROMPT-EVENT-SENTINEL")
	a := newStoryMemoryApp(t, memShapeOneCut,
		objectiveSeed(
			[]world.Objective{{Key: "arrive", Direction: "PROMPT-OBJ-SENTINEL", DoneWhen: "The bell rings."}},
			[]world.Trigger{tr},
		),
		harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].Characters = append(s.Worlds[0].Characters, world.Character{
				ID:        "character_1",
				WorldKey:  s.Worlds[0].Key,
				CardSheet: world.CardSheet{Name: "Bell Keeper"},
			})
			s.Worlds[0].Scenarios[0].Characters = nil
			s.Worlds[0].Lorebook.Entries = append(s.Worlds[0].Lorebook.Entries, world.LoreEntry{
				Key: "vault", Name: "Obsidian Vault", Mode: world.LoadKeyed, Keys: []string{"obsidian"}, Text: "Sealed.",
			})
		}),
	)
	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"true"},
		"purge":                {"true"},
	})

	const (
		actionPrompt    = "PROMPT-ACTION-SENTINEL-1"
		impersonateHint = "PROMPT-IMPERSONATE-SENTINEL-2"
		rewriteHint     = "PROMPT-REWRITE-SENTINEL-3"
		optionsHint     = "PROMPT-OPTIONS-SENTINEL-4"
		narrReply       = "REPLY-NARRATION-SENTINEL-1 An obsidian door waits."
		eventReply      = "REPLY-EVENT-SENTINEL-2"
		impersonateRep  = "REPLY-IMPERSONATE-SENTINEL-3"
		rewriteRep      = "REPLY-REWRITE-SENTINEL-4"
		memoryRep       = "REPLY-MEMORY-SENTINEL-5"
	)

	a.Model.Queue("narration",
		mock.Reply{Text: narrReply},
		mock.Reply{Text: eventReply},
		mock.Reply{Text: impersonateRep},
		mock.Reply{Text: rewriteRep},
	)
	a.Model.Queue("quantifier",
		harness.QuantifierResult("", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
		objReport(),
	)
	a.Model.Queue("objective_check",
		mock.Reply{Text: `[{"key":"arrive","done":false}]`},
		mock.Reply{Text: `[{"key":"arrive","done":false}]`},
	)
	a.Model.Queue("memory", sceneReply(memoryRep))
	a.Model.Queue("options", mock.Reply{Text: "<Option>REPLY-OPTIONS-SENTINEL-6</Option>"})

	a.Run(actionPrompt)
	a.Run("/impersonate " + impersonateHint)
	a.Run("/options " + optionsHint)
	lastID := a.Last().ID
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {rewriteHint}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	calls := a.Calls()
	seenKinds := map[story.CallKind]bool{}
	sentinels := []string{
		actionPrompt, impersonateHint, rewriteHint, optionsHint,
		"PROMPT-OBJ-SENTINEL", "PROMPT-EVENT-SENTINEL",
		"REPLY-NARRATION-SENTINEL-1", eventReply, impersonateRep, rewriteRep, memoryRep,
		"REPLY-OPTIONS-SENTINEL-6",
	}
	for _, c := range calls {
		seenKinds[c.Kind] = true
		if c.At.IsZero() || c.Role == "" || c.Kind == "" || c.ConnectionName == "" || c.Provider == "" || c.Model == "" {
			t.Fatalf("call %d missing metadata: %+v", c.ID, c)
		}
		if len(c.RawRequest) != 0 || len(c.RawResponse) != 0 || c.ParsedText != "" {
			t.Fatalf("call %d (%s) stored prompt or reply: req=%q resp=%q parsed=%q", c.ID, c.Kind, c.RawRequest, c.RawResponse, c.ParsedText)
		}
		detail := getHTML(t, a, fmt.Sprintf("/fragment/llm-messages/%d", c.ID))
		for _, forbidden := range []string{"Raw Request JSON", "Raw Response JSON", "<summary>System</summary>", "<summary>User</summary>", "<summary>Response</summary>"} {
			if strings.Contains(detail, forbidden) {
				t.Errorf("record dialog %d (%s) shows %q: %s", c.ID, c.Kind, forbidden, detail)
			}
		}
		if !strings.Contains(detail, "No prompt or reply is stored for this call.") {
			t.Errorf("record dialog %d (%s) missing omitted notice: %s", c.ID, c.Kind, detail)
		}
		for _, s := range sentinels {
			if strings.Contains(detail, s) || strings.Contains(c.Error, s) {
				t.Fatalf("call %d (%s) leaked sentinel %q", c.ID, c.Kind, s)
			}
		}
	}
	for _, want := range []story.CallKind{
		story.CallNarration, story.CallImpersonate, story.CallEvent, story.CallRewrite,
		story.CallQuantifier, story.CallObjectiveCheck, story.CallOptions, story.CallStoryMemory,
	} {
		if !seenKinds[want] {
			t.Fatalf("missing call kind %q in %+v", want, seenKinds)
		}
	}
	panel := a.Screen("llm-messages")
	contains(t, panel, `<span class="llm-message-unprompted">UNPROMPTED: 1</span>`, "Obsidian Vault")
}

// [docs/specs/llm_messages.md] SCENARIO: 15
func TestStopStoringPromptsRedactsProviderErrorsAndKeepsFailureBannerWorking(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"true"},
		"purge":                {"true"},
	})

	const (
		promptEcho = "PROMPT-ECHO-IN-ERROR-777"
		replyEcho  = "UNPARSEABLE-REPLY-ECHO-888"
		netEcho    = "NET-DETAIL-ECHO-999"
	)

	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{
		Kind:       ports.ErrHTTP,
		Status:     400,
		Detail:     "invalid content near " + promptEcho,
		RawRequest: `{"messages":[{"role":"user","content":"` + promptEcho + `"}]}`,
	}})
	a.Run("send " + promptEcho)

	narrators := a.CallsOf(failure.Narrator)
	if len(narrators) != 1 {
		t.Fatalf("narrator calls = %d, want 1", len(narrators))
	}
	if narrators[0].Error != "LLM API returned HTTP 400" {
		t.Fatalf("narrator Error = %q, want LLM API returned HTTP 400", narrators[0].Error)
	}
	if len(narrators[0].RawRequest) != 0 || len(narrators[0].RawResponse) != 0 || narrators[0].ParsedText != "" {
		t.Fatalf("failed call retained prompt/reply: %+v", narrators[0])
	}
	banner := a.Screen("failure-banner")
	if !strings.Contains(banner, "Narrator failed") || !strings.Contains(banner, "LLM API returned HTTP 400") {
		t.Fatalf("failure banner missing safe summary: %s", banner)
	}
	if strings.Contains(banner, promptEcho) {
		t.Fatalf("failure banner leaked echoed prompt: %s", banner)
	}
	settingsHTML := a.Screen("settings")
	if !strings.Contains(settingsHTML, "Degraded") || !strings.Contains(settingsHTML, "LLM API returned HTTP 400") || strings.Contains(settingsHTML, promptEcho) {
		t.Fatalf("settings role health unexpected: %s", settingsHTML)
	}

	a.Model.Queue("narration", mock.Reply{Text: "You step forward."})
	a.Model.Queue("quantifier",
		mock.Reply{Text: "bad json " + replyEcho},
		mock.Reply{Text: "still bad " + replyEcho},
	)
	a.Run("recover narrator")

	quants := a.CallsOf(failure.Quantifier)
	if len(quants) == 0 {
		t.Fatal("expected quantifier calls")
	}
	for _, q := range quants {
		if strings.Contains(q.Error, replyEcho) || len(q.RawRequest) != 0 || len(q.RawResponse) != 0 || q.ParsedText != "" {
			t.Fatalf("quantifier leaked or retained data: %+v", q)
		}
		if q.Error != "Failed to parse LLM response as a room report" {
			t.Fatalf("quantifier Error = %q, want Failed to parse LLM response as a room report", q.Error)
		}
	}
	banner = a.Screen("failure-banner")
	if strings.Contains(banner, "Narrator failed") || !strings.Contains(banner, "Quantifier failed") || strings.Contains(banner, replyEcho) {
		t.Fatalf("banner after recovery = %s", banner)
	}

	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{
		Kind:   ports.ErrNetwork,
		URL:    "https://provider.example/v1/chat/completions",
		Detail: "proxy echoed " + netEcho,
	}})
	a.Run("net fail")
	narrators = a.CallsOf(failure.Narrator)
	lastNarr := narrators[len(narrators)-1]
	if lastNarr.Error != "LLM network error" || strings.Contains(lastNarr.Error, netEcho) {
		t.Fatalf("network error = %q, want LLM network error", lastNarr.Error)
	}

	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{
		Kind: ports.ErrTimeout, ElapsedSecs: 31, TimeoutSecs: 30, Detail: "proxy echoed " + netEcho,
	}})
	a.Run("slow fail")
	narrators = a.CallsOf(failure.Narrator)
	lastNarr = narrators[len(narrators)-1]
	if want := "LLM request timed out after 31 s (call timeout: 30 s)"; lastNarr.Error != want {
		t.Fatalf("timeout error = %q, want %q", lastNarr.Error, want)
	}

	a.Model.Queue("narration", mock.Reply{Text: "All clear."})
	a.Model.Queue("quantifier", objReport())
	a.Run("all clear")
	if harness.BannerLines(a.Screen("failure-banner")) != 0 {
		t.Fatalf("expected failure banner to clear after recovery: %s", a.Screen("failure-banner"))
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 16
func TestLLMMessagesPanelShowsNoticeOnlyWhenStopStoringPromptsIsOn(t *testing.T) {
	t.Parallel()
	a := harness.New(t)

	offPanel := a.Screen("llm-messages")
	if strings.Contains(offPanel, "llm-messages-notice") {
		t.Fatalf("notice shown while StopStoringPrompts is off: %s", offPanel)
	}

	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"true"},
		"purge":                {"false"},
	})
	onPanel := a.Screen("llm-messages")
	if !strings.Contains(onPanel, `id="llm-messages-notice"`) {
		t.Fatalf("notice missing while StopStoringPrompts is on: %s", onPanel)
	}
	if !strings.Contains(onPanel, "Prompts and replies are not stored.") || !strings.Contains(onPanel, "story itself") {
		t.Fatalf("notice copy does not explain prompt omission and story storage: %s", onPanel)
	}
	if strings.Contains(strings.ToLower(onPanel), "nothing is stored") {
		t.Fatalf("notice falsely claims nothing is stored: %s", onPanel)
	}

	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"false"},
	})
	afterOff := a.Screen("llm-messages")
	if strings.Contains(afterOff, "llm-messages-notice") {
		t.Fatalf("notice remained after turning StopStoringPrompts off: %s", afterOff)
	}
}

// [docs/specs/llm_messages.md] SCENARIO: 17
func TestForcedStorePromptsFalseOmitsPromptsRedactsErrorsAndShowsNotice(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithStorePrompts(false))
	if storedSettings(t, a).StopStoringPrompts {
		t.Fatal("expected DB StopStoringPrompts to remain false")
	}

	panel := a.Screen("llm-messages")
	if !strings.Contains(panel, `id="llm-messages-notice"`) {
		t.Fatalf("notice missing when store_prompts is forced off: %s", panel)
	}

	const (
		promptSentinel = "FORCED-ACTION-PROMPT-101"
		replySentinel  = "FORCED-NARRATION-REPLY-102"
		errEcho        = "FORCED-ERROR-ECHO-103"
	)

	a.Model.Queue("narration", mock.Reply{Text: replySentinel})
	a.Run(promptSentinel)

	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{
		Kind:       ports.ErrHTTP,
		Status:     400,
		Detail:     "bad request near " + errEcho,
		RawRequest: `{"messages":[{"role":"user","content":"` + errEcho + `"}]}`,
	}})
	a.Run("fail " + errEcho)

	calls := a.Calls()
	if len(calls) < 2 {
		t.Fatalf("expected at least 2 calls, got %d", len(calls))
	}
	for _, c := range calls {
		if len(c.RawRequest) != 0 || len(c.RawResponse) != 0 || c.ParsedText != "" {
			t.Fatalf("call %d (%s) retained prompt or reply: %+v", c.ID, c.Kind, c)
		}
		for _, secret := range []string{promptSentinel, replySentinel, errEcho} {
			if strings.Contains(c.Error, secret) {
				t.Fatalf("call %d Error leaked %q: %q", c.ID, secret, c.Error)
			}
		}
		if c.At.IsZero() || c.Role == "" || c.Kind == "" || c.ConnectionName == "" || c.Provider == "" || c.Model == "" {
			t.Fatalf("call %d missing metadata: %+v", c.ID, c)
		}
	}

	narrators := a.CallsOf(failure.Narrator)
	if len(narrators) != 2 {
		t.Fatalf("narrator calls = %d, want 2", len(narrators))
	}
	if narrators[1].Error != "LLM API returned HTTP 400" {
		t.Fatalf("failed narrator Error = %q, want LLM API returned HTTP 400", narrators[1].Error)
	}
}
