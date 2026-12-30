package jobsuite

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Op names a read or a write of the Store, for fault injection. A read is ReadOp(record). A
// write has the name of its method.
type Op string

// The writes that a fault can name. Update is the commit of a whole Update.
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
	OpEdit                 Op = "Edit"
	OpSetRoom              Op = "SetRoom"
	OpUpdate               Op = "Update"
	OpRecordCall           Op = "RecordCall"
	OpActive               Op = "Active"
	OpSetActive            Op = "SetActive"
	OpReset                Op = "Reset"
	OpDelete               Op = "Delete"
)

func ReadOp(r jobspec.Record) Op { return Op("read " + string(r)) }

var ErrInjected = errors.New("injected store failure")

var ErrNotStored = errors.New("the Game is not stored")

// A fault stays until Clear.
type Fault struct {
	op    Op
	game  jobspec.GameID
	err   error
	skip  int
	times int // -1: no limit
	hits  int
	s     *Store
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
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.faults = slices.DeleteFunc(f.s.faults, func(x *Fault) bool { return x == f })
}

func (f *Fault) Hits() int {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	return f.hits
}

type draftRec struct {
	id   jobspec.DraftID
	text string
	used bool
}

type requestRec struct {
	id     jobspec.RequestID
	text   string
	drafts []*draftRec
	shown  int
}

type swipeRec struct {
	text     string
	room     jobspec.RoomID
	present  []string
	analysed bool
	fired    *jobspec.Fired
	done     []story.CompletedObjective
	chat     []*requestRec
}

type messageRec struct {
	id     jobspec.MessageID
	kind   jobspec.StoryKind
	swipes []*swipeRec
	active int
}

type gameRec struct {
	id         jobspec.GameID
	settings   jobspec.Settings
	failure    *jobspec.FailureLine
	story      []*messageRec
	dock       jobspec.Dock
	memory     []string
	memCovered int
}

func (g *gameRec) clone() *gameRec {
	c := *g
	c.story = make([]*messageRec, len(g.story))
	for i, m := range g.story {
		mc := *m
		mc.swipes = make([]*swipeRec, len(m.swipes))
		for j, s := range m.swipes {
			sc := *s
			sc.present = slices.Clone(s.present)
			sc.chat = make([]*requestRec, len(s.chat))
			for k, r := range s.chat {
				rc := *r
				rc.drafts = make([]*draftRec, len(r.drafts))
				for l, d := range r.drafts {
					dc := *d
					rc.drafts[l] = &dc
				}
				sc.chat[k] = &rc
			}
			mc.swipes[j] = &sc
		}
		c.story[i] = &mc
	}
	c.dock.Offered = slices.Clone(g.dock.Offered)
	c.memory = slices.Clone(g.memory)
	return &c
}

// Store is the Store in memory. One mutex orders everything, an Update included, so a design that
// holds a Tx across a wait blocks every other Game; a design does not.
type Store struct {
	gate
	mu        sync.Mutex
	games     map[jobspec.GameID]*gameRec
	active    jobspec.GameID
	hasActive bool
	seq       int
	calls     []jobspec.CallRecord
	faults    []*Fault
	updates   int
}

var _ jobspec.Store = (*Store)(nil)

// lock is the lock that a call of the design takes. It never comes back once the World is killed.
func (s *Store) lock() {
	s.Pass()
	s.mu.Lock()
}

func NewStore() *Store {
	return &Store{games: map[jobspec.GameID]*gameRec{}}
}

func (s *Store) AddGame(name string, optionsAfterNarration bool) jobspec.GameID {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.newGame(jobspec.Settings{Name: name, OptionsAfterNarration: optionsAfterNarration})
	if !s.hasActive {
		s.active, s.hasActive = g.id, true
	}
	return g.id
}

func (s *Store) nextID() int64 {
	s.seq++
	return int64(s.seq)
}

func (s *Store) newGame(settings jobspec.Settings) *gameRec {
	g := &gameRec{id: jobspec.GameID(s.nextID()), settings: settings}
	g.story = []*messageRec{s.newMessage(jobspec.KindNarration, "The opening Narration.")}
	s.games[g.id] = g
	return g
}

