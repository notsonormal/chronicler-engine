package scenarios_test

import (
	"context"
	"errors"
	"html"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/dashboard.md] SCENARIO: 9
func TestAStatusDisplayThatCannotReadTheGameAnswersWithAFailureLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("Game", errors.New("the game row is unreadable"))
	body := a.Get("/screen?parts=status-display").Body.String()
	if !strings.Contains(html.UnescapeString(body), "The data for this request is missing: the game.") {
		t.Errorf("no failure line: %s", body)
	}
	if strings.Contains(body, `data-status="idle"`) {
		t.Errorf("the status display is Idle: %s", body)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 10
func TestWithNoActiveGameTheStatusDisplayAnswersReady(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	body := a.Get("/screen?parts=status-display").Body.String()
	if !regexp.MustCompile(`<template data-part="status-display"><span class="status ready" data-status="idle">Ready</span></template>`).MatchString(body) {
		t.Errorf("not Ready: %s", body)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 24
func TestAStatusReadAcrossTheFailedToBusyTransitionNeverAnswersIdle(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: errors.New("the model is down")})
	a.Run("fail")
	if body := a.Status(); !strings.Contains(body, `data-status="failed"`) {
		t.Fatalf("the status display does not begin failed: %s", body)
	}

	<-a.Model.Started() // the call of the failed Job
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "You look around.", Gate: gate})
	pause := a.Faults.PauseNext("Game")
	var wg sync.WaitGroup
	var status string
	wg.Go(func() { status = a.Status() })
	<-pause.Entered()
	// The accept must wait for the engine lock while the status read holds it; it cannot
	// clear the failure line and start the Job while the read is paused.
	wg.Go(func() { a.Act("look") })
	select {
	case <-a.Model.Started():
		t.Error("the Job started while the status read was paused under the engine lock")
	default:
	}
	pause.Release()
	wg.Wait()
	<-a.Model.Started()
	close(gate)
	a.Done()

	if strings.Contains(status, `data-status="idle"`) ||
		!strings.Contains(status, `data-status="failed"`) && !strings.Contains(status, `data-status="thinking"`) {
		t.Errorf("the status display across Failed -> Busy: %s", status)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 20
func TestAFailedNarratorCallOfAnActionStoresNothingOfTheAction(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Offered: []string{"Examine the desk", "Open the window"}})
	}); err != nil {
		t.Fatal(err)
	}
	a.Model.Queue("narration", mock.Reply{Err: errors.New("the model is down")})
	a.Run("look")
	if body := a.Status(); !strings.Contains(body, `data-status="failed"`) {
		t.Errorf("no failure line: %s", body)
	}
	if rows := a.Rows(); a.Inputs() != 0 || a.Narrations() != 1 || len(rows) != 1 {
		t.Errorf("the story log: %+v", rows)
	}
	if log := a.Screen("story-log"); strings.Contains(log, "look") || strings.Contains(log, "data-pending") {
		t.Errorf("the story log shows the Action: %s", log)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Examine the desk") || !strings.Contains(dock, "Open the window") {
		t.Errorf("the dock lost its Options: %s", dock)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 21
func TestTheNarratorPromptOfAnActionIsThePromptOfTheSameActionAlreadySaved(t *testing.T) {
	t.Parallel()
	typed := harness.New(t)
	typed.Run("look")

	saved := harness.New(t)
	saved.AppendInput("look")
	saved.Run("")

	want, got := narratorRequest(t, typed), narratorRequest(t, saved)
	if want.system == "" || want.user == "" {
		t.Fatalf("an empty prompt: %+v", want)
	}
	if want != got {
		t.Errorf("the prompts differ:\n typed: %+v\n saved: %+v", want, got)
	}
}

type prompts struct{ system, user string }

// narratorRequest is the system and the user messages of the only Narrator call of the app.
func narratorRequest(t *testing.T, a *harness.App) prompts {
	t.Helper()
	var out prompts
	var calls int
	for _, req := range a.Model.Requests() {
		if mock.KindOf(req) != "narration" {
			continue
		}
		calls++
		for _, m := range req.Messages {
			switch m.Role {
			case "system":
				out.system += m.Text + "\n"
			case "user":
				out.user += m.Text + "\n"
			case "assistant":
			}
		}
	}
	if calls != 1 {
		t.Fatalf("%d Narrator calls", calls)
	}
	return out
}

// [docs/specs/dashboard.md] SCENARIO: 16
func TestAStopOfAnIdleGameClearsItsFailureLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: errors.New("the model is down")})
	a.Run("look")
	if body := a.Status(); !strings.Contains(body, `data-status="failed"`) {
		t.Fatalf("the status display does not show the failure line: %s", body)
	}
	rec := a.Post("/status/reset-busy", harness.Command(""))
	if rec.Code != 200 || rec.Body.String() != "reset" {
		t.Fatalf("the stop answered %d %q", rec.Code, rec.Body)
	}
	if body := a.Status(); !strings.Contains(body, `data-status="idle"`) || strings.Contains(body, "failed") {
		t.Errorf("the status display is not Ready: %s", body)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 5
func TestAStoppedJobsLateAnswerChangesNothingAndTheNextJobSavesItsOwnText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	releaseFirst := a.Held("first", mock.Reply{Text: "Answer of the stopped Job."})
	if rec := a.Post("/status/reset-busy", harness.Command("")); rec.Body.String() != "reset" {
		t.Fatalf("the stop answered %q", rec.Body)
	}
	releaseSecond := a.Held("second", mock.Reply{Text: "Answer of the second Job."})
	releaseFirst()
	a.WaitLate(1)
	releaseSecond()
	a.Done()

	rows := a.Rows()
	if len(rows) != 3 || story.IsNarrationKind(rows[1].Kind) || rows[1].Text != "second" ||
		!story.IsNarrationKind(rows[2].Kind) || rows[2].Text != "Answer of the second Job." {
		t.Errorf("the story log: %+v", rows)
	}
	for _, row := range rows {
		if strings.Contains(row.Text, "first") || strings.Contains(row.Text, "stopped") {
			t.Errorf("a trace of the stopped Job: %+v", row)
		}
	}
}

