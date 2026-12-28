package jobsteps

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

type bridgeEnv struct {
	b      *Steps
	store  ports.Store
	jstore jobspec.Store
	jmodel jobspec.Model
	mock   *mock.Model
	gameID jobspec.GameID
	gid    ident.GameID
	msgID  jobspec.MessageID
}

func newBridgeEnv(t *testing.T, editSettings func(*settings.Settings)) *bridgeEnv {
	t.Helper()
	shipped := memstore.DefaultShipped()
	shipped.DefaultSettings.Agents = append(shipped.DefaultSettings.Agents, settings.Agent{
		Name: "quantifier-agent", AgentType: "quantifier", Enabled: true,
	})
	if editSettings != nil {
		editSettings(&shipped.DefaultSettings)
	}
	clock := memstore.NewClock(memstore.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	memstore.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1",
		Settings: memstore.SampleGameSettings(),
	})
	memstore.WantOK(t, "CreateGame", err)
	msgs, err := st.Story(ctx, gid)
	memstore.WantOK(t, "Story", err)

	m := mock.New()
	models := func(settings.Connection) (ports.Model, error) { return m, nil }
	b := New(st, models, clock, func(string) string { return "" }, nil)
	return &bridgeEnv{
		b: b, store: st, jstore: b.Store(), jmodel: b.Model(), mock: m,
		gameID: gid, gid: gid, msgID: msgs[0].ID,
	}
}

// settings is the snapshot that a Job takes of the Game at accept.
func (e *bridgeEnv) settings() jobspec.Settings {
	s, err := e.jstore.Settings(context.Background(), e.gameID)
	if err != nil {
		panic(err)
	}
	return s
}

