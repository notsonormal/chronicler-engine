package jobsuite

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Answer is what a model call returns. A call returns the field that fits its Role: Text for the
// Narrator and the Draft call, QuantifierResult for the Quantifier, Done for the Objective check,
// Options for the Options Role, Fired for the Trigger. Err fails the call, and Panic makes the
// call panic in the goroutine of the design (R40).
type Answer struct {
	Text             string
	QuantifierResult jobspec.QuantifierResult
	Options          []string
	Fired            *jobspec.Fired
	Done             []story.CompletedObjective
	Err              *jobspec.CallError
	Panic            any
}

// Fail is the Answer of a call that failed in the way of kind.
func Fail(kind jobspec.CallFailure) Answer {
	status := map[jobspec.CallFailure]int{
		jobspec.CallKeyRefused: 401, jobspec.CallNoCredit: 402, jobspec.CallRateLimited: 429,
	}[kind]
	return Answer{Err: &jobspec.CallError{Failure: kind, Status: status, Detail: "raw failure text: " + string(kind)}}
}

// Boom is the Answer of a call that panics.
func Boom() Answer { return Answer{Panic: "boom in the model call"} }

// Plan says what happens to the next call of a Role. A call takes the first Plan of its Role that
// names its Game (or no Game); the Plan is then used up. With no Plan, the call gets the default
// Answer of its Role, unless HoldAll is set.
type Plan struct {
	// Game limits the Plan to the calls of one Game. Empty matches every Game.
	Game jobspec.GameID
	// Hold makes the call wait until a test answers it (Held).
	Hold bool
	// IgnoreCancel makes a held call go on waiting when its context ends. The late answer of a
	// stopped Job is then a call that returns after the Stop (R29).
	IgnoreCancel bool
	// Answer is the answer, or nil for the default one. A held call takes the answer that its
	// release gives.
	Answer *Answer
}

// Called is the record of one call.
type Called struct {
	Seq  int
	Role jobspec.Role
	Game jobspec.GameID
	Call jobspec.Call
	// Outcome is "answered", "failed", "panicked" or "cancelled", or "" while the call waits.
	Outcome string
}

// Held is a call that waits for the test.
type Held struct {
	Called
	m      *Model
	ignore bool
	ch     chan Answer
	done   bool
}

// Model is the scripted Model: it answers by Plan, holds calls on request and records every call.
// The calls of a held Role wait until the test answers them, fails them, or panics them.
type Model struct {
	gate
	mu        sync.Mutex
	seq       int
	plans     map[jobspec.Role][]Plan
	defaults  map[jobspec.Role]Answer
	holdAll   bool
	ignoreAll bool
	calls     []*Called
	held      []*Held
}

var _ jobspec.Model = (*Model)(nil)

// Roles lists the six Roles, in the order of a Job.
var Roles = []jobspec.Role{
	jobspec.RoleNarrator, jobspec.RoleQuantifier, jobspec.RoleObjectiveCheck, jobspec.RoleTrigger,
	jobspec.RoleOptions, jobspec.RoleStoryMemory,
}

// RoleDraft names the Draft call in a Plan or a Held. It is not a Role of R39.
const RoleDraft jobspec.Role = "Draft"

// NewModel is a Model whose calls answer at once: the Narrator with a numbered text, the
// Quantifier with the Room "hall", the Objective check with none done, the Options Role with two
// Options, the Trigger with no event record, the story memory writer with success.
func NewModel() *Model {
	return &Model{
		plans: map[jobspec.Role][]Plan{},
		defaults: map[jobspec.Role]Answer{
			jobspec.RoleQuantifier:     {QuantifierResult: jobspec.QuantifierResult{Room: "hall", Present: []string{"Mira"}}},
			jobspec.RoleObjectiveCheck: {},
			jobspec.RoleOptions:        {Options: []string{"Look around", "Wait"}},
			jobspec.RoleTrigger:        {},
			jobspec.RoleStoryMemory:    {},
		},
	}
}

// Default sets the answer of a Role when no Plan applies. For the Narrator and the Draft call an
// empty Text means a numbered text.
func (m *Model) Default(role jobspec.Role, a Answer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.defaults[role] = a
}

// Next queues a Plan for the next call of the Role that it matches.
func (m *Model) Next(role jobspec.Role, p Plan) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.plans[role] = append(m.plans[role], p)
}

// HoldNext queues a Plan that holds the next call of the Role.
func (m *Model) HoldNext(role jobspec.Role) { m.Next(role, Plan{Hold: true}) }

// DropPlans forgets the Plans of the Role that no call has used.
func (m *Model) DropPlans(role jobspec.Role) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.plans, role)
}

// HoldAll holds every call that no Plan names. With ignoreCancel, a held call goes on waiting
// when its context ends.
func (m *Model) HoldAll(ignoreCancel bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.holdAll = true
	m.ignoreAll = ignoreCancel
}

// ReleaseAll stops holding calls that no Plan names. A call that is held stays held.
func (m *Model) ReleaseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.holdAll = false
}

// Pending is the held calls that wait, oldest first. A call that a Stop cancelled is no longer
// pending, unless it ignores the cancel.
func (m *Model) Pending(role jobspec.Role) []*Held {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*Held
	for _, h := range m.held {
		if !h.done && (role == "" || h.Role == role) {
			out = append(out, h)
		}
	}
	return out
}

// Calls is every call so far, in the order that they began.
func (m *Model) Calls() []Called {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Called, len(m.calls))
	for i, c := range m.calls {
		out[i] = *c
	}
	return out
}

