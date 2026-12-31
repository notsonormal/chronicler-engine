package jobsuite

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

// Bounded below `models/d1/Trace.cfg` limits (40 Jobs, 60 Messages, 40 Swipes).
const (
	maxActions  = 45
	maxJobsSeen = 28
	maxMessages = 36
)

// Rapid runs property-based sequences of concurrent requests and faults in isolated synctest
// bubbles, then verifies the collected Observer logs with TLC (count via -rapid.checks, default 100;
// requireTLC is gate.TLC, as for [Run]).
func Rapid(t *testing.T, newEngine Constructor, requireTLC func(testing.TB)) {
	t.Helper()
	batch := &tlc.Batch{}
	var runs atomic.Int64
	var accepted atomic.Int64
	t.Run("Sequences", func(t *testing.T) {
		timeout := timeoutFrom("JOBSUITE_RUN_TIMEOUT", defaultRunTimeout)
		rapid.Check(t, func(rt *rapid.T) {
			// Each run has a bubble of its own, so that a run that hangs does not stop the next.
			var world atomic.Pointer[World]
			var failure any
			n := int(runs.Add(1))
			hung := inBubble(t, timeout, &world, func(bt *testing.T) {
				defer func() { failure = recover() }()
				runSequence(rt, bt, newEngine, batch, n, &accepted, &world)
			})
			if hung != "" {
				rt.Fatalf("%s", hung)
			}
			if failure != nil {
				rethrow(failure)
			}
		})
	})
	t.Run("Progress", func(t *testing.T) {
		if accepted.Load() == 0 {
			t.Errorf("no run of the random test had a request accepted: it proves nothing")
		}
	})
	t.Run("TLC", func(t *testing.T) { checkLogs(t, requireTLC, batch, "rapid") })
}

type sequence struct {
	rt      *rapid.T
	bt      *testing.T // the test of the bubble: its context is the one for queries
	w       *World
	pause   *AutoplayPause
	armed   map[jobspec.GameID]*PauseHandle
	last    jobspec.Revision
	removed map[jobspec.GameID]bool
}

// rapid shrinks only to failures with the same traceback, and a panic crossing a goroutine takes the
// rethrow site's traceback, so each kind rethrows from its own function (including rapid's "overrun"
// discard sentinel and rt's stop panic).
func rethrow(failure any) {
	switch fmt.Sprintf("%T", failure) {
	case "rapid.invalidData":
		rethrowInvalid(failure)
	case "rapid.stopTest":
		rethrowStop(failure)
	default:
		rethrowPanic(failure)
	}
}

func rethrowInvalid(failure any) { panic(failure) }
func rethrowStop(failure any)    { panic(failure) }
func rethrowPanic(failure any)   { panic(failure) }

func runSequence(rt *rapid.T, t *testing.T, ctor Constructor, batch *tlc.Batch, n int, accepted *atomic.Int64, world *atomic.Pointer[World]) {
	pause := &AutoplayPause{}
	wrapped := func(d jobspec.Deps) jobspec.Engine {
		d.HoldRun = pause.HoldRun
		return ctor(d)
	}
	w := NewWorld(t, wrapped, Toggles(rapid.Bool().Draw(rt, "toggle A"), rapid.Bool().Draw(rt, "toggle B")))
	world.Store(w)
	s := &sequence{
		rt:      rt,
		bt:      t,
		w:       w,
		pause:   pause,
		armed:   map[jobspec.GameID]*PauseHandle{},
		removed: map[jobspec.GameID]bool{},
	}
	defer func() {
		s.releaseAllPauses()
		log := w.Rec.Log() // before Finish: the answers that Finish forces are not part of the run
		problems := w.Rec.Problems()
		w.Finish()
		batch.Add(fmt.Sprintf("rapid-%d", n), log)
		for _, st := range w.Rec.Steps() {
			if _, ok := st.Fields[jobspec.FieldJob]; ok {
				accepted.Add(1)
			}
		}
		if len(problems) > 0 {
			rt.Errorf("the Observer contract: %s", strings.Join(problems, "; "))
		}
	}()
	actions := rapid.IntRange(1, maxActions).Draw(rt, "actions")
	for i := 0; i < actions && !s.full(); i++ {
		name := rapid.SampledFrom(allActions).Draw(rt, "action")
		s.act(name)
		w.Settle()
		s.invariants()
	}
	s.drain()
}

func (s *sequence) releaseAllPauses() {
	for g, h := range s.armed {
		s.pause.cancel(g)
		h.Release()
		delete(s.armed, g)
	}
}