func (s *Store) newMessage(kind jobspec.StoryKind, text string) *messageRec {
	return &messageRec{id: jobspec.MessageID(s.nextID()), kind: kind, swipes: []*swipeRec{{text: text}}}
}

func (s *Store) Fail(op Op, opts ...FaultOpt) *Fault {
	f := &Fault{op: op, times: -1, s: s}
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

// The mutex is held.
func (s *Store) check(op Op, game jobspec.GameID) error {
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

func (s *Store) readErr(record jobspec.Record, err error) error {
	if errors.Is(err, jobspec.ErrNoRoom) {
		return err
	}
	return &jobspec.ReadError{Record: record, Err: err}
}

func (s *Store) game(id jobspec.GameID) (*gameRec, error) {
	g, ok := s.games[id]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrNotStored, id)
	}
	return g, nil
}

// A Tx reads the copy that its Update works on in g; a Store read has nil g.
func (s *Store) read(ctx context.Context, id jobspec.GameID, record jobspec.Record, g *gameRec, get func(*gameRec)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.check(ReadOp(record), id); err != nil {
		return s.readErr(record, err)
	}
	if g == nil {
		var err error
		if g, err = s.game(id); err != nil {
			return s.readErr(record, err)
		}
	}
	get(g)
	return nil
}

func (g *gameRec) view() jobspec.Game { return jobspec.Game{ID: g.id, Failure: g.failure} }

func (g *gameRec) messages() jobspec.Story {
	out := make(jobspec.Story, len(g.story))
	for i, m := range g.story {
		msg := jobspec.Message{
			ID: m.id, Kind: m.kind, Swipes: len(m.swipes), Active: m.active + 1,
			HasEvent: m.swipes[m.active].fired != nil,
		}
		for _, r := range m.swipes[m.active].chat {
			req := jobspec.RewriteRequest{ID: r.id, Text: r.text}
			for _, d := range r.drafts {
				req.Drafts = append(req.Drafts, jobspec.Draft{ID: d.id, Text: d.text, Used: d.used})
			}
			msg.Chat = append(msg.Chat, req)
		}
		out[i] = msg
	}
	return out
}

// reader is the read side of the Store and of a Tx. A Store reads under its mutex, a Tx reads the
// copy that its Update works on.
type reader struct {
	s  *Store
	g  *gameRec
	mu bool // true: lock the mutex around each read
}

func (r reader) do(fn func() error) error {
	if r.mu {
		r.s.lock()
		defer r.s.mu.Unlock()
	}
	return fn()
}

func (r reader) Game(ctx context.Context, id jobspec.GameID) (out jobspec.Game, err error) {
	err = r.do(func() error {
		return r.s.read(ctx, id, jobspec.RecordGame, r.g, func(g *gameRec) { out = g.view() })
	})
	return out, err
}

func (r reader) Settings(ctx context.Context, id jobspec.GameID) (out jobspec.Settings, err error) {
	err = r.do(func() error {
		return r.s.read(ctx, id, jobspec.RecordGame, r.g, func(g *gameRec) { out = g.settings })
	})
	return out, err
}

func (r reader) Story(ctx context.Context, id jobspec.GameID) (out jobspec.Story, err error) {
	err = r.do(func() error {
		return r.s.read(ctx, id, jobspec.RecordStory, r.g, func(g *gameRec) { out = g.messages() })
	})
	return out, err
}

func (r reader) Dock(ctx context.Context, id jobspec.GameID) (out jobspec.Dock, err error) {
	err = r.do(func() error {
		return r.s.read(ctx, id, jobspec.RecordDock, r.g, func(g *gameRec) {
			out = jobspec.Dock{Offered: slices.Clone(g.dock.Offered), Failure: g.dock.Failure}
		})
	})
	return out, err
}

func (r reader) Read(ctx context.Context, id jobspec.GameID, record jobspec.Record) error {
	return r.do(func() error { return r.s.read(ctx, id, record, r.g, func(*gameRec) {}) })
}

func (s *Store) Game(ctx context.Context, id jobspec.GameID) (jobspec.Game, error) {
	return reader{s: s, mu: true}.Game(ctx, id)
}

func (s *Store) Settings(ctx context.Context, id jobspec.GameID) (jobspec.Settings, error) {
	return reader{s: s, mu: true}.Settings(ctx, id)
}

