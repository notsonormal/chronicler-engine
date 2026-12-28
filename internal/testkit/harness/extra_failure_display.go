package harness

import (
	"context"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// WithConnection edits the one Connection of the seed, which both the Narrator and the
// Quantifier use.
func WithConnection(edit func(*settings.Connection)) Option {
	return WithSeed(func(s *ports.Shipped) { edit(&s.DefaultSettings.Connections[0]) })
}

// WithPresetsOfNovel sets the active Game's System and Quantifier preset IDs after creation so
// tests can simulate pre-existing Games referencing missing presets.
func WithPresetsOfNovel(system, quantifier string) Option {
	return func(o *options) {
		p := [2]ident.PresetID{ident.PresetID(system), ident.PresetID(quantifier)}
		o.legacyNovel = &p
	}
}

var (
	disclosureLine = regexp.MustCompile(`(?s)<span class="error-disclosure-text">(.*?)</span>`)
	disclosureRaw  = regexp.MustCompile(`(?s)<pre class="error-detail-raw">(.*?)</pre>`)
	disclosureOut  = regexp.MustCompile(`(?s)<div class="error-detail-popover".*?</div>`)
)

// Disclosure is the status display of a failed Job, split into its one line and the text
// of its Details disclosure.
type Disclosure struct {
	Line string
	Raw  string
	// Outside is the answer without the disclosure.
	Outside string
}

// ReadDisclosure splits a status-display answer. The Line and the Raw are unescaped.
func ReadDisclosure(body string) Disclosure {
	var d Disclosure
	if m := disclosureLine.FindStringSubmatch(body); m != nil {
		d.Line = html.UnescapeString(m[1])
	}
	if m := disclosureRaw.FindStringSubmatch(body); m != nil {
		d.Raw = html.UnescapeString(m[1])
	}
	d.Outside = html.UnescapeString(disclosureOut.ReplaceAllString(body, ""))
	return d
}

// CheckFailed fails the test unless the status display is the failed one with exactly this
// line, and the raw text holds raw inside the disclosure only.
func CheckFailed(t *testing.T, body, line, raw string) Disclosure {
	t.Helper()
	d := ReadDisclosure(body)
	if !strings.Contains(body, `data-status="failed"`) {
		t.Errorf("the status is not failed: %s", body)
	}
	if d.Line != line {
		t.Errorf("the line is %q, want %q", d.Line, line)
	}
	if raw != "" {
		if !strings.Contains(d.Raw, raw) {
			t.Errorf("the disclosure %q does not hold %q", d.Raw, raw)
		}
		if strings.Contains(d.Outside, raw) {
			t.Errorf("the raw text %q is outside the disclosure: %s", raw, d.Outside)
		}
	}
	return d
}

// BannerRole is one row of the Details of the failure banner.
type BannerRole struct {
	Class, Name, Backend, Body string
}

// Degraded says whether the row is marked as degraded.
func (r BannerRole) Degraded() bool { return strings.Contains(r.Class, "degraded") }

var bannerRole = regexp.MustCompile(`(?s)<div class="(error-role[^"]*)"><div class="error-role-header"><span class="error-role-name">(.*?)</span><span class="error-role-backend">(.*?)</span></div>(.*?)</div>`)

// BannerRoles reads the rows of the Details of a failure-banner answer, in order.
func BannerRoles(body string) []BannerRole {
	var rows []BannerRole
	for _, m := range bannerRole.FindAllStringSubmatch(body, -1) {
		rows = append(rows, BannerRole{Class: m[1], Name: m[2], Backend: m[3], Body: html.UnescapeString(m[4])})
	}
	return rows
}

// BannerLines is the number of dismissible lines of a failure-banner answer.
func BannerLines(body string) int { return strings.Count(body, `class="failure-banner-role"`) }

// CallsOf are the recorded calls of one Role, oldest first.
func (a *App) CallsOf(role failure.Role) []story.LLMMessage {
	var out []story.LLMMessage
	for _, c := range a.Calls() {
		if c.Role == role {
			out = append(out, c)
		}
	}
	return out
}

// RequestsOf counts the requests that reached the model for one kind of call.
func (a *App) RequestsOf(kind string) int {
	n := 0
	for _, req := range a.Model.Requests() {
		if mock.KindOf(req) == kind {
			n++
		}
	}
	return n
}

// Narrations counts the Narration Messages of the Game, the opening included.
func (a *App) Narrations() int {
	n := 0
	for _, row := range a.Rows() {
		if story.IsNarrationKind(row.Kind) {
			n++
		}
	}
	return n
}

// Inputs counts the Input Messages of the Game.
func (a *App) Inputs() int {
	n := 0
	for _, row := range a.Rows() {
		if !story.IsNarrationKind(row.Kind) {
			n++
		}
	}
	return n
}

// SaveState replaces the state of the newest Message, to make a Game in a given state.
func (a *App) SaveState(edit func(*story.SwipeState)) {
	a.T.Helper()
	rows := a.Rows()
	last := rows[len(rows)-1]
	edit(&last.State)
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(last.ID, last.State)
	}); err != nil {
		a.T.Fatal(err)
	}
}
