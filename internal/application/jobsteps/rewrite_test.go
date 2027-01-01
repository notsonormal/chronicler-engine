package jobsteps_test

import (
	"context"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestDraftRoutesSlotParametersAndRecordsCallRewrite(t *testing.T) {
	t.Parallel()
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Scenarios[0].StartingRoomID = "yard"
	shipped.DefaultSettings.Connections = []settings.Connection{
		{ID: "conn-narr", Name: "Narr", Provider: settings.ProviderMock, Model: "m-narr", MaxContextTokens: 8192, MaxHistoryTokens: 4096, MaxOutputTokens: 512},
		{ID: "conn-imp", Name: "Imp", Provider: settings.ProviderMock, Model: "m-imp", MaxContextTokens: 8192, MaxHistoryTokens: 4096, MaxOutputTokens: 384},
	}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{
		Narration:   "conn-narr",
		Impersonate: "conn-imp",
		Quantifier:  "conn-narr",
		Options:     "conn-narr",
	}
	shipped.DefaultSettings.Agents = []settings.Agent{
		{Name: "quantifier", AgentType: "quantifier", Enabled: false},
		{Name: "options", AgentType: "options", Enabled: false},
	}
	sysTemp, impTemp := 0.25, 0.8
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	ctx := context.Background()
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	storetest.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = st.Close() })
	for _, p := range []preset.Preset{
		{ID: "sys-rw", Name: "Sys RW", Type: preset.System, Role: "Agency Rule.", AllowedModes: both, Parameters: preset.GenerationParameters{Temperature: &sysTemp}},
		{ID: "imp-rw", Name: "Imp RW", Type: preset.Impersonate, Role: "Write as the player.", AllowedModes: both, Parameters: preset.GenerationParameters{Temperature: &impTemp}},
	} {
		storetest.WantOK(t, "SavePreset", st.SavePreset(ctx, p))
	}
	gs := storetest.SampleGameSettings()
	gs.Presets.System = "sys-rw"
	gs.Presets.Impersonate = "imp-rw"
	gid, err := st.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rw", DisplayName: "RW", Settings: gs})
	storetest.WantOK(t, "CreateGame", err)

	m := mock.New()
	m.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Draft one."},
		mock.Reply{Text: "Draft two."},
		mock.Reply{Text: "Revised draft one."},
		mock.Reply{Text: "Input draft."},
	)
	b := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clock, func(string) string { return "" }, nil)
	ledger := revision.New(nil)
	eng := jobs.New(jobspec.Deps{Store: b.Store(), Model: b.Model(), Clock: clock, StoryMemory: b.StoryMemory(), Ledger: ledger})
	t.Cleanup(eng.Close)
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: gid}
	env := &dockEnv{store: st, model: m, eng: eng, gid: gid, gameID: gid, ref: ref}

	if r := eng.Send(ctx, ref, jobspec.Action{Kind: jobspec.Typed, Text: "I walk north."}); r.Refusal != nil {
		t.Fatalf("Send refused: %+v", r.Refusal)
	}
	env.waitIdle(t)
	msgs, _ := st.Story(ctx, gid)
	narrID := msgs[len(msgs)-1].ID

	if r := eng.Rewrite(ctx, ref, narrID, "Make it longer"); r.Refusal != nil {
		t.Fatalf("Rewrite narration refused: %+v", r.Refusal)
	}
	env.waitIdle(t)
	if r := eng.AnotherDraft(ctx, ref, narrID); r.Refusal != nil {
		t.Fatalf("AnotherDraft refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	chats, _ := st.RewriteChats(ctx, gid)
	firstDraftID := chats[msgs[len(msgs)-1].ID].Requests[0].Drafts[0].ID
	revBefore := ledger.Revision()
	if r := eng.DraftShow(ctx, ref, narrID, firstDraftID); r.Refusal != nil {
		t.Fatalf("DraftShow refused: %+v", r.Refusal)
	}
	if ledger.Revision() <= revBefore {
		t.Fatalf("DraftShow did not raise revision: before=%d after=%d", revBefore, ledger.Revision())
	}
	chats, _ = st.RewriteChats(ctx, gid)
	if got := chats[msgs[len(msgs)-1].ID].Requests[0].ShownDraft; got != 0 {
		t.Fatalf("DraftShow did not persist ShownDraft: got %d, want 0", got)
	}

	if r := eng.Rewrite(ctx, ref, narrID, "Shorter"); r.Refusal != nil {
		t.Fatalf("Follow-up Rewrite refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	if r := eng.Delete(ctx, ref, narrID); r.Refusal != nil {
		t.Fatalf("Delete refused: %+v", r.Refusal)
	}
	msgs, _ = st.Story(ctx, gid)
	inputID := msgs[len(msgs)-1].ID
	if r := eng.Rewrite(ctx, ref, inputID, "Say it with more fear"); r.Refusal != nil {
		t.Fatalf("Rewrite input refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	reqs := m.Requests()
	if len(reqs) != 5 {
		t.Fatalf("got %d requests, want 5", len(reqs))
	}
	narrDraftReq := reqs[1]
	if narrDraftReq.Connection.ID != "conn-narr" || narrDraftReq.Temperature == nil || *narrDraftReq.Temperature != sysTemp {
		t.Fatalf("narration draft conn/temp = %s / %v", narrDraftReq.Connection.ID, narrDraftReq.Temperature)
	}
	if !strings.Contains(requestText(narrDraftReq), "Agency Rule.") || strings.Contains(requestText(narrDraftReq), "Write as the player.") {
		t.Fatalf("narration draft preset mismatch: %s", requestText(narrDraftReq))
	}
	followUpText := requestText(reqs[3])
	if !strings.Contains(followUpText, "<Draft>Draft one.</Draft>") || strings.Contains(followUpText, "Draft two.") {
		t.Fatalf("follow-up draft did not honor DraftShow: %s", followUpText)
	}
	inputDraftReq := reqs[4]
	if inputDraftReq.Connection.ID != "conn-imp" || inputDraftReq.Temperature == nil || *inputDraftReq.Temperature != impTemp {
		t.Fatalf("input draft conn/temp = %s / %v", inputDraftReq.Connection.ID, inputDraftReq.Temperature)
	}
	if !strings.Contains(requestText(inputDraftReq), "Write as the player.") || strings.Contains(requestText(inputDraftReq), "Agency Rule.") {
		t.Fatalf("input draft preset mismatch: %s", requestText(inputDraftReq))
	}

	llmRows, err := st.ListLLMMessages(ctx, &gid, 10)
	storetest.WantOK(t, "ListLLMMessages", err)
	rwCount := 0
	for _, row := range llmRows {
		if row.Kind == story.CallRewrite {
			rwCount++
		}
	}
	if rwCount != 4 {
		t.Fatalf("recorded CallRewrite messages = %d, want 4", rwCount)
	}
}

func TestDraftJobWritesMemoryAheadOfDraftAndUseDraftExcludesOwnSceneCardChange(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	longA := strings.Repeat("alpha ", 300)
	longB := strings.Repeat("beta ", 160)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "Step one.", State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: longA, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "Step two.", State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: longB, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
		)
		if err != nil {
			return err
		}
		lastID := ids[3]
		_, err = tx.SaveMemoryEntries(lastID, 0, []story.NewMemoryEntry{
			{FirstMessageID: 1, LastMessageID: 2, StoryTime: "Day 1", Place: "Hall", TookPart: []string{"Leon", "Aria"}, WhatHappened: "Earlier scene kept.", Position: 0},
			{FirstMessageID: 3, LastMessageID: lastID, StoryTime: "Day 1", Place: "Hall", TookPart: []string{"Leon", "Aria"}, WhatHappened: "Own scene dropped.", Position: 1},
		})
		if err != nil {
			return err
		}
		_, err = tx.SaveCardChanges(lastID, 0, []story.NewCardChange{
			{Origin: story.OriginMemoryWriter, SourceMessageID: 1, TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria", Field: story.FieldScenario, ReplacedText: "Guards the keep.", NewText: "Earlier change kept."},
			{Origin: story.OriginMemoryWriter, SourceMessageID: 3, TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria", Field: story.FieldSecrets, ReplacedText: "", NewText: "Own scene change dropped."},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	msgs, _ := r.store.Story(t.Context(), r.game)
	lastID := msgs[len(msgs)-1].ID
	r.model.Queue("narration", mock.Reply{Text: "Drafted rewrite."})
	if rep := r.engine.Rewrite(t.Context(), r.ref(), lastID, "Tighter."); rep.Refusal != nil {
		t.Fatalf("Rewrite refused: %+v", rep.Refusal)
	}
	r.waitIdle()

	var draftReq ports.ModelRequest
	for _, req := range r.model.Requests() {
		if mock.KindOf(req) == "narration" {
			draftReq = req
		}
	}
	draftPrompt := requestText(draftReq)
	if !strings.Contains(draftPrompt, "Earlier scene kept.") || strings.Contains(draftPrompt, "Own scene dropped.") {
		t.Fatalf("draft prompt memory filter wrong: %s", draftPrompt)
	}
	if !strings.Contains(draftPrompt, "Earlier change kept.") || strings.Contains(draftPrompt, "Own scene change dropped.") {
		t.Fatalf("draft prompt card change filter wrong: %s", draftPrompt)
	}

	chats, _ := r.store.RewriteChats(t.Context(), r.game)
	draftID := chats[msgs[len(msgs)-1].ID].Requests[0].Drafts[0].ID
	r.model.Queue("memory", mock.Reply{Text: `{"entries":[{"from":3,"to":99,"time":"Day 1","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Rewritten scene."}],"card_changes":[]}`})
	if rep := r.engine.DraftUse(t.Context(), r.ref(), lastID, draftID); rep.Refusal != nil {
		t.Fatalf("DraftUse refused: %+v", rep.Refusal)
	}
	r.waitIdle()

	changes, _ := r.store.CardChanges(t.Context(), r.game)
	if len(changes) != 1 || changes[0].NewText != "Earlier change kept." {
		t.Fatalf("after UseDraft card changes = %+v, want only earlier change", changes)
	}
}

func TestDraftUseRefusesInvalidStartStateRoom(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 1000)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "Go.", State: story.SwipeState{CurrentRoomID: "ghost_room"}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "Valid room.", State: story.SwipeState{CurrentRoomID: "hall"}}},
		)
		if err != nil {
			return err
		}
		reqID, err := tx.AddChatRequest(ids[1], "Shorter.")
		if err != nil {
			return err
		}
		_, err = tx.StoreDraft(ids[1], reqID, "Draft.", nil)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	msgs, _ := r.store.Story(t.Context(), r.game)
	last := msgs[len(msgs)-1]
	chats, _ := r.store.RewriteChats(t.Context(), r.game)
	draftID := chats[last.ID].Requests[0].Drafts[0].ID

	rep := r.engine.DraftUse(t.Context(), r.ref(), last.ID, draftID)
	if rep.Refusal == nil || rep.Refusal.Status != 500 || !strings.Contains(strings.Join(rep.Refusal.Lines, " "), "ghost_room") {
		t.Fatalf("DraftUse invalid start room = %+v, want 500 naming ghost_room", rep.Refusal)
	}
	msgsAfter, _ := r.store.Story(t.Context(), r.game)
	if len(msgsAfter[len(msgsAfter)-1].Swipes) != 1 {
		t.Fatalf("DraftUse added swipe despite invalid start room")
	}
	chatsAfter, _ := r.store.RewriteChats(t.Context(), r.game)
	if chatsAfter[last.ID].Requests[0].Drafts[0].Used {
		t.Fatalf("DraftUse marked draft used despite failure")
	}
}

func TestDraftJobPersistsMemoryEntryAtOnceAndNextActionSkipsWriter(t *testing.T) {
	t.Parallel()
	// History fits opening + short narration, but adding the Draft prompt's <Rewrite> block pushes
	// opening out of the history space so Draft Job writes the memory entry immediately onto the
	// rewritten Swipe (story_memory.md #29 and #32).
	r := newMemRig(t, 4096, 450)
	longPrior := strings.Repeat("shadow ", 260)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "I step in.", State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: longPrior, State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "Short ending.", State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	msgs, _ := r.store.Story(t.Context(), r.game)
	lastID := msgs[len(msgs)-1].ID
	memJSON := `{"entries":[{"from":1,"to":99,"time":"Day 1, dawn","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Written during draft job."}],"card_changes":[]}`
	r.model.Queue("memory", mock.Reply{Text: memJSON}).
		Queue("narration", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "boom"}})
	longRequest := strings.Repeat("revise ", 140)
	if rep := r.engine.Rewrite(t.Context(), r.ref(), lastID, longRequest); rep.Refusal != nil {
		t.Fatalf("Rewrite refused: %+v", rep.Refusal)
	}
	r.waitIdle()

	entries, err := r.store.MemoryEntries(t.Context(), r.game)
	if err != nil || len(entries) != 1 || entries[0].WhatHappened != "Written during draft job." {
		t.Fatalf("after failed Draft job memory entries = (%+v, %v), want persisted entry", entries, err)
	}
	msgs, _ = r.store.Story(t.Context(), r.game)
	if len(msgs[len(msgs)-1].Swipes) != 1 {
		t.Fatalf("Draft job must not add a swipe")
	}
	reqsBefore := len(r.model.Requests())
	r.model.Queue("narration", mock.Reply{Text: "Next beat."})
	r.send(jobspec.Action{Kind: jobspec.Typed, Text: strings.Repeat("x", prompt.StandInInputTokens*4)})
	afterReqs := r.model.Requests()[reqsBefore:]
	var nextNarr ports.ModelRequest
	for _, req := range afterReqs {
		if mock.KindOf(req) == "memory" {
			text := requestText(req)
			if strings.Contains(text, "Opening stone hall.") || strings.Contains(text, "I step in.") {
				t.Fatalf("next Action re-ran memory writer for already persisted msg 1..2:\n%s", text)
			}
		}
		if mock.KindOf(req) == "narration" {
			nextNarr = req
		}
	}
	if !strings.Contains(requestText(nextNarr), "Written during draft job.") {
		t.Fatalf("next Action did not show Draft job's persisted memory entry: %s", requestText(nextNarr))
	}
}

func TestDraftUseOnTypedInputHoldsSendForWriteAheadAndKeepsFailureLine(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 450)
	longDraft := strings.Repeat("stride ", 260)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "I walk north.", State: story.SwipeState{CurrentRoomID: "hall", CharactersPresent: []ident.CharacterID{"aria"}}}},
		)
		if err != nil {
			return err
		}
		reqID, err := tx.AddChatRequest(ids[0], "Make it longer.")
		if err != nil {
			return err
		}
		_, err = tx.StoreDraft(ids[0], reqID, longDraft, nil)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	msgs, _ := r.store.Story(t.Context(), r.game)
	inputMsg := msgs[len(msgs)-1]
	chats, _ := r.store.RewriteChats(t.Context(), r.game)
	draftID := chats[inputMsg.ID].Requests[0].Drafts[0].ID

	r.model.Queue("narration", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "fail"}})
	if rep := r.engine.Rewrite(t.Context(), r.ref(), inputMsg.ID, "Another try"); rep.Refusal != nil {
		t.Fatalf("Rewrite refused: %+v", rep.Refusal)
	}
	r.waitIdle()
	failBefore, hasFail := r.engine.Failure(t.Context(), r.game)
	if !hasFail {
		t.Fatal("expected failure line before DraftUse")
	}

	gate := make(chan struct{})
	r.model.Queue("memory", mock.Reply{Gate: gate, Text: `{"entries":[{"from":1,"to":99,"time":"Day 1","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"Input WA."}],"card_changes":[]}`})
	if rep := r.engine.DraftUse(t.Context(), r.ref(), inputMsg.ID, draftID); rep.Refusal != nil {
		t.Fatalf("DraftUse refused: %+v", rep.Refusal)
	}
	started := false
	for !started {
		for _, req := range r.model.Requests() {
			if mock.KindOf(req) == "memory" {
				started = true
				break
			}
		}
		if started {
			break
		}
		if !r.engine.Status(t.Context(), r.game).Busy {
			t.Fatalf("DraftUse ended before calling memory writer; requests=%d", len(r.model.Requests()))
		}
		<-r.model.Started()
	}
	st := r.engine.Status(t.Context(), r.game)
	if !st.Busy || !st.SendHeld || st.Label != jobspec.LabelMemory {
		t.Fatalf("during typed Input DraftUse write-ahead status = %+v", st)
	}
	if rep := r.engine.Send(t.Context(), r.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "blocked"}); rep.Refusal == nil || rep.Refusal.Status != 409 {
		t.Fatalf("Send during typed Input DraftUse write-ahead = %+v, want 409", rep.Refusal)
	}
	close(gate)
	r.waitIdle()

	failAfter, hasFailAfter := r.engine.Failure(t.Context(), r.game)
	if !hasFailAfter || failAfter.Line != failBefore.Line {
		t.Fatalf("typed Input DraftUse altered failure line: before=%+v after=%+v (%v)", failBefore, failAfter, hasFailAfter)
	}
	for _, req := range r.model.Requests()[1:] {
		if k := mock.KindOf(req); k != "memory" {
			t.Fatalf("unexpected non-memory call after typed Input DraftUse: %s", k)
		}
	}
}