func (s *Store) Story(ctx context.Context, id jobspec.GameID) (jobspec.Story, error) {
	return reader{s: s, mu: true}.Story(ctx, id)
}

func (s *Store) Dock(ctx context.Context, id jobspec.GameID) (jobspec.Dock, error) {
	return reader{s: s, mu: true}.Dock(ctx, id)
}

func (s *Store) Read(ctx context.Context, id jobspec.GameID, record jobspec.Record) error {
	return reader{s: s, mu: true}.Read(ctx, id, record)
}

func (s *Store) StoryHasText(ctx context.Context, id jobspec.GameID) (bool, error) {
	s.lock()
	defer s.mu.Unlock()
	var has bool
	err := s.read(ctx, id, jobspec.RecordStory, nil, func(g *gameRec) {
		for _, m := range g.story {
			if m.active >= 0 && m.active < len(m.swipes) && strings.TrimSpace(m.swipes[m.active].text) != "" {
				has = true
				return
			}
		}
	})
	return has, err
}

func (s *Store) CheckStartState(ctx context.Context, id jobspec.GameID, validateRoom bool) (any, error) {
	if !validateRoom {
		return nil, nil
	}
	return nil, s.Read(ctx, id, jobspec.RecordStartState)
}

func (s *Store) CheckActiveRoom(ctx context.Context, id jobspec.GameID, _ any) error {
	return s.Read(ctx, id, jobspec.RecordStartState)
}

func (s *Store) Update(ctx context.Context, id jobspec.GameID, fn func(jobspec.Tx) error) error {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	g, err := s.game(id)
	if err != nil {
		return err
	}
	tx := &tx{reader: reader{s: s, g: g.clone()}, id: id}
	if err := fn(tx); err != nil {
		return err
	}
	if err := s.check(OpUpdate, id); err != nil {
		return err
	}
	if _, still := s.games[id]; !still {
		return fmt.Errorf("%w: %d", ErrNotStored, id)
	}
	s.games[id] = tx.g
	s.updates++
	return nil
}

type tx struct {
	reader
	id jobspec.GameID
}

func (t *tx) write(ctx context.Context, id jobspec.GameID, op Op) (*gameRec, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if id != t.id {
		return nil, fmt.Errorf("a Tx of %d wrote to %d", t.id, id)
	}
	if err := t.s.check(op, id); err != nil {
		return nil, err
	}
	return t.g, nil
}

func (g *gameRec) messageIndex(id jobspec.MessageID) (int, *messageRec, error) {
	for i, m := range g.story {
		if m.id == id {
			return i, m, nil
		}
	}
	return -1, nil, fmt.Errorf("no Message %d", id)
}

func (g *gameRec) message(id jobspec.MessageID) (*messageRec, error) {
	_, m, err := g.messageIndex(id)
	return m, err
}

func (g *gameRec) clampMemory(idx int) {
	if g.memCovered > idx {
		g.memCovered = idx
	}
}

func (g *gameRec) emptyDock() { g.dock = jobspec.Dock{} }

func (t *tx) SetFailure(ctx context.Context, id jobspec.GameID, line *jobspec.FailureLine) error {
	op := OpSetFailure
	if line == nil {
		op = OpClearFailure
	}
	g, err := t.write(ctx, id, op)
	if err != nil {
		return err
	}
	g.failure = line
	return nil
}

func (t *tx) SaveText(ctx context.Context, id jobspec.GameID, _ jobspec.WriteMeta, _ []jobspec.MemoryChunk, _ any, entries ...jobspec.StoryEntry) ([]jobspec.MessageID, error) {
	g, err := t.write(ctx, id, OpSaveText)
	if err != nil {
		return nil, err
	}
	ids := make([]jobspec.MessageID, 0, len(entries))
	for _, e := range entries {
		m := t.s.newMessage(e.Kind, e.Text)
		g.story = append(g.story, m)
		ids = append(ids, m.id)
		if e.Kind == jobspec.KindNarration || e.Kind == jobspec.KindEvent {
			g.emptyDock()
		}
	}
	return ids, nil
}

