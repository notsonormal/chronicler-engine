package jobsteps

import (
	"context"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type bridgeEnv struct {
	b     *Steps
	store ports.Store
	mock  *mock.Model
	gid   ident.GameID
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

	m := mock.New()
	models := func(settings.Connection) (ports.Model, error) { return m, nil }
	b := New(st, models, clock, func(string) string { return "" }, nil)
	return &bridgeEnv{b: b, store: st, mock: m, gid: gid}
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
