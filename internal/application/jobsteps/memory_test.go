package jobsteps_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type memTestClock struct{}

func (memTestClock) Now() time.Time { return storetest.Now }

type memStepWaiter struct {
	mu      sync.Mutex
	changed chan struct{}
}

func newMemStepWaiter() *memStepWaiter { return &memStepWaiter{changed: make(chan struct{})} }

func (w *memStepWaiter) Step(string, observe.Fields) {
	w.mu.Lock()
	close(w.changed)
	w.changed = make(chan struct{})
	w.mu.Unlock()
}

func (w *memStepWaiter) next() <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.changed
}

type memRig struct {
	t      *testing.T
	store  ports.Store
	bridge *jobsteps.Steps
	engine jobspec.Engine
	model  *mock.Model
	game   ident.GameID
	waiter *memStepWaiter
}

func (r *memRig) settingsSnapshot() jobspec.Settings {
	r.t.Helper()
	s, err := r.bridge.Store().Settings(r.t.Context(), r.game)
	storetest.WantOK(r.t, "Settings", err)
	return s
}

func newMemRig(t *testing.T, maxContext, maxHistory int) *memRig {
	t.Helper()
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "w1", Name: "Test World", Description: "A stone keep.",
			NarratorMode: world.ModeNovel, Perspective: world.PerspectiveThird, Tense: world.TensePast,
			DefaultScenarioID: "s1",
			Scenarios: []world.Scenario{{
				ID: "s1", Name: "Start", StartingRoomID: "hall",
				Text:       "Opening stone hall. " + strings.Repeat("alpha ", 60),
				Characters: []ident.CharacterID{"aria"},
			}},
			Map: world.Map{
				ID:      "m1",
				Name:    "Keep",
				Regions: []world.Region{{ID: "r1", Name: "Keep", Rooms: []world.Room{{ID: "hall", Name: "Hall", Description: "Cold stone hall."}}}},
			},
		},
		Lorebook: world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "aria", Mode: world.LoadAlwaysOn},
				{CharacterID: "sera", Mode: world.LoadKeyed, Keys: []string{"Sera"}},
			},
			Entries: []world.LoreEntry{
				{Key: "relic", Name: "Relic", Mode: world.LoadKeyed, Keys: []string{"sunstone"}, Text: "The sunstone hums softly."},
			},
		},
	}
	chars := []world.Character{
		{
			WorldKey: "w1", ID: "aria",
			CardSheet: world.CardSheet{
				Name: "Aria", Description: "Watch captain. Appearance: Cloak.",
				Personality: "Steady.", Scenario: "Guards the keep.",
			},
		},
		{
			WorldKey: "w1", ID: "sera",
			CardSheet: world.CardSheet{
				Name: "Sera", Description: "Secret courier. Appearance: Hood.",
				Personality: "Quiet.", Scenario: "Carries coded letters.",
				Secrets: "Works for the duke.",
			},
		},
	}
	persona := world.Persona{
		Key: "hero", WorldKey: "w1",
		CardSheet: world.CardSheet{
			Name: "Leon", Description: "Envoy. Appearance: Ring.",
			Personality: "Curious.", Scenario: "Arrives at dawn.",
		},
	}
	two := 2
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	presets := []preset.Preset{
		{ID: "sys", Name: "Sys", Type: preset.System, Role: "Narrator.", AllowedModes: both, IsDefault: true},
		{ID: "imp", Name: "Imp", Type: preset.Impersonate, Role: "Impersonate {{user}}.", AllowedModes: both, IsDefault: true},
		{ID: "q", Name: "Q", Type: preset.Quantifier, Role: "Quantifier.", AllowedModes: both, IsDefault: true},
		{ID: "opt", Name: "Opt", Type: preset.Options, Role: "Offer {{option_count}} options.", AllowedModes: both, OptionCount: &two, IsDefault: true},
	}
	cfg := settings.Settings{
		Connections: []settings.Connection{{
			ID: "c1", Name: "Mock", Provider: settings.ProviderMock, Model: "mock",
			MaxContextTokens: maxContext, MaxHistoryTokens: maxHistory, MaxOutputTokens: 256,
		}},
		Slots: settings.ConnectionSlots{Narration: "c1", Quantifier: "c1", Options: "c1"},
		Agents: []settings.Agent{
			{AgentType: "quantifier", Enabled: false},
			{AgentType: "options", Enabled: true},
		},
		ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel: {System: "sys", Impersonate: "imp", Quantifier: "q", Options: "opt"},
		},
	}
	clk := memTestClock{}
	st, err := memstore.Open(ports.Options{
		Shipped: ports.Shipped{Worlds: []world.World{w}, Characters: chars, Personas: []world.Persona{persona}, Presets: presets, DefaultSettings: cfg},
		Clock:   clk.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	m := mock.New()
	waiter := newMemStepWaiter()
	b := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clk, func(string) string { return "" }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	eng := jobs.New(jobspec.Deps{
		Store: b.Store(), Model: b.Model(), Clock: clk,
		StoryMemory: b.StoryMemory(), Ledger: revision.New(nil), Observer: waiter,
	})
	t.Cleanup(eng.Close)
	gid, err := games.New(st, clk, eng, nil).Create(t.Context(), games.CreateRequest{WorldKey: "w1", PersonaKey: "hero"})
	if err != nil {
		t.Fatal(err)
	}
	return &memRig{t: t, store: st, bridge: b, engine: eng, model: m, game: gid, waiter: waiter}
}

func (r *memRig) ref() jobspec.GameRef {
	return jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.game}
}