func (t *tx) AddSwipe(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, _ []jobspec.MemoryChunk, _ any, text string, _ *int64) error {
	g, err := t.write(ctx, id, OpAddSwipe)
	if err != nil {
		return err
	}
	idx, m, err := g.messageIndex(message)
	if err != nil {
		return err
	}
	m.swipes = append(m.swipes, &swipeRec{text: text})
	m.active = len(m.swipes) - 1
	g.clampMemory(idx)
	if m.kind == jobspec.KindNarration || m.kind == jobspec.KindEvent {
		g.emptyDock()
	}
	return nil
}

func (t *tx) AddEvent(ctx context.Context, id jobspec.GameID, _ any, text string, _ *int64) error {
	g, err := t.write(ctx, id, OpAddEvent)
	if err != nil {
		return err
	}
	g.story = append(g.story, t.s.newMessage(jobspec.KindEvent, text))
	g.emptyDock()
	return nil
}

func (t *tx) SaveQuantifierResult(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, result jobspec.QuantifierResult, fired *jobspec.Fired, _ jobspec.CutFloor) error {
	g, err := t.write(ctx, id, OpSaveQuantifierResult)
	if err != nil {
		return err
	}
	m, err := g.message(message)
	if err != nil {
		return err
	}
	sw := m.swipes[m.active]
	sw.room, sw.present, sw.analysed, sw.fired = result.Room, slices.Clone(result.Present), true, fired
	sw.done = slices.Clone(result.Done)
	return nil
}

func (t *tx) SetDock(ctx context.Context, id jobspec.GameID, dock jobspec.Dock) error {
	g, err := t.write(ctx, id, OpSetDock)
	if err != nil {
		return err
	}
	g.dock = jobspec.Dock{Offered: slices.Clone(dock.Offered), Failure: dock.Failure}
	return nil
}

func (t *tx) SwitchSwipe(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, swipe int) error {
	g, err := t.write(ctx, id, OpSwitchSwipe)
	if err != nil {
		return err
	}
	idx, m, err := g.messageIndex(message)
	if err != nil {
		return err
	}
	if swipe < 1 || swipe > len(m.swipes) {
		return fmt.Errorf("message %d has no Swipe %d", message, swipe)
	}
	m.active = swipe - 1
	g.clampMemory(idx)
	g.emptyDock()
	return nil
}

func (t *tx) DeleteLast(ctx context.Context, id jobspec.GameID) error {
	g, err := t.write(ctx, id, OpDeleteLast)
	if err != nil {
		return err
	}
	if len(g.story) < 2 {
		return errors.New("the opening Narration is never deleted")
	}
	g.story = g.story[:len(g.story)-1]
	g.clampMemory(len(g.story))
	g.emptyDock()
	return nil
}

func (t *tx) ShowDraft(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, draft jobspec.DraftID) error {
	g, err := t.write(ctx, id, OpShowDraft)
	if err != nil {
		return err
	}
	m, err := g.message(message)
	if err != nil {
		return err
	}
	sw := m.swipes[m.active]
	if len(sw.chat) == 0 {
		return errors.New("the chat has no request")
	}
	last := sw.chat[len(sw.chat)-1]
	for i, d := range last.drafts {
		if d.id == draft {
			last.shown = i
			return nil
		}
	}
	return fmt.Errorf("no Draft %d", draft)
}

func (t *tx) DraftUse(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, draft jobspec.DraftID, _ any) error {
	g, err := t.write(ctx, id, OpDraftUse)
	if err != nil {
		return err
	}
	idx, m, err := g.messageIndex(message)
	if err != nil {
		return err
	}
	sw := m.swipes[m.active]
	for _, r := range sw.chat {
		for _, d := range r.drafts {
			if d.id != draft {
				continue
			}
			if d.used {
				return errors.New("the Draft is already a Swipe")
			}
			d.used = true
			m.swipes = append(m.swipes, &swipeRec{text: d.text})
			m.active = len(m.swipes) - 1
			g.clampMemory(idx)
			if m.kind == jobspec.KindNarration || m.kind == jobspec.KindEvent {
				g.emptyDock()
			}
			return nil
		}
	}
	return fmt.Errorf("no Draft %d", draft)
}