func TestDraftUseOnTypedInputAfterRestartRecordsLoadedEntries(t *testing.T) {
	t.Parallel()
	r := newMemRig(t, 4096, 4096)
	if err := r.store.Update(t.Context(), r.game, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: storetest.Now, Swipe: story.NewSwipe{Text: "I walk in.", State: story.SwipeState{CurrentRoomID: "ghost_room"}}},
		)
		if err != nil {
			return err
		}
		reqID, err := tx.AddChatRequest(ids[0], "Mention relic and courier.")
		if err != nil {
			return err
		}
		_, err = tx.StoreDraft(ids[0], reqID, "I take the sunstone from Sera.", nil)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	msgs, _ := r.store.Story(t.Context(), r.game)
	inputMsg := msgs[len(msgs)-1]
	chats, _ := r.store.RewriteChats(t.Context(), r.game)
	draftID := chats[inputMsg.ID].Requests[0].Drafts[0].ID

	clk := storetest.NewClock(storetest.BaseTime())
	restartedSteps := jobsteps.New(r.store, func(settings.Connection) (ports.Model, error) { return r.model, nil }, clk, func(string) string { return "" }, nil)
	restartedEng := jobs.New(jobspec.Deps{Store: restartedSteps.Store(), Model: restartedSteps.Model(), Clock: clk, StoryMemory: restartedSteps.StoryMemory()})
	t.Cleanup(restartedEng.Close)

	if rep := restartedEng.DraftUse(t.Context(), r.ref(), inputMsg.ID, draftID); rep.Refusal != nil {
		t.Fatalf("typed Input DraftUse after restart refused: %+v", rep.Refusal)
	}

	msgsAfter, _ := r.store.Story(t.Context(), r.game)
	last := msgsAfter[len(msgsAfter)-1]
	sw := last.Swipes[last.ActiveSwipeIndex]
	if _, ok := sw.State.LoadedEntries.Lore["relic"]; !ok {
		t.Fatalf("typed Input DraftUse after restart did not record lorebook match: %+v", sw.State.LoadedEntries)
	}
	if _, ok := sw.State.LoadedEntries.Characters["sera"]; !ok {
		t.Fatalf("typed Input DraftUse after restart did not record character match: %+v", sw.State.LoadedEntries)
	}
}