func (s *sequence) drain() {
	w := s.w
	s.releaseAllPauses()
	w.Model.ReleaseAll()
	for range 200 {
		w.Settle()
		held := w.Model.Pending("")
		if len(held) == 0 {
			break
		}
		for _, h := range held {
			h.Default()
		}
	}
	w.Settle()
	s.invariants()
	for _, g := range s.liveGames() {
		if st := w.Eng.Status(s.bt.Context(), g); st.Busy {
			s.rt.Fatalf("%s is still busy after every model call was answered: %+v", g, st)
		}
	}
}

func (s *sequence) full() bool {
	jobs := 0
	for _, st := range s.w.Rec.Steps() {
		if _, ok := st.Fields[jobspec.FieldJob]; ok {
			jobs++
		}
	}
	if jobs >= maxJobsSeen {
		return true
	}
	for _, g := range s.w.Games {
		if n := len(s.w.Store.Peek(g).Story()); n >= maxMessages {
			return true
		}
	}
	return false
}

var allActions = []string{
	"type", "guide", "impersonate", "options", "continue", "retry", "retrigger", "rewrite", "another", "use", "show",
	"edit", "delete", "swipe", "room", "save", "autoplay", "stop", "reset", "switch", "remove", "load",
	"pair", "pair", "holdRun", "releaseRun", "busyRequest", "busyRequest",
	"hold", "holdAll", "release", "release", "failNext", "panicNext", "answerEmpty",
	"storeFault", "sendReadFault", "advance",
}

var busyStepRoles = []jobspec.Role{
	jobspec.RoleNarrator, jobspec.RoleQuantifier, jobspec.RoleOptions, jobspec.RoleStoryMemory,
}

var busyFollowUps = []string{
	"type", "guide", "impersonate", "options", "continue", "retry", "retrigger", "rewrite",
	"edit", "delete", "swipe", "room", "save", "autoplay", "stop", "reset", "switch", "remove",
}

// Sampled for concurrent pairs because the model holds one Action box value per Game.
var boxless = []string{
	"continue", "retry", "retrigger", "rewrite", "another", "use", "show", "edit", "delete", "swipe", "room",
	"save", "autoplay", "stop", "reset", "switch", "remove",
}

var roles = []jobspec.Role{jobspec.RoleNarrator, jobspec.RoleQuantifier, jobspec.RoleObjectiveCheck, jobspec.RoleOptions, jobspec.RoleStoryMemory, RoleDraft}

var failures = []jobspec.CallFailure{
	jobspec.CallKeyRefused, jobspec.CallNoCredit, jobspec.CallRateLimited, jobspec.CallTimedOut, jobspec.CallEmpty,
	jobspec.CallUnreadable, jobspec.CallBudgetSpent, jobspec.CallPromptTooLong, jobspec.CallMissingKey, jobspec.CallOther,
}

func (s *sequence) role() jobspec.Role {
	return rapid.SampledFrom(roles).Draw(s.rt, "role")
}

func (s *sequence) game() jobspec.GameID {
	return rapid.SampledFrom([]jobspec.GameID{s.w.A(), s.w.B()}).Draw(s.rt, "game")
}

func (s *sequence) act(name string) {
	w := s.w
	switch name {
	case "pair":
		s.pair()
	case "holdRun":
		s.holdRun()
	case "releaseRun":
		s.releaseRun()
	case "busyRequest":
		s.busyRequest()
	case "load":
		w.Load()
	case "hold":
		w.Model.Next(s.role(), Plan{Hold: true, IgnoreCancel: rapid.Bool().Draw(s.rt, "ignore cancel")})
	case "holdAll":
		if rapid.Bool().Draw(s.rt, "on") {
			w.Model.HoldAll(rapid.Bool().Draw(s.rt, "ignore cancel"))
		} else {
			w.Model.ReleaseAll()
		}
	case "release":
		s.release()
	case "failNext":
		a := Fail(rapid.SampledFrom(failures).Draw(s.rt, "failure"))
		w.Model.Next(s.role(), Plan{Answer: &a})
	case "panicNext":
		a := Boom()
		w.Model.Next(s.role(), Plan{Answer: &a})
	case "answerEmpty":
		a := Answer{}
		w.Model.Next(rapid.SampledFrom([]jobspec.Role{jobspec.RoleNarrator, RoleDraft}).Draw(s.rt, "role"), Plan{Answer: &a})
	case "storeFault":
		// Faults the model handles at any step; an unmet fault remains active for the next Job.
		op := rapid.SampledFrom([]Op{OpSaveText, OpSaveQuantifierResult}).Draw(s.rt, "write")
		w.Store.Fail(op, Once(), ForGame(s.game()))
	case "sendReadFault":
		s.sendWithReadFault()
	case "advance":
		w.Clock.Advance(time.Duration(rapid.IntRange(1, 90).Draw(s.rt, "seconds")) * time.Second)
	default:
		s.request(name)()
	}
}

