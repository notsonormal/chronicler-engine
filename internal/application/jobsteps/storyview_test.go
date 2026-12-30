package jobsteps

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

type forbidStoryStore struct {
	ports.Store
	storyCalls int
}

func (s *forbidStoryStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	s.storyCalls++
	return nil, errors.New("HistoryStartMessageID must not call Store.Story")
}

func TestHistoryStartMessageIDMatchesNextNarratorPromptAfterNarrationAndInputWithoutFullStoryRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newBridgeEnv(t, nil)

	cfg, err := e.store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Connections[0].MaxContextTokens = 16384
	cfg.Connections[0].MaxHistoryTokens = 900
	cfg.Connections[0].MaxOutputTokens = 200
	if err := e.store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	msgs, err := e.store.Story(ctx, e.gid)
	if err != nil {
		t.Fatal(err)
	}
	baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State

	// Seed 65 Messages ending with a Narration so HistoryStartMessageID must page via StoryWindow
	// and apply the next-step Stand-in.
	if err := e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
		var batch []story.NewMessage
		for i := 2; i <= 65; i++ {
			kind := story.MessageNarration
			if i%2 == 0 {
				kind = story.MessageTypedInput
			}
			batch = append(batch, story.NewMessage{
				Kind:  kind,
				Swipe: story.NewSwipe{Text: fmt.Sprintf("Turn %d %s", i, strings.Repeat("lantern ", 40)), State: baseState},
			})
		}
		_, err := tx.SaveText(batch...)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	// Verify after Narration (Stand-in applied).
	nextAfterNarr, err := e.b.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt after narration: %v", err)
	}
	if !nextAfterNarr.UsedStandIn {
		t.Fatal("expected Stand-in after Narration")
	}
	if nextAfterNarr.Inspection.KeptFrom <= 0 || nextAfterNarr.Inspection.KeptFrom >= len(nextAfterNarr.SavedRows) {
		t.Fatalf("unexpected KeptFrom=%d for SavedRows=%d", nextAfterNarr.Inspection.KeptFrom, len(nextAfterNarr.SavedRows))
	}
	wantAfterNarr := nextAfterNarr.SavedRows[nextAfterNarr.Inspection.KeptFrom].ID

	guarded := &forbidStoryStore{Store: e.store}
	guardedSteps := New(guarded, e.b.models, e.b.clock, e.b.env, e.b.log)
	gotAfterNarr, err := guardedSteps.HistoryStartMessageID(ctx, e.gid)
	if err != nil {
		t.Fatalf("HistoryStartMessageID after narration: %v", err)
	}
	if guarded.storyCalls != 0 {
		t.Fatalf("Store.Story called %d times, want 0", guarded.storyCalls)
	}
	if gotAfterNarr == nil || *gotAfterNarr != wantAfterNarr {
		t.Fatalf("after Narration: HistoryStartMessageID = %v, want %d (KeptFrom=%d)", gotAfterNarr, wantAfterNarr, nextAfterNarr.Inspection.KeptFrom)
	}

	// Append a TypedInput -> next step has no Stand-in.
	if err := e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageTypedInput,
			Swipe: story.NewSwipe{Text: "I check the latch.", State: baseState},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	nextAfterInput, err := e.b.NextNarratorPrompt(ctx, e.gid, "")
	if err != nil {
		t.Fatalf("NextNarratorPrompt after input: %v", err)
	}
	if nextAfterInput.UsedStandIn {
		t.Fatal("expected no Stand-in after TypedInput")
	}
	if nextAfterInput.Inspection.KeptFrom <= 0 || nextAfterInput.Inspection.KeptFrom >= len(nextAfterInput.SavedRows) {
		t.Fatalf("unexpected KeptFrom=%d for SavedRows=%d", nextAfterInput.Inspection.KeptFrom, len(nextAfterInput.SavedRows))
	}
	wantAfterInput := nextAfterInput.SavedRows[nextAfterInput.Inspection.KeptFrom].ID

	gotAfterInput, err := guardedSteps.HistoryStartMessageID(ctx, e.gid)
	if err != nil {
		t.Fatalf("HistoryStartMessageID after input: %v", err)
	}
	if guarded.storyCalls != 0 {
		t.Fatalf("Store.Story called %d times, want 0", guarded.storyCalls)
	}
	if gotAfterInput == nil || *gotAfterInput != wantAfterInput {
		var gotVal ident.MessageID
		if gotAfterInput != nil {
			gotVal = *gotAfterInput
		}
		t.Fatalf("after TypedInput: HistoryStartMessageID = %d (nonNil=%t), want %d (KeptFrom=%d)", gotVal, gotAfterInput != nil, wantAfterInput, nextAfterInput.Inspection.KeptFrom)
	}
	if *gotAfterInput == *gotAfterNarr {
		t.Fatalf("expected TypedInput without Stand-in to shift HistoryStartMessageID from %d, got same", *gotAfterNarr)
	}
}
