package jobsuite

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

// Limits of one random run. `models/d1/Trace.cfg` bounds a log: 40 Jobs, 60 Messages, 40 Swipes.
const (
	maxActions  = 45
	maxJobsSeen = 28
	maxMessages = 36
)

// Rapid is the random test of the suite: sequences of requests of two Games, model events, and
// pairs of requests that run at once. Each run drives a new Engine through the test doubles of
// `jobsuite` in a `testing/synctest` bubble, checks what the screen shows after each action, and
// keeps the log. TLC checks all the logs at the end: the model decides whether a design was right.
// The number of runs is the flag `-rapid.checks` (100 by default); a failing run is shrunk.
// requireTLC is `gate.TLC`, as for [Run].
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

// sequence is one random run.
type sequence struct {
	rt   *rapid.T
	bt   *testing.T // the test of the bubble: its context is the one for queries
	w    *World
	last jobspec.Revision
	// removed are the Games that a RemoveGame deleted: they must stay gone.
	removed map[jobspec.GameID]bool
}

// rethrow passes a panic of the bubble to rapid. rapid shrinks a failure only into a case that
// fails with the same traceback, and the traceback of a panic that crossed a goroutine is the one of
// the place where it is thrown again. So each kind of panic is thrown from a place of its own:
// rapid's "overrun" of a shorter case (it must stay a case that rapid discards), the stop of a
// failed check of rt, and any other panic.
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

// runSequence is one run. accepted counts the Jobs that the runs started: a design that accepts
// nothing would pass every invariant and every log.
func runSequence(rt *rapid.T, t *testing.T, ctor Constructor, batch *tlc.Batch, n int, accepted *atomic.Int64, world *atomic.Pointer[World]) {
	w := NewWorld(t, ctor, Toggles(rapid.Bool().Draw(rt, "toggle A"), rapid.Bool().Draw(rt, "toggle B")))
	world.Store(w)
	s := &sequence{rt: rt, bt: t, w: w, removed: map[jobspec.GameID]bool{}}
	defer func() {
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

// drain answers every held call, so that nothing waits on the test, and checks the end of the
// run: a Game that no call waits for must not stay busy.
func (s *sequence) drain() {
	w := s.w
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

// full says that the run is as long as the model bound allows.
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

// The actions of a run. The first group are requests of the page, the second model events, the
// third other changes of the world.
var allActions = []string{
	"type", "guide", "impersonate", "options", "continue", "retry", "retrigger", "rewrite", "another", "use", "show",
	"edit", "delete", "swipe", "room", "save", "autoplay", "stop", "reset", "switch", "remove", "load",
	"pair", "pair",
	"hold", "holdAll", "release", "release", "failNext", "panicNext", "answerEmpty",
	"storeFault", "sendReadFault", "advance",
}

// boxless are the requests that need no text in the Action box. Two of them run at once, because
// the Action box of the model has one value for a Game.
var boxless = []string{
	"continue", "retry", "retrigger", "rewrite", "another", "use", "show", "edit", "delete", "swipe", "room",
	"save", "autoplay", "stop", "reset", "switch", "remove",
}

var roles = []jobspec.Role{jobspec.RoleNarrator, jobspec.RoleQuantifier, jobspec.RoleObjectiveCheck, jobspec.RoleOptions, jobspec.RoleTrigger, jobspec.RoleStoryMemory, RoleDraft}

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
		// Faults that the model holds anywhere in a Job: a text that cannot be saved, a reading
		// that the state refuses. A fault that no Job meets stays for the next one.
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

// release answers one of the held model calls: with its default, with a failure, with a panic.
// A call that a Stop, a reset or a delete cancelled, and that a plan made ignore the cancel, is
// still held: its answer is the late answer of R29.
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

// sendWithReadFault makes a record unreadable for the accept of an Action only. A fault that the
// accept did not meet is cleared: a read at a later step is not a request that the model holds.
func (s *sequence) sendWithReadFault() {
	rec := rapid.SampledFrom([]jobspec.Record{jobspec.RecordSettings, jobspec.RecordStartState, jobspec.RecordGame}).Draw(s.rt, "record")
	f := s.w.Store.Fail(ReadOp(rec), Once())
	s.w.Typed("hello")
	f.Clear()
}

// request draws the parameters of a request in this goroutine and returns the call, which can
// run in another.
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

// someDraft is a Draft of the last request of the page, or an id that no Draft has.
func (s *sequence) someDraft(pick int) jobspec.DraftID {
	chat := s.w.Store.Peek(s.w.PageGame()).Last().Chat
	if len(chat) == 0 || len(chat[len(chat)-1].Drafts) == 0 || pick == 3 {
		return 999999
	}
	drafts := chat[len(chat)-1].Drafts
	return drafts[pick%len(drafts)].ID
}

// pair runs two requests at once and a reader of the screen beside them. The model has no
// order for them: the order of the log is the order that the Engine took its locks in.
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

// liveGames are the two Games of the run and the Game that a reset made, when stored.
func (s *sequence) liveGames() []jobspec.GameID {
	games := append([]jobspec.GameID(nil), s.w.Games[:]...)
	if active, ok, _ := s.w.Store.Initial(s.bt.Context()); ok && active != games[0] && active != games[1] {
		games = append(games, active)
	}
	return games
}

// invariants are what the screen must show in every state, whatever the history.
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
