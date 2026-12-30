package jobsteps

import (
	"context"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestNextNarratorPromptUsesStandInAfterNarrationAndOmitsItAfterInput(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newBridgeEnv(t, nil)

	// Opening narration is not an Input: empty action uses the 300-token Stand-in.
	beforeMsgs, err := e.store.Story(ctx, e.gid)
	if err != nil {
		t.Fatal(err)
	}
	next, err := e.b.NextNarratorPrompt(ctx, e.gid, "")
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
	if got := len(e.mock.Requests()); got != 0 {
		t.Fatalf("model calls = %d, want 0", got)
	}
	afterMsgs, err := e.store.Story(ctx, e.gid)
	if err != nil || len(afterMsgs) != len(beforeMsgs) {
		t.Fatalf("story modified: len=%d, err=%v", len(afterMsgs), err)
	}

	// Explicit action uses that exact text without Stand-in.
	explicit, err := e.b.NextNarratorPrompt(ctx, e.gid, "I open the iron door.")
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

	// After a TypedInput is saved, empty action does NOT add a Stand-in.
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
	afterInput, err := e.b.NextNarratorPrompt(ctx, e.gid, "")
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
	if last.Text != "I wait." || strings.Contains(afterInput.Inspection.Built.Messages[len(afterInput.Inspection.Built.Messages)-1].Text, standInActionText()) {
		t.Fatalf("expected existing Input at end without stand-in, got %q", last.Text)
	}
	if got := len(e.mock.Requests()); got != 0 {
		t.Fatalf("model calls = %d, want 0", got)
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
	e := newBridgeEnv(t, nil)
	steps := New(missingConnStore{e.store}, e.b.models, e.b.clock, e.b.env, e.b.log)
	next, err := steps.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt: %v", err)
	}
	if next.Missing == nil || next.Missing.Line != "The data for this request is missing: the settings." {
		t.Fatalf("Missing = %+v, want missing settings line", next.Missing)
	}
}
