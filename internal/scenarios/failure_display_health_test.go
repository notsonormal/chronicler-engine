package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const usableReading = `{"characters_present": [], "movement": {"destination": null}}`

// degradedQuantifier is a Game whose Narrator succeeded and whose newest Quantifier attempt
// carries an error: both attempts of the Action read plain text that names no Character.
func degradedQuantifier(t *testing.T) *harness.App {
	t.Helper()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Model.Queue("quantifier", mock.Reply{Text: "No idea at all."}, mock.Reply{Text: "Still no idea."})
	a.Run("look")
	return a
}

// [docs/specs/failure_display.md] SCENARIO: 1
func TestADegradedRoleRaisesTheBannerAndClearsOnRecovery(t *testing.T) {
	t.Parallel()
	a := degradedQuantifier(t)
	body := a.Screen("failure-banner")
	quantifier := a.CallsOf(failure.Quantifier)
	newest := quantifier[len(quantifier)-1]
	if newest.Error == "" {
		t.Fatalf("the newest Quantifier attempt has no error: %+v", quantifier)
	}
	for _, want := range []string{
		"Quantifier failed — keeping the Room and the Characters present",
		fmt.Sprintf(`data-role="quantifier" data-failure-id="%d"`, newest.ID),
		fmt.Sprintf(`data-dismiss-role="quantifier" data-dismiss-id="%d"`, newest.ID),
		`aria-label="Dismiss Quantifier failure"`,
		"(engine-wide role health)",
		`aria-controls="failure-banner-popover"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the banner lacks %q: %s", want, body)
		}
	}
	roles := harness.BannerRoles(body)
	if len(roles) != len(failure.AllRoles) {
		t.Fatalf("the Details list %d roles, want %d: %+v", len(roles), len(failure.AllRoles), roles)
	}
	for _, r := range roles {
		switch r.Name {
		case "Narrator":
			if r.Backend != "Mock m" || r.Degraded() || !strings.Contains(r.Body, "last call succeeded") {
				t.Errorf("the Narrator row: %+v", r)
			}
		case "Quantifier":
			if r.Backend != "Mock m" || !r.Degraded() || !strings.Contains(r.Body, newest.Error) {
				t.Errorf("the Quantifier row: %+v", r)
			}
		default:
			if r.Degraded() || !strings.Contains(r.Body, "No calls yet") {
				t.Errorf("a Role with no call reads %+v", r)
			}
		}
	}
	// The raw failure text is only in the Details popover, never in the line.
	beforeDetails, _, _ := strings.Cut(body, `id="failure-banner-popover"`)
	if strings.Contains(beforeDetails, "Failed to parse") || strings.Count(body, "Failed to parse LLM response") != 1 {
		t.Errorf("the raw text is not only in the disclosure: %s", body)
	}

	a.Model.Queue("quantifier", mock.Reply{Text: usableReading})
	a.Run("look again")
	if harness.BannerLines(a.Screen("failure-banner")) != 0 {
		t.Error("the banner stays after a recovery")
	}
}

// [docs/specs/failure_display.md] SCENARIO: 3
func TestTheFailureBannerMarksOnlyAFailedRoleAsDegraded(t *testing.T) {
	t.Parallel()
	a := degradedQuantifier(t)
	body := a.Screen("failure-banner")
	if n := harness.BannerLines(body); n != 1 || !strings.Contains(body, `id="failure-banner-role-quantifier"`) ||
		strings.Contains(body, `id="failure-banner-role-narrator"`) {
		t.Errorf("the dismissible lines: %s", body)
	}
	degraded := 0
	for _, r := range harness.BannerRoles(body) {
		if r.Degraded() {
			degraded++
			if r.Name != "Quantifier" {
				t.Errorf("%s is marked degraded", r.Name)
			}
		}
	}
	if degraded != 1 {
		t.Errorf("%d rows are degraded, want 1", degraded)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 21
func TestUnusableOrCutQuantifierAnswersMarkTheQuantifierDegradedUntilAUsableReadingSucceeds(t *testing.T) {
	t.Parallel()
	for name, second := range map[string]mock.Reply{
		"plain text naming no known Character": {Text: "Nobody I know is here."},
		"the output token limit again":         {Text: `{"characters_present": ["ann"]`, Cut: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			a.Model.Queue("narration", mock.Reply{Text: "You look around."}, mock.Reply{Text: "Nothing more."})
			a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present": ["ann"]`, Cut: true}, second)
			before := a.Rows()[0].State
			if len(before.CharactersPresent) != 1 {
				t.Fatalf("the opening state: %+v", before.CharactersPresent)
			}
			a.Run("look")
			if n := a.RequestsOf("quantifier"); n != 2 {
				t.Errorf("the Quantifier was asked %d times, want 2", n)
			}
			if body := a.Status(); !strings.Contains(body, `data-status="idle"`) {
				t.Errorf("the status is not Ready: %s", body)
			}
			rows := a.Rows()
			state := rows[len(rows)-1].State
			if state.CurrentRoomID != before.CurrentRoomID ||
				fmt.Sprint(state.CharactersPresent) != fmt.Sprint(before.CharactersPresent) {
				t.Errorf("the Room and the Characters present moved: %+v", state)
			}
			calls := a.CallsOf(failure.Quantifier)
			if len(calls) != 2 || calls[1].Error == "" {
				t.Fatalf("the Quantifier calls: %+v", calls)
			}
			banner := a.Screen("failure-banner")
			if !strings.Contains(banner, `data-role="quantifier"`) || harness.BannerLines(banner) != 1 {
				t.Errorf("the banner does not name the Quantifier: %s", banner)
			}
			settings := a.Screen("settings")
			if !strings.Contains(settings, `<span class="role-health-slot" id="role-health-quantifier"><span class="role-health degraded">Degraded</span>`) ||
				!strings.Contains(settings, `<span class="subtab-marker-slot" id="subtab-connections-marker"><span class="subtab-degraded-marker"`) {
				t.Errorf("settings Quantifier role row not degraded: %s", settings)
			}

			a.Model.Queue("quantifier", mock.Reply{Text: usableReading})
			a.Run("wait")
			rows = a.Rows()
			if got := rows[len(rows)-1].State.CharactersPresent; len(got) != 0 {
				t.Errorf("the Characters present did not follow the usable reading: %v", got)
			}
			if newest := a.CallsOf(failure.Quantifier); newest[len(newest)-1].Error != "" {
				t.Errorf("the Quantifier is not Healthy: %+v", newest[len(newest)-1])
			}
			if harness.BannerLines(a.Screen("failure-banner")) != 0 {
				t.Error("the banner stays after a usable reading")
			}
			recovered := a.Screen("settings")
			if !strings.Contains(recovered, `<span class="role-health-slot" id="role-health-quantifier"><span class="role-health healthy">Healthy</span>`) ||
				!strings.Contains(recovered, `<span class="subtab-marker-slot" id="subtab-connections-marker"></span>`) {
				t.Errorf("settings Quantifier role row did not recover: %s", recovered)
			}
		})
	}
}

