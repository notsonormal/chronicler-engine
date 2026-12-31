package scenarios_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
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

	names := render.KnownParts
	all := a.Get(fmt.Sprintf("/screen?parts=%s&rewrite_message=%d", strings.Join(names, ","), a.Last().ID))
	if all.Code != 200 || !slices.Equal(partsOf(all.Body.String()), names) {
		t.Fatalf("all parts %v: %d %v", names, all.Code, partsOf(all.Body.String()))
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
	if header := a.Get("/screen?parts=header"); header.Code != 200 || !slices.Equal(partsOf(header.Body.String()), []string{"header"}) {
		t.Errorf("the header while the Settings read fails: %d %s", header.Code, header.Body)
	}
	a.Faults.Heal("Settings")
	a.Faults.Fail("NewestPerRole", errors.New("the llm_messages table is unreadable"))
	banner := a.Get("/screen?parts=failure-banner")
	if banner.Code != 500 || !strings.Contains(banner.Body.String(), "llm_messages table is unreadable") || strings.Contains(banner.Body.String(), "<template") {
		t.Errorf("failure-banner fault: %d %s", banner.Code, banner.Body)
	}
	a.Faults.Heal("NewestPerRole")
	for part, reads := range map[string][]string{
		"visual-sidebar": {"Game", "Story", "World"},
		"settings":       {"Settings", "NewestPerRole"},
		"prompt-presets": {"Settings", "Game", "Presets"},
		"worlds":         {"Worlds", "Personas", "ListAllGameIDs"},
		"games":          {"Worlds", "Personas", "Game", "ListSavedGames"},
	} {
		for _, method := range reads {
			a.Faults.Fail(method, errors.New("planted read failure"))
			rec := a.Get("/screen?parts=" + part)
			a.Faults.Heal(method)
			if body := rec.Body.String(); rec.Code != 500 || rec.Header().Get("HX-Reswap") != "" ||
				!strings.HasPrefix(body, `<div class="error-message">`) || !strings.Contains(body, "planted read failure") ||
				strings.Contains(body, "<template") {
				t.Errorf("%s with a failed %s: %d %s", part, method, rec.Code, body)
			}
		}
	}
	a.PutState(func(s *story.SwipeState) { s.CurrentRoomID = "non_existent_room" })
	brokenSidebar := a.Get("/screen?parts=visual-sidebar")
	if brokenSidebar.Code != 500 || brokenSidebar.Header().Get("HX-Reswap") != "" ||
		!strings.Contains(brokenSidebar.Body.String(), "non_existent_room") ||
		strings.Contains(brokenSidebar.Body.String(), "<template") ||
		strings.Contains(brokenSidebar.Body.String(), `id="visual-sidebar"`) {
		t.Errorf("broken sidebar room: %d %s", brokenSidebar.Code, brokenSidebar.Body)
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
func TestScreenCarriesRevisionOfChangesAndWriteMovesIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Get("/screen?parts=header")
	firstRev := first.Header().Get("X-Revision")
	if firstRev != a.Ledger.Stamp() {
		t.Fatalf("first X-Revision %q != changes %q", firstRev, a.Ledger.Stamp())
	}

	before := revisionOf(t, a)
	g, err := a.Store.Game(t.Context(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	g.DisplayName = "Renamed Realm"
	saved := a.Post(fmt.Sprintf("/games/%d/settings", a.Game), settingsFormValues(g))
	if saved.Code != 200 {
		t.Fatalf("POST /games/:id/settings = %d %s", saved.Code, saved.Body)
	}
	second := a.Get("/screen?parts=header")
	secondRev := second.Header().Get("X-Revision")
	if after := revisionOf(t, a); after <= before || secondRev != a.Ledger.Stamp() {
		t.Fatalf("the revision went from %d to %d, X-Revision %q (changes %q)", before, after, secondRev, a.Ledger.Stamp())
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
func TestEachFormAndReportSlotPanelRendersOneErrorSlot(t *testing.T) {
	t.Parallel()
	a := newFullApp(t)
	shell := checkErrorSlots(t, "the shell", a.Get("/").Body.String(), func(form string) bool {
		return form == "command-form" || form == "autoplay-form"
	})
	slices.Sort(shell)
	if !slices.Equal(shell, []string{"action", "autoplay", "notice", "rewrite"}) {
		t.Errorf("the shell holds the error slots %v", shell)
	}

	noForm := func(string) bool { return false }
	for part, html := range a.eachPart() {
		slots := checkErrorSlots(t, "the part "+part, html, noForm)
		if (part == "story-log") != (len(slots) > 0) {
			t.Errorf("the part %s holds the error slots %v", part, slots)
		}
	}
	for selection, html := range a.eachWorldsSelection() {
		checkErrorSlots(t, "the Worlds selection "+selection, html, noForm)
	}

	dialogSlots := 0
	for uri, html := range a.eachDialog() {
		dialogSlots += len(checkErrorSlots(t, "the dialog "+uri, html, func(string) bool { return true }))
	}
	if dialogSlots == 0 {
		t.Error("no dialog holds an error slot")
	}
}

// checkErrorSlots checks that each holder of a slot has exactly one as a direct child, and that no
// other element holds one. ownsSlot tells by the id of a form whether that form is a holder. It
// gives the names of the slots.
func checkErrorSlots(t *testing.T, where, html string, ownsSlot func(formID string) bool) []string {
	t.Helper()
	elements, err := pages.Elements(html)
	if err != nil {
		t.Fatal(err)
	}
	isHolder := func(e *pages.Element) bool {
		_, reports := e.Attrs["data-report-slot"]
		return reports || e.HasClass("edit-actions") || e.Tag == "form" && ownsSlot(e.Attrs["id"])
	}
	var names []string
	held := map[*pages.Element]int{}
	for _, e := range elements {
		name, isSlot := e.Attrs["data-error-slot"]
		if !isSlot {
			continue
		}
		names = append(names, name)
		if _, reports := e.Attrs["data-report"]; reports && e.Parent != nil && e.Parent.Attrs["id"] == "notice" {
			continue
		}
		if e.Parent == nil || !isHolder(e.Parent) {
			t.Errorf("%s: no form or panel holds the error slot %q as a direct child", where, name)
			continue
		}
		held[e.Parent]++
		if want, reports := e.Parent.Attrs["data-report-slot"]; reports && want != name {
			t.Errorf("%s: a panel names the error slot %q and holds %q", where, want, name)
		}
	}
	for _, e := range elements {
		if isHolder(e) && held[e] != 1 {
			t.Errorf("%s: <%s id=%q class=%q> holds %d error slots, want 1", where, e.Tag, e.Attrs["id"], e.Attrs["class"], held[e])
		}
	}
	return names
}

var htmlAttrIDRe = regexp.MustCompile(`\bid="([^"]*)"`)

// [docs/specs/screen.md] SCENARIO: 29
func TestEachControlThatOpensDialogRendersUniqueID(t *testing.T) {
	t.Parallel()
	a := newFullApp(t)
	parts := a.eachPart()
	checkOpenerIDs(t, parts)
	for _, part := range []string{"settings", "prompt-presets", "worlds", "games", "llm-messages"} {
		if !dialogOpenerTagRe.MatchString(parts[part]) {
			t.Errorf("the part %s opens no dialog", part)
		}
	}
	for selection, html := range a.eachWorldsSelection() {
		parts["worlds"] = html
		t.Run(selection, func(t *testing.T) { checkOpenerIDs(t, parts) })
	}
}

// Checks the parts of one page together, because an id is unique in the whole page.
func checkOpenerIDs(t *testing.T, parts map[string]string) {
	t.Helper()
	seen := map[string]string{}
	for part, html := range parts {
		for _, tag := range dialogOpenerTagRe.FindAllString(html, -1) {
			m := htmlAttrIDRe.FindStringSubmatch(tag)
			if m == nil || m[1] == "" {
				t.Errorf("part %s opener lacks id: %s", part, tag)
				continue
			}
			if prev, dup := seen[m[1]]; dup {
				t.Errorf("duplicate opener id %q in %s and %s", m[1], prev, part)
			}
			seen[m[1]] = part
		}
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
	if initial := activeGame(t, a); initial != g2 {
		t.Fatalf("initial Game = %s, want %s", initial, g2)
	}
	room1 := "/fragment/message/" + strconv.FormatInt(int64(msgs1[len(msgs1)-1].ID), 10) + "/room"
	if rec := a.Get(room1, "X-Chronicler-Game", g1.String()); rec.Code != 200 {
		t.Fatalf("room dialog for g1 = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Get(room1); rec.Code == 200 {
		t.Fatalf("room dialog of a g1 Message with no header = %d %s", rec.Code, rec.Body)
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

	body, _ := getFull("/screen?parts=story-log&story_token=bogus-token")
	if !strings.Contains(body, `id="entry-1"`) {
		t.Fatalf("unknown token did not render full story-log:\n%s", body)
	}

	if rec := a.Post("/history/1", url.Values{"text": {"Edited opening."}}); rec.Code != 200 {
		t.Fatalf("edit = %d %s", rec.Code, rec.Body)
	}
	tok = assertMiss("EditMessage", tok)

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

	w, err := a.Store.World(context.Background(), "tower")
	if err != nil {
		t.Fatal(err)
	}
	w.Description = "Updated world description."
	if err := a.Store.UpdateWorld(context.Background(), "tower", func(stored *world.World) error {
		stored.WorldMeta = w.WorldMeta
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	tok = assertMiss("UpdateWorld", tok)

	p, err := a.Store.Persona(context.Background(), "amy")
	if err != nil {
		t.Fatal(err)
	}
	p.Name = "Amelia"
	if err := a.Store.SavePersona(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	tok = assertMiss("SavePersona", tok)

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

	a.Restart()
	assertMiss("server restart", tokG2)
}

// [docs/specs/screen.md] SCENARIO: 34
func TestNonStoryWritesKeepStoryTokenUnchanged(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Get("/screen?parts=story-log")
	tok := extractStoryToken(t, first.Body.String())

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
