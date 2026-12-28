package jobsuite

import (
	"fmt"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

var fireOnce = Answer{Fired: &jobspec.Fired{Text: "the door opens"}}

// scenario is one test of the suite. Covers lists the requirements of the spec that it checks.
// Untraced says that the run leaves the model (a story the model cannot make, a fault that it
// does not hold, a request that names no Game): its log is not given to TLC.
type scenario struct {
	Name     string
	Covers   string
	Opts     []Option
	Untraced bool
	Run      func(c *check)
}

// group is a set of scenarios of one requirement group of the spec.
type group struct {
	Name      string
	Scenarios []scenario
}

func (c *check) OptionsAnswer(opts ...string) {
	c.Model.Next(jobspec.RoleOptions, Plan{Answer: ptr(Answer{Options: opts})})
}

// fireNext makes the next Trigger call fire.
func (c *check) FireNext() {
	c.Model.Next(jobspec.RoleTrigger, Plan{Answer: &fireOnce})
}

// holdNext holds the next call of the Role.
func (c *check) HoldNext(role jobspec.Role) { c.Model.HoldNext(role) }

// typed sends free text, asserts the accept and lets the Job run as far as it can.
func (c *check) SendTyped(text string) {
	c.T.Helper()
	c.Accepted("Action "+text, c.Typed(text))
	c.Settle()
}

// check is a World with the asserts of the suite. An assert that fails marks the scenario failed
// and goes on, except where a later step cannot make sense (then it is a Fatal).
type check struct {
	*World
	T *testing.T
}

// AcceptTimeRead sends the typed Action. When the request answers 500, because a record could not
// be read at the accept (R37, last paragraph), it checks what the model says of Accept500: no
// Job, no Message, the failure line of the kind, the text still in the Action box, nothing given
// back. It answers true then. When the request is accepted it answers false and checks nothing.
func (c *check) AcceptTimeRead(text string, kind jobspec.FailKind) bool {
	c.T.Helper()
	g := c.PageGame()
	r := c.Typed(text)
	if r.Refusal == nil {
		c.Settle()
		return false
	}
	if r.Refusal.Status != 500 || r.Refusal.Reason != jobspec.ReasonFailed {
		c.T.Errorf("Action %s: want accepted or 500, got %d %s %q", text, r.Refusal.Status, r.Refusal.Reason, r.Refusal.Lines)
		return true
	}
	c.Settle()
	c.Kinds(g, "Narr")
	c.Calls(jobspec.RoleNarrator, 0)
	c.FailureKind(g, kind)
	return true
}

func (c *check) Accepted(what string, r jobspec.Reply) {
	c.T.Helper()
	if r.Refusal != nil {
		c.T.Errorf("%s: want accepted, got %d %s %q", what, r.Refusal.Status, r.Refusal.Reason, r.Refusal.Lines)
	}
}

// refused asserts a refusal. Each non-empty line must equal the body line. A line that starts
// with "~" must only be contained in it. Lines that are not given are not checked.
func (c *check) Refused(what string, r jobspec.Reply, status int, reason jobspec.Reason, lines ...string) {
	c.T.Helper()
	if r.Refusal == nil {
		c.T.Errorf("%s: want refused %d %s, got accepted", what, status, reason)
		return
	}
	f := r.Refusal
	if f.Status != status || f.Reason != reason {
		c.T.Errorf("%s: want %d %s, got %d %s %q", what, status, reason, f.Status, f.Reason, f.Lines)
	}
	for i, want := range lines {
		if want == "" {
			continue
		}
		if i >= len(f.Lines) {
			c.T.Errorf("%s: want line %d %q, the body has %d lines", what, i+1, want, len(f.Lines))
			continue
		}
		got := f.Lines[i]
		if rest, ok := strings.CutPrefix(want, "~"); ok {
			if !strings.Contains(got, rest) {
				c.T.Errorf("%s: line %d %q does not contain %q", what, i+1, got, rest)
			}
		} else if got != want {
			c.T.Errorf("%s: line %d is %q, want %q", what, i+1, got, want)
		}
	}
}

// busy asserts the busy refusal of R25: 409, two lines.
func (c *check) Busy(what string, r jobspec.Reply, words string) {
	c.T.Helper()
	if words == "" {
		c.Refused(what, r, 409, jobspec.ReasonBusy, "~"+jobspec.BusyLead, jobspec.BusyWait)
		return
	}
	c.Refused(what, r, 409, jobspec.ReasonBusy, jobspec.BusyLead+words+".", jobspec.BusyWait)
}

// status asserts the status display of the Game.
func (c *check) Status(g jobspec.GameID, state jobspec.StatusState, label string) jobspec.Status {
	c.T.Helper()
	s := c.Eng.Status(c.T.Context(), g)
	if s.State != state || (label != "" && s.Label != label) {
		c.T.Errorf("status of %s: want %s %q, got %s %q (busy %v, send held %v)", g, state, label, s.State, s.Label, s.Busy, s.SendHeld)
	}
	return s
}

// idle asserts that nothing holds the Game and it shows no failure line.
func (c *check) Idle(g jobspec.GameID) {
	c.T.Helper()
	s := c.Status(g, jobspec.StatusIdle, jobspec.LabelReady)
	if s.Busy || s.SendHeld {
		c.T.Errorf("status of %s: idle but busy %v, send held %v", g, s.Busy, s.SendHeld)
	}
	if _, ok := c.Eng.Failure(c.T.Context(), g); ok {
		c.T.Errorf("%s: an idle Game has a failure line", g)
	}
}

// thinking asserts that a Job holds Send at the step.
func (c *check) Thinking(g jobspec.GameID, step jobspec.Step, label string) {
	c.T.Helper()
	s := c.Status(g, jobspec.StatusThinking, label)
	if s.Step != step || !s.Busy || !s.SendHeld {
		c.T.Errorf("status of %s: want step %s busy and send held, got step %q busy %v send held %v", g, step, s.Step, s.Busy, s.SendHeld)
	}
}

// failed asserts that the Game is idle and shows the failure line with this text.
func (c *check) Failed(g jobspec.GameID, text string) {
	c.T.Helper()
	s := c.Status(g, jobspec.StatusFailed, text)
	// R32: "failed" shows when no Job holds Send, also while a tail runs, so Busy may be true.
	if s.SendHeld {
		c.T.Errorf("status of %s: failed but send held %v", g, s.SendHeld)
	}
	line, ok := c.Eng.Failure(c.T.Context(), g)
	if !ok || line.Line != text {
		c.T.Errorf("failure line of %d: want %q, got %q (%v)", g, text, line.Line, ok)
	}
}

func (c *check) FailureKind(g jobspec.GameID, kind jobspec.FailKind) {
	c.T.Helper()
	line, ok := c.Eng.Failure(c.T.Context(), g)
	if !ok || line.Kind != kind {
		c.T.Errorf("failure line of %d: want kind %s, got %s (%v)", g, kind, line.Kind, ok)
	}
}

func (c *check) NoLine(g jobspec.GameID) {
	c.T.Helper()
	if line, ok := c.Eng.Failure(c.T.Context(), g); ok {
		c.T.Errorf("failure line of %d: want none, got %q", g, line.Line)
	}
}

// kinds asserts the kinds of the Messages, as "Narr Input Narr".
func (c *check) Kinds(g jobspec.GameID, want string) {
	c.T.Helper()
	snap := c.Store.Peek(g)
	if snap == nil {
		c.T.Errorf("%s is not stored", g)
		return
	}
	if got := snap.Kinds(); got != want {
		c.T.Errorf("story of %s: want %q, got %q", g, want, got)
	}
}

// calls asserts the number of model calls of the Role so far.
func (c *check) Calls(role jobspec.Role, want int) {
	c.T.Helper()
	if got := len(c.Model.CallsOf(role)); got != want {
		c.T.Errorf("calls of %s: want %d, got %d", role, want, got)
	}
}

// Dock is the stored dock of the Game.
func (c *check) Dock(g jobspec.GameID) jobspec.Dock {
	c.T.Helper()
	d, err := c.Store.Dock(c.T.Context(), g)
	if err != nil {
		c.T.Errorf("dock of %s: %v", g, err)
	}
	return d
}

// Offered asserts the offered set of the stored dock and answers the dock.
func (c *check) Offered(g jobspec.GameID, want ...string) jobspec.Dock {
	c.T.Helper()
	d := c.Dock(g)
	if strings.Join(d.Offered, "|") != strings.Join(want, "|") {
		c.T.Errorf("dock of %s: want set %q, got %q", g, want, d.Offered)
	}
	return d
}

func (c *check) DockFailure(g jobspec.GameID, want bool) {
	c.T.Helper()
	if d := c.Dock(g); (d.Failure != nil) != want {
		c.T.Errorf("dock of %s: options failure shown %v, want %v", g, d.Failure != nil, want)
	}
}

// digest is everything that the Store holds. same asserts that nothing changed since.
func (c *check) Same(what, before string) {
	c.T.Helper()
	if after := c.Store.Digest(); after != before {
		c.T.Errorf("%s: the Store changed:\n before %s\n after  %s", what, before, after)
	}
}

// moved and still assert on the revision.
func (c *check) Revision() jobspec.Revision { return jobspec.Revision(c.Ledger.Revision()) }

func (c *check) RevisionIs(what string, want jobspec.Revision) {
	c.T.Helper()
	if got := c.Revision(); got != want {
		c.T.Errorf("%s: the revision is %d, want %d", what, got, want)
	}
}

func (c *check) RevisionAbove(what string, floor jobspec.Revision) {
	c.T.Helper()
	if got := c.Revision(); got <= floor {
		c.T.Errorf("%s: the revision is %d, want it above %d", what, got, floor)
	}
}

// Degraded asserts the health of the Role (R39).
func (c *check) Degraded(role jobspec.Role, want bool) {
	c.T.Helper()
	if got := c.Store.NewestCallFailed(role); got != want {
		c.T.Errorf("the newest call of %s failed: %v, want %v", role, got, want)
	}
}

// last is the last Message of the Game.
func (c *check) LastMessage(g jobspec.GameID) jobspec.Message {
	snap := c.Store.Peek(g)
	if snap == nil {
		c.T.Fatalf("%s is not stored", g)
	}
	return snap.Last()
}

// text is the active text of the Message at index i.
func (c *check) Text(g jobspec.GameID, i int) string { return c.Store.Peek(g).Text(i) }

// held is the one held call of the Role.
func (c *check) Held(role jobspec.Role) *Held {
	c.T.Helper()
	p := c.Model.Pending(role)
	if len(p) != 1 {
		c.T.Fatalf("want one held %s call, got %d", role, len(p))
	}
	return p[0]
}

// noHeld asserts that no call waits.
func (c *check) NoHeld() {
	c.T.Helper()
	if p := c.Model.Pending(""); len(p) != 0 {
		c.T.Errorf("%d model calls still wait, the first is a %s call", len(p), p[0].Role)
	}
}

// each asserts that a request is refused as busy, with the words of its table row.
func (c *check) BusyAll(prefix string, calls []busyCall) {
	c.T.Helper()
	for _, bc := range calls {
		before := c.Store.Digest()
		rev := c.Revision()
		r := bc.do(c)
		c.Busy(prefix+bc.name, r, bc.words)
		c.Same(prefix+bc.name, before)
		if r.Revision != rev || c.Revision() != rev {
			c.T.Errorf("%s%s: a refusal carries the current revision %d and does not move it, got %d / %d", prefix, bc.name, rev, r.Revision, c.Revision())
		}
	}
}

type busyCall struct {
	name, words string
	do          func(*check) jobspec.Reply
}

// writeCalls are the requests of the table of R25. The Messages that they name are the last one.
func writeCalls() []busyCall {
	return []busyCall{
		{"Action", jobspec.WordsAction, func(c *check) jobspec.Reply { return c.Typed("more") }},
		{"Continue", jobspec.WordsAction, func(c *check) jobspec.Reply { return c.Continue() }},
		{"Retry", jobspec.WordsRetry, func(c *check) jobspec.Reply { return c.Retry() }},
		{"Retrigger", "", func(c *check) jobspec.Reply { return c.Retrigger() }},
		{"Rewrite", jobspec.WordsDraftStart, func(c *check) jobspec.Reply { return c.Rewrite("shorter") }},
		{"AnotherDraft", jobspec.WordsDraftStart, func(c *check) jobspec.Reply { return c.AnotherDraft() }},
		{"DraftShow", jobspec.WordsDraftShow, func(c *check) jobspec.Reply { return c.DraftShow(1) }},
		{"DraftUse", jobspec.WordsDraftUse, func(c *check) jobspec.Reply { return c.DraftUse(1) }},
		{"RemoveChatRequest", jobspec.WordsChatRemove, func(c *check) jobspec.Reply { return c.RemoveRequest(1) }},
		{"ClearChat", jobspec.WordsChatClear, func(c *check) jobspec.Reply { return c.ClearChat() }},
		{"Edit", jobspec.WordsEdit, func(c *check) jobspec.Reply { return c.Edit(c.Last(), "changed") }},
		{"Delete", "", func(c *check) jobspec.Reply { return c.Delete() }},
		{"SwitchSwipe", "", func(c *check) jobspec.Reply { return c.SwitchSwipe(1) }},
		{"ChangeRoom", jobspec.WordsChangeRoom, func(c *check) jobspec.Reply { return c.ChangeRoom("cellar") }},
		{"StartAutoplay", "", func(c *check) jobspec.Reply { return c.Autoplay(nil) }},
	}
}

// endsWith says whether the line ends in the suffix. The spec fixes the words of a tail, not the
// case of its first letter: "the Retry was not started" is a sentence in the middle of a line (R25)
// and the start of a line (R20b, R25a).
func endsWith(s, suffix string) bool {
	return strings.HasSuffix(strings.ToLower(s), strings.ToLower(suffix))
}

func contains(lines []string, sub string) bool {
	for _, l := range lines {
		if strings.Contains(l, sub) {
			return true
		}
	}
	return false
}

func ptr[T any](v T) *T { return &v }

// ids of the Drafts of the last request of the last Message of the Game, oldest first.
func (c *check) Drafts(g jobspec.GameID) []jobspec.DraftID {
	chat := c.LastMessage(g).Chat
	if len(chat) == 0 {
		return nil
	}
	var ids []jobspec.DraftID
	for _, d := range chat[len(chat)-1].Drafts {
		ids = append(ids, d.ID)
	}
	return ids
}

func (c *check) ChatRequests(g jobspec.GameID) int { return len(c.LastMessage(g).Chat) }

// draft is the first Draft of the last request of the Game. A missing one ends the scenario.
func (c *check) Draft(g jobspec.GameID) jobspec.DraftID {
	c.T.Helper()
	ids := c.Drafts(g)
	if len(ids) == 0 {
		c.T.Fatalf("%s: the last request has no Draft", g)
	}
	return ids[0]
}

// draftOf is the first Draft of the last request of the active Swipe's chat of the Message. A missing one ends
// the scenario.
func (c *check) DraftOf(m jobspec.Message) jobspec.Draft {
	c.T.Helper()
	if len(m.Chat) == 0 || len(m.Chat[len(m.Chat)-1].Drafts) == 0 {
		c.T.Fatalf("the Message has no Draft in its chat")
	}
	return m.Chat[len(m.Chat)-1].Drafts[0]
}

// msg is the Message at index i of the story of the Game. A missing one ends the scenario.
func (c *check) Msg(g jobspec.GameID, i int) jobspec.Message {
	c.T.Helper()
	st := c.Store.Peek(g).Story()
	if i >= len(st) {
		c.T.Fatalf("%s: the story has %d Messages, want a Message %d", g, len(st), i)
	}
	return st[i]
}

// rewrite sends a Rewrite request and lets the Draft Job run.
func (c *check) RewriteOK(request string) {
	c.T.Helper()
	c.Accepted("Rewrite "+request, c.Rewrite(request))
	c.Settle()
}

// autoplayLabel asserts the progress of a run: the lead, then the Step label when a Job runs.
func (c *check) AutoplayLabel(g jobspec.GameID, n, budget int, step string) {
	c.T.Helper()
	want := fmt.Sprintf(jobspec.AutoplayLeadFormat, n, budget)
	if step != "" {
		want += " " + step
	}
	s := c.Status(g, jobspec.StatusAutoplay, want)
	if !s.Busy {
		c.T.Errorf("a run holds the Game: busy must be true")
	}
}

// failNext makes the next call of the Role fail in the way of kind.
func (c *check) FailNext(role jobspec.Role, kind jobspec.CallFailure) {
	c.Model.Next(role, Plan{Answer: ptr(Fail(kind))})
}

func (c *check) PanicNext(role jobspec.Role) {
	c.Model.Next(role, Plan{Answer: ptr(Boom())})
}

// lineOf is the failure line of the Game.
func (c *check) LineOf(g jobspec.GameID) jobspec.FailureLine {
	c.T.Helper()
	line, ok := c.Eng.Failure(c.T.Context(), g)
	if !ok {
		c.T.Fatalf("%s has no failure line", g)
	}
	return line
}

// toggleOn is the option of a World whose first Game offers Options after a narration.
var toggleOn = Toggles(true, false)

// cycles is a pointer to a budget of Autoplay.
func cycles(n int) *int { return &n }
