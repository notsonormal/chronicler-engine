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

// Sets the preset IDs after creation so tests can simulate pre-existing Games referencing
// missing presets.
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

type Disclosure struct {
	Line    string
	Raw     string
	Outside string
}

// Splits a status-display answer; all fields are unescaped.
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

type BannerRole struct {
	Class, Name, Backend, Body string
}

func (r BannerRole) Degraded() bool { return strings.Contains(r.Class, "degraded") }

var bannerRole = regexp.MustCompile(`(?s)<div class="(error-role[^"]*)"><div class="error-role-header"><span class="error-role-name">(.*?)</span><span class="error-role-backend">(.*?)</span></div>(.*?)</div>`)

func BannerRoles(body string) []BannerRole {
	var rows []BannerRole
	for _, m := range bannerRole.FindAllStringSubmatch(body, -1) {
		rows = append(rows, BannerRole{Class: m[1], Name: m[2], Backend: m[3], Body: html.UnescapeString(m[4])})
	}
	return rows
}

func BannerLines(body string) int { return strings.Count(body, `class="failure-banner-role"`) }

func (a *App) CallsOf(role failure.Role) []story.LLMMessage {
	var out []story.LLMMessage
	for _, c := range a.Calls() {
		if c.Role == role {
			out = append(out, c)
		}
	}
	return out
}

func (a *App) RequestsOf(kind string) int {
	n := 0
	for _, req := range a.Model.Requests() {
		if mock.KindOf(req) == kind {
			n++
		}
	}
	return n
}

func (a *App) Narrations() int {
	n := 0
	for _, row := range a.Rows() {
		if story.IsNarrationKind(row.Kind) {
			n++
		}
	}
	return n
}

func (a *App) Inputs() int {
	n := 0
	for _, row := range a.Rows() {
		if !story.IsNarrationKind(row.Kind) {
			n++
		}
	}
	return n
}

// Replaces the state of the newest Message.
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

// The narrator step refuses an unknown Room before it saves any text, so the Room is lost only after the save.
func (a *App) RunIntoUnknownRoom(text string, room ident.RoomID, quantifier ...mock.Reply) {
	a.T.Helper()
	if len(quantifier) == 0 {
		quantifier = []mock.Reply{{Text: `{"characters_present":[],"movement":{"destination":null}}`}}
	}
	gate, started := make(chan struct{}), make(chan struct{})
	quantifier[0].Gate, quantifier[0].Started = gate, started
	a.Model.Queue("quantifier", quantifier...)
	a.Act(text)
	<-started
	a.SaveState(func(s *story.SwipeState) { s.CurrentRoomID = room })
	close(gate)
	a.Done()
}

func (a *App) WaitForGameFailure() {
	a.T.Helper()
	a.WaitFor(func() bool {
		g, err := a.Store.Game(context.Background(), a.Game)
		return err == nil && g.Failure != nil
	})
}
