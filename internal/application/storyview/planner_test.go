package storyview_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type spyWindowStore struct {
	ports.Store
	onWindow func(query ports.StoryWindowQuery, call int) (ports.StoryWindow, bool, error)
	calls    int
}

func (s *spyWindowStore) StoryWindow(ctx context.Context, id ident.GameID, q ports.StoryWindowQuery) (ports.StoryWindow, error) {
	s.calls++
	if s.onWindow != nil {
		win, handled, err := s.onWindow(q, s.calls)
		if err != nil {
			return ports.StoryWindow{}, err
		}
		if handled {
			return win, nil
		}
	}
	return s.Store.StoryWindow(ctx, id, q)
}

func TestOutlineRowsPreserveEventHeaderOnlyForEventNarrations(t *testing.T) {
	t.Parallel()
	rec := &story.EventRecord{Name: "Sudden Storm"}
	outline := []story.OutlineRow{
		{ID: 1, Kind: story.MessageEventNarration, EventRecord: rec, ActiveSwipeIndex: 0},
		{ID: 2, Kind: story.MessageEventNarration, EventRecord: nil, ActiveSwipeIndex: 1},
		{ID: 3, Kind: story.MessageNarration, EventRecord: rec, ActiveSwipeIndex: 0},
	}
	rows := storyview.RowsFromOutline(outline)
	if len(rows) != 3 {
		t.Fatalf("len(rows) = %d, want 3", len(rows))
	}
	wantHeaders := []string{"Sudden Storm", "", ""}
	for i, want := range wantHeaders {
		if rows[i].EventHeader != want {
			t.Errorf("row[%d].EventHeader = %q, want %q", i, rows[i].EventHeader, want)
		}
	}
}

