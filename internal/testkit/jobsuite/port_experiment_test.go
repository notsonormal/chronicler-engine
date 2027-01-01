package jobsuite

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

// --- wrapper around the real jobspec.Store (jobsteps over memstore) ---

type realFault struct {
	op    Op
	game  jobspec.GameID
	err   error
	skip  int
	times int
	hits  int
}

type realFaultOpt func(*realFault)

func rForGame(id jobspec.GameID) realFaultOpt { return func(f *realFault) { f.game = id } }
func rWith(err error) realFaultOpt            { return func(f *realFault) { f.err = err } }
func rSkip(n int) realFaultOpt                { return func(f *realFault) { f.skip = n } }
func rTimes(n int) realFaultOpt               { return func(f *realFault) { f.times = n } }
func rOnce() realFaultOpt                     { return rTimes(1) }

type realStore struct {
	gate
	inner jobspec.Store
	mu    sync.Mutex
	faults []*realFault
	calls  int
}

var _ jobspec.Store = (*realStore)(nil)

func newRealStore(inner jobspec.Store) *realStore { return &realStore{inner: inner} }

func (s *realStore) Fail(op Op, opts ...realFaultOpt) *realFault {
	f := &realFault{op: op, times: -1}
	for _, o := range opts {
		o(f)
	}
	if f.err == nil {
		f.err = ErrInjected
		if op == OpSaveQuantifierResult {
			f.err = jobspec.ErrContradiction
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.faults = append(s.faults, f)
	return f
}

func (s *realStore) Clear(f *realFault) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.faults[:0]
	for _, x := range s.faults {
		if x != f {
			out = append(out, x)
		}
	}
	s.faults = out
}

func (s *realStore) Hits(f *realFault) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return f.hits
}

func (s *realStore) check(op Op, game jobspec.GameID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.faults {
		if f.op != op || (f.game != 0 && f.game != game) {
			continue
		}
		if f.skip > 0 {
			f.skip--
			continue
		}
		if f.times == 0 {
			continue
		}
		if f.times > 0 {
			f.times--
		}
		f.hits++
		return f.err
	}
	return nil
}

func wrapReadError(record jobspec.Record, err error) error {
	if errors.Is(err, jobspec.ErrNoRoom) {
		return err
	}
	return &jobspec.ReadError{Record: record, Err: err}
}

func (s *realStore) readCheck(ctx context.Context, op Op, record jobspec.Record, id jobspec.GameID) error {
	s.Pass()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.check(op, id); err != nil {
		return wrapReadError(record, err)
	}
	return nil
}

func (s *realStore) writeCheck(ctx context.Context, op Op, id jobspec.GameID) error {
	s.Pass()
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.check(op, id)
}

func (s *realStore) Game(ctx context.Context, id jobspec.GameID) (jobspec.Game, error) {
	if err := s.readCheck(ctx, ReadOp(jobspec.RecordGame), jobspec.RecordGame, id); err != nil {
		return jobspec.Game{}, err
	}
	return s.inner.Game(ctx, id)
}

func (s *realStore) Settings(ctx context.Context, id jobspec.GameID) (jobspec.Settings, error) {
	if err := s.readCheck(ctx, ReadOp(jobspec.RecordGame), jobspec.RecordGame, id); err != nil {
		return jobspec.Settings{}, err
	}
	return s.inner.Settings(ctx, id)
}

func (s *realStore) Story(ctx context.Context, id jobspec.GameID) (jobspec.Story, error) {
	if err := s.readCheck(ctx, ReadOp(jobspec.RecordStory), jobspec.RecordStory, id); err != nil {
		return nil, err
	}
	return s.inner.Story(ctx, id)
}

func (s *realStore) Dock(ctx context.Context, id jobspec.GameID) (jobspec.Dock, error) {
	if err := s.readCheck(ctx, ReadOp(jobspec.RecordDock), jobspec.RecordDock, id); err != nil {
		return jobspec.Dock{}, err
	}
	return s.inner.Dock(ctx, id)
}

func (s *realStore) Read(ctx context.Context, id jobspec.GameID, record jobspec.Record) error {
	if err := s.readCheck(ctx, ReadOp(record), record, id); err != nil {
		return err
	}
	return s.inner.Read(ctx, id, record)
}

