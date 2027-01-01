package scenarios_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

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

func sliceByKind(slices []views.ContextSlice, kind views.ContextSliceKind) views.ContextSlice {
	for _, s := range slices {
		if s.Kind == kind {
			return s
		}
	}
	return views.ContextSlice{}
}

// [docs/specs/context_sent.md] SCENARIO: 1
func TestContextSentShowsOldTextProviderUsageAndChangedSinceCallMarkers(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Ann watches the lantern."})
	a.Run("I check the lantern.")

	narrCalls := a.CallsOf(failure.Narrator)
	if len(narrCalls) == 0 {
		t.Fatal("expected narrator call")
	}
	lastCall := narrCalls[len(narrCalls)-1]
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		return tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardCharacter,
			TargetID:   "ann",
			Field:      story.FieldDescription,
			NewText:    "UPDATED-ANN-DESCRIPTION",
			WorldText:  "A guard.",
		})
	}); err != nil {
		t.Fatal(err)
	}

	nextView, err := a.Reader.Context(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("Context: %v", err)
	}
	sentView, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent: %v", err)
	}
	if sentView.Unavailable || sentView.Mode != views.SentModeSliced {
		t.Fatalf("ContextSent mode = %q unavailable=%v (%s)", sentView.Mode, sentView.Unavailable, sentView.UnavailableReason)
	}
	if sentView.LLMMessageID == nil || *sentView.LLMMessageID != lastCall.ID {
		t.Fatalf("ContextSent LLMMessageID = %v, want %d", sentView.LLMMessageID, lastCall.ID)
	}
	if sentView.Provider != "Mock" || sentView.Model == "" || sentView.At.IsZero() {
		t.Fatalf("ContextSent metadata missing: provider=%q model=%q at=%v", sentView.Provider, sentView.Model, sentView.At)
	}
	if len(sentView.Slices) != 7 {
		t.Fatalf("ContextSent slices = %d, want 7", len(sentView.Slices))
	}

	nextChars := sliceByKind(nextView.Slices, views.SliceCharactersAndPersona)
	sentChars := sliceByKind(sentView.Slices, views.SliceCharactersAndPersona)
	if !sentChars.ChangedSinceCall {
		t.Fatalf("expected Characters & Persona slice marked ChangedSinceCall")
	}

	var nextHasNew, sentHasOld, sentAnnMarked bool
	for _, it := range nextChars.Items {
		if it.ID == "ann" {
			for _, f := range it.Fields {
				if strings.Contains(f.Value, "UPDATED-ANN-DESCRIPTION") {
					nextHasNew = true
				}
			}
		}
	}
	for _, it := range sentChars.Items {
		if it.ID == "ann" {
			if it.ChangedSinceCall && it.ChangedSinceCallNote == "Changed since call" {
				sentAnnMarked = true
			}
			for _, f := range it.Fields {
				if strings.Contains(f.Value, "A guard.") && !strings.Contains(f.Value, "UPDATED-ANN-DESCRIPTION") {
					sentHasOld = true
				}
			}
		}
	}
	if !nextHasNew || !sentHasOld || !sentAnnMarked {
		t.Fatalf("nextHasNew=%t sentHasOld=%t sentAnnMarked=%t", nextHasNew, sentHasOld, sentAnnMarked)
	}

	gid := a.Game
	withUsageID, err := a.Store.RecordCall(t.Context(), story.LLMMessage{
		GameID:      &gid,
		Role:        failure.Narrator,
		Kind:        story.CallNarration,
		Provider:    "OpenRouter",
		Model:       "anthropic/claude-sonnet",
		RawRequest:  lastCall.RawRequest,
		RawResponse: []byte(`{"usage":{"prompt_tokens":412,"completion_tokens":73}}`),
		PromptParts: lastCall.PromptParts,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "With usage.", LLMMessageID: &withUsageID},
		})
		return e
	}); err != nil {
		t.Fatal(err)
	}
	usageView, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent usage: %v", err)
	}
	if usageView.ProviderInputTokens == nil || *usageView.ProviderInputTokens != 412 ||
		usageView.ProviderOutputTokens == nil || *usageView.ProviderOutputTokens != 73 ||
		usageView.Provider != "OpenRouter" || usageView.Model != "anthropic/claude-sonnet" {
		t.Fatalf("usageView = %+v", usageView)
	}
}