func (t *tx) AddChatRequest(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, text string) error {
	g, err := t.write(ctx, id, OpAddChatRequest)
	if err != nil {
		return err
	}
	m, err := g.message(message)
	if err != nil {
		return err
	}
	sw := m.swipes[m.active]
	sw.chat = append(sw.chat, &requestRec{id: jobspec.RequestID(t.s.nextID()), text: text})
	return nil
}

func (t *tx) RemoveChatRequest(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, request jobspec.RequestID) error {
	g, err := t.write(ctx, id, OpRemoveChatRequest)
	if err != nil {
		return err
	}
	m, err := g.message(message)
	if err != nil {
		return err
	}
	sw := m.swipes[m.active]
	for i, r := range sw.chat {
		if r.id == request {
			sw.chat = sw.chat[:i]
			return nil
		}
	}
	return fmt.Errorf("no request %d", request)
}

func (t *tx) StoreDraft(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, text string, _ *int64) (jobspec.DraftID, error) {
	g, err := t.write(ctx, id, OpStoreDraft)
	if err != nil {
		return 0, err
	}
	m, err := g.message(message)
	if err != nil {
		return 0, err
	}
	sw := m.swipes[m.active]
	if len(sw.chat) == 0 {
		return 0, errors.New("the chat has no request")
	}
	d := &draftRec{id: jobspec.DraftID(t.s.nextID()), text: text}
	last := sw.chat[len(sw.chat)-1]
	last.drafts = append(last.drafts, d)
	return d.id, nil
}

func (t *tx) SaveMemory(ctx context.Context, id jobspec.GameID, text string, _ jobspec.MemoryChunk) error {
	g, err := t.write(ctx, id, OpSaveMemory)
	if err != nil {
		return err
	}
	g.memory = append(g.memory, text)
	fields := strings.Fields(text)
	if len(fields) > 0 {
		if n, perr := strconv.ParseInt(fields[len(fields)-1], 10, 64); perr == nil {
			lastID := jobspec.MessageID(n)
			if idx, _, err := g.messageIndex(lastID); err == nil && idx+1 > g.memCovered {
				g.memCovered = idx + 1
			}
		}
	}
	return nil
}

func (t *tx) Edit(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, text string) error {
	g, err := t.write(ctx, id, OpEdit)
	if err != nil {
		return err
	}
	idx, m, err := g.messageIndex(message)
	if err != nil {
		return err
	}
	m.swipes[m.active].text = text
	g.clampMemory(idx)
	return nil
}

func (s *Store) SavePlayerChanges(ctx context.Context, id jobspec.GameID, _ jobspec.PlayerCardEdit) (bool, error) {
	return false, s.change(ctx, id, OpSaveSettings, func(*gameRec) {})
}

func (s *Store) ResetPlayerField(ctx context.Context, id jobspec.GameID, _ jobspec.PlayerFieldReset) (bool, error) {
	return false, s.change(ctx, id, OpSaveSettings, func(*gameRec) {})
}

func (s *Store) SetCardChangeUndone(ctx context.Context, id jobspec.GameID, _ jobspec.CardChangeUndo) error {
	return s.change(ctx, id, OpSaveSettings, func(*gameRec) {})
}

// change is one write of the Store outside an Update.
func (s *Store) change(ctx context.Context, id jobspec.GameID, op Op, write func(*gameRec)) error {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.check(op, id); err != nil {
		return err
	}
	g, err := s.game(id)
	if err != nil {
		return &jobspec.InvalidError{Why: err.Error()}
	}
	write(g)
	return nil
}

func (s *Store) SetRoom(ctx context.Context, id jobspec.GameID, choice rules.RoomChoice) error {
	return s.change(ctx, id, OpSetRoom, func(g *gameRec) {
		m := g.story[len(g.story)-1]
		m.swipes[m.active].room = choice.ExistingRoomID
	})
}

func (s *Store) SaveSettings(ctx context.Context, id jobspec.GameID, displayName string, chosen story.GameSettings) error {
	return s.change(ctx, id, OpSaveSettings, func(g *gameRec) {
		g.settings.Name, g.settings.OptionsAfterNarration = displayName, chosen.OptionsAlwaysOn
	})
}

func (s *Store) RecordCall(ctx context.Context, call jobspec.CallRecord) (int64, error) {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := s.check(OpRecordCall, call.Game); err != nil {
		return 0, err
	}
	s.calls = append(s.calls, call)
	return int64(len(s.calls)), nil
}