func (s *realStore) Update(ctx context.Context, id jobspec.GameID, fn func(jobspec.Tx) error) error {
	s.Pass()
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.inner.Update(ctx, id, func(tx jobspec.Tx) error {
		if err := fn(&realTx{s: s, inner: tx}); err != nil {
			return err
		}
		return s.check(OpUpdate, id)
	})
}

func (s *realStore) SetRoom(ctx context.Context, id jobspec.GameID, choice rules.RoomChoice) error {
	if err := s.writeCheck(ctx, OpSetRoom, id); err != nil {
		return err
	}
	return s.inner.SetRoom(ctx, id, choice)
}

func (s *realStore) SaveSettings(ctx context.Context, id jobspec.GameID, displayName string, chosen story.GameSettings) error {
	if err := s.writeCheck(ctx, OpSaveSettings, id); err != nil {
		return err
	}
	return s.inner.SaveSettings(ctx, id, displayName, chosen)
}

func (s *realStore) SavePlayerChanges(ctx context.Context, id jobspec.GameID, edit jobspec.PlayerCardEdit) (bool, error) {
	if err := s.writeCheck(ctx, OpSavePlayerChanges, id); err != nil {
		return false, err
	}
	return s.inner.SavePlayerChanges(ctx, id, edit)
}

func (s *realStore) ResetPlayerField(ctx context.Context, id jobspec.GameID, reset jobspec.PlayerFieldReset) (bool, error) {
	if err := s.writeCheck(ctx, OpResetPlayerField, id); err != nil {
		return false, err
	}
	return s.inner.ResetPlayerField(ctx, id, reset)
}

func (s *realStore) SetCardChangeUndone(ctx context.Context, id jobspec.GameID, undo jobspec.CardChangeUndo) (bool, error) {
	if err := s.writeCheck(ctx, OpSetCardChangeUndone, id); err != nil {
		return false, err
	}
	return s.inner.SetCardChangeUndone(ctx, id, undo)
}

func (s *realStore) RecordCall(ctx context.Context, call jobspec.CallRecord) (int64, error) {
	if err := s.writeCheck(ctx, OpRecordCall, call.Game); err != nil {
		return 0, err
	}
	s.mu.Lock()
	s.calls++
	s.mu.Unlock()
	return s.inner.RecordCall(ctx, call)
}

func (s *realStore) Exists(ctx context.Context, id jobspec.GameID) (bool, error) {
	if err := s.writeCheck(ctx, OpInitial, 0); err != nil {
		return false, err
	}
	return s.inner.Exists(ctx, id)
}

func (s *realStore) Initial(ctx context.Context) (jobspec.GameID, bool, error) {
	if err := s.writeCheck(ctx, OpInitial, 0); err != nil {
		return 0, false, err
	}
	return s.inner.Initial(ctx)
}

func (s *realStore) SetInitial(ctx context.Context, id jobspec.GameID) error {
	if err := s.writeCheck(ctx, OpSetInitial, id); err != nil {
		return err
	}
	return s.inner.SetInitial(ctx, id)
}

func (s *realStore) Reset(ctx context.Context, id jobspec.GameID) (jobspec.GameID, error) {
	if err := s.writeCheck(ctx, OpReset, id); err != nil {
		return 0, err
	}
	return s.inner.Reset(ctx, id)
}

func (s *realStore) Delete(ctx context.Context, id jobspec.GameID) error {
	if err := s.writeCheck(ctx, OpDelete, id); err != nil {
		return err
	}
	return s.inner.Delete(ctx, id)
}

func (s *realStore) StoryHasText(ctx context.Context, id jobspec.GameID) (bool, error) {
	if err := s.readCheck(ctx, ReadOp(jobspec.RecordStory), jobspec.RecordStory, id); err != nil {
		return false, err
	}
	return s.inner.StoryHasText(ctx, id)
}

func (s *realStore) CheckStartState(ctx context.Context, id jobspec.GameID, validateRoom bool) (*world.World, error) {
	s.Pass()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if validateRoom {
		if err := s.check(ReadOp(jobspec.RecordStartState), id); err != nil {
			return nil, wrapReadError(jobspec.RecordStartState, err)
		}
	}
	return s.inner.CheckStartState(ctx, id, validateRoom)
}