// PARTIAL: the first half, with POST /status/reset-busy. POST /reset and the Game delete
// route are outside the slice, and so is the Options step of the second half (a tail Job).
// [docs/specs/failure_display.md] SCENARIO: 22
func TestAStoppedJobsLateAnswerDoesNotMoveRoleHealth(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Run("look") // a Healthy Narrator
	if got := a.CallsOf(failure.Narrator); len(got) != 1 || got[0].Error != "" {
		t.Fatalf("the Narrator is not Healthy: %+v", got)
	}
	release := a.Held("look again", httpFailure(429, "late failure"))
	rec := a.Post("/status/reset-busy", url.Values{})
	if rec.Code != 200 {
		t.Fatalf("the stop answered %d: %s", rec.Code, rec.Body)
	}
	release()
	a.WaitLate(1)
	got := a.CallsOf(failure.Narrator)
	if len(got) != 1 || got[0].Error != "" {
		t.Errorf("the late answer moved the Narrator: %+v", got)
	}
	if n := harness.BannerLines(a.Screen("failure-banner")); n != 0 {
		t.Errorf("a failure banner was raised: %d lines", n)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 2
func TestADegradedTriggerRoleRaisesTheBanner(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gid := a.Game
	if _, err := a.Store.RecordCall(context.Background(), story.LLMMessage{
		GameID: &gid, Role: failure.Trigger, Kind: story.CallEvent,
		Provider: "Mock", Model: "m", Error: "trigger request failed", At: harness.Now,
	}); err != nil {
		t.Fatal(err)
	}
	body := a.Screen("failure-banner")
	if !strings.Contains(body, "Trigger failed — skipping the trigger") || harness.BannerLines(body) != 1 {
		t.Fatalf("the banner does not name the degraded Trigger: %s", body)
	}
	var found bool
	for _, r := range harness.BannerRoles(body) {
		if r.Name == "Trigger" {
			found = true
			if !r.Degraded() || !strings.Contains(r.Body, "trigger request failed") {
				t.Errorf("the Trigger row: %+v", r)
			}
		}
	}
	if !found {
		t.Fatalf("the Details disclosure omits the Trigger role: %s", body)
	}
	settings := a.Screen("settings")
	if !strings.Contains(settings, `<span class="subtab-marker-slot" id="subtab-connections-marker"></span>`) {
		t.Errorf("a Trigger failure must leave the Connections warning marker empty: %s", settings)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 4
func TestHeaderCarriesGameNameOnlyAndSettingsRendersItsOwnRoleHealth(t *testing.T) {
	t.Parallel()
	a := degradedQuantifier(t)

	header := a.Screen("header")
	if !strings.Contains(header, "game-title") || !strings.Contains(header, "game-name") {
		t.Fatalf("header lacks game name: %s", header)
	}
	for _, forbidden := range []string{"failure-banner", "role-health", "subtab-connections-marker", "hx-swap-oob"} {
		if strings.Contains(header, forbidden) {
			t.Errorf("header unexpectedly contains %q: %s", forbidden, header)
		}
	}

	settings := a.Screen("settings")
	if strings.Contains(settings, "hx-swap-oob") {
		t.Errorf("settings panel must not use out-of-band swaps: %s", settings)
	}
	for _, cellID := range []string{"role-health-narrator", "role-health-quantifier"} {
		if !strings.Contains(settings, `id="`+cellID+`"`) {
			t.Errorf("settings missing role health cell %q: %s", cellID, settings)
		}
	}
	if !strings.Contains(settings, `<span class="role-health-slot" id="role-health-quantifier"><span class="role-health degraded">Degraded</span>`) {
		t.Errorf("quantifier cell is not Degraded: %s", settings)
	}
	if !strings.Contains(settings, "Last call failed at ") || !strings.Contains(settings, " — Mock m") {
		t.Errorf("degraded settings cell missing timestamp/backend/model: %s", settings)
	}
	if strings.Contains(settings, "keeping the Room") || strings.Contains(settings, "Clear") {
		t.Errorf("settings role row must carry no story effect and no Clear control: %s", settings)
	}
	if !strings.Contains(settings, `<span class="role-health-slot" id="role-health-narrator"><span class="role-health healthy">Healthy</span>`) {
		t.Errorf("narrator cell is not Healthy: %s", settings)
	}
	if !strings.Contains(settings, `<span class="subtab-marker-slot" id="subtab-connections-marker"><span class="subtab-degraded-marker"`) {
		t.Errorf("settings missing Connections degraded marker: %s", settings)
	}

	a.Model.Queue("quantifier", mock.Reply{Text: usableReading})
	a.Run("recover")
	recovered := a.Screen("settings")
	if !strings.Contains(recovered, `<span class="role-health-slot" id="role-health-quantifier"><span class="role-health healthy">Healthy</span>`) {
		t.Errorf("recovered quantifier cell is not Healthy: %s", recovered)
	}
	if !strings.Contains(recovered, `<span class="subtab-marker-slot" id="subtab-connections-marker"></span>`) {
		t.Errorf("recovered settings still shows degraded marker: %s", recovered)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 23
func TestPruningKeepsEachRolesNewestCallRowSoARareRoleStaysVisible(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()
	record := func(role failure.Role, kind story.CallKind, fault string) int64 {
		t.Helper()
		id, err := a.Store.RecordCall(ctx, story.LLMMessage{
			GameID: &a.Game, Role: role, Kind: kind, Provider: "Mock", Model: "m", Error: fault, At: harness.Now,
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	rareID := record(failure.Quantifier, story.CallQuantifier, "rare quantifier error")
	oldID := record(failure.Options, story.CallOptions, "")
	for range 999 {
		record(failure.Options, story.CallOptions, "")
	}

	a.Run("/options") // its row goes over the limit of 1,000
	rows, err := a.Store.ListAllLLMMessages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(rows, func(m story.LLMMessage) bool { return m.ID == oldID }) || len(rows) != 1001 {
		t.Fatalf("%d rows, want the newest 1,000 and the one of the rare Role", len(rows))
	}
	if calls := a.CallsOf(failure.Quantifier); len(calls) != 1 || calls[0].ID != rareID {
		t.Fatalf("rare Role calls after pruning: %+v", calls)
	}
	if banner := a.Screen("failure-banner"); !strings.Contains(banner, `data-role="quantifier"`) || !strings.Contains(banner, "rare quantifier error") {
		t.Fatalf("the banner lost the rare Role: %s", banner)
	}
	settings := a.Screen("settings")
	if !strings.Contains(settings, `id="role-health-quantifier"><span class="role-health degraded">Degraded</span>`) || !strings.Contains(settings, "rare quantifier error") {
		t.Fatalf("Settings lost the rare Role: %s", settings)
	}
	record(failure.Quantifier, story.CallQuantifier, "")
	if harness.BannerLines(a.Screen("failure-banner")) != 0 {
		t.Error("the banner stayed after the rare Role recorded a succeeding call")
	}
}

// Note: this harness restarts the server, engine, ledger, and reader over the same in-memory store.
// [docs/specs/failure_display.md] SCENARIO: 28
func TestRoleHealthSurvivesAServerRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		rate := httpFailure(429, "rate limited")
		a.Model.Queue("narration", rate, rate, rate, rate)
		a.Run("look")
		oldBanner := a.Screen("failure-banner")
		if harness.BannerLines(oldBanner) != 1 || !strings.Contains(oldBanner, `data-role="narrator"`) {
			t.Fatalf("before restart, banner does not name Narrator: %s", oldBanner)
		}
		oldSettings := a.Screen("settings")
		if !strings.Contains(oldSettings, `<span class="role-health-slot" id="role-health-narrator"><span class="role-health degraded">Degraded</span>`) {
			t.Fatalf("before restart, settings Narrator row not degraded: %s", oldSettings)
		}
		a.Restart()
		newBanner := a.Screen("failure-banner")
		if newBanner != oldBanner {
			t.Fatalf("banner changed across restart:\n old: %s\n new: %s", oldBanner, newBanner)
		}
		newSettings := a.Screen("settings")
		if !strings.Contains(newSettings, `<span class="role-health-slot" id="role-health-narrator"><span class="role-health degraded">Degraded</span>`) ||
			!strings.Contains(newSettings, "rate limited") {
			t.Fatalf("after restart, settings Narrator row not degraded: %s", newSettings)
		}
	})
}