func (s *sequence) holdRun() {
	g := s.w.PageGame()
	if s.w.Store.Peek(g) == nil {
		g = s.game()
	}
	if prev := s.armed[g]; prev != nil {
		s.pause.cancel(g)
		prev.Release()
		delete(s.armed, g)
	}
	s.armed[g] = s.pause.Hold(g)
	if !s.w.Eng.Status(s.bt.Context(), g).Busy {
		n := rapid.IntRange(2, 4).Draw(s.rt, "cycles")
		s.w.Autoplay(&n)
	}
}

func (s *sequence) releaseRun() {
	if len(s.armed) == 0 {
		return
	}
	keys := slices.Sorted(maps.Keys(s.armed))
	g := keys[rapid.IntRange(0, len(keys)-1).Draw(s.rt, "release_run")]
	h := s.armed[g]
	s.pause.cancel(g)
	h.Release()
	delete(s.armed, g)
}

func (s *sequence) busyRequest() {
	w := s.w
	g := w.PageGame()
	if w.Store.Peek(g) != nil && !w.Eng.Status(s.bt.Context(), g).Busy {
		role := rapid.SampledFrom(busyStepRoles).Draw(s.rt, "busy role")
		w.Model.Next(role, Plan{Hold: true, IgnoreCancel: rapid.Bool().Draw(s.rt, "ignore cancel")})
		starter := rapid.SampledFrom([]string{"type", "impersonate", "options", "autoplay"}).Draw(s.rt, "starter")
		s.request(starter)()
		w.Settle()
	}
	followUp := rapid.SampledFrom(busyFollowUps).Draw(s.rt, "busy request")
	s.request(followUp)()
}

// A call cancelled by a Stop, reset or delete that ignores the cancel is still held: its answer
// is the late answer of R29.
func (s *sequence) release() {
	held := s.w.Model.Pending("")
	if len(held) == 0 {
		return
	}
	h := held[rapid.IntRange(0, len(held)-1).Draw(s.rt, "which")]
	switch rapid.IntRange(0, 5).Draw(s.rt, "answer") {
	case 0:
		h.Fail(rapid.SampledFrom(failures).Draw(s.rt, "failure"))
	case 1:
		h.Panic()
	case 2:
		h.Answer(Answer{})
	default:
		h.Default()
	}
}

// Clears any unmet fault after Typed because the model only covers read faults during accept.
func (s *sequence) sendWithReadFault() {
	rec := rapid.SampledFrom([]jobspec.Record{jobspec.RecordSettings, jobspec.RecordStartState, jobspec.RecordGame}).Draw(s.rt, "record")
	f := s.w.Store.Fail(ReadOp(rec), Once())
	s.w.Typed("hello")
	f.Clear()
}

func (s *sequence) request(name string) func() jobspec.Reply {
	w := s.w
	rt := s.rt
	switch name {
	case "type":
		text := rapid.SampledFrom([]string{"go north", "look", "open the door"}).Draw(rt, "text")
		return func() jobspec.Reply { return w.Typed(text) }
	case "guide":
		text := rapid.SampledFrom([]string{"be brief", "  "}).Draw(rt, "text")
		return func() jobspec.Reply { return w.Guide(text) }
	case "impersonate":
		return w.Impersonate
	case "options":
		return w.Options
	case "continue":
		return func() jobspec.Reply {
			// A Continue is the send of an empty Action box (the glossary: an empty Action is a
			// Continue). The model sends it only with an empty box, and a refused Action leaves
			// its text in the box, so the page sends nothing then.
			if !w.box.empty(w.PageGame()) {
				return jobspec.Reply{}
			}
			return w.Continue()
		}
	case "retry":
		return w.Retry
	case "retrigger":
		return w.Retrigger
	case "rewrite":
		text := rapid.SampledFrom([]string{"shorter", "darker", ""}).Draw(rt, "request")
		return func() jobspec.Reply { return w.Rewrite(text) }
	case "another":
		return w.AnotherDraft
	case "use", "show":
		pick := rapid.IntRange(0, 3).Draw(rt, "which Draft")
		return func() jobspec.Reply {
			id := s.someDraft(pick)
			if name == "use" {
				return w.DraftUse(id)
			}
			return w.DraftShow(id)
		}
	case "edit":
		return func() jobspec.Reply { return w.Edit(w.Last(), "an edited text") }
	case "delete":
		return w.Delete
	case "swipe":
		n := rapid.IntRange(1, 3).Draw(rt, "swipe")
		return func() jobspec.Reply {
			// The model switches to a Swipe of a Message that has more than one (SwipeSwitch needs
			// two). The spec gives no word for another request (R19), so the run asks only for one
			// that exists.
			snap := w.Store.Peek(w.PageGame())
			if snap == nil || snap.Last().Swipes < 2 {
				return jobspec.Reply{}
			}
			return w.SwitchSwipe((n-1)%snap.Last().Swipes + 1)
		}
	case "room":
		return func() jobspec.Reply { return w.ChangeRoom("cellar") }
	case "save":
		name, toggle := rapid.SampledFrom([]string{"Renamed", ""}).Draw(rt, "name"), rapid.Bool().Draw(rt, "toggle")
		return func() jobspec.Reply { return w.Save(name, toggle) }
	case "autoplay":
		var cycles *int
		if n := rapid.IntRange(-1, 3).Draw(rt, "cycles"); n >= 0 {
			cycles = &n
		}
		return func() jobspec.Reply { return w.Autoplay(cycles) }
	case "stop":
		return w.Stop
	case "reset":
		return w.Reset
	case "switch":
		g := s.game()
		return func() jobspec.Reply { return w.SwitchGame(g) }
	case "remove":
		g := s.game()
		return func() jobspec.Reply {
			r := w.RemoveGame(g)
			if r.Refusal == nil {
				s.removed[g] = true
			}
			return r
		}
	}
	s.rt.Fatalf("the test has no request %q", name)
	return nil
}