// The health of the Role is read from the stored call records (R39).
func (s *Store) NewestCallFailed(role jobspec.Role) bool {
	failed := false
	for _, rec := range s.Calls() {
		if rec.Role == role {
			failed = rec.Error != ""
		}
	}
	return failed
}

func (s *Store) Exists(ctx context.Context, id jobspec.GameID) (bool, error) {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := s.check(OpActive, 0); err != nil {
		return false, err
	}
	_, ok := s.games[id]
	return ok, nil
}

func (s *Store) Initial(ctx context.Context) (jobspec.GameID, bool, error) {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, false, err
	}
	if err := s.check(OpActive, 0); err != nil {
		return 0, false, err
	}
	if s.hasActive {
		if _, ok := s.games[s.active]; ok {
			return s.active, true, nil
		}
	}
	var best jobspec.GameID
	for id := range s.games {
		if id > best {
			best = id
		}
	}
	if best != 0 {
		return best, true, nil
	}
	return 0, false, nil
}

func (s *Store) SetActive(ctx context.Context, id jobspec.GameID) error {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.check(OpSetActive, id); err != nil {
		return err
	}
	if _, err := s.game(id); err != nil {
		return err
	}
	s.active, s.hasActive = id, true
	return nil
}

func (s *Store) Reset(ctx context.Context, id jobspec.GameID) (jobspec.GameID, error) {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := s.check(OpReset, id); err != nil {
		return 0, err
	}
	old, err := s.game(id)
	if err != nil {
		return 0, err
	}
	g := s.newGame(old.settings)
	delete(s.games, id)
	s.active, s.hasActive = g.id, true
	return g.id, nil
}

func (s *Store) Delete(ctx context.Context, id jobspec.GameID) error {
	s.lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.check(OpDelete, id); err != nil {
		return err
	}
	if _, err := s.game(id); err != nil {
		return err
	}
	delete(s.games, id)
	if s.hasActive && s.active == id {
		s.hasActive = false
	}
	return nil
}

// The accessors below are for the tests: they read what the Store holds, with no fault.

func (s *Store) Peek(id jobspec.GameID) *Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.games[id]
	if !ok {
		return nil
	}
	return &Snapshot{g: g.clone()}
}

// Calls is the stored call records, oldest first.
func (s *Store) Calls() []jobspec.CallRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.calls)
}

// Snapshot is a copy of a Game for a test to read. Every method is safe on a nil Snapshot (a
// Game that is not stored) and on an index that is out of range: it answers the zero value, so a
// design that stored too little fails the assert of the test and does not crash it.
type Snapshot struct{ g *gameRec }

func (n *Snapshot) Failure() *jobspec.FailureLine {
	if n == nil {
		return nil
	}
	return n.g.failure
}

func (n *Snapshot) Settings() jobspec.Settings {
	if n == nil {
		return jobspec.Settings{}
	}
	return n.g.settings
}

func (n *Snapshot) Dock() jobspec.Dock {
	if n == nil {
		return jobspec.Dock{}
	}
	return n.g.dock
}

func (n *Snapshot) Story() jobspec.Story {
	if n == nil {
		return nil
	}
	return n.g.messages()
}

// Kinds is the kinds of the Messages, oldest first, joined by spaces: "Narr Input Narr".
func (n *Snapshot) Kinds() string {
	if n == nil {
		return ""
	}
	var parts []string
	for _, m := range n.g.story {
		parts = append(parts, shortKind(m.kind))
	}
	return strings.Join(parts, " ")
}

func shortKind(k jobspec.StoryKind) string {
	switch k {
	case jobspec.KindInput:
		return "Input"
	case jobspec.KindImpersonate:
		return "Imp"
	case jobspec.KindEvent:
		return "Event"
	case jobspec.KindNarration, story.MessageOpeningNarration:
		return "Narr"
	default:
		return string(k)
	}
}

func (n *Snapshot) Last() jobspec.Message {
	if n == nil {
		return jobspec.Message{}
	}
	st := n.g.messages()
	if len(st) == 0 {
		return jobspec.Message{}
	}
	return st[len(st)-1]
}