func (r *memRig) waitIdle() {
	r.t.Helper()
	jid := r.game
	for {
		ch := r.waiter.next()
		if !r.engine.Status(context.Background(), jid).Busy {
			return
		}
		<-ch
	}
}

func (r *memRig) send(a jobspec.Action) {
	r.t.Helper()
	if rep := r.engine.Send(r.t.Context(), r.ref(), a); rep.Refusal != nil {
		r.t.Fatalf("Send refused: %+v", rep.Refusal)
	}
	r.waitIdle()
}

func requestText(req ports.ModelRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(m.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestWriteAheadCardOverlayAndNextActionVisibility(t *testing.T) {
	t.Parallel()
	// History space fits opening (~99) + first Input (~8) + longNarration (~244) = ~351 tokens,
	// while adding the 300-token stand-in (~651) exceeds maxHistory (450).
	r := newMemRig(t, 4096, 450)
	longNarration := strings.Repeat("stone ", 160)
	memJSON := `{"entries":[{"from":1,"to":99,"time":"Day 1, dawn","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Aria swore fealty to Leon."}],"card_changes":[{"card":"Aria","field":"scenario","replaces":"Guards the keep.","text":"Sworn to protect Leon.","message":1},{"card":"Leon","field":"relationship","with":"Aria","replaces":"","text":"Trusts Aria completely.","message":1}]}`
	r.model.Queue("narration", mock.Reply{Text: longNarration}, mock.Reply{Text: "Short beat."}, mock.Reply{Text: "Long beat."}).
		Queue("memory", mock.Reply{Text: memJSON}).
		Queue("options", mock.Reply{Text: "<Option>Ask Aria</Option><Option>Wait</Option>"})

	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "I greet Aria."})
	reqs := r.model.Requests()
	if len(reqs) != 2 || mock.KindOf(reqs[0]) != "narration" || mock.KindOf(reqs[1]) != "memory" {
		t.Fatalf("first action calls = %d (want narration then memory)", len(reqs))
	}
	entries, err := r.store.MemoryEntries(t.Context(), r.game)
	if err != nil || len(entries) != 1 {
		t.Fatalf("memory entries = (%+v, %v), want 1", entries, err)
	}
	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "I nod."})
	reqs = r.model.Requests()
	if len(reqs) != 3 || mock.KindOf(reqs[2]) != "narration" {
		t.Fatalf("second action calls = %d, want 3 total", len(reqs))
	}
	shortPrompt := requestText(reqs[2])
	if strings.Contains(shortPrompt, "<StoryMemory>") {
		t.Fatalf("short action must hide pre-written <StoryMemory>")
	}
	if strings.Contains(shortPrompt, "Sworn to protect Leon.") {
		t.Fatalf("short action must hold back card change whose source Message is still in history")
	}
	r.send(jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)})
	reqs = r.model.Requests()
	if len(reqs) < 4 || mock.KindOf(reqs[3]) != "narration" {
		t.Fatalf("third action narration missing or preceded by writer call: %d reqs, kind[3]=%s", len(reqs), mock.KindOf(reqs[3]))
	}
	narrPrompt := requestText(reqs[3])
	if !strings.Contains(narrPrompt, "<StoryMemory>") || !strings.Contains(narrPrompt, "Aria swore fealty to Leon.") {
		t.Fatalf("narration missing <StoryMemory>: %s", narrPrompt)
	}
	if !strings.Contains(narrPrompt, "Scenario: Sworn to protect Leon.") {
		t.Fatalf("narration missing overlaid Aria scenario: %s", narrPrompt)
	}
	if !strings.Contains(narrPrompt, "- Aria: Trusts Aria completely.") {
		t.Fatalf("narration missing overlaid Persona relationship: %s", narrPrompt)
	}
	beforeOpts := len(reqs)
	r.send(jobspec.Action{Kind: jobspec.Options})
	reqs = r.model.Requests()
	if len(reqs) != beforeOpts+1 || mock.KindOf(reqs[beforeOpts]) != "options" {
		t.Fatalf("options calls = %d, want %d total", len(reqs), beforeOpts+1)
	}
	if !strings.Contains(requestText(reqs[beforeOpts]), "- Aria: Trusts Aria completely.") {
		t.Fatalf("options prompt missing overlaid Persona relationship")
	}
}

