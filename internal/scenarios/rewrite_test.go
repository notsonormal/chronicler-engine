package scenarios_test

import (
	"fmt"
	"html"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var rewriteTurnRe = regexp.MustCompile(`(?s)<li class="rewrite-turn"[^>]*>(.*?)</li>`)

func rewritePanelHTML(t *testing.T, a *harness.App, msgID ident.MessageID) string {
	t.Helper()
	rec := a.Get(fmt.Sprintf("/screen?parts=rewrite-panel&rewrite_message=%d", msgID))
	if rec.Code != 200 {
		t.Fatalf("GET rewrite-panel = %d %s", rec.Code, rec.Body)
	}
	got, ok := betweenTags(rec.Body.String(), `<template data-part="rewrite-panel">`, `</template>`)
	if !ok {
		t.Fatalf("rewrite-panel template missing in %s", rec.Body)
	}
	return got
}

func reqAllPrompts(req ports.ModelRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(m.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func drainStarted(a *harness.App) {
	for {
		select {
		case <-a.Model.Started():
		default:
			return
		}
	}
}

func rewriteTurns(panel string) []string {
	matches := rewriteTurnRe.FindAllStringSubmatch(panel, -1)
	out := make([]string, len(matches))
	for i, m := range matches {
		out[i] = m[1]
	}
	return out
}

func postRewriteOK(t *testing.T, a *harness.App, msgID ident.MessageID, request string) {
	t.Helper()
	postExpectEmpty200(t, a, "/rewrite", url.Values{
		"message": {fmt.Sprint(msgID)},
		"request": {request},
	})
	a.Done()
}

func postNewDraftOK(t *testing.T, a *harness.App, msgID ident.MessageID) {
	t.Helper()
	postExpectEmpty200(t, a, "/rewrite/new-draft", msgForm(msgID))
	a.Done()
}

func postShowDraftOK(t *testing.T, a *harness.App, msgID ident.MessageID, draftID ident.DraftID) {
	t.Helper()
	postExpectEmpty200(t, a, "/rewrite/show", url.Values{
		"message": {fmt.Sprint(msgID)},
		"draft":   {fmt.Sprint(draftID)},
	})
}

func postUseDraftOK(t *testing.T, a *harness.App, msgID ident.MessageID, draftID ident.DraftID) {
	t.Helper()
	postExpectEmpty200(t, a, "/rewrite/use", url.Values{
		"message": {fmt.Sprint(msgID)},
		"draft":   {fmt.Sprint(draftID)},
	})
	a.Done()
}

func rewriteChatOf(t *testing.T, a *harness.App, msgID ident.MessageID) story.RewriteChat {
	t.Helper()
	return a.LegacyRewriteChat(msgID)
}

func storedMessage(t *testing.T, a *harness.App, msgID ident.MessageID) story.Message {
	t.Helper()
	return a.LegacyMessage(msgID)
}

func firstReqDraftID(t *testing.T, a *harness.App, msgID ident.MessageID, draftIdx int) ident.DraftID {
	t.Helper()
	chat := rewriteChatOf(t, a, msgID)
	if len(chat.Requests) == 0 || draftIdx < 0 || draftIdx >= len(chat.Requests[0].Drafts) {
		t.Fatalf("draft [0][%d] missing in chat %+v", draftIdx, chat)
	}
	return chat.Requests[0].Drafts[draftIdx].ID
}

// [docs/specs/rewrite.md] SCENARIO: 1
func TestRewriteWritesDraftAndLeavesStoryUnchanged(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	seedOffered(t, a, []string{"Inspect lock", "Step back"})
	a.Model.Queue("narration",
		mock.Reply{Text: "The door creaks open."},
		mock.Reply{Text: "The old door opens with a long, slow creak."},
	)
	a.Run("open the door")
	seedOffered(t, a, []string{"Inspect lock", "Step back"})
	narr := a.Last()
	before := a.Rows()

	rec := a.Post("/rewrite", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"request": {"Make it longer"},
	})
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST /rewrite = %d %q", rec.Code, rec.Body)
	}
	a.Done()

	requireIdle(t, a)
	panel := html.UnescapeString(rewritePanelHTML(t, a, narr.ID))
	for _, want := range []string{
		`<div class="rewrite-current">The door creaks open.</div>`,
		`<div class="rewrite-request">Make it longer</div>`,
		`<div class="rewrite-draft-text">The old door opens with a long, slow creak.</div>`,
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("panel missing %q:\n%s", want, panel)
		}
	}
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rp.SwipeCount != 1 || rp.CurrentText != "The door creaks open." {
		t.Fatalf("narration rewrite panel = %+v, want 1 swipe with original text", rp)
	}
	if got := a.Rows(); !reflect.DeepEqual(got, before) {
		t.Fatalf("a Draft Job wrote the story:\nbefore %+v\nafter  %+v", before, got)
	}
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, []string{"Inspect lock", "Step back"}) {
		t.Fatalf("dock options changed: %+v (err=%v)", dockView.Options, err)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 2
func TestRewriteDraftPromptMatchesRetryHistoryAndEndsWithRewriteBlock(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	form := a.GameSettingsFormValues(a.Game)
	form.Set("authors_note", "Write in the present tense.")
	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/settings", a.Game), form)

	a.Model.Queue("narration",
		mock.Reply{Text: "The door creaks open."},
		mock.Reply{Text: "Drafted door."},
	)
	a.Run("open the door")
	narr := a.Last()
	seen := len(a.Model.Requests())
	postRewriteOK(t, a, narr.ID, "Make it longer")

	calls := callsSince(a, seen)
	if len(calls) != 1 || mock.KindOf(calls[0]) != "narration" {
		t.Fatalf("draft calls = %+v", kindsOf(calls))
	}
	sys := reqSystemPrompt(calls[0])
	user := reqUserPrompt(calls[0])
	if !strings.Contains(sys, "You write.") {
		t.Errorf("system prompt missing System preset: %s", sys)
	}
	for _, want := range []string{
		"<CharacterCards>",
		"<CharactersPresent>",
		"Write in the present tense.",
	} {
		if !strings.Contains(user, want) {
			t.Errorf("user prompt missing %q:\n%s", want, user)
		}
	}
	latest, ok := betweenTags(user, "<LatestMessage>", "</LatestMessage>")
	if !ok || !strings.Contains(latest, "open the door") {
		t.Errorf("history does not end with Input: %s", user)
	}
	rwStart := strings.Index(user, "<Rewrite>")
	if rwStart < 0 || !strings.HasSuffix(user, "</Rewrite>") {
		t.Fatalf("prompt does not end with <Rewrite> block:\n%s", user)
	}
	beforeRW := user[:rwStart]
	if strings.Contains(beforeRW, "The door creaks open.") {
		t.Errorf("narration leaked into history before <Rewrite>:\n%s", beforeRW)
	}
	rwBlock := user[rwStart:]
	cur, ok := betweenTags(rwBlock, "<CurrentText>", "</CurrentText>")
	if !ok || strings.TrimSpace(cur) != "The door creaks open." {
		t.Errorf("<CurrentText> = %q (ok=%v)", cur, ok)
	}
	chatBlock, ok := betweenTags(rwBlock, "<Chat>", "</Chat>")
	if !ok || !strings.Contains(chatBlock, "<Request>Make it longer</Request>") {
		t.Errorf("<Chat> = %q (ok=%v)", chatBlock, ok)
	}
	if strings.Contains(user, "<PlayerInput>") || strings.Contains(user, "<Guide>") {
		t.Errorf("draft prompt must omit <PlayerInput> and <Guide>:\n%s", user)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 3
func TestRewriteSecondRequestRevisesShownDraft(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Initial narration."},
		mock.Reply{Text: "Draft one."},
		mock.Reply{Text: "Draft two."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Make it longer")

	seen := len(a.Model.Requests())
	postRewriteOK(t, a, narr.ID, "Less dialogue")

	calls := callsSince(a, seen)
	chatBlock, ok := betweenTags(reqUserPrompt(calls[0]), "<Chat>", "</Chat>")
	if !ok {
		t.Fatalf("missing <Chat> block in %s", reqUserPrompt(calls[0]))
	}
	assertInOrder(t, chatBlock, "<Request>Make it longer</Request>", "<Draft>Draft one.</Draft>", "<Request>Less dialogue</Request>")

	turns := rewriteTurns(html.UnescapeString(rewritePanelHTML(t, a, narr.ID)))
	if len(turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(turns))
	}
	if !strings.Contains(turns[0], "Make it longer") || !strings.Contains(turns[0], "Draft one.") {
		t.Errorf("turn 0 = %s", turns[0])
	}
	if !strings.Contains(turns[1], "Less dialogue") || !strings.Contains(turns[1], "Draft two.") {
		t.Errorf("turn 1 = %s", turns[1])
	}
	if lastSwipeCount(t, a) != 1 {
		t.Fatalf("swipes = %d, want 1", lastSwipeCount(t, a))
	}
}

// [docs/specs/rewrite.md] SCENARIO: 4
func TestRewriteNewDraftOmitsLastRequestDraftsFromPrompt(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Initial narration."},
		mock.Reply{Text: "Draft one."},
		mock.Reply{Text: "Draft two."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Make it longer")

	seen := len(a.Model.Requests())
	before := a.Rows()
	postNewDraftOK(t, a, narr.ID)
	if after := a.Rows(); !reflect.DeepEqual(after, before) {
		t.Errorf("new Draft changed the story:\nbefore %+v\nafter  %+v", before, after)
	}

	calls := callsSince(a, seen)
	chatBlock, ok := betweenTags(reqUserPrompt(calls[0]), "<Chat>", "</Chat>")
	if !ok {
		t.Fatalf("missing <Chat> block")
	}
	if !strings.HasSuffix(strings.TrimSpace(chatBlock), "<Request>Make it longer</Request>") || strings.Contains(chatBlock, "Draft one.") {
		t.Fatalf("<Chat> should end with Make it longer and omit Draft one.: %s", chatBlock)
	}
	panel := html.UnescapeString(rewritePanelHTML(t, a, narr.ID))
	if !strings.Contains(panel, "Draft two.") || strings.Contains(panel, "Draft one.") {
		t.Errorf("panel should show Draft two. only: %s", panel)
	}
	if !strings.Contains(panel, `<span class="rewrite-draft-counter">2 / 2</span>`) {
		t.Errorf("panel missing 2 / 2 counter: %s", panel)
	}
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rp.Requests) != 1 || rp.Requests[0].Arrows == nil || rp.Requests[0].Arrows.Counter != "2 / 2" ||
		rp.Requests[0].Arrows.Previous == nil || rp.Requests[0].Arrows.Next != nil {
		t.Fatalf("rewrite panel = %+v, want 1 request at 2 / 2", rp)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 5
func TestRewriteShowSelectsDraftAndNextRequestRevisesIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Initial narration."},
		mock.Reply{Text: "Draft one."},
		mock.Reply{Text: "Draft two."},
		mock.Reply{Text: "Draft three."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Make it longer")
	postNewDraftOK(t, a, narr.ID)

	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rp.Requests) == 0 || rp.Requests[0].Arrows == nil || rp.Requests[0].Arrows.Previous == nil {
		t.Fatalf("missing previous draft arrow in %+v", rp)
	}
	draft1 := *rp.Requests[0].Arrows.Previous
	before := a.Rows()
	postShowDraftOK(t, a, narr.ID, draft1)
	if after := a.Rows(); !reflect.DeepEqual(after, before) {
		t.Errorf("show changed the story:\nbefore %+v\nafter  %+v", before, after)
	}

	panel := html.UnescapeString(rewritePanelHTML(t, a, narr.ID))
	if !strings.Contains(panel, "Draft one.") || strings.Contains(panel, "Draft two.") ||
		!strings.Contains(panel, `<span class="rewrite-draft-counter">1 / 2</span>`) {
		t.Fatalf("panel after show = %s", panel)
	}

	seen := len(a.Model.Requests())
	postRewriteOK(t, a, narr.ID, "Shorter")
	chatBlock, ok := betweenTags(reqUserPrompt(callsSince(a, seen)[0]), "<Chat>", "</Chat>")
	if !ok {
		t.Fatalf("missing <Chat> block")
	}
	assertInOrder(t, chatBlock, "<Request>Make it longer</Request>", "<Draft>Draft one.</Draft>", "<Request>Shorter</Request>")
	if strings.Contains(chatBlock, "Draft two.") {
		t.Fatalf("<Chat> leaked hidden Draft two.: %s", chatBlock)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 6
func TestRewritePanelOffersArrowsOnlyOnLastRequestAndUseOnEveryDraft(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Initial narration."},
		mock.Reply{Text: "R1 D1."},
		mock.Reply{Text: "R1 D2."},
		mock.Reply{Text: "R2 D1."},
		mock.Reply{Text: "R2 D2."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "First")
	postNewDraftOK(t, a, narr.ID)
	postRewriteOK(t, a, narr.ID, "Second")
	postNewDraftOK(t, a, narr.ID)

	turns := rewriteTurns(html.UnescapeString(rewritePanelHTML(t, a, narr.ID)))
	if len(turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(turns))
	}
	if strings.Contains(turns[0], "rewrite-arrows") || strings.Contains(turns[0], "R1 D1.") || !strings.Contains(turns[0], "R1 D2.") {
		t.Errorf("first request turn wrong: %s", turns[0])
	}
	if !strings.Contains(turns[0], "rewrite-use") {
		t.Errorf("first request missing Use control: %s", turns[0])
	}
	if !strings.Contains(turns[1], "rewrite-arrows") || !strings.Contains(turns[1], `<span class="rewrite-draft-counter">2 / 2</span>`) || !strings.Contains(turns[1], "rewrite-use") {
		t.Errorf("second request turn wrong: %s", turns[1])
	}
}

// [docs/specs/rewrite.md] SCENARIO: 7
func TestRewriteUsesSystemForNarrationAndImpersonateForInputs(t *testing.T) {
	t.Parallel()
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	seedTwoConns := func(s *ports.Shipped) {
		s.DefaultSettings.Connections = []settings.Connection{
			{ID: "conn-a", Name: "A", Provider: settings.ProviderMock, Model: "m-a", MaxContextTokens: 8192, MaxHistoryTokens: 4096, MaxOutputTokens: 512},
			{ID: "conn-b", Name: "B", Provider: settings.ProviderMock, Model: "m-b", MaxContextTokens: 8192, MaxHistoryTokens: 4096, MaxOutputTokens: 512},
		}
		s.DefaultSettings.Slots = settings.ConnectionSlots{
			Narration:   "conn-a",
			Impersonate: "conn-b",
			Quantifier:  "conn-a",
			Options:     "conn-a",
		}
		s.Presets = append(s.Presets,
			preset.Preset{ID: "sys-agency", Name: "Sys", Type: preset.System, Role: "Agency Rule", AllowedModes: both},
			preset.Preset{ID: "imp-player", Name: "Imp", Type: preset.Impersonate, Role: "Write as the player", AllowedModes: both},
		)
		b := s.DefaultSettings.ModeDefaults[world.ModeNovel]
		b.System = "sys-agency"
		b.Impersonate = "imp-player"
		s.DefaultSettings.ModeDefaults[world.ModeNovel] = b
		s.Worlds[0].Characters[0].Secrets = "Hides a spare key."
	}

	a := harness.New(t, harness.WithSeed(seedTwoConns))
	a.Model.Queue("narration",
		mock.Reply{Text: "Action narration."},
		mock.Reply{Text: "Short narration."},
	)
	a.Run("look around")
	narr := a.Last()
	seen := len(a.Model.Requests())
	postRewriteOK(t, a, narr.ID, "Shorter")
	narrCall := callsSince(a, seen)[0]
	if narrCall.Connection.ID != "conn-a" {
		t.Fatalf("narration draft conn = %q, want conn-a", narrCall.Connection.ID)
	}
	narrText := reqSystemPrompt(narrCall) + "\n" + reqUserPrompt(narrCall)
	if !strings.Contains(narrText, "Agency Rule") || strings.Contains(narrText, "Write as the player") ||
		!strings.Contains(narrText, "That Message is a Narration.") {
		t.Fatalf("narration draft prompt mismatch:\n%s", narrText)
	}

	for _, kind := range []string{"a typed Input", "an Impersonate Input"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			app := harness.New(t, harness.WithSeed(seedTwoConns))
			var msgID ident.MessageID
			if kind == "a typed Input" {
				app.AppendInput("I walk north.")
				msgID = app.Last().ID
			} else {
				app.Model.Queue("narration", mock.Reply{Text: "I walk north."})
				app.Run("/impersonate walk north")
				msgID = app.Last().ID
			}
			app.Model.Queue("narration", mock.Reply{Text: "I creep north, trembling."})
			before := len(app.Model.Requests())
			postRewriteOK(t, app, msgID, "Say it with more fear")

			call := callsSince(app, before)[0]
			if call.Connection.ID != "conn-b" {
				t.Fatalf("%s draft conn = %q, want conn-b", kind, call.Connection.ID)
			}
			all := reqSystemPrompt(call) + "\n" + reqUserPrompt(call)
			if !strings.Contains(all, "Write as the player") || strings.Contains(all, "Agency Rule") {
				t.Errorf("%s preset mismatch:\n%s", kind, all)
			}
			if !strings.Contains(all, "That Message is an Input of Amy, written as Amy.") {
				t.Errorf("%s missing Persona framing:\n%s", kind, all)
			}
			if !strings.Contains(all, "<CharacterCards>") || !strings.Contains(all, "Secrets work as dramatic irony") {
				t.Errorf("%s missing character cards or closing line:\n%s", kind, all)
			}
		})
	}
}

// [docs/specs/rewrite.md] SCENARIO: 8
func TestRewriteOpeningReadsNewAuthorsNoteAndShowsOpeningOnce(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	open := a.Last()
	form := a.GameSettingsFormValues(a.Game)
	form.Set("authors_note", "A cold, grey style.")
	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/settings", a.Game), form)

	a.Model.Queue("narration", mock.Reply{Text: "Cold opening."})
	seen := len(a.Model.Requests())
	postRewriteOK(t, a, open.ID, "Fit the new style")

	user := reqUserPrompt(callsSince(a, seen)[0])
	if !strings.Contains(user, "A cold, grey style.") {
		t.Errorf("prompt missing new Author's Note:\n%s", user)
	}
	if strings.Count(user, open.Text) != 1 {
		t.Errorf("opening text count = %d, want 1:\n%s", strings.Count(user, open.Text), user)
	}
	cur, ok := betweenTags(user, "<CurrentText>", "</CurrentText>")
	if !ok || strings.TrimSpace(cur) != open.Text {
		t.Errorf("opening text not inside <CurrentText>: %q", cur)
	}
	if strings.Contains(user, "<StoryMemory>") || strings.Contains(user, "<LatestMessage>") ||
		!strings.Contains(user, "(No history yet - this is the start of the conversation)") {
		t.Errorf("opening Draft prompt must hold no StoryMemory or history:\n%s", user)
	}
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, open.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rp.SwipeCount != 1 || rp.CurrentText != open.Text {
		t.Fatalf("opening rewrite panel = %+v", rp)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 9
func TestRewriteRequestExpandsUserAndFiltersOtherTemplateVars(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.PersonaSeed("Julian", "A traveler.")))
	a.Model.Queue("narration",
		mock.Reply{Text: "Initial narration."},
		mock.Reply{Text: "Julian speaks."},
	)
	a.Run("look")
	narr := a.Last()
	seen := len(a.Model.Requests())
	postRewriteOK(t, a, narr.ID, "Have {{user}} speak like {{system}}")

	panel := html.UnescapeString(rewritePanelHTML(t, a, narr.ID))
	if !strings.Contains(panel, "Have Julian speak like {{system}}") {
		t.Errorf("panel missing expanded request: %s", panel)
	}
	user := reqUserPrompt(callsSince(a, seen)[0])
	reqTag, ok := betweenTags(user, "<Request>", "</Request>")
	if !ok || reqTag != "Have Julian speak like [FILTERED]" || strings.Contains(user, "{{user}}") {
		t.Fatalf("<Request> = %q (ok=%v), prompt:\n%s", reqTag, ok, user)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 10
func TestUseDraftMakesSwipeActiveWhileQuantifierRunsAndMarksUsed(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "The door creaks open."},
		mock.Reply{Text: "The old door opens with a long, slow creak."},
	)
	a.Run("open the door")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Make it longer")
	draftID := firstDraftID(t, a, narr.ID)

	drainStarted(a)
	gate := make(chan struct{})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`, Gate: gate})
	rec := a.Post("/rewrite/use", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"draft":   {fmt.Sprint(draftID)},
	})
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST /rewrite/use = %d %q", rec.Code, rec.Body)
	}
	<-a.Model.Started()

	rpWhile, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rpWhile.SwipeCount != 2 || rpWhile.Swipe != 2 ||
		rpWhile.CurrentText != "The old door opens with a long, slow creak." {
		t.Fatalf("rewrite panel while held = %+v", rpWhile)
	}
	if slice := entrySlice(a.Screen("story-log"), narr.ID); !strings.Contains(slice, "The old door opens with a long, slow creak.") || !strings.Contains(slice, "2 / 2") {
		t.Errorf("story-log while held = %s", slice)
	}
	if status := a.Status(); !strings.Contains(status, "Quantifying…") {
		t.Errorf("status while held = %s", status)
	}
	busy := a.Post("/action", harness.Command("look"))
	if busy.Code != 409 || !strings.Contains(busy.Body.String(), "Still thinking...") {
		t.Fatalf("action while held = %d %s", busy.Code, busy.Body)
	}

	close(gate)
	a.Done()

	requireIdle(t, a)
	rpAfter, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rpAfter.SwipeCount != 2 || rpAfter.Swipe != 2 {
		t.Fatalf("swipes after use = %+v", rpAfter)
	}
	panel := rewritePanelHTML(t, a, narr.ID)
	if strings.Contains(panel, "rewrite-used") || strings.Contains(panel, "rewrite-request") {
		t.Errorf("new Swipe shows the old chat: %s", panel)
	}
	switchSwipe(t, a, narr.ID, 0)
	if slice := entrySlice(a.Screen("story-log"), narr.ID); !strings.Contains(slice, "The door creaks open.") {
		t.Errorf("first swipe altered: %s", slice)
	}
	oldPanel := rewritePanelHTML(t, a, narr.ID)
	if !strings.Contains(oldPanel, "rewrite-used") || !strings.Contains(oldPanel, `<span class="rewrite-used-label">Used</span>`) {
		t.Errorf("panel did not mark Draft as used on the Swipe it came from: %s", oldPanel)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 11
func TestUseDraftRunsQuantifierCanMovePlayerAndSwitchBackRestoresRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration",
		mock.Reply{Text: "Still in the first room."},
		mock.Reply{Text: "I step into the second room."},
	)
	a.Run("look around")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Move into room2")
	draftID := firstDraftID(t, a, narr.ID)

	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	postUseDraftOK(t, a, narr.ID, draftID)

	if got := readDebugState(t, a).CurrentRoomID; got != "room2" {
		t.Fatalf("room after use = %q, want room2", got)
	}
	if slice := entrySlice(a.Screen("story-log"), narr.ID); !strings.Contains(slice, `<span class="location-header">Room room2</span>`) {
		t.Errorf("story-log missing Room room2 on narration: %s", slice)
	}

	switchSwipe(t, a, narr.ID, 0)
	if got := readDebugState(t, a).CurrentRoomID; got != "room_1" {
		t.Fatalf("room after switching to first swipe = %q, want room_1", got)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 12
func TestUseDraftOnNarrationMakesNewOptionsWhenOptionsOn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	a.Model.Queue("narration",
		mock.Reply{Text: "First scene."},
		mock.Reply{Text: "Rewritten scene."},
	).Queue("options",
		mock.Reply{Text: "<Option>Set A1</Option>\n<Option>Set A2</Option>"},
		mock.Reply{Text: "<Option>Set B1</Option>\n<Option>Set B2</Option>"},
	)
	a.Run("look")
	narr := a.Last()
	const request = "Add a zebra"
	postRewriteOK(t, a, narr.ID, request)
	afterDraft := len(a.Model.Requests())
	postUseDraftOK(t, a, narr.ID, firstDraftID(t, a, narr.ID))

	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, []string{"Set B1", "Set B2"}) {
		t.Fatalf("dock after use = %+v (err=%v), want [Set B1 Set B2]", dockView.Options, err)
	}
	dockHTML := a.Screen("options-dock")
	if !strings.Contains(dockHTML, "Set B1") || !strings.Contains(dockHTML, "Set B2") || strings.Contains(dockHTML, "Set A1") {
		t.Errorf("options-dock = %s", dockHTML)
	}

	a.Run("look again")
	calls := callsSince(a, afterDraft)
	for _, kind := range []string{"quantifier", "options", "narration"} {
		ofKind(t, calls, kind)
	}
	for _, c := range calls {
		if strings.Contains(reqAllPrompts(c), request) {
			t.Errorf("a %s call holds the Rewrite request:\n%s", mock.KindOf(c), reqAllPrompts(c))
		}
	}
}

// [docs/specs/rewrite.md] SCENARIO: 13
func TestUseDraftOnNarrationEmptiesDockWhenOptionsOff(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First scene."},
		mock.Reply{Text: "Rewritten scene."},
	)
	a.Run("look")
	narr := a.Last()
	seedOffered(t, a, []string{"Set A1", "Set A2"})
	postRewriteOK(t, a, narr.ID, "Shorter")

	seen := len(a.Model.Requests())
	postUseDraftOK(t, a, narr.ID, firstDraftID(t, a, narr.ID))

	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || len(dockView.Options) != 0 {
		t.Fatalf("dock should be empty, got %+v (err=%v)", dockView.Options, err)
	}
	dockHTML := a.Screen("options-dock")
	if strings.Contains(dockHTML, "Set A1") || strings.Contains(dockHTML, `class="option-btn"`) {
		t.Errorf("dock still renders options strip: %s", dockHTML)
	}
	for _, c := range callsSince(a, seen) {
		if mock.KindOf(c) == "options" {
			t.Fatalf("unexpected Options call: %+v", kindsOf(callsSince(a, seen)))
		}
	}
}

// [docs/specs/rewrite.md] SCENARIO: 14
func TestUseDraftOnTypedInputSkipsQuantifierAndKeepsDock(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.AppendInput("I walk north.")
	inp := a.Last()
	seedOffered(t, a, []string{"Set A1", "Set A2"})

	a.Model.Queue("narration", mock.Reply{Text: "I stride north, fast."})
	postRewriteOK(t, a, inp.ID, "Faster")
	draftID := firstDraftID(t, a, inp.ID)

	untaken := harness.QuantifierResult("room2", "", "ann")
	untaken.MayStay = true
	a.Model.Queue("quantifier", untaken)
	seen := len(a.Model.Requests())
	postUseDraftOK(t, a, inp.ID, draftID)

	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, inp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rp.SwipeCount != 2 || rp.Swipe != 2 || rp.CurrentText != "I stride north, fast." {
		t.Fatalf("input rewrite panel = %+v", rp)
	}
	if calls := callsSince(a, seen); len(calls) != 0 {
		t.Fatalf("expected 0 model calls, got %+v", kindsOf(calls))
	}
	if got := readDebugState(t, a).CurrentRoomID; got != "room_1" {
		t.Fatalf("player moved to %q, want room_1", got)
	}
	if dockView, err := a.Reader.OptionsDock(t.Context(), a.Game); err != nil || !slices.Equal(dockView.Options, []string{"Set A1", "Set A2"}) {
		t.Fatalf("dock changed: %+v (err=%v)", dockView.Options, err)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 15
func TestUseDraftOnImpersonateInputRunsQuantifierAndKeepsDirection(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration",
		mock.Reply{Text: "I tiptoe near the gate."},
		mock.Reply{Text: "I slip past the guard."},
		mock.Reply{Text: "I glide past the guard."},
	)
	a.Run("/impersonate Sneak past the guard.")
	imp := a.Last()
	postRewriteOK(t, a, imp.ID, "Cleaner")
	draftID := firstDraftID(t, a, imp.ID)

	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	postUseDraftOK(t, a, imp.ID, draftID)

	last := a.Last()
	if last.ID != imp.ID || last.SwipeCount != 2 || last.Kind != story.MessageImpersonateInput ||
		last.Text != "I slip past the guard." {
		t.Fatalf("impersonate message = %+v", last)
	}
	if got := readDebugState(t, a).CurrentRoomID; got != "room2" {
		t.Fatalf("room = %q, want room2", got)
	}
	a.Model.Queue("quantifier", harness.QuantifierResult("room2", "", "ann"))
	retryLast(t, a)
	reqs := a.RequestTexts("narration")
	if len(reqs) != 3 || !strings.Contains(reqs[2], "<PlayerInput>\nSneak past the guard.\n</PlayerInput>") {
		t.Fatalf("retry after draft use lost impersonate direction: %+v", reqs)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 16
func TestUseDraftOnEventNarrationKeepsHeaderAndMovesPlayer(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:       "ambush",
		RoomID:    "room2",
		Narration: &world.TriggerNarration{Name: "Ambush", Direction: "A guard steps out."},
	}
	a := harness.New(t,
		harness.WithSeed(harness.TwoRoomsSeed(false)),
		harness.WithSeed(triggerSeed(tr)),
	)
	a.Model.Queue("narration",
		mock.Reply{Text: "You enter room2."},
		mock.Reply{Text: "A guard steps from the shadows."},
		mock.Reply{Text: "Two guards block the hall."},
	).Queue("quantifier",
		harness.QuantifierResult("room2", "", "ann"),
		harness.QuantifierResult("room2", "", "ann"),
	)
	a.Run("enter room2")
	ev := a.Last()
	if ev.Kind != story.MessageEventNarration || ev.EventHeader != "Ambush" {
		t.Fatalf("last = %+v, want event Ambush", ev)
	}

	postRewriteOK(t, a, ev.ID, "Two guards")
	draftID := firstDraftID(t, a, ev.ID)

	a.Model.Queue("quantifier", harness.QuantifierResult("room_1", "", "ann"))
	postUseDraftOK(t, a, ev.ID, draftID)

	last := a.Last()
	if last.ID != ev.ID || last.SwipeCount != 2 || last.EventHeader != "Ambush" || last.Text != "Two guards block the hall." {
		t.Fatalf("event narration after draft use = %+v", last)
	}
	if slice := entrySlice(a.Screen("story-log"), ev.ID); !strings.Contains(slice, `<span class="event-header"><span class="visually-hidden">Event: </span>Ambush</span>`) {
		t.Fatalf("event header missing from story-log: %s", slice)
	}
	if got := readDebugState(t, a).CurrentRoomID; got != "room_1" {
		t.Fatalf("player stands in %q, want room_1", got)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 17
func TestUseDraftCopiesGuideDirectionAndRetryReappliesIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Draft one."},
		mock.Reply{Text: "Retried narration."},
	)
	a.Run("/guide look for the key")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Shorter")
	postUseDraftOK(t, a, narr.ID, firstDraftID(t, a, narr.ID))

	seen := len(a.Model.Requests())
	retryLast(t, a)

	calls := callsSince(a, seen)
	retryUser := reqUserPrompt(ofKind(t, calls, "narration"))
	guide, ok := betweenTags(retryUser, "<Guide>", "</Guide>")
	if !ok || !strings.Contains(guide, "look for the key") {
		t.Fatalf("retry missing <Guide> look for the key:\n%s", retryUser)
	}
	if strings.Contains(retryUser, "Shorter") {
		t.Fatalf("retry prompt leaked Rewrite request:\n%s", retryUser)
	}
	if lastSwipeCount(t, a) != 3 {
		t.Fatalf("swipes = %d, want 3", lastSwipeCount(t, a))
	}
}

// [docs/specs/rewrite.md] SCENARIO: 18
func TestUseDraftCanFireTriggerAndRefusesNewRequestOnSupersededNarration(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:         "room2_ann",
		RoomID:      "room2",
		CharacterID: "ann",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Narration:   &world.TriggerNarration{Name: "Hallway Meeting", Direction: "Ann greets you in room2."},
	}
	a := harness.New(t,
		harness.WithSeed(harness.TwoRoomsSeed(false)),
		harness.WithSeed(triggerSeed(tr)),
	)
	a.Model.Queue("narration",
		mock.Reply{Text: "You stay in room_1."},
		mock.Reply{Text: "You cross into room2."},
		mock.Reply{Text: "Ann greets you in room2."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Move to room2")
	draftID := firstDraftID(t, a, narr.ID)

	a.Model.Queue("quantifier",
		harness.QuantifierResult("room2", "", "ann"),
		harness.QuantifierResult("room2", "", "ann"),
	)
	postUseDraftOK(t, a, narr.ID, draftID)

	rows := a.Rows()
	last := rows[len(rows)-1]
	if last.Kind != story.MessageEventNarration || rows[len(rows)-2].ID != narr.ID {
		t.Fatalf("story rows = %+v, want event Narration after Draft Narration", rows)
	}

	rec := a.Post("/rewrite", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"request": {"Shorter"},
	})
	if rec.Code != 409 {
		t.Fatalf("POST /rewrite on superseded narration = %d %s", rec.Code, rec.Body)
	}
	lines := errorLines(t, rec.Body.String())
	if len(lines) != 2 ||
		lines[0] != "The last Message changed, so the Draft was not started." ||
		lines[1] != "The page showed a Message that is no longer the last one." {
		t.Fatalf("409 lines = %q", lines)
	}
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rp.Requests) != 0 {
		t.Fatalf("refused rewrite mutated the active Swipe chat: %+v", rp.Requests)
	}
	if rp.SwipeCount != 2 || rp.Swipe != 2 {
		t.Fatalf("superseded narration Swipes changed: %+v", rp)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 19
func TestRewriteAfterUseRevisesFromUsedDraftText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Original text."},
		mock.Reply{Text: "Draft one."},
		mock.Reply{Text: "Draft two."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Longer")
	postUseDraftOK(t, a, narr.ID, firstDraftID(t, a, narr.ID))

	seen := len(a.Model.Requests())
	postRewriteOK(t, a, narr.ID, "Shorter")

	cur, ok := betweenTags(reqUserPrompt(callsSince(a, seen)[0]), "<CurrentText>", "</CurrentText>")
	if !ok || strings.TrimSpace(cur) != "Draft one." {
		t.Fatalf("<CurrentText> = %q, want Draft one.", cur)
	}
	turns := rewriteTurns(html.UnescapeString(rewritePanelHTML(t, a, narr.ID)))
	if len(turns) != 1 || strings.Contains(turns[0], "rewrite-used") {
		t.Fatalf("new Swipe chat after use should hold only the new Draft: %+v", turns)
	}
	switchSwipe(t, a, narr.ID, 0)
	oldTurns := rewriteTurns(html.UnescapeString(rewritePanelHTML(t, a, narr.ID)))
	if len(oldTurns) != 1 || !strings.Contains(oldTurns[0], "rewrite-used") {
		t.Fatalf("first Swipe lost its used Draft mark: %+v", oldTurns)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 20
func TestUseDraftAlreadyUsedIsRefusedWith400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Original."},
		mock.Reply{Text: "Draft one."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Shorter")
	draftID := firstDraftID(t, a, narr.ID)
	postUseDraftOK(t, a, narr.ID, draftID)

	active := a.Post("/rewrite/use", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"draft":   {fmt.Sprint(draftID)},
	})
	if active.Code != 400 {
		t.Fatalf("use of old Draft on new Swipe = %d %s", active.Code, active.Body)
	}
	if lines := errorLines(t, active.Body.String()); len(lines) != 1 ||
		lines[0] != "The Draft was not used: Draft not found." {
		t.Fatalf("new Swipe use lines = %q", lines)
	}
	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rp.Requests) != 0 {
		t.Fatalf("new Swipe chat = %+v, want empty", rp.Requests)
	}
	switchSwipe(t, a, narr.ID, 0)
	rec := a.Post("/rewrite/use", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"draft":   {fmt.Sprint(draftID)},
	})
	if rec.Code != 400 {
		t.Fatalf("second use = %d %s", rec.Code, rec.Body)
	}
	lines := errorLines(t, rec.Body.String())
	if len(lines) != 1 || lines[0] != "The Draft was not used: The Draft is already a Swipe of the Message." {
		t.Fatalf("lines = %q", lines)
	}
	if lastSwipeCount(t, a) != 2 {
		t.Fatalf("swipes = %d, want 2", lastSwipeCount(t, a))
	}
}

// [docs/specs/rewrite.md] SCENARIO: 21
func TestUseDraftOnOpeningFeedsContinueAndImpersonate(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	open := a.Last()
	a.Model.Queue("narration",
		mock.Reply{Text: "Rewritten opening scene."},
		mock.Reply{Text: "Continued from draft."},
		mock.Reply{Text: "I examine the rewritten room."},
	)
	postRewriteOK(t, a, open.ID, "Replace scene")
	postUseDraftOK(t, a, open.ID, firstDraftID(t, a, open.ID))

	rp, err := a.Reader.RewritePanel(t.Context(), a.Game, open.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rp.SwipeCount != 2 || rp.CurrentText != "Rewritten opening scene." {
		t.Fatalf("opening after use = %+v", rp)
	}

	seen := len(a.Model.Requests())
	a.Run("")
	contPrompt := reqAllPrompts(ofKind(t, callsSince(a, seen), "narration"))
	latest, ok := betweenTags(contPrompt, "<LatestMessage>", "</LatestMessage>")
	if !ok || !strings.Contains(latest, "Rewritten opening scene.") || strings.Contains(contPrompt, open.Text) {
		t.Fatalf("Continue prompt wrong:\n%s", contPrompt)
	}

	seenImp := len(a.Model.Requests())
	a.Run("/impersonate")
	impPrompt := reqAllPrompts(ofKind(t, callsSince(a, seenImp), "narration"))
	if !strings.Contains(impPrompt, "Rewritten opening scene.") || strings.Contains(impPrompt, open.Text) {
		t.Fatalf("Impersonate prompt wrong:\n%s", impPrompt)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 22
func TestRewriteEmptyRequestRefusedWith400AndWritesNothing(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First narration."})
	a.Run("look")
	narr := a.Last()

	for _, reqText := range []string{"", "   "} {
		rec := a.Post("/rewrite", url.Values{
			"message": {fmt.Sprint(narr.ID)},
			"request": {reqText},
		})
		if rec.Code != 400 {
			t.Fatalf("request=%q: status = %d %s", reqText, rec.Code, rec.Body)
		}
		lines := errorLines(t, rec.Body.String())
		if len(lines) != 1 || lines[0] != "The Draft was not started: The request is empty." {
			t.Fatalf("request=%q: lines = %q", reqText, lines)
		}
	}
	requireIdle(t, a)
	if panel := rewritePanelHTML(t, a, narr.ID); strings.Contains(panel, "rewrite-request") {
		t.Errorf("panel shows a request after 400: %s", panel)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 23
func TestNewDraftWithNoRequestRefusedWith400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First narration."})
	a.Run("look")
	narr := a.Last()

	rec := a.Post("/rewrite/new-draft", msgForm(narr.ID))
	if rec.Code != 400 {
		t.Fatalf("new-draft = %d %s", rec.Code, rec.Body)
	}
	lines := errorLines(t, rec.Body.String())
	if len(lines) != 1 || lines[0] != "The Draft was not started: The chat has no request yet." {
		t.Fatalf("lines = %q", lines)
	}
	requireIdle(t, a)
}

// [docs/specs/rewrite.md] SCENARIO: 24
func TestShowAndUseRefuseUnknownOrMissingDraftWith400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Draft one."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Shorter")

	cases := []struct {
		route string
		want  string
	}{
		{"/rewrite/show", "The Draft was not shown: Draft not found."},
		{"/rewrite/use", "The Draft was not used: Draft not found."},
	}
	for _, tc := range cases {
		rec := a.Post(tc.route, url.Values{"message": {fmt.Sprint(narr.ID)}, "draft": {"999999"}})
		if rec.Code != 400 {
			t.Fatalf("%s unknown draft = %d %s", tc.route, rec.Code, rec.Body)
		}
		if lines := errorLines(t, rec.Body.String()); len(lines) != 1 || lines[0] != tc.want {
			t.Fatalf("%s unknown draft lines = %q, want %q", tc.route, lines, tc.want)
		}

		noDraft := a.Post(tc.route, msgForm(narr.ID))
		if noDraft.Code != 400 {
			t.Fatalf("%s no draft = %d %s", tc.route, noDraft.Code, noDraft.Body)
		}
		if lines := errorLines(t, noDraft.Body.String()); len(lines) != 1 || !strings.HasSuffix(lines[0], "The request names no Draft.") {
			t.Fatalf("%s no draft lines = %q", tc.route, lines)
		}
	}
	noRequest := a.Post("/rewrite/remove", msgForm(narr.ID))
	if noRequest.Code != 400 {
		t.Fatalf("remove no request = %d %s", noRequest.Code, noRequest.Body)
	}
	if lines := errorLines(t, noRequest.Body.String()); len(lines) != 1 || lines[0] != "The request was not removed: No request id was given." {
		t.Fatalf("remove no request lines = %q", lines)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 25
func TestShowDraftOfEarlierRequestRefusedWith400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "R1 D1."},
		mock.Reply{Text: "R1 D2."},
		mock.Reply{Text: "R2 D1."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "First")
	postNewDraftOK(t, a, narr.ID)
	rpBefore, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rpBefore.Requests) == 0 || rpBefore.Requests[0].Arrows == nil || rpBefore.Requests[0].Arrows.Previous == nil {
		t.Fatalf("missing earlier draft arrow in %+v", rpBefore)
	}
	hiddenDraft := *rpBefore.Requests[0].Arrows.Previous
	postRewriteOK(t, a, narr.ID, "Second")

	rec := a.Post("/rewrite/show", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"draft":   {fmt.Sprint(hiddenDraft)},
	})
	if rec.Code != 400 {
		t.Fatalf("show earlier draft = %d %s", rec.Code, rec.Body)
	}
	if lines := errorLines(t, rec.Body.String()); len(lines) != 1 ||
		lines[0] != "The Draft was not shown: Only a Draft of the last request can be shown." {
		t.Fatalf("lines = %q", lines)
	}
	rpAfter, err := a.Reader.RewritePanel(t.Context(), a.Game, narr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rpAfter.Requests) != 2 || rpAfter.Requests[0].Draft == nil || rpAfter.Requests[0].Draft.Text != "R1 D2." {
		t.Fatalf("first request shown draft changed: %+v", rpAfter.Requests)
	}
}