// Done are the Objectives that the last saved reading of the active Swipe of the Message at
// index i ended by the Objective check.
func (n *Snapshot) Done(i int) []story.CompletedObjective {
	if sw := n.swipe(i); sw != nil {
		return sw.done
	}
	return nil
}

func (n *Snapshot) swipe(i int) *swipeRec {
	if n == nil || i < 0 || i >= len(n.g.story) {
		return nil
	}
	m := n.g.story[i]
	if m.active < 0 || m.active >= len(m.swipes) {
		return nil
	}
	return m.swipes[m.active]
}

func (n *Snapshot) Text(i int) string {
	if sw := n.swipe(i); sw != nil {
		return sw.text
	}
	return ""
}

func (n *Snapshot) Room(i int) jobspec.RoomID {
	if sw := n.swipe(i); sw != nil {
		return sw.room
	}
	return ""
}

func (n *Snapshot) Analysed(i int) bool {
	sw := n.swipe(i)
	return sw != nil && sw.analysed
}

func (n *Snapshot) Present(i int) []string {
	if sw := n.swipe(i); sw != nil {
		return slices.Clone(sw.present)
	}
	return nil
}

func (n *Snapshot) ChatAt(i, swipe int) []jobspec.RewriteRequest {
	if n == nil || i < 0 || i >= len(n.g.story) {
		return nil
	}
	m := n.g.story[i]
	if swipe < 0 || swipe >= len(m.swipes) {
		return nil
	}
	var out []jobspec.RewriteRequest
	for _, r := range m.swipes[swipe].chat {
		req := jobspec.RewriteRequest{ID: r.id, Text: r.text}
		for _, d := range r.drafts {
			req.Drafts = append(req.Drafts, jobspec.Draft{ID: d.id, Text: d.text, Used: d.used})
		}
		out = append(out, req)
	}
	return out
}

// Digest is one string of everything that a Game holds, so a test can say that a request
// changed nothing.
func (s *Store) Digest() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var b strings.Builder
	var ids []jobspec.GameID
	for id := range s.games {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	fmt.Fprintf(&b, "active=%d/%v;", s.active, s.hasActive)
	for _, id := range ids {
		g := s.games[id]
		fmt.Fprintf(&b, "%d{%+v fail=%s dock=%q/%s mem=%q", g.id, g.settings, lineText(g.failure), g.dock.Offered, failureText(g.dock.Failure), g.memory)
		for _, m := range g.story {
			fmt.Fprintf(&b, " [%d %s act=%d", m.id, shortKind(m.kind), m.active)
			for _, sw := range m.swipes {
				fmt.Fprintf(&b, " (%q %s %v %v %v", sw.text, sw.room, sw.present, sw.analysed, sw.fired != nil)
				for _, r := range sw.chat {
					fmt.Fprintf(&b, " <%q", r.text)
					for _, d := range r.drafts {
						fmt.Fprintf(&b, " %d:%q:%v", d.id, d.text, d.used)
					}
					b.WriteString(">")
				}
				b.WriteString(")")
			}
			b.WriteString("]")
		}
		b.WriteString("}")
	}
	return b.String()
}

func lineText(l *jobspec.FailureLine) string {
	if l == nil {
		return "-"
	}
	return string(l.Kind) + ":" + l.Line
}

func failureText(f *failure.Failure) string {
	if f == nil {
		return "-"
	}
	return f.Line
}

func (s *Store) memCovered(id jobspec.GameID) int {
	s.lock()
	defer s.mu.Unlock()
	g, ok := s.games[id]
	if !ok {
		return -1
	}
	return g.memCovered
}

// ClearStory removes every Message of the Game, so that no Message holds text. A run that uses it
// leaves the model: the log of its Observer is not for TLC.
func (s *Store) ClearStory(id jobspec.GameID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.games[id]
	g.story = nil
	g.memCovered = 0
}

// Seed adds Messages to the story of a Game without a fault and without a Job. A run that uses
// it leaves the model: the log of its Observer is not for TLC.
func (s *Store) Seed(id jobspec.GameID, entries ...jobspec.StoryEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.games[id]
	for _, e := range entries {
		g.story = append(g.story, s.newMessage(e.Kind, e.Text))
	}
}
