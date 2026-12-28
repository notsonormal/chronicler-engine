package jobsuite

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Constructor makes the Engine that the suite judges.
type Constructor func(jobspec.Deps) jobspec.Engine

// World is one Engine with its doubles and one open page, as `models/d1/Trace.tla` expects a
// run: two Games, a page that shows one of them, and a log that starts with `Start`.
//
// The page is the harness of the model. It names the Game that it last loaded in each request,
// names no Game after its own reset, writes the `Typing` step before a typed, `/guide`,
// `/impersonate` or `/options` Action, and keeps the Action box of each Game. A World is for one
// test goroutine at a time, in a `testing/synctest` bubble.
type World struct {
	T      testing.TB
	Eng    jobspec.Engine
	Store  *Store
	Model  *Model
	Clock  *Clock
	Memory *Memory
	Rec    *recorder
	Ledger *revision.Ledger
	Games  [2]jobspec.GameID
	Toggle [2]bool

	mu        sync.Mutex // guards pageGame and pageStale
	pageGame  jobspec.GameID
	pageStale bool
	box       *actionBox
	closed    bool
	ctor      Constructor
}

// Option changes the World that NewWorld makes.
type Option func(*World)

// Toggles sets "Generate options after each narration" of the two Games. The default is off, off.
func Toggles(first, second bool) Option {
	return func(w *World) { w.Toggle = [2]bool{first, second} }
}

// NewWorld builds the Engine from the ctor with the doubles, writes `Start` and loads the page
// on the first Game, which is the active Game. Call it inside a synctest bubble.
func NewWorld(t testing.TB, ctor Constructor, opts ...Option) *World {
	t.Helper()
	s := NewStore()
	w := &World{
		T: t, Store: s, Model: NewModel(), Clock: NewClock(), Memory: NewMemory(s), Rec: newRecorder(),
	}
	w.box = newActionBox(w.Rec)
	for _, o := range opts {
		o(w)
	}
	w.Games[0] = w.Store.AddGame("First", w.Toggle[0])
	w.Games[1] = w.Store.AddGame("Second", w.Toggle[1])
	w.Rec.Harness(jobspec.ActStart, fieldsOf(
		jobspec.FieldGames, []string{w.Games[0].String(), w.Games[1].String()},
		jobspec.FieldActive, w.Games[0].String(),
		jobspec.FieldToggles, []bool{w.Toggle[0], w.Toggle[1]}))
	w.ctor = ctor
	w.Eng = w.build()
	if w.Eng == nil {
		t.Fatalf("the constructor answered nil")
	}
	w.pageGame = w.Games[0]
	return w
}

func (w *World) build() jobspec.Engine {
	w.Ledger = revision.New(nil)
	return w.ctor(jobspec.Deps{
		Store:       w.Store,
		Model:       w.Model,
		Clock:       w.Clock,
		StoryMemory: w.Memory,
		Ledger:      w.Ledger,
		Observer:    w.box,
	})
}

// Restart ends the Engine and builds a new one over the same Store, as a new server process does.
// Call it when no Job runs.
func (w *World) Restart() {
	w.Eng.Close()
	w.Settle()
	w.Eng = w.build()
	if w.Eng == nil {
		w.T.Fatalf("the constructor answered nil")
	}
}

// A is the first Game and B the second.
func (w *World) A() jobspec.GameID { return w.Games[0] }

// B is the second Game.
func (w *World) B() jobspec.GameID { return w.Games[1] }

// PageGame is the Game that the page last loaded.
func (w *World) PageGame() jobspec.GameID {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pageGame
}

// Settle waits until no goroutine of the engine can go on: every one waits on a held model
// call, a Clock wait, or nothing. The effects of the requests so far are then all visible.
func (w *World) Settle() { synctest.Wait() }

// Load is the page loading the active Game.
func (w *World) Load() {
	w.T.Helper()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Rec.Harness(jobspec.ActPageLoad, fieldsOf())
	active, ok, _ := w.Store.Active(context.Background())
	if !ok {
		w.pageGame, w.pageStale = 0, true
		return
	}
	w.pageGame, w.pageStale = active, false
}

func (w *World) ref() jobspec.GameRef {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pageStale {
		return jobspec.GameRef{Kind: jobspec.NamesNoGame}
	}
	return jobspec.GameRef{Kind: jobspec.NamesGame, Game: w.pageGame}
}

// Ref is the GameRef that the page sends now.
func (w *World) Ref() jobspec.GameRef { return w.ref() }

// Last is the Message that the page shows last: the last Message of the Game of the page.
func (w *World) Last() jobspec.MessageID {
	snap := w.Store.Peek(w.PageGame())
	if snap == nil {
		return 0
	}
	return snap.Last().ID
}

// typing writes the Typing step of a page that shows a stored Game.
func (w *World) typing(text string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pageStale || w.Store.Peek(w.pageGame) == nil {
		return
	}
	w.box.typed(w.pageGame, text)
	w.Rec.Harness(jobspec.ActTyping, fieldsOf(jobspec.FieldGame, w.pageGame.String()))
}

// Send sends an Action from the page. Typing comes first, except for a Continue.
func (w *World) Send(a jobspec.Action) jobspec.Reply {
	w.T.Helper()
	if a.Kind != jobspec.Continue {
		w.typing(boxText(a))
	}
	return w.Eng.Send(context.Background(), w.ref(), a)
}