func TestOpeningStartPremiseReadsActiveSwipeOrReturnsEmpty(t *testing.T) {
	t.Parallel()
	swipes := []story.Swipe{
		{StartPremise: "Premise 0"},
		{StartPremise: "Premise 1"},
	}
	for _, tc := range []struct {
		name string
		msgs []story.Message
		want string
	}{
		{name: "empty messages", msgs: nil, want: ""},
		{name: "negative active swipe index", msgs: []story.Message{{ActiveSwipeIndex: -1, Swipes: swipes}}, want: ""},
		{name: "out of range active swipe index", msgs: []story.Message{{ActiveSwipeIndex: len(swipes), Swipes: swipes}}, want: ""},
		{name: "valid active swipe index", msgs: []story.Message{{ActiveSwipeIndex: 1, Swipes: swipes}}, want: "Premise 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := storyview.OpeningStartPremise(tc.msgs); got != tc.want {
				t.Fatalf("OpeningStartPremise = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWindowedStoryLoadsOpeningAndTailLeavingMiddleAsOutlineStubs(t *testing.T) {
	t.Parallel()

	t.Run("empty outline returns nil without calling store", func(t *testing.T) {
		t.Parallel()
		e := newTestEnv(t)
		spy := &spyWindowStore{Store: e.store}
		rows, hist, premise, winStart, err := storyview.LoadWindowedRows(t.Context(), spy, e.gid, nil, 2)
		if err != nil || rows != nil || hist != nil || premise != "" || winStart != 0 || spy.calls != 0 {
			t.Fatalf("got (%v, %v, %q, %d, %v) calls=%d", rows, hist, premise, winStart, err, spy.calls)
		}
	})

	t.Run("opening window error propagates", func(t *testing.T) {
		t.Parallel()
		e := newTestEnv(t)
		wantErr := errors.New("window boom")
		spy := &spyWindowStore{
			Store: e.store,
			onWindow: func(ports.StoryWindowQuery, int) (ports.StoryWindow, bool, error) {
				return ports.StoryWindow{}, false, wantErr
			},
		}
		outline, err := e.store.StoryOutline(t.Context(), e.gid)
		storetest.WantOK(t, "StoryOutline", err)
		_, _, _, _, err = storyview.LoadWindowedRows(t.Context(), spy, e.gid, outline, 0)
		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}
	})

	t.Run("loads opening and tail while keeping middle as outline stubs", func(t *testing.T) {
		t.Parallel()
		e := newTestEnv(t)
		msgs, err := e.store.Story(t.Context(), e.gid)
		storetest.WantOK(t, "Story", err)
		baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State
		storetest.WantOK(t, "seed", e.store.Update(t.Context(), e.gid, func(tx ports.GameTx) error {
			_, err := tx.SaveText(
				story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Turn 2", State: baseState}},
				story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Turn 3", State: baseState}},
				story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Turn 4", State: baseState}},
			)
			return err
		}))
		outline, err := e.store.StoryOutline(t.Context(), e.gid)
		storetest.WantOK(t, "StoryOutline", err)
		rows, hist, _, winStart, err := storyview.LoadWindowedRows(t.Context(), e.store, e.gid, outline, 2)
		storetest.WantOK(t, "LoadWindowedRows", err)
		if winStart != 2 || len(rows) != 4 || len(hist) != 4 {
			t.Fatalf("winStart=%d rows=%d hist=%d", winStart, len(rows), len(hist))
		}
		if rows[0].Text == "" || rows[1].Text != "" || rows[2].Text != "Turn 3" || rows[3].Text != "Turn 4" {
			t.Fatalf("unexpected loaded texts: [%q, %q, %q, %q]", rows[0].Text, rows[1].Text, rows[2].Text, rows[3].Text)
		}
	})
}

func TestPlanWindowedCutsEdgeCasesAndBackfill(t *testing.T) {
	t.Parallel()

	seedLongStory := func(t *testing.T, count int) (*testEnv, storyview.CutInput, preset.Preset, settings.Connection) {
		t.Helper()
		e := newTestEnv(t)
		ctx := t.Context()
		cfg, err := e.store.Settings(ctx)
		storetest.WantOK(t, "Settings", err)
		msgs, err := e.store.Story(ctx, e.gid)
		storetest.WantOK(t, "Story", err)
		baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State
		storetest.WantOK(t, "seed", e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
			var batch []story.NewMessage
			for i := 2; i <= count; i++ {
				kind := story.MessageNarration
				if i%2 == 0 {
					kind = story.MessageTypedInput
				}
				batch = append(batch, story.NewMessage{
					Kind:  kind,
					Swipe: story.NewSwipe{Text: fmt.Sprintf("Turn %d %s", i, strings.Repeat("lantern ", 20)), State: baseState},
				})
			}
			_, err := tx.SaveText(batch...)
			return err
		}))
		g, err := e.store.Game(ctx, e.gid)
		storetest.WantOK(t, "Game", err)
		w, err := storyview.LoadWorld(ctx, e.store, g.WorldKey)
		storetest.WantOK(t, "World", err)
		persona, err := e.store.Persona(ctx, g.PersonaKey)
		storetest.WantOK(t, "Persona", err)
		sysPreset, err := e.store.Preset(ctx, g.Settings.Presets.System)
		storetest.WantOK(t, "Preset", err)
		outline, err := e.store.StoryOutline(ctx, e.gid)
		storetest.WantOK(t, "Outline", err)
		room, _ := baseState.Room(w.Map)
		conn, _ := cfg.SlotConnection(preset.System)
		conn.MaxContextTokens = 4096
		conn.MaxHistoryTokens = 400
		conn.MaxOutputTokens = 200
		in := storyview.CutInput{
			GameID:       e.gid,
			GameSettings: storyview.SettingsSnapshotOf(g),
			World:        w,
			Persona:      persona,
			Room:         room,
			State:        baseState,
			Outline:      outline,
		}
		return e, in, sysPreset, conn
	}

	t.Run("picks minimum lower bound across candidates without extra StoryWindow call", func(t *testing.T) {
		t.Parallel()
		e, in, sysPreset, conn := seedLongStory(t, 12)
		smallConn := conn
		smallConn.MaxHistoryTokens = 250
		spy := &spyWindowStore{Store: e.store}
		plan, err := storyview.PlanWindowedCuts(t.Context(), spy, in, []storyview.CutCandidate{
			{Kind: preset.System, Preset: sysPreset, Connection: smallConn},
			{Kind: preset.Impersonate, Preset: sysPreset, Connection: conn, Impersonate: true},
		})
		storetest.WantOK(t, "PlanWindowedCuts", err)
		if spy.calls != 2 {
			t.Fatalf("StoryWindow calls = %d, want 2 (opening + tail without backfill)", spy.calls)
		}
		wantMin := plan.Results[1].Reserved.Cut().KeptFrom()
		if plan.WindowStart <= 0 || plan.WindowStart > wantMin {
			t.Fatalf("WindowStart = %d, expected in (0, %d]", plan.WindowStart, wantMin)
		}
	})

	t.Run("empty opening StoryWindow response does not panic", func(t *testing.T) {
		t.Parallel()
		e, in, sysPreset, conn := seedLongStory(t, 4)
		spy := &spyWindowStore{
			Store: e.store,
			onWindow: func(_ ports.StoryWindowQuery, call int) (ports.StoryWindow, bool, error) {
				if call == 1 {
					return ports.StoryWindow{}, true, nil
				}
				return ports.StoryWindow{}, false, nil
			},
		}
		if _, err := storyview.PlanWindowedCuts(t.Context(), spy, in, []storyview.CutCandidate{
			{Kind: preset.System, Preset: sysPreset, Connection: conn},
		}); err != nil {
			t.Fatalf("PlanWindowedCuts: %v", err)
		}
	})

	t.Run("stale outline TextRunes triggers EnsureRowsFrom backfill and propagates backfill error", func(t *testing.T) {
		t.Parallel()
		e, in, sysPreset, conn := seedLongStory(t, 10)
		// Inflate TextRunes in the outline so LowerBoundKeptFrom over-cuts past the true cut point,
		// then loading real shorter messages yields earliestKept < WindowStart.
		for i := 1; i < len(in.Outline); i++ {
			in.Outline[i].TextRunes = 600
		}
		tightConn := conn
		tightConn.MaxHistoryTokens = 260
		wideConn := conn
		wideConn.MaxHistoryTokens = 500
		plan, err := storyview.PlanWindowedCuts(t.Context(), e.store, in, []storyview.CutCandidate{
			{Kind: preset.System, Preset: sysPreset, Connection: wideConn},
			{Kind: preset.Impersonate, Preset: sysPreset, Connection: tightConn, Impersonate: true},
		})
		storetest.WantOK(t, "PlanWindowedCuts", err)
		earliest := plan.Results[0].Reserved.Cut().KeptFrom()
		if plan.WindowStart != earliest {
			t.Fatalf("WindowStart = %d, want %d (earliest candidate KeptFrom)", plan.WindowStart, earliest)
		}
		if plan.Rows[earliest].Text == "" || plan.Results[0].Narration.History[earliest].Text != plan.Rows[earliest].Text {
			t.Fatalf("backfilled row[%d] text mismatch: row=%q result=%q", earliest, plan.Rows[earliest].Text, plan.Results[0].Narration.History[earliest].Text)
		}

		// Verify error on the EnsureRowsFrom StoryWindow backfill call (bounded by BeforeID) is returned.
		wantErr := errors.New("backfill failed")
		errSpy := &spyWindowStore{
			Store: e.store,
			onWindow: func(q ports.StoryWindowQuery, _ int) (ports.StoryWindow, bool, error) {
				if q.BeforeID != 0 {
					return ports.StoryWindow{}, false, wantErr
				}
				return ports.StoryWindow{}, false, nil
			},
		}
		if _, err := storyview.PlanWindowedCuts(t.Context(), errSpy, in, []storyview.CutCandidate{
			{Kind: preset.System, Preset: sysPreset, Connection: wideConn},
			{Kind: preset.Impersonate, Preset: sysPreset, Connection: tightConn, Impersonate: true},
		}); !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}
	})
}