func assertZeroGapZeroOverlap(t *testing.T, label string, msg story.LLMMessage) {
	t.Helper()
	if len(msg.RawRequest) == 0 {
		t.Fatalf("%s: empty RawRequest", label)
	}
	if len(msg.PromptParts) == 0 {
		t.Fatalf("%s: empty PromptParts", label)
	}
	sent := calls.SentParts(msg.RawRequest)
	if len(sent) == 0 {
		t.Fatalf("%s: SentParts returned empty", label)
	}
	offsets := make([]int, len(sent))
	for i, sp := range msg.PromptParts {
		if sp.MessageIndex < 0 || sp.MessageIndex >= len(sent) {
			t.Fatalf("%s: span[%d] MessageIndex=%d out of range [0,%d)", label, i, sp.MessageIndex, len(sent))
		}
		if sp.Length < 0 {
			t.Fatalf("%s: span[%d] negative Length=%d", label, i, sp.Length)
		}
		start := offsets[sp.MessageIndex]
		end := start + sp.Length
		if end > len(sent[sp.MessageIndex].Text) {
			t.Fatalf("%s: span[%d] (%s) overflows message %d: %d > %d", label, i, sp.Kind, sp.MessageIndex, end, len(sent[sp.MessageIndex].Text))
		}
		offsets[sp.MessageIndex] = end
	}
	for i, m := range sent {
		if offsets[i] != len(m.Text) {
			t.Fatalf("%s: message %d sliced %d bytes, want %d (gap/overlap)", label, i, offsets[i], len(m.Text))
		}
	}
}