func (s *realStore) CheckActiveRoom(ctx context.Context, id jobspec.GameID, worldSnap *world.World) error {
	if err := s.readCheck(ctx, ReadOp(jobspec.RecordStartState), jobspec.RecordStartState, id); err != nil {
		return err
	}
	return s.inner.CheckActiveRoom(ctx, id, worldSnap)
}

func (s *realStore) ReadyEvent(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, trigger ident.TriggerKey) (*jobspec.Fired, error) {
	if err := s.readCheck(ctx, ReadOp(jobspec.RecordGame), jobspec.RecordGame, id); err != nil {
		return nil, err
	}
	return s.inner.ReadyEvent(ctx, id, message, trigger)
}

type realTx struct {
	s     *realStore
	inner jobspec.Tx
}

var _ jobspec.Tx = (*realTx)(nil)

func (t *realTx) readCheck(ctx context.Context, record jobspec.Record, id jobspec.GameID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := t.s.check(ReadOp(record), id); err != nil {
		return wrapReadError(record, err)
	}
	return nil
}

func (t *realTx) writeCheck(ctx context.Context, op Op, id jobspec.GameID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return t.s.check(op, id)
}

func (t *realTx) Game(ctx context.Context, id jobspec.GameID) (jobspec.Game, error) {
	if err := t.readCheck(ctx, jobspec.RecordGame, id); err != nil {
		return jobspec.Game{}, err
	}
	return t.inner.Game(ctx, id)
}

func (t *realTx) Settings(ctx context.Context, id jobspec.GameID) (jobspec.Settings, error) {
	if err := t.readCheck(ctx, jobspec.RecordGame, id); err != nil {
		return jobspec.Settings{}, err
	}
	return t.inner.Settings(ctx, id)
}

func (t *realTx) Story(ctx context.Context, id jobspec.GameID) (jobspec.Story, error) {
	if err := t.readCheck(ctx, jobspec.RecordStory, id); err != nil {
		return nil, err
	}
	return t.inner.Story(ctx, id)
}

func (t *realTx) Dock(ctx context.Context, id jobspec.GameID) (jobspec.Dock, error) {
	if err := t.readCheck(ctx, jobspec.RecordDock, id); err != nil {
		return jobspec.Dock{}, err
	}
	return t.inner.Dock(ctx, id)
}

func (t *realTx) Read(ctx context.Context, id jobspec.GameID, record jobspec.Record) error { return nil }

func (t *realTx) SetFailure(ctx context.Context, id jobspec.GameID, line *jobspec.FailureLine) error {
	op := OpSetFailure
	if line == nil {
		op = OpClearFailure
	}
	if err := t.writeCheck(ctx, op, id); err != nil {
		return err
	}
	return t.inner.SetFailure(ctx, id, line)
}

func (t *realTx) SaveText(ctx context.Context, id jobspec.GameID, meta jobspec.WriteMeta, staged []jobspec.MemoryChunk, worldSnap *world.World, entries ...jobspec.StoryEntry) ([]jobspec.MessageID, error) {
	if err := t.writeCheck(ctx, OpSaveText, id); err != nil {
		return nil, err
	}
	return t.inner.SaveText(ctx, id, meta, staged, worldSnap, entries...)
}

func (t *realTx) AddSwipe(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, staged []jobspec.MemoryChunk, worldSnap *world.World, text string, llmMessageID *int64, cutFloor jobspec.CutFloor) error {
	if err := t.writeCheck(ctx, OpAddSwipe, id); err != nil {
		return err
	}
	return t.inner.AddSwipe(ctx, id, message, staged, worldSnap, text, llmMessageID, cutFloor)
}

func (t *realTx) AddEvent(ctx context.Context, id jobspec.GameID, worldSnap *world.World, fired *jobspec.Fired, text string, llmMessageID *int64, cutFloor jobspec.CutFloor) error {
	if err := t.writeCheck(ctx, OpAddEvent, id); err != nil {
		return err
	}
	return t.inner.AddEvent(ctx, id, worldSnap, fired, text, llmMessageID, cutFloor)
}

