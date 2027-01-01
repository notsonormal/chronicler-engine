package jobsuite

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type Op string

// OpUpdate faults the commit of a whole Update.
const (
	// OpSetFailure is the write of a failure line (R38). The clear of a line, SetFailure(nil), is
	// OpClearFailure: R38 says only that a line cannot be saved, and the spec has no failed clear.
	OpSetFailure           Op = "SetFailure"
	OpClearFailure         Op = "ClearFailure"
	OpSaveText             Op = "SaveText"
	OpAddSwipe             Op = "AddSwipe"
	OpAddEvent             Op = "AddEvent"
	OpSaveQuantifierResult Op = "SaveQuantifierResult"
	OpSetDock              Op = "SetDock"
	OpSwitchSwipe          Op = "SwitchSwipe"
	OpDeleteLast           Op = "DeleteLast"
	OpShowDraft            Op = "ShowDraft"
	OpDraftUse             Op = "DraftUse"
	OpAddChatRequest       Op = "AddChatRequest"
	OpRemoveChatRequest    Op = "RemoveChatRequest"
	OpStoreDraft           Op = "StoreDraft"
	OpSaveMemory           Op = "SaveMemory"
	OpSaveSettings         Op = "SaveSettings"
	OpSavePlayerChanges    Op = "SavePlayerChanges"
	OpResetPlayerField     Op = "ResetPlayerField"
	OpSetCardChangeUndone  Op = "SetCardChangeUndone"
	OpEdit                 Op = "Edit"
	OpSetRoom              Op = "SetRoom"
	OpUpdate               Op = "Update"
	OpRecordCall           Op = "RecordCall"
	OpInitial              Op = "Initial"
	OpSetInitial           Op = "SetInitial"
	OpReset                Op = "Reset"
	OpDelete               Op = "Delete"
)

func ReadOp(r jobspec.Record) Op { return Op("read " + string(r)) }

var ErrInjected = errors.New("injected store failure")

var ErrNotStored = errors.New("the Game is not stored")

type Fault struct {
	op    Op
	game  jobspec.GameID
	err   error
	skip  int
	times int // -1: no limit
	hits  int
	reg   *faultRegistry
}

type FaultOpt func(*Fault)

func ForGame(id jobspec.GameID) FaultOpt { return func(f *Fault) { f.game = id } }

// A read answers the error inside a *jobspec.ReadError, except jobspec.ErrNoRoom, which a read
// answers as it is.
func With(err error) FaultOpt { return func(f *Fault) { f.err = err } }

func Skip(n int) FaultOpt { return func(f *Fault) { f.skip = n } }

func Times(n int) FaultOpt { return func(f *Fault) { f.times = n } }

func Once() FaultOpt { return Times(1) }

func (f *Fault) Clear() {
	f.reg.mu.Lock()
	defer f.reg.mu.Unlock()
	f.reg.faults = slices.DeleteFunc(f.reg.faults, func(x *Fault) bool { return x == f })
}

func (f *Fault) Hits() int {
	f.reg.mu.Lock()
	defer f.reg.mu.Unlock()
	return f.hits
}

type faultRegistry struct {
	mu     sync.Mutex
	faults []*Fault
}

func (r *faultRegistry) fail(op Op, opts ...FaultOpt) *Fault {
	f := &Fault{op: op, times: -1, reg: r}
	for _, o := range opts {
		o(f)
	}
	if f.err == nil {
		f.err = ErrInjected
		if op == OpSaveQuantifierResult {
			f.err = jobspec.ErrContradiction
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.faults = append(r.faults, f)
	return f
}

func (r *faultRegistry) check(op Op, game jobspec.GameID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, f := range r.faults {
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

// realStore wraps a real jobspec.Store with failure injection and gate pause points only.
type realStore struct {
	gate
	faultRegistry
	realReader
	inner jobspec.Store
}

var _ jobspec.Store = (*realStore)(nil)

func newRealStore(inner jobspec.Store) *realStore {
	s := &realStore{inner: inner}
	s.realReader = realReader{s: s, inner: inner, pass: true}
	return s
}

func (s *realStore) Fail(op Op, opts ...FaultOpt) *Fault {
	return s.fail(op, opts...)
}

func (s *realStore) writeCheck(ctx context.Context, op Op, id jobspec.GameID) error {
	s.Pass()
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.check(op, id)
}

func (s *realStore) Update(ctx context.Context, id jobspec.GameID, fn func(jobspec.Tx) error) error {
	s.Pass()
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.inner.Update(ctx, id, func(tx jobspec.Tx) error {
		wrapped := &realTx{
			s:          s,
			inner:      tx,
			realReader: realReader{s: s, inner: tx, pass: false},
		}
		if err := fn(wrapped); err != nil {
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
	if err := s.readCheck(ctx, jobspec.RecordStory, id); err != nil {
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
	if err := s.readCheck(ctx, jobspec.RecordStartState, id); err != nil {
		return err
	}
	return s.inner.CheckActiveRoom(ctx, id, worldSnap)
}

func (s *realStore) ReadyEvent(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, trigger ident.TriggerKey) (*jobspec.Fired, error) {
	if err := s.readCheck(ctx, jobspec.RecordGame, id); err != nil {
		return nil, err
	}
	return s.inner.ReadyEvent(ctx, id, message, trigger)
}

type realReader struct {
	s     *realStore
	inner jobspec.Reader
	pass  bool
}

func (r *realReader) readCheck(ctx context.Context, record jobspec.Record, id jobspec.GameID) error {
	if r.pass {
		r.s.Pass()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.s.check(ReadOp(record), id); err != nil {
		return wrapReadError(record, err)
	}
	return nil
}

func (r *realReader) Game(ctx context.Context, id jobspec.GameID) (jobspec.Game, error) {
	if err := r.readCheck(ctx, jobspec.RecordGame, id); err != nil {
		return jobspec.Game{}, err
	}
	return r.inner.Game(ctx, id)
}

func (r *realReader) Settings(ctx context.Context, id jobspec.GameID) (jobspec.Settings, error) {
	if err := r.readCheck(ctx, jobspec.RecordGame, id); err != nil {
		return jobspec.Settings{}, err
	}
	return r.inner.Settings(ctx, id)
}

func (r *realReader) Story(ctx context.Context, id jobspec.GameID) (jobspec.Story, error) {
	if err := r.readCheck(ctx, jobspec.RecordStory, id); err != nil {
		return nil, err
	}
	return r.inner.Story(ctx, id)
}

func (r *realReader) Dock(ctx context.Context, id jobspec.GameID) (jobspec.Dock, error) {
	if err := r.readCheck(ctx, jobspec.RecordDock, id); err != nil {
		return jobspec.Dock{}, err
	}
	return r.inner.Dock(ctx, id)
}

func (r *realReader) Read(ctx context.Context, id jobspec.GameID, record jobspec.Record) error {
	if err := r.readCheck(ctx, record, id); err != nil {
		return err
	}
	return r.inner.Read(ctx, id, record)
}

type realTx struct {
	realReader
	s     *realStore
	inner jobspec.Tx
}

var _ jobspec.Tx = (*realTx)(nil)

func (t *realTx) writeCheck(ctx context.Context, op Op, id jobspec.GameID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return t.s.check(op, id)
}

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
