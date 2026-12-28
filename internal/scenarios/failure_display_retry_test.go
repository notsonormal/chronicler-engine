package scenarios_test

import (
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/failure_display.md] SCENARIO: 30
func TestTransientFailuresRetryUpToThreeTimesAndSucceed(t *testing.T) {
	cases := []struct {
		name  string
		reply mock.Reply
	}{
		{"429", httpFailure(429, "rate limited")},
		{"503", httpFailure(503, "service unavailable")},
		{"empty", mock.Reply{Text: ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := harness.New(t)
				started := make(chan struct{})
				first := tc.reply
				first.Started = started
				a.Model.Queue("narration", first, tc.reply, tc.reply, mock.Reply{Text: "Finally answered."})

				a.Act("look")
				<-started
				time.Sleep(time.Second)

				if got := a.Get("/debug/is_busy").Body.String(); got != "true" {
					t.Fatalf("during retry wait, is_busy = %q, want true", got)
				}
				if st := a.Status(); strings.Contains(st, `data-status="failed"`) {
					t.Fatalf("during retry wait, status showed failure: %s", st)
				}

				a.Done()

				if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || strings.Contains(st, `data-status="failed"`) {
					t.Fatalf("after recovery, status = %s, want Ready with no failure", st)
				}
				if a.Inputs() != 1 || a.Narrations() != 2 {
					t.Fatalf("story log holds %d Inputs and %d Narrations, want 1 and 2", a.Inputs(), a.Narrations())
				}
				narrators := a.CallsOf(failure.Narrator)
				if len(narrators) != 1 || narrators[0].Error != "" || narrators[0].DurationMS != 14_000 {
					t.Fatalf("recorded Narrator calls = %+v, want 1 healthy call with DurationMS=14000", narrators)
				}
				if harness.BannerLines(a.Screen("failure-banner")) != 0 {
					t.Fatalf("unexpected failure banner after recovery: %s", a.Screen("failure-banner"))
				}
				if settings := a.Screen("settings"); !strings.Contains(settings, `<span class="role-health-slot" id="role-health-narrator"><span class="role-health healthy">Healthy</span>`) {
					t.Fatalf("Narrator role not Healthy: %s", settings)
				}
			})
		})
	}

	t.Run("retry_after_and_cap", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			a := harness.New(t)
			a.Model.Queue("narration",
				mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429, Detail: "wait 5s", RetryAfter: 5 * time.Second}},
				mock.Reply{Text: "After 5s."},
			)
			a.Run("look")
			narrators := a.CallsOf(failure.Narrator)
			if len(narrators) != 1 || narrators[0].Error != "" || narrators[0].DurationMS != 5_000 {
				t.Fatalf("5s Retry-After recorded = %+v, want DurationMS=5000", narrators)
			}

			a.Model.Queue("narration",
				mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429, Detail: "wait 120s", RetryAfter: 120 * time.Second}},
				mock.Reply{Text: "After capped 30s."},
			)
			a.Run("listen")
			narrators = a.CallsOf(failure.Narrator)
			if len(narrators) != 2 || narrators[1].Error != "" || narrators[1].DurationMS != 30_000 {
				t.Fatalf("capped Retry-After recorded = %+v, want DurationMS=30000", narrators)
			}
		})
	})
}

// [docs/specs/failure_display.md] SCENARIO: 31
func TestATransientFailureShowsItsFailureLineAfterTheThirdRetryFails(t *testing.T) {
	cases := []struct {
		name  string
		reply mock.Reply
		line  string
		raw   string
	}{
		{"429", httpFailure(429, "rate limited"), "Too many requests. Wait a moment and try again.", "rate limited"},
		{"503", httpFailure(503, "overloaded"), "The language model could not be reached.", "HTTP 503: overloaded"},
		{"empty", mock.Reply{Text: ""}, "The language model gave an empty answer.", "LLM returned an empty response"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := harness.New(t)
				a.Model.Queue("narration", tc.reply, tc.reply, tc.reply, tc.reply)
				a.Run("look")

				harness.CheckFailed(t, a.Status(), tc.line, tc.raw)
				if a.Inputs() != 0 || a.Narrations() != 1 {
					t.Fatalf("story log changed after failure: %d Inputs, %d Narrations", a.Inputs(), a.Narrations())
				}
				if got := a.RequestsOf("narration"); got != 4 {
					t.Fatalf("narration attempts = %d, want 4", got)
				}
				narrators := a.CallsOf(failure.Narrator)
				if len(narrators) != 1 || narrators[0].Error == "" || narrators[0].DurationMS != 14_000 {
					t.Fatalf("recorded Narrator calls = %+v, want 1 failed call with DurationMS=14000", narrators)
				}
			})
		})
	}
}

// [docs/specs/failure_display.md] SCENARIO: 32
func TestStoppingAGameDuringARetryWaitCancelsAtOnceAndMovesNoRoleHealth(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		a.Run("look")
		if got := a.CallsOf(failure.Narrator); len(got) != 1 || got[0].Error != "" {
			t.Fatalf("Narrator is not Healthy before test: %+v", got)
		}

		started := make(chan struct{})
		rate := httpFailure(429, "rate limited")
		rate.Started = started
		a.Model.Queue("narration", rate, mock.Reply{Text: "Should not retry after Stop."})

		a.Act("look again")
		<-started
		time.Sleep(500 * time.Millisecond)

		if got := a.Get("/debug/is_busy").Body.String(); got != "true" {
			t.Fatalf("expected Game busy during retry wait, got %q", got)
		}
		rec := a.Post("/status/reset-busy", url.Values{})
		if rec.Code != 200 {
			t.Fatalf("POST /status/reset-busy = %d %s", rec.Code, rec.Body)
		}
		a.WaitLate(1)

		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Fatalf("expected Game idle after Stop, got %q", got)
		}
		if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || strings.Contains(st, `data-status="failed"`) {
			t.Fatalf("status after Stop = %s, want Ready with no failure", st)
		}
		if got := a.RequestsOf("narration"); got != 2 {
			t.Fatalf("narration attempts = %d, want 2 (1 initial + 1 before Stop; no retry after Stop)", got)
		}
		if got := a.CallsOf(failure.Narrator); len(got) != 1 || got[0].Error != "" {
			t.Fatalf("stopped Job moved Narrator health: %+v", got)
		}
		if harness.BannerLines(a.Screen("failure-banner")) != 0 {
			t.Fatalf("unexpected failure banner after Stop: %s", a.Screen("failure-banner"))
		}
	})
}