func TestWindowedCutBackfillLoadsEarlierMessagesAndSyncsCandidateHistory(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	e := newTestEnv(t)
	msgs, err := e.store.Story(ctx, e.gid)
	storetest.WantOK(t, "Story", err)
	baseState := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State
	storetest.WantOK(t, "seed", e.store.Update(ctx, e.gid, func(tx ports.GameTx) error {
		_, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Msg 2", State: baseState}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Msg 3", State: baseState}},
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Msg 4", State: baseState}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Msg 5", State: baseState}},
		)
		return err
	}))
	outline, err := e.store.StoryOutline(ctx, e.gid)
	storetest.WantOK(t, "StoryOutline", err)

	t.Run("fromIdx >= 1 preserves exact WindowStart and updates Results Narration History", func(t *testing.T) {
		t.Parallel()
		rows, hist, premise, winStart, err := storyview.LoadWindowedRows(ctx, e.store, e.gid, outline, 4)
		storetest.WantOK(t, "LoadWindowedRows", err)
		plan := storyview.WindowedCutPlan{
			Rows:         rows,
			WindowStart:  winStart,
			StartPremise: premise,
			History:      hist,
			Results: []storyview.CutCandidateResult{
				{Narration: prompt.Narration{History: append([]prompt.HistoryMessage(nil), hist...)}},
			},
		}
		storetest.WantOK(t, "EnsureRowsFrom(2)", plan.EnsureRowsFrom(ctx, e.store, e.gid, 2))
		if plan.WindowStart != 2 {
			t.Fatalf("WindowStart = %d, want 2", plan.WindowStart)
		}
		if plan.Rows[2].Text != "Msg 3" || plan.Results[0].Narration.History[2].Text != "Msg 3" {
			t.Fatalf("synced text = (%q, %q), want %q", plan.Rows[2].Text, plan.Results[0].Narration.History[2].Text, "Msg 3")
		}
		if plan.Rows[1].Text != "" {
			t.Fatalf("row[1] should remain stub, got %q", plan.Rows[1].Text)
		}
	})

	t.Run("fromIdx == 0 clamps to 1", func(t *testing.T) {
		t.Parallel()
		rows, hist, premise, winStart, err := storyview.LoadWindowedRows(ctx, e.store, e.gid, outline, 3)
		storetest.WantOK(t, "LoadWindowedRows", err)
		plan := storyview.WindowedCutPlan{
			Rows:         rows,
			WindowStart:  winStart,
			StartPremise: premise,
			History:      hist,
		}
		storetest.WantOK(t, "EnsureRowsFrom(0)", plan.EnsureRowsFrom(ctx, e.store, e.gid, 0))
		if plan.WindowStart != 1 {
			t.Fatalf("WindowStart = %d, want 1", plan.WindowStart)
		}
		if plan.Rows[1].Text != "Msg 2" || plan.Rows[2].Text != "Msg 3" {
			t.Fatalf("loaded = (%q, %q), want (Msg 2, Msg 3)", plan.Rows[1].Text, plan.Rows[2].Text)
		}
	})
}
