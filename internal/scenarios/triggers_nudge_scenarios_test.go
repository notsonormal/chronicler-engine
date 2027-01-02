package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const (
	nudgeLead        = "The narrator may let the Characters or the world bring this up, and the player may decline it.\n"
	oneShotNudgeText = "One-shot nudge for {{user}}."
	every3NudgeText  = "Every-third nudge."
)

// [docs/specs/triggers.md] SCENARIO: 10
func TestEditingNudgeTriggerKeepsNudgeEveryObjectiveAndAfter(t *testing.T) {
	t.Parallel()
	every, after := 3, 2
	tr := world.Trigger{
		Key:         "arrive_nudge",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
		Nudge:       "Maren watches {{user}} from the bar.",
		Every:       &every,
		Objective:   "arrive",
		After:       &after,
		RegionID:    "outer",
		Repeat:      true,
	}
	a := appWithTriggerWorld(t, []world.Trigger{tr}, false)

	rec := a.Post("/worlds/keep/triggers/arrive_nudge", triggerFormValues(
		"arrive_nudge", "Changed Name", "bram", "Eq", "0", "", false, "Form direction text.",
	))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST edit nudge trigger = %d %q, want empty 200", rec.Code, rec.Body)
	}
	w := storedWorld(t, a, "keep")
	if len(w.Triggers) != 1 {
		t.Fatalf("stored triggers = %+v", w.Triggers)
	}
	got := w.Triggers[0]
	if got.Nudge != tr.Nudge || got.Every == nil || *got.Every != 3 {
		t.Fatalf("nudge/every not preserved: %+v", got)
	}
	if got.Objective != "arrive" || got.After == nil || *got.After != 2 {
		t.Fatalf("Objective/After not preserved: %+v", got)
	}
	if got.Narration != nil {
		t.Fatalf("nudge Trigger gained narration: %+v", got.Narration)
	}
	if got.CharacterID != "bram" || got.Requirement == nil || got.Requirement.Operator != world.OperatorEq || got.Requirement.Threshold != 0 || got.Repeat {
		t.Fatalf("edited condition fields not saved: %+v", got)
	}
	if got.RegionID != "outer" {
		t.Fatalf("RegionID not preserved without a Room: %+v", got)
	}
}