func (t *realTx) SaveQuantifierResult(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, result jobspec.QuantifierResult, allowEvent bool, cutFloor jobspec.CutFloor) (*jobspec.Fired, error) {
	if err := t.writeCheck(ctx, OpSaveQuantifierResult, id); err != nil {
		return nil, err
	}
	return t.inner.SaveQuantifierResult(ctx, id, message, result, allowEvent, cutFloor)
}

func (t *realTx) SetDock(ctx context.Context, id jobspec.GameID, dock jobspec.Dock) error {
	if err := t.writeCheck(ctx, OpSetDock, id); err != nil {
		return err
	}
	return t.inner.SetDock(ctx, id, dock)
}

func (t *realTx) SwitchSwipe(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, swipe int) error {
	if err := t.writeCheck(ctx, OpSwitchSwipe, id); err != nil {
		return err
	}
	return t.inner.SwitchSwipe(ctx, id, message, swipe)
}

func (t *realTx) DeleteLast(ctx context.Context, id jobspec.GameID) error {
	if err := t.writeCheck(ctx, OpDeleteLast, id); err != nil {
		return err
	}
	return t.inner.DeleteLast(ctx, id)
}

func (t *realTx) ShowDraft(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, draft jobspec.DraftID) error {
	if err := t.writeCheck(ctx, OpShowDraft, id); err != nil {
		return err
	}
	return t.inner.ShowDraft(ctx, id, message, draft)
}

func (t *realTx) RemoveChatRequest(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, request jobspec.RequestID) error {
	if err := t.writeCheck(ctx, OpRemoveChatRequest, id); err != nil {
		return err
	}
	return t.inner.RemoveChatRequest(ctx, id, message, request)
}

func (t *realTx) DraftUse(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, draft jobspec.DraftID, worldSnap *world.World) error {
	if err := t.writeCheck(ctx, OpDraftUse, id); err != nil {
		return err
	}
	return t.inner.DraftUse(ctx, id, message, draft, worldSnap)
}

func (t *realTx) AddChatRequest(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, text string) error {
	if err := t.writeCheck(ctx, OpAddChatRequest, id); err != nil {
		return err
	}
	return t.inner.AddChatRequest(ctx, id, message, text)
}

func (t *realTx) StoreDraft(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, text string, llmMessageID *int64) (jobspec.DraftID, error) {
	if err := t.writeCheck(ctx, OpStoreDraft, id); err != nil {
		return 0, err
	}
	return t.inner.StoreDraft(ctx, id, message, text, llmMessageID)
}

func (t *realTx) SaveMemory(ctx context.Context, id jobspec.GameID, chunk jobspec.MemoryChunk) error {
	if err := t.writeCheck(ctx, OpSaveMemory, id); err != nil {
		return err
	}
	return t.inner.SaveMemory(ctx, id, chunk)
}

func (t *realTx) Edit(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, text string) error {
	if err := t.writeCheck(ctx, OpEdit, id); err != nil {
		return err
	}
	return t.inner.Edit(ctx, id, message, text)
}

// --- minimal world on the real path ---

type portWorld struct {
	T        *testing.T
	Mem      ports.Store
	Store    *realStore
	Eng      *jobs.Engine
	Model    *Model
	Clock    *Clock
	Rec      *recorder
	Ledger   *revision.Ledger
	Games    [2]jobspec.GameID
	pageGame jobspec.GameID
}

func newPortWorld(t *testing.T) *portWorld {
	t.Helper()
	clock := NewClock()
	mem, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	svc := games.New(mem, clock, nil, nil)
	ctx := t.Context()
	a, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	if err := mem.SetInitialGame(ctx, a); err != nil {
		t.Fatal(err)
	}
	rec := newRecorder()
	ledger := revision.New(nil)
	steps := jobsteps.New(mem, nil, clock, func(string) string { return "" }, nil)
	st := newRealStore(steps.Store())
	model := NewModel()
	eng := jobs.New(jobspec.Deps{
		Store: st, Model: model, Clock: clock, StoryMemory: steps.StoryMemory(),
		Ledger: ledger, Observer: rec,
	})
	rec.Harness(jobspec.ActStart, fieldsOf(
		jobspec.FieldGames, []string{a.String(), b.String()},
		jobspec.FieldActive, a.String(),
		jobspec.FieldToggles, []bool{false, false}))
	return &portWorld{T: t, Mem: mem, Store: st, Eng: eng, Model: model, Clock: clock, Rec: rec, Ledger: ledger, Games: [2]jobspec.GameID{a, b}, pageGame: a}
}