func TestLateStoppedJobCannotCorruptNewerJobCallsOrReadings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newBridgeEnv(t, nil)

	snapshot := e.settings()

	// Job 1 enters Narrator and blocks on gate1.
	gate1 := make(chan struct{})
	e.mock.Queue("narration", mock.Reply{Gate: gate1, Err: errors.New("job1 late failure")})
	ctx1, cancel1 := context.WithCancel(ctx)
	var wg sync.WaitGroup
	narr1Err := make(chan error, 1)
	wg.Go(func() {
		_, err := e.jmodel.Narrator(ctx1, jobspec.Call{Game: e.gameID, Settings: snapshot, JobID: 1, Kind: jobspec.CallNarration})
		narr1Err <- err
	})
	<-e.mock.Started()

	// Stop cancels Job 1 while it is still inside Narrator.
	cancel1()

	// Job 2 runs Narrator and Quantifier, then commits RecordCall and SaveQuantifierResult.
	e.mock.Queue("narration", mock.Reply{Text: "Job 2 enters the hall."})
	e.mock.Queue("quantifier", mock.Reply{Text: `{"movement":{"destination":"hall"},"characters_present":["aria"]}`})
	narr2, err := e.jmodel.Narrator(ctx, jobspec.Call{Game: e.gameID, Settings: snapshot, JobID: 2, Kind: jobspec.CallNarration})
	memstore.WantOK(t, "Job 2 Narrator", err)
	if narr2.Text != "Job 2 enters the hall." {
		t.Fatalf("Job 2 Narrator = %q", narr2.Text)
	}
	// Release Job 1's late error BEFORE Job 2 records its calls or saves its reading.
	close(gate1)
	if err := <-narr1Err; err == nil {
		t.Fatal("expected Job 1 late Narrator error")
	}

	qRes, err := e.jmodel.Quantifier(ctx, jobspec.Call{Game: e.gameID, Settings: snapshot, JobID: 2, Kind: jobspec.CallQuantifier, Message: e.msgID})
	memstore.WantOK(t, "Job 2 Quantifier", err)
	if qRes.Room != "hall" {
		t.Fatalf("Job 2 Quantifier room = %q, want hall", qRes.Room)
	}

	// Simulate Job 1 being cancelled while blocked in Quantifier, and also returning
	// a late non-error Quantifier reply on an already-cancelled context after Stop.
	ctx1Q, cancel1Q := context.WithCancel(ctx)
	qGate1, qStarted1 := make(chan struct{}), make(chan struct{})
	e.mock.Queue("quantifier", mock.Reply{Gate: qGate1, Started: qStarted1, Text: `{"movement":{"destination":"yard"},"characters_present":[]}`})
	q1Err := make(chan error, 1)
	wg.Go(func() {
		_, err := e.jmodel.Quantifier(ctx1Q, jobspec.Call{Game: e.gameID, Settings: snapshot, JobID: 1, Kind: jobspec.CallQuantifier, Message: e.msgID})
		q1Err <- err
	})
	<-qStarted1
	cancel1Q()
	if err := <-q1Err; err == nil {
		t.Fatal("expected Job 1 blocked Quantifier error after cancel")
	}
	wg.Wait()

	e.mock.Queue("quantifier", mock.Reply{Text: `{"movement":{"destination":"yard"},"characters_present":[]}`})
	_, _ = e.jmodel.Quantifier(ctx1Q, jobspec.Call{Game: e.gameID, Settings: snapshot, JobID: 1, Kind: jobspec.CallQuantifier, Message: e.msgID})

	// Job 2 commits its Narrator and Quantifier call records and its reading.
	memstore.WantOK(t, "Job 2 RecordCall Narrator", e.jstore.RecordCall(ctx, jobspec.CallRecord{
		Game: e.gameID, JobID: 2, Role: jobspec.RoleNarrator, At: memstore.BaseTime(), Log: narr2.Log,
	}))
	memstore.WantOK(t, "Job 2 RecordCall Quantifier", e.jstore.RecordCall(ctx, jobspec.CallRecord{
		Game: e.gameID, JobID: 2, Role: jobspec.RoleQuantifier, At: memstore.BaseTime(), Log: qRes.Log,
	}))
	memstore.WantOK(t, "Job 2 SaveQuantifierResult", e.jstore.Update(ctx, e.gameID, func(tx jobspec.Tx) error {
		return tx.SaveQuantifierResult(ctx, e.gameID, e.msgID, qRes, nil, jobspec.CutFloor{NoCut: true})
	}))

	// Verify only Job 2's healthy records landed and Job 2's room won.
	newest, err := e.store.NewestPerRole(ctx)
	memstore.WantOK(t, "NewestPerRole", err)
	for _, role := range []failure.Role{failure.Narrator, failure.Quantifier} {
		rec, ok := newest[role]
		if !ok {
			t.Fatalf("missing call record for role %s", role)
		}
		if rec.Error != "" {
			t.Fatalf("role %s degraded by late job: %q", role, rec.Error)
		}
		if rec.Provider != "Mock" || rec.Model != "mock-1" {
			t.Fatalf("role %s wrote fallback row: provider=%q model=%q", role, rec.Provider, rec.Model)
		}
	}
	msgs, err := e.store.Story(ctx, e.gid)
	memstore.WantOK(t, "Story after save", err)
	gotRoom := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State.CurrentRoomID
	if gotRoom != "hall" {
		t.Fatalf("saved room = %q, want hall", gotRoom)
	}
}

func TestMissingQuantifierAPIKeyRecordsNoBogusRow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newBridgeEnv(t, func(s *settings.Settings) {
		s.Connections[0].Provider = settings.ProviderOpenCodeGo
		s.Connections[0].APIKey = ""
	})

	qRes, err := e.jmodel.Quantifier(ctx, jobspec.Call{Game: e.gameID, Settings: e.settings(), JobID: 7, Kind: jobspec.CallQuantifier, Message: e.msgID})
	var ce *jobspec.CallError
	if !errors.As(err, &ce) || ce.Failure != jobspec.CallMissingKey {
		t.Fatalf("Quantifier err = %v, want CallMissingKey", err)
	}
	memstore.WantOK(t, "RecordCall", e.jstore.RecordCall(ctx, jobspec.CallRecord{
		Game: e.gameID, JobID: 7, Role: jobspec.RoleQuantifier, At: time.Time{}, Log: qRes.Log,
	}))
	newest, err := e.store.NewestPerRole(ctx)
	memstore.WantOK(t, "NewestPerRole", err)
	if len(newest) != 0 {
		t.Fatalf("expected no LLMMessage row for missing quantifier key, got %+v", newest)
	}
}