func TestPromptPartSpansCoverAllFiveSwipeWritingCallsWithImage(t *testing.T) {
	t.Parallel()
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Scenarios[0].StartingRoomID = "yard"
	shipped.Worlds[0].Scenarios[0].Text = "You stand in the yard.\n![yard](data/images/yard.png)\n\nA cold wind blows."
	shipped.Worlds[0].Scenarios[0].Characters = nil
	shipped.Worlds[0].Triggers = []world.Trigger{{
		Key:         "bell_event",
		CharacterID: "ann",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
		Narration:   &world.TriggerNarration{Name: "Bell Event", Direction: "Ann rings the bronze bell."},
	}}
	shipped.Characters = []world.Character{
		{ID: "ann", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Ann", Description: "A guard."}},
	}
	shipped.DefaultSettings.Agents = []settings.Agent{
		{Name: "quantifier", AgentType: "quantifier", Enabled: true},
		{Name: "options", AgentType: "options", Enabled: false},
	}

	ctx := context.Background()
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	storetest.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = st.Close() })

	gs := storetest.SampleGameSettings()
	gid, err := st.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-spans", DisplayName: "Spans", Settings: gs})
	storetest.WantOK(t, "CreateGame", err)

	m := mock.New()
	m.Queue("narration",
		mock.Reply{Text: "Ann steps into the yard."},
		mock.Reply{Text: "The bronze bell rings out."},
		mock.Reply{Text: "The bronze bell rings out twice."},
		mock.Reply{Text: "The bronze bell chimes softly."},
		mock.Reply{Text: "I brace against the wind."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`},
	)
	b := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clock, func(string) string { return "" }, nil)
	ledger := revision.New(nil)
	eng := jobs.New(jobspec.Deps{Store: b.Store(), Model: b.Model(), Clock: clock, StoryMemory: b.StoryMemory(), Ledger: ledger})
	t.Cleanup(eng.Close)
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: gid}
	env := &dockEnv{store: st, model: m, eng: eng, gid: gid, gameID: gid, ref: ref}

	if r := eng.Send(ctx, ref, jobspec.Action{Kind: jobspec.Typed, Text: "I walk to the edge."}); r.Refusal != nil {
		t.Fatalf("Send refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	msgs, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story", err)
	last := msgs[len(msgs)-1]
	if last.Kind != story.MessageEventNarration {
		t.Fatalf("expected event narration, got %s", last.Kind)
	}
	if r := eng.Retry(ctx, ref, last.ID); r.Refusal != nil {
		t.Fatalf("Retry refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	if r := eng.Rewrite(ctx, ref, last.ID, "Make it softer."); r.Refusal != nil {
		t.Fatalf("Rewrite refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	if r := eng.Send(ctx, ref, jobspec.Action{Kind: jobspec.Impersonate, Text: "Brace against the wind."}); r.Refusal != nil {
		t.Fatalf("Impersonate refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	allCalls, err := st.ListAllLLMMessages(ctx)
	storetest.WantOK(t, "ListAllLLMMessages", err)
	seenKinds := map[story.CallKind]int{}
	callByID := make(map[int64]story.LLMMessage, len(allCalls))
	for _, msg := range allCalls {
		callByID[msg.ID] = msg
		switch msg.Kind {
		case story.CallNarration, story.CallEvent, story.CallRewrite, story.CallImpersonate:
			seenKinds[msg.Kind]++
			assertZeroGapZeroOverlap(t, string(msg.Kind), msg)
			for _, p := range calls.SentParts(msg.RawRequest) {
				if strings.Contains(p.Text, "![") {
					t.Fatalf("%s RawRequest still contains image markdown: %q", msg.Kind, p.Text)
				}
			}
		case story.CallQuantifier, story.CallObjectiveCheck, story.CallOptions, story.CallStoryMemory:
		}
	}
	if seenKinds[story.CallNarration] != 1 || seenKinds[story.CallEvent] != 2 || seenKinds[story.CallRewrite] != 1 || seenKinds[story.CallImpersonate] != 1 {
		t.Fatalf("unexpected swipe-writing call counts: %+v", seenKinds)
	}

	stored, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story", err)
	var checkedEvent, checkedImpersonate bool
	for _, msg := range stored {
		if msg.ID == last.ID {
			if msg.Swipes[0].LLMMessageID == nil || callByID[*msg.Swipes[0].LLMMessageID].Kind != story.CallEvent {
				t.Fatalf("Event Swipe 0 call link = %v", msg.Swipes[0].LLMMessageID)
			}
			active := msg.Swipes[msg.ActiveSwipeIndex]
			if active.LLMMessageID == nil || callByID[*active.LLMMessageID].Kind != story.CallEvent || *active.LLMMessageID == *msg.Swipes[0].LLMMessageID {
				t.Fatalf("Event active Swipe call link = %v", active.LLMMessageID)
			}
			checkedEvent = true
		}
		if msg.Kind == story.MessageImpersonateInput {
			active := msg.Swipes[msg.ActiveSwipeIndex]
			if active.LLMMessageID == nil || callByID[*active.LLMMessageID].Kind != story.CallImpersonate {
				t.Fatalf("Impersonate active Swipe call link = %v", active.LLMMessageID)
			}
			checkedImpersonate = true
		}
	}
	if !checkedEvent || !checkedImpersonate {
		t.Fatalf("checkedEvent=%t checkedImpersonate=%t", checkedEvent, checkedImpersonate)
	}
}