func (w *portWorld) Settle() { synctest.Wait() }

func (w *portWorld) typing(text string) {
	w.Rec.Harness(jobspec.ActTyping, fieldsOf(jobspec.FieldGame, w.pageGame.String()))
}

func (w *portWorld) send(a jobspec.Action) jobspec.Reply {
	w.T.Helper()
	if a.Kind != jobspec.Continue {
		w.typing(a.Text)
	}
	return w.Eng.Send(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: w.pageGame}, a)
}

func (w *portWorld) Typed(text string) jobspec.Reply {
	w.T.Helper()
	return w.send(jobspec.Action{Kind: jobspec.Typed, Text: text})
}

func (w *portWorld) Impersonate() jobspec.Reply {
	w.T.Helper()
	return w.send(jobspec.Action{Kind: jobspec.Impersonate})
}

func (w *portWorld) Stop() jobspec.Reply {
	w.T.Helper()
	return w.Eng.Stop(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: w.pageGame})
}

func (w *portWorld) A() jobspec.GameID { return w.Games[0] }

func (w *portWorld) Held(role jobspec.Role) *Held {
	w.T.Helper()
	p := w.Model.Pending(role)
	if len(p) != 1 {
		w.T.Fatalf("want one held %s call, got %d", role, len(p))
	}
	return p[0]
}

func (w *portWorld) NoHeld() {
	w.T.Helper()
	if p := w.Model.Pending(""); len(p) != 0 {
		w.T.Errorf("%d model calls still wait, the first is a %s call", len(p), p[0].Role)
	}
}

func (w *portWorld) kinds(g jobspec.GameID) string {
	w.T.Helper()
	st, err := w.Store.inner.Story(context.Background(), g)
	if err != nil {
		w.T.Fatalf("story of %s: %v", g, err)
	}
	parts := make([]string, len(st))
	for i, m := range st {
		parts[i] = shortKind(m.Kind)
	}
	return strings.Join(parts, " ")
}

func (w *portWorld) Kinds(g jobspec.GameID, want string) {
	w.T.Helper()
	if got := w.kinds(g); got != want {
		w.T.Errorf("story of %s: want %q, got %q", g, want, got)
	}
}

func (w *portWorld) Accepted(what string, r jobspec.Reply) {
	w.T.Helper()
	if r.Refusal != nil {
		w.T.Errorf("%s: want accepted, got %d %s %q", what, r.Refusal.Status, r.Refusal.Reason, r.Refusal.Lines)
	}
}

func (w *portWorld) Refused(what string, r jobspec.Reply, status int, reason jobspec.Reason, lines ...string) {
	w.T.Helper()
	if r.Refusal == nil {
		w.T.Errorf("%s: want refused %d %s, got accepted", what, status, reason)
		return
	}
	f := r.Refusal
	if f.Status != status || f.Reason != reason {
		w.T.Errorf("%s: want %d %s, got %d %s %q", what, status, reason, f.Status, f.Reason, f.Lines)
	}
	for i, want := range lines {
		if want == "" {
			continue
		}
		if i >= len(f.Lines) || f.Lines[i] != want {
			w.T.Errorf("%s: line %d want %q, got %q", what, i+1, want, f.Lines)
		}
	}
}

func (w *portWorld) FailureKind(g jobspec.GameID, kind jobspec.FailKind) {
	w.T.Helper()
	line, ok := w.Eng.Failure(context.Background(), g)
	if !ok || line.Kind != kind {
		w.T.Errorf("failure line of %d: want kind %s, got %s line %q (%v)", g, kind, line.Kind, line.Line, ok)
	}
}

