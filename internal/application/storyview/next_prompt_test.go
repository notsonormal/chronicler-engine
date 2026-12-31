package storyview_test

import (
	"context"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type testEnv struct {
	store ports.Store
	gid   ident.GameID
	sv    *storyview.Reader
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: storetest.DefaultShipped(), Clock: clock.Now})
	storetest.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = st.Close() })

	gid, err := st.CreateGame(t.Context(), story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1",
		Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)

	return &testEnv{store: st, gid: gid, sv: storyview.New(st)}
}

func TestNextNarratorPromptUsesStandInAfterNarrationAndOmitsItAfterInput(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newTestEnv(t)

	beforeMsgs, err := e.store.Story(ctx, e.gid)
	if err != nil {
		t.Fatal(err)
	}
	next, err := e.sv.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt: %v", err)
	}
	if next.Missing != nil {
		t.Fatalf("unexpected missing error: %+v", next.Missing)
	}
	if !next.UsedStandIn || next.StandInMessageID != beforeMsgs[0].ID+1 {
		t.Fatalf("stand-in = (%t, %d), want (true, %d)", next.UsedStandIn, next.StandInMessageID, beforeMsgs[0].ID+1)
	}
	if len(next.Narration.History) != 2 || len(next.Narration.History[1].Text) != prompt.StandInInputTokens*4 {
		t.Fatalf("history len=%d stand-in len=%d", len(next.Narration.History), len(next.Narration.History[len(next.Narration.History)-1].Text))
	}
	afterMsgs, err := e.store.Story(ctx, e.gid)
	if err != nil || len(afterMsgs) != len(beforeMsgs) {
		t.Fatalf("story modified: len=%d, err=%v", len(afterMsgs), err)
	}

	explicit, err := e.sv.NextNarratorPrompt(ctx, e.gid, "I open the iron door.")
	if err != nil {
		t.Fatalf("NextNarratorPrompt(action): %v", err)
	}
	if explicit.UsedStandIn || explicit.StandInMessageID != 0 {
		t.Fatalf("unexpected stand-in on explicit action: %+v", explicit)
	}
	lastHist := explicit.Narration.History[len(explicit.Narration.History)-1]
	if lastHist.Text != "I open the iron door." {
		t.Fatalf("last history text = %q, want explicit action", lastHist.Text)
	}

	if err := e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind: story.MessageTypedInput,
			Swipe: story.NewSwipe{
				Text:  "I wait.",
				State: beforeMsgs[0].Swipes[beforeMsgs[0].ActiveSwipeIndex].State,
			},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	afterInput, err := e.sv.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt after input: %v", err)
	}
	if afterInput.UsedStandIn || afterInput.StandInMessageID != 0 {
		t.Fatalf("expected no stand-in after Input, got (%t, %d)", afterInput.UsedStandIn, afterInput.StandInMessageID)
	}
	if afterInput.Missing != nil {
		t.Fatalf("unexpected missing error after input: %+v", afterInput.Missing)
	}
	last := afterInput.Narration.History[len(afterInput.Narration.History)-1]
	if last.Text != "I wait." || strings.Contains(afterInput.Inspection.Built.Messages[len(afterInput.Inspection.Built.Messages)-1].Text, storyview.StandInActionText()) {
		t.Fatalf("expected existing Input at end without stand-in, got %q", last.Text)
	}
}

type missingConnStore struct{ ports.Store }

func (s missingConnStore) Settings(ctx context.Context) (settings.Settings, error) {
	cfg, err := s.Store.Settings(ctx)
	if err != nil {
		return cfg, err
	}
	cfg.Slots.Narration = "missing_conn"
	return cfg, nil
}

func TestNextNarratorPromptMissingSlotConnectionMatchesRealCallLine(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newTestEnv(t)
	sv := storyview.New(missingConnStore{e.store})
	next, err := sv.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt: %v", err)
	}
	if next.Missing == nil || next.Missing.Line != "The data for this request is missing: the settings." {
		t.Fatalf("Missing = %+v, want missing settings line", next.Missing)
	}
}
