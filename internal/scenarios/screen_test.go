package scenarios_test

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	templateRe = regexp.MustCompile(`<template data-part="([^"]+)">`)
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
// PARTIAL: the slice has no `settings`, `prompt-presets`, `worlds` or `games` part, so this
// test makes a read of the parts that the slice has fail: `story-log` and `visual-sidebar`.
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
// PARTIAL: uses `POST /games` with a Display name to change the active Game's header name
// and bump the revision (`POST /games/:id/settings` comes in a later slice).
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
// PARTIAL: tests `failure-banner`, `settings`, and `llm-messages`; `prompt-presets`, `worlds`,
// and `games` come in later slices.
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
// PARTIAL: tests GET /, all implemented GET /screen?parts=<name> (including `.edit-actions` in
// `story-log`), and GET /fragment/games/new; other dialog openers come in a later slice.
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

	for _, part := range []string{"header", "failure-banner", "visual-sidebar", "options-dock", "more-actions-control", "send-control", "autoplay-start-control", "autoplay-controls", "status-display", "settings", "llm-messages"} {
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
// PARTIAL: checks all implemented tab parts (including `settings` and `llm-messages`);
// `prompt-presets`, `worlds`, and `games` parts come in later slices.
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