func (w *portWorld) Idle(g jobspec.GameID) {
	w.T.Helper()
	s := w.Eng.Status(context.Background(), g)
	if s.State != jobspec.StatusIdle || s.Label != jobspec.LabelReady {
		w.T.Errorf("status of %s: want idle %q, got %s %q (busy %v send held %v)", g, jobspec.LabelReady, s.State, s.Label, s.Busy, s.SendHeld)
	}
	if s.Busy || s.SendHeld {
		w.T.Errorf("status of %s: idle but busy %v, send held %v", g, s.Busy, s.SendHeld)
	}
	if _, ok := w.Eng.Failure(context.Background(), g); ok {
		w.T.Errorf("%s: an idle Game has a failure line", g)
	}
}

func (w *portWorld) Thinking(g jobspec.GameID, step jobspec.Step, label string) {
	w.T.Helper()
	s := w.Eng.Status(context.Background(), g)
	if s.State != jobspec.StatusThinking || s.Label != label || s.Step != step || !s.Busy || !s.SendHeld {
		w.T.Errorf("status of %s: want thinking step %s label %q busy and send held, got %+v", g, step, label, s)
	}
}

func (w *portWorld) Revision() jobspec.Revision { return jobspec.Revision(w.Ledger.Revision()) }

func (w *portWorld) Calls() int {
	w.Store.mu.Lock()
	defer w.Store.mu.Unlock()
	return w.Store.calls
}

// Finish mirrors jobsuite.World.Finish.
func (w *portWorld) Finish() {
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

// --- ported scenarios ---

// flow_failure.go:102 room_that_does_not_exist_and_save_failure_store_nothing
func scenarioRoomMissingAndSaveFailure(w *portWorld) {
	g := w.A()
	room := w.Store.Fail(ReadOp(jobspec.RecordStartState), rWith(jobspec.ErrNoRoom))
	r := w.Typed("go")
	if r.Refusal != nil {
		w.Refused("Action go", r, 500, jobspec.ReasonFailed, missing(jobspec.RecordStartState))
		w.Settle()
		w.Kinds(g, "Narr")
		if calls := len(w.Model.CallsOf(jobspec.RoleNarrator)); calls != 0 {
			w.T.Errorf("calls of Narrator: want 0, got %d", calls)
		}
		w.FailureKind(g, jobspec.FailRoom)
	} else {
		w.Settle()
		if w.Store.Hits(room) == 0 {
			w.T.Errorf("the start state read did not fail")
		}
		w.FailureKind(g, jobspec.FailRoom)
		w.Kinds(g, "Narr")
	}
	w.Store.Clear(room)
	w.Store.Fail(OpSaveText, rOnce())
	r = w.Typed("go")
	w.Accepted("Action go", r)
	w.Settle()
	w.FailureKind(g, jobspec.FailSave)
	w.Kinds(g, "Narr")
}

// send_send.go:146 impersonate_label
func scenarioImpersonateLabel(w *portWorld) {
	w.Model.HoldNext(jobspec.RoleNarrator)
	w.Accepted("/impersonate", w.Impersonate())
	w.Settle()
	w.Thinking(w.A(), jobspec.StepWrite, jobspec.LabelImpersonate)
}

// send_stop.go:29 stop_narrator_of_an_action_cancelled
func scenarioStopNarratorCancelled(w *portWorld) {
	g := w.A()
	w.Model.Next(jobspec.RoleNarrator, Plan{Hold: true})
	w.Accepted("Action", w.Typed("go north"))
	w.Settle()
	w.Held(jobspec.RoleNarrator)
	w.Accepted("Stop", w.Stop())
	w.Settle()
	w.Idle(g)
	kinds := w.kinds(g)
	rev := w.Revision()
	calls := w.Calls()
	w.NoHeld()
	if n := w.Rec.Count(jobspec.ActLateAnswer); n != 1 {
		w.T.Errorf("the ended Job reported LateAnswer %d times, want once", n)
	}
	if got := w.kinds(g); got != kinds {
		w.T.Errorf("the late answer changed the story from %q to %q", kinds, got)
	}
	if got := w.Revision(); got != rev {
		w.T.Errorf("the late answer moved the revision from %d to %d", rev, got)
	}
	if got := w.Calls(); got != calls {
		w.T.Errorf("the late answer recorded %d calls", got-calls)
	}
	w.Idle(g)
	w.Kinds(g, "Narr")
}

func runPort(t *testing.T, fn func(*portWorld)) (log []byte, problems []string) {
	t.Helper()
	start := time.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		synctest.Test(t, func(t *testing.T) {
			w := newPortWorld(t)
			defer func() {
				log = w.Rec.Log()
				problems = w.Rec.Problems()
				w.Finish()
			}()
			fn(w)
			w.Settle()
		})
	}()
	<-done
	t.Logf("elapsed %s", time.Since(start))
	return log, problems
}

