package scenarios_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const allActionControlParts = "more-actions-control,send-control,autoplay-start-control,autoplay-controls"

func templatePart(t *testing.T, body, part string) string {
	t.Helper()
	open := `<template data-part="` + part + `">`
	_, rest, ok := strings.Cut(body, open)
	if !ok {
		t.Fatalf("missing template %s in %s", part, body)
	}
	inner, _, ok := strings.Cut(rest, "</template>")
	if !ok {
		t.Fatalf("unclosed template %s in %s", part, body)
	}
	return inner
}

// [docs/specs/dashboard.md] SCENARIO: 3
func TestTheDockShowsOptionsOnlyWhileSendIsFreeAndIsBusyStaysTrue(t *testing.T) {
	t.Parallel()
	t.Run("busy and idle", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{"Ask the bartender"}})
		})
		if err != nil {
			t.Fatal(err)
		}
		release := a.Held("look", mock.Reply{Text: "You look around."})
		busyDock := a.Screen("options-dock")
		if strings.Contains(busyDock, "option-btn") || strings.Contains(busyDock, "options-strip") || strings.Contains(busyDock, "options-notice") {
			t.Fatalf("busy dock should show no Options: %s", busyDock)
		}
		if got := a.Get("/debug/is_busy").Body.String(); got != "true" {
			t.Fatalf("busy is_busy = %q, want true", got)
		}
		release()
		a.Done()

		err = a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{"Ask the bartender"}})
		})
		if err != nil {
			t.Fatal(err)
		}
		idleDock := a.Screen("options-dock")
		if !strings.Contains(idleDock, `class="option-btn"`) || strings.Contains(idleDock, " disabled") {
			t.Fatalf("idle dock should offer enabled Options: %s", idleDock)
		}
		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Fatalf("idle is_busy = %q, want false", got)
		}
	})

	t.Run("stored options failure while busy", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{
				Offered: []string{"Ask the bartender"},
				Failure: &failure.Failure{Line: "Options generation failed.", Raw: "not parseable"},
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		release := a.Held("look", mock.Reply{Text: "You look around."})
		dock := a.Screen("options-dock")
		if !strings.Contains(dock, "options-notice") || !strings.Contains(dock, "Options generation failed.") {
			t.Errorf("busy dock should show the stored Options failure: %s", dock)
		}
		if strings.Contains(dock, "option-btn") || strings.Contains(dock, "options-strip") {
			t.Errorf("busy dock should show no Options: %s", dock)
		}
		release()
		a.Done()
	})
}

// [docs/specs/dashboard.md] SCENARIO: 11
func TestActionControlsRenderEnabledWhileIdle(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := a.Screen(allActionControlParts)
	for _, want := range []string{
		`id="submit-btn"`, `form="command-form"`, `#i-send`, `#i-chevrons-right`,
		`id="more-actions-btn"`, `id="autoplay-btn"`, `form="autoplay-form"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
	for _, unwanted := range []string{`disabled>`, `Generating…`, `id="stop-btn"`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("unexpected %s in %s", unwanted, body)
		}
	}
}

// [docs/specs/dashboard.md] SCENARIO: 12
func TestWhileAJobRunsStopReplacesSendAndLocksMoreActionsAndAutoplay(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look around."})
	busy := a.Screen(allActionControlParts)
	for _, want := range []string{
		`id="stop-btn"`, `#i-square`, `hx-post="/status/reset-busy"`,
		`id="more-actions-btn"`, `unavailable while the narrator is writing`, `id="autoplay-btn"`,
	} {
		if !strings.Contains(busy, want) {
			t.Errorf("busy missing %s in %s", want, busy)
		}
	}
	if strings.Contains(busy, `id="submit-btn"`) {
		t.Errorf("busy send-control should not hold #submit-btn: %s", busy)
	}
	moreActions := templatePart(t, busy, "more-actions-control")
	if !strings.Contains(moreActions, `id="more-actions-btn"`) || !strings.Contains(moreActions, " disabled>") {
		t.Errorf("busy more-actions should be disabled: %s", moreActions)
	}
	autoplayStart := templatePart(t, busy, "autoplay-start-control")
	if !strings.Contains(autoplayStart, `id="autoplay-btn"`) || !strings.Contains(autoplayStart, " disabled>") {
		t.Errorf("busy autoplay-start should be disabled: %s", autoplayStart)
	}
	if strings.Contains(busy, `<template data-part="autoplay-controls"><button`) {
		t.Errorf("autoplay-controls should hold no stop button during single Job: %s", busy)
	}

	release()
	a.Done()

	idle := a.Screen(allActionControlParts)
	if !strings.Contains(idle, `id="submit-btn"`) || strings.Contains(idle, `id="stop-btn"`) || strings.Contains(idle, " disabled>") {
		t.Fatalf("after job ends, controls should return enabled without stop: %s", idle)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 13
func TestFailedGameRendersActionControlsEnabled(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: errors.New("model down")})
	a.Run("look")
	body := a.Screen(allActionControlParts)
	if !strings.Contains(body, `id="submit-btn"`) || !strings.Contains(body, `id="more-actions-btn"`) ||
		!strings.Contains(body, `id="autoplay-btn"`) || strings.Contains(body, " disabled>") || strings.Contains(body, `id="stop-btn"`) {
		t.Fatalf("failed game should render enabled controls without stop: %s", body)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 14
func TestNoActiveGameRendersActionControlsAsIdle(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/screen?parts=" + allActionControlParts)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `id="submit-btn"`) || !strings.Contains(body, `id="more-actions-btn"`) ||
		!strings.Contains(body, `id="autoplay-btn"`) || strings.Contains(body, " disabled>") || strings.Contains(body, `id="stop-btn"`) {
		t.Fatalf("no-game controls: %d %s", rec.Code, body)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 15
func TestUnreadableGameDoesNotFailActionControls(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("Game", errors.New("unreadable game"))
	rec := a.Get("/screen?parts=" + allActionControlParts)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `id="submit-btn"`) || !strings.Contains(body, `id="more-actions-btn"`) ||
		!strings.Contains(body, `id="autoplay-btn"`) || strings.Contains(body, " disabled>") {
		t.Fatalf("unreadable game controls: %d %s", rec.Code, body)
	}
}