func (s *sequence) someDraft(pick int) jobspec.DraftID {
	chat := s.w.Store.Peek(s.w.PageGame()).Last().Chat
	if len(chat) == 0 || len(chat[len(chat)-1].Drafts) == 0 || pick == 3 {
		return 999999
	}
	drafts := chat[len(chat)-1].Drafts
	return drafts[pick%len(drafts)].ID
}

// Concurrent requests are unordered in the model; the Observer log records Engine lock order.
func (s *sequence) pair() {
	first := s.request(rapid.SampledFrom(boxless).Draw(s.rt, "first"))
	second := s.request(rapid.SampledFrom(boxless).Draw(s.rt, "second"))
	var wg sync.WaitGroup
	wg.Add(3)
	for _, call := range []func() jobspec.Reply{first, second} {
		go func() {
			defer wg.Done()
			call()
		}()
	}
	go func() {
		defer wg.Done()
		for _, g := range s.w.Games {
			ctx := s.bt.Context()
			s.w.Eng.Status(ctx, g)
			s.w.Eng.Failure(ctx, g)
			s.w.Eng.Pending(ctx, g)
		}
		s.w.Ledger.Revision()
	}()
	wg.Wait()
}

func (s *sequence) liveGames() []jobspec.GameID {
	games := append([]jobspec.GameID(nil), s.w.Games[:]...)
	if active, ok, _ := s.w.Store.Initial(s.bt.Context()); ok && active != games[0] && active != games[1] {
		games = append(games, active)
	}
	return games
}

func (s *sequence) invariants() {
	w, rt := s.w, s.rt
	ctx := s.bt.Context()
	rev := jobspec.Revision(w.Ledger.Revision())
	if rev < s.last {
		rt.Fatalf("the revision fell from %d to %d", s.last, rev)
	}
	s.last = rev
	for _, g := range s.liveGames() {
		if s.removed[g] && w.Store.Peek(g) != nil {
			rt.Fatalf("the deleted Game %s is stored again", g)
		}
		if w.Store.Peek(g) == nil {
			continue
		}
		st := w.Eng.Status(ctx, g)
		_, failed := w.Eng.Failure(ctx, g)
		switch st.State {
		case jobspec.StatusIdle:
			if st.Busy || st.SendHeld || st.Label != jobspec.LabelReady {
				rt.Fatalf("%s is idle but %+v", g, st)
			}
		case jobspec.StatusFailed:
			// R32: "failed" shows while no Job holds Send, also while a tail runs (so Busy can be true).
			if st.SendHeld || !failed {
				rt.Fatalf("%s shows a failure that it does not hold or that a Job covers: %+v failure line %v", g, st, failed)
			}
		case jobspec.StatusThinking, jobspec.StatusAutoplay:
			if !st.Busy {
				rt.Fatalf("%s shows %s but is not busy: %+v", g, st.State, st)
			}
		default:
			rt.Fatalf("%s: unknown state %q", g, st.State)
		}
		if st.SendHeld && !st.Busy {
			rt.Fatalf("%s holds Send but is not busy: %+v", g, st)
		}
		if len(w.Store.Peek(g).Story()) == 0 {
			rt.Fatalf("%s has an empty story", g)
		}
	}
}