// CallsOf is the calls of one Role.
func (m *Model) CallsOf(role jobspec.Role) []Called {
	var out []Called
	for _, c := range m.Calls() {
		if c.Role == role {
			out = append(out, c)
		}
	}
	return out
}

// Answer answers the held call.
func (h *Held) Answer(a Answer) { h.release(a) }

// Text answers a Narrator or Draft call with a text.
func (h *Held) Text(s string) { h.release(Answer{Text: s}) }

// Fail fails the held call.
func (h *Held) Fail(kind jobspec.CallFailure) { h.release(Fail(kind)) }

// Panic makes the held call panic.
func (h *Held) Panic() { h.release(Boom()) }

func (h *Held) release(a Answer) {
	h.m.mu.Lock()
	if h.done {
		h.m.mu.Unlock()
		return
	}
	h.done = true
	h.m.mu.Unlock()
	h.ch <- a
}

// Default answers the held call with the default answer of its Role.
func (h *Held) Default() {
	h.m.mu.Lock()
	a := h.m.defaultAnswer(h.Role, h.Seq)
	h.m.mu.Unlock()
	h.release(a)
}

// Cancelled is true when the context of the call ended and the call returned because of it.
func (h *Held) Cancelled() bool {
	h.m.mu.Lock()
	defer h.m.mu.Unlock()
	return h.Outcome == "cancelled"
}

func (m *Model) Narrator(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	a, err := m.run(ctx, jobspec.RoleNarrator, call)
	return jobspec.NarratorResult{Text: a.Text}, err
}

func (m *Model) Draft(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	a, err := m.run(ctx, RoleDraft, call)
	return jobspec.NarratorResult{Text: a.Text}, err
}

func (m *Model) Quantifier(ctx context.Context, call jobspec.Call) (jobspec.QuantifierResult, error) {
	a, err := m.run(ctx, jobspec.RoleQuantifier, call)
	return a.QuantifierResult, err
}

func (m *Model) ObjectiveCheck(ctx context.Context, call jobspec.Call) (jobspec.ObjectiveCheckResult, error) {
	a, err := m.run(ctx, jobspec.RoleObjectiveCheck, call)
	return jobspec.ObjectiveCheckResult{Done: a.Done}, err
}

func (m *Model) Options(ctx context.Context, call jobspec.Call) (jobspec.OptionsResult, error) {
	a, err := m.run(ctx, jobspec.RoleOptions, call)
	return jobspec.OptionsResult{Items: a.Options}, err
}

func (m *Model) Trigger(ctx context.Context, call jobspec.Call) (jobspec.TriggerResult, error) {
	a, err := m.run(ctx, jobspec.RoleTrigger, call)
	return jobspec.TriggerResult{Fired: a.Fired}, err
}

func (m *Model) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	_, err := m.run(ctx, jobspec.RoleStoryMemory, call)
	return jobspec.MemoryWriteResult{}, err
}

// run begins a call, waits when the call is held, and ends it.
func (m *Model) run(ctx context.Context, role jobspec.Role, call jobspec.Call) (Answer, error) {
	m.Pass()
	m.mu.Lock()
	m.seq++
	rec := &Called{Seq: m.seq, Role: role, Game: call.Game, Call: call}
	m.calls = append(m.calls, rec)
	plan, planned := m.takePlan(role, call.Game)
	var h *Held
	if plan.Hold || (!planned && m.holdAll) {
		h = &Held{Called: *rec, m: m, ignore: plan.IgnoreCancel || (!planned && m.ignoreAll), ch: make(chan Answer, 1)}
		m.held = append(m.held, h)
	}
	m.mu.Unlock()

	var ans Answer
	switch {
	case h != nil:
		var cancelled bool
		if h.ignore {
			ans = <-h.ch
		} else {
			select {
			case ans = <-h.ch:
			case <-ctx.Done():
				cancelled = true
			}
		}
		if cancelled {
			m.mu.Lock()
			h.done = true
			rec.Outcome, h.Outcome = "cancelled", "cancelled"
			m.mu.Unlock()
			return Answer{}, ctx.Err()
		}
	case plan.Answer != nil:
		ans = *plan.Answer
	default:
		ans = m.defaultAnswer(role, rec.Seq)
	}
	return m.finish(rec, h, ans)
}

func (m *Model) finish(rec *Called, h *Held, ans Answer) (Answer, error) {
	outcome := "answered"
	switch {
	case ans.Panic != nil:
		outcome = "panicked"
	case ans.Err != nil:
		outcome = "failed"
	}
	m.mu.Lock()
	rec.Outcome = outcome
	if h != nil {
		h.Outcome = outcome
	}
	m.mu.Unlock()
	if ans.Panic != nil {
		panic(ans.Panic)
	}
	if ans.Err != nil {
		return ans, ans.Err
	}
	return ans, nil
}

func (m *Model) takePlan(role jobspec.Role, game jobspec.GameID) (Plan, bool) {
	plans := m.plans[role]
	for i, p := range plans {
		if p.Game == 0 || p.Game == game {
			m.plans[role] = slices.Delete(plans, i, i+1)
			return p, true
		}
	}
	return Plan{}, false
}

func (m *Model) defaultAnswer(role jobspec.Role, seq int) Answer {
	a := m.defaults[role]
	if a.Text == "" && (role == jobspec.RoleNarrator || role == RoleDraft) {
		a.Text = fmt.Sprintf("%s text %d", role, seq)
	}
	return a
}
