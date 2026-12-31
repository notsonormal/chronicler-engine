package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

type stubChecker struct {
	res ports.TextCheckResult
	err error
}

func (s stubChecker) Check(context.Context, string, settings.TextCheckMode, []string) (ports.TextCheckResult, error) {
	return s.res, s.err
}

var errBadKey = &ports.ModelError{Kind: ports.ErrNetwork, URL: "http://x/chat/completions", Detail: "refused"}

func TestOptionsCommandDispatchesAndRefusesBlankGuide(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Post("/action", harness.Command("/guide   "))
	if rec.Code != 400 || !strings.HasPrefix(rec.Body.String(), `<div class="error-message">The Action was not sent: `) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if a.Get("/debug/is_busy").Body.String() != "false" {
		t.Fatal("the Game is held")
	}
	a.Model.Queue("options", mock.Reply{Text: "<Option>Wait</Option>"})
	before := len(a.Rows())
	if rec = a.Post("/action", harness.Command("/options")); rec.Code != 200 {
		t.Fatalf("/options = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	if after := len(a.Rows()); after != before {
		t.Errorf("/options added %d Messages to the story", after-before)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Wait") {
		t.Errorf("the dock does not offer the option: %s", dock)
	}
}

func TestImpersonateStatusDisplayShowsImpersonateLabel(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "I check the lock.", Gate: gate})
	rec := a.Post("/action", harness.Command("/impersonate"))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	<-a.Model.Started()
	status := a.Status()
	if !strings.Contains(status, `data-status="thinking"`) || !strings.Contains(status, "Writing an Impersonate Input…") {
		t.Errorf("impersonate status = %s", status)
	}
	if strings.Contains(status, "Generating narration") {
		t.Errorf("impersonate status leaked narration label: %s", status)
	}
	close(gate)
	a.Done()
}

func TestAnActionNamingAnotherGameIsRefusedAndNoActiveGameIs400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	if rec := a.Post("/action", harness.Command("look"), "X-Chronicler-Game", "999"); rec.Code != 409 ||
		!strings.Contains(rec.Body.String(), "The Game is gone, so the Action was not sent.") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := harness.New(t, harness.NoGame()).Post("/action", harness.Command("look")); rec.Code != 400 || !strings.Contains(rec.Body.String(), "No active game") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rows := a.Rows(); len(rows) != 1 {
		t.Fatal("a refused Action writes nothing")
	}
}

func TestACrossSiteActionIsForbidden(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Post("/action", harness.Command("look"), "Origin", "http://evil.example")
	if rec.Code != http.StatusForbidden {
		t.Fatal(rec.Code)
	}
}

func TestAFailedNarrationShowsTheLineInTheStatusAndKeepsTheStoryUntouched(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: errBadKey})
	a.Post("/action", harness.Command("look"))
	a.Done()
	body := a.Get("/screen?parts=status-display,failure-banner").Body.String()
	if !strings.Contains(body, `data-status="failed"`) || !strings.Contains(body, "The language model could not be reached.") ||
		!strings.Contains(body, `data-role="narrator"`) {
		t.Fatal(body)
	}
	if len(a.Rows()) != 1 {
		t.Fatal("a failed Job stores nothing of the Action")
	}
}

func TestStopAnswersResetAndFreesTheGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "late", Gate: gate})
	a.Post("/action", harness.Command("look"))
	<-a.Model.Started()
	rec := a.Post("/status/reset-busy", url.Values{})
	if rec.Code != 200 || rec.Body.String() != "reset" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if a.Get("/debug/is_busy").Body.String() != "false" {
		t.Fatal("still busy")
	}
	close(gate)
	a.WaitLate(1)
	if len(a.Rows()) != 1 {
		t.Fatal("the stopped Job wrote")
	}
}

func TestActionCheckReturnsPreviewAndSurfacesHelperFailure(t *testing.T) {
	t.Parallel()
	spell := func(s *ports.Shipped) {
		s.DefaultSettings.TextCheck = settings.TextCheck{Mode: settings.TextCheckSpell, IgnoredWords: []string{}}
	}
	a := harness.New(t, harness.WithSeed(spell), harness.WithTextChecker(stubChecker{
		res: ports.TextCheckResult{
			Original:  "<b>casle</b>",
			Corrected: "<b>castle</b>",
			Issues: []ports.TextIssue{
				{Message: "Did you mean `casle`?", Kind: ports.IssueSpell},
			},
		},
	}))
	rec := a.Post("/action/check", harness.Command("<b>casle</b>"))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `class="text-check-preview"`) ||
		!strings.Contains(body, `id="corrected-textarea">&lt;b&gt;castle&lt;/b&gt;</textarea>`) ||
		!strings.Contains(body, `<span class="issue-tag spell">Did you mean `+"`casle`"+`?</span>`) ||
		!strings.Contains(body, `class="btn-primary btn-original">Send Original</button>`) ||
		!strings.Contains(body, `class="btn-cyan preview-cancel"`) {
		t.Fatalf("preview = %d %s", rec.Code, body)
	}
	if strings.Contains(body, "<b>") {
		t.Fatalf("preview failed to escape HTML: %s", body)
	}

	b := harness.New(t, harness.WithSeed(spell), harness.WithTextChecker(stubChecker{
		err: errors.New("harper-ls helper not found: missing"),
	}))
	failRec := b.Post("/action/check", harness.Command("look at the casle"))
	if failRec.Code != http.StatusInternalServerError ||
		!strings.Contains(failRec.Body.String(), "The Action was not sent.") ||
		!strings.Contains(failRec.Body.String(), "harper-ls helper not found: missing") ||
		failRec.Header().Get("X-Revision") == "" {
		t.Fatalf("helper error = %d rev=%q %s", failRec.Code, failRec.Header().Get("X-Revision"), failRec.Body)
	}
}

func TestActionReturns500WhenUserPlaceholderExpansionFails(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("Persona", errors.New("persona row unreadable"))
	rec := a.Post("/action", harness.Command("{{user}} looks around"))
	if rec.Code != http.StatusInternalServerError ||
		!strings.Contains(rec.Body.String(), "The Action was not sent.") ||
		!strings.Contains(rec.Body.String(), "persona row unreadable") ||
		rec.Header().Get("X-Revision") == "" {
		t.Fatalf("expand error = %d rev=%q %s", rec.Code, rec.Header().Get("X-Revision"), rec.Body)
	}
	if len(a.Model.Requests()) != 0 {
		t.Fatal("failed placeholder expansion reached the model")
	}
}
