package jobsteps_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type bridgeEnv struct {
	b      *jobsteps.Steps
	store  ports.Store
	jstore jobspec.Store
	jmodel jobspec.Model
	mock   *mock.Model
	models calls.Models
	clock  ports.Clock
	env    calls.Env
	gameID jobspec.GameID
	gid    ident.GameID
	msgID  jobspec.MessageID
}

func newBridgeEnv(t *testing.T, editSettings func(*settings.Settings)) *bridgeEnv {
	t.Helper()
	shipped := storetest.DefaultShipped()
	shipped.DefaultSettings.Agents = append(shipped.DefaultSettings.Agents, settings.Agent{
		Name: "quantifier-agent", AgentType: "quantifier", Enabled: true,
	})
	if editSettings != nil {
		editSettings(&shipped.DefaultSettings)
	}
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	storetest.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1",
		Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)
	msgs, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story", err)

	m := mock.New()
	models := func(settings.Connection) (ports.Model, error) { return m, nil }
	env := func(string) string { return "" }
	b := jobsteps.New(st, models, clock, env, nil)
	return &bridgeEnv{
		b: b, store: st, jstore: b.Store(), jmodel: b.Model(), mock: m,
		models: models, clock: clock, env: env,
		gameID: gid, gid: gid, msgID: msgs[0].ID,
	}
}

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

	cancel1()

	e.mock.Queue("narration", mock.Reply{Text: "Job 2 enters the hall."})
	e.mock.Queue("quantifier", mock.Reply{Text: `{"movement":{"destination":"hall"},"characters_present":["aria"]}`})
	narr2, err := e.jmodel.Narrator(ctx, jobspec.Call{Game: e.gameID, Settings: snapshot, JobID: 2, Kind: jobspec.CallNarration})
	storetest.WantOK(t, "Job 2 Narrator", err)
	if narr2.Text != "Job 2 enters the hall." {
		t.Fatalf("Job 2 Narrator = %q", narr2.Text)
	}
	close(gate1)
	if err := <-narr1Err; err == nil {
		t.Fatal("expected Job 1 late Narrator error")
	}

	qRes, err := e.jmodel.Quantifier(ctx, jobspec.Call{Game: e.gameID, Settings: snapshot, JobID: 2, Kind: jobspec.CallQuantifier, Message: e.msgID})
	storetest.WantOK(t, "Job 2 Quantifier", err)
	if qRes.Room != "hall" {
		t.Fatalf("Job 2 Quantifier room = %q, want hall", qRes.Room)
	}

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

	_, err = e.jstore.RecordCall(ctx, jobspec.CallRecord{
		Game: e.gameID, JobID: 2, Role: jobspec.RoleNarrator, At: storetest.BaseTime(), Log: narr2.Log,
	})
	storetest.WantOK(t, "Job 2 RecordCall Narrator", err)
	_, err = e.jstore.RecordCall(ctx, jobspec.CallRecord{
		Game: e.gameID, JobID: 2, Role: jobspec.RoleQuantifier, At: storetest.BaseTime(), Log: qRes.Log,
	})
	storetest.WantOK(t, "Job 2 RecordCall Quantifier", err)
	storetest.WantOK(t, "Job 2 SaveQuantifierResult", e.jstore.Update(ctx, e.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveQuantifierResult(ctx, e.gameID, e.msgID, qRes, true, jobspec.CutFloor{NoCut: true})
		return err
	}))

	newest, err := e.store.NewestPerRole(ctx)
	storetest.WantOK(t, "NewestPerRole", err)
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
	storetest.WantOK(t, "Story after save", err)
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
	_, err = e.jstore.RecordCall(ctx, jobspec.CallRecord{
		Game: e.gameID, JobID: 7, Role: jobspec.RoleQuantifier, At: time.Time{}, Log: qRes.Log,
	})
	storetest.WantOK(t, "RecordCall", err)
	newest, err := e.store.NewestPerRole(ctx)
	storetest.WantOK(t, "NewestPerRole", err)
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

	wrapped := jobsteps.New(failingChatsStore{Store: e.store, chatsErr: chatsBoom}, e.models, e.clock, e.env, nil)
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

	storyWrapped := jobsteps.New(failingChatsStore{Store: e.store, storyErr: storyBoom}, e.models, e.clock, e.env, nil)
	_, err = storyWrapped.Model().Quantifier(ctx, jobspec.Call{Game: e.gameID, Settings: e.settings(), JobID: 9, Kind: jobspec.CallQuantifier, Message: e.msgID})
	if !errors.As(err, &re) || re.Record != jobspec.RecordStory || !errors.Is(err, storyBoom) {
		t.Fatalf("Quantifier Story err = %v, want RecordStory wrapping storyBoom", err)
	}
}

