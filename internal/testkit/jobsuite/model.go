package jobsuite

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// A call returns the field that fits its Role; Panic makes the call panic in the goroutine of
// the design (R40).
type Answer struct {
	Text             string
	QuantifierResult jobspec.QuantifierResult
	Options          []string
	Done             []story.CompletedObjective
	Err              *jobspec.CallError
	Panic            any
}

func Fail(kind jobspec.CallFailure) Answer {
	status := map[jobspec.CallFailure]int{
		jobspec.CallKeyRefused: 401, jobspec.CallNoCredit: 402, jobspec.CallRateLimited: 429,
	}[kind]
	return Answer{Err: &jobspec.CallError{Failure: kind, Status: status, Detail: "raw failure text: " + string(kind)}}
}

func Boom() Answer { return Answer{Panic: "boom in the model call"} }

// Plan says what happens to the next call of a Role. A call takes the first Plan of its Role that
// names its Game (or no Game); the Plan is then used up. With no Plan, the call gets the default
// Answer of its Role, unless HoldAll is set.
type Plan struct {
	Game jobspec.GameID
	Hold bool
	// When set, a held call goes on waiting after its context ends; its answer is then the late
	// answer of a stopped Job (R29).
	IgnoreCancel bool
	Answer       *Answer
}

type Called struct {
	Seq  int
	Role jobspec.Role
	Game jobspec.GameID
	Call jobspec.Call
	// Outcome is "answered", "failed", "panicked" or "cancelled", or "" while the call waits.
	Outcome string
}

type Held struct {
	Called
	m      *Model
	ignore bool
	ch     chan Answer
	done   bool
}

type Model struct {
	gate
	store     ports.Store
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

var Roles = []jobspec.Role{
	jobspec.RoleNarrator, jobspec.RoleQuantifier, jobspec.RoleObjectiveCheck, jobspec.RoleTrigger,
	jobspec.RoleOptions, jobspec.RoleStoryMemory,
}

// Draft call identifier for Plan and Held; not a Role under R39.
const RoleDraft jobspec.Role = "Draft"

func NewModel() *Model {
	return &Model{
		plans: map[jobspec.Role][]Plan{},
		defaults: map[jobspec.Role]Answer{
			jobspec.RoleQuantifier:     {QuantifierResult: jobspec.QuantifierResult{Room: "hall", Present: []string{"aria"}}},
			jobspec.RoleObjectiveCheck: {},
			jobspec.RoleOptions:        {Options: []string{"Look around", "Wait"}},
			jobspec.RoleStoryMemory:    {},
		},
	}
}

func newModelWithStore(store ports.Store) *Model {
	m := NewModel()
	m.store = store
	return m
}

// For the Narrator and the Draft call an empty Text means a numbered text.
func (m *Model) Default(role jobspec.Role, a Answer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.defaults[role] = a
}

func (m *Model) Next(role jobspec.Role, p Plan) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.plans[role] = append(m.plans[role], p)
}

func (m *Model) HoldNext(role jobspec.Role) { m.Next(role, Plan{Hold: true}) }

func (m *Model) DropPlans(role jobspec.Role) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.plans, role)
}

func (m *Model) HoldAll(ignoreCancel bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.holdAll = true
	m.ignoreAll = ignoreCancel
}

// Already-held calls remain held.
func (m *Model) ReleaseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.holdAll = false
}

// Returns waiting held calls oldest first; cancelled calls are excluded unless IgnoreCancel is set.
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

func (m *Model) Calls() []Called {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Called, len(m.calls))
	for i, c := range m.calls {
		out[i] = *c
	}
	return out
}

func (m *Model) CallsOf(role jobspec.Role) []Called {
	var out []Called
	for _, c := range m.Calls() {
		if c.Role == role {
			out = append(out, c)
		}
	}
	return out
}

func (h *Held) Answer(a Answer) { h.release(a) }

func (h *Held) Text(s string) { h.release(Answer{Text: s}) }

func (h *Held) Fail(kind jobspec.CallFailure) { h.release(Fail(kind)) }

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