// boxText is what the Action box holds for an Action: an `/options` or `/impersonate` Action is
// the command word, so the box is not empty (R28 gives such an Action back like any other, and
// the model sends a Continue only from an empty box).
func boxText(a jobspec.Action) string {
	switch a.Kind {
	case jobspec.Options:
		return "/options"
	case jobspec.Impersonate:
		return "/impersonate"
	case jobspec.Guide:
		return "/guide " + a.Text
	case jobspec.Typed, jobspec.Continue:
	}
	return a.Text
}

// Typed sends free text.
func (w *World) Typed(text string) jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Typed, Text: text})
}

// Continue sends an empty Action.
func (w *World) Continue() jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Continue})
}

// Guide sends a `/guide` Action.
func (w *World) Guide(text string) jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Guide, Text: text})
}

// Impersonate sends an `/impersonate` Action.
func (w *World) Impersonate() jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Impersonate})
}

// Options sends an `/options` Action.
func (w *World) Options() jobspec.Reply {
	w.T.Helper()
	return w.Send(jobspec.Action{Kind: jobspec.Options})
}

// Retry asks for a Retry of the last Message that the page shows.
func (w *World) Retry() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Retry(context.Background(), w.ref(), w.Last())
}

// Retrigger asks for a Retrigger.
func (w *World) Retrigger() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Retrigger(context.Background(), w.ref(), w.Last())
}

// Rewrite sends a Rewrite request.
func (w *World) Rewrite(request string) jobspec.Reply {
	w.T.Helper()
	return w.Eng.Rewrite(context.Background(), w.ref(), w.Last(), request)
}

// AnotherDraft asks for another Draft of the last request.
func (w *World) AnotherDraft() jobspec.Reply {
	w.T.Helper()
	return w.Eng.AnotherDraft(context.Background(), w.ref(), w.Last())
}

// DraftShow shows a Draft.
func (w *World) DraftShow(d jobspec.DraftID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.DraftShow(context.Background(), w.ref(), w.Last(), d)
}

// DraftUse uses a Draft.
func (w *World) DraftUse(d jobspec.DraftID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.DraftUse(context.Background(), w.ref(), w.Last(), d)
}

// RemoveRequest removes a request and every later one of the active Swipe's chat.
func (w *World) RemoveRequest(id jobspec.RequestID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.RemoveChatRequest(context.Background(), w.ref(), w.Last(), id)
}

// ClearChat removes every request of the active Swipe's chat.
func (w *World) ClearChat() jobspec.Reply {
	w.T.Helper()
	return w.Eng.ClearChat(context.Background(), w.ref(), w.Last())
}

// Edit edits a Message.
func (w *World) Edit(m jobspec.MessageID, text string) jobspec.Reply {
	w.T.Helper()
	return w.Eng.Edit(context.Background(), w.ref(), m, text)
}

// Delete deletes the last Message.
func (w *World) Delete() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Delete(context.Background(), w.ref(), w.Last())
}

// SwitchSwipe switches the swipe of the last Message.
func (w *World) SwitchSwipe(n int) jobspec.Reply {
	w.T.Helper()
	return w.Eng.SwitchSwipe(context.Background(), w.ref(), w.Last(), n)
}

// ChangeRoom changes the Room of the last Message.
func (w *World) ChangeRoom(room jobspec.RoomID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.ChangeRoom(context.Background(), w.ref(), w.Last(), rules.RoomChoice{ExistingRoomID: room})
}

// Save saves the Display name of the Game of the page and its "Generate options after each
// narration".
func (w *World) Save(displayName string, optionsAfterNarration bool) jobspec.Reply {
	w.T.Helper()
	return w.Eng.SaveGameSettings(context.Background(), w.PageGame(), displayName, story.GameSettings{OptionsAlwaysOn: optionsAfterNarration})
}

// Autoplay starts a run. A nil cycles is the missing field.
func (w *World) Autoplay(cycles *int) jobspec.Reply {
	w.T.Helper()
	return w.Eng.StartAutoplay(context.Background(), w.ref(), cycles)
}

// Stop presses Stop.
func (w *World) Stop() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Stop(context.Background(), w.ref())
}

// Reset resets the Game of the page. The page is stale until its next Load.
func (w *World) Reset() jobspec.Reply {
	w.T.Helper()
	r, _ := w.Eng.Reset(context.Background(), w.ref())
	if r.Refusal == nil {
		w.mu.Lock()
		w.pageStale = true
		w.mu.Unlock()
	}
	return r
}

// SwitchGame switches the active Game from another page: this page goes on showing its Game.
func (w *World) SwitchGame(g jobspec.GameID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.SwitchGame(context.Background(), g)
}

// RemoveGame deletes a stored Game from another page.
func (w *World) RemoveGame(g jobspec.GameID) jobspec.Reply {
	w.T.Helper()
	return w.Eng.RemoveGame(context.Background(), g)
}

// Finish ends the Engine: it calls Close, and answers the model calls that still wait when Close
// does not come back. Call it when the scenario is done and its log is taken.
func (w *World) Finish() {
	if w.closed {
		return
	}
	w.closed = true
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Eng.Close()
	}()
	for range 50 {
		synctest.Wait()
		select {
		case <-done:
			return
		default:
		}
		for _, h := range w.Model.Pending("") {
			h.Default()
		}
		w.Clock.Advance(1 << 40)
	}
	w.T.Errorf("Close did not come back after the held model calls were answered")
}

func fieldsOf(kv ...any) map[string]any {
	out := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		out[fmt.Sprint(kv[i])] = kv[i+1]
	}
	return out
}

// Kill parks every later call that the design makes on the test doubles.
func (w *World) Kill() {
	w.Store.Kill()
	w.Model.Kill()
	w.Clock.Kill()
	w.Rec.Kill()
}