type failingChatsStore struct {
	ports.Store
	chatsErr error
	storyErr error
}

func (f failingChatsStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	if f.storyErr != nil {
		return nil, f.storyErr
	}
	return f.Store.Story(ctx, id)
}

func (f failingChatsStore) RewriteChats(ctx context.Context, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	if f.chatsErr != nil {
		return nil, f.chatsErr
	}
	return f.Store.RewriteChats(ctx, id)
}

func (f failingChatsStore) Update(ctx context.Context, id ident.GameID, fn func(ports.GameTx) error) error {
	return f.Store.Update(ctx, id, func(tx ports.GameTx) error {
		return fn(failingChatsTx{GameTx: tx, chatsErr: f.chatsErr})
	})
}

type failingChatsTx struct {
	ports.GameTx
	chatsErr error
}

func (f failingChatsTx) RewriteChats() (map[ident.MessageID]story.RewriteChat, error) {
	if f.chatsErr != nil {
		return nil, f.chatsErr
	}
	return f.GameTx.RewriteChats()
}

func TestRewriteChatsAndQuantifierStoryErrorsPropagate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newBridgeEnv(t, nil)
	chatsBoom := errors.New("rewrite chats disk error")
	storyBoom := errors.New("story table unreadable")

	wrapped := New(failingChatsStore{Store: e.store, chatsErr: chatsBoom}, e.b.models, e.b.clock, e.b.env, nil)
	_, err := wrapped.Store().Story(ctx, e.gameID)
	var re *jobspec.ReadError
	if !errors.As(err, &re) || re.Record != jobspec.RecordStory || !errors.Is(err, chatsBoom) {
		t.Fatalf("storeAdapter.Story err = %v, want RecordStory wrapping chatsBoom", err)
	}
	err = wrapped.Store().Update(ctx, e.gameID, func(tx jobspec.Tx) error {
		_, serr := tx.Story(ctx, e.gameID)
		return serr
	})
	if !errors.As(err, &re) || re.Record != jobspec.RecordStory || !errors.Is(err, chatsBoom) {
		t.Fatalf("txAdapter.Story err = %v, want RecordStory wrapping chatsBoom", err)
	}

	storyWrapped := New(failingChatsStore{Store: e.store, storyErr: storyBoom}, e.b.models, e.b.clock, e.b.env, nil)
	_, err = storyWrapped.Model().Quantifier(ctx, jobspec.Call{Game: e.gameID, Settings: e.settings(), JobID: 9, Kind: jobspec.CallQuantifier, Message: e.msgID})
	if !errors.As(err, &re) || re.Record != jobspec.RecordStory || !errors.Is(err, storyBoom) {
		t.Fatalf("Quantifier Story err = %v, want RecordStory wrapping storyBoom", err)
	}
}

func TestActiveSwipeStateBoundsCheck(t *testing.T) {
	t.Parallel()
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: -1, Swipes: []story.Swipe{{}}}); ok {
		t.Fatal("expected false for negative ActiveSwipeIndex")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 1, Swipes: []story.Swipe{{}}}); ok {
		t.Fatal("expected false for out-of-range ActiveSwipeIndex")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 0}); ok {
		t.Fatal("expected false for empty Swipes")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 0, Swipes: []story.Swipe{{}}}); !ok {
		t.Fatal("expected true for valid ActiveSwipeIndex")
	}
}