// [docs/specs/dashboard.md] SCENARIO: 8
func TestAStopThatCannotReadTheDockLeavesTheJobRunning(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look around."})
	a.Faults.Fail("Dock", errors.New("dock unreadable"))

	stop := a.Post("/status/reset-busy", nil)
	a.Faults.Heal("Dock")
	if stop.Code != 500 || !strings.Contains(stop.Body.String(), "The Generation was not stopped.") {
		t.Fatalf("stop = %d %q", stop.Code, stop.Body)
	}
	if st := a.Status(); !strings.Contains(st, "Generating narration…") {
		t.Fatalf("Job did not keep running: %s", st)
	}

	release()
	a.Done()
	if a.Narrations() != 2 {
		t.Fatalf("expected 2 narrations after release, got %d", a.Narrations())
	}
}

// [docs/specs/dashboard.md] SCENARIO: 28
func TestAStopOfAnIdleGameThatCannotReadTheDockAnswers500(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: errors.New("the model is down")})
	a.Run("look")
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) {
		t.Fatalf("expected failed status before stop: %s", st)
	}

	a.Faults.Fail("Dock", errors.New("dock unreadable"))
	stop := a.Post("/status/reset-busy", nil)
	a.Faults.Heal("Dock")
	if stop.Code != 500 || !strings.Contains(stop.Body.String(), "The Generation was not stopped.") {
		t.Fatalf("stop = %d %q", stop.Code, stop.Body)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) {
		t.Fatalf("failure line should stay after 500 stop: %s", st)
	}

	okStop := a.Post("/status/reset-busy", nil)
	if okStop.Code != 200 || okStop.Body.String() != "reset" {
		t.Fatalf("healed stop = %d %q", okStop.Code, okStop.Body)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, "Ready") {
		t.Fatalf("healed stop should clear failure line: %s", st)
	}
}