func TestPortExperiment(t *testing.T) {
	batch := &tlc.Batch{}
	cases := []struct {
		name string
		run  func(*portWorld)
	}{
		{"room_that_does_not_exist_and_save_failure_store_nothing", scenarioRoomMissingAndSaveFailure},
		{"impersonate_label", scenarioImpersonateLabel},
		{"stop_narrator_of_an_action_cancelled", scenarioStopNarratorCancelled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			log, problems := runPort(t, tc.run)
			for _, p := range problems {
				t.Errorf("the Observer contract: %s", p)
			}
			if log != nil {
				batch.Add(tc.name, log)
			}
		})
	}
	t.Run("TLC", func(t *testing.T) {
		refused, err := batch.Check("port")
		if err != nil {
			t.Fatalf("TLC could not check the logs: %v", err)
		}
		t.Logf("TLC checked %d logs, refused %d", batch.Len(), len(refused))
		for _, r := range refused {
			t.Errorf("TLC REFUSED %s", r)
		}
	})
}

// send_send.go:61 step_labels_and_pending_row
func scenarioStepLabelsAndPendingRow(w *portWorld) {
	g := w.A()
	w.Model.HoldNext(jobspec.RoleNarrator)
	w.Model.HoldNext(jobspec.RoleQuantifier)
	w.Accepted("Action", w.Typed("look"))
	w.Settle()
	w.Thinking(g, jobspec.StepWrite, jobspec.LabelNarration)
	if text, ok := w.Eng.Pending(context.Background(), g); !ok || text != "look" {
		w.T.Errorf("pending row: %q %v, want the typed Input", text, ok)
	}
	w.Kinds(g, "Narr")
	w.Held(jobspec.RoleNarrator).Text("A long night.")
	w.Settle()
	w.Thinking(g, jobspec.StepQuantify, jobspec.LabelQuantifier)
	if _, ok := w.Eng.Pending(context.Background(), g); ok {
		w.T.Errorf("pending row after the text save")
	}
	w.Kinds(g, "Narr Input Narr")
	w.Held(jobspec.RoleQuantifier).Default()
	w.Settle()
	w.Idle(g)
	s := w.Eng.Status(context.Background(), w.Games[1])
	if s.State != jobspec.StatusIdle || s.Label != jobspec.LabelReady {
		w.T.Errorf("status of %d: want idle %q, got %s %q", w.Games[1], jobspec.LabelReady, s.State, s.Label)
	}
}

func TestPortExperimentStepLabels(t *testing.T) {
	_, problems := runPort(t, scenarioStepLabelsAndPendingRow)
	for _, p := range problems {
		t.Errorf("the Observer contract: %s", p)
	}
}

// TestDoubleTiming times the same scenarios on the current double.
func TestDoubleTiming(t *testing.T) {
	cases := []struct{ group, name string }{
		{"Failure", "room_that_does_not_exist_and_save_failure_store_nothing"},
		{"Send", "impersonate_label"},
		{"Stop", "stop_narrator_of_an_action_cancelled"},
	}
	for _, tc := range cases {
		t.Run(tc.group+"/"+tc.name, func(t *testing.T) {
			for _, g := range groups() {
				if g.Name != tc.group {
					continue
				}
				for _, sc := range g.Scenarios {
					if sc.Name != tc.name {
						continue
					}
					start := time.Now()
					runScenario(t, func(d jobspec.Deps) jobspec.Engine { return jobs.New(d) }, &tlc.Batch{}, g.Name+"/"+sc.Name, sc, defaultScenarioTimeout)
					t.Logf("elapsed %s", time.Since(start))
				}
			}
		})
	}
}