// [docs/specs/context_sent.md] SCENARIO: 2
func TestPromptPartSpansSliceAllFiveSwipeWritingCallsWithImage(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("bell_event", "ann", "Bell Event", "Ann rings the bronze bell.")
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Scenarios[0].Text = "You stand on the roof.\n![roof](data/images/roof.png)\n\nA cold wind blows."
		w.Scenarios[0].Characters = nil
		w.Triggers = []world.Trigger{tr}
	}))
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}

	a.Model.Queue("narration",
		mock.Reply{Text: "Ann steps onto the roof."},
		mock.Reply{Text: "The bronze bell rings out."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "ann"),
		harness.QuantifierResult("", "", "ann"),
	)
	a.Run("I walk to the edge.")

	msgs := a.Rows()
	last := msgs[len(msgs)-1]
	if last.Kind != story.MessageEventNarration {
		t.Fatalf("expected event narration, got %s", last.Kind)
	}
	if page := getHTML(t, a, "/screen?parts=context&context_mode=sent"); strings.Contains(page, "Trigger event") {
		t.Fatal("Last prompt sent names the Event a Trigger")
	}
	a.Model.Queue("narration", mock.Reply{Text: "The bronze bell rings out twice."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	if rep := a.Engine.Retry(t.Context(), ref, last.ID); rep.Refusal != nil {
		t.Fatalf("Retry refused: %+v", rep.Refusal)
	}
	a.Done()

	a.Model.Queue("narration", mock.Reply{Text: "The bronze bell chimes softly."})
	if rep := a.Engine.Rewrite(t.Context(), ref, last.ID, "Make it softer."); rep.Refusal != nil {
		t.Fatalf("Rewrite refused: %+v", rep.Refusal)
	}
	a.Done()

	a.Model.Queue("narration", mock.Reply{Text: "I brace against the wind."}).
		Queue("quantifier", harness.QuantifierResult("", "", "ann"))
	a.Run("/impersonate Brace against the wind.")

	allCalls, err := a.Store.ListAllLLMMessages(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	seenKinds := map[story.CallKind]bool{}
	for _, m := range allCalls {
		switch m.Kind {
		case story.CallNarration, story.CallEvent, story.CallRewrite, story.CallImpersonate:
			seenKinds[m.Kind] = true
			assertZeroGapZeroOverlap(t, string(m.Kind), m)
			for _, p := range calls.SentParts(m.RawRequest) {
				if strings.Contains(p.Text, "![") {
					t.Fatalf("%s RawRequest still contains image markdown: %q", m.Kind, p.Text)
				}
			}
		case story.CallQuantifier, story.CallObjectiveCheck, story.CallOptions, story.CallStoryMemory:
		}
	}
	for _, want := range []story.CallKind{story.CallNarration, story.CallEvent, story.CallRewrite, story.CallImpersonate} {
		if !seenKinds[want] {
			t.Fatalf("missing recorded call kind %s in %+v", want, seenKinds)
		}
	}

	callByID := make(map[int64]story.LLMMessage, len(allCalls))
	for _, m := range allCalls {
		callByID[m.ID] = m
	}
	stored, err := a.Store.Story(t.Context(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	var checkedEvent, checkedImpersonate bool
	for _, m := range stored {
		if m.ID == last.ID {
			if m.Swipes[0].LLMMessageID == nil {
				t.Fatalf("Event Narration Swipe 0 missing LLMMessageID")
			}
			if got := callByID[*m.Swipes[0].LLMMessageID].Kind; got != story.CallEvent {
				t.Fatalf("Event Narration Swipe 0 call kind = %s, want %s", got, story.CallEvent)
			}
			active := m.Swipes[m.ActiveSwipeIndex]
			if active.LLMMessageID == nil {
				t.Fatalf("Event Narration active Swipe missing LLMMessageID")
			}
			if _, ok := callByID[*active.LLMMessageID]; !ok {
				t.Fatalf("Event Narration active Swipe LLMMessageID %d not found", *active.LLMMessageID)
			}
			checkedEvent = true
		}
		if m.Kind == story.MessageImpersonateInput {
			active := m.Swipes[m.ActiveSwipeIndex]
			if active.LLMMessageID == nil {
				t.Fatalf("Impersonate Input active Swipe missing LLMMessageID")
			}
			if got := callByID[*active.LLMMessageID].Kind; got != story.CallImpersonate {
				t.Fatalf("Impersonate Input active Swipe call kind = %s, want %s", got, story.CallImpersonate)
			}
			checkedImpersonate = true
		}
	}
	if !checkedEvent || !checkedImpersonate {
		t.Fatalf("checkedEvent=%t checkedImpersonate=%t", checkedEvent, checkedImpersonate)
	}

	for _, req := range a.Model.Requests() {
		for _, msg := range req.Messages {
			if strings.Contains(msg.Text, "![") {
				t.Fatalf("model request (%s) still contains image markdown: %q", mock.KindOf(req), msg.Text)
			}
		}
	}
	sentView, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent: %v", err)
	}
	if sentView.Unavailable || sentView.Mode != views.SentModeSliced {
		t.Fatalf("ContextSent = mode=%q unavailable=%v (%s)", sentView.Mode, sentView.Unavailable, sentView.UnavailableReason)
	}
	if rec := a.Get("/screen?parts=context&context_mode=sent"); rec.Code != 200 || strings.Contains(rec.Body.String(), `id="context-sent-unavailable"`) {
		t.Fatalf("GET /screen?parts=context&context_mode=sent = %d:\n%s", rec.Code, rec.Body.String())
	}
}

// [docs/specs/context_sent.md] SCENARIO: 3
func TestRetrySwitchSwipeAndUseDraftLinkEachSwipeToItsOwnCall(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}
	a.Model.Queue("narration", mock.Reply{Text: "First reply."})
	a.Run("First action.")

	rows := a.Rows()
	narrID := rows[len(rows)-1].ID

	a.Model.Queue("narration", mock.Reply{Text: "Second reply (retry)."})
	if rep := a.Engine.Retry(t.Context(), ref, narrID); rep.Refusal != nil {
		t.Fatalf("Retry refused: %+v", rep.Refusal)
	}
	a.Done()

	stored, err := a.Store.Story(t.Context(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	sw0 := stored[len(stored)-1].Swipes[0]
	sw1 := stored[len(stored)-1].Swipes[1]
	if sw0.LLMMessageID == nil || sw1.LLMMessageID == nil || *sw0.LLMMessageID == *sw1.LLMMessageID {
		t.Fatalf("expected distinct LLMMessageIDs on sw0=%+v sw1=%+v", sw0.LLMMessageID, sw1.LLMMessageID)
	}

	if rep := a.Engine.SwitchSwipe(t.Context(), ref, narrID, 1); rep.Refusal != nil {
		t.Fatalf("SwitchSwipe back to first refused: %+v", rep.Refusal)
	}
	sent0, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent swipe 0: %v", err)
	}
	if sent0.LLMMessageID == nil || *sent0.LLMMessageID != *sw0.LLMMessageID {
		t.Fatalf("after SwitchSwipe to 0, ContextSent LLMMessageID = %v, want %d", sent0.LLMMessageID, *sw0.LLMMessageID)
	}

	a.Model.Queue("narration", mock.Reply{Text: "Draft reply."})
	if rep := a.Engine.Rewrite(t.Context(), ref, narrID, "Make it concise."); rep.Refusal != nil {
		t.Fatalf("Rewrite refused: %+v", rep.Refusal)
	}
	a.Done()

	chats, err := a.Store.RewriteChats(t.Context(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	draft := chats[narrID].Requests[0].Drafts[0]
	if draft.LLMMessageID == nil {
		t.Fatalf("expected Draft.LLMMessageID to be set, got nil")
	}

	if rep := a.Engine.DraftUse(t.Context(), ref, narrID, draft.ID); rep.Refusal != nil {
		t.Fatalf("DraftUse refused: %+v", rep.Refusal)
	}
	a.Done()

	sentDraft, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent draft swipe: %v", err)
	}
	if sentDraft.LLMMessageID == nil || *sentDraft.LLMMessageID != *draft.LLMMessageID {
		t.Fatalf("after DraftUse, ContextSent LLMMessageID = %v, want %d", sentDraft.LLMMessageID, *draft.LLMMessageID)
	}

	openGame := harness.New(t)
	openRef := jobspec.GameRef{Kind: jobspec.NamesGame, Game: openGame.Game}
	openID := openGame.Rows()[0].ID
	openGame.Model.Queue("narration", mock.Reply{Text: "Retried opening."})
	if rep := openGame.Engine.Retry(t.Context(), openRef, openID); rep.Refusal != nil {
		t.Fatalf("Retry opening refused: %+v", rep.Refusal)
	}
	openGame.Done()
	openSent, err := openGame.Reader.ContextSent(t.Context(), openGame.Game, false)
	if err != nil || openSent.Unavailable || openSent.LLMMessageID == nil {
		t.Fatalf("ContextSent retried opening = (%+v, %v)", openSent, err)
	}
	if rep := openGame.Engine.SwitchSwipe(t.Context(), openRef, openID, 1); rep.Refusal != nil {
		t.Fatalf("SwitchSwipe back to authored opening refused: %+v", rep.Refusal)
	}
	authoredSent, err := openGame.Reader.ContextSent(t.Context(), openGame.Game, false)
	if err != nil || !authoredSent.Unavailable {
		t.Fatalf("ContextSent authored opening = (%+v, %v), want Unavailable", authoredSent, err)
	}
}

// [docs/specs/context_sent.md] SCENARIO: 4
func TestContextSentOlderRecordShowsRawMessagesUndividedWithReason(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gid := a.Game
	oldID, err := a.Store.RecordCall(t.Context(), story.LLMMessage{
		GameID:     &gid,
		Role:       failure.Narrator,
		Kind:       story.CallNarration,
		Provider:   "Mock",
		Model:      "m1",
		RawRequest: []byte(`{"messages":[{"role":"system","content":"Old sys."},{"role":"user","content":"Old user."}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Store.Update(t.Context(), gid, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Legacy reply.", LLMMessageID: &oldID},
		})
		return e
	}); err != nil {
		t.Fatal(err)
	}

	v, err := a.Reader.ContextSent(t.Context(), gid, false)
	if err != nil {
		t.Fatalf("ContextSent: %v", err)
	}
	if v.Mode != views.SentModeOlderRecord || v.Unavailable {
		t.Fatalf("Mode=%q Unavailable=%v, want older_record", v.Mode, v.Unavailable)
	}
	if v.Notice == "" || len(v.RawMessages) != 2 || v.RawMessages[0].Text != "Old sys." || v.RawMessages[1].Text != "Old user." {
		t.Fatalf("unexpected older record view: %+v", v)
	}
}

// [docs/specs/context_sent.md] SCENARIO: 5
func TestContextSentPromptStoringOffShowsNamesAndSizesWithoutPromptText(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithStorePrompts(false))
	const secretAction = "SECRET-ACTION-NEVER-STORED-8842"
	setAuthorsNote := func(note string) {
		t.Helper()
		form := harness.CreateForm(t, a, "tower", "amy")
		form.Del("world_key")
		form.Del("persona_key")
		form.Set("display_name", "Lantern Game")
		form.Set("authors_note", note)
		if rec := a.Post("/games/"+a.Game.String()+"/settings", form); rec.Code != 200 {
			t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
		}
	}
	setAuthorsNote("Keep the room cold.")
	a.Model.Queue("narration", mock.Reply{Text: "Quiet reply."})
	a.Run(secretAction)

	callsList := a.CallsOf(failure.Narrator)
	if len(callsList) == 0 {
		t.Fatal("expected narrator call")
	}
	call := callsList[len(callsList)-1]
	if len(call.RawRequest) != 0 || len(call.RawResponse) != 0 || call.ParsedText != "" {
		t.Fatalf("expected raw prompt/response redacted, got %+v", call)
	}
	if len(call.PromptParts) == 0 {
		t.Fatal("expected PromptParts preserved when StopStoringPrompts is on")
	}
	for _, sp := range call.PromptParts {
		if strings.Contains(string(sp.Kind), secretAction) || strings.Contains(sp.Item, secretAction) || strings.Contains(sp.Name, secretAction) {
			t.Fatalf("PromptParts leaked prompt text: %+v", sp)
		}
	}

	v, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent: %v", err)
	}
	if v.Mode != views.SentModeNoPromptText || v.Unavailable || v.Notice == "" {
		t.Fatalf("unexpected mode/notice: %+v", v)
	}
	var totalItems int
	for _, s := range v.Slices {
		totalItems += len(s.Items)
		for _, it := range s.Items {
			if it.Name == "" {
				t.Fatalf("item missing name: %+v", it)
			}
			for _, f := range it.Fields {
				if strings.Contains(f.Value, secretAction) || strings.Contains(f.Value, "A guard.") {
					t.Fatalf("prompt storing off view leaked prompt text in field %+v", f)
				}
			}
		}
	}
	if totalItems == 0 {
		t.Fatal("expected part items listed when prompt storing is off")
	}
	msgSlice := sliceByKind(v.Slices, views.SliceMessages)
	if msgSlice.Count == 0 || msgSlice.ChangedSinceCall {
		t.Fatalf("expected unchanged Messages slice not marked ChangedSinceCall with prompt storing off: %+v", msgSlice)
	}
	for _, it := range msgSlice.Items {
		if it.ChangedSinceCall {
			t.Fatalf("unchanged message %+v falsely marked ChangedSinceCall when StopStoringPrompts is on", it)
		}
	}

	setAuthorsNote("")
	longer := strings.Repeat("A much longer description. ", 20)
	if err := a.Store.Update(t.Context(), a.Game, func(tx ports.GameTx) error {
		if err := tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardPersona, Field: story.FieldDescription, NewText: longer,
		}); err != nil {
			return err
		}
		return tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardCharacter, TargetID: "ann", Field: story.FieldDescription,
			NewText: longer, WorldText: "A guard.",
		})
	}); err != nil {
		t.Fatal(err)
	}
	v, err = a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent: %v", err)
	}
	var marked []string
	for _, s := range v.Slices {
		for _, it := range s.Items {
			if it.ChangedSinceCall {
				marked = append(marked, it.Kind)
			}
		}
	}
	slices.Sort(marked)
	want := []string{string(prompt.PartAuthorsNote), string(prompt.PartPersona)}
	slices.Sort(want)
	if !slices.Equal(marked, want) {
		t.Fatalf("marked without stored text = %v, want %v", marked, want)
	}
}

// [docs/specs/context_sent.md] SCENARIO: 6
func TestContextSentSingleUserMessageShowsRawBesidePartsList(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithConnection(func(c *settings.Connection) {
		c.SingleUserMessage = true
	}))
	a.Model.Queue("narration", mock.Reply{Text: "Single message reply."})
	a.Run("Check single user message.")

	callsList := a.CallsOf(failure.Narrator)
	last := callsList[len(callsList)-1]
	if !last.SingleUserMessage {
		t.Fatal("expected SingleUserMessage=true on recorded LLMMessage")
	}

	v, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent: %v", err)
	}
	if v.Mode != views.SentModeSingleUserMessage || v.Unavailable || v.Notice == "" {
		t.Fatalf("unexpected SingleUserMessage view: %+v", v)
	}
	if len(v.RawMessages) != 1 || !strings.Contains(v.RawMessages[0].Text, "[SYSTEM]") {
		t.Fatalf("expected undivided single user raw message, got %+v", v.RawMessages)
	}
	var partCount int
	for _, s := range v.Slices {
		partCount += s.Count
	}
	if partCount == 0 {
		t.Fatal("expected parts list populated beside undivided raw text")
	}
}

// [docs/specs/context_sent.md] SCENARIO: 7
func TestContextSentReportsPrunedAndUnlinkedOrImportedReplies(t *testing.T) {
	t.Parallel()
	a := harness.New(t)

	unlinked, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent unlinked: %v", err)
	}
	if !unlinked.Unavailable || unlinked.Mode != views.SentModeUnavailable || unlinked.UnavailableReason == "" {
		t.Fatalf("unlinked view = %+v, want Unavailable with reason", unlinked)
	}

	a.Model.Queue("narration", mock.Reply{Text: "Soon pruned."})
	a.Run("Trigger call.")

	otherGame, err := a.Games.Create(t.Context(), games.CreateRequest{
		WorldKey:    "tower",
		PersonaKey:  "amy",
		DisplayName: "Other Game",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Store.RecordCall(t.Context(), story.LLMMessage{
		GameID: &otherGame,
		Role:   failure.Narrator,
		Kind:   story.CallNarration,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Store.PruneLLMMessages(t.Context(), 0); err != nil {
		t.Fatal(err)
	}

	pruned, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent pruned: %v", err)
	}
	if !pruned.Unavailable || pruned.Mode != views.SentModeUnavailable || !strings.Contains(strings.ToLower(pruned.UnavailableReason), "pruned") {
		t.Fatalf("pruned view = %+v, want Unavailable mentioning pruned", pruned)
	}

	if err := a.Store.Update(t.Context(), otherGame, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Imported reply."},
		})
		return e
	}); err != nil {
		t.Fatal(err)
	}
	imported, err := a.Reader.ContextSent(t.Context(), otherGame, false)
	if err != nil {
		t.Fatalf("ContextSent imported: %v", err)
	}
	if !imported.Unavailable || !strings.Contains(strings.ToLower(imported.UnavailableReason), "imported") {
		t.Fatalf("imported view = %+v, want Unavailable mentioning imported", imported)
	}
}

// [docs/specs/context_sent.md] SCENARIO: 8
func TestContextSentShowsEditedNoticeWhenReplyWasEditedLater(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Original narration."})
	a.Run("Look around.")

	rows := a.Rows()
	narrID := rows[len(rows)-1].ID
	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.Game}
	if rep := a.Engine.Edit(t.Context(), ref, narrID, "Player-edited narration."); rep.Refusal != nil {
		t.Fatalf("Edit refused: %+v", rep.Refusal)
	}

	v, err := a.Reader.ContextSent(t.Context(), a.Game, false)
	if err != nil {
		t.Fatalf("ContextSent: %v", err)
	}
	if v.Unavailable || v.Mode != views.SentModeSliced {
		t.Fatalf("expected linked call still shown, got mode=%q unavailable=%v (%s)", v.Mode, v.Unavailable, v.UnavailableReason)
	}
	if !v.Edited || !strings.Contains(strings.ToLower(v.EditedNotice), "edited") {
		t.Fatalf("expected Edited=true with notice, got Edited=%v Notice=%q", v.Edited, v.EditedNotice)
	}
	if len(v.Slices) != 7 {
		t.Fatalf("slices = %d, want 7 (fmt=%s)", len(v.Slices), fmt.Sprint(v.LLMMessageID))
	}
}

// [docs/specs/context_sent.md] SCENARIO: 9
func TestScreenContextSentPartScopesPerTabAndRendersAllModes(t *testing.T) {
	t.Parallel()

	t.Run("per_tab_scoping_metadata_changed_since_call_and_edited", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Model.Queue("narration", mock.Reply{Text: "First game reply."})
		a.Run("Check the gate.")

		narrCalls := a.CallsOf(failure.Narrator)
		if len(narrCalls) == 0 {
			t.Fatal("expected narrator call")
		}
		last := narrCalls[len(narrCalls)-1]
		gid := a.Game
		usageID, err := a.Store.RecordCall(t.Context(), story.LLMMessage{
			GameID:      &gid,
			Role:        failure.Narrator,
			Kind:        story.CallNarration,
			Provider:    "OpenRouter",
			Model:       "anthropic/claude-sonnet",
			RawRequest:  last.RawRequest,
			RawResponse: []byte(`{"usage":{"prompt_tokens":321,"completion_tokens":45}}`),
			PromptParts: last.PromptParts,
		})
		if err != nil {
			t.Fatal(err)
		}
		storedStory, err := a.Store.Story(t.Context(), gid)
		if err != nil {
			t.Fatal(err)
		}
		lastMsg := storedStory[len(storedStory)-1]
		curState := lastMsg.Swipes[lastMsg.ActiveSwipeIndex].State
		if err := a.Store.Update(t.Context(), gid, func(tx ports.GameTx) error {
			_, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: "Usage reply.", LLMMessageID: &usageID, State: curState},
			})
			return e
		}); err != nil {
			t.Fatal(err)
		}
		if err := a.Store.Update(t.Context(), gid, func(tx ports.GameTx) error {
			return tx.SavePlayerChanges(story.NewPlayerChange{
				TargetKind: story.CardCharacter,
				TargetID:   "ann",
				Field:      story.FieldDescription,
				NewText:    "UPDATED-SENT-SCREEN-ANN",
				WorldText:  "A guard.",
			})
		}); err != nil {
			t.Fatal(err)
		}
		rows := a.Rows()
		if rep := a.Engine.Edit(t.Context(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: gid}, rows[len(rows)-1].ID, "Edited reply text."); rep.Refusal != nil {
			t.Fatalf("Edit refused: %+v", rep.Refusal)
		}

		second, err := a.Games.Create(t.Context(), games.CreateRequest{
			WorldKey: "tower", PersonaKey: "amy", DisplayName: "Second Sent Game",
		})
		if err != nil {
			t.Fatal(err)
		}

		revision, calls := revisionOf(t, a), len(a.Model.Requests())
		rec1 := a.Get("/screen?parts=context&context_mode=sent", "X-Chronicler-Game", fmt.Sprint(gid))
		rec2 := a.Get("/screen?parts=context&context_mode=sent", "X-Chronicler-Game", fmt.Sprint(second))
		recGone := a.Get("/screen?parts=context&context_mode=sent", "X-Chronicler-Game", "999999")
		if rec1.Code != 200 || rec2.Code != 200 || recGone.Code != 200 {
			t.Fatalf("codes = %d, %d, %d", rec1.Code, rec2.Code, recGone.Code)
		}
		if after := revisionOf(t, a); after != revision || len(a.Model.Requests()) != calls {
			t.Errorf("the reads wrote or called a model: revision %d -> %d, calls %d -> %d", revision, after, calls, len(a.Model.Requests()))
		}
		b1, b2, bGone := rec1.Body.String(), rec2.Body.String(), recGone.Body.String()

		for _, want := range []string{
			"OpenRouter",
			"anthropic/claude-sonnet",
			"321 input",
			"45 output",
			"Changed since call",
			`id="context-sent-edited-notice"`,
			"A guard.",
		} {
			if !strings.Contains(b1, want) {
				t.Errorf("G1 sent HTML missing %q:\n%s", want, b1)
			}
		}
		if strings.Contains(b1, "UPDATED-SENT-SCREEN-ANN") {
			t.Fatalf("G1 sent HTML leaked updated text:\n%s", b1)
		}
		for _, forbidden := range []string{"<input", "<textarea", "<select", ">Edit<", ">Save<", ">Cancel<"} {
			if strings.Contains(b1, forbidden) {
				t.Fatalf("found forbidden control %q in sent Context HTML", forbidden)
			}
		}
		if !strings.Contains(b2, "Second Sent Game") || !strings.Contains(b2, `id="context-sent-unavailable"`) {
			t.Fatalf("expected G2 unavailable sent HTML, got:\n%s", b2)
		}
		if !strings.Contains(bGone, "Game not found.") {
			t.Fatalf("expected Game not found for missing game, got:\n%s", bGone)
		}
	})

	t.Run("prompt_storing_off_single_user_message_and_older_record", func(t *testing.T) {
		t.Parallel()

		off := harness.New(t, harness.WithStorePrompts(false))
		const secret = "NEVER-RENDERED-SECRET-7711"
		off.Model.Queue("narration", mock.Reply{Text: "Off reply."})
		off.Run(secret)
		offRec := off.Get("/screen?parts=context&context_mode=sent")
		if offRec.Code != 200 {
			t.Fatalf("off code = %d", offRec.Code)
		}
		offBody := offRec.Body.String()
		if !strings.Contains(offBody, `id="context-sent-notice"`) || strings.Contains(offBody, secret) || !strings.Contains(offBody, `data-context-slice="characters"`) {
			t.Fatalf("unexpected prompt-storing-off HTML:\n%s", offBody)
		}

		single := harness.New(t, harness.WithConnection(func(c *settings.Connection) {
			c.SingleUserMessage = true
		}))
		single.Model.Queue("narration", mock.Reply{Text: "Single reply."})
		single.Run("Single user test.")
		singleRec := single.Get("/screen?parts=context&context_mode=sent")
		if singleRec.Code != 200 {
			t.Fatalf("single code = %d", singleRec.Code)
		}
		singleBody := singleRec.Body.String()
		if !strings.Contains(singleBody, `id="context-sent-notice"`) || !strings.Contains(singleBody, `id="context-sent-raw-section"`) || !strings.Contains(singleBody, `data-context-slice="characters"`) {
			t.Fatalf("unexpected SingleUserMessage HTML:\n%s", singleBody)
		}

		older := harness.New(t)
		ogid := older.Game
		oldID, err := older.Store.RecordCall(t.Context(), story.LLMMessage{
			GameID:     &ogid,
			Role:       failure.Narrator,
			Kind:       story.CallNarration,
			Provider:   "Mock",
			Model:      "m1",
			RawRequest: []byte(`{"messages":[{"role":"system","content":"Legacy sys."},{"role":"user","content":"Legacy user."}]}`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := older.Store.Update(t.Context(), ogid, func(tx ports.GameTx) error {
			_, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: "Legacy text.", LLMMessageID: &oldID},
			})
			return e
		}); err != nil {
			t.Fatal(err)
		}
		olderRec := older.Get("/screen?parts=context&context_mode=sent")
		if olderRec.Code != 200 {
			t.Fatalf("older code = %d", olderRec.Code)
		}
		olderBody := olderRec.Body.String()
		if !strings.Contains(olderBody, `id="context-sent-notice"`) || !strings.Contains(olderBody, `id="context-sent-raw-section"`) || !strings.Contains(olderBody, "Legacy sys.") {
			t.Fatalf("unexpected older record HTML:\n%s", olderBody)
		}
	})
}