func TestNarratorExcludesPromptedEntriesFromUnprompted(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped := storetest.DefaultShipped()
	for i := range shipped.Worlds {
		if shipped.Worlds[i].Key == "alpha" {
			shipped.Worlds[i].Lorebook.Entries = append(shipped.Worlds[i].Lorebook.Entries, world.LoreEntry{
				Key: "obsidian_key", Name: "Obsidian Key", Text: "A cold key.", Mode: world.LoadKeyed, Keys: []string{"obsidian"},
			})
		}
	}
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	storetest.WantOK(t, "Open", err)
	t.Cleanup(func() { _ = st.Close() })

	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1",
		Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)

	m := mock.New().Queue("narration", mock.Reply{Text: "The obsidian shard glints."})
	steps := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clock, func(string) string { return "" }, nil)
	cfg, err := steps.Store().Settings(ctx, gid)
	storetest.WantOK(t, "Settings", err)

	res, err := steps.Model().Narrator(ctx, jobspec.Call{
		Game: gid, JobID: 1, Kind: jobspec.CallNarration, Settings: cfg,
		Action: jobspec.Action{Kind: jobspec.Typed, Text: "I hold the obsidian."},
	})
	storetest.WantOK(t, "Narrator", err)
	if len(res.Log.Messages) != 1 {
		t.Fatalf("log messages = %d, want 1", len(res.Log.Messages))
	}
	if got := res.Log.Messages[0].UnpromptedEntries; len(got) != 0 {
		t.Fatalf("already-prompted obsidian_key appeared in UnpromptedEntries: %v", got)
	}
}

func TestQuantifierMessageZeroAndTargetMessage(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)

	id2 := appendMessage(t, env, story.NewMessage{
		Kind: story.MessageTypedInput, Timestamp: storetest.BaseTime(),
		Swipe: story.NewSwipe{Text: "SECOND_MESSAGE_MARKER", State: activeState(t, env)},
	})

	env.mock.Queue("quantifier", mock.Reply{Text: `{"movement":{"destination":"hall"},"characters_present":[]}`})
	qLast, err := env.jmodel.Quantifier(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallQuantifier, Message: 0,
	})
	storetest.WantOK(t, "Quantifier(0)", err)
	if qLast.Room != "hall" {
		t.Fatalf("Quantifier(0) room = %q, want hall", qLast.Room)
	}
	reqs := env.mock.Requests()
	if !strings.Contains(reqs[0].Messages[1].Text, "SECOND_MESSAGE_MARKER") {
		t.Fatalf("Quantifier(0) did not target last message: %s", reqs[0].Messages[1].Text)
	}

	env.mock.Queue("quantifier", mock.Reply{Text: `{"movement":{"destination":"hall"},"characters_present":[]}`})
	_, err = env.jmodel.Quantifier(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 2, Kind: jobspec.CallQuantifier, Message: env.msgID,
	})
	storetest.WantOK(t, "Quantifier(msgID)", err)
	reqs = env.mock.Requests()
	if strings.Contains(reqs[1].Messages[1].Text, "SECOND_MESSAGE_MARKER") {
		t.Fatalf("Quantifier(%d) targeted last message %d instead:\n%s", env.msgID, id2, reqs[1].Messages[1].Text)
	}
}

func TestRecordCallPrunesToCallRecordsKeptPreservingRareRole(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, nil)

	record := func(role failure.Role, kind story.CallKind, fault string) int64 {
		t.Helper()
		id, err := env.store.RecordCall(ctx, story.LLMMessage{
			GameID: &env.gid, Role: role, Kind: kind, Provider: "Mock", Model: "m", Error: fault, At: env.clock.Now(),
		})
		storetest.WantOK(t, "RecordCall", err)
		return id
	}
	rareID := record(failure.Quantifier, story.CallQuantifier, "rare quantifier error")
	oldID := record(failure.Options, story.CallOptions, "")
	for range 999 {
		record(failure.Options, story.CallOptions, "")
	}

	_, err := env.jstore.RecordCall(ctx, jobspec.CallRecord{
		Game: env.gameID, Role: failure.Options, Connection: "Mock", Model: "m", At: env.clock.Now(),
	})
	storetest.WantOK(t, "jstore.RecordCall", err)

	rows, err := env.store.ListAllLLMMessages(ctx)
	storetest.WantOK(t, "ListAllLLMMessages", err)
	if len(rows) != 1001 || slices.ContainsFunc(rows, func(m story.LLMMessage) bool { return m.ID == oldID }) {
		t.Fatalf("rows = %d (contains oldID=%v), want 1001 without oldID", len(rows), slices.ContainsFunc(rows, func(m story.LLMMessage) bool { return m.ID == oldID }))
	}
	if !slices.ContainsFunc(rows, func(m story.LLMMessage) bool { return m.ID == rareID }) {
		t.Fatalf("rareID %d was pruned", rareID)
	}
	newest, err := env.store.NewestPerRole(ctx)
	storetest.WantOK(t, "NewestPerRole", err)
	if newest[failure.Quantifier].ID != rareID {
		t.Fatalf("newest quantifier = %+v, want ID %d", newest[failure.Quantifier], rareID)
	}
}