func (h *Held) Default() {
	h.m.mu.Lock()
	a := h.m.defaultAnswer(h.Role, h.Seq)
	h.m.mu.Unlock()
	h.release(a)
}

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
	res := a.QuantifierResult
	if m.store != nil && res.State == nil {
		res = m.withQuantifierState(ctx, call, res, err != nil)
	}
	return res, err
}

func (m *Model) withQuantifierState(ctx context.Context, call jobspec.Call, res jobspec.QuantifierResult, failed bool) jobspec.QuantifierResult {
	bg := context.WithoutCancel(ctx)
	g, err := m.store.Game(bg, call.Game)
	if err != nil {
		return res
	}
	w, err := storyview.LoadWorld(bg, m.store, g.WorldKey)
	if err != nil {
		return res
	}
	persona, err := m.store.Persona(bg, g.PersonaKey)
	if err != nil {
		return res
	}
	var applied rules.QuantifierResult
	if failed && res.Room == "" && len(res.Present) == 0 {
		if state, ok := currentSwipeState(bg, m.store, call.Game, call.Message); ok {
			applied = rules.Keeping(state)
			res.Room = ident.RoomID(applied.Destination)
			res.Present = make([]string, len(applied.Present))
			for i, id := range applied.Present {
				res.Present[i] = string(id)
			}
		}
	} else {
		present := make([]ident.CharacterID, len(res.Present))
		for i, p := range res.Present {
			present[i] = ident.CharacterID(p)
		}
		applied = rules.QuantifierResult{
			Destination: string(res.Room),
			Present:     present,
		}
	}
	perspective := world.Perspective(call.Settings.Perspective)
	if perspective == "" {
		perspective = g.Settings.Perspective
	}
	tense := world.Tense(call.Settings.Tense)
	if tense == "" {
		tense = g.Settings.Tense
	}
	nudges := call.Settings.Nudges
	if nudges == "" {
		nudges = g.Settings.Nudges
	}
	events := call.Settings.Events
	if events == "" {
		events = g.Settings.Events
	}
	res.State = &jobspec.QuantifierState{
		Result:      applied,
		World:       w,
		Persona:     persona,
		Perspective: perspective,
		Tense:       tense,
		Nudges:      nudges,
		Events:      events,
	}
	return res
}

func currentSwipeState(ctx context.Context, st ports.Store, game jobspec.GameID, msgID jobspec.MessageID) (story.SwipeState, bool) {
	msgs, err := st.Story(ctx, game)
	if err != nil || len(msgs) == 0 {
		return story.SwipeState{}, false
	}
	target := msgs[len(msgs)-1]
	if msgID != 0 {
		for _, m := range msgs {
			if m.ID == msgID {
				target = m
				break
			}
		}
	}
	if target.ActiveSwipeIndex < 0 || target.ActiveSwipeIndex >= len(target.Swipes) {
		return story.SwipeState{}, false
	}
	return target.Swipes[target.ActiveSwipeIndex].State, true
}

func (m *Model) ObjectiveCheck(ctx context.Context, call jobspec.Call) (jobspec.ObjectiveCheckResult, error) {
	a, err := m.run(ctx, jobspec.RoleObjectiveCheck, call)
	return jobspec.ObjectiveCheckResult{Done: a.Done}, err
}

func (m *Model) Options(ctx context.Context, call jobspec.Call) (jobspec.OptionsResult, error) {
	a, err := m.run(ctx, jobspec.RoleOptions, call)
	return jobspec.OptionsResult{Items: a.Options}, err
}

func (m *Model) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	_, err := m.run(ctx, jobspec.RoleStoryMemory, call)
	if err != nil {
		return jobspec.MemoryWriteResult{}, err
	}
	var chunk jobspec.MemoryChunk
	if len(call.Messages) > 0 {
		chunk.Entries = []story.NewMemoryEntry{{
			FirstMessageID: call.Messages[0],
			LastMessageID:  call.Messages[len(call.Messages)-1],
		}}
	}
	if call.Writer != nil {
		chunk.LandAt = call.Writer.LandAt
	}
	return jobspec.MemoryWriteResult{Chunk: chunk}, nil
}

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