// [docs/specs/triggers.md] SCENARIO: 11
func TestNudgeShowsOnItsTurnsInRetryAndStaysOutOfOptionsAndImpersonate(t *testing.T) {
	t.Parallel()
	every := 3
	one := world.Trigger{
		Key:    "one_shot_nudge",
		Repeat: true,
		Nudge:  oneShotNudgeText,
	}
	repeat := world.Trigger{
		Key:    "every_three_nudge",
		Repeat: true,
		Every:  &every,
		Nudge:  every3NudgeText,
	}
	a := appWithTriggerWorld(t, []world.Trigger{one, repeat}, true, harness.WithSeed(func(s *ports.Shipped) {
		for i := range s.Presets {
			if s.Presets[i].Type == preset.System && s.Presets[i].WritingStyle == "" {
				s.Presets[i].WritingStyle = "Plain prose."
			}
		}
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Retried first narration."},
		mock.Reply{Text: "Second narration."},
		mock.Reply{Text: "Third narration."},
		mock.Reply{Text: "I nod to the keeper."},
		mock.Reply{Text: "Fourth narration."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["aria"], "movement": {"destination": null}}`},
	).Queue("options", mock.Reply{
		Text: "<Option>Wait.</Option>\n<Option>Speak.</Option>\n<Option>Watch.</Option>",
	})

	a.Run("I look around.")
	retryLast(t, a)
	a.Run("I walk deeper.")
	a.Run("I wait.")
	a.Run("/options")
	a.Run("/impersonate I nod to the keeper.")
	a.Run("I look again.")

	calls := a.Model.Requests()
	var narrations, options []ports.ModelRequest
	for _, req := range calls {
		switch mock.KindOf(req) {
		case "narration":
			narrations = append(narrations, req)
		case "options":
			options = append(options, req)
		}
	}
	if len(narrations) != 6 || len(options) != 1 {
		t.Fatalf("got %d narration requests and %d options requests, want 6 and 1", len(narrations), len(options))
	}

	expectedBoth := "<Nudge>\n" + nudgeLead + "One-shot nudge for Knight.\n\nEvery-third nudge.\n</Nudge>"
	closingLine := "Each Character speaks only from what she has seen or been told in the story."
	firstUser := reqUserPrompt(narrations[0])
	objEnd := strings.Index(firstUser, "</Objective>")
	nudgeStart := strings.Index(firstUser, expectedBoth)
	afterNudge := strings.Index(firstUser, closingLine)
	styleStart := strings.Index(firstUser, "<WritingStyle>")
	if objEnd < 0 || nudgeStart < 0 || styleStart < 0 || afterNudge < 0 ||
		objEnd >= nudgeStart || nudgeStart+len(expectedBoth) > styleStart || styleStart >= afterNudge {
		t.Fatalf("Narration 1 Nudge block missing or out of order (obj=%d nudge=%d style=%d close=%d):\n%s", objEnd, nudgeStart, styleStart, afterNudge, firstUser)
	}
	if retryUser := reqUserPrompt(narrations[1]); !strings.Contains(retryUser, expectedBoth) {
		t.Fatalf("Retry Nudge block changed:\n%s", retryUser)
	}
	for i := 2; i <= 3; i++ {
		if strings.Contains(reqUserPrompt(narrations[i]), "<Nudge>") {
			t.Fatalf("Narration %d prompt held a Nudge:\n%s", i-1, reqUserPrompt(narrations[i]))
		}
	}
	optUser := reqUserPrompt(options[0])
	if strings.Contains(optUser, "<Nudge>") || strings.Contains(optUser, "<Objective>") {
		t.Fatalf("Options prompt held Nudge or Objective:\n%s", optUser)
	}
	impUser := reqUserPrompt(narrations[4])
	if strings.Contains(impUser, "<Nudge>") || strings.Contains(impUser, "<Objective>") {
		t.Fatalf("Impersonate prompt held Nudge or Objective:\n%s", impUser)
	}
	fourth := reqUserPrompt(narrations[5])
	if !strings.Contains(fourth, every3NudgeText) || strings.Contains(fourth, oneShotNudgeText) {
		t.Fatalf("Narration 4 prompt held the wrong nudges:\n%s", fourth)
	}
}

type nudgeDebugState struct {
	LoadedEntries struct {
		Lore map[string]int64 `json:"lore"`
	} `json:"loaded_entries"`
	HeldByRepeatingTriggers []struct {
		Lore string `json:"lore"`
	} `json:"held_by_repeating_triggers"`
}

func readNudgeDebugState(t *testing.T, a *harness.App) nudgeDebugState {
	t.Helper()
	rec := a.Get("/debug/state")
	if rec.Code != 200 {
		t.Fatalf("GET /debug/state = %d: %s", rec.Code, rec.Body)
	}
	var st nudgeDebugState
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode debug state: %v", err)
	}
	return st
}

// [docs/specs/triggers.md] SCENARIO: 12
func TestNudgeMatchesStartRoomAndWithoutEveryShowsOnce(t *testing.T) {
	t.Parallel()
	t.Run("one-shot nudge respects start room and shows once", func(t *testing.T) {
		t.Parallel()
		tea := world.Trigger{Key: "tea", RoomID: "hall", Repeat: true, Nudge: "Offer tea."}
		a := appWithTriggerWorld(t, []world.Trigger{tea}, true)
		a.Model.Queue("narration",
			mock.Reply{Text: "Step into hall."},
			mock.Reply{Text: "In the hall."},
			mock.Reply{Text: "Step out."},
			mock.Reply{Text: "Back in hall."},
		).Queue("quantifier",
			harness.QuantifierResult("hall", ""),
			harness.QuantifierResult("hall", ""),
			harness.QuantifierResult("gate", ""),
			harness.QuantifierResult("hall", ""),
		)

		a.Run("walk to hall")
		a.Run("wait")
		a.Run("leave")
		a.Run("return")

		narrs := reqsOfKind(a, "narration")
		if len(narrs) != 4 {
			t.Fatalf("narration calls = %d, want 4", len(narrs))
		}
		if strings.Contains(reqUserPrompt(narrs[0]), "<Nudge>") {
			t.Fatalf("narration 1 prompt held <Nudge> before entering hall:\n%s", reqUserPrompt(narrs[0]))
		}
		if !strings.Contains(reqUserPrompt(narrs[1]), "Offer tea.") {
			t.Fatalf("narration 2 prompt lacked <Nudge>:\n%s", reqUserPrompt(narrs[1]))
		}
		if len(eventHeadersOf(a.Rows())) != 0 {
			t.Fatalf("nudge wrote an event Narration: %+v", eventHeadersOf(a.Rows()))
		}
		for _, idx := range []int{2, 3} {
			if strings.Contains(reqUserPrompt(narrs[idx]), "<Nudge>") {
				t.Fatalf("narration %d prompt re-showed one-shot nudge:\n%s", idx+1, reqUserPrompt(narrs[idx]))
			}
		}
	})

	t.Run("nudge with every stays due even when fired key is stored", func(t *testing.T) {
		t.Parallel()
		every := 2
		again := world.Trigger{Key: "again", Repeat: true, Every: &every, Nudge: "Again."}
		a := appWithTriggerWorld(t, []world.Trigger{again}, true)
		if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
			rows, err := tx.Story()
			if err != nil {
				return err
			}
			last := rows[len(rows)-1]
			st := last.Swipes[last.ActiveSwipeIndex].State
			st.FiredTriggers = append(st.FiredTriggers, "again")
			return tx.SaveSwipeState(last.ID, st)
		}); err != nil {
			t.Fatal(err)
		}
		a.Model.Queue("narration", mock.Reply{Text: "Look."}).Queue("quantifier", harness.QuantifierResult("", ""))

		a.Run("look")
		if !strings.Contains(reqUserPrompt(reqsOfKind(a, "narration")[0]), "Again.") {
			t.Fatalf("nudge with every did not show:\n%s", reqUserPrompt(reqsOfKind(a, "narration")[0]))
		}
	})
}

// [docs/specs/triggers.md] SCENARIO: 13
func TestRepeatingNudgeCountsObjectiveOrGameNarrations(t *testing.T) {
	t.Parallel()
	t.Run("game level counts game narrations and ignores events", func(t *testing.T) {
		t.Parallel()
		every := 3
		clock := world.Trigger{Key: "clock", Repeat: true, Every: &every, Nudge: "Clock chimes."}
		bell := world.Trigger{Key: "bell", RoomID: "gate", Narration: &world.TriggerNarration{Name: "Bell", Direction: "Bell rings."}}
		a := appWithTriggerWorld(t, []world.Trigger{clock, bell}, true)
		for range 8 {
			a.Model.Queue("narration", mock.Reply{Text: "Tick."}).Queue("quantifier", harness.QuantifierResult("", ""))
		}
		for range 7 {
			a.Run("wait")
		}

		narrReqs := reqsOfKind(a, "narration")
		if len(narrReqs) != 8 {
			t.Fatalf("total narrations = %d, want 8 (7 actions + 1 event)", len(narrReqs))
		}
		if got := eventHeadersOf(a.Rows()); len(got) != 1 || got[0] != "Bell" {
			t.Fatalf("event headers = %v, want [Bell]", got)
		}
		var actionCalls []ports.ModelRequest
		for _, req := range narrReqs {
			if !strings.Contains(reqUserPrompt(req), "Bell rings.") {
				actionCalls = append(actionCalls, req)
			}
		}
		if len(actionCalls) != 7 {
			t.Fatalf("action narrations = %d, want 7", len(actionCalls))
		}
		for i, req := range actionCalls {
			has := strings.Contains(reqUserPrompt(req), "Clock chimes.")
			want := i == 0 || i == 3 || i == 6
			if has != want {
				t.Errorf("narration %d nudge=%v, want %v", i+1, has, want)
			}
		}
	})

	t.Run("objective scoped respects after and pauses when condition fails", func(t *testing.T) {
		t.Parallel()
		every, after := 3, 2
		tired := world.Trigger{Key: "tired", RoomID: "hall", Objective: "first_night", After: &after, Repeat: true, Every: &every, Nudge: "Aria yawns."}
		promote := world.Trigger{Key: "promote", Objective: "prologue"}
		a := appWithTriggerWorld(t, []world.Trigger{promote, tired}, true, harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].Scenarios[0].StartingRoomID = "hall"
			s.Worlds[0].Objectives = []world.Objective{
				{Key: "prologue", Direction: "End prologue.", DoneBy: "promote"},
				{Key: "first_night", Direction: "Night.", Needs: []ident.ObjectiveKey{"prologue"}},
			}
		}))
		for n := 1; n <= 12; n++ {
			room := "hall"
			if n == 6 {
				room = "gate"
			}
			a.Model.Queue("narration", mock.Reply{Text: fmt.Sprintf("Message %d.", n)}).
				Queue("quantifier", harness.QuantifierResult(room, ""))
		}
		for range 12 {
			a.Run("act")
		}

		narrs := reqsOfKind(a, "narration")
		if len(narrs) != 12 {
			t.Fatalf("narrations = %d, want 12", len(narrs))
		}
		for i, req := range narrs {
			has := strings.Contains(reqUserPrompt(req), "Aria yawns.")
			want := i == 3 || i == 9
			if has != want {
				t.Errorf("narration %d nudge=%v, want %v", i+1, has, want)
			}
		}
	})
}

// [docs/specs/triggers.md] SCENARIO: 14
func TestRepeatingNudgeLoadsEntriesOnlyWhenDue(t *testing.T) {
	t.Parallel()
	every := 3
	tired := world.Trigger{
		Key: "tired", Repeat: true, Every: &every, Nudge: "Aria yawns.",
		Loads: world.TriggerLoads{Lore: []ident.LoreKey{"fatigue"}},
	}
	a := appWithTriggerWorld(t, []world.Trigger{tired}, true, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Lorebook.Entries = append(s.Worlds[0].Lorebook.Entries, world.LoreEntry{
			Key: "fatigue", Name: "Fatigue", Text: "Heavy eyes.", Mode: world.LoadKeyed,
		})
	}))
	a.Model.Queue("narration", mock.Reply{Text: "One."}, mock.Reply{Text: "Two."}).
		Queue("quantifier", harness.QuantifierResult("", ""), harness.QuantifierResult("", ""))

	a.Run("one")
	st1 := readNudgeDebugState(t, a)
	if _, ok := st1.LoadedEntries.Lore["fatigue"]; !ok || len(st1.HeldByRepeatingTriggers) != 1 || st1.HeldByRepeatingTriggers[0].Lore != "fatigue" {
		t.Fatalf("after due Message: loaded=%+v held=%+v", st1.LoadedEntries, st1.HeldByRepeatingTriggers)
	}

	a.Run("two")
	st2 := readNudgeDebugState(t, a)
	if len(st2.HeldByRepeatingTriggers) != 0 {
		t.Fatalf("after non-due Message: held=%+v, want empty", st2.HeldByRepeatingTriggers)
	}
}

// [docs/specs/triggers.md] SCENARIO: 15
func TestPlayerSpeakingCallsHoldNoDirectionAndNoNudge(t *testing.T) {
	t.Parallel()
	nudge := world.Trigger{Key: "nudge_1", Repeat: true, Nudge: "Notice the lantern."}
	a := appWithTriggerWorld(t, []world.Trigger{nudge}, true)
	a.Model.Queue("options", mock.Reply{Text: "<Option>Wait.</Option><Option>Look.</Option><Option>Ask.</Option>"}).
		Queue("narration", mock.Reply{Text: "I check the door."}, mock.Reply{Text: "I glance at the door."})

	a.Run("/options")
	a.Run("/impersonate")
	impID := a.Last().ID
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(impID)}, "request": {"Shorter"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite impersonate = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	checkNone := func(label string, req ports.ModelRequest) {
		t.Helper()
		txt := harness.RequestText(req)
		if strings.Contains(txt, "<Objective>") || strings.Contains(txt, "<Nudge>") {
			t.Fatalf("%s call held Objective or Nudge:\n%s", label, txt)
		}
	}
	checkNone("options", reqsOfKind(a, "options")[0])
	narrs := reqsOfKind(a, "narration")
	checkNone("impersonate", narrs[0])
	checkNone("rewrite impersonate", narrs[1])

	b := appWithTriggerWorld(t, []world.Trigger{nudge}, true)
	b.Model.Queue("narration",
		mock.Reply{Text: "First reply."},
		mock.Reply{Text: "I tap lightly."},
	).Queue("quantifier", harness.QuantifierResult("", ""))
	b.Run("I tap.")
	narrID := b.Last().ID
	if rec := b.Post("/history/delete", url.Values{"message": {fmt.Sprint(narrID)}}); rec.Code != 200 {
		t.Fatalf("POST /history/delete = %d %s", rec.Code, rec.Body)
	}
	typedID := b.Last().ID
	if rec := b.Post("/rewrite", url.Values{"message": {fmt.Sprint(typedID)}, "request": {"Draft this"}}); rec.Code != 200 {
		t.Fatalf("POST /rewrite typed = %d %s", rec.Code, rec.Body)
	}
	b.Done()
	bNarrs := reqsOfKind(b, "narration")
	checkNone("typed input draft", bNarrs[len(bNarrs)-1])
}

// [docs/specs/triggers.md] SCENARIO: 21
func TestEventNarrationRetryRetriggerManualAndDraftOmitNudge(t *testing.T) {
	t.Parallel()
	const nudgeText = "Notice the lantern on the gate."

	t.Run("automatic event, retry, retrigger, and draft omit nudge while one-shot shows once next", func(t *testing.T) {
		t.Parallel()
		afterOne := 1
		triggers := []world.Trigger{
			{Key: "bell", Narration: &world.TriggerNarration{Name: "Bell", Direction: "A bell tolls."}},
			{Key: "lantern_nudge", After: &afterOne, Nudge: nudgeText},
		}
		a := appWithTriggerWorld(t, triggers, true)
		a.Model.Queue("narration",
			mock.Reply{Text: "First narration."},
			mock.Reply{Text: "A bell tolls above the gate."},
			mock.Reply{Text: "Retried bell narration."},
			mock.Reply{Text: "Retriggered bell narration."},
			mock.Reply{Text: "Drafted bell narration."},
			mock.Reply{Text: "Second narration."},
			mock.Reply{Text: "Third narration."},
		).Queue("quantifier",
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("", ""),
		)

		a.Run("I listen at the gate.")
		ev := a.Last()
		if ev.Kind != story.MessageEventNarration {
			t.Fatalf("last = %+v, want event Narration", ev)
		}
		retryLast(t, a)
		if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(a.Last().ID)}, "request": {"Louder"}}); rec.Code != http.StatusOK {
			t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
		}
		a.Done()
		if rec := a.Post("/history/delete", url.Values{"message": {fmt.Sprint(a.Last().ID)}}); rec.Code != http.StatusOK {
			t.Fatalf("POST /history/delete = %d %s", rec.Code, rec.Body)
		}
		if rec := a.Post("/retrigger", url.Values{"message": {fmt.Sprint(a.Last().ID)}}); rec.Code != http.StatusOK {
			t.Fatalf("POST /retrigger = %d %s", rec.Code, rec.Body)
		}
		a.Done()
		a.Run("I look at the gate.")
		a.Run("I step inside.")

		narrs := reqsOfKind(a, "narration")
		if len(narrs) != 7 {
			t.Fatalf("narration calls = %d, want 7", len(narrs))
		}
		for _, idx := range []int{1, 2, 3, 4} {
			u := reqUserPrompt(narrs[idx])
			if !strings.Contains(u, "<Objective>") {
				t.Fatalf("narration[%d] missing <Objective>:\n%s", idx, u)
			}
			if strings.Contains(u, "<Nudge>") {
				t.Fatalf("narration[%d] unexpectedly held <Nudge>:\n%s", idx, u)
			}
		}
		if u := reqUserPrompt(narrs[5]); !strings.Contains(u, "<Nudge>") || !strings.Contains(u, nudgeText) {
			t.Fatalf("narration[5] after event missing due nudge:\n%s", u)
		}
		if u := reqUserPrompt(narrs[6]); strings.Contains(u, "<Nudge>") {
			t.Fatalf("narration[6] re-showed one-shot nudge:\n%s", u)
		}
	})

	t.Run("manual event omits nudge and following narration and its draft hold it", func(t *testing.T) {
		t.Parallel()
		triggers := []world.Trigger{
			{Key: "alarm", RoomID: "gate", Narration: &world.TriggerNarration{Name: "Alarm", Direction: "An alarm sounds."}},
			{Key: "lantern_nudge", Repeat: true, Nudge: nudgeText},
		}
		b := appWithTriggerWorld(t, triggers, true)
		setGamePace(t, b, story.NudgesNormal, story.EventsManual)
		b.Model.Queue("narration",
			mock.Reply{Text: "An alarm sounds."},
			mock.Reply{Text: "Next narration."},
			mock.Reply{Text: "Draft of next narration."},
		).Queue("quantifier",
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("", ""),
		)

		if rec := b.Post("/events/trigger", url.Values{"message": {fmt.Sprint(b.Last().ID)}, "trigger": {"alarm"}}); rec.Code != http.StatusOK {
			t.Fatalf("POST /events/trigger = %d %s", rec.Code, rec.Body)
		}
		b.Done()
		b.Run("I look around.")
		if rec := b.Post("/rewrite", url.Values{"message": {fmt.Sprint(b.Last().ID)}, "request": {"Shorter"}}); rec.Code != http.StatusOK {
			t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
		}
		b.Done()

		narrs := reqsOfKind(b, "narration")
		if len(narrs) != 3 {
			t.Fatalf("narration calls = %d, want 3", len(narrs))
		}
		if u := reqUserPrompt(narrs[0]); strings.Contains(u, "<Nudge>") {
			t.Fatalf("manual event prompt held <Nudge>:\n%s", u)
		}
		if u := reqUserPrompt(narrs[1]); !strings.Contains(u, "<Nudge>") || !strings.Contains(u, nudgeText) {
			t.Fatalf("narration after manual event missing due nudge:\n%s", u)
		}
		if u := reqUserPrompt(narrs[2]); !strings.Contains(u, "<Nudge>") || !strings.Contains(u, nudgeText) {
			t.Fatalf("draft of normal narration missing due nudge:\n%s", u)
		}
	})
}
