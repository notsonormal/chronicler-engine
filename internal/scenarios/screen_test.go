package scenarios_test

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	templateRe = regexp.MustCompile(`<template data-part="([^"]+)"[^>]*>`)
	stampRe    = regexp.MustCompile(`^[0-9a-f-]+:[0-9]+$`)
)

func partsOf(body string) []string {
	var names []string
	for _, m := range templateRe.FindAllStringSubmatch(body, -1) {
		names = append(names, m[1])
	}
	return names
}

// [docs/specs/screen.md] SCENARIO: 8
func TestScreenAnswersOneTemplateForEachPartInTheOrderAsked(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Get("/screen?parts=status-display,header,story-log")
	if rec.Code != 200 || !slices.Equal(partsOf(rec.Body.String()), []string{"status-display", "header", "story-log"}) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("X-Revision"); !stampRe.MatchString(got) || got != a.Ledger.Stamp() {
		t.Fatalf("X-Revision %q, stamp %q", got, a.Ledger.Stamp())
	}
	if rec.Header().Get("X-Game") != a.Game.String() {
		t.Fatalf("X-Game %q", rec.Header().Get("X-Game"))
	}
}

// [docs/specs/screen.md] SCENARIO: 9
func TestAMissingUnknownOrRepeatedPartAnswers400AndRendersNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, path := range []string{
		"/screen", "/screen?parts=", "/screen?parts=nonsense", "/screen?parts=header,header", "/screen?parts=header,,story-log",
		"/screen?parts=header&parts=story-log", "/screen?parts=,", "/screen?parts=header,nonsense",
	} {
		before := a.Get("/changes").Body.String()
		rec := a.Get(path)
		if rec.Code != 400 || strings.Contains(rec.Body.String(), "<template") ||
			!strings.HasPrefix(rec.Body.String(), `<div class="error-message">`) {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
		if after := a.Get("/changes").Body.String(); after != before {
			t.Errorf("%s moved the revision: %s -> %s", path, before, after)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 10
// PARTIAL: failing prompt-presets, worlds and games parts are untested.
func TestAPartThatFailsToRenderFailsTheWholeScreenWithItsFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	readFailure := errors.New("the story table is unreadable")
	a.Faults.Fail("Story", readFailure)
	for _, parts := range []string{"header,story-log", "header,visual-sidebar", "visual-sidebar"} {
		rec := a.Get("/screen?parts=" + parts)
		body := rec.Body.String()
		if rec.Code != 500 || rec.Header().Get("HX-Reswap") != "" {
			t.Errorf("%s: %d, HX-Reswap %q", parts, rec.Code, rec.Header().Get("HX-Reswap"))
		}
		if !strings.HasPrefix(body, `<div class="error-message">`) || !strings.Contains(body, readFailure.Error()) {
			t.Errorf("%s: the body does not name the failure: %s", parts, body)
		}
		if strings.Contains(body, "<template") || strings.Contains(body, "game-title") || strings.Contains(body, "log-entry") {
			t.Errorf("%s: the body renders a part: %s", parts, body)
		}
	}
	a.Faults.Heal("Story")
	a.Faults.Fail("Settings", errors.New("the settings row is unreadable"))
	settingsErr := a.Get("/screen?parts=header,settings")
	if settingsErr.Code != 500 || settingsErr.Header().Get("HX-Reswap") != "" ||
		!strings.Contains(settingsErr.Body.String(), "settings row is unreadable") ||
		strings.Contains(settingsErr.Body.String(), "<template") {
		t.Errorf("settings fault: %d %s", settingsErr.Code, settingsErr.Body)
	}
	a.Faults.Heal("Settings")
	a.Faults.Fail("NewestPerRole", errors.New("the llm_messages table is unreadable"))
	banner := a.Get("/screen?parts=failure-banner")
	if banner.Code != 500 || !strings.Contains(banner.Body.String(), "llm_messages table is unreadable") || strings.Contains(banner.Body.String(), "<template") {
		t.Errorf("failure-banner fault: %d %s", banner.Code, banner.Body)
	}
	a.Faults.Heal("NewestPerRole")
	a.PutState(func(s *story.SwipeState) { s.CurrentRoomID = "non_existent_room" })
	brokenSidebar := a.Get("/screen?parts=visual-sidebar")
	if brokenSidebar.Code != 500 || brokenSidebar.Header().Get("HX-Reswap") != "" ||
		!strings.Contains(brokenSidebar.Body.String(), "non_existent_room") ||
		strings.Contains(brokenSidebar.Body.String(), "<template") ||
		strings.Contains(brokenSidebar.Body.String(), `id="visual-sidebar"`) {
		t.Errorf("broken sidebar room: %d %s", brokenSidebar.Code, brokenSidebar.Body)
	}
	a.StartGame("tower", "amy", nil)
	rec := a.Get("/screen?parts=header")
	if rec.Code != 200 || !slices.Equal(partsOf(rec.Body.String()), []string{"header"}) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

// [docs/specs/screen.md] SCENARIO: 13
func TestWorldsPartFailsWhenGamesCannotBeRead(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	readFailure := errors.New("games index unreadable")
	a.Faults.Fail("ListAllGameIDs", readFailure)
	rec := a.Get("/screen?parts=worlds")
	body := rec.Body.String()
	if rec.Code != 500 {
		t.Fatalf("status = %d, want 500: %s", rec.Code, body)
	}
	if !strings.Contains(body, readFailure.Error()) || strings.Contains(body, "<template") {
		t.Fatalf("body = %s, want failure message without template", body)
	}
}

// [docs/specs/screen.md] SCENARIO: 14
func TestInvalidGamesPageAnswers400AndRendersNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, value := range []string{"0", "-1", "two", ""} {
		rec := a.Get("/screen?parts=games&games_page=" + value)
		body := rec.Body.String()
		if rec.Code != 400 || !strings.Contains(body, "games_page") || strings.Contains(body, "<template") {
			t.Errorf("games_page=%q: %d %s", value, rec.Code, body)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 35
func TestInvalidHistoryPageAnswers400AndRendersNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, value := range []string{"0", "-1", "two", ""} {
		rec := a.Get("/screen?parts=story-history&history_page=" + value)
		body := rec.Body.String()
		if rec.Code != 400 || !strings.Contains(body, "history_page") || strings.Contains(body, "<template") {
			t.Errorf("history_page=%q: %d %s", value, rec.Code, body)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 36
func TestInvalidContextModeAnswers400AndRendersNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, value := range []string{"previous", "raw", "1"} {
		rec := a.Get("/screen?parts=context&context_mode=" + value)
		body := rec.Body.String()
		if rec.Code != 400 || !strings.Contains(body, "context_mode") || strings.Contains(body, "<template") {
			t.Errorf("context_mode=%q: %d %s", value, rec.Code, body)
		}
	}
	for _, valid := range []string{"", "next", "sent"} {
		rec := a.Get("/screen?parts=context&context_mode=" + valid)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `<template data-part="context">`) {
			t.Errorf("valid context_mode=%q: %d %s", valid, rec.Code, rec.Body.String())
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 12
func TestWithNoActiveGameTheGamePartsRenderEmptyAndTheHeaderSaysSo(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/screen?parts=header,story-log,visual-sidebar,options-dock,status-display,games")
	body := rec.Body.String()
	if rec.Code != 200 || rec.Header().Get("X-Game") != "" {
		t.Fatalf("%d %q", rec.Code, rec.Header())
	}
	for _, want := range []string{
		`<template data-part="header"><span class="game-title">Chronicler Engine</span><span class="game-name">No active game</span></template>`,
		`<template data-part="story-log"></template>`, `<template data-part="visual-sidebar"></template>`,
		`<template data-part="options-dock"></template>`,
		`<template data-part="status-display"><span class="status ready" data-status="idle">Ready</span></template>`,
		`<template data-part="games">`,
		`id="game-new-open"`,
		`hx-get="/fragment/games/new"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s\nin %s", want, body)
		}
	}
	header, _, _ := strings.Cut(strings.TrimPrefix(body, `<template data-part="header">`), "</template>")
	for _, control := range []string{"<button", "<input", "<a ", "<select", "hx-", "onclick"} {
		if strings.Contains(header, control) {
			t.Errorf("the header holds a control (%s): %s", control, header)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 11
// PARTIAL: the write is POST /games, not POST /games/:id/settings, and the revision is only checked
// to differ.
func TestScreenCarriesRevisionOfChangesAndWriteMovesIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Get("/screen?parts=header")
	firstRev := first.Header().Get("X-Revision")
	if firstRev != a.Ledger.Stamp() {
		t.Fatalf("first X-Revision %q != changes %q", firstRev, a.Ledger.Stamp())
	}

	form := harness.CreateForm(t, a, "tower", "amy")
	form.Set("display_name", "Renamed Realm")
	created := a.Post("/games", form)
	if created.Code != 200 {
		t.Fatalf("POST /games = %d %s", created.Code, created.Body)
	}
	second := a.Get("/screen?parts=header")
	secondRev := second.Header().Get("X-Revision")
	if secondRev == firstRev || secondRev != a.Ledger.Stamp() {
		t.Fatalf("revision did not advance cleanly: %q -> %q (changes %q)", firstRev, secondRev, a.Ledger.Stamp())
	}
	body := second.Body.String()
	if !strings.Contains(body, `<span class="game-name">Renamed Realm</span>`) {
		t.Fatalf("header missing new Display name: %s", body)
	}
	for _, control := range []string{"<button", "<input", "<a ", "<select", "hx-"} {
		if strings.Contains(body, control) {
			t.Errorf("header holds control %s: %s", control, body)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 15
func TestPartWhoseReadFailsAnswersFailureNotConfigurationError(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("NewestPerRole", errors.New("messages read failure"))
	for _, part := range []string{"failure-banner", "settings"} {
		rec := a.Get("/screen?parts=" + part)
		body := rec.Body.String()
		if rec.Code != 500 || !strings.Contains(body, "messages read failure") || strings.Contains(body, "Configuration error") {
			t.Fatalf("%s fault: %d %s", part, rec.Code, body)
		}
	}
	a.Faults.Heal("NewestPerRole")
	a.Faults.Fail("ListLLMMessages", errors.New("messages list failure"))
	rec := a.Get("/screen?parts=llm-messages")
	body := rec.Body.String()
	if rec.Code != 500 || !strings.Contains(body, "messages list failure") || strings.Contains(body, "Configuration error") {
		t.Fatalf("llm-messages fault: %d %s", rec.Code, body)
	}
}

// [docs/specs/screen.md] SCENARIO: 28
// PARTIAL: the prompt-presets, worlds and games parts and most dialog openers are untested.
func TestEachFormAndReportSlotPanelRendersOneErrorSlot(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithAssets(assets.Files))
	shell := a.Get("/")
	if shell.Code != 200 {
		t.Fatalf("GET / = %d", shell.Code)
	}
	shellBody := shell.Body.String()
	for _, want := range []string{
		`<div class="notice-report" data-error-slot="notice" data-report></div>`,
		`<div class="rewrite-refusal" data-error-slot="rewrite" role="alert" hidden></div>`,
		`<div class="inline-error-slot" data-error-slot="autoplay" hidden></div>`,
		`<div class="inline-error-slot" data-error-slot="action" hidden></div>`,
	} {
		if !strings.Contains(shellBody, want) {
			t.Errorf("shell missing slot %s", want)
		}
	}
	if got := strings.Count(shellBody, "data-error-slot="); got != 4 {
		t.Errorf("expected 4 error slots in shell, got %d", got)
	}

	dlg := a.Get("/fragment/games/new")
	if dlg.Code != 200 {
		t.Fatalf("GET /fragment/games/new = %d", dlg.Code)
	}
	dlgBody := dlg.Body.String()
	if !strings.Contains(dlgBody, `<div class="inline-error-slot" data-error-slot="game-settings" hidden></div>`) ||
		strings.Count(dlgBody, "data-error-slot=") != 1 {
		t.Errorf("new game dialog error slots: %s", dlgBody)
	}

	logBody := a.Screen("story-log")
	editActions := strings.Count(logBody, `<div class="edit-actions">`)
	editSlots := strings.Count(logBody, `<div class="inline-error-slot" data-error-slot="edit-`)
	if editActions == 0 || editActions != editSlots || strings.Count(logBody, "data-error-slot=") != editActions {
		t.Errorf("story-log edit-actions (%d) vs error slots (%d / %d): %s",
			editActions, editSlots, strings.Count(logBody, "data-error-slot="), logBody)
	}

	for _, part := range []string{"header", "failure-banner", "visual-sidebar", "options-dock", "more-actions-control", "send-control", "autoplay-start-control", "autoplay-controls", "status-display", "context", "settings", "llm-messages"} {
		body := a.Screen(part)
		if strings.Contains(body, "data-error-slot=") {
			t.Errorf("part %s unexpectedly holds an error slot: %s", part, body)
		}
	}
	connDlg := a.Get("/fragment/connections/new")
	if connDlg.Code != 200 || !strings.Contains(connDlg.Body.String(), `<div class="inline-error-slot" data-error-slot="connection-form" hidden></div>`) {
		t.Errorf("new connection dialog error slot: %d %s", connDlg.Code, connDlg.Body)
	}
	editConnDlg := a.Get("/fragment/connections/c1/edit")
	if editConnDlg.Code != 200 || strings.Count(editConnDlg.Body.String(), `data-error-slot="connection-form"`) != 1 {
		t.Errorf("edit connection dialog error slot: %d %s", editConnDlg.Code, editConnDlg.Body)
	}
	msgID, err := a.Store.RecordCall(a.T.Context(), story.LLMMessage{
		Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", ParsedText: "ok", At: harness.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	llmDlg := a.Get("/fragment/llm-messages/" + strconv.FormatInt(msgID, 10))
	if llmDlg.Code != 200 || strings.Contains(llmDlg.Body.String(), "data-error-slot=") {
		t.Errorf("llm message dialog unexpectedly holds an error slot: %d %s", llmDlg.Code, llmDlg.Body)
	}
}

var (
	dialogOpenerTagRe = regexp.MustCompile(`<[^>]*hx-target="#edit-dialog-body"[^>]*>`)
	htmlAttrIDRe      = regexp.MustCompile(`\bid="([^"]*)"`)
)

// [docs/specs/screen.md] SCENARIO: 29
// PARTIAL: the prompt-presets, worlds and games parts are untested.
func TestEachControlThatOpensDialogRendersUniqueID(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	if _, err := a.Store.RecordCall(a.T.Context(), story.LLMMessage{
		GameID: &a.Game, Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", ParsedText: "ok", At: harness.Now,
	}); err != nil {
		t.Fatal(err)
	}
	if rec := a.Post("/connections/add", map[string][]string{"conn_name": {"Second"}, "conn_provider": {"mock"}, "conn_model": {"m2"}}); rec.Code != 200 {
		t.Fatalf("seed second conn: %d %s", rec.Code, rec.Body)
	}

	seen := map[string]string{}
	openerCount := 0
	for _, part := range []string{"header", "failure-banner", "story-log", "visual-sidebar", "options-dock", "status-display", "settings", "llm-messages", "more-actions-control", "send-control", "autoplay-start-control", "autoplay-controls"} {
		body := a.Screen(part)
		for _, tag := range dialogOpenerTagRe.FindAllString(body, -1) {
			openerCount++
			m := htmlAttrIDRe.FindStringSubmatch(tag)
			if m == nil || m[1] == "" {
				t.Fatalf("part %s opener lacks id: %s", part, tag)
			}
			if prev, dup := seen[m[1]]; dup {
				t.Fatalf("duplicate opener id %q in %s and %s", m[1], prev, part)
			}
			seen[m[1]] = part
		}
	}
	if openerCount < 6 {
		t.Fatalf("expected at least 6 dialog openers across settings and llm-messages, got %d", openerCount)
	}
}

// [docs/specs/screen.md] SCENARIO: 31
func TestTwoTabsPlayIndependentlyThroughNamedRequests(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	g1 := a.Game
	form2 := harness.CreateForm(t, a, "tower", "amy")
	form2.Set("display_name", "Tab Two Tale")
	if rec := a.Post("/games", form2); rec.Code != 200 {
		t.Fatalf("create g2 = %d %s", rec.Code, rec.Body)
	}
	g2 := activeGame(t, a)

	s1 := a.Get("/screen?parts=header,story-log,games&game=" + g1.String())
	s2 := a.Get("/screen?parts=header,story-log,games&game=" + g2.String())
	if s1.Header().Get("X-Game") != g1.String() || !strings.Contains(s1.Body.String(), "The Tower") || !strings.Contains(s1.Body.String(), "id=\"game-row-"+g2.String()+"\"") {
		t.Fatalf("tab 1 screen: X-Game=%q body=%s", s1.Header().Get("X-Game"), s1.Body.String())
	}
	if s2.Header().Get("X-Game") != g2.String() || !strings.Contains(s2.Body.String(), "Tab Two Tale") || !strings.Contains(s2.Body.String(), "id=\"game-row-"+g1.String()+"\"") {
		t.Fatalf("tab 2 screen: X-Game=%q body=%s", s2.Header().Get("X-Game"), s2.Body.String())
	}

	a.Model.Queue("narration", mock.Reply{Text: "Story one moves."})
	a.Model.Queue("narration", mock.Reply{Text: "Story two moves."})
	if rec := a.Post("/action", harness.Command("first"), "X-Chronicler-Game", g1.String()); rec.Code != 200 {
		t.Fatalf("tab 1 action = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/action", harness.Command("second"), "X-Chronicler-Game", g2.String()); rec.Code != 200 {
		t.Fatalf("tab 2 action = %d %s", rec.Code, rec.Body)
	}
	a.WaitFor(func() bool {
		ctx := context.Background()
		return !a.Engine.Status(ctx, g1).Busy && !a.Engine.Status(ctx, g2).Busy
	})

	msgs1, err := a.Store.Story(context.Background(), g1)
	if err != nil || len(msgs1) != 3 {
		t.Fatalf("g1 story = %+v err=%v", msgs1, err)
	}
	msgs2, err := a.Store.Story(context.Background(), g2)
	if err != nil || len(msgs2) != 3 {
		t.Fatalf("g2 story = %+v err=%v", msgs2, err)
	}
	d1 := a.Get("/debug/state?game=" + g1.String())
	d2 := a.Get("/debug/state?game=" + g2.String())
	if d1.Code != 200 || d2.Code != 200 || d1.Body.String() == d2.Body.String() {
		t.Fatalf("debug state: %d %s / %d %s", d1.Code, d1.Body, d2.Code, d2.Body)
	}
	room2 := a.Get("/fragment/message/"+strconv.FormatInt(int64(msgs2[len(msgs2)-1].ID), 10)+"/room", "X-Chronicler-Game", g2.String())
	if room2.Code != 200 {
		t.Fatalf("room dialog for g2 = %d %s", room2.Code, room2.Body)
	}
}

var storyTokenAttrRe = regexp.MustCompile(`<template data-part="story-log" data-token="([^"]+)">`)

func extractStoryToken(t *testing.T, body string) string {
	t.Helper()
	m := storyTokenAttrRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("missing story-log data-token in:\n%s", body)
	}
	return m[1]
}

// [docs/specs/screen.md] SCENARIO: 32
func TestMatchingStoryTokenSkipsReadingAndRenderingStoryLog(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Get("/screen?parts=story-log,status-display")
	if first.Code != 200 {
		t.Fatalf("first screen = %d %s", first.Code, first.Body)
	}
	token := extractStoryToken(t, first.Body.String())
	if !strings.Contains(first.Body.String(), `id="entry-1"`) {
		t.Fatalf("first screen missing entry-1:\n%s", first.Body.String())
	}

	// Any story read on hit would fail the screen with 500.
	a.Faults.Fail("Story", errors.New("story-log must not read storage on token hit"))
	hit := a.Get("/screen?parts=story-log,status-display&story_token=" + url.QueryEscape(token))
	if hit.Code != 200 {
		t.Fatalf("hit screen = %d %s", hit.Code, hit.Body)
	}
	hitBody := hit.Body.String()
	wantUnchanged := `<template data-part="story-log" data-unchanged></template>`
	if !strings.Contains(hitBody, wantUnchanged) {
		t.Fatalf("hit missing data-unchanged:\n%s", hitBody)
	}
	if !strings.Contains(hitBody, `<template data-part="status-display">`) {
		t.Fatalf("hit missing status-display:\n%s", hitBody)
	}
	if hit.Header().Get("X-Revision") == "" || hit.Header().Get("X-Game") != a.Game.String() {
		t.Fatalf("headers: rev=%q game=%q", hit.Header().Get("X-Revision"), hit.Header().Get("X-Game"))
	}
}

// [docs/specs/screen.md] SCENARIO: 33
func TestStoryTokenMissesOnStoryChangesStateTransitionsSwitchesAndRestarts(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	getFull := func(path string) (string, string) {
		rec := a.Get(path)
		if rec.Code != 200 {
			t.Fatalf("%s = %d %s", path, rec.Code, rec.Body)
		}
		body := rec.Body.String()
		return body, extractStoryToken(t, body)
	}
	assertMiss := func(label, prevToken string) string {
		t.Helper()
		body, next := getFull("/screen?parts=story-log&story_token=" + url.QueryEscape(prevToken))
		if strings.Contains(body, "data-unchanged") {
			t.Fatalf("%s unexpectedly returned data-unchanged:\n%s", label, body)
		}
		if next == prevToken {
			t.Fatalf("%s kept old token %q", label, prevToken)
		}
		return next
	}

	_, tok := getFull("/screen?parts=story-log")

	// Unknown or omitted token never 400s and renders full story-log.
	body, _ := getFull("/screen?parts=story-log&story_token=bogus-token")
	if !strings.Contains(body, `id="entry-1"`) {
		t.Fatalf("unknown token did not render full story-log:\n%s", body)
	}

	// Story writes miss.
	if rec := a.Post("/history/1", url.Values{"text": {"Edited opening."}}); rec.Code != 200 {
		t.Fatalf("edit = %d %s", rec.Code, rec.Body)
	}
	tok = assertMiss("EditMessage", tok)

	// Held Job flips busy + pending row, replacing pending text with another held Job misses,
	// then completion flips back.
	release := a.Held("look around", mock.Reply{Text: "You see stone walls."})
	tok = assertMiss("busy + pending", tok)
	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("stop first held = %d %s", rec.Code, rec.Body)
	}
	release()
	a.WaitLate(1)
	release2 := a.Held("listen at the door", mock.Reply{Text: "You hear footsteps."})
	bodyPending2, tok := getFull("/screen?parts=story-log&story_token=" + url.QueryEscape(tok))
	if strings.Contains(bodyPending2, "data-unchanged") || !strings.Contains(bodyPending2, "listen at the door") {
		release2()
		a.Done()
		t.Fatalf("pending text change did not miss and render new pending text:\n%s", bodyPending2)
	}
	release2()
	a.Done()
	tok = assertMiss("idle after job", tok)

	// SaveWorld and SavePersona miss.
	w, err := a.Store.World(context.Background(), "tower")
	if err != nil {
		t.Fatal(err)
	}
	w.Description = "Updated world description."
	if err := a.Store.SaveWorld(context.Background(), w.WorldMeta); err != nil {
		t.Fatal(err)
	}
	tok = assertMiss("SaveWorld", tok)

	p, err := a.Store.Persona(context.Background(), "amy")
	if err != nil {
		t.Fatal(err)
	}
	p.Name = "Amelia"
	if err := a.Store.SavePersona(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	tok = assertMiss("SavePersona", tok)

	// UpdateGameSettings misses.
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		g, e := tx.Game()
		if e != nil {
			return e
		}
		g.Settings.AllowRoomChange = true
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	tok = assertMiss("UpdateGameSettings", tok)

	// Game switch misses.
	g2Form := harness.CreateForm(t, a, "tower", "amy")
	g2Form.Set("display_name", "Second Game")
	if rec := a.Post("/games", g2Form); rec.Code != 200 {
		t.Fatalf("create g2 = %d %s", rec.Code, rec.Body)
	}
	g2 := activeGame(t, a)
	bodyG2 := a.Get("/screen?parts=story-log&game=" + g2.String() + "&story_token=" + url.QueryEscape(tok)).Body.String()
	tokG2 := extractStoryToken(t, bodyG2)
	if tokG2 == tok {
		t.Fatalf("switch game kept token %q", tok)
	}

	// Server restart misses.
	a.Restart()
	assertMiss("server restart", tokG2)

	// Story memory write indicator flip misses.
	memApp := newStoryMemoryApp(t, memShapeOneCut)
	_, memTok := func() (string, string) {
		rec := memApp.Get("/screen?parts=story-log")
		return rec.Body.String(), extractStoryToken(t, rec.Body.String())
	}()
	memGate, memStarted := make(chan struct{}), make(chan struct{})
	memApp.Model.Queue("narration", mock.Reply{Text: "Beyond the gate."})
	memApp.Model.Queue("memory", mock.Reply{Text: sceneReply("Cut.").Text, Gate: memGate, Started: memStarted})
	memApp.Act("walk out")
	<-memStarted
	memScreen := memApp.Get("/screen?parts=story-log&story_token=" + url.QueryEscape(memTok)).Body.String()
	if !strings.Contains(memScreen, "story-memory-line") {
		close(memGate)
		memApp.Done()
		t.Fatalf("expected story-memory-line during memory step:\n%s", memScreen)
	}
	memTokDuring := extractStoryToken(t, memScreen)
	close(memGate)
	memApp.Done()
	memAfter := memApp.Get("/screen?parts=story-log&story_token=" + url.QueryEscape(memTokDuring)).Body.String()
	if strings.Contains(memAfter, "story-memory-line") || strings.Contains(memAfter, "data-unchanged") {
		t.Fatalf("expected miss after memory step finished:\n%s", memAfter)
	}
}

// [docs/specs/screen.md] SCENARIO: 34
func TestNonStoryWritesKeepStoryTokenUnchanged(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Get("/screen?parts=story-log")
	tok := extractStoryToken(t, first.Body.String())

	// Non-story writes: Settings, Dock, Failure, Memory, Cards, Rewrite chat, LLM call.
	if rec := a.Post("/settings/text-check", url.Values{"check_mode": {"spell"}}); rec.Code != 200 {
		t.Fatalf("text-check = %d %s", rec.Code, rec.Body)
	}
	if _, err := a.Store.RecordCall(context.Background(), story.LLMMessage{
		GameID: &a.Game, Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", ParsedText: "ok", At: harness.Now,
	}); err != nil {
		t.Fatal(err)
	}
	lastID := a.Last().ID
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		if e := tx.SetDock(story.Dock{Offered: []string{"Wait"}}); e != nil {
			return e
		}
		if e := tx.SetFailure(&failure.Failure{Line: "warn"}); e != nil {
			return e
		}
		if _, e := tx.SaveMemoryEntries(lastID, 0, []story.NewMemoryEntry{{FirstMessageID: lastID, LastMessageID: lastID, WhatHappened: "w"}}); e != nil {
			return e
		}
		cardIDs, e := tx.SaveCardChanges(lastID, 0, []story.NewCardChange{{SourceMessageID: lastID, TargetKind: story.CardCharacter, TargetID: "ann", Field: story.FieldRole, NewText: "ally"}})
		if e != nil {
			return e
		}
		if e := tx.SetCardChangeUndone(cardIDs[0], true); e != nil {
			return e
		}
		if e := tx.SavePlayerChanges(story.NewPlayerChange{TargetKind: story.CardCharacter, TargetID: "ann", Field: story.FieldSecrets, NewText: "sec"}); e != nil {
			return e
		}
		reqID, e := tx.AddChatRequest(lastID, "shorter")
		if e != nil {
			return e
		}
		if _, e := tx.StoreDraft(lastID, reqID, "draft", nil); e != nil {
			return e
		}
		return tx.ShowDraft(lastID, reqID, 0)
	}); err != nil {
		t.Fatal(err)
	}

	a.Faults.Fail("Story", errors.New("non-story writes must not force story-log read"))
	rec := a.Get("/screen?parts=story-log,options-dock&story_token=" + url.QueryEscape(tok))
	if rec.Code != 200 {
		t.Fatalf("screen after non-story writes = %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `<template data-part="story-log" data-unchanged></template>`) {
		t.Fatalf("expected story-log data-unchanged:\n%s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Wait") {
		t.Fatalf("expected options-dock to update:\n%s", rec.Body.String())
	}
}