func TestMemoryWriterPromptGetsWorldStoryFrameAndWritingStyle(t *testing.T) {
	t.Parallel()
	const memJSON = `{"entries":[{"from":1,"to":99,"time":"Day 1, dawn","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Aria swore fealty to Leon."}],"card_changes":[]}`
	for _, tc := range []struct {
		name string
		cut  bool
	}{
		{name: "write_ahead"},
		{name: "cut", cut: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newMemRig(t, 4096, 450)
			if err := r.store.UpdateWorld(t.Context(), "w1", storetest.OnWorld(func(w *world.World) error {
				w.StoryFrame = "Escalate threats around {{user}}."
				w.WritingStyle = "Plain, dry prose."
				return nil
			})); err != nil {
				t.Fatal(err)
			}
			if tc.cut {
				if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
					_, err := tx.SaveText(
						story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: strings.Repeat("stone ", 500), State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
						story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: strings.Repeat("word ", 500), State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
					)
					return err
				}); err != nil {
					t.Fatal(err)
				}
				r.model.Queue("memory", mock.Reply{Text: memJSON}, mock.Reply{Text: memJSON}).
					Queue("narration", mock.Reply{Text: "A short beat."})
			} else {
				r.model.Queue("narration", mock.Reply{Text: strings.Repeat("stone ", 160)}).
					Queue("memory", mock.Reply{Text: memJSON})
			}
			r.send(jobspec.Action{Kind: jobspec.Typed, Text: "I greet Aria."})
			reqs := r.model.Requests()
			memoryAt := 1
			if tc.cut {
				memoryAt = 0
				if len(reqs) < 2 || mock.KindOf(reqs[0]) != "memory" || mock.KindOf(reqs[1]) != "narration" {
					t.Fatalf("calls = %d, want memory before narration", len(reqs))
				}
			} else if len(reqs) != 2 || mock.KindOf(reqs[0]) != "narration" || mock.KindOf(reqs[1]) != "memory" {
				t.Fatalf("calls = %d, want narration then memory", len(reqs))
			}
			promptText := requestText(reqs[memoryAt])
			for _, want := range []string{
				preset.StoryFrameLeadIn + "\n<StoryFrame>\nEscalate threats around Leon.\n</StoryFrame>",
				"<WorldWritingStyle>\nPlain, dry prose.\n</WorldWritingStyle>",
			} {
				if !strings.Contains(promptText, want) {
					t.Errorf("memory writer prompt lacks %q:\n%s", want, promptText)
				}
			}
		})
	}
}

func TestKeyedLoreAnchoringAcrossIDGapAndUnpromptedEntries(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 2000)
	r.model.Queue("narration",
		mock.Reply{Text: "Nothing special yet."},
		mock.Reply{Text: "The sunstone glints in the dark."},
		mock.Reply{Text: "Wait, Sera? No, wait, Aria mentioned Sera."},
	)
	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "First look."})
	msgs, err := r.store.Story(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	lastID := msgs[len(msgs)-1].ID
	if rep := r.engine.Delete(t.Context(), r.ref(), lastID); rep.Refusal != nil {
		t.Fatalf("Delete refused: %+v", rep.Refusal)
	}
	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "I ask about Sera."})
	msgs, err = r.store.Story(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) < 2 {
		t.Fatalf("story len = %d", len(msgs))
	}
	inputMsg := msgs[len(msgs)-2]
	narrMsg := msgs[len(msgs)-1]
	if got := inputMsg.Swipes[0].State.LoadedEntries.Characters["sera"]; got != inputMsg.ID {
		t.Fatalf("Sera anchored at %d on input, want %d", got, inputMsg.ID)
	}
	if got := narrMsg.Swipes[0].State.LoadedEntries.Lore["relic"]; got != narrMsg.ID {
		t.Fatalf("Relic anchored at %d on narration, want %d", got, narrMsg.ID)
	}
	r.model.Queue("narration", mock.Reply{Text: "Only silence follows."})
	if rep := r.engine.Retry(t.Context(), r.ref(), narrMsg.ID); rep.Refusal != nil {
		t.Fatalf("Retry refused: %+v", rep.Refusal)
	}
	r.waitIdle()
	msgs, err = r.store.Story(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	retried := msgs[len(msgs)-1]
	if _, stillLoaded := retried.Swipes[retried.ActiveSwipeIndex].State.LoadedEntries.Lore["relic"]; stillLoaded {
		t.Fatal("expected relic to drop on retried swipe without sunstone")
	}
	if rep := r.engine.SwitchSwipe(t.Context(), r.ref(), retried.ID, 1); rep.Refusal != nil {
		t.Fatalf("SwitchSwipe refused: %+v", rep.Refusal)
	}
	msgs, err = r.store.Story(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	if got := msgs[len(msgs)-1].Swipes[0].State.LoadedEntries.Lore["relic"]; got != retried.ID {
		t.Fatalf("switching back lost relic anchor: got %d", got)
	}
	r2 := newMemRig(t, 4096, 2000)
	r2.model.Queue("narration", mock.Reply{Text: "She whispered about the sunstone."})
	r2.send(jobspec.Action{Kind: jobspec.Typed, Text: "I listen quietly."})
	llmRows, err := r2.store.ListLLMMessages(t.Context(), &r2.game, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(llmRows) == 0 || len(llmRows[0].UnpromptedEntries) != 1 || !strings.Contains(llmRows[0].UnpromptedEntries[0], `"relic"`) {
		t.Fatalf("unprompted entries = %+v, want relic", llmRows)
	}
}

func TestSplitCutChainsCardChangesIntoSecondWriterCall(t *testing.T) {
	t.Parallel()
	// Opening (~99) + hugeA (~2500) + hugeB (~2500) + hugeC (~2500) + hugeD (~2500) exceeds maxHistory (7000),
	// dropping [opening, hugeA] (~2599 <= 4000) and [hugeB] (~2500 <= 4000) in two writer calls.
	r := newMemRig(t, 32768, 7000)
	hugeA := strings.Repeat("word ", 2000)
	hugeB := strings.Repeat("tale ", 2000)
	hugeC := strings.Repeat("epic ", 2000)
	hugeD := strings.Repeat("saga ", 2000)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		_, e := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: hugeA, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: hugeB, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: hugeC, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: hugeD, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
		)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	firstReply := `{"entries":[{"from":1,"to":2,"time":"Day 1","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Aria resigned."}],"card_changes":[{"card":"Aria","field":"scenario","replaces":"Guards the keep.","text":"Resigned from the watch.","message":2}]}`
	secondReply := `{"entries":[{"from":3,"to":3,"time":"Day 2","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Aria moved on."}],"card_changes":[]}`
	r.model.Queue("memory", mock.Reply{Text: firstReply}, mock.Reply{Text: secondReply}).
		Queue("narration", mock.Reply{Text: "Final scene."})
	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "I wait."})

	reqs := r.model.Requests()
	var memReqs []ports.ModelRequest
	for _, req := range reqs {
		if mock.KindOf(req) == "memory" {
			memReqs = append(memReqs, req)
		}
	}
	if len(memReqs) != 2 {
		t.Fatalf("memory calls = %d, want 2 (total reqs %d, max cut=%d)", len(memReqs), len(reqs), prompt.MemoryWriterCallTokens)
	}
	if !strings.Contains(requestText(memReqs[1]), "Resigned from the watch.") {
		t.Fatalf("second memory call did not chain first call's card change")
	}
}

func TestOverlappingDelayedWriteAheadSkipsAlreadySavedEntries(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	longNarration := strings.Repeat("stone ", 160)
	gate := make(chan struct{})
	memJSON := `{"entries":[{"from":1,"to":99,"time":"Day 1","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Duplicate candidate."}],"card_changes":[{"card":"Aria","field":"scenario","replaces":"Guards the keep.","text":"Updated once.","message":1}]}`
	r.model.Queue("narration", mock.Reply{Text: longNarration}, mock.Reply{Text: "Second beat."}).
		Queue("memory", mock.Reply{Gate: gate, Text: memJSON}, mock.Reply{Text: memJSON})

	if rep := r.engine.Send(t.Context(), r.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "First look."}); rep.Refusal != nil {
		t.Fatalf("first Send refused: %+v", rep.Refusal)
	}
	for {
		reqs := r.model.Requests()
		if len(reqs) >= 2 && mock.KindOf(reqs[1]) == "memory" {
			break
		}
		<-r.model.Started()
	}
	if rep := r.engine.Send(t.Context(), r.ref(), jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)}); rep.Refusal != nil {
		t.Fatalf("second Send refused: %+v", rep.Refusal)
	}
	for {
		ch := r.waiter.next()
		entries, _ := r.store.MemoryEntries(t.Context(), r.game)
		if len(entries) > 0 {
			break
		}
		<-ch
	}
	close(gate)
	r.waitIdle()

	entries, err := r.store.MemoryEntries(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, e := range entries {
		if e.FirstMessageID == 1 {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("entries covering msg 1 = %d (%+v), want 1 (no duplicate)", count, entries)
	}
	changes, err := r.store.CardChanges(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	changeCount := 0
	for _, c := range changes {
		if c.NewText == "Updated once." {
			changeCount++
		}
	}
	if changeCount != 1 {
		t.Fatalf("card changes = %d (%+v), want 1 (no duplicate)", changeCount, changes)
	}
}

func TestRetryAndDeleteScopeMemoryEntriesAndCardChanges(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	longNarration := strings.Repeat("hall ", 160)
	mem1 := `{"entries":[{"from":1,"to":99,"time":"Day 1","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Swipe one memory."}],"card_changes":[{"card":"Aria","field":"scenario","replaces":"Guards the keep.","text":"Swipe one scenario.","message":1}]}`
	mem2 := `{"entries":[{"from":1,"to":99,"time":"Day 1","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Swipe two memory."}],"card_changes":[{"card":"Aria","field":"scenario","replaces":"Guards the keep.","text":"Swipe two scenario.","message":1}]}`
	r.model.Queue("narration", mock.Reply{Text: longNarration}, mock.Reply{Text: longNarration}, mock.Reply{Text: "After delete."}).
		Queue("memory", mock.Reply{Text: mem1}, mock.Reply{Text: mem2})

	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "Look around."})
	msgs, err := r.store.Story(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	lastID := msgs[len(msgs)-1].ID
	if rep := r.engine.Retry(t.Context(), r.ref(), lastID); rep.Refusal != nil {
		t.Fatalf("Retry refused: %+v", rep.Refusal)
	}
	r.waitIdle()
	entries, err := r.store.MemoryEntries(t.Context(), r.game)
	if err != nil || len(entries) != 1 || entries[0].WhatHappened != "Swipe two memory." {
		t.Fatalf("after retry entries = (%+v, %v)", entries, err)
	}
	changes, err := r.store.CardChanges(t.Context(), r.game)
	if err != nil || len(changes) != 1 || changes[0].NewText != "Swipe two scenario." {
		t.Fatalf("after retry changes = (%+v, %v)", changes, err)
	}
	if rep := r.engine.Delete(t.Context(), r.ref(), lastID); rep.Refusal != nil {
		t.Fatalf("Delete refused: %+v", rep.Refusal)
	}
	entries, err = r.store.MemoryEntries(t.Context(), r.game)
	if err != nil || len(entries) != 0 {
		t.Fatalf("after delete entries = (%+v, %v), want 0", entries, err)
	}
	changes, err = r.store.CardChanges(t.Context(), r.game)
	if err != nil || len(changes) != 0 {
		t.Fatalf("after delete changes = (%+v, %v), want 0", changes, err)
	}
}

func TestCutAndWriteAheadHonorSettingsSnapshot(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	longNote := strings.Repeat("note ", 120)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(
			story.NewMessage{
				Kind:      story.MessageTypedInput,
				Timestamp: storetest.Now,
				Swipe:     story.NewSwipe{Text: "I step inside.", State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}},
			},
			story.NewMessage{
				Kind:      story.MessageNarration,
				Timestamp: storetest.Now,
				Swipe:     story.NewSwipe{Text: strings.Repeat("stone ", 260), State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}},
			},
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.Perspective = world.PerspectiveThird
		g.Settings.Tense = world.TensePast
		g.Settings.AuthorsNote = ""
		return tx.UpdateGameSettings(g.Name, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	gLive, err := r.store.Game(t.Context(), r.game)
	if err != nil {
		t.Fatal(err)
	}
	gLive.Settings.Presets.System = "missing_live_sys"
	gLive.Settings.Presets.Impersonate = "missing_live_imp"
	if err := memstore.SetLegacyGamePresets(r.store, r.game, gLive.Settings.NarratorMode, gLive.Settings.Presets); err != nil {
		t.Fatal(err)
	}

	snap := jobspec.Settings{
		Presets:     settings.ModePresetBundle{System: "sys", Impersonate: "imp"},
		Perspective: "second",
		Tense:       "present",
		AuthorsNote: longNote,
	}
	sm := r.bridge.StoryMemory()
	gid := r.game

	plan, err := sm.Cut(t.Context(), jobspec.Call{
		Game: gid, JobID: 1, Kind: jobspec.CallNarration,
		Action: jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)}, Settings: snap,
	}, nil)
	if err != nil {
		t.Fatalf("Cut(narration) returned error: %v", err)
	}
	if !plan.Due || len(plan.Messages) == 0 {
		t.Fatalf("Cut(narration) plan = %+v, want Due with messages", plan)
	}

	plan, err = sm.Cut(t.Context(), jobspec.Call{
		Game: gid, JobID: 2, Kind: jobspec.CallImpersonate, Settings: snap,
	}, nil)
	if err != nil {
		t.Fatalf("Cut(impersonate) returned error: %v", err)
	}
	if !plan.Due || len(plan.Messages) == 0 {
		t.Fatalf("Cut(impersonate) plan = %+v, want Due with messages", plan)
	}

	plan, err = sm.WriteAhead(t.Context(), jobspec.Call{
		Game: gid, JobID: 3, Kind: jobspec.CallMemory, Settings: snap,
	}, nil)
	if err != nil {
		t.Fatalf("WriteAhead returned error: %v", err)
	}
	if !plan.Due || len(plan.Messages) == 0 {
		t.Fatalf("WriteAhead plan = %+v, want Due with messages", plan)
	}

	// With maxContext=1800, InputLimit=1288 and reserve=225, so a 313-token AuthorsNote flips both calls from Due=false to Due=true.
	rNote := newMemRig(t, 1800, 1000)
	if err := rNote.store.Update(t.Context(), rNote.game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:      story.MessageNarration,
			Timestamp: storetest.Now,
			Swipe:     story.NewSwipe{Text: strings.Repeat("hall ", 150), State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	smNote := rNote.bridge.StoryMemory()
	gidNote := rNote.game
	standInAction := jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)}
	snapNote := jobspec.Settings{
		Presets:     settings.ModePresetBundle{System: "sys", Impersonate: "imp"},
		Perspective: "third",
		Tense:       "past",
		AuthorsNote: strings.Repeat("note ", 250),
	}
	liveNoteCut, err := smNote.Cut(t.Context(), jobspec.Call{Game: gidNote, JobID: 4, Kind: jobspec.CallNarration, Action: standInAction, Settings: rNote.settingsSnapshot()}, nil)
	if err != nil {
		t.Fatalf("live AuthorsNote Cut error: %v", err)
	}
	snapNoteCut, err := smNote.Cut(t.Context(), jobspec.Call{Game: gidNote, JobID: 5, Kind: jobspec.CallNarration, Action: standInAction, Settings: snapNote}, nil)
	if err != nil {
		t.Fatalf("snapshot AuthorsNote Cut error: %v", err)
	}
	if liveNoteCut.Due || !snapNoteCut.Due {
		t.Fatalf("AuthorsNote snapshot Cut: want live Due=false snap Due=true, got live=%+v snap=%+v", liveNoteCut, snapNoteCut)
	}
	liveNoteWA, err := smNote.WriteAhead(t.Context(), jobspec.Call{Game: gidNote, JobID: 6, Kind: jobspec.CallMemory, Settings: rNote.settingsSnapshot()}, nil)
	if err != nil {
		t.Fatalf("live AuthorsNote WriteAhead error: %v", err)
	}
	snapNoteWA, err := smNote.WriteAhead(t.Context(), jobspec.Call{Game: gidNote, JobID: 7, Kind: jobspec.CallMemory, Settings: snapNote}, nil)
	if err != nil {
		t.Fatalf("snapshot AuthorsNote WriteAhead error: %v", err)
	}
	if liveNoteWA.Due || !snapNoteWA.Due {
		t.Fatalf("AuthorsNote snapshot WriteAhead: want live Due=false snap Due=true, got live=%+v snap=%+v", liveNoteWA, snapNoteWA)
	}

	// With 240 repetitions of "{{narrative_perspective}} {{narrative_tense}} ":
	// "third past" = 2640 chars (660 tokens), "second present" = 3600 chars (900 tokens) — a 240-token gap.
	r2 := newMemRig(t, 2400, 1000)
	if err := r2.store.Update(t.Context(), r2.game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:      story.MessageNarration,
			Timestamp: storetest.Now,
			Swipe:     story.NewSwipe{Text: strings.Repeat("hall ", 150), State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	bigStyle := preset.Preset{
		ID: "sys_style", Name: "Style", Type: preset.System, Role: "Style.",
		AllowedModes: []world.NarratorMode{world.ModeNovel},
		Instructions: strings.Repeat("{{narrative_perspective}} {{narrative_tense}} ", 240),
	}
	impStyle := bigStyle
	impStyle.ID = "imp_style"
	impStyle.Type = preset.Impersonate
	if err := r2.store.SavePreset(t.Context(), bigStyle); err != nil {
		t.Fatal(err)
	}
	if err := r2.store.SavePreset(t.Context(), impStyle); err != nil {
		t.Fatal(err)
	}
	if err := r2.store.Update(t.Context(), r2.game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.Presets.System = "sys_style"
		g.Settings.Presets.Impersonate = "imp_style"
		g.Settings.Perspective = world.PerspectiveThird
		g.Settings.Tense = world.TensePast
		return tx.UpdateGameSettings(g.Name, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	sm2 := r2.bridge.StoryMemory()
	gid2 := r2.game
	livePlan, err := sm2.Cut(t.Context(), jobspec.Call{Game: gid2, JobID: 10, Kind: jobspec.CallNarration, Action: standInAction, Settings: r2.settingsSnapshot()}, nil)
	if err != nil {
		t.Fatalf("live Cut error: %v", err)
	}
	snapStyle := jobspec.Settings{
		Presets:     settings.ModePresetBundle{System: "sys_style", Impersonate: "imp_style"},
		Perspective: "second",
		Tense:       "present",
	}
	snapPlan, err := sm2.Cut(t.Context(), jobspec.Call{Game: gid2, JobID: 11, Kind: jobspec.CallNarration, Action: standInAction, Settings: snapStyle}, nil)
	if err != nil {
		t.Fatalf("snapshot Cut error: %v", err)
	}
	if livePlan.Due || !snapPlan.Due {
		t.Fatalf("expected live (third/past) Due=false and snapshot (second/present) Due=true, got live=%+v snap=%+v", livePlan, snapPlan)
	}
	liveWA, err := sm2.WriteAhead(t.Context(), jobspec.Call{Game: gid2, JobID: 12, Kind: jobspec.CallMemory, Settings: r2.settingsSnapshot()}, nil)
	if err != nil {
		t.Fatalf("live WriteAhead error: %v", err)
	}
	snapWA, err := sm2.WriteAhead(t.Context(), jobspec.Call{Game: gid2, JobID: 13, Kind: jobspec.CallMemory, Settings: snapStyle}, nil)
	if err != nil {
		t.Fatalf("snapshot WriteAhead error: %v", err)
	}
	if liveWA.Due || !snapWA.Due {
		t.Fatalf("expected write-ahead live Due=false and snapshot Due=true, got live=%+v snap=%+v", liveWA, snapWA)
	}
}

func TestWriteAheadSavesOnceAndFailedWriteAheadOrNarratorErrorPersistsNothing(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	longNarration := strings.Repeat("stone ", 160)
	memJSON := `{"entries":[{"from":1,"to":99,"time":"Day 1, dawn","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Aria waited."}],"card_changes":[]}`
	r.model.Queue("narration", mock.Reply{Text: longNarration}).
		Queue("memory", mock.Reply{Text: memJSON})
	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "I wait."})
	if entries, err := r.store.MemoryEntries(t.Context(), r.game); err != nil || len(entries) != 1 {
		t.Fatalf("after normal write-ahead entries = (%+v, %v), want 1", entries, err)
	}

	rFail := newMemRig(t, 4096, 450)
	rFail.model.Queue("narration", mock.Reply{Text: longNarration}).
		Queue("memory", mock.Reply{Text: "not json"}, mock.Reply{Text: "still not json"})
	rFail.send(jobspec.Action{Kind: jobspec.Typed, Text: "I wait."})
	if entries, err := rFail.store.MemoryEntries(t.Context(), rFail.game); err != nil || len(entries) != 0 {
		t.Fatalf("after failed write-ahead entries = (%+v, %v), want 0", entries, err)
	}
	memCalls := 0
	for _, req := range rFail.model.Requests() {
		if mock.KindOf(req) == "memory" {
			memCalls++
		}
	}
	if memCalls != 2 {
		t.Fatalf("failed write-ahead made %d memory attempts, want 2", memCalls)
	}
	allRows, err := rFail.store.ListAllLLMMessages(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var memRows int
	for _, row := range allRows {
		if row.Kind == story.CallStoryMemory {
			memRows++
		}
	}
	if memRows != 2 {
		t.Fatalf("failed write-ahead recorded %d memory rows, want 2", memRows)
	}

	rNarr := newMemRig(t, 4096, 450)
	if err := rNarr.store.Update(t.Context(), rNarr.game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:      story.MessageNarration,
			Timestamp: storetest.Now,
			Swipe:     story.NewSwipe{Text: longNarration, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	standIn := jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)}
	rNarr.model.Queue("memory", mock.Reply{Text: memJSON}).
		Queue("narration", mock.Reply{Err: errors.New("upstream 500")})
	rNarr.send(standIn)
	if entries, err := rNarr.store.MemoryEntries(t.Context(), rNarr.game); err != nil || len(entries) != 0 {
		t.Fatalf("after Narrator failure persisted entries = (%+v, %v), want 0", entries, err)
	}
	rNarr.model.Queue("memory", mock.Reply{Text: memJSON}).
		Queue("narration", mock.Reply{Text: "Next job succeeds."})
	rNarr.send(standIn)
	entries, err := rNarr.store.MemoryEntries(t.Context(), rNarr.game)
	if err != nil || len(entries) == 0 {
		t.Fatalf("after second Job entries = (%+v, %v), want saved entries", entries, err)
	}
	if entries[0].FirstMessageID != 1 || entries[0].WhatHappened != "Aria waited." {
		t.Fatalf("after second Job entries[0] = %+v, want cut covering msg 1", entries[0])
	}
	if len(entries) > 1 && entries[1].FirstMessageID <= entries[0].LastMessageID {
		t.Fatalf("after second Job found overlapping duplicate entry: %+v", entries)
	}
}

type memSpyModel struct {
	jobspec.Model
	calls    atomic.Int64
	lastSkip atomic.Bool
}

func (m *memSpyModel) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	m.calls.Add(1)
	res, err := m.Model.MemoryWriter(ctx, call)
	m.lastSkip.Store(res.Log.Skip)
	return res, err
}

func TestMemoryWriterMissingKeySkipsCallRecordAndPreservesHealth(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	spy := &memSpyModel{Model: r.bridge.Model()}
	eng := jobs.New(jobspec.Deps{
		Store: r.bridge.Store(), Model: spy, Clock: memTestClock{},
		StoryMemory: r.bridge.StoryMemory(), Ledger: revision.New(nil), Observer: r.waiter,
	})
	t.Cleanup(eng.Close)
	cfg, err := r.store.Settings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Connections[0].Provider = settings.ProviderOpenRouter
	cfg.Connections[0].APIKey = ""
	if err := r.store.SaveSettings(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:      story.MessageNarration,
			Timestamp: storetest.Now,
			Swipe:     story.NewSwipe{Text: strings.Repeat("stone ", 160), State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	if rep := eng.Send(t.Context(), r.ref(), jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)}); rep.Refusal != nil {
		t.Fatalf("Send refused: %+v", rep.Refusal)
	}
	for {
		ch := r.waiter.next()
		if !eng.Status(context.Background(), r.game).Busy {
			break
		}
		<-ch
	}

	if got := spy.calls.Load(); got != 1 {
		t.Fatalf("MemoryWriter calls = %d, want 1", got)
	}
	if !spy.lastSkip.Load() {
		t.Fatal("expected MemoryWriter to return CallLog{Skip: true} without API key")
	}
	if got := len(r.model.Requests()); got != 0 {
		t.Fatalf("model requests = %d, want 0 without API key", got)
	}
	rows, err := r.store.ListAllLLMMessages(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("recorded LLM messages = %+v, want 0 for skipped calls", rows)
	}
	entries, err := r.store.MemoryEntries(t.Context(), r.game)
	if err != nil || len(entries) != 0 {
		t.Fatalf("memory entries = (%+v, %v), want 0", entries, err)
	}
}

func TestDueNudgeChangesTheReservedCutOfCutAndWriteAhead(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 1800, 1000)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:      story.MessageNarration,
			Timestamp: storetest.Now,
			Swipe: story.NewSwipe{
				Text:  strings.Repeat("hall ", 150),
				State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}},
			},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	sm := r.bridge.StoryMemory()
	gid := r.game
	standIn := jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)}
	cut := func() jobspec.MemoryPlan {
		t.Helper()
		plan, err := sm.Cut(t.Context(), jobspec.Call{
			Game: gid, JobID: 1, Kind: jobspec.CallNarration, Action: standIn, Settings: r.settingsSnapshot(),
		}, nil)
		if err != nil {
			t.Fatalf("Cut: %v", err)
		}
		return plan
	}
	writeAhead := func() jobspec.MemoryPlan {
		t.Helper()
		plan, err := sm.WriteAhead(t.Context(), jobspec.Call{Game: gid, JobID: 2, Kind: jobspec.CallMemory, Settings: r.settingsSnapshot()}, nil)
		if err != nil {
			t.Fatalf("WriteAhead: %v", err)
		}
		return plan
	}
	if before := cut(); before.Due {
		t.Fatalf("Cut before the nudge is due: %+v", before)
	}
	if before := writeAhead(); before.Due {
		t.Fatalf("WriteAhead before the nudge is due: %+v", before)
	}

	if err := r.store.UpdateWorld(t.Context(), "w1", storetest.OnWorld(func(w *world.World) error {
		w.Triggers = append(w.Triggers, world.Trigger{Key: "whisper", Nudge: strings.Repeat("whisper ", 300)})
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if after := cut(); !after.Due || len(after.Messages) == 0 {
		t.Fatalf("Cut with a due nudge: %+v", after)
	}
	if after := writeAhead(); !after.Due || len(after.Messages) == 0 {
		t.Fatalf("WriteAhead with a due nudge: %+v", after)
	}

	evCut, err := sm.Cut(t.Context(), jobspec.Call{
		Game: gid, JobID: 3, Kind: jobspec.CallEvent, Fired: &jobspec.Fired{TriggerKey: "bell", Text: "A bell rings."}, Settings: r.settingsSnapshot(),
	}, nil)
	if err != nil {
		t.Fatalf("Cut(CallEvent): %v", err)
	}
	if evCut.Due {
		t.Fatalf("Cut(CallEvent) counted the due nudge: %+v", evCut)
	}
	if err := r.store.Update(t.Context(), gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(story.NewMessage{
			Kind:      story.MessageEventNarration,
			Timestamp: storetest.Now,
			Swipe: story.NewSwipe{
				Text:        "A bell rings.",
				EventRecord: &story.EventRecord{TriggerKey: "bell", Name: "Bell", Direction: "A bell rings."},
				State:       story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}},
			},
		})
		if err != nil {
			return err
		}
		_, err = tx.AddChatRequest(ids[0], "Shorter.")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	draftCut, err := sm.Cut(t.Context(), jobspec.Call{
		Game: gid, JobID: 4, Kind: jobspec.CallDraft, Settings: r.settingsSnapshot(),
	}, nil)
	if err != nil {
		t.Fatalf("Cut(CallDraft on event): %v", err)
	}
	if draftCut.Due {
		t.Fatalf("Cut(CallDraft on event) counted the due nudge: %+v", draftCut)
	}
}

func TestMemoryWritePersistsHistoryCutRecordAndHistoryStartMessageIDMatchesNarrator(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	var m1, m2, m3 ident.MessageID
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		msgs, err := tx.Story()
		if err != nil {
			return err
		}
		m1 = msgs[0].ID
		s2 := story.SwipeState{
			CurrentRoomID:     "hall",
			CharactersPresent: []ident.CharacterID{"aria", "sera"},
			LoadedEntries: story.LoadedEntries{
				Characters: map[ident.CharacterID]ident.MessageID{"sera": 2},
				Lore:       map[ident.LoreKey]ident.MessageID{"relic": 2},
			},
		}
		ids, err := tx.SaveText(
			story.NewMessage{
				Kind:      story.MessageTypedInput,
				Timestamp: storetest.Now,
				Swipe:     story.NewSwipe{Text: "Ask Sera about the sunstone. " + strings.Repeat("walk ", 180), State: s2},
			},
			story.NewMessage{
				Kind:      story.MessageNarration,
				Timestamp: storetest.Now,
				Swipe:     story.NewSwipe{Text: "Rain taps the stone keep. " + strings.Repeat("rain ", 220), State: s2},
			},
		)
		if err != nil {
			return err
		}
		m2, m3 = ids[0], ids[1]
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	r.model.Queue("memory", mock.Reply{Text: `{
		"entries": [{"from": 1, "to": 2, "time": "Evening", "place": "Hall", "took_part": ["Leon"], "others": [], "what_happened": "Entered the hall."}],
		"card_changes": []
	}`}, mock.Reply{Text: `{
		"entries": [{"from": 3, "to": 3, "time": "Night", "place": "Hall", "took_part": ["Leon"], "others": [], "what_happened": "Rain kept falling."}],
		"card_changes": []
	}`})
	r.model.Queue("narration", mock.Reply{Text: "The torch flickers."})
	r.model.Queue("options", mock.Reply{Text: "<Option>Listen</Option>"})

	r.send(jobspec.Action{Kind: jobspec.Typed, Text: "Listen at the door."})

	cuts, err := r.store.HistoryCuts(t.Context(), r.game)
	storetest.WantOK(t, "HistoryCuts", err)
	if len(cuts) == 0 {
		t.Fatal("expected at least one persisted HistoryCutRecord")
	}
	var sawDroppedRelic, sawDroppedSera bool
	for _, c := range cuts {
		if c.FirstLeftMessageID <= m1 || c.LastLeftMessageID >= m1 {
			for _, lk := range c.DroppedLoreIDs {
				if lk == "relic" {
					sawDroppedRelic = true
				}
			}
			for _, ch := range c.DroppedCharacterIDs {
				if ch == "sera" {
					sawDroppedSera = true
				}
			}
		}
	}
	if !sawDroppedRelic || !sawDroppedSera {
		t.Fatalf("expected relic and sera in dropped items across cuts %+v (m2=%d m3=%d)", cuts, m2, m3)
	}

	startID, err := storyview.New(r.store).HistoryStartMessageID(t.Context(), r.game)
	storetest.WantOK(t, "HistoryStartMessageID", err)
	if startID == nil || *startID <= m2 {
		t.Fatalf("HistoryStartMessageID = %v, want > %d", startID, m2)
	}
}
